// generated from spec: aha-aql.spec.md sha256:3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd
// tests by: claude-opus-5-5

package aqltest

// FakeAha: the test double of the INTERFACES section. It is the HTTPS proxy
// of the test. It opens the tunnel that the server asks for with CONNECT,
// ends TLS inside it with a certificate for example.aha.io that the
// certificate authority of the test has signed, and answers the requests of
// the Aha! REST API from memory with the fixture account.

import (
	"bufio"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"fmt"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

type obj = map[string]any

type apiCall struct {
	Method string
	Path   string
	Query  url.Values
	Header http.Header
	Body   string
	At     time.Time
}

type connectReq struct {
	Target string
	Header http.Header
}

type override struct {
	method    string
	path      string
	times     int // remaining; -1 for always
	status    int
	header    map[string]string
	resetIn   int // when >0: X-Ratelimit-Reset = now + resetIn
	body      string
	noAnswer  bool
	hasStatus bool
}

type fakeAha struct {
	t          *testing.T
	ln         net.Listener
	addr       string
	caFile     string
	otherCA    string
	tlsCfg     *tls.Config
	httpSrv    *http.Server
	tunnels    *chanListener
	closed     chan struct{}
	closeOnce  sync.Once
	mu         sync.Mutex
	calls      []apiCall
	connects   []connectReq
	refuse     bool
	omitCustom bool
	overrides  []*override
	store      map[string][]obj // kind -> records
	defs       []obj
	options    map[string][]string
	workflows  []obj
	nextNum    int
}

// chanListener hands tunneled TLS connections to an http.Server.
type chanListener struct {
	ch     chan net.Conn
	closed chan struct{}
	once   sync.Once
	addr   net.Addr
}

func (l *chanListener) Accept() (net.Conn, error) {
	select {
	case c := <-l.ch:
		return c, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}
func (l *chanListener) Close() error   { l.once.Do(func() { close(l.closed) }); return nil }
func (l *chanListener) Addr() net.Addr { return l.addr }

// bufConn is a connection whose first bytes may already be in a reader.
type bufConn struct {
	net.Conn
	r *bufio.Reader
}

func (c *bufConn) Read(p []byte) (int, error) { return c.r.Read(p) }

func makeCA(t *testing.T, cn string) (*x509.Certificate, *ecdsa.PrivateKey, []byte) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(time.Now().UnixNano()),
		Subject:               pkix.Name{CommonName: cn},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(24 * time.Hour),
		IsCA:                  true,
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, _ := x509.ParseCertificate(der)
	return cert, key, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
}

// writeSandboxFile writes a file and checks that it lies in the sandbox.
func writeSandboxFile(t *testing.T, sandbox, name string, data []byte, perm os.FileMode) string {
	t.Helper()
	p := filepath.Join(sandbox, name)
	rel, err := filepath.Rel(sandbox, p)
	if err != nil || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
		t.Fatalf("refusing to write outside the sandbox: %s", p)
	}
	if err := os.WriteFile(p, data, perm); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(p, perm); err != nil {
		t.Fatal(err)
	}
	return p
}

func newFake(t *testing.T) *fakeAha {
	t.Helper()
	needFake(t)
	dir := t.TempDir()
	caCert, caKey, caPEM := makeCA(t, "aqltest CA")
	_, _, otherPEM := makeCA(t, "aqltest other CA")
	leafKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	leafTmpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano() + 1),
		Subject:      pkix.Name{CommonName: "example.aha.io"},
		DNSNames:     []string{"example.aha.io"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
		ExtKeyUsage:  []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
	}
	leafDER, err := x509.CreateCertificate(rand.Reader, leafTmpl, caCert, &leafKey.PublicKey, caKey)
	if err != nil {
		t.Fatal(err)
	}
	f := &fakeAha{
		t:       t,
		caFile:  writeSandboxFile(t, dir, "ca.pem", caPEM, 0o600),
		otherCA: writeSandboxFile(t, dir, "other-ca.pem", otherPEM, 0o600),
		tlsCfg: &tls.Config{Certificates: []tls.Certificate{{
			Certificate: [][]byte{leafDER},
			PrivateKey:  leafKey,
		}}},
		closed:  make(chan struct{}),
		options: map[string][]string{},
		nextNum: 800,
	}
	f.loadFixture()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	f.ln = ln
	f.addr = ln.Addr().String()
	f.tunnels = &chanListener{ch: make(chan net.Conn), closed: make(chan struct{}), addr: ln.Addr()}
	f.httpSrv = &http.Server{Handler: http.HandlerFunc(f.serveAPI), ErrorLog: nil}
	go func() { _ = f.httpSrv.Serve(f.tunnels) }()
	go f.acceptLoop()
	t.Cleanup(f.close)
	return f
}

func (f *fakeAha) close() {
	f.closeOnce.Do(func() {
		close(f.closed)
		f.ln.Close()
		f.tunnels.Close()
		f.httpSrv.Close()
	})
}

func (f *fakeAha) acceptLoop() {
	for {
		c, err := f.ln.Accept()
		if err != nil {
			return
		}
		go f.handleProxy(c)
	}
}

