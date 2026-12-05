// generated from spec: aha-aql.spec.md sha256:3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd
// tests by: claude-opus-5-5

package aqltest

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"
)

const instructionsText = "This server reads and changes records of one Aha! account with AQL, a small SQL dialect.\n" +
	"The tool query reads (SELECT, DESCRIBE). The tool execute, when the tool list has it, changes one record (INSERT, UPDATE, DELETE).\n" +
	"Start with SELECT key, name FROM products, then DESCRIBE an entity for its field names.\n" +
	"Most error messages show what to write instead; then send the corrected statement.\n"

func toolByName(tools []toolDef, name string) *toolDef {
	for i := range tools {
		if tools[i].Name == name {
			return &tools[i]
		}
	}
	return nil
}

// TestToolRegistration covers tools_without_read_only_mode,
// tools_in_read_only_mode, server_instructions_and_entry_point and
// start_prompt.
func TestToolRegistration(t *testing.T) {
	t.Parallel()
	t.Run("tools_without_read_only_mode", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		s := startStdio(t, f.stdioEnv(t))
		s.initialize()
		tools := s.listTools()
		if len(tools) != 2 {
			t.Fatalf("tools %+v", tools)
		}
		q, e := toolByName(tools, "query"), toolByName(tools, "execute")
		if q == nil || e == nil {
			t.Fatalf("tools %+v", tools)
		}
		if len(q.InputSchema.Properties) != 1 || q.InputSchema.Properties["query"].Type != "string" || q.InputSchema.Properties["query"].Description != "One AQL statement" {
			t.Errorf("parameters of query: %+v", q.InputSchema)
		}
		if len(e.InputSchema.Properties) != 1 || e.InputSchema.Properties["statement"].Type != "string" || e.InputSchema.Properties["statement"].Description != "One AQL statement" {
			t.Errorf("parameters of execute: %+v", e.InputSchema)
		}
		if !equalStrings(q.InputSchema.Required, []string{"query"}) || !equalStrings(e.InputSchema.Required, []string{"statement"}) {
			t.Errorf("required: %v %v", q.InputSchema.Required, e.InputSchema.Required)
		}
		if q.Annotations["readOnlyHint"] != true || q.Annotations["destructiveHint"] != false || q.Annotations["idempotentHint"] != true || q.Annotations["openWorldHint"] != true {
			t.Errorf("annotations of query: %v", q.Annotations)
		}
		if e.Annotations["readOnlyHint"] != false || e.Annotations["destructiveHint"] != true || e.Annotations["idempotentHint"] != false || e.Annotations["openWorldHint"] != true {
			t.Errorf("annotations of execute: %v", e.Annotations)
		}
		if !hasLine(q.Description, "id is the reference number of a record, for example 'PROD-23'.") {
			t.Errorf("description of query:\n%s", q.Description)
		}
		lines := strings.Split(q.Description, "\n")
		iOther, iCustom, iText := -1, -1, -1
		for i, l := range lines {
			switch {
			case strings.HasPrefix(l, "Other conditions:"):
				iOther = i
			case l == "Custom fields are written custom.key. DESCRIBE entity lists them.":
				iCustom = i
			case strings.HasPrefix(l, "Text goes in single quotes."):
				iText = i
			}
		}
		if !(iOther >= 0 && iOther < iCustom && iCustom < iText) {
			t.Errorf("order of lines in the description of query: %d %d %d", iOther, iCustom, iText)
		}
		if !strings.HasSuffix(q.Description, "\n") || !strings.HasPrefix(q.Description, "Read from Aha! with one AQL statement.\n") {
			t.Errorf("description of query does not end with a line break")
		}
		if !strings.HasPrefix(e.Description, "Change ONE record in Aha! with one AQL statement. Three forms:\n") {
			t.Errorf("description of execute:\n%s", e.Description)
		}
		if !hasLine(q.Description, "Entities: products, releases, features, epics, requirements, initiatives, goals, ideas, comments, users, statuses, me.") {
			t.Errorf("entity list of the description")
		}
		// no resource, and the prompt list is start alone
		m := s.request("resources/list", map[string]any{})
		if m.Error == nil {
			var r struct {
				Resources []any `json:"resources"`
			}
			_ = json.Unmarshal(m.Result, &r)
			if len(r.Resources) != 0 {
				t.Errorf("the server offers resources: %s", m.Result)
			}
		}
		// the server answers on EOF with exit code 0
		if code := s.exitCode(); code != 0 {
			t.Errorf("exit code on EOF: %d", code)
		}
	})
	t.Run("tools_in_read_only_mode", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		s := startStdio(t, f.stdioEnv(t, "AHA_READ_ONLY=true"))
		s.initialize()
		tools := s.listTools()
		if len(tools) != 1 || tools[0].Name != "query" {
			t.Errorf("tools %+v", tools)
		}
		if strings.Contains(tools[0].Description, "Change ONE record in Aha!") {
			t.Errorf("description of execute in read-only mode")
		}
		// a call of execute is not possible
		m := s.request("tools/call", map[string]any{"name": "execute", "arguments": map[string]any{"statement": "DELETE FROM features WHERE id = 'DEMO-6'"}})
		if m.Error == nil {
			_, isErr := toolText(t, m.Result)
			if !isErr {
				t.Errorf("execute ran in read-only mode")
			}
		}
		f.expectNoWrite(t)
	})
	t.Run("server_instructions_and_entry_point", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		s := startStdio(t, f.stdioEnv(t, "AHA_DEFAULT_PRODUCT=demo"))
		m := s.initialize()
		var r struct {
			Instructions string `json:"instructions"`
		}
		_ = json.Unmarshal(m.Result, &r)
		if r.Instructions != instructionsText {
			t.Errorf("instructions %q", r.Instructions)
		}
		f.expectCalls(t)
		// A client of the protocol version 2026-07-28 sends no initialize; it
		// asks with server/discover and declares its version in _meta.
		s2 := startStdio(t, f.stdioEnv(t, "AHA_DEFAULT_PRODUCT=demo"))
		d := s2.request("server/discover", map[string]any{"_meta": map[string]any{
			"io.modelcontextprotocol/protocolVersion":    "2026-07-28",
			"io.modelcontextprotocol/clientCapabilities": map[string]any{},
			"io.modelcontextprotocol/clientInfo":         map[string]any{"name": "aqltest", "version": "0"},
		}})
		var dr struct {
			Instructions string `json:"instructions"`
		}
		if d.Error != nil {
			t.Errorf("server/discover: %v", d.Error.Message)
		} else {
			_ = json.Unmarshal(d.Result, &dr)
			if dr.Instructions != instructionsText {
				t.Errorf("instructions of server/discover %q", dr.Instructions)
			}
		}
		f.expectCalls(t)
		q := toolByName(s.listTools(), "query")
		lines := strings.Split(q.Description, "\n")
		if len(lines) < 2 || lines[1] != "Start with: SELECT key, name FROM products. Most other lists need a product key." {
			t.Errorf("second line %q", lines)
		}
		expectLine(t, "description", q.Description, "Search by word: SELECT id, name FROM features WHERE product = 'DEMO' AND name CONTAINS 'word'")
		expectLine(t, "description", q.Description, "In name and description: SELECT id, name FROM features WHERE release = 'DEMO-R-3' AND (name CONTAINS 'word' OR description CONTAINS 'word')")
	})
	t.Run("start_prompt", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		s := startStdio(t, f.stdioEnv(t, "AHA_DEFAULT_PRODUCT=demo"))
		s.initialize()
		m := s.request("prompts/list", map[string]any{})
		var pl struct {
			Prompts []struct {
				Name        string `json:"name"`
				Description string `json:"description"`
				Arguments   []any  `json:"arguments"`
			} `json:"prompts"`
		}
		_ = json.Unmarshal(m.Result, &pl)
		if len(pl.Prompts) != 1 || pl.Prompts[0].Name != "start" || pl.Prompts[0].Description != "How to start with AQL" || len(pl.Prompts[0].Arguments) != 0 {
			t.Errorf("prompts %s", m.Result)
		}
		g := s.request("prompts/get", map[string]any{"name": "start"})
		var gp struct {
			Messages []struct {
				Role    string `json:"role"`
				Content struct {
					Type string `json:"type"`
					Text string `json:"text"`
				} `json:"content"`
			} `json:"messages"`
		}
		_ = json.Unmarshal(g.Result, &gp)
		if len(gp.Messages) != 1 || gp.Messages[0].Role != "user" {
			t.Fatalf("prompt %s", g.Result)
		}
		want := "Use the tool query of the Aha! server, with one AQL statement in each call.\n" +
			"1. SELECT key, name FROM products\n" +
			"2. DESCRIBE features lists the fields of features; DESCRIBE alone lists the entities.\n" +
			"3. SELECT id, name, status FROM features WHERE product = 'DEMO'\n" +
			"Search by word: SELECT id, name FROM features WHERE product = 'DEMO' AND name CONTAINS 'word'\n" +
			"A workspace or project is a product; a milestone or version is a release; an objective is a goal.\n" +
			"Most error messages show what to write instead; then send the corrected statement.\n"
		if gp.Messages[0].Content.Text != want {
			t.Errorf("prompt text %q", gp.Messages[0].Content.Text)
		}
	})
	t.Run("query_rejects_product_parameter", func(t *testing.T) {
		t.Parallel()
		f, s := fixtureServer(t)
		res, isErr := s.callTool("query", map[string]any{"query": "SELECT id FROM features", "product": "DEMO"})
		if !isErr || res != "tool query has one parameter: query (one AQL statement). It does not accept: product. Name the product inside the statement: ... WHERE product = 'PROD'" {
			t.Errorf("result %s", res)
		}
		f.expectCalls(t)
	})
	t.Run("query_requires_a_statement", func(t *testing.T) {
		t.Parallel()
		_, s := fixtureServer(t)
		want := "query parameter is required: one AQL statement. Example: SELECT id, name, status FROM features WHERE release = 'PROD-R-3'"
		if res, isErr := s.callTool("query", map[string]any{}); !isErr || res != want {
			t.Errorf("result %s", res)
		}
		if res, isErr := s.callTool("query", map[string]any{"query": "   "}); !isErr || res != want {
			t.Errorf("result %s", res)
		}
	})
}

