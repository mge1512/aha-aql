// generated from spec: aha-aql.spec.md sha256:3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd

package main

// The tools query and execute, tool-registration, request-account and the
// two transports.

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

const queryDescription = `Read from Aha! with one AQL statement.
Start with: SELECT key, name FROM products. Most other lists need a product key.
DESCRIBE lists the entities; DESCRIBE features lists the fields of features.
A workspace or project is a product; a milestone or version is a release; an objective is a goal.
Search by word: SELECT id, name FROM features WHERE product = '{KEY}' AND name CONTAINS 'word'
In name and description: SELECT id, name FROM features WHERE release = '{KEY}-R-3' AND (name CONTAINS 'word' OR description CONTAINS 'word')
Search in all products: SELECT id, name FROM features WHERE name MATCH 'word'
SELECT fields FROM entity [JOIN entity ON a.field = b.field] [WHERE field = 'value' [AND ...]] [GROUP BY field [HAVING COUNT(*) > 1]] [ORDER BY field [DESC]] [LIMIT n]
DESCRIBE entity
Entities: {ENTITIES}.
id is the reference number of a record, for example '{KEY}-23'.
Filter by parent: product = '{KEY}', release = '{KEY}-R-3', feature = '{KEY}-23', initiative = '{KEY}-S-1'.
Two entities: SELECT f.name, r.name FROM features f JOIN releases r ON f.release = r.id WHERE f.product = '{KEY}'
A list from another entity: SELECT name FROM features WHERE release IN (SELECT id FROM releases WHERE product = '{KEY}' AND parking_lot = false)
Other conditions: !=, <, >, CONTAINS 'text', IS NULL. Count with COUNT(*).
Custom fields are written custom.key. DESCRIBE entity lists them.
Text goes in single quotes. Write an apostrophe inside text twice: 'Year''s end'.
Examples:
SELECT id, name, status FROM features WHERE release = '{KEY}-R-3'
SELECT status, COUNT(*) FROM features WHERE product = '{KEY}' GROUP BY status
SELECT id, name, release_date FROM releases WHERE product = '{KEY}' AND parking_lot = false ORDER BY release_date
SELECT name FROM statuses WHERE product = '{KEY}' AND entity = 'features'
SELECT email FROM me
`

const executeDescription = `Change ONE record in Aha! with one AQL statement. Three forms:
INSERT INTO entity (parent, field, ...) VALUES ('parent id', 'value', ...)
UPDATE entity SET field = 'value', ... WHERE id = 'id'
DELETE FROM entity WHERE id = 'id'
parent is the record the new one belongs to: a release for features and epics, a product for releases, initiatives, goals and ideas, a feature for requirements, any record for comments.
Text and apostrophes as in query. DESCRIBE entity in query lists the field names.
Examples:
INSERT INTO features (parent, name) VALUES ('{KEY}-R-3', 'Export to CSV')
UPDATE features SET status = 'In design', assigned_to = 'me' WHERE id = '{KEY}-23'
INSERT INTO comments (parent, body) VALUES ('{KEY}-23', 'It''s ready.')
`

const serverInstructions = `This server reads and changes records of one Aha! account with AQL, a small SQL dialect.
The tool query reads (SELECT, DESCRIBE). The tool execute, when the tool list has it, changes one record (INSERT, UPDATE, DELETE).
Start with SELECT key, name FROM products, then DESCRIBE an entity for its field names.
Most error messages show what to write instead; then send the corrected statement.
`

const startPrompt = `Use the tool query of the Aha! server, with one AQL statement in each call.
1. SELECT key, name FROM products
2. DESCRIBE features lists the fields of features; DESCRIBE alone lists the entities.
3. SELECT id, name, status FROM features WHERE product = '{KEY}'
Search by word: SELECT id, name FROM features WHERE product = '{KEY}' AND name CONTAINS 'word'
A workspace or project is a product; a milestone or version is a release; an objective is a goal.
Most error messages show what to write instead; then send the corrected statement.
`

func queryDesc() string {
	return strings.ReplaceAll(queryDescription, "{ENTITIES}", strings.Join(entityNames(), ", "))
}

// reqState is the Account and the ExampleKey state of a request.
type reqState struct {
	acct Account
	ek   *exampleKeyState
}

type ctxKey struct{}

var (
	processState *reqState
	stateMu      sync.Mutex
)

func stateFrom(ctx context.Context) *reqState {
	if st, ok := ctx.Value(ctxKey{}).(*reqState); ok && st != nil {
		return st
	}
	stateMu.Lock()
	defer stateMu.Unlock()
	return processState
}

// ---------------------------------------------------------------------
// The tools as functions, for MCP and for manual mode.