func (f *fakeAha) handleProxy(c net.Conn) {
	br := bufio.NewReader(c)
	req, err := http.ReadRequest(br)
	if err != nil {
		c.Close()
		return
	}
	f.mu.Lock()
	f.connects = append(f.connects, connectReq{Target: req.Host, Header: req.Header.Clone()})
	refuse := f.refuse
	f.mu.Unlock()
	if req.Method != http.MethodConnect {
		io.WriteString(c, "HTTP/1.1 405 Method Not Allowed\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
		c.Close()
		return
	}
	if refuse || req.Host != "example.aha.io:443" {
		io.WriteString(c, "HTTP/1.1 403 Forbidden\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
		c.Close()
		return
	}
	io.WriteString(c, "HTTP/1.1 200 Connection established\r\n\r\n")
	tc := tls.Server(&bufConn{Conn: c, r: br}, f.tlsCfg)
	select {
	case f.tunnels.ch <- tc:
	case <-f.closed:
		c.Close()
	}
}

// env gives the environment of a server process that uses FakeAha.
func (f *fakeAha) env(t *testing.T, extra ...string) []string {
	e := append(baseEnv(t), "HTTPS_PROXY=http://"+f.addr, "SSL_CERT_FILE="+f.caFile)
	return append(e, extra...)
}

// stdioEnv is the environment of the examples: the fixture Account in the
// variables of the process.
func (f *fakeAha) stdioEnv(t *testing.T, extra ...string) []string {
	return f.env(t, append([]string{"AHA_SUBDOMAIN=example", "AHA_API_KEY=fixture-key"}, extra...)...)
}

func (f *fakeAha) reset() {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = nil
	f.connects = nil
}

func (f *fakeAha) getCalls() []apiCall {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]apiCall(nil), f.calls...)
}

func (f *fakeAha) getConnects() []connectReq {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]connectReq(nil), f.connects...)
}

// callList gives "METHOD path" for every recorded call.
func (f *fakeAha) callList() []string {
	var out []string
	for _, c := range f.getCalls() {
		out = append(out, c.Method+" "+c.Path)
	}
	return out
}

func (f *fakeAha) countCalls(method, path string) int {
	n := 0
	for _, c := range f.getCalls() {
		if c.Method == method && c.Path == path {
			n++
		}
	}
	return n
}

func (f *fakeAha) writeCalls() int {
	n := 0
	for _, c := range f.getCalls() {
		if c.Method == "POST" || c.Method == "PUT" || c.Method == "DELETE" {
			n++
		}
	}
	return n
}

func (f *fakeAha) expectCalls(t *testing.T, want ...string) {
	t.Helper()
	got := f.callList()
	if !equalStrings(got, want) {
		t.Errorf("FakeAha calls are %q, want %q", got, want)
	}
}

func (f *fakeAha) expectNoWrite(t *testing.T) {
	t.Helper()
	if n := f.writeCalls(); n != 0 {
		t.Errorf("FakeAha recorded %d write requests: %q", n, f.callList())
	}
}

func (f *fakeAha) addOverride(o *override) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.overrides = append(f.overrides, o)
}

func (f *fakeAha) setRefuse(v bool) {
	f.mu.Lock()
	f.refuse = v
	f.mu.Unlock()
}

func (f *fakeAha) setOmitCustom(v bool) {
	f.mu.Lock()
	f.omitCustom = v
	f.mu.Unlock()
}

func (f *fakeAha) addDefinition(id, key, name, typ, recordType string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.defs = append(f.defs, obj{"id": id, "key": key, "name": name, "type": typ, "custom_fieldable_type": recordType})
}

// setCustom sets one custom value entry of a record.
func (f *fakeAha) setCustom(kind, ref string, entry obj) {
	f.mu.Lock()
	defer f.mu.Unlock()
	rec := f.find(kind, ref)
	cf, _ := rec["custom_fields"].([]any)
	rec["custom_fields"] = append(cf, entry)
}

// ---------------------------------------------------------------------
// Fixture account

const (
	demoID  = "7000000000000000001"
	otherID = "7000000000000000002"
	meID    = "7000000000000000900"
	user2ID = "7000000000000000901"
)

func userObj(id string) obj {
	if id == meID {
		return obj{"id": meID, "name": "Test User", "email": "test.user@example.com", "created_at": "2025-01-10T09:00:00.000Z"}
	}
	return obj{"id": user2ID, "name": "Second User", "email": "second.user@example.com", "created_at": "2025-03-04T09:00:00.000Z"}
}

func ws(name string) obj {
	return obj{"id": "ws-" + strings.ToLower(strings.ReplaceAll(name, " ", "-")), "name": name}
}

func entry(key, name, typ string, value any) obj {
	return obj{"key": key, "name": name, "type": typ, "value": value}
}

func usersEntry(ids ...string) obj {
	var vals, emails []any
	var full []any
	for _, id := range ids {
		u := userObj(id)
		vals = append(vals, id)
		emails = append(emails, u["email"])
		full = append(full, obj{"id": id, "name": u["name"], "email": u["email"]})
	}
	return obj{"key": "reviewers", "name": "Reviewers", "type": "array", "value": vals, "email_value": emails, "full_value": full}
}