// TestExampleKey covers the EXAMPLES of choose-example-key in stdio mode.
func TestExampleKey(t *testing.T) {
	t.Parallel()
	descriptions := func(tools []toolDef) string {
		var b strings.Builder
		for _, x := range tools {
			b.WriteString(x.Description)
		}
		return b.String()
	}
	t.Run("example_key_is_the_default_product", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		s := startStdio(t, f.stdioEnv(t, "AHA_DEFAULT_PRODUCT=demo"))
		s.initialize()
		tools := s.listTools()
		expectLine(t, "description", toolByName(tools, "query").Description, "id is the reference number of a record, for example 'DEMO-23'.")
		if d := descriptions(tools); strings.Contains(d, "PROD") || strings.Contains(d, "OTHER") {
			t.Errorf("descriptions have PROD or OTHER:\n%s", d)
		}
	})
	t.Run("example_key_without_a_default_product", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		s := startStdio(t, f.stdioEnv(t))
		s.initialize()
		tools := s.listTools()
		expectLine(t, "description", toolByName(tools, "query").Description, "Filter by parent: product = 'PROD', release = 'PROD-R-3', feature = 'PROD-23', initiative = 'PROD-S-1'.")
		if d := descriptions(tools); strings.Contains(d, "DEMO") || strings.Contains(d, "OTHER") {
			t.Errorf("descriptions have DEMO or OTHER")
		}
	})
	t.Run("example_key_is_not_a_product_of_the_account", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		f.addProduct("PROD", 0, 0, nil)
		s := startStdio(t, f.stdioEnv(t))
		s.initialize()
		tools := s.listTools()
		expectLine(t, "description", toolByName(tools, "execute").Description, "INSERT INTO features (parent, name) VALUES ('PRODX-R-3', 'Export to CSV')")
		if strings.Contains(descriptions(tools), "'PROD-") {
			t.Errorf("descriptions have 'PROD-")
		}
	})
	t.Run("default_product_that_the_account_does_not_have", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		s := startStdio(t, f.stdioEnv(t, "AHA_DEFAULT_PRODUCT=nope"))
		s.initialize()
		tools := s.listTools()
		expectLine(t, "description", toolByName(tools, "query").Description, "id is the reference number of a record, for example 'PROD-23'.")
		time.Sleep(100 * time.Millisecond)
		expectLine(t, "stderr", s.stderr.String(), "warning: default-product names no product of the account. Examples use the key PROD")
	})
	t.Run("example_key_when_the_product_list_cannot_be_read", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		f.addOverride(&override{method: "GET", path: "/products", times: -1, noAnswer: true})
		s := startStdio(t, f.stdioEnv(t, "AHA_DEFAULT_PRODUCT=demo"))
		s.initialize()
		tools := s.listTools()
		if toolByName(tools, "query") == nil || toolByName(tools, "execute") == nil {
			t.Fatalf("tools %+v", tools)
		}
		expectLine(t, "description", toolByName(tools, "query").Description, "id is the reference number of a record, for example 'PROD-23'.")
		time.Sleep(100 * time.Millisecond)
		expectLine(t, "stderr", s.stderr.String(), "warning: the product list could not be read. Examples use the key PROD")
		if strings.Contains(s.stderr.String(), "fixture-key") {
			t.Errorf("stderr has the credential")
		}
	})
}

