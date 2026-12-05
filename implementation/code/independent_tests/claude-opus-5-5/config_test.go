// generated from spec: aha-aql.spec.md sha256:3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd
// tests by: claude-opus-5-5

package aqltest

import (
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// TestStartErrors covers the start messages of load-configuration and the
// examples that need no request to Aha!. They run on every platform.
func TestStartErrors(t *testing.T) {
	t.Parallel()
	keyEnv := func(t *testing.T) []string {
		return append(baseEnv(t), "AHA_SUBDOMAIN=example", "AHA_API_KEY=fixture-key")
	}
	cases := []struct {
		name string
		env  func(t *testing.T) []string
		args []string
		line string
		code int
	}{
		// unknown_first_word
		{"unknown_first_word", keyEnv, []string{"websocket"}, "error: unknown transport 'websocket'. Valid: stdio, http, query, execute", 2},
		{"no_first_word", keyEnv, nil, "error: unknown transport ''. Valid: stdio, http, query, execute", 2},
		{"bogus_first_word", keyEnv, []string{"bogus"}, "error: unknown transport 'bogus'. Valid: stdio, http, query, execute", 2},
		// start_without_an_account
		{"no_account", baseEnv, []string{"stdio"}, "error: no Aha! account. Use subdomain=NAME or set AHA_SUBDOMAIN", 2},
		{"no_credential", baseEnv, []string{"stdio", "subdomain=example"}, "error: no credential. Use api-key-file=PATH or set AHA_API_KEY", 2},
		// credential_is_not_an_option
		{"credential_is_not_an_option", func(t *testing.T) []string { return append(baseEnv(t), "AHA_SUBDOMAIN=example") },
			[]string{"stdio", "api-key=fixture-key"}, "error: unknown option 'api-key' for stdio. Options: subdomain, api-key-file, default-product, read-only", 2},
		{"unknown_option", baseEnv, []string{"stdio", "bogus=1"}, "error: unknown option 'bogus' for stdio. Options: subdomain, api-key-file, default-product, read-only", 2},
		{"unknown_option_http", baseEnv, []string{"http", "dry-run=true"}, "error: unknown option 'dry-run' for http. Options: subdomain, default-product, read-only, listen", 2},
		{"unknown_option_execute", keyEnv, []string{"execute", "query=x"}, "error: unknown option 'query' for execute. Options: subdomain, api-key-file, default-product, read-only, dry-run, statement", 2},
		// G01, G03
		{"not_key_value", keyEnv, []string{"stdio", "subdomain=example", "readonly"}, "error: argument 2 is not key=value", 2},
		{"empty_key", keyEnv, []string{"stdio", "=x"}, "error: argument 1 is not key=value", 2},
		{"given_twice", keyEnv, []string{"stdio", "subdomain=a", "subdomain=b"}, "error: option 'subdomain' is given twice", 2},
		// values_of_the_wrong_form
		{"subdomain_wrong_form", func(t *testing.T) []string { return append(baseEnv(t), "AHA_API_KEY=fixture-key") },
			[]string{"stdio", "subdomain=https://example.aha.io"}, "error: subdomain must be the account name before .aha.io, for example mycompany", 2},
		{"read_only_wrong_form", func(t *testing.T) []string { return append(baseEnv(t), "AHA_API_KEY=fixture-key") },
			[]string{"stdio", "subdomain=example", "read-only=yes"}, "error: read-only must be true or false", 2},
		{"read_only_upper_case", keyEnv, []string{"stdio", "read-only=TRUE"}, "error: read-only must be true or false", 2},
		{"dry_run_wrong_form", keyEnv, []string{"execute", "dry-run=1", "statement=x"}, "error: dry-run must be true or false", 2},
		{"subdomain_variable_wrong_form", func(t *testing.T) []string {
			return append(baseEnv(t), "AHA_SUBDOMAIN=my_company", "AHA_API_KEY=fixture-key")
		}, []string{"stdio"}, "error: AHA_SUBDOMAIN must be the account name before .aha.io, for example mycompany", 2},
		{"empty_default_product", keyEnv, []string{"stdio", "default-product="}, "error: default-product must be a product key, id or name", 2},
		{"empty_api_key_file", keyEnv, []string{"stdio", "api-key-file="}, "error: api-key-file must be a file path", 2},
		// read_only_variable_of_the_wrong_form
		{"read_only_variable", func(t *testing.T) []string { return append(keyEnv(t), "AHA_READ_ONLY=1") },
			[]string{"stdio"}, "error: AHA_READ_ONLY must be true or false", 2},
		{"read_only_variable_maybe", func(t *testing.T) []string { return append(baseEnv(t), "AHA_READ_ONLY=maybe") },
			[]string{"stdio", "subdomain=example"}, "error: AHA_READ_ONLY must be true or false", 2},
		// G06/G07 from the environment
		{"credential_with_space", func(t *testing.T) []string {
			return append(baseEnv(t), "AHA_SUBDOMAIN=example", "AHA_API_KEY=two words")
		}, []string{"stdio"}, "error: no usable credential in AHA_API_KEY: not a single value of at most 4096 printable characters", 2},
		{"credential_too_long", func(t *testing.T) []string {
			return append(baseEnv(t), "AHA_SUBDOMAIN=example", "AHA_API_KEY="+strings.Repeat("k", 4097))
		}, []string{"stdio"}, "error: no usable credential in AHA_API_KEY: not a single value of at most 4096 printable characters", 2},
		// http_mode_uses_no_credential_of_the_process
		{"http_api_key_file", keyEnv, []string{"http", "api-key-file=/home/user/aha-key"},
			"error: http mode has no option api-key-file. Each request brings its credential in the header Aha-Api-Key", 2},
		// manual_statement_argument_is_missing
		{"manual_query_missing", keyEnv, []string{"query"}, "error: query needs query=STATEMENT, or query=- to read the statement from standard input", 2},
		{"manual_statement_missing", keyEnv, []string{"execute"}, "error: execute needs statement=STATEMENT, or statement=- to read the statement from standard input", 2},
		// manual_execute_is_refused_in_read_only
		{"manual_execute_read_only_option", keyEnv, []string{"execute", "read-only=true", "statement=DELETE FROM features WHERE id = 'DEMO-6'"},
			"error: execute is not available, because read-only is true (option read-only or variable AHA_READ_ONLY)", 2},
		{"manual_execute_read_only_variable", func(t *testing.T) []string { return append(keyEnv(t), "AHA_READ_ONLY=true") },
			[]string{"execute", "statement=DELETE FROM features WHERE id = 'DEMO-6'"},
			"error: execute is not available, because read-only is true (option read-only or variable AHA_READ_ONLY)", 2},
	}
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := runBinary(t, c.env(t), "", c.args...)
			expectLine(t, "stderr", r.stderr, c.line)
			if r.code != c.code {
				t.Errorf("exit code %d, want %d; stderr: %s", r.code, c.code, r.stderr)
			}
			if r.stdout != "" {
				t.Errorf("stdout is not empty: %q", r.stdout)
			}
			if strings.Contains(r.stderr, "fixture-key") {
				t.Errorf("stderr has the credential: %s", r.stderr)
			}
		})
	}
}