func (f *fakeAha) productRec(key, id, name string) obj {
	return obj{
		"id": id, "reference_prefix": key, "name": name, "product_line": false, "parent_id": nil,
		"description":                   obj{"id": id + "9", "body": "<p>The " + name + ".</p>"},
		"created_at":                    "2025-12-01T10:00:00.000Z",
		"url":                           "https://example.aha.io/products/" + key,
		"custom_fields":                 []any{},
		"feature_workflow":              obj{"id": "401"},
		"epic_workflow":                 obj{"id": "401"},
		"requirement_workflow":          obj{"id": "401"},
		"release_workflow":              obj{"id": "402"},
		"initiative_workflow":           obj{"id": "403"},
		"strategic_imperative_workflow": obj{"id": "404"},
		"idea_workflow":                 obj{"id": "405"},
	}
}

func (f *fakeAha) releaseRec(key, pid string, n int, name, date string, parking bool) obj {
	r := obj{
		"id": fmt.Sprintf("70000000000002%02d%03d", len(key), n), "reference_num": fmt.Sprintf("%s-R-%d", key, n), "name": name,
		"start_date": nil, "workflow_status": ws("Planned"), "released": false, "product_id": pid,
		"progress": 0, "theme": obj{"body": "<p>" + name + " theme</p>"}, "created_at": "2026-01-05T10:00:00.000Z",
		"url": fmt.Sprintf("https://example.aha.io/releases/%s-R-%d", key, n), "custom_fields": []any{},
		"_product": key,
	}
	if date != "" {
		r["release_date"] = date
	} else {
		r["release_date"] = nil
	}
	if parking {
		r["parking_lot"] = true
	}
	return r
}

func (f *fakeAha) featureRec(key, pid string, n int, name, status, rel, ini, assignee string) obj {
	r := obj{
		"id": fmt.Sprintf("70000000000001%02d%03d", len(key), n), "reference_num": fmt.Sprintf("%s-%d", key, n), "name": name,
		"workflow_status": ws(status), "release_reference_num": rel, "epic_reference_num": nil,
		"product_id": pid, "start_date": nil, "due_date": nil, "tags": []any{}, "score": n * 10, "progress": 0,
		"description": obj{"id": "6" + pid[1:], "body": "<p>About " + name + ".</p>"},
		"created_at":  "2026-02-01T08:00:00.000Z", "updated_at": "2026-02-03T23:30:00.000Z",
		"url":           fmt.Sprintf("https://example.aha.io/features/%s-%d", key, n),
		"custom_fields": []any{}, "_product": key, "_release": rel,
	}
	if ini != "" {
		r["initiative_reference_num"] = ini
		r["_initiative"] = ini
	} else {
		r["initiative_reference_num"] = nil
	}
	if assignee != "" {
		r["assigned_to_user"] = userObj(assignee)
	} else {
		r["assigned_to_user"] = nil
	}
	return r
}

