// generated from spec: aha-aql.spec.md sha256:3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd
// tests by: claude-opus-5-5

// Package aqltest is the black-box test suite of mcp-server-aha-aql. It
// builds the binary from the project root, starts it as a user starts it,
// and observes the tool results, the two output streams, the exit code and
// the requests that arrive at FakeAha. No package of the implementation is
// imported.
package aqltest

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

const binaryName = "mcp-server-aha-aql"

var binaryPath string

// TestMain builds the binary from the project root (two directories up)
// into a temporary directory and removes that directory afterwards.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "aha-aql-bin-")
	if err != nil {
		fmt.Fprintln(os.Stderr, "cannot create temporary directory:", err)
		os.Exit(1)
	}
	name := binaryName
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	binaryPath = filepath.Join(dir, name)
	build := exec.Command("go", "build", "-o", binaryPath, ".")
	build.Dir = filepath.Join("..", "..")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	build.Stdout = os.Stderr
	build.Stderr = os.Stderr
	if err := build.Run(); err != nil {
		fmt.Fprintln(os.Stderr, "cannot build the binary:", err)
		os.RemoveAll(dir)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// needFake skips a test that needs FakeAha on a platform where the server
// does not take its trust store from SSL_CERT_FILE.
func needFake(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skipf("FakeAha needs a trust store from SSL_CERT_FILE; %s checks against the trust store of the system", runtime.GOOS)
	}
}

// baseEnv is the environment of a server process: a sandboxed HOME and
// nothing else of the environment of the test.
func baseEnv(t *testing.T) []string {
	t.Helper()
	home := t.TempDir()
	return []string{"HOME=" + home, "PATH=" + os.Getenv("PATH")}
}

// syncBuffer is a bytes.Buffer that several goroutines may use.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// runResult is the outcome of one run of the binary.
type runResult struct {
	stdout string
	stderr string
	code   int
}

// runBinary runs the binary with the arguments, the environment and the
// standard input, and waits for its end.
func runBinary(t *testing.T, env []string, stdin string, args ...string) runResult {
	t.Helper()
	cmd := exec.Command(binaryPath, args...)
	cmd.Env = env
	cmd.Dir = t.TempDir()
	cmd.Stdin = strings.NewReader(stdin)
	var out, errb bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errb
	done := make(chan error, 1)
	if err := cmd.Start(); err != nil {
		t.Fatalf("cannot start the binary: %v", err)
	}
	go func() { done <- cmd.Wait() }()
	select {
	case <-done:
	case <-time.After(150 * time.Second):
		_ = cmd.Process.Kill()
		<-done
		t.Fatalf("the binary did not end: %v", args)
	}
	return runResult{stdout: out.String(), stderr: errb.String(), code: cmd.ProcessState.ExitCode()}
}

// hasLine reports whether text has the line exactly.
func hasLine(text, line string) bool {
	for _, l := range strings.Split(text, "\n") {
		if strings.TrimRight(l, "\r") == line {
			return true
		}
	}
	return false
}

func expectLine(t *testing.T, what, text, line string) {
	t.Helper()
	if !hasLine(text, line) {
		t.Errorf("%s has no line %q; it is:\n%s", what, line, text)
	}
}

// ---------------------------------------------------------------------
// MCP over standard input and output

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type rpcMessage struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Result json.RawMessage `json:"result"`
	Error  *rpcError       `json:"error"`
}

type stdioServer struct {
	t      *testing.T
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	lines  chan string
	stderr *syncBuffer
	nextID int
	done   chan struct{}
}

// startStdio starts the server in stdio mode and sends initialize.
func startStdio(t *testing.T, env []string, args ...string) *stdioServer {
	t.Helper()
	cmd := exec.Command(binaryPath, append([]string{"stdio"}, args...)...)
	cmd.Env = env
	cmd.Dir = t.TempDir()
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	s := &stdioServer{t: t, cmd: cmd, stdin: in, lines: make(chan string, 64), stderr: &syncBuffer{}, done: make(chan struct{})}
	cmd.Stderr = s.stderr
	if err := cmd.Start(); err != nil {
		t.Fatalf("cannot start the server: %v", err)
	}
	go func() {
		r := bufio.NewReaderSize(out, 1<<20)
		for {
			line, err := r.ReadString('\n')
			if strings.TrimSpace(line) != "" {
				s.lines <- line
			}
			if err != nil {
				close(s.lines)
				return
			}
		}
	}()
	go func() { _ = cmd.Wait(); close(s.done) }()
	t.Cleanup(s.stop)
	return s
}