// TestDescribe covers the EXAMPLES of describe-statement and
// custom_fields_per_record_type.
func TestDescribe(t *testing.T) {
	t.Parallel()
	f, s := fixtureServer(t)
	t.Run("describe_one_entity", func(t *testing.T) {
		f.reset()
		res, isErr := s.query("DESCRIBE features")
		if isErr {
			t.Fatalf("error %s", res)
		}
		if k := objectKeys(t, []byte(res)); !equalStrings(k, []string{"entity", "about", "fields", "custom_fields", "custom_fields_note", "filter_by_parent", "status_values", "change_with_execute", "example"}) {
			t.Errorf("members %v", k)
		}
		var d struct {
			Entity       string            `json:"entity"`
			About        string            `json:"about"`
			Fields       []json.RawMessage `json:"fields"`
			Custom       []json.RawMessage `json:"custom_fields"`
			CustomNote   string            `json:"custom_fields_note"`
			Filter       []string          `json:"filter_by_parent"`
			StatusValues string            `json:"status_values"`
			Change       []string          `json:"change_with_execute"`
			Example      string            `json:"example"`
		}
		_ = json.Unmarshal([]byte(res), &d)
		if d.Entity != "features" || d.About != "Features. Each feature is in one release." {
			t.Errorf("entity/about %q %q", d.Entity, d.About)
		}
		var names []string
		writable := map[string]bool{}
		types := map[string]string{}
		for _, fl := range d.Fields {
			var x struct {
				Name     string `json:"name"`
				Type     string `json:"type"`
				Writable any    `json:"writable"`
			}
			_ = json.Unmarshal(fl, &x)
			names = append(names, x.Name)
			types[x.Name] = x.Type
			if x.Writable == true {
				writable[x.Name] = true
			} else if x.Writable != nil {
				t.Errorf("writable of %s is %v", x.Name, x.Writable)
			}
		}
		if !equalStrings(names, featureFields) {
			t.Errorf("fields %v", names)
		}
		for _, w := range []string{"name", "status", "release", "initiative", "assigned_to", "start_date", "due_date", "tags", "description"} {
			if !writable[w] {
				t.Errorf("%s is not writable", w)
			}
		}
		if len(writable) != 9 {
			t.Errorf("writable fields %v", writable)
		}
		for n, want := range map[string]string{"release": "id of a release", "initiative": "id of an initiative", "assigned_to": "user (e-mail address)", "product": "product key", "start_date": "date (YYYY-MM-DD)", "created_at": "timestamp"} {
			if types[n] != want {
				t.Errorf("type of %s is %q, want %q", n, types[n], want)
			}
		}
		var cnames []string
		cobj := map[string]string{}
		for _, c := range d.Custom {
			var x struct {
				Name string `json:"name"`
			}
			_ = json.Unmarshal(c, &x)
			cnames = append(cnames, x.Name)
			cobj[x.Name] = string(c)
		}
		if strings.Join(cnames, ", ") != featureCustomList {
			t.Errorf("custom fields %v", cnames)
		}
		if cobj["custom.priority"] != `{"name":"custom.priority","label":"Priority","type":"one option of a list","writable":true}` ||
			cobj["custom.reviewers"] != `{"name":"custom.reviewers","label":"Reviewers","type":"users (e-mail addresses), separated by commas","writable":true}` ||
			cobj["custom.value_score"] != `{"name":"custom.value_score","label":"Value score","type":"number"}` {
			t.Errorf("custom objects %v", cobj)
		}
		if d.CustomNote != "* shows custom fields only with id = '...', and only those that have a value. To select one by name: SELECT id, custom.customer FROM features WHERE id = 'PROD-23'" {
			t.Errorf("custom_fields_note %q", d.CustomNote)
		}
		if !equalStrings(d.Filter, []string{"product = '...'", "release = '...'", "initiative = '...'", "epic = '...'"}) {
			t.Errorf("filter_by_parent %v", d.Filter)
		}
		if d.StatusValues != "SELECT name FROM statuses WHERE product = 'PROD' AND entity = 'features'" {
			t.Errorf("status_values %q", d.StatusValues)
		}
		if !equalStrings(d.Change, []string{"INSERT INTO features (parent, ...) VALUES (...): parent is the id of a release", "UPDATE features SET field = 'value' WHERE id = '...'", "DELETE FROM features WHERE id = '...'"}) {
			t.Errorf("change_with_execute %v", d.Change)
		}
		if d.Example != "SELECT id, name, status FROM features WHERE release = 'PROD-R-3'" {
			t.Errorf("example %q", d.Example)
		}
		f.expectCalls(t, "GET /custom_field_definitions")
	})
	t.Run("describe_without_entity", func(t *testing.T) {
		f.reset()
		res, _ := s.query("DESCRIBE")
		var d struct {
			Entities []json.RawMessage `json:"entities"`
			Note     string            `json:"note"`
		}
		_ = json.Unmarshal([]byte(res), &d)
		if len(d.Entities) != 12 || string(d.Entities[0]) != `{"entity":"products","about":"Products (workspaces). The key of a product, for example PROD, starts the id of its records."}` {
			t.Errorf("entities %s", res)
		}
		for _, e := range d.Entities {
			if k := objectKeys(t, e); !equalStrings(k, []string{"entity", "about"}) {
				t.Errorf("members %v", k)
			}
		}
		if d.Note != "DESCRIBE entity lists the fields of one entity, for example: DESCRIBE features. Most lists need a product key: SELECT key, name FROM products" {
			t.Errorf("note %q", d.Note)
		}
		f.expectCalls(t)
	})
	t.Run("describe_shows_a_field_that_is_set_in_insert_only", func(t *testing.T) {
		res, _ := s.query("DESCRIBE goals")
		if !strings.Contains(res, `"about":"Goals of a product. A new goal needs a success metric."`) ||
			!strings.Contains(res, `{"name":"name","type":"string","writable":true}`) ||
			!strings.Contains(res, `{"name":"success_metric","type":"string","writable":"INSERT only"}`) ||
			!strings.Contains(res, `{"name":"product","type":"product key"}`) {
			t.Errorf("result %s", res)
		}
		if strings.Contains(res, `"custom_fields"`) || strings.Contains(res, `"custom_fields_note"`) {
			t.Errorf("goals have custom fields: %s", res)
		}
	})
	t.Run("describe_and_read_have_the_same_fields", func(t *testing.T) {
		want := []string{"id", "name", "release_date", "start_date", "status", "parking_lot", "released", "product", "progress", "description", "created_at", "url"}
		res, _ := s.query("DESCRIBE releases")
		var d struct {
			Fields []struct {
				Name string `json:"name"`
			} `json:"fields"`
		}
		_ = json.Unmarshal([]byte(res), &d)
		var names []string
		for _, x := range d.Fields {
			names = append(names, x.Name)
		}
		if !equalStrings(names, want) {
			t.Errorf("fields %v", names)
		}
		res, _ = s.query("SELECT * FROM releases WHERE id = 'DEMO-R-2'")
		rs := rows(t, res)
		if len(rs) != 1 || !equalStrings(objectKeys(t, rs[0]), want) {
			t.Errorf("row %s", res)
		}
	})
	t.Run("custom_fields_per_record_type", func(t *testing.T) {
		res, _ := s.query("DESCRIBE ideas")
		if string(member(t, []byte(res), "custom_fields")) != `[{"name":"custom.segment","label":"Segment","type":"one option of a list","writable":true}]` {
			t.Errorf("ideas %s", res)
		}
		var note string
		_ = jsonString(member(t, []byte(res), "custom_fields_note"), &note)
		if note != "* shows custom fields only with id = '...', and only those that have a value. To select one by name: SELECT id, custom.segment FROM ideas WHERE id = 'PROD-I-1'" {
			t.Errorf("note %q", note)
		}
		res, _ = s.query("DESCRIBE products")
		if string(member(t, []byte(res), "custom_fields")) != `[{"name":"custom.cost_center","label":"Cost center","type":"string"}]` {
			t.Errorf("products %s", res)
		}
		_ = jsonString(member(t, []byte(res), "custom_fields_note"), &note)
		if note != "* shows custom fields only with key = '...', and only those that have a value. To select one by name: SELECT key, custom.cost_center FROM products WHERE key = 'PROD'" {
			t.Errorf("note %q", note)
		}
		if v := member(t, []byte(res), "change_with_execute"); string(v) != `"read-only"` {
			t.Errorf("change_with_execute of products %s", v)
		}
	})
}