func (f *fakeAha) loadFixture() {
	f.store = map[string][]obj{}
	f.store["products"] = []obj{f.productRec("DEMO", demoID, "Demo Product"), f.productRec("OTHER", otherID, "Other Product")}
	f.store["products"][0]["custom_fields"] = []any{entry("cost_center", "Cost center", "string", "CC-100")}
	f.store["users"] = []obj{userObj(meID), userObj(user2ID)}
	f.store["releases"] = []obj{
		f.releaseRec("DEMO", demoID, 1, "What's next", "", true),
		f.releaseRec("DEMO", demoID, 2, "Spring release", "2026-03-31", false),
		f.releaseRec("DEMO", demoID, 3, "Summer release", "2026-06-30", false),
		f.releaseRec("DEMO", demoID, 4, "Rider's cup release", "2026-12-15", false),
	}
	f.store["releases"][2]["custom_fields"] = []any{entry("budget_owner", "Budget owner", "string", "Finance")}
	feats := []obj{
		f.featureRec("DEMO", demoID, 1, "CSV export", "In design", "DEMO-R-2", "", meID),
		f.featureRec("DEMO", demoID, 2, "Offline maps", "Under consideration", "DEMO-R-2", "", ""),
		f.featureRec("DEMO", demoID, 3, "Live dashboard", "In development", "DEMO-R-3", "DEMO-S-1", ""),
		f.featureRec("DEMO", demoID, 4, "Live video feed", "Under consideration", "DEMO-R-3", "DEMO-S-1", ""),
		f.featureRec("DEMO", demoID, 5, "Rider's handbook", "Shipped", "DEMO-R-3", "", ""),
		f.featureRec("DEMO", demoID, 6, "Route planner", "Under consideration", "DEMO-R-1", "", ""),
	}
	feats[0]["updated_at"] = "2026-02-02T08:00:00.000Z"
	feats[0]["description"] = obj{"id": "7000000000000000601", "body": "<p>Export <b>all</b> columns.</p><p>Keep the order.</p>"}
	feats[2]["tags"] = []any{"live", "dashboard"}
	feats[3]["tags"] = []any{"live"}
	feats[0]["custom_fields"] = []any{
		entry("priority", "Priority", "string", "High"),
		entry("customer", "Customer", "string", "Acme"),
		entry("go_live", "Go-live date", "date", "2026-04-15"),
		entry("effort_days", "Effort in days", "number", "12.5"),
		entry("markets", "Markets", "array", []any{"EMEA", "APAC"}),
		usersEntry(user2ID),
		entry("release_notes", "Release notes", "note", "<p>Adds the export.</p><p>See the handbook.</p>"),
		entry("value_score", "Value score", "scorecard", 31),
		entry("business_case", "Business case", "equation", obj{"worksheet": obj{"cells": []any{1, 2}}}),
	}
	feats[1]["custom_fields"] = []any{
		entry("priority", "Priority", "string", "Medium"),
		entry("effort_days", "Effort in days", "number", "8.0"),
	}
	feats[2]["custom_fields"] = []any{
		entry("priority", "Priority", "string", "High"),
		entry("customer", "Customer", "string", "Globex"),
		entry("go_live", "Go-live date", "date", "2026-07-01"),
		entry("effort_days", "Effort in days", "number", "3.0"),
		entry("markets", "Markets", "array", []any{"EMEA"}),
		usersEntry(meID, user2ID),
	}
	f.store["features"] = feats
	f.store["initiatives"] = []obj{{
		"id": "7000000000000000301", "reference_num": "DEMO-S-1", "name": "Live coverage", "workflow_status": ws("In progress"),
		"product_id": demoID, "start_date": nil, "end_date": nil, "progress": 0, "value": 5, "effort": 3, "color": "#00ff00",
		"presented": true, "description": obj{"body": "<p>Live.</p>"}, "created_at": "2026-01-02T10:00:00.000Z",
		"updated_at": "2026-01-03T10:00:00.000Z", "url": "https://example.aha.io/initiatives/DEMO-S-1", "custom_fields": []any{}, "_product": "DEMO",
	}}
	goal := func(id, ref, name, metric, status, key, pid string) obj {
		return obj{
			"id": id, "reference_num": ref, "name": name,
			"success_metric": obj{"name": metric, "workflow_status": ws(status)},
			"product_id":     pid, "progress": 10, "value": 1, "effort": 2, "description": obj{"body": "<p>" + name + "</p>"},
			"created_at": "2026-01-02T10:00:00.000Z", "updated_at": "2026-01-03T10:00:00.000Z",
			"url": "https://example.aha.io/strategic_imperatives/" + ref, "custom_fields": []any{}, "_product": key,
		}
	}
	f.store["goals"] = []obj{
		goal("7000000000000000401", "DEMO-G-1", "Grow the audience", "Monthly viewers", "On track", "DEMO", demoID),
		goal("7000000000000000402", "OTHER-G-1", "Other goal", "Not defined yet", "Not started", "OTHER", otherID),
	}
	f.store["requirements"] = []obj{{
		"id": "7000000000000000501", "reference_num": "DEMO-1-1", "name": "Column selection", "workflow_status": ws("Under consideration"),
		"feature": obj{"id": "70000000000001040001", "reference_num": "DEMO-1", "name": "CSV export"}, "assigned_to_user": nil,
		"original_estimate": nil, "work_done": nil, "description": obj{"body": "<p>Columns.</p>"}, "created_at": "2026-02-05T10:00:00.000Z",
		"url": "https://example.aha.io/requirements/DEMO-1-1", "custom_fields": []any{}, "_product": "DEMO", "_feature": "DEMO-1",
	}}
	f.store["epics"] = []obj{{
		"id": "7000000000000000201", "reference_num": "DEMO-E-1", "name": "Race day", "workflow_status": ws("In design"),
		"release":                  obj{"id": "70000000000002040003", "reference_num": "DEMO-R-3", "name": "Summer release"},
		"initiative_reference_num": nil, "assigned_to_user": nil, "product_id": demoID, "start_date": nil, "due_date": nil,
		"progress": 0, "description": obj{"body": "<p>Race.</p>"}, "created_at": "2026-01-20T10:00:00.000Z",
		"updated_at": "2026-01-21T10:00:00.000Z", "url": "https://example.aha.io/epics/DEMO-E-1", "custom_fields": []any{},
		"_product": "DEMO", "_release": "DEMO-R-3",
	}}
	f.store["ideas"] = []obj{}
	f.store["comments"] = []obj{{
		"id": "7000000000000000701", "body": "Verified with the provider.",
		"user":        obj{"id": meID, "name": "Test User", "email": "test.user@example.com"},
		"commentable": obj{"url": "https://example.aha.io/features/DEMO-3"},
		"created_at":  "2026-02-10T12:00:00.000Z", "url": "https://example.aha.io/comments/7000000000000000701",
		"_parent": "DEMO-3", "_product": "DEMO",
	}}
	def := func(n int, key, name, typ, rt string) obj {
		return obj{"id": fmt.Sprintf("7000000000000000%03d", n), "key": key, "name": name, "type": "CustomFieldDefinitions::" + typ, "custom_fieldable_type": rt}
	}
	f.defs = []obj{
		def(801, "priority", "Priority", "SelectConstant", "Feature"),
		def(802, "customer", "Customer", "SelectEditable", "Feature"),
		def(803, "go_live", "Go-live date", "DateField", "Feature"),
		def(804, "effort_days", "Effort in days", "NumberField", "Feature"),
		def(805, "markets", "Markets", "SelectMultipleEditable", "Feature"),
		def(806, "platforms", "Platforms", "SelectMultipleConstant", "Feature"),
		def(807, "reviewers", "Reviewers", "Records::UsersField", "Feature"),
		def(808, "release_notes", "Release notes", "NoteField", "Feature"),
		def(809, "value_score", "Value score", "ScorecardField", "Feature"),
		def(810, "business_case", "Business case", "EquationField", "Feature"),
		def(811, "budget_owner", "Budget owner", "TextField", "Release"),
		def(812, "cost_center", "Cost center", "TextField", "Project"),
		def(813, "segment", "Segment", "SelectConstant", "Ideas::Idea"),
	}
	f.options = map[string][]string{
		"7000000000000000801": {"High", "Medium", "Low"},
		"7000000000000000806": {"Web", "iOS", "Android"},
		"7000000000000000802": {"Acme", "Globex"},
		"7000000000000000813": {"Enterprise", "Midmarket"},
	}
	wf := func(id int, statuses ...string) obj {
		var st []any
		for i, s := range statuses {
			st = append(st, obj{"id": fmt.Sprintf("%d%02d", id, i), "name": s, "position": i + 1, "complete": false})
		}
		return obj{"id": id, "name": fmt.Sprintf("Workflow %d", id), "statusable_type": "Feature", "workflow_statuses": st}
	}
	f.workflows = []obj{
		wf(401, "Under consideration", "In design", "Ready to develop", "In development", "Shipped", "Will not implement"),
		wf(402, "Planned", "In progress", "Shipped"),
		wf(403, "Not started", "In progress", "Done"),
		wf(404, "Not started", "On track", "At risk", "Achieved"),
		wf(405, "Needs review", "Planned", "Shipped"),
	}
	f.workflows[1]["statusable_type"] = "Release"
}

