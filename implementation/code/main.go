// generated from spec: aha-aql.spec.md sha256:3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd

// Command mcp-server-aha-aql is an MCP server for the Aha! product
// management service. A language model works with Aha! through one query
// language, AQL, and two tools: query reads, and execute changes one
// record.
//
// Invocation:
//
//	mcp-server-aha-aql stdio          serve over stdin/stdout
//	mcp-server-aha-aql http           serve over HTTP (default: 127.0.0.1:8080)
//	mcp-server-aha-aql http listen=host:port
//	mcp-server-aha-aql query query=STATEMENT
//	mcp-server-aha-aql execute statement=STATEMENT [dry-run=true]
package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mark3labs/mcp-go/server"
)

// specSHA256 is the SHA-256 of the specification this binary is built from.
const specSHA256 = "3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd"

// serverVersion is set by the build (-ldflags "-X main.serverVersion=...").
var serverVersion = "0.25.0"

func warnLine(s string) { fmt.Fprintln(os.Stderr, s) }

func main() {
	args := os.Args[1:]
	if len(args) > 0 && (args[0] == "--version" || args[0] == "-version") {
		fmt.Printf("mcp-server-aha-aql %s spec:%s\n", serverVersion, specSHA256)
		return
	}
	cfg, serr := loadConfiguration(args, os.Getenv, warnLine)
	if serr != nil {
		fmt.Fprintln(os.Stderr, serr.msg)
		os.Exit(2)
	}
	switch cfg.Mode {
	case "stdio":
		os.Exit(runStdio(cfg))
	case "http":
		os.Exit(runHTTP(cfg))
	default:
		os.Exit(runManual(cfg))
	}
}

func runStdio(cfg *Config) int {
	stateMu.Lock()
	processState = &reqState{acct: *cfg.Account, ek: &exampleKeyState{defaultProduct: cfg.Settings.DefaultProduct}}
	stateMu.Unlock()
	s := newMCPServer(cfg.Settings.ReadOnly)
	if err := server.ServeStdio(s); err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, io.EOF) {
		fmt.Fprintf(os.Stderr, "stdio error: %v\n", err)
		return 1
	}
	return 0
}

func runHTTP(cfg *Config) int {
	s := newMCPServer(cfg.Settings.ReadOnly)
	settings := cfg.Settings
	mcpHTTP := server.NewStreamableHTTPServer(s, server.WithStateLess(true), server.WithHTTPContextFunc(httpContext))
	mux := http.NewServeMux()
	mux.Handle("/mcp", accountMiddleware(&settings, mcpHTTP))
	ln, err := net.Listen("tcp", settings.Listen)
	if err != nil {
		fmt.Fprintf(os.Stderr, "error: cannot listen on %s: %v\n", settings.Listen, err)
		return 1
	}
	srv := &http.Server{Handler: mux, ReadHeaderTimeout: 30 * time.Second}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()
	errc := make(chan error, 1)
	go func() { errc <- srv.Serve(ln) }()
	fmt.Fprintf(os.Stderr, "mcp-server-aha-aql %s listens on http://%s/mcp\n", serverVersion, ln.Addr())
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
		return 0
	case err := <-errc:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			fmt.Fprintf(os.Stderr, "error: http server: %v\n", err)
			return 1
		}
		return 0
	}
}

// runManual is manual-mode.
func runManual(cfg *Config) int {
	word := cfg.Word
	key := "query"
	if word == "execute" {
		key = "statement"
	}
	st := cfg.Settings
	if !st.HasStatement {
		fmt.Fprintf(os.Stderr, "error: %s needs %s=STATEMENT, or %s=- to read the statement from standard input\n", word, key, key)
		return 2
	}
	stmt := st.Statement
	if stmt == "-" {
		b, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintln(os.Stderr, "error: standard input cannot be read")
			return 2
		}
		stmt = string(b)
	}
	if word == "execute" && st.ReadOnly {
		fmt.Fprintln(os.Stderr, "error: execute is not available, because read-only is true (option read-only or variable AHA_READ_ONLY)")
		return 2
	}
	sess := newSession(*cfg.Account, &exampleKeyState{defaultProduct: st.DefaultProduct})
	var text string
	var aerr *AqlError
	if word == "query" {
		text, aerr = runQuery(sess, map[string]any{"query": stmt})
	} else {
		text, _, aerr = runExecute(sess, map[string]any{"statement": stmt}, st.DryRun)
	}
	if aerr != nil {
		fmt.Fprintln(os.Stderr, "error: "+aerr.Msg)
		return 1
	}
	fmt.Println(text)
	return 0
}