// TestStarAndCustomFields covers record_by_id_has_all_fields,
// star_with_an_id_shows_custom_values, star_shows_the_custom_values_of_a_product,
// custom_fields_that_the_key_cannot_read, custom_field_that_was_added_later,
// catalog_name_wins_over_a_custom_key and list_without_custom_fields_is_an_error.
func TestStarAndCustomFields(t *testing.T) {
	t.Parallel()
	t.Run("record_by_id_has_all_fields", func(t *testing.T) {
		t.Parallel()
		f, s := fixtureServer(t)
		res, isErr := s.query("SELECT * FROM features WHERE id = 'demo-3'")
		if isErr {
			t.Fatalf("error %s", res)
		}
		if !strings.HasPrefix(res, `{"entity":"features","scope":"feature DEMO-3","count":1,"records":[`) || strings.Contains(res, `"note"`) {
			t.Errorf("result %s", res)
		}
		rs := rows(t, res)
		keys := objectKeys(t, rs[0])
		want := append(append([]string{}, featureFields...), "custom.customer", "custom.effort_days", "custom.go_live", "custom.markets", "custom.priority", "custom.reviewers")
		if !equalStrings(keys, want) {
			t.Errorf("labels %v", keys)
		}
		var r map[string]any
		_ = json.Unmarshal(rs[0], &r)
		if r["id"] != "DEMO-3" || r["name"] != "Live dashboard" || r["status"] != "In development" || r["release"] != "DEMO-R-3" || r["initiative"] != "DEMO-S-1" || r["product"] != "DEMO" || r["epic"] != nil || r["assigned_to"] != nil {
			t.Errorf("row %s", rs[0])
		}
		calls := f.callList()
		if len(calls) != 3 || f.countCalls("GET", "/features/DEMO-3") != 1 || f.countCalls("GET", "/products") != 1 || f.countCalls("GET", "/custom_field_definitions") != 1 {
			t.Errorf("calls %q", calls)
		}
	})
	t.Run("star_with_an_id_shows_custom_values", func(t *testing.T) {
		t.Parallel()
		f, s := fixtureServer(t)
		res, _ := s.query("SELECT * FROM features WHERE id = 'DEMO-1'")
		rs := rows(t, res)
		if len(rs) != 1 {
			t.Fatalf("result %s", res)
		}
		keys := objectKeys(t, rs[0])
		if !equalStrings(keys[:17], featureFields) {
			t.Errorf("labels %v", keys)
		}
		var r map[string]json.RawMessage
		_ = json.Unmarshal(rs[0], &r)
		wantCustom := []string{"custom.customer", "custom.effort_days", "custom.go_live", "custom.markets", "custom.priority", "custom.release_notes", "custom.reviewers", "custom.value_score"}
		if !equalStrings(keys[17:], wantCustom) {
			t.Errorf("custom labels %v", keys[17:])
		}
		vals := map[string]string{"custom.customer": `"Acme"`, "custom.effort_days": `12.5`, "custom.go_live": `"2026-04-15"`, "custom.markets": `"EMEA, APAC"`,
			"custom.priority": `"High"`, "custom.release_notes": `"Adds the export.\nSee the handbook."`, "custom.reviewers": `"second.user@example.com"`, "custom.value_score": `31`}
		for k, v := range vals {
			if string(r[k]) != v {
				t.Errorf("%s is %s, want %s", k, r[k], v)
			}
		}
		if f.countCalls("GET", "/custom_field_definitions") != 1 {
			t.Errorf("calls %q", f.callList())
		}
		res, _ = s.query("SELECT * FROM features WHERE id = 'DEMO-2'")
		keys = objectKeys(t, rows(t, res)[0])
		if !equalStrings(keys[17:], []string{"custom.effort_days", "custom.priority"}) || !strings.Contains(res, `"custom.effort_days":8,"custom.priority":"Medium"`) {
			t.Errorf("result %s", res)
		}
		res, _ = s.query("SELECT *, custom.platforms FROM features WHERE id = 'DEMO-2'")
		keys = objectKeys(t, rows(t, res)[0])
		if !equalStrings(keys[17:], []string{"custom.platforms", "custom.effort_days", "custom.priority"}) || !strings.Contains(res, `"custom.platforms":null,"custom.effort_days":8,"custom.priority":"Medium"`) {
			t.Errorf("result %s", res)
		}
	})
	t.Run("star_shows_the_custom_values_of_a_product", func(t *testing.T) {
		t.Parallel()
		f, s := fixtureServer(t)
		res, _ := s.query("SELECT * FROM products WHERE key = 'DEMO'")
		rs := rows(t, res)
		if len(rs) != 1 || !equalStrings(objectKeys(t, rs[0]), append(append([]string{}, productFields...), "custom.cost_center")) || !strings.Contains(res, `"custom.cost_center":"CC-100"`) {
			t.Errorf("result %s", res)
		}
		if f.countCalls("GET", "/custom_field_definitions") != 1 || f.countCalls("GET", "/products/"+demoID) != 1 {
			t.Errorf("calls %q", f.callList())
		}
		res, _ = s.query("SELECT * FROM products WHERE key = 'OTHER'")
		rs = rows(t, res)
		if len(rs) != 1 || !equalStrings(objectKeys(t, rs[0]), productFields) {
			t.Errorf("result %s", res)
		}
		f.addOverride(&override{method: "GET", path: "/custom_field_definitions", times: -1, status: 403, hasStatus: true, body: `{"error":"Forbidden"}`})
		f.reset()
		res, isErr := s.query("SELECT * FROM products WHERE key = 'DEMO'")
		rs = rows(t, res)
		if isErr || len(rs) != 1 || !equalStrings(objectKeys(t, rs[0]), productFields) {
			t.Errorf("result %s", res)
		}
		if f.countCalls("GET", "/products/"+demoID) != 0 {
			t.Errorf("the product was read: %q", f.callList())
		}
	})
	t.Run("custom_fields_that_the_key_cannot_read", func(t *testing.T) {
		t.Parallel()
		f, s := fixtureServer(t)
		f.addOverride(&override{method: "GET", path: "/custom_field_definitions", times: -1, status: 403, hasStatus: true, body: `{"error":"Forbidden"}`})
		res, isErr := s.query("SELECT id, custom.priority FROM features WHERE product = 'DEMO'")
		if !isErr || res != "the custom fields of the account cannot be read with this API key (status 403). Fields of features: "+featureFieldList+". Example: SELECT id, name, status FROM features WHERE release = 'PROD-R-3'" {
			t.Errorf("result %s", res)
		}
		res, isErr = s.query("SELECT id, severity FROM features WHERE product = 'DEMO'")
		if !isErr || res != "unknown field 'severity' on features. Fields of features: "+featureFieldList+". Example: SELECT id, name, status FROM features WHERE release = 'PROD-R-3'" {
			t.Errorf("result %s", res)
		}
		res, _ = s.query("DESCRIBE features")
		var d struct {
			Fields []any `json:"fields"`
		}
		_ = json.Unmarshal([]byte(res), &d)
		if len(d.Fields) != 17 || strings.Contains(res, `"custom_fields"`) {
			t.Errorf("result %s", res)
		}
		res, isErr = s.query("SELECT * FROM features WHERE id = 'DEMO-1'")
		if isErr || !equalStrings(objectKeys(t, rows(t, res)[0]), featureFields) {
			t.Errorf("result %s", res)
		}
		res, _ = s.query("SELECT id, name FROM features WHERE release = 'DEMO-R-2'")
		if res != `{"entity":"features","scope":"release DEMO-R-2","count":2,"records":[{"id":"DEMO-1","name":"CSV export"},{"id":"DEMO-2","name":"Offline maps"}]}` {
			t.Errorf("result %s", res)
		}
	})
	t.Run("custom_field_that_was_added_later", func(t *testing.T) {
		t.Parallel()
		f, s := fixtureServer(t)
		res, _ := s.query("SELECT id, custom.priority FROM features WHERE id = 'DEMO-1'")
		if res != `{"entity":"features","scope":"feature DEMO-1","count":1,"records":[{"id":"DEMO-1","custom.priority":"High"}]}` {
			t.Errorf("result %s", res)
		}
		f.addDefinition("7000000000000000814", "risk", "Risk", "CustomFieldDefinitions::TextField", "Feature")
		f.reset()
		res, _ = s.query("SELECT id, custom.risk FROM features WHERE id = 'DEMO-1'")
		if res != `{"entity":"features","scope":"feature DEMO-1","count":1,"records":[{"id":"DEMO-1","custom.risk":null}]}` {
			t.Errorf("result %s", res)
		}
		if f.countCalls("GET", "/custom_field_definitions") != 1 {
			t.Errorf("calls %q", f.callList())
		}
	})
	t.Run("catalog_name_wins_over_a_custom_key", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		f.addDefinition("7000000000000000815", "status", "Review status", "CustomFieldDefinitions::TextField", "Feature")
		f.setCustom("features", "DEMO-1", entry("status", "Review status", "string", "Checked"))
		s := startStdio(t, f.stdioEnv(t))
		s.initialize()
		s.listTools()
		res, _ := s.query("SELECT status, custom.status FROM features WHERE id = 'DEMO-1'")
		if res != `{"entity":"features","scope":"feature DEMO-1","count":1,"records":[{"status":"In design","custom.status":"Checked"}]}` {
			t.Errorf("result %s", res)
		}
	})
	t.Run("list_without_custom_fields_is_an_error", func(t *testing.T) {
		t.Parallel()
		f, s := fixtureServer(t)
		f.setOmitCustom(true)
		res, isErr := s.query("SELECT id, custom.priority FROM features WHERE release = 'DEMO-R-2'")
		if !isErr || res != "Aha! returned this list of features without custom fields. A record that is read by its id has them: add id = '...' to WHERE." {
			t.Errorf("result %s", res)
		}
		for _, c := range f.getCalls() {
			if strings.HasPrefix(c.Path, "/features/") {
				t.Errorf("a feature was read by its id: %q", f.callList())
			}
		}
		res, _ = s.query("SELECT id, custom.priority FROM features WHERE id = 'DEMO-1'")
		if res != `{"entity":"features","scope":"feature DEMO-1","count":1,"records":[{"id":"DEMO-1","custom.priority":"High"}]}` {
			t.Errorf("result %s", res)
		}
	})
	t.Run("answer_with_an_unknown_form", func(t *testing.T) {
		t.Parallel()
		f, s := fixtureServer(t)
		f.addOverride(&override{method: "GET", path: "/releases/DEMO-R-2/features", times: -1, status: 200, hasStatus: true, body: `{"items":[]}`})
		res, isErr := s.query("SELECT id FROM features WHERE release = 'DEMO-R-2'")
		if !isErr || res != "aha: API error (status 200) on GET /releases/DEMO-R-2/features: the answer has an unknown form" {
			t.Errorf("result %s", res)
		}
	})
	t.Run("join_with_star", func(t *testing.T) {
		t.Parallel()
		_, s := fixtureServer(t)
		res, _ := s.query("SELECT * FROM features f JOIN releases r ON f.release = r.id WHERE f.id = 'DEMO-3'")
		if k := objectKeys(t, []byte(res)); !equalStrings(k, []string{"entity", "scope", "count", "records", "note"}) {
			t.Errorf("members %v", k)
		}
		if string(member(t, []byte(res), "entity")) != `"features, releases"` || string(member(t, []byte(res), "scope")) != `"feature DEMO-3, release DEMO-R-3"` {
			t.Errorf("result %s", res)
		}
		if string(member(t, []byte(res), "records")) != `[{"f.id":"DEMO-3","f.name":"Live dashboard","f.status":"In development","f.release":"DEMO-R-3","r.id":"DEMO-R-3","r.name":"Summer release","r.release_date":"2026-06-30","r.parking_lot":false}]` {
			t.Errorf("records %s", member(t, []byte(res), "records"))
		}
		var note string
		_ = jsonString(member(t, []byte(res), "note"), &note)
		if !strings.HasPrefix(note, "* shows id, name, status, release. Other fields of features:") || !strings.Contains(note, "* shows id, name, release_date, parking_lot. Other fields of releases:") {
			t.Errorf("note %q", note)
		}
	})
}