// addProduct adds a product with releases and features. The feature n is
// in the release relOf(n).
func (f *fakeAha) addProduct(key string, nReleases, nFeatures int, relOf func(n int) int) {
	f.mu.Lock()
	defer f.mu.Unlock()
	pid := fmt.Sprintf("7000000000000%06d", 10+len(f.store["products"]))
	f.store["products"] = append(f.store["products"], f.productRec(key, pid, key+" Product"))
	for i := 1; i <= nReleases; i++ {
		f.store["releases"] = append(f.store["releases"], f.releaseRec(key, pid, i, fmt.Sprintf("%s release %d", key, i), "2026-09-01", false))
	}
	for n := 1; n <= nFeatures; n++ {
		rel := ""
		if nReleases > 0 {
			rel = fmt.Sprintf("%s-R-%d", key, relOf(n))
		}
		f.store["features"] = append(f.store["features"], f.featureRec(key, pid, n, fmt.Sprintf("%s feature %04d", key, n), "Under consideration", rel, "", ""))
	}
}

// ---------------------------------------------------------------------
// Serving the API

func (f *fakeAha) productByAny(v string) obj {
	for _, p := range f.store["products"] {
		if p["id"] == v || strings.EqualFold(fmt.Sprint(p["reference_prefix"]), v) {
			return p
		}
	}
	return nil
}

func (f *fakeAha) find(kind, ref string) obj {
	for _, r := range f.store[kind] {
		if fmt.Sprint(r["id"]) == ref || strings.EqualFold(fmt.Sprint(r["reference_num"]), ref) {
			return r
		}
	}
	return nil
}

func singular(kind string) string {
	switch kind {
	case "products":
		return "product"
	case "releases":
		return "release"
	case "features":
		return "feature"
	case "epics":
		return "epic"
	case "requirements":
		return "requirement"
	case "initiatives":
		return "initiative"
	case "goals":
		return "goal"
	case "ideas":
		return "idea"
	case "comments":
		return "comment"
	}
	return kind
}

// export gives a copy of a record without internal members. With fields,
// only the named members and id.
func (f *fakeAha) export(rec obj, fields []string, list bool) obj {
	out := obj{}
	want := map[string]bool{}
	for _, fl := range fields {
		want[fl] = true
	}
	for k, v := range rec {
		if strings.HasPrefix(k, "_") || strings.HasSuffix(k, "_workflow") {
			continue
		}
		if list && fields != nil && !want[k] && k != "id" {
			continue
		}
		if list && k == "custom_fields" && (fields == nil || !want[k] || f.omitCustom) {
			continue
		}
		out[k] = v
	}
	if !list {
		if _, ok := out["custom_fields"]; !ok {
			out["custom_fields"] = []any{}
		}
	}
	return out
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	b, _ := json.Marshal(v)
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(b)
}

