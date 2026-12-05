// generated from spec: aha-aql.spec.md sha256:3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd
// tests by: claude-opus-5-5

package aqltest

import (
	"encoding/json"
	"regexp"
	"strings"
	"testing"
	"time"
)

type wcase struct {
	name      string
	stmt      string
	want      string   // exact tool result
	err       string   // exact error message
	errPrefix string   // start of the error message
	write     string   // the one write call "METHOD path"; "" means no write request
	body      string   // exact body of that write call
	calls     []string // exact calls, when not nil
	check     func(t *testing.T, f *fakeAha, result string)
}

// runWriteCases runs every case against its own unchanged fixture account.
func runWriteCases(t *testing.T, cases []wcase) {
	t.Helper()
	for _, c := range cases {
		c := c
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			f, s := fixtureServer(t)
			got, isErr := s.execute(c.stmt)
			switch {
			case c.want != "":
				if isErr || got != c.want {
					t.Errorf("statement %q\n got (isError=%v): %s\nwant: %s", c.stmt, isErr, got, c.want)
				}
			case c.err != "":
				if !isErr || got != c.err {
					t.Errorf("statement %q\n got (isError=%v): %s\nwant error: %s", c.stmt, isErr, got, c.err)
				}
			case c.errPrefix != "":
				if !isErr || !strings.HasPrefix(got, c.errPrefix) {
					t.Errorf("statement %q\n got (isError=%v): %s\nwant error that starts with: %s", c.stmt, isErr, got, c.errPrefix)
				}
			}
			var writes []apiCall
			for _, call := range f.getCalls() {
				if call.Method != "GET" {
					writes = append(writes, call)
				}
			}
			if c.write == "" {
				if len(writes) != 0 {
					t.Errorf("want no write request, got %q", f.callList())
				}
			} else {
				if len(writes) != 1 || writes[0].Method+" "+writes[0].Path != c.write {
					t.Errorf("want the one write request %s, got %q", c.write, f.callList())
				} else if c.body != "" && writes[0].Body != c.body {
					t.Errorf("body of %s is %s, want %s", c.write, writes[0].Body, c.body)
				}
			}
			if c.calls != nil {
				f.expectCalls(t, c.calls...)
			}
			if c.check != nil {
				c.check(t, f, got)
			}
		})
	}
}

const writableFeatures = "name, status, release, initiative, assigned_to, start_date, due_date, tags, description, and parent in INSERT. Custom fields, with UPDATE only: custom.customer, custom.effort_days, custom.go_live, custom.markets, custom.platforms, custom.priority, custom.release_notes, custom.reviewers"