// TestLargeLists covers default_limit_is_reported, count_needs_one_list_request,
// every_page_is_read_once, too_many_pages, ids_are_sorted_by_their_numbers and
// join_side_with_too_many_values.
func TestLargeLists(t *testing.T) {
	t.Parallel()
	bulk := func(t *testing.T) (*fakeAha, *stdioServer) {
		f := newFake(t)
		f.addProduct("BULK", 1, 60, func(int) int { return 1 })
		s := startStdio(t, f.stdioEnv(t))
		s.initialize()
		s.listTools()
		f.reset()
		return f, s
	}
	bulkPath := func(f *fakeAha) string {
		f.mu.Lock()
		defer f.mu.Unlock()
		return "/products/" + f.productByAny("BULK")["id"].(string) + "/features"
	}
	t.Run("default_limit_is_reported", func(t *testing.T) {
		t.Parallel()
		_, s := bulk(t)
		res, _ := s.query("SELECT id, name FROM features WHERE product = 'BULK'")
		if !strings.HasPrefix(res, `{"entity":"features","scope":"product BULK","count":50,"total":60,"truncated":true,"records":[`) {
			t.Errorf("result %.200s", res)
		}
		rs := rows(t, res)
		if len(rs) != 50 || !strings.Contains(string(rs[0]), `"BULK-1"`) || !strings.Contains(string(rs[49]), `"BULK-50"`) {
			t.Errorf("records")
		}
		if !strings.HasSuffix(res, `"note":"Showing 50 of 60 records. Narrow the result with WHERE, raise LIMIT (up to 200), or count with COUNT(*)."}`) {
			t.Errorf("note: %.300s", res[len(res)-200:])
		}
	})
	t.Run("count_needs_one_list_request", func(t *testing.T) {
		t.Parallel()
		f, s := bulk(t)
		res, _ := s.query("SELECT COUNT(*) FROM features WHERE product = 'BULK'")
		if res != `{"entity":"features","scope":"product BULK","count":1,"records":[{"COUNT(*)":60}]}` {
			t.Errorf("result %s", res)
		}
		if f.countCalls("GET", bulkPath(f)) != 1 {
			t.Errorf("calls %q", f.callList())
		}
	})
	t.Run("ids_are_sorted_by_their_numbers", func(t *testing.T) {
		t.Parallel()
		_, s := bulk(t)
		if res, _ := s.query("SELECT id FROM features WHERE release = 'BULK-R-1' ORDER BY id DESC LIMIT 2"); res != `{"entity":"features","scope":"release BULK-R-1","count":2,"total":60,"records":[{"id":"BULK-60"},{"id":"BULK-59"}]}` {
			t.Errorf("result %s", res)
		}
		if res, _ := s.query("SELECT MIN(id), MAX(id) FROM features WHERE release = 'BULK-R-1'"); res != `{"entity":"features","scope":"release BULK-R-1","count":1,"records":[{"MIN(id)":"BULK-1","MAX(id)":"BULK-60"}]}` {
			t.Errorf("result %s", res)
		}
		if res, _ := s.query("SELECT id FROM features WHERE release = 'BULK-R-1' AND id > 'BULK-58' ORDER BY id"); res != `{"entity":"features","scope":"release BULK-R-1","count":2,"records":[{"id":"BULK-59"},{"id":"BULK-60"}]}` {
			t.Errorf("result %s", res)
		}
	})
	t.Run("every_page_is_read_once", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		f.addProduct("BIG", 1, 450, func(int) int { return 1 })
		s := startStdio(t, f.stdioEnv(t))
		s.initialize()
		s.listTools()
		f.reset()
		res, _ := s.query("SELECT id FROM features WHERE product = 'BIG' ORDER BY id")
		if !strings.HasPrefix(res, `{"entity":"features","scope":"product BIG","count":50,"total":450,"truncated":true,`) {
			t.Errorf("result %.200s", res)
		}
		var pages []string
		for _, c := range f.getCalls() {
			if strings.HasSuffix(c.Path, "/features") {
				pages = append(pages, c.Query.Get("page")+"/"+c.Query.Get("per_page"))
			}
		}
		if !equalStrings(pages, []string{"1/200", "2/200", "3/200"}) {
			t.Errorf("pages %v", pages)
		}
	})
	t.Run("too_many_pages", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		f.addProduct("HUGE", 1, 3100, func(int) int { return 1 })
		s := startStdio(t, f.stdioEnv(t))
		s.initialize()
		s.listTools()
		f.reset()
		res, isErr := s.query("SELECT id, name FROM features WHERE product = 'HUGE' ORDER BY name")
		if !isErr || res != "this would read 3100 records. Narrow it down, for example with release = 'PROD-R-3'" {
			t.Errorf("result %s", res)
		}
		n := 0
		for _, c := range f.getCalls() {
			if strings.HasSuffix(c.Path, "/features") {
				n++
			}
		}
		if n != 1 {
			t.Errorf("%d list calls", n)
		}
		res, _ = s.query("SELECT id, name FROM features WHERE product = 'HUGE'")
		if !strings.HasPrefix(res, `{"entity":"features","scope":"product HUGE","count":50,"total":3100,"truncated":true,`) {
			t.Errorf("result %.200s", res)
		}
		n = 0
		for _, c := range f.getCalls() {
			if strings.HasSuffix(c.Path, "/features") {
				n++
			}
		}
		if n != 2 {
			t.Errorf("%d list calls in total, want 2", n)
		}
	})
	t.Run("join_side_with_too_many_values", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		f.addProduct("BULK", 21, 21, func(n int) int { return n })
		s := startStdio(t, f.stdioEnv(t))
		s.initialize()
		s.listTools()
		f.reset()
		res, isErr := s.query("SELECT f.id, r.name FROM features f JOIN releases r ON f.release = r.id WHERE f.product = 'BULK'")
		if !isErr || res != "releases are listed per product: add product = '...' to WHERE. Example: SELECT id, name, release_date FROM releases WHERE product = 'PROD'" {
			t.Errorf("result %s", res)
		}
		for _, c := range f.getCalls() {
			if strings.HasPrefix(c.Path, "/releases/") {
				t.Errorf("a release was read: %q", f.callList())
			}
		}
		res, _ = s.query("SELECT COUNT(*) FROM features f JOIN releases r ON f.release = r.id WHERE f.product = 'BULK' AND r.product = 'BULK'")
		if res != `{"entity":"features, releases","scope":"product BULK, product BULK","count":1,"records":[{"COUNT(*)":21}]}` {
			t.Errorf("result %s", res)
		}
		res, _ = s.query("SELECT f.name, r.name FROM features f JOIN releases r ON f.release = r.id WHERE f.product = 'NOPE'")
		if res != "unknown product 'NOPE'. Product keys: BULK, DEMO, OTHER. To see their names: SELECT key, name FROM products" {
			t.Errorf("result %s", res)
		}
	})
}