// TestKeyFile covers key_file_that_other_users_can_read and the G07 reasons
// of a key file.
func TestKeyFile(t *testing.T) {
	t.Parallel()
	if runtime.GOOS == "windows" {
		t.Skip("windows has no permission bits")
	}
	dir := t.TempDir()
	open := writeSandboxFile(t, dir, "aha-key", []byte("fixture-key"), 0o644)
	r := runBinary(t, baseEnv(t), "", "stdio", "subdomain=example", "api-key-file="+open)
	expectLine(t, "stderr", r.stderr, "error: "+open+" can be read by other users. Run: chmod 600 "+open)
	if r.code != 2 || strings.Contains(r.stderr, "fixture-key") {
		t.Errorf("exit code %d, stderr %s", r.code, r.stderr)
	}
	missing := dir + "/missing-key"
	r = runBinary(t, baseEnv(t), "", "stdio", "subdomain=example", "api-key-file="+missing)
	expectLine(t, "stderr", r.stderr, "error: no usable credential in "+missing+": no such file")
	if r.code != 2 {
		t.Errorf("exit code %d", r.code)
	}
	r = runBinary(t, baseEnv(t), "", "stdio", "subdomain=example", "api-key-file="+dir)
	expectLine(t, "stderr", r.stderr, "error: no usable credential in "+dir+": not a regular file")
	empty := writeSandboxFile(t, dir, "empty-key", []byte("  \n"), 0o600)
	r = runBinary(t, baseEnv(t), "", "stdio", "subdomain=example", "api-key-file="+empty)
	expectLine(t, "stderr", r.stderr, "error: no usable credential in "+empty+": empty")
	two := writeSandboxFile(t, dir, "two-key", []byte("one two\n"), 0o600)
	r = runBinary(t, baseEnv(t), "", "stdio", "subdomain=example", "api-key-file="+two)
	expectLine(t, "stderr", r.stderr, "error: no usable credential in "+two+": not a single value of at most 4096 printable characters")
	if strings.Contains(r.stderr, "one two") {
		t.Errorf("stderr has the content of the key file: %s", r.stderr)
	}
}