// TestWriteExamples covers the EXAMPLES of execute, insert-statement,
// update-statement, delete-statement, check-write-values, write-request and
// the write rules of resolve-statement.
func TestWriteExamples(t *testing.T) {
	t.Parallel()
	runWriteCases(t, []wcase{
		// execute_result_envelope
		{name: "execute_result_envelope", stmt: "INSERT INTO features (parent, name) VALUES ('DEMO-R-3', 'Export to PDF')",
			want:  `{"id":"DEMO-7","name":"Export to PDF","parent":"DEMO-R-3","message":"Feature DEMO-7 created"}`,
			write: "POST /releases/DEMO-R-3/features", body: `{"feature":{"name":"Export to PDF"}}`,
			calls: []string{"POST /releases/DEMO-R-3/features"}},
		// insert_with_other_spellings
		{name: "insert_with_other_spellings", stmt: "INSERT INTO features (release_id, title, assignee) VALUES ('DEMO-R-2', 'Dark mode', 'me')",
			want:  `{"id":"DEMO-7","name":"Dark mode","parent":"DEMO-R-2","message":"Feature DEMO-7 created"}`,
			write: "POST /releases/DEMO-R-2/features", body: `{"feature":{"name":"Dark mode","assigned_to_user":"test.user@example.com"}}`},
		// insert_comment_with_apostrophe
		{name: "insert_comment_with_apostrophe", stmt: "INSERT INTO comments (parent, body) VALUES ('DEMO-3', 'It''s ready.')",
			write: "POST /features/DEMO-3/comments", body: `{"comment":{"body":"It's ready."}}`,
			check: func(t *testing.T, f *fakeAha, res string) {
				if k := objectKeys(t, []byte(res)); !equalStrings(k, []string{"id", "parent", "body", "created_at", "message"}) {
					t.Errorf("members %v of %s", k, res)
				}
				var r map[string]any
				_ = json.Unmarshal([]byte(res), &r)
				if id, _ := r["id"].(string); !regexp.MustCompile(`^[0-9]{6,}$`).MatchString(id) {
					t.Errorf("id is not a NumericId: %s", res)
				}
				if r["parent"] != "DEMO-3" || r["body"] != "It's ready." || r["message"] != "Comment added to DEMO-3" {
					t.Errorf("result %s", res)
				}
				if ts, _ := r["created_at"].(string); !regexp.MustCompile(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T`).MatchString(ts) {
					t.Errorf("created_at is not a timestamp: %s", res)
				}
			}},
		// insert_without_parent
		{name: "insert_without_parent", stmt: "INSERT INTO features (name) VALUES ('Dark mode')",
			err: "parent is required: INSERT needs the column parent with the id of a release. Form: INSERT INTO entity (parent, field, ...) VALUES ('parent id', 'value', ...)"},
		// insert_with_a_product_as_release
		{name: "insert_with_a_product_as_release", stmt: "INSERT INTO features (parent, name) VALUES ('DEMO', 'Dark mode')",
			err: "'DEMO' is a product, not a release. Use the id of one of its releases: DEMO-R-1 (What's next), DEMO-R-2 (Spring release), DEMO-R-3 (Summer release), DEMO-R-4 (Rider's cup release)"},
		// insert_under_an_unknown_release
		{name: "insert_under_an_unknown_release", stmt: "INSERT INTO features (parent, name) VALUES ('DEMO-R-99', 'Dark mode')",
			err:   "there is no release with the id 'DEMO-R-99'. To find the id, use the query tool: SELECT id, name FROM releases WHERE product = 'DEMO'",
			write: "POST /releases/DEMO-R-99/features",
			check: func(t *testing.T, f *fakeAha, res string) {
				f.mu.Lock()
				n := len(f.store["features"])
				f.mu.Unlock()
				if n != 6 {
					t.Errorf("the account has %d features, want 6", n)
				}
			}},
		// insert_goal_without_a_success_metric
		{name: "insert_goal_without_success_metric", stmt: "INSERT INTO goals (parent, name) VALUES ('DEMO', 'Win the cup')",
			err: "success_metric is required to create a goal"},
		{name: "insert_goal_with_empty_success_metric", stmt: "INSERT INTO goals (parent, name, success_metric) VALUES ('DEMO', 'Win the cup', '')",
			err: "success_metric is required to create a goal"},
		// update_status_in_any_case
		{name: "update_status_in_any_case", stmt: "UPDATE features SET status = 'in design' WHERE id = 'demo-2'",
			want:  `{"id":"DEMO-2","name":"Offline maps","status":"In design","message":"Feature DEMO-2 status changed to 'In design'"}`,
			write: "PUT /features/DEMO-2", body: `{"feature":{"workflow_status":"In design"}}`,
			check: func(t *testing.T, f *fakeAha, res string) {
				if f.countCalls("GET", "/features/DEMO-2") != 1 {
					t.Errorf("calls %q", f.callList())
				}
				for _, c := range f.getCalls() {
					if strings.HasSuffix(c.Path, "/features") {
						t.Errorf("a feature list was read: %q", f.callList())
					}
				}
			}},
		// update_assigned_to_me
		{name: "update_assigned_to_me", stmt: "UPDATE features SET assigned_to = 'me' WHERE id = 'DEMO-2'",
			want:  `{"id":"DEMO-2","name":"Offline maps","assigned_to":"test.user@example.com","message":"Feature DEMO-2 updated"}`,
			write: "PUT /features/DEMO-2"},
		// update_with_a_true_guard
		{name: "update_with_a_true_guard", stmt: "UPDATE features SET status = 'Shipped' WHERE id = 'DEMO-3' AND status = 'in development'",
			want:  `{"id":"DEMO-3","name":"Live dashboard","status":"Shipped","message":"Feature DEMO-3 status changed to 'Shipped'"}`,
			write: "PUT /features/DEMO-3"},
		// update_with_a_false_guard
		{name: "update_with_a_false_guard", stmt: "UPDATE features SET status = 'Shipped' WHERE id = 'DEMO-2' AND name = 'CSV export'",
			err:   "nothing was changed: feature DEMO-2 has name = 'Offline maps', not 'CSV export'",
			calls: []string{"GET /features/DEMO-2"}},
		// update_with_a_guard_for_no_value
		{name: "update_guard_for_no_value_true", stmt: "UPDATE features SET assigned_to = 'me' WHERE id = 'DEMO-2' AND assigned_to = ''",
			want:  `{"id":"DEMO-2","name":"Offline maps","assigned_to":"test.user@example.com","message":"Feature DEMO-2 updated"}`,
			write: "PUT /features/DEMO-2"},
		{name: "update_guard_for_no_value_false", stmt: "UPDATE features SET assigned_to = 'me' WHERE id = 'DEMO-1' AND assigned_to = ''",
			err: "nothing was changed: feature DEMO-1 has assigned_to = 'test.user@example.com', not ''"},
		// update_of_an_unknown_record
		{name: "update_of_an_unknown_record", stmt: "UPDATE features SET name = 'X' WHERE id = 'DEMO-99'",
			err: "there is no feature with the id 'DEMO-99'"},
		// update_sends_empty_text
		{name: "update_sends_empty_text", stmt: "UPDATE features SET description = '' WHERE id = 'DEMO-1'",
			want:  `{"id":"DEMO-1","name":"CSV export","description":null,"message":"Feature DEMO-1 updated"}`,
			write: "PUT /features/DEMO-1", body: `{"feature":{"description":""}}`},
		// update_with_a_date_without_quotes
		{name: "update_with_a_date_without_quotes", stmt: "UPDATE features SET due_date = 2026-12-01 WHERE id = 'DEMO-1'",
			want:  `{"id":"DEMO-1","name":"CSV export","due_date":"2026-12-01","message":"Feature DEMO-1 updated"}`,
			write: "PUT /features/DEMO-1"},
		// update_of_the_name_shows_it_once
		{name: "update_of_the_name_shows_it_once", stmt: "UPDATE features SET name = 'CSV export 2', due_date = '2026-05-01' WHERE id = 'DEMO-1'",
			want:  `{"id":"DEMO-1","name":"CSV export 2","due_date":"2026-05-01","message":"Feature DEMO-1 updated"}`,
			write: "PUT /features/DEMO-1", body: `{"feature":{"name":"CSV export 2","due_date":"2026-05-01"}}`},
		// update_sets_a_custom_field
		{name: "update_sets_a_custom_field", stmt: "UPDATE features SET custom.priority = 'low' WHERE id = 'demo-2'",
			want:  `{"id":"DEMO-2","name":"Offline maps","custom.priority":"Low","message":"Feature DEMO-2 updated"}`,
			write: "PUT /features/DEMO-2", body: `{"feature":{"custom_fields":{"priority":"Low"}}}`,
			calls: []string{"GET /custom_field_definitions", "GET /features/DEMO-2", "GET /custom_field_definitions/7000000000000000801/options", "PUT /features/DEMO-2"}},
		// update_with_a_custom_guard
		{name: "update_custom_guard_false", stmt: "UPDATE features SET status = 'Shipped' WHERE id = 'DEMO-1' AND custom.priority = 'Low'",
			err: "nothing was changed: feature DEMO-1 has custom.priority = 'High', not 'Low'"},
		{name: "update_custom_guard_true", stmt: "UPDATE features SET status = 'Shipped' WHERE id = 'DEMO-1' AND custom.priority = 'high'",
			want:  `{"id":"DEMO-1","name":"CSV export","status":"Shipped","message":"Feature DEMO-1 status changed to 'Shipped'"}`,
			write: "PUT /features/DEMO-1"},
		// delete_one_feature
		{name: "delete_one_feature", stmt: "DELETE FROM features WHERE id = 'DEMO-6'",
			want: `{"id":"DEMO-6","message":"Feature DEMO-6 deleted"}`, write: "DELETE /features/DEMO-6",
			calls: []string{"GET /features/DEMO-6", "DELETE /features/DEMO-6"}},
		// delete_a_release_through_its_product
		{name: "delete_a_release_through_its_product", stmt: "DELETE FROM releases WHERE id = 'DEMO-R-4'",
			want: `{"id":"DEMO-R-4","message":"Release DEMO-R-4 deleted"}`, write: "DELETE /products/" + demoID + "/releases/DEMO-R-4"},
		// delete_with_a_false_guard
		{name: "delete_with_a_false_guard", stmt: "DELETE FROM features WHERE id = 'DEMO-6' AND status = 'Shipped'",
			err: "nothing was changed: feature DEMO-6 has status = 'Under consideration', not 'Shipped'"},
		// delete_of_an_unknown_record
		{name: "delete_of_an_unknown_record", stmt: "DELETE FROM features WHERE id = 'DEMO-99'",
			err: "there is no feature with the id 'DEMO-99'"},
		// delete_with_a_custom_guard
		{name: "delete_custom_guard_false", stmt: "DELETE FROM features WHERE id = 'DEMO-2' AND custom.priority = 'High'",
			err: "nothing was changed: feature DEMO-2 has custom.priority = 'Medium', not 'High'"},
		{name: "delete_custom_guard_true", stmt: "DELETE FROM features WHERE id = 'DEMO-2' AND custom.priority = 'medium'",
			want: `{"id":"DEMO-2","message":"Feature DEMO-2 deleted"}`, write: "DELETE /features/DEMO-2"},
		// write_without_an_id_is_refused
		{name: "write_without_an_id", stmt: "UPDATE features SET name = 'X' WHERE status = 'Shipped'",
			err:   "one statement changes one record: the WHERE must start with id = '...'. Further conditions are joined with AND and have the form field = 'value'. To change several records, find their ids with the query tool and send one statement per record.",
			calls: none},
		{name: "write_with_or", stmt: "UPDATE features SET name = 'X' WHERE id = 'DEMO-1' OR id = 'DEMO-2'",
			err:   "one statement changes one record: the WHERE must start with id = '...'. Further conditions are joined with AND and have the form field = 'value'. To change several records, find their ids with the query tool and send one statement per record.",
			calls: none},
		// insert_with_two_rows_is_refused
		{name: "insert_with_two_rows", stmt: "INSERT INTO features (parent, name) VALUES ('DEMO-R-3', 'A'), ('DEMO-R-3', 'B')",
			err: "one INSERT creates one record. Send one statement per record."},
		// insert_with_an_unknown_column_is_refused
		{name: "insert_with_an_unknown_column", stmt: "INSERT INTO features (parent, name, bogus) VALUES ('DEMO-R-3', 'A', 'x')",
			err: "unknown field 'bogus' on features. Fields of features that can be set: " + writableFeatures},
		// update_of_a_field_that_is_set_in_insert_only
		{name: "update_of_insert_only_field", stmt: "UPDATE goals SET success_metric = 'Weekly viewers' WHERE id = 'DEMO-G-1'",
			err: "the field success_metric of goals can be set in INSERT only. Fields of goals that can be set: name, success_metric (INSERT only), status, progress, description, and parent in INSERT",
			check: func(t *testing.T, f *fakeAha, res string) {
				if f.countCalls("GET", "/goals/DEMO-G-1") != 0 {
					t.Errorf("the goal was read: %q", f.callList())
				}
			}},
		// assignment_of_a_word_or_an_expression
		{name: "assignment_of_a_word", stmt: "UPDATE features SET name = name WHERE id = 'DEMO-1'",
			err: "text goes in single quotes: write 'name' instead of name", calls: none},
		{name: "assignment_of_an_expression", stmt: "UPDATE features SET name = name + ' (old)' WHERE id = 'DEMO-1'",
			err: "unexpected character + at position 33. Remove it, or put the text in single quotes: 'like this'.", calls: none},
		// null_cannot_be_written
		{name: "null_cannot_be_written", stmt: "UPDATE features SET due_date = NULL WHERE id = 'DEMO-1'",
			err: "NULL cannot be written. Leave the field out.", calls: none},
		// write_to_a_read_only_entity
		{name: "write_to_users", stmt: "UPDATE users SET name = 'X' WHERE id = '7000000000000000901'",
			err: "users cannot be changed. Entities that can be changed: releases, features, epics, requirements, initiatives, goals, ideas, comments", calls: none},
		// products_cannot_be_changed
		{name: "products_cannot_be_changed", stmt: "INSERT INTO products (name, key) VALUES ('New product', 'NEW')",
			err: "products cannot be changed. Entities that can be changed: releases, features, epics, requirements, initiatives, goals, ideas, comments", calls: none},
		// a_field_that_is_given_twice
		{name: "status_twice", stmt: "UPDATE features SET status = 'Shipped', status = 'In design' WHERE id = 'DEMO-2'",
			err: "the field status is given twice. A statement sets each field once.", calls: none},
		{name: "release_and_parent", stmt: "UPDATE features SET release = 'DEMO-R-3', parent = 'DEMO-R-1' WHERE id = 'DEMO-2'",
			err: "the field release is given twice. A statement sets each field once."},
		{name: "body_and_text", stmt: "INSERT INTO comments (parent, body, text) VALUES ('DEMO-3', 'one', 'two')",
			err: "the field body is given twice. A statement sets each field once.", calls: none},
		{name: "custom_twice", stmt: "UPDATE features SET custom.customer = 'Acme', custom.CUSTOMER = 'Globex' WHERE id = 'DEMO-2'",
			err: "the field custom.customer is given twice. A statement sets each field once."},
		// insert_with_a_custom_field_is_refused
		{name: "insert_with_custom_field", stmt: "INSERT INTO features (parent, name, custom.priority) VALUES ('DEMO-R-3', 'A', 'High')",
			err: "custom fields cannot be set in INSERT. Leave out custom.priority, create the record, and then send: UPDATE features SET custom.priority = '...' WHERE id = '...'"},
		{name: "insert_with_bare_custom_key", stmt: "INSERT INTO features (parent, name, priority) VALUES ('DEMO-R-3', 'A', 'High')",
			err: "custom fields cannot be set in INSERT. Leave out custom.priority, create the record, and then send: UPDATE features SET custom.priority = '...' WHERE id = '...'"},
		// custom_field_that_cannot_be_set
		{name: "custom_field_that_cannot_be_set", stmt: "UPDATE features SET custom.value_score = 40 WHERE id = 'DEMO-1'",
			err: "the field custom.value_score of features cannot be set. Fields of features that can be set: " + writableFeatures,
			check: func(t *testing.T, f *fakeAha, res string) {
				if f.countCalls("GET", "/features/DEMO-1") != 0 {
					t.Errorf("the feature was read: %q", f.callList())
				}
			}},
		// tags_are_split_at_commas
		{name: "tags_are_split_at_commas", stmt: "UPDATE features SET tags = 'export, csv ,' WHERE id = 'DEMO-1'",
			want:  `{"id":"DEMO-1","name":"CSV export","tags":"export, csv","message":"Feature DEMO-1 updated"}`,
			write: "PUT /features/DEMO-1", body: `{"feature":{"tags":"export,csv"}}`},
		// unknown_status_lists_the_statuses
		{name: "unknown_status", stmt: "UPDATE features SET status = 'Done' WHERE id = 'DEMO-2'",
			err: "workflow status 'Done' not found for feature; valid statuses: Under consideration, In design, Ready to develop, In development, Shipped, Will not implement"},
		// status_of_an_epic
		{name: "status_of_an_epic", stmt: "UPDATE epics SET status = 'in development' WHERE id = 'DEMO-E-1'",
			want:  `{"id":"DEMO-E-1","name":"Race day","status":"In development","message":"Epic DEMO-E-1 status changed to 'In development'"}`,
			write: "PUT /epics/DEMO-E-1", body: `{"epic":{"workflow_status":"In development"}}`},
		{name: "status_of_an_epic_unknown", stmt: "UPDATE epics SET status = 'On track' WHERE id = 'DEMO-E-1'",
			err: "workflow status 'On track' not found for epic; valid statuses: Under consideration, In design, Ready to develop, In development, Shipped, Will not implement"},
		// date_that_is_not_a_date
		{name: "date_that_is_not_a_date", stmt: "UPDATE features SET due_date = 'next friday' WHERE id = 'DEMO-1'",
			err: "due_date: invalid date 'next friday', use YYYY-MM-DD"},
		// user_by_name
		{name: "user_by_name", stmt: "UPDATE features SET assigned_to = 'Second User' WHERE id = 'DEMO-2'",
			err: "assigned_to: there is no user 'Second User'. Use an e-mail address, or 'me' for yourself"},
		// custom_values_are_checked_by_kind
		{name: "custom_values_checked_by_kind", stmt: "UPDATE features SET custom.effort_days = '4.5', custom.go_live = 2026-09-01, custom.customer = 'Initech', custom.platforms = 'ios, web' WHERE id = 'DEMO-2'",
			want:  `{"id":"DEMO-2","name":"Offline maps","custom.effort_days":4.5,"custom.go_live":"2026-09-01","custom.customer":"Initech","custom.platforms":"iOS, Web","message":"Feature DEMO-2 updated"}`,
			write: "PUT /features/DEMO-2", body: `{"feature":{"custom_fields":{"effort_days":4.5,"go_live":"2026-09-01","customer":"Initech","platforms":["iOS","Web"]}}}`},
		// option_that_is_not_in_the_list
		{name: "option_not_in_list", stmt: "UPDATE features SET custom.priority = 'Urgent' WHERE id = 'DEMO-2'",
			err: "custom.priority: there is no option 'Urgent'. Options: High, Medium, Low"},
		{name: "tag_option_not_in_list", stmt: "UPDATE features SET custom.platforms = 'web, Linux' WHERE id = 'DEMO-2'",
			err: "custom.platforms: there is no option 'Linux'. Options: Web, iOS, Android"},
		{name: "custom_number_wrong", stmt: "UPDATE features SET custom.effort_days = 'many' WHERE id = 'DEMO-2'",
			err: "custom.effort_days must be a number"},
		{name: "custom_user_by_name", stmt: "UPDATE features SET custom.reviewers = 'Second User' WHERE id = 'DEMO-2'",
			err: "custom.reviewers: there is no user 'Second User'. Use an e-mail address, or 'me' for yourself"},
		// body_of_an_update_request
		{name: "body_of_an_update_request", stmt: "UPDATE features SET status = 'in design', assigned_to = 'me', due_date = '2026-07-01' WHERE id = 'DEMO-2'",
			write: "PUT /features/DEMO-2", body: `{"feature":{"workflow_status":"In design","assigned_to_user":"test.user@example.com","due_date":"2026-07-01"}}`},
		// body_of_a_create_request
		{name: "body_of_a_create_request", stmt: "INSERT INTO releases (parent, name, release_date, description) VALUES ('demo', 'Winter release', '2027-01-31', 'Maintenance only')",
			write: "POST /products/" + demoID + "/releases", body: `{"release":{"name":"Winter release","release_date":"2027-01-31","theme":"Maintenance only"}}`},
		// body_with_custom_fields
		{name: "body_with_custom_fields", stmt: "UPDATE features SET due_date = '2026-05-01', custom.markets = 'EMEA, LATAM ,', custom.reviewers = 'me, second.user@example.com', start_date = '2026-04-01', custom.release_notes = 'Ready.' WHERE id = 'DEMO-1'",
			want:  `{"id":"DEMO-1","name":"CSV export","due_date":"2026-05-01","custom.markets":"EMEA, LATAM","custom.reviewers":"test.user@example.com, second.user@example.com","start_date":"2026-04-01","custom.release_notes":"Ready.","message":"Feature DEMO-1 updated"}`,
			write: "PUT /features/DEMO-1", body: `{"feature":{"due_date":"2026-05-01","custom_fields":{"markets":["EMEA","LATAM"],"reviewers":["7000000000000000900","second.user@example.com"],"release_notes":"Ready."},"start_date":"2026-04-01"}}`},
		// bodies_for_a_goal
		{name: "create_goal", stmt: "INSERT INTO goals (parent, name, success_metric, status) VALUES ('DEMO', 'Win the cup', 'Podium places', 'at risk')",
			write: "POST /products/" + demoID + "/goals", body: `{"goal":{"name":"Win the cup","success_metric":{"name":"Podium places","workflow_status":"At risk"}}}`,
			check: func(t *testing.T, f *fakeAha, res string) {
				var r map[string]any
				_ = json.Unmarshal([]byte(res), &r)
				if r["message"] != "Goal DEMO-G-2 created" {
					t.Errorf("result %s", res)
				}
			}},
		{name: "update_goal_status", stmt: "UPDATE goals SET status = 'achieved' WHERE id = 'DEMO-G-1'",
			want:  `{"id":"DEMO-G-1","name":"Grow the audience","status":"Achieved","message":"Goal DEMO-G-1 status changed to 'Achieved'"}`,
			write: "PUT /goals/DEMO-G-1", body: `{"goal":{"workflow_status":"Achieved"}}`},
		// articles_and_ids_in_messages
		{name: "name_required_for_an_idea", stmt: "INSERT INTO ideas (parent) VALUES ('DEMO')",
			err: "name is required to create an idea"},
		{name: "unknown_requirement_as_parent", stmt: "INSERT INTO comments (parent, body) VALUES ('DEMO-1-9', 'c')",
			err:   "there is no requirement with the id 'DEMO-1-9'. To find the id, use the query tool: SELECT id, name FROM requirements WHERE feature = 'DEMO-1'",
			write: "POST /requirements/DEMO-1-9/comments"},
	})
}

var logLine = regexp.MustCompile(`^([0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z) execute account=(\S+) op=(\S+) entity=(\S+) id=(\S+) result=(\S+)$`)

func newLines(before, after string) []string {
	rest := strings.TrimPrefix(after, before)
	var out []string
	for _, l := range strings.Split(rest, "\n") {
		if strings.TrimSpace(l) != "" {
			out = append(out, l)
		}
	}
	return out
}

// TestExecuteLogLine covers execute_writes_a_log_line and
// execute_logs_a_refused_statement.
func TestExecuteLogLine(t *testing.T) {
	t.Parallel()
	t.Run("execute_writes_a_log_line", func(t *testing.T) {
		t.Parallel()
		f, s := fixtureServer(t)
		_ = f
		before := s.stderr.String()
		start := time.Now().UTC().Truncate(time.Second)
		res, isErr := s.execute("UPDATE features SET status = 'shipped' WHERE id = 'demo-1'")
		end := time.Now().UTC()
		want := `{"id":"DEMO-1","name":"CSV export","status":"Shipped","message":"Feature DEMO-1 status changed to 'Shipped'"}`
		if isErr || res != want {
			t.Errorf("result %s", res)
		}
		time.Sleep(200 * time.Millisecond)
		lines := newLines(before, s.stderr.String())
		if len(lines) != 1 {
			t.Fatalf("want one new line on stderr, got %q", lines)
		}
		m := logLine.FindStringSubmatch(lines[0])
		if m == nil || m[2] != "example" || m[3] != "update" || m[4] != "features" || m[5] != "DEMO-1" || m[6] != "ok" {
			t.Fatalf("log line %q", lines[0])
		}
		ts, err := time.Parse("2006-01-02T15:04:05Z", m[1])
		if err != nil || ts.Before(start) || ts.After(end) {
			t.Errorf("time %s is not between %s and %s", m[1], start, end)
		}
	})
	t.Run("execute_logs_a_refused_statement", func(t *testing.T) {
		t.Parallel()
		f, s := fixtureServer(t)
		before := s.stderr.String()
		res, isErr := s.execute("DELETE FROM features WHERE name = 'CSV export'")
		if !isErr || !strings.HasPrefix(res, "one statement changes one record: the WHERE must start with id = '...'.") {
			t.Errorf("result %s", res)
		}
		time.Sleep(200 * time.Millisecond)
		after := s.stderr.String()
		lines := newLines(before, after)
		if len(lines) != 1 {
			t.Fatalf("want one new line, got %q", lines)
		}
		m := logLine.FindStringSubmatch(lines[0])
		if m == nil || m[2] != "example" || m[3] != "none" || m[4] != "none" || m[5] != "none" || m[6] != "syntax" {
			t.Errorf("log line %q", lines[0])
		}
		if strings.Contains(after, "CSV export") || strings.Contains(after, "fixture-key") {
			t.Errorf("stderr has the statement or the credential: %s", after)
		}
		f.expectCalls(t)
	})
	t.Run("execute_rejects_unknown_parameter", func(t *testing.T) {
		t.Parallel()
		f, s := fixtureServer(t)
		res, isErr := s.callTool("execute", map[string]any{"query": "DELETE FROM features WHERE id = 'DEMO-6'"})
		if !isErr || res != "tool execute has one parameter: statement (one AQL statement). It does not accept: query. Pass the statement as statement." {
			t.Errorf("result %s", res)
		}
		f.expectCalls(t)
	})
	t.Run("execute_requires_a_statement", func(t *testing.T) {
		t.Parallel()
		f, s := fixtureServer(t)
		res, isErr := s.callTool("execute", map[string]any{"statement": "  "})
		if !isErr || res != "statement parameter is required: one INSERT, UPDATE or DELETE statement" {
			t.Errorf("result %s", res)
		}
		f.expectCalls(t)
	})
}