// TestAhaRequest covers the EXAMPLES of aha-request.
func TestAhaRequest(t *testing.T) {
	t.Parallel()
	t.Run("request_address_and_headers", func(t *testing.T) {
		t.Parallel()
		f, s := fixtureServer(t)
		s.query("SELECT id FROM features WHERE id = 'demo-3'")
		c := f.getCalls()
		if len(c) != 1 || c[0].Method != "GET" || c[0].Path != "/features/DEMO-3" {
			t.Fatalf("calls %q", f.callList())
		}
		h := c[0].Header
		if h.Get("Authorization") != "Bearer fixture-key" || h.Get("Accept") != "application/json" ||
			!strings.HasPrefix(h.Get("User-Agent"), "mcp-server-aha-aql/") || !strings.HasSuffix(h.Get("User-Agent"), "(https://github.com/mge1512/aha-aql)") {
			t.Errorf("headers %v", h)
		}
	})
	t.Run("request_through_the_proxy_of_the_environment", func(t *testing.T) {
		t.Parallel()
		// No tool list before the statement: a tunnel that the tool list
		// opened would be used again, and its CONNECT would not be counted.
		f := newFake(t)
		s := startStdio(t, f.stdioEnv(t))
		s.initialize()
		res, _ := s.query("SELECT id FROM features WHERE id = 'DEMO-3'")
		if res != `{"entity":"features","scope":"feature DEMO-3","count":1,"records":[{"id":"DEMO-3"}]}` {
			t.Errorf("result %s", res)
		}
		conns := f.getConnects()
		if len(conns) == 0 {
			t.Errorf("no CONNECT request")
		}
		for _, c := range conns {
			if c.Target != "example.aha.io:443" {
				t.Errorf("CONNECT to %s", c.Target)
			}
			for _, v := range c.Header {
				if strings.Contains(strings.Join(v, " "), "fixture-key") {
					t.Errorf("a CONNECT request has the credential")
				}
			}
		}
		f.expectCalls(t, "GET /features/DEMO-3")
	})
	t.Run("connection_is_kept", func(t *testing.T) {
		t.Parallel()
		f, s := fixtureServer(t)
		s.query("SELECT id FROM features WHERE id = 'DEMO-3'")
		s.query("SELECT id FROM features WHERE id = 'DEMO-2'")
		s.query("SELECT id FROM features WHERE id = 'DEMO-1'")
		if n := len(f.getConnects()); n > 1 {
			t.Errorf("%d CONNECT requests for three requests in a row; the connection was not kept", n)
		}
	})
	t.Run("certificate_that_the_trust_store_does_not_have", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		env := append(baseEnv(t), "HTTPS_PROXY=http://"+f.addr, "SSL_CERT_FILE="+f.otherCA, "AHA_SUBDOMAIN=example", "AHA_API_KEY=fixture-key")
		r := runBinary(t, env, "", "query", "query=SELECT id FROM features WHERE id = 'DEMO-3'")
		expectLine(t, "stderr", r.stderr, "error: cannot reach Aha!: the certificate of example.aha.io could not be verified.")
		f.expectCalls(t)
	})
	t.Run("proxy_does_not_open_the_tunnel", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		f.setRefuse(true)
		s := startStdio(t, f.stdioEnv(t))
		s.initialize()
		res, isErr := s.execute("UPDATE features SET name = 'CSV export 2' WHERE id = 'DEMO-1'")
		if !isErr || res != "cannot reach Aha!: the proxy did not open a connection to example.aha.io." || strings.Contains(res, f.addr) {
			t.Errorf("result %s", res)
		}
		f.expectNoWrite(t)
	})
	t.Run("too_many_requests_is_sent_again", func(t *testing.T) {
		t.Parallel()
		f, s := fixtureServer(t)
		f.addOverride(&override{method: "GET", path: "/features/DEMO-3", times: 1, status: 429, hasStatus: true, resetIn: 2})
		res, _ := s.query("SELECT id FROM features WHERE id = 'DEMO-3'")
		if res != `{"entity":"features","scope":"feature DEMO-3","count":1,"records":[{"id":"DEMO-3"}]}` {
			t.Errorf("result %s", res)
		}
		c := f.getCalls()
		if len(c) != 2 {
			t.Fatalf("calls %q", f.callList())
		}
		d := c[1].At.Sub(c[0].At)
		if d < time.Second || d >= 5*time.Second {
			t.Errorf("second call after %v", d)
		}
	})
	t.Run("too_many_requests_three_times", func(t *testing.T) {
		t.Parallel()
		f, s := fixtureServer(t)
		f.addOverride(&override{method: "GET", path: "/features/DEMO-3", times: -1, status: 429, hasStatus: true})
		res, isErr := s.query("SELECT id FROM features WHERE id = 'DEMO-3'")
		if !isErr || res != "aha: API error (status 429): too many requests" {
			t.Errorf("result %s", res)
		}
		c := f.getCalls()
		if len(c) != 3 {
			t.Fatalf("calls %q", f.callList())
		}
		if c[1].At.Sub(c[0].At) < 5*time.Second || c[2].At.Sub(c[1].At) < 5*time.Second {
			t.Errorf("waiting times %v %v", c[1].At.Sub(c[0].At), c[2].At.Sub(c[1].At))
		}
	})
	t.Run("redirect_is_not_followed", func(t *testing.T) {
		t.Parallel()
		f, s := fixtureServer(t)
		f.addOverride(&override{method: "GET", path: "/features/DEMO-3", times: -1, status: 302, hasStatus: true,
			header: map[string]string{"Location": "https://other.example/api/v1/features/DEMO-3"}})
		res, isErr := s.query("SELECT id FROM features WHERE id = 'DEMO-3'")
		if !isErr || res != "aha: API error (status 302) on GET /features/DEMO-3: (no text)" {
			t.Errorf("result %s", res)
		}
		f.expectCalls(t, "GET /features/DEMO-3")
		for _, c := range f.getConnects() {
			if c.Target != "example.aha.io:443" {
				t.Errorf("CONNECT to %s", c.Target)
			}
		}
	})
	t.Run("credential_that_aha_does_not_accept", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		s := startStdio(t, f.env(t, "AHA_SUBDOMAIN=example", "AHA_API_KEY=wrong-key"))
		s.initialize()
		res, isErr := s.query("SELECT email FROM me")
		if !isErr || res != "Aha! refused the request (status 403): the API key is not valid for the account example, or it has no permission for this record. Repeating the statement does not help." {
			t.Errorf("result %s", res)
		}
	})
	t.Run("write_request_without_an_answer", func(t *testing.T) {
		t.Parallel()
		f, s := fixtureServer(t)
		f.addOverride(&override{method: "PUT", path: "/features/DEMO-1", times: -1, noAnswer: true})
		res, isErr := s.execute("UPDATE features SET name = 'CSV export 2' WHERE id = 'DEMO-1'")
		if !isErr || res != "cannot reach Aha!: no answer within 60 seconds. The change may have been made. Read the record before you send the statement again." {
			t.Errorf("result %s", res)
		}
		if f.countCalls("PUT", "/features/DEMO-1") != 1 {
			t.Errorf("calls %q", f.callList())
		}
	})
	t.Run("describe_when_aha_cannot_be_reached", func(t *testing.T) {
		t.Parallel()
		f, s := fixtureServer(t)
		f.addOverride(&override{method: "GET", path: "/custom_field_definitions", times: -1, noAnswer: true})
		res, isErr := s.query("DESCRIBE features")
		if !isErr || res != "cannot reach Aha!: no answer within 60 seconds." {
			t.Errorf("result %s", res)
		}
		f.reset()
		res, _ = s.query("DESCRIBE comments")
		if string(member(t, []byte(res), "entity")) != `"comments"` || strings.Contains(res, `"custom_fields"`) {
			t.Errorf("result %s", res)
		}
		f.expectCalls(t)
	})
}