func (s *stdioServer) stop() {
	_ = s.stdin.Close()
	select {
	case <-s.done:
	case <-time.After(10 * time.Second):
		_ = s.cmd.Process.Kill()
		<-s.done
	}
}

// exitCode closes standard input and returns the exit code of the server.
func (s *stdioServer) exitCode() int {
	s.stop()
	return s.cmd.ProcessState.ExitCode()
}

func (s *stdioServer) send(msg any) {
	s.t.Helper()
	b, err := json.Marshal(msg)
	if err != nil {
		s.t.Fatal(err)
	}
	if _, err := s.stdin.Write(append(b, '\n')); err != nil {
		s.t.Fatalf("cannot write to the server: %v", err)
	}
}

// request sends one JSON-RPC request and waits for its answer.
func (s *stdioServer) request(method string, params any) rpcMessage {
	s.t.Helper()
	s.nextID++
	id := s.nextID
	msg := map[string]any{"jsonrpc": "2.0", "id": id, "method": method}
	if params != nil {
		msg["params"] = params
	}
	s.send(msg)
	deadline := time.After(150 * time.Second)
	for {
		select {
		case line, ok := <-s.lines:
			if !ok {
				s.t.Fatalf("the server ended before it answered %s; stderr:\n%s", method, s.stderr.String())
			}
			var m rpcMessage
			if err := json.Unmarshal([]byte(line), &m); err != nil {
				s.t.Fatalf("the server wrote a line that is not JSON: %q", line)
			}
			if string(m.ID) == fmt.Sprint(id) {
				return m
			}
		case <-deadline:
			s.t.Fatalf("no answer to %s", method)
		}
	}
}

func (s *stdioServer) initialize() rpcMessage {
	s.t.Helper()
	m := s.request("initialize", map[string]any{
		"protocolVersion": "2025-06-18",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "aqltest", "version": "0"},
	})
	s.send(map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"})
	return m
}

type toolDef struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	InputSchema struct {
		Properties map[string]struct {
			Type        string `json:"type"`
			Description string `json:"description"`
		} `json:"properties"`
		Required []string `json:"required"`
	} `json:"inputSchema"`
	Annotations map[string]any `json:"annotations"`
}

func (s *stdioServer) listTools() []toolDef {
	s.t.Helper()
	m := s.request("tools/list", map[string]any{})
	if m.Error != nil {
		s.t.Fatalf("tools/list failed: %v", m.Error.Message)
	}
	var r struct {
		Tools []toolDef `json:"tools"`
	}
	if err := json.Unmarshal(m.Result, &r); err != nil {
		s.t.Fatal(err)
	}
	return r.Tools
}

// callTool calls a tool and returns the text of its result and the mark
// isError. A JSON-RPC error fails the test.
func (s *stdioServer) callTool(name string, args map[string]any) (string, bool) {
	s.t.Helper()
	m := s.request("tools/call", map[string]any{"name": name, "arguments": args})
	if m.Error != nil {
		s.t.Fatalf("tools/call %s gave a JSON-RPC error: %d %s", name, m.Error.Code, m.Error.Message)
	}
	return toolText(s.t, m.Result)
}

func toolText(t *testing.T, raw json.RawMessage) (string, bool) {
	t.Helper()
	var r struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		IsError bool `json:"isError"`
	}
	if err := json.Unmarshal(raw, &r); err != nil {
		t.Fatalf("tool result is not an object: %s", raw)
	}
	if len(r.Content) != 1 || r.Content[0].Type != "text" {
		t.Fatalf("tool result has not exactly one text: %s", raw)
	}
	return r.Content[0].Text, r.IsError
}

func (s *stdioServer) query(stmt string) (string, bool) {
	s.t.Helper()
	return s.callTool("query", map[string]any{"query": stmt})
}

func (s *stdioServer) execute(stmt string) (string, bool) {
	s.t.Helper()
	return s.callTool("execute", map[string]any{"statement": stmt})
}

// ---------------------------------------------------------------------
// MCP over HTTP

type httpServer struct {
	t      *testing.T
	url    string
	cmd    *exec.Cmd
	stderr *syncBuffer
	done   chan struct{}
}

func freePort(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	l.Close()
	return addr
}