// runQuery is the tool query.
func runQuery(s *Session, args map[string]any) (string, *AqlError) {
	var unknown []string
	for k := range args {
		if k != "query" {
			unknown = append(unknown, k)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return "", aqlErr("bad_args", s.msgA02("query", "query", unknown))
	}
	q, ok := args["query"].(string)
	if !ok || strings.TrimSpace(q) == "" {
		return "", aqlErr("bad_args", "query parameter is required: one AQL statement. Example: "+s.example(entityByName("features")))
	}
	st, err := resolveStatement(s, q, true)
	if err != nil {
		return "", err
	}
	switch x := st.(type) {
	case *DescribeStmt:
		o, err := s.describe(x)
		if err != nil {
			return "", err
		}
		return jsonText(o), nil
	case *ReadStmt:
		res, err := s.readStatement(x)
		if err != nil {
			return "", err
		}
		return jsonText(res.object()), nil
	}
	return "", aqlErr("syntax", "the statement cannot be read")
}

type execLog struct {
	op, entity, id string
}

// runExecute is the tool execute.
func runExecute(s *Session, args map[string]any, dryRun bool) (string, *execLog, *AqlError) {
	lg := &execLog{op: "none", entity: "none", id: "none"}
	var unknown []string
	for k := range args {
		if k != "statement" {
			unknown = append(unknown, k)
		}
	}
	if len(unknown) > 0 {
		return "", lg, aqlErr("bad_args", s.msgA02("execute", "statement", unknown))
	}
	q, ok := args["statement"].(string)
	if !ok || strings.TrimSpace(q) == "" {
		return "", lg, aqlErr("bad_args", "statement parameter is required: one INSERT, UPDATE or DELETE statement")
	}
	st, err := resolveStatement(s, q, false)
	if err != nil {
		return "", lg, err
	}
	ws := st.(*WriteStmt)
	lg.op, lg.entity = ws.Op, ws.Entity.Name
	idText := ""
	if ws.Op != "insert" {
		idText = strings.TrimSpace(ws.ID.text())
	}
	if idText != "" && (isRefNum(idText) || isNumericID(idText) || reKey.MatchString(idText)) {
		lg.id = strings.ToUpper(idText)
	}
	var res *WriteResult
	switch ws.Op {
	case "insert":
		res, err = s.insert(ws, dryRun)
	case "update":
		res, err = s.update(ws, dryRun)
	default:
		res, err = s.delete(ws, dryRun)
	}
	if err != nil {
		return "", lg, err
	}
	if ws.Op == "insert" && res.ID != "" {
		lg.id = res.ID
	}
	return jsonText(res.object()), lg, nil
}

func logExecute(acct Account, lg *execLog, err *AqlError) {
	result := "ok"
	if err != nil {
		result = err.Kind
	}
	fmt.Fprintf(os.Stderr, "%s execute account=%s op=%s entity=%s id=%s result=%s\n",
		time.Now().UTC().Format("2006-01-02T15:04:05Z"), acct.Subdomain, lg.op, lg.entity, lg.id, result)
}

// guarded turns a panic of a handler into a JSON-RPC error and an error
// log line with a timestamp.
func guarded(h server.ToolHandlerFunc) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (res *mcp.CallToolResult, err error) {
		defer func() {
			if p := recover(); p != nil {
				fmt.Fprintf(os.Stderr, "%s internal error: tool %s: %v\n", time.Now().UTC().Format(time.RFC3339), req.Params.Name, p)
				res, err = nil, errors.New("internal error of the server")
			}
		}()
		return h(ctx, req)
	}
}

func toolResult(text string, err *AqlError) *mcp.CallToolResult {
	if err != nil {
		return mcp.NewToolResultError(err.Msg)
	}
	return mcp.NewToolResultText(text)
}