func (f *fakeAha) serveAPI(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	f.calls = append(f.calls, apiCall{Method: r.Method, Path: strings.TrimPrefix(r.URL.Path, "/api/v1"), Query: r.URL.Query(), Header: r.Header.Clone(), Body: string(body), At: time.Now()})
	var ov *override
	for _, o := range f.overrides {
		if o.method == r.Method && o.path == strings.TrimPrefix(r.URL.Path, "/api/v1") && o.times != 0 {
			if o.times > 0 {
				o.times--
			}
			ov = o
			break
		}
	}
	f.mu.Unlock()
	if r.Host != "example.aha.io" || !strings.HasPrefix(r.URL.Path, "/api/v1/") {
		writeJSON(w, 404, obj{"error": "Not found"})
		return
	}
	if r.Header.Get("Authorization") != "Bearer fixture-key" {
		writeJSON(w, 403, obj{"error": "Forbidden"})
		return
	}
	if ov != nil {
		if ov.noAnswer {
			select {
			case <-r.Context().Done():
			case <-f.closed:
			case <-time.After(120 * time.Second):
			}
			return
		}
		for k, v := range ov.header {
			w.Header().Set(k, v)
		}
		if ov.resetIn > 0 {
			w.Header().Set("X-Ratelimit-Reset", strconv.FormatInt(time.Now().UTC().Unix()+int64(ov.resetIn), 10))
		}
		if ov.hasStatus {
			w.WriteHeader(ov.status)
			io.WriteString(w, ov.body)
			return
		}
	}
	f.mu.Lock()
	status, v := f.route(r.Method, strings.TrimPrefix(r.URL.Path, "/api/v1"), r.URL.Query(), body)
	f.mu.Unlock()
	if v == nil {
		w.WriteHeader(status)
		return
	}
	writeJSON(w, status, v)
}

var notFound = obj{"error": "Record not found"}

func (f *fakeAha) route(method, path string, q url.Values, body []byte) (int, any) {
	seg := strings.Split(strings.Trim(path, "/"), "/")
	switch method {
	case "GET":
		return f.routeGet(seg, q)
	case "POST":
		return f.routeCreate(seg, body)
	case "PUT":
		if len(seg) == 2 {
			return f.routeUpdate(seg[0], seg[1], body)
		}
	case "DELETE":
		if len(seg) == 2 {
			return f.routeDelete(seg[0], seg[1])
		}
		if len(seg) == 4 && seg[0] == "products" {
			if f.productByAny(seg[1]) == nil {
				return 404, notFound
			}
			return f.routeDelete(seg[2], seg[3])
		}
	}
	return 404, notFound
}

func (f *fakeAha) list(name string, recs []obj, q url.Values) (int, any) {
	var fields []string
	if fs := q.Get("fields"); fs != "" {
		fields = strings.Split(fs, ",")
	}
	if s := q.Get("q"); s != "" {
		var kept []obj
		for _, r := range recs {
			if strings.Contains(strings.ToLower(fmt.Sprint(r["name"])), strings.ToLower(s)) {
				kept = append(kept, r)
			}
		}
		recs = kept
	}
	per, _ := strconv.Atoi(q.Get("per_page"))
	if per <= 0 {
		per = 30
	}
	page, _ := strconv.Atoi(q.Get("page"))
	if page <= 0 {
		page = 1
	}
	total := len(recs)
	pages := (total + per - 1) / per
	out := []any{}
	for i := (page - 1) * per; i < page*per && i < total; i++ {
		out = append(out, f.export(recs[i], fields, true))
	}
	return 200, obj{name: out, "pagination": obj{"total_records": total, "total_pages": pages, "current_page": page}}
}

func (f *fakeAha) filter(kind string, keep func(obj) bool) []obj {
	var out []obj
	for _, r := range f.store[kind] {
		if keep(r) {
			out = append(out, r)
		}
	}
	return out
}

func eqf(a any, b string) bool { return a != nil && strings.EqualFold(fmt.Sprint(a), b) }