// TestVersion: the version output has the spec hash (MILESTONE 0.0.0).
func TestVersion(t *testing.T) {
	t.Parallel()
	r := runBinary(t, baseEnv(t), "", "--version")
	if r.code != 0 || !regexp.MustCompile(`[0-9a-f]{64}`).MatchString(r.stdout) {
		t.Errorf("version output %q, code %d", r.stdout, r.code)
	}
	if !strings.Contains(r.stdout, "spec:3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd") {
		t.Errorf("version output has no spec hash: %q", r.stdout)
	}
}

// TestHTTPStartWarnings covers http_mode_uses_no_credential_of_the_process
// and listen_address_that_is_not_loopback.
func TestHTTPStartWarnings(t *testing.T) {
	t.Parallel()
	t.Run("api_key_variable_is_not_read", func(t *testing.T) {
		t.Parallel()
		h := startHTTP(t, append(baseEnv(t), "AHA_SUBDOMAIN=example", "AHA_API_KEY=fixture-key"))
		h.post("ping", nil, map[string]string{"Aha-Api-Key": "x"})
		expectLine(t, "stderr", h.stderr.String(), "warning: AHA_API_KEY is not read in http mode. Each request brings its credential in the header Aha-Api-Key")
		if strings.Contains(h.stderr.String(), "fixture-key") {
			t.Errorf("stderr has the credential")
		}
	})
	t.Run("no_warning", func(t *testing.T) {
		t.Parallel()
		h := startHTTP(t, baseEnv(t))
		h.post("ping", nil, map[string]string{"Aha-Api-Key": "x", "Aha-Subdomain": "example"})
		if strings.Contains(h.stderr.String(), "warning:") {
			t.Errorf("stderr has a warning: %s", h.stderr.String())
		}
	})
	t.Run("not_loopback", func(t *testing.T) {
		t.Parallel()
		r := runBinary(t, append(baseEnv(t), "AHA_SUBDOMAIN=example"), "", "http", "listen=192.0.2.1:8080")
		expectLine(t, "stderr", r.stderr, "warning: the listen address is not a loopback address. Every request has a credential: put a TLS endpoint in front of the server")
	})
	t.Run("http_bind_error", func(t *testing.T) {
		t.Parallel()
		h := startHTTP(t, baseEnv(t))
		addr := strings.TrimSuffix(strings.TrimPrefix(h.url, "http://"), "/mcp")
		r := runBinary(t, baseEnv(t), "", "http", "listen="+addr)
		if r.code != 1 || strings.TrimSpace(r.stderr) == "" {
			t.Errorf("exit code %d, stderr %q", r.code, r.stderr)
		}
	})
}