// startHTTP starts the server in http mode on a free loopback port.
func startHTTP(t *testing.T, env []string, args ...string) *httpServer {
	t.Helper()
	addr := freePort(t)
	cmd := exec.Command(binaryPath, append([]string{"http", "listen=" + addr}, args...)...)
	cmd.Env = env
	cmd.Dir = t.TempDir()
	h := &httpServer{t: t, url: "http://" + addr + "/mcp", cmd: cmd, stderr: &syncBuffer{}, done: make(chan struct{})}
	cmd.Stderr = h.stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	go func() { _ = cmd.Wait(); close(h.done) }()
	t.Cleanup(func() {
		_ = cmd.Process.Signal(os.Interrupt)
		select {
		case <-h.done:
		case <-time.After(10 * time.Second):
			_ = cmd.Process.Kill()
			<-h.done
		}
	})
	for i := 0; i < 200; i++ {
		c, err := net.Dial("tcp", addr)
		if err == nil {
			c.Close()
			return h
		}
		select {
		case <-h.done:
			t.Fatalf("the http server ended; stderr:\n%s", h.stderr.String())
		case <-time.After(25 * time.Millisecond):
		}
	}
	t.Fatalf("the http server does not listen; stderr:\n%s", h.stderr.String())
	return nil
}

type httpAnswer struct {
	status int
	header http.Header
	body   []byte
	msg    rpcMessage
}

// post sends one JSON-RPC request with the headers.
func (h *httpServer) post(method string, params any, headers map[string]string) httpAnswer {
	h.t.Helper()
	msg := map[string]any{"jsonrpc": "2.0", "id": 1, "method": method}
	if params != nil {
		msg["params"] = params
	}
	b, _ := json.Marshal(msg)
	req, err := http.NewRequest("POST", h.url, bytes.NewReader(b))
	if err != nil {
		h.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	req.Header.Set("MCP-Protocol-Version", "2025-06-18")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	client := &http.Client{Timeout: 150 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		h.t.Fatalf("POST %s: %v", method, err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	a := httpAnswer{status: resp.StatusCode, header: resp.Header, body: body}
	payload := body
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		payload = nil
		for _, l := range strings.Split(string(body), "\n") {
			if strings.HasPrefix(l, "data:") {
				payload = []byte(strings.TrimSpace(strings.TrimPrefix(l, "data:")))
			}
		}
	}
	if len(bytes.TrimSpace(payload)) > 0 {
		_ = json.Unmarshal(payload, &a.msg)
	}
	return a
}

func initParams() map[string]any {
	return map[string]any{
		"protocolVersion": "2025-06-18",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "aqltest", "version": "0"},
	}
}

// ---------------------------------------------------------------------
// JSON helpers

// objectKeys returns the member names of a JSON object in their order.
func objectKeys(t *testing.T, raw []byte) []string {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(raw))
	tok, err := dec.Token()
	if err != nil || tok != json.Delim('{') {
		t.Fatalf("not a JSON object: %s", raw)
	}
	var keys []string
	for dec.More() {
		k, err := dec.Token()
		if err != nil {
			t.Fatal(err)
		}
		keys = append(keys, k.(string))
		var skip json.RawMessage
		if err := dec.Decode(&skip); err != nil {
			t.Fatal(err)
		}
	}
	return keys
}

// rows returns the records of a read result as raw objects.
func rows(t *testing.T, result string) []json.RawMessage {
	t.Helper()
	var r struct {
		Records []json.RawMessage `json:"records"`
	}
	if err := json.Unmarshal([]byte(result), &r); err != nil {
		t.Fatalf("not a read result: %s", result)
	}
	return r.Records
}

func member(t *testing.T, raw []byte, name string) json.RawMessage {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatalf("not a JSON object: %s", raw)
	}
	return m[name]
}

func jsonString(raw json.RawMessage, s *string) error { return json.Unmarshal(raw, s) }

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

var featureFields = []string{"id", "name", "status", "release", "initiative", "epic", "assigned_to", "product", "start_date", "due_date", "tags", "score", "progress", "description", "created_at", "updated_at", "url"}

var productFields = []string{"key", "name", "product_line", "parent", "description", "created_at", "url"}

const featureFieldList = "id, name, status, release, initiative, epic, assigned_to, product, start_date, due_date, tags, score, progress, description, created_at, updated_at, url"

const featureCustomList = "custom.customer, custom.effort_days, custom.go_live, custom.markets, custom.platforms, custom.priority, custom.release_notes, custom.reviewers, custom.value_score"