// newMCPServer is tool-registration.
func newMCPServer(readOnly bool) *server.MCPServer {
	hooks := &server.Hooks{}
	hooks.AddAfterListTools(func(ctx context.Context, id any, msg *mcp.ListToolsRequest, result *mcp.ListToolsResult) {
		st := stateFrom(ctx)
		if st == nil {
			return
		}
		s := newSession(st.acct, st.ek)
		tools := make([]mcp.Tool, len(result.Tools))
		for i, t := range result.Tools {
			t.Description = s.withKey(t.Description)
			tools[i] = t
		}
		result.Tools = tools
	})
	s := server.NewMCPServer("mcp-server-aha-aql", serverVersion,
		server.WithToolCapabilities(false),
		server.WithPromptCapabilities(false),
		server.WithInstructions(serverInstructions),
		server.WithHooks(hooks),
	)
	s.AddTool(mcp.NewTool("query",
		mcp.WithDescription(queryDesc()),
		mcp.WithString("query", mcp.Required(), mcp.Description("One AQL statement")),
		mcp.WithReadOnlyHintAnnotation(true),
		mcp.WithDestructiveHintAnnotation(false),
		mcp.WithIdempotentHintAnnotation(true),
		mcp.WithOpenWorldHintAnnotation(true),
	), guarded(func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		st := stateFrom(ctx)
		sess := newSession(st.acct, st.ek)
		text, err := runQuery(sess, req.GetArguments())
		return toolResult(text, err), nil
	}))
	if !readOnly {
		s.AddTool(mcp.NewTool("execute",
			mcp.WithDescription(executeDescription),
			mcp.WithString("statement", mcp.Required(), mcp.Description("One AQL statement")),
			mcp.WithReadOnlyHintAnnotation(false),
			mcp.WithDestructiveHintAnnotation(true),
			mcp.WithIdempotentHintAnnotation(false),
			mcp.WithOpenWorldHintAnnotation(true),
		), guarded(func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			st := stateFrom(ctx)
			sess := newSession(st.acct, st.ek)
			text, lg, err := runExecute(sess, req.GetArguments(), false)
			logExecute(st.acct, lg, err)
			return toolResult(text, err), nil
		}))
	}
	s.AddPrompt(mcp.NewPrompt("start", mcp.WithPromptDescription("How to start with AQL")),
		func(ctx context.Context, req mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
			st := stateFrom(ctx)
			sess := newSession(st.acct, st.ek)
			text := sess.withKey(startPrompt)
			return mcp.NewGetPromptResult("How to start with AQL", []mcp.PromptMessage{
				mcp.NewPromptMessage(mcp.RoleUser, mcp.NewTextContent(text)),
			}), nil
		})
	return s
}

// ---------------------------------------------------------------------
// request-account (http mode)

func refuseHTTP(w http.ResponseWriter, status int, text string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	o := newObj()
	o.Set("jsonrpc", "2.0")
	o.Set("id", nil)
	e := newObj()
	e.Set("code", -32600)
	e.Set("message", text)
	o.Set("error", e)
	fmt.Fprint(w, jsonText(o))
}

// accountOf checks the headers of a request (steps 3 to 8).
func accountOf(r *http.Request, settings *Settings) (*Account, int, string) {
	if _, ok := r.Header["Origin"]; ok {
		return nil, http.StatusForbidden, "requests from a web page are not accepted"
	}
	key := r.Header.Get("Aha-Api-Key")
	if !validCredential(key) {
		return nil, http.StatusBadRequest, "no credential. Send the header Aha-Api-Key with an Aha! API key"
	}
	sub := ""
	if _, ok := r.Header["Aha-Subdomain"]; ok {
		sub = strings.ToLower(r.Header.Get("Aha-Subdomain"))
		if !reSubdomain.MatchString(sub) {
			return nil, http.StatusBadRequest, "Aha-Subdomain must be the account name before .aha.io"
		}
		if settings.Subdomain != "" && sub != settings.Subdomain {
			return nil, http.StatusForbidden, "this server works with one Aha! account only"
		}
	}
	if sub == "" {
		sub = settings.Subdomain
	}
	if sub == "" {
		return nil, http.StatusBadRequest, "no Aha! account. Send the header Aha-Subdomain"
	}
	return &Account{Subdomain: sub, Credential: key}, 0, ""
}

// noSessionWriter removes the header Mcp-Session-Id from every answer.
type noSessionWriter struct {
	http.ResponseWriter
	wrote bool
}

func (w *noSessionWriter) WriteHeader(code int) {
	w.ResponseWriter.Header().Del("Mcp-Session-Id")
	w.wrote = true
	w.ResponseWriter.WriteHeader(code)
}

func (w *noSessionWriter) Write(b []byte) (int, error) {
	if !w.wrote {
		w.WriteHeader(http.StatusOK)
	}
	return w.ResponseWriter.Write(b)
}

func (w *noSessionWriter) Flush() {
	if f, ok := w.ResponseWriter.(http.Flusher); ok {
		if !w.wrote {
			w.WriteHeader(http.StatusOK)
		}
		f.Flush()
	}
}

type acctKey struct{}

func accountMiddleware(settings *Settings, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		acct, status, text := accountOf(r, settings)
		if acct == nil {
			refuseHTTP(w, status, text)
			return
		}
		r.Header.Del("Mcp-Session-Id")
		st := &reqState{acct: *acct, ek: &exampleKeyState{defaultProduct: settings.DefaultProduct}}
		r = r.WithContext(context.WithValue(r.Context(), acctKey{}, st))
		next.ServeHTTP(&noSessionWriter{ResponseWriter: w}, r)
	})
}

func httpContext(ctx context.Context, r *http.Request) context.Context {
	if st, ok := r.Context().Value(acctKey{}).(*reqState); ok {
		return context.WithValue(ctx, ctxKey{}, st)
	}
	return ctx
}