func (f *fakeAha) routeGet(seg []string, q url.Values) (int, any) {
	switch {
	case len(seg) == 1 && seg[0] == "me":
		return 200, obj{"user": userObj(meID)}
	case len(seg) == 1 && seg[0] == "users":
		return f.list("users", f.store["users"], q)
	case len(seg) == 1 && seg[0] == "products":
		return f.list("products", f.store["products"], q)
	case len(seg) == 1 && seg[0] == "custom_field_definitions":
		out := []any{}
		for _, d := range f.defs {
			out = append(out, d)
		}
		return 200, obj{"custom_field_definitions": out}
	case len(seg) == 3 && seg[0] == "custom_field_definitions" && seg[2] == "options":
		opts, ok := f.options[seg[1]]
		if !ok {
			return 404, notFound
		}
		out := []any{}
		for i, o := range opts {
			out = append(out, obj{"id": fmt.Sprintf("%s%d", seg[1], i), "text": o})
		}
		return 200, obj{"options": out}
	case len(seg) == 1:
		switch seg[0] {
		case "features", "epics", "initiatives", "goals", "ideas":
			return f.list(seg[0], f.store[seg[0]], q)
		}
	case len(seg) == 2 && seg[0] == "products":
		p := f.productByAny(seg[1])
		if p == nil {
			return 404, notFound
		}
		out := f.export(p, nil, false)
		for k, v := range p {
			if strings.HasSuffix(k, "_workflow") {
				out[k] = v
			}
		}
		return 200, obj{"product": out}
	case len(seg) == 2:
		kind := seg[0]
		if _, ok := f.store[kind]; !ok || kind == "users" {
			return 404, notFound
		}
		rec := f.find(kind, seg[1])
		if rec == nil {
			return 404, notFound
		}
		return 200, obj{singular(kind): f.export(rec, nil, false)}
	case len(seg) == 3 && seg[0] == "products":
		p := f.productByAny(seg[1])
		if p == nil {
			return 404, notFound
		}
		key := fmt.Sprint(p["reference_prefix"])
		if seg[2] == "workflows" {
			out := []any{}
			for _, w := range f.workflows {
				out = append(out, w)
			}
			return 200, obj{"workflows": out}
		}
		if seg[2] == "comments" {
			return f.list("comments", f.filter("comments", func(r obj) bool { return eqf(r["_parent"], key) }), q)
		}
		if _, ok := f.store[seg[2]]; !ok {
			return 404, notFound
		}
		return f.list(seg[2], f.filter(seg[2], func(r obj) bool { return eqf(r["_product"], key) }), q)
	case len(seg) == 3:
		parentKind, id, kind := seg[0], seg[1], seg[2]
		parent := f.find(parentKind, id)
		if parent == nil {
			return 404, notFound
		}
		ref := fmt.Sprint(parent["reference_num"])
		var link string
		switch {
		case kind == "comments":
			link = "_parent"
		case parentKind == "releases":
			link = "_release"
		case parentKind == "epics":
			link = "_epic"
		case parentKind == "initiatives":
			link = "_initiative"
		case parentKind == "features" && kind == "requirements":
			link = "_feature"
		default:
			return 404, notFound
		}
		return f.list(kind, f.filter(kind, func(r obj) bool { return eqf(r[link], ref) }), q)
	}
	return 404, notFound
}

func (f *fakeAha) nextRef(kind, prefix, sep string) string {
	max := 0
	for _, r := range f.store[kind] {
		ref := fmt.Sprint(r["reference_num"])
		if strings.HasPrefix(ref, prefix+sep) {
			rest := strings.TrimPrefix(ref, prefix+sep)
			if n, err := strconv.Atoi(rest); err == nil && n > max {
				max = n
			}
		}
	}
	return fmt.Sprintf("%s%s%d", prefix, sep, max+1)
}

func (f *fakeAha) newID() string {
	f.nextNum++
	return fmt.Sprintf("70000000000009%05d", f.nextNum)
}

func (f *fakeAha) routeCreate(seg []string, body []byte) (int, any) {
	if len(seg) != 3 {
		return 404, notFound
	}
	var b map[string]obj
	if err := json.Unmarshal(body, &b); err != nil {
		return 400, obj{"error": "Invalid JSON"}
	}
	kind := seg[2]
	in := b[singular(kind)]
	if in == nil {
		return 400, obj{"error": "Missing " + singular(kind)}
	}
	now := time.Now().UTC().Format("2006-01-02T15:04:05.000Z")
	if seg[0] == "products" {
		p := f.productByAny(seg[1])
		if p == nil {
			return 404, notFound
		}
		key := fmt.Sprint(p["reference_prefix"])
		pid := fmt.Sprint(p["id"])
		var rec obj
		switch kind {
		case "releases":
			ref := f.nextRef("releases", key, "-R-")
			rec = obj{"id": f.newID(), "reference_num": ref, "workflow_status": ws("Planned"), "product_id": pid, "release_date": nil, "custom_fields": []any{}, "_product": key, "created_at": now}
		case "goals":
			sm, ok := in["success_metric"].(map[string]any)
			if !ok {
				return 400, obj{"error": "Required parameter missing: success_metric"}
			}
			if s, _ := sm["name"].(string); s == "" {
				return 400, obj{"error": "Validation failed", "errors": obj{"message": "Success metric cannot be blank"}}
			}
			status := "Not started"
			if s, ok := sm["workflow_status"].(string); ok {
				status = s
			}
			ref := f.nextRef("goals", key, "-G-")
			rec = obj{"id": f.newID(), "reference_num": ref, "product_id": pid, "success_metric": obj{"name": sm["name"], "workflow_status": ws(status)}, "custom_fields": []any{}, "_product": key, "created_at": now}
			delete(in, "success_metric")
		case "initiatives", "ideas":
			sep := "-S-"
			if kind == "ideas" {
				sep = "-I-"
			}
			rec = obj{"id": f.newID(), "reference_num": f.nextRef(kind, key, sep), "product_id": pid, "workflow_status": ws("Not started"), "custom_fields": []any{}, "_product": key, "created_at": now}
		default:
			return 404, notFound
		}
		f.apply(kind, rec, in)
		f.store[kind] = append(f.store[kind], rec)
		return 200, obj{singular(kind): f.export(rec, nil, false)}
	}
	parent := f.find(seg[0], seg[1])
	if parent == nil {
		return 404, notFound
	}
	pref := fmt.Sprint(parent["reference_num"])
	key := fmt.Sprint(parent["_product"])
	var rec obj
	switch {
	case kind == "comments":
		rec = obj{"id": f.newID(), "user": obj{"id": meID, "name": "Test User", "email": "test.user@example.com"},
			"commentable": obj{"url": "https://example.aha.io/" + seg[0] + "/" + pref}, "created_at": now, "_parent": pref, "_product": key}
	case seg[0] == "releases" && kind == "features":
		p := f.productByAny(key)
		rec = f.featureRec(key, fmt.Sprint(p["id"]), 0, "", "Under consideration", pref, "", "")
		rec["reference_num"] = f.nextRef("features", key, "-")
		rec["id"] = f.newID()
		rec["created_at"] = now
		rec["updated_at"] = now
		rec["description"] = nil
	case seg[0] == "releases" && kind == "epics":
		rec = obj{"id": f.newID(), "reference_num": f.nextRef("epics", key, "-E-"), "workflow_status": ws("Under consideration"),
			"release": obj{"reference_num": pref}, "custom_fields": []any{}, "_product": key, "_release": pref, "created_at": now}
	case seg[0] == "features" && kind == "requirements":
		rec = obj{"id": f.newID(), "reference_num": f.nextRef("requirements", pref, "-"), "workflow_status": ws("Under consideration"),
			"feature": obj{"reference_num": pref}, "custom_fields": []any{}, "_product": key, "_feature": pref, "created_at": now}
	default:
		return 404, notFound
	}
	f.apply(kind, rec, in)
	f.store[kind] = append(f.store[kind], rec)
	return 200, obj{singular(kind): f.export(rec, nil, false)}
}