// TestManualMode covers the EXAMPLES of manual-mode that send requests.
func TestManualMode(t *testing.T) {
	t.Parallel()
	t.Run("manual_query_prints_the_tool_result", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		r := runBinary(t, f.stdioEnv(t), "", "query", "query=SELECT id, name FROM features WHERE id = 'demo-1'")
		want := `{"entity":"features","scope":"feature DEMO-1","count":1,"records":[{"id":"DEMO-1","name":"CSV export"}]}`
		if r.stdout != want+"\n" || r.stderr != "" || r.code != 0 {
			t.Errorf("stdout %q stderr %q code %d", r.stdout, r.stderr, r.code)
		}
		f.expectCalls(t, "GET /features/DEMO-1")
		// the tool query returns the same text in stdio mode
		_, s := fixtureServer(t)
		if res, _ := s.query("SELECT id, name FROM features WHERE id = 'demo-1'"); res != want {
			t.Errorf("stdio result %s", res)
		}
	})
	t.Run("manual_statement_from_standard_input", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		r := runBinary(t, f.stdioEnv(t), "SELECT email FROM me\n", "query", "query=-")
		if r.stdout != `{"entity":"me","scope":"current user","count":1,"records":[{"email":"test.user@example.com"}]}`+"\n" || r.code != 0 {
			t.Errorf("stdout %q stderr %q code %d", r.stdout, r.stderr, r.code)
		}
	})
	t.Run("manual_dry_run_sends_no_write_request", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		r := runBinary(t, f.stdioEnv(t), "", "execute", "dry-run=true", "statement=UPDATE features SET status = 'shipped' WHERE id = 'DEMO-1'")
		if r.stdout != `{"id":"DEMO-1","status":"Shipped","message":"would update feature DEMO-1"}`+"\n" || r.stderr != "" || r.code != 0 {
			t.Errorf("stdout %q stderr %q code %d", r.stdout, r.stderr, r.code)
		}
		if f.countCalls("GET", "/features/DEMO-1") != 1 {
			t.Errorf("calls %q", f.callList())
		}
		f.expectNoWrite(t)
		f.reset()
		r = runBinary(t, f.stdioEnv(t), "", "execute", "dry-run=true", "statement=UPDATE features SET status = 'done' WHERE id = 'DEMO-1'")
		expectLine(t, "stderr", r.stderr, "error: workflow status 'done' not found for feature; valid statuses: Under consideration, In design, Ready to develop, In development, Shipped, Will not implement")
		if r.stdout != "" || r.code != 1 {
			t.Errorf("stdout %q code %d", r.stdout, r.code)
		}
		f.expectNoWrite(t)
	})
	t.Run("manual_error_goes_to_standard_error", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		r := runBinary(t, f.stdioEnv(t), "", "query", "query=SELECT id, name FROM releases")
		expectLine(t, "stderr", r.stderr, "error: releases are listed per product: add product = '...' to WHERE. Example: SELECT id, name, release_date FROM releases WHERE product = 'PROD'")
		if r.stdout != "" || r.code != 1 {
			t.Errorf("stdout %q code %d", r.stdout, r.code)
		}
	})
	t.Run("manual_statement_argument_is_missing_sends_nothing", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		r := runBinary(t, f.stdioEnv(t), "", "query")
		if r.code != 2 {
			t.Errorf("code %d", r.code)
		}
		f.expectCalls(t)
	})
	t.Run("manual_execute_read_only_sends_nothing", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		r := runBinary(t, f.stdioEnv(t, "AHA_READ_ONLY=true"), "", "execute", "statement=DELETE FROM features WHERE id = 'DEMO-6'")
		if r.code != 2 {
			t.Errorf("code %d", r.code)
		}
		f.expectCalls(t)
	})
	t.Run("dry_run_of_an_insert", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		r := runBinary(t, f.stdioEnv(t), "", "execute", "dry-run=true", "statement=INSERT INTO features (parent, name) VALUES ('demo-r-3', 'Export to PDF')")
		if r.stdout != `{"name":"Export to PDF","message":"would create feature under DEMO-R-3"}`+"\n" || r.stderr != "" || r.code != 0 {
			t.Errorf("stdout %q stderr %q code %d", r.stdout, r.stderr, r.code)
		}
		f.expectCalls(t)
	})
	t.Run("dry_run_shows_a_list_as_text", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		r := runBinary(t, f.stdioEnv(t), "", "execute", "dry-run=true", "statement=UPDATE features SET custom.markets = 'EMEA, LATAM' WHERE id = 'DEMO-1'")
		if r.stdout != `{"id":"DEMO-1","custom.markets":"EMEA, LATAM","message":"would update feature DEMO-1"}`+"\n" || r.code != 0 {
			t.Errorf("stdout %q stderr %q code %d", r.stdout, r.stderr, r.code)
		}
		f.expectNoWrite(t)
	})
	t.Run("manual_execute_writes_no_log_line", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		r := runBinary(t, f.stdioEnv(t), "", "execute", "statement=DELETE FROM features WHERE id = 'DEMO-6'")
		if r.stdout != `{"id":"DEMO-6","message":"Feature DEMO-6 deleted"}`+"\n" || r.stderr != "" || r.code != 0 {
			t.Errorf("stdout %q stderr %q code %d", r.stdout, r.stderr, r.code)
		}
	})
	t.Run("example_key_is_chosen_when_it_is_needed", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		r := runBinary(t, f.stdioEnv(t), "", "query", "query=SELECT id FROM features WHERE id = 'DEMO-3'")
		if r.stdout != `{"entity":"features","scope":"feature DEMO-3","count":1,"records":[{"id":"DEMO-3"}]}`+"\n" {
			t.Errorf("stdout %q", r.stdout)
		}
		f.expectCalls(t, "GET /features/DEMO-3")
		f.reset()
		r = runBinary(t, f.stdioEnv(t), "", "query", "query=SELECT id FROM bugs")
		expectLine(t, "stderr", r.stderr, "error: unknown entity 'bugs'. Entities: products, releases, features, epics, requirements, initiatives, goals, ideas, comments, users, statuses, me. Example: SELECT id, name, status FROM features WHERE release = 'PROD-R-3'")
		if r.code != 1 {
			t.Errorf("code %d", r.code)
		}
		f.expectCalls(t, "GET /products")
	})
	t.Run("example_key_for_an_error_of_libaql", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		r := runBinary(t, f.stdioEnv(t), "", "query", "query=SELECT id FROM features WHERE name ~ 'x'")
		expectLine(t, "stderr", r.stderr, "error: unexpected character ~ at position 36. Remove it, or put the text in single quotes: 'like this'.")
		if r.code != 1 {
			t.Errorf("code %d", r.code)
		}
		f.expectCalls(t)
		r = runBinary(t, f.stdioEnv(t), "", "query", "query=SELECT id FROM features LIMIT 5 please")
		line := strings.TrimSpace(r.stderr)
		if !strings.HasPrefix(line, "error: cannot read the statement at position 33 (please): expected the end of the statement") ||
			!strings.HasSuffix(line, "Example: SELECT id, name, status FROM features WHERE release = 'PROD-R-3'") || r.code != 1 {
			t.Errorf("stderr %q code %d", r.stderr, r.code)
		}
		f.expectCalls(t, "GET /products")
	})
	t.Run("proxy_without_tunnel_in_manual_mode", func(t *testing.T) {
		t.Parallel()
		env := append(baseEnv(t), "AHA_SUBDOMAIN=example", "AHA_API_KEY=x", "HTTPS_PROXY=http://127.0.0.1:1")
		r := runBinary(t, env, "", "query", "query=SELECT id FROM features WHERE id = 'DEMO-1'")
		expectLine(t, "stderr", r.stderr, "error: cannot reach Aha!: the proxy did not open a connection to example.aha.io.")
		if r.stdout != "" || r.code != 1 {
			t.Errorf("stdout %q code %d", r.stdout, r.code)
		}
	})
	t.Run("query_only_reads_from_stdin", func(t *testing.T) {
		t.Parallel()
		env := append(baseEnv(t), "AHA_SUBDOMAIN=example", "AHA_API_KEY=x")
		r := runBinary(t, env, "DELETE FROM features WHERE id = 'DEMO-1'\n", "query", "query=-")
		expectLine(t, "stderr", r.stderr, "error: query only reads. Use the execute tool for INSERT, UPDATE and DELETE.")
		if r.code != 1 {
			t.Errorf("code %d", r.code)
		}
	})
}