// httpEnv is the environment of a server in http mode with FakeAha.
func httpEnv(t *testing.T, f *fakeAha, extra ...string) []string {
	return f.env(t, extra...)
}

func callParams(tool, stmt string) map[string]any {
	key := "query"
	if tool == "execute" {
		key = "statement"
	}
	return map[string]any{"name": tool, "arguments": map[string]any{key: stmt}}
}

// TestHTTPMode covers the EXAMPLES of request-account and
// definitions_are_not_kept_in_http_mode.
func TestHTTPMode(t *testing.T) {
	t.Parallel()
	t.Run("http_request_brings_its_account", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		h := startHTTP(t, httpEnv(t, f))
		a := h.post("tools/call", callParams("query", "SELECT email FROM me"), map[string]string{"Aha-Api-Key": "fixture-key", "Aha-Subdomain": "example"})
		if a.status != 200 || a.msg.Error != nil {
			t.Fatalf("status %d body %s", a.status, a.body)
		}
		res, isErr := toolText(t, a.msg.Result)
		if isErr || res != `{"entity":"me","scope":"current user","count":1,"records":[{"email":"test.user@example.com"}]}` {
			t.Errorf("result %s", res)
		}
		c := f.getCalls()
		if len(c) != 1 || c[0].Path != "/me" || c[0].Header.Get("Authorization") != "Bearer fixture-key" {
			t.Errorf("calls %+v", f.callList())
		}
	})
	refused := func(t *testing.T, a httpAnswer, status int, msg string) {
		t.Helper()
		if a.status != status {
			t.Errorf("status %d, want %d; body %s", a.status, status, a.body)
		}
		var m struct {
			ID    any `json:"id"`
			Error struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
			Result any `json:"result"`
		}
		if err := json.Unmarshal(a.body, &m); err != nil {
			t.Fatalf("body is not JSON: %s", a.body)
		}
		if m.ID != nil || m.Error.Code != -32600 || m.Error.Message != msg || m.Result != nil {
			t.Errorf("body %s", a.body)
		}
	}
	t.Run("http_request_without_a_credential", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		h := startHTTP(t, httpEnv(t, f), "subdomain=example")
		a := h.post("tools/list", map[string]any{}, nil)
		refused(t, a, 400, "no credential. Send the header Aha-Api-Key with an Aha! API key")
		if strings.Contains(string(a.body), "\"tools\"") {
			t.Errorf("the answer has a tool list")
		}
		f.expectCalls(t)
	})
	t.Run("http_request_for_another_account", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		h := startHTTP(t, httpEnv(t, f), "subdomain=example")
		a := h.post("tools/call", callParams("query", "SELECT email FROM me"), map[string]string{"Aha-Api-Key": "fixture-key", "Aha-Subdomain": "other"})
		refused(t, a, 403, "this server works with one Aha! account only")
		f.expectCalls(t)
	})
	t.Run("http_request_from_a_web_page", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		h := startHTTP(t, httpEnv(t, f), "subdomain=example")
		a := h.post("tools/list", map[string]any{}, map[string]string{"Aha-Api-Key": "fixture-key", "Origin": "https://pages.example"})
		refused(t, a, 403, "requests from a web page are not accepted")
		f.expectCalls(t)
	})
	t.Run("http_request_without_an_account", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		h := startHTTP(t, httpEnv(t, f))
		a := h.post("tools/list", map[string]any{}, map[string]string{"Aha-Api-Key": "fixture-key"})
		refused(t, a, 400, "no Aha! account. Send the header Aha-Subdomain")
		a = h.post("tools/list", map[string]any{}, map[string]string{"Aha-Api-Key": "fixture-key", "Aha-Subdomain": "https://x"})
		refused(t, a, 400, "Aha-Subdomain must be the account name before .aha.io")
		f.expectCalls(t)
	})
	t.Run("http_requests_share_nothing", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		h := startHTTP(t, httpEnv(t, f), "subdomain=example")
		a := h.post("tools/call", callParams("query", "SELECT key FROM products"), map[string]string{"Aha-Api-Key": "fixture-key"})
		res, _ := toolText(t, a.msg.Result)
		if res != `{"entity":"products","scope":"all products","count":2,"records":[{"key":"DEMO"},{"key":"OTHER"}]}` {
			t.Errorf("result %s", res)
		}
		a = h.post("tools/call", callParams("query", "SELECT key FROM products"), map[string]string{"Aha-Api-Key": "other-key"})
		res, isErr := toolText(t, a.msg.Result)
		if !isErr || res != "Aha! refused the request (status 403): the API key is not valid for the account example, or it has no permission for this record. Repeating the statement does not help." {
			t.Errorf("result %s", res)
		}
		n := 0
		for _, c := range f.getCalls() {
			if c.Path == "/products" {
				n++
			}
		}
		if n != 2 {
			t.Errorf("%d calls on /products: %q", n, f.callList())
		}
	})
	t.Run("http_mode_keeps_no_session", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		h := startHTTP(t, httpEnv(t, f), "subdomain=example")
		a := h.post("initialize", initParams(), map[string]string{"Aha-Api-Key": "fixture-key"})
		if a.status != 200 || a.header.Get("Mcp-Session-Id") != "" {
			t.Errorf("status %d, session %q", a.status, a.header.Get("Mcp-Session-Id"))
		}
		var ir struct {
			Instructions string `json:"instructions"`
		}
		_ = json.Unmarshal(a.msg.Result, &ir)
		if ir.Instructions != instructionsText {
			t.Errorf("instructions %q", ir.Instructions)
		}
		a = h.post("tools/call", callParams("query", "SELECT key FROM products"), map[string]string{"Aha-Api-Key": "fixture-key", "Mcp-Session-Id": "not-a-session"})
		if a.msg.Result == nil {
			t.Fatalf("status %d body %s", a.status, a.body)
		}
		res, _ := toolText(t, a.msg.Result)
		if res != `{"entity":"products","scope":"all products","count":2,"records":[{"key":"DEMO"},{"key":"OTHER"}]}` || a.header.Get("Mcp-Session-Id") != "" {
			t.Errorf("result %s session %q", res, a.header.Get("Mcp-Session-Id"))
		}
	})
	t.Run("definitions_are_not_kept_in_http_mode", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		h := startHTTP(t, httpEnv(t, f), "subdomain=example")
		for i := 0; i < 2; i++ {
			a := h.post("tools/call", callParams("query", "SELECT id, custom.priority FROM features WHERE id = 'DEMO-1'"), map[string]string{"Aha-Api-Key": "fixture-key"})
			res, _ := toolText(t, a.msg.Result)
			if res != `{"entity":"features","scope":"feature DEMO-1","count":1,"records":[{"id":"DEMO-1","custom.priority":"High"}]}` {
				t.Errorf("result %d: %s", i, res)
			}
		}
		if n := f.countCalls("GET", "/custom_field_definitions"); n != 2 {
			t.Errorf("%d calls on /custom_field_definitions", n)
		}
	})
	t.Run("http_tool_list_has_the_example_key_of_the_request", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		h := startHTTP(t, httpEnv(t, f), "subdomain=example", "default-product=demo")
		a := h.post("tools/list", map[string]any{}, map[string]string{"Aha-Api-Key": "fixture-key"})
		if a.status != 200 || !strings.Contains(string(a.msg.Result), "'DEMO-23'") {
			t.Errorf("status %d result %s", a.status, a.msg.Result)
		}
	})
	t.Run("http_execute_log_line", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		h := startHTTP(t, httpEnv(t, f), "subdomain=example")
		before := h.stderr.String()
		a := h.post("tools/call", callParams("execute", "DELETE FROM features WHERE id = 'DEMO-6'"), map[string]string{"Aha-Api-Key": "fixture-key"})
		res, _ := toolText(t, a.msg.Result)
		if res != `{"id":"DEMO-6","message":"Feature DEMO-6 deleted"}` {
			t.Errorf("result %s", res)
		}
		time.Sleep(200 * time.Millisecond)
		lines := newLines(before, h.stderr.String())
		ok := false
		for _, l := range lines {
			if m := logLine.FindStringSubmatch(l); m != nil && m[2] == "example" && m[3] == "delete" && m[4] == "features" && m[5] == "DEMO-6" && m[6] == "ok" {
				ok = true
			}
		}
		if !ok {
			t.Errorf("no log line: %q", lines)
		}
		if strings.Contains(h.stderr.String(), "fixture-key") {
			t.Errorf("stderr has the credential")
		}
	})
}

// TestInvariantsNoCredential: the credential is in no tool result, message,
// log line or output (INVARIANTS).
func TestInvariantsNoCredential(t *testing.T) {
	t.Parallel()
	f, s := fixtureServer(t)
	for _, st := range []string{"SELECT email FROM me", "SELECT * FROM tickets", "DESCRIBE features", "SELECT id FROM features WHERE product = 'NOPE'"} {
		res, _ := s.query(st)
		if strings.Contains(res, "fixture-key") {
			t.Errorf("result of %q has the credential", st)
		}
	}
	res, _ := s.execute("UPDATE features SET name = 'X' WHERE id = 'DEMO-99'")
	if strings.Contains(res, "fixture-key") || strings.Contains(s.stderr.String(), "fixture-key") {
		t.Errorf("the credential was written")
	}
	_ = f
	_ = fmt.Sprint()
}