func (f *fakeAha) userBy(v string) obj {
	for _, u := range f.store["users"] {
		if u["id"] == v || strings.EqualFold(fmt.Sprint(u["email"]), v) {
			return u
		}
	}
	return nil
}

func (f *fakeAha) defByKey(key string) obj {
	for _, d := range f.defs {
		if d["key"] == key {
			return d
		}
	}
	return nil
}

// apply sets the members of a request body on a record.
func (f *fakeAha) apply(kind string, rec, in obj) {
	for k, v := range in {
		switch k {
		case "workflow_status":
			if kind == "goals" {
				sm, _ := rec["success_metric"].(obj)
				if sm == nil {
					sm = obj{}
				}
				sm["workflow_status"] = ws(fmt.Sprint(v))
				rec["success_metric"] = sm
			} else {
				rec["workflow_status"] = ws(fmt.Sprint(v))
			}
		case "success_metric":
			// Aha! ignores a new success metric in an update.
		case "assigned_to_user":
			if u := f.userBy(fmt.Sprint(v)); u != nil {
				rec["assigned_to_user"] = u
			}
		case "tags":
			var tags []any
			for _, s := range strings.Split(fmt.Sprint(v), ",") {
				if s = strings.TrimSpace(s); s != "" {
					tags = append(tags, s)
				}
			}
			rec["tags"] = tags
		case "description", "theme":
			rec[k] = obj{"body": v}
		case "release":
			rec["release_reference_num"] = v
			rec["_release"] = v
		case "initiative":
			rec["initiative_reference_num"] = v
			rec["_initiative"] = v
		case "custom_fields":
			m, _ := v.(map[string]any)
			cf, _ := rec["custom_fields"].([]any)
			keys := make([]string, 0, len(m))
			for ck := range m {
				keys = append(keys, ck)
			}
			sort.Strings(keys)
			for _, ck := range keys {
				var kept []any
				for _, e := range cf {
					if e.(map[string]any)["key"] != ck {
						kept = append(kept, e)
					}
				}
				d := f.defByKey(ck)
				name := ck
				if d != nil {
					name = fmt.Sprint(d["name"])
				}
				val := m[ck]
				var e obj
				if d != nil && strings.HasSuffix(fmt.Sprint(d["type"]), "UsersField") {
					var ids []string
					for _, x := range val.([]any) {
						if u := f.userBy(fmt.Sprint(x)); u != nil {
							ids = append(ids, fmt.Sprint(u["id"]))
						}
					}
					e = usersEntry(ids...)
					e["key"], e["name"] = ck, name
				} else {
					e = entry(ck, name, "string", val)
				}
				cf = append(kept, e)
			}
			rec["custom_fields"] = cf
		default:
			rec[k] = v
		}
	}
}

func (f *fakeAha) routeUpdate(kind, id string, body []byte) (int, any) {
	rec := f.find(kind, id)
	if rec == nil {
		return 404, notFound
	}
	var b map[string]obj
	if err := json.Unmarshal(body, &b); err != nil {
		return 400, obj{"error": "Invalid JSON"}
	}
	in := b[singular(kind)]
	if in == nil {
		return 400, obj{"error": "Missing " + singular(kind)}
	}
	if r, ok := in["release"]; ok && f.find("releases", fmt.Sprint(r)) == nil {
		return 404, notFound
	}
	f.apply(kind, rec, in)
	return 200, obj{singular(kind): f.export(rec, nil, false)}
}

func (f *fakeAha) routeDelete(kind, id string) (int, any) {
	recs := f.store[kind]
	for i, r := range recs {
		if fmt.Sprint(r["id"]) == id || strings.EqualFold(fmt.Sprint(r["reference_num"]), id) {
			f.store[kind] = append(recs[:i:i], recs[i+1:]...)
			return 204, nil
		}
	}
	return 404, notFound
}