// TestSettings covers account_from_the_environment, arguments_take_precedence
// and settings_from_the_environment.
func TestSettings(t *testing.T) {
	t.Parallel()
	t.Run("account_from_the_environment", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		s := startStdio(t, f.env(t, "AHA_SUBDOMAIN=Example", "AHA_API_KEY=fixture-key"))
		s.initialize()
		tools := s.listTools()
		if len(tools) != 2 {
			t.Errorf("read_only is not false: %d tools", len(tools))
		}
		if !strings.Contains(tools[0].Description+tools[1].Description, "'PROD-23'") {
			t.Errorf("default_product has a value")
		}
		f.reset()
		res, isErr := s.query("SELECT email FROM me")
		if isErr || !strings.Contains(res, "test.user@example.com") {
			t.Errorf("result %s", res)
		}
		for _, c := range f.getConnects() {
			if c.Target != "example.aha.io:443" {
				t.Errorf("CONNECT to %s", c.Target)
			}
		}
	})
	t.Run("arguments_take_precedence", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		key := writeSandboxFile(t, t.TempDir(), "aha-key", []byte("fixture-key\n"), 0o600)
		s := startStdio(t, f.env(t, "AHA_SUBDOMAIN=other", "AHA_API_KEY=environment-key", "AHA_DEFAULT_PRODUCT=OTHER", "AHA_READ_ONLY=false"),
			"subdomain=example", "api-key-file="+key, "default-product=DEMO", "read-only=true")
		s.initialize()
		tools := s.listTools()
		if len(tools) != 1 || tools[0].Name != "query" {
			t.Fatalf("read_only is not true: %+v", tools)
		}
		if !hasLine(tools[0].Description, "id is the reference number of a record, for example 'DEMO-23'.") {
			t.Errorf("default_product is not DEMO:\n%s", tools[0].Description)
		}
		res, isErr := s.query("SELECT email FROM me")
		if isErr || !strings.Contains(res, "test.user@example.com") {
			t.Errorf("the credential of the file was not used: %s", res)
		}
		for _, c := range f.getConnects() {
			if c.Target != "example.aha.io:443" {
				t.Errorf("CONNECT to %s", c.Target)
			}
		}
	})
	t.Run("settings_from_the_environment", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		s := startStdio(t, f.stdioEnv(t, "AHA_DEFAULT_PRODUCT=demo", "AHA_READ_ONLY=true"))
		s.initialize()
		tools := s.listTools()
		if len(tools) != 1 || tools[0].Name != "query" {
			t.Fatalf("tools %+v", tools)
		}
		if !hasLine(tools[0].Description, "id is the reference number of a record, for example 'DEMO-23'.") {
			t.Errorf("description:\n%s", tools[0].Description)
		}
	})
	t.Run("other_variables_have_no_effect", func(t *testing.T) {
		t.Parallel()
		f := newFake(t)
		s := startStdio(t, f.stdioEnv(t, "AHA_READONLY=true", "AHA_PRODUCT=DEMO", "READ_ONLY=true"))
		s.initialize()
		tools := s.listTools()
		if len(tools) != 2 {
			t.Errorf("a variable that the server does not name changed a setting: %+v", tools)
		}
	})
}
