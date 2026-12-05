// generated from spec: aha-aql.spec.md sha256:3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd
// tests by: claude-opus-5-5

package aqltest

import (
	"strings"
	"testing"
)

// fixtureServer starts FakeAha and a server in stdio mode with the fixture
// Account, answers the tool list (so that the ExampleKey is chosen, as the
// examples assume) and forgets the calls of that.
func fixtureServer(t *testing.T, extraEnv ...string) (*fakeAha, *stdioServer) {
	t.Helper()
	f := newFake(t)
	s := startStdio(t, f.stdioEnv(t, extraEnv...))
	s.initialize()
	s.listTools()
	f.reset()
	return f, s
}

type qcase struct {
	name      string
	tool      string // "query" (default) or "execute"
	stmt      string
	want      string   // the exact tool result
	err       string   // the exact message of an error result
	errPrefix string   // the start of the message of an error result
	calls     []string // the exact calls, when not nil
}

func runCases(t *testing.T, f *fakeAha, s *stdioServer, cases []qcase) {
	t.Helper()
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f.reset()
			var got string
			var isErr bool
			if c.tool == "execute" {
				got, isErr = s.execute(c.stmt)
			} else {
				got, isErr = s.query(c.stmt)
			}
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
			if c.calls != nil {
				f.expectCalls(t, c.calls...)
			}
			f.expectNoWrite(t)
		})
	}
}

var none = []string{}

// TestReadExamples covers the EXAMPLES of read-statement, resolve-statement,
// resolve-names, resolve-product, plan-fetch, convert-record,
// evaluate-condition, build-rows, entity-catalog and custom-fields whose
// THEN is an exact tool result or message on the unchanged fixture.
func TestReadExamples(t *testing.T) {
	t.Parallel()
	f, s := fixtureServer(t)
	runCases(t, f, s, []qcase{
		// query_result_envelope
		{name: "query_result_envelope", stmt: "SELECT id, name, status FROM features WHERE release = 'DEMO-R-3'",
			want:  `{"entity":"features","scope":"release DEMO-R-3","count":3,"records":[{"id":"DEMO-3","name":"Live dashboard","status":"In development"},{"id":"DEMO-4","name":"Live video feed","status":"Under consideration"},{"id":"DEMO-5","name":"Rider's handbook","status":"Shipped"}]}`,
			calls: []string{"GET /releases/DEMO-R-3/features"}},
		// query_refuses_write_statements
		{name: "query_refuses_write_statements", stmt: "UPDATE features SET name = 'X' WHERE id = 'DEMO-1'",
			err: "query only reads. Use the execute tool for INSERT, UPDATE and DELETE.", calls: none},
		// execute_refuses_read_statements
		{name: "execute_refuses_read_statements", tool: "execute", stmt: "SELECT id FROM features WHERE product = 'DEMO'",
			err: "execute only changes data. Use the query tool for SELECT and DESCRIBE.", calls: none},
		// count_per_status
		{name: "count_per_status", stmt: "SELECT status, COUNT(*) FROM features WHERE product = 'DEMO' GROUP BY status",
			want: `{"entity":"features","scope":"product DEMO","count":4,"records":[{"status":"In design","COUNT(*)":1},{"status":"Under consideration","COUNT(*)":3},{"status":"In development","COUNT(*)":1},{"status":"Shipped","COUNT(*)":1}]}`},
		// star_shows_default_fields
		{name: "star_shows_default_fields", stmt: "SELECT * FROM features WHERE product = 'DEMO' AND status = 'under consideration'",
			want: `{"entity":"features","scope":"product DEMO","count":3,"records":[{"id":"DEMO-2","name":"Offline maps","status":"Under consideration","release":"DEMO-R-2"},{"id":"DEMO-4","name":"Live video feed","status":"Under consideration","release":"DEMO-R-3"},{"id":"DEMO-6","name":"Route planner","status":"Under consideration","release":"DEMO-R-1"}],"note":"* shows id, name, status, release. Other fields of features: initiative, epic, assigned_to, product, start_date, due_date, tags, score, progress, description, created_at, updated_at, url."}`},
		// field_without_value_is_null
		{name: "field_without_value_is_null", stmt: "SELECT id, assigned_to FROM features WHERE release = 'DEMO-R-2'",
			want: `{"entity":"features","scope":"release DEMO-R-2","count":2,"records":[{"id":"DEMO-1","assigned_to":"test.user@example.com"},{"id":"DEMO-2","assigned_to":null}]}`},
		// label_is_the_word_of_the_statement
		{name: "label_is_the_word_of_the_statement", stmt: "SELECT ref_num, title FROM features WHERE release_id = 'DEMO-R-2'",
			want: `{"entity":"features","scope":"release DEMO-R-2","count":2,"records":[{"ref_num":"DEMO-1","title":"CSV export"},{"ref_num":"DEMO-2","title":"Offline maps"}]}`},
		// name_equality_and_search
		{name: "name_equality", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND name = 'live'",
			want: `{"entity":"features","scope":"product DEMO","count":0,"records":[],"note":"No feature has exactly the name 'live'. name = compares the whole name; to search inside names use: name CONTAINS 'live'"}`},
		{name: "name_contains", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND name CONTAINS 'live'",
			want: `{"entity":"features","scope":"product DEMO","count":2,"records":[{"id":"DEMO-3"},{"id":"DEMO-4"}]}`},
		{name: "name_equality_any_case", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND name = 'offline MAPS'",
			want: `{"entity":"features","scope":"product DEMO","count":1,"records":[{"id":"DEMO-2"}]}`},
		// unknown_id_gives_an_empty_result
		{name: "unknown_id_gives_an_empty_result", stmt: "SELECT * FROM features WHERE id = 'DEMO-99'",
			want:  `{"entity":"features","scope":"feature DEMO-99","count":0,"records":[],"note":"There is no feature with the id 'DEMO-99'."}`,
			calls: []string{"GET /features/DEMO-99"}},
		// record_that_exists_and_does_not_match
		{name: "record_exists_and_does_not_match", stmt: "SELECT id FROM features WHERE id = 'demo-1' AND status = 'Shipped'",
			want: `{"entity":"features","scope":"feature DEMO-1","count":0,"records":[],"note":"The feature DEMO-1 exists, and another condition of the statement is not true for it. To see the record: SELECT * FROM features WHERE id = 'DEMO-1'"}`},
		{name: "record_exists_two_ids", stmt: "SELECT id FROM features WHERE id = 'DEMO-1' AND id = 'DEMO-2'",
			want: `{"entity":"features","scope":"feature DEMO-1","count":0,"records":[],"note":"The feature DEMO-1 exists, and another condition of the statement is not true for it. To see the record: SELECT * FROM features WHERE id = 'DEMO-1'"}`},
		{name: "record_exists_limit_0", stmt: "SELECT id FROM features WHERE id = 'DEMO-1' LIMIT 0",
			want: `{"entity":"features","scope":"feature DEMO-1","count":0,"total":1,"records":[]}`},
		// statuses_of_an_entity_that_has_none
		{name: "statuses_of_an_entity_that_has_none", stmt: "SELECT name FROM statuses WHERE product = 'DEMO' AND entity = 'comments'",
			want: `{"entity":"statuses","scope":"product DEMO","count":0,"records":[],"note":"DEMO has statuses for: releases, features, epics, requirements, initiatives, goals, ideas."}`},
		// releases_need_a_product
		{name: "releases_need_a_product", stmt: "SELECT id, name FROM releases",
			err: "releases are listed per product: add product = '...' to WHERE. Example: SELECT id, name, release_date FROM releases WHERE product = 'PROD'", calls: none},
		// star_with_an_id_shows_custom_values (last WHEN)
		{name: "custom_field_by_name_with_id", stmt: "SELECT id, custom.priority FROM features WHERE id = 'DEMO-1'",
			want: `{"entity":"features","scope":"feature DEMO-1","count":1,"records":[{"id":"DEMO-1","custom.priority":"High"}]}`},
		// custom_fields_in_group_by_and_order_by
		{name: "custom_group_by", stmt: "SELECT custom.priority, COUNT(*) FROM features WHERE product = 'DEMO' AND custom.priority IS NOT NULL GROUP BY custom.priority",
			want: `{"entity":"features","scope":"product DEMO","count":2,"records":[{"custom.priority":"High","COUNT(*)":2},{"custom.priority":"Medium","COUNT(*)":1}]}`},
		{name: "custom_sum", stmt: "SELECT SUM(custom.effort_days) FROM features WHERE product = 'DEMO'",
			want: `{"entity":"features","scope":"product DEMO","count":1,"records":[{"SUM(custom.effort_days)":23.5}]}`},
		{name: "custom_order_by", stmt: "SELECT id, custom.effort_days FROM features WHERE product = 'DEMO' ORDER BY custom.effort_days DESC LIMIT 2",
			want: `{"entity":"features","scope":"product DEMO","count":2,"total":6,"records":[{"id":"DEMO-1","custom.effort_days":12.5},{"id":"DEMO-2","custom.effort_days":8}]}`},
		// doubled_apostrophe_in_text
		{name: "doubled_apostrophe_in_text", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND name = 'Rider''s handbook'",
			want: `{"entity":"features","scope":"product DEMO","count":1,"records":[{"id":"DEMO-5"}]}`},
		// date_without_quotes
		{name: "date_without_quotes", stmt: "SELECT id FROM releases WHERE product = 'DEMO' AND release_date > 2026-06-01",
			want: `{"entity":"releases","scope":"product DEMO","count":2,"records":[{"id":"DEMO-R-3"},{"id":"DEMO-R-4"}]}`},
		// errors_of_libaql_are_the_tool_result
		{name: "libaql_unclosed_text", stmt: "SELECT id FROM features WHERE name = 'Offline maps",
			err: "the text that starts with the apostrophe at position 38 is not closed. Text goes in single quotes: 'like this'.", calls: none},
		{name: "libaql_text_after_statement", stmt: "SELECT id FROM features WHERE product = 'DEMO' LIMIT 5 please",
			err: "cannot read the statement at position 56 (please): expected the end of the statement, or JOIN, WHERE, GROUP BY, HAVING, ORDER BY, LIMIT in this order. Form: SELECT fields FROM entity [JOIN entity ON a.field = b.field] [WHERE field = 'value' [AND ...]] [GROUP BY field [HAVING COUNT(*) > 1]] [ORDER BY field [DESC]] [LIMIT n]. Example: SELECT id, name, status FROM features WHERE release = 'PROD-R-3'", calls: none},
		{name: "libaql_describe_with_where", stmt: "DESCRIBE features WHERE product = 'DEMO'",
			err: "DESCRIBE features lists the fields of features and takes nothing else. To read records: SELECT id, name, status FROM features WHERE release = 'PROD-R-3'"},
		{name: "libaql_left_join", stmt: "SELECT f.name FROM features f LEFT JOIN releases r ON f.release = r.id",
			err: "LEFT JOIN is not supported. JOIN returns the records that have a partner in the other entity. Form: SELECT fields FROM entity a JOIN entity b ON a.field = b.field"},
		{name: "libaql_update_without_where", tool: "execute", stmt: "UPDATE features SET name = 'X'",
			err: "UPDATE needs WHERE id = '...' with the id of the one record to change. Forms: INSERT INTO entity (field, ...) VALUES ('value', ...) | UPDATE entity SET field = 'value', ... WHERE id = 'id' | DELETE FROM entity WHERE id = 'id'", calls: none},
		// apostrophe_inside_a_word_is_read_as_text
		{name: "apostrophe_inside_a_word", stmt: "SELECT id FROM releases WHERE product = 'DEMO' AND name = 'Rider's cup release'",
			want: `{"entity":"releases","scope":"product DEMO","count":1,"records":[{"id":"DEMO-R-4"}]}`},
		// strict_reading_is_kept
		{name: "strict_reading_is_kept", stmt: "SELECT id FROM features WHERE release='DEMO-R-3'AND status='Shipped'",
			want: `{"entity":"features","scope":"release DEMO-R-3","count":1,"records":[{"id":"DEMO-5"}]}`},
		// statements_without_select
		{name: "from_without_select", stmt: "FROM releases WHERE product = 'DEMO'",
			want: `{"entity":"releases","scope":"product DEMO","count":4,"records":[{"id":"DEMO-R-1","name":"What's next","release_date":null,"parking_lot":true},{"id":"DEMO-R-2","name":"Spring release","release_date":"2026-03-31","parking_lot":false},{"id":"DEMO-R-3","name":"Summer release","release_date":"2026-06-30","parking_lot":false},{"id":"DEMO-R-4","name":"Rider's cup release","release_date":"2026-12-15","parking_lot":false}],"note":"* shows id, name, release_date, parking_lot. Other fields of releases: start_date, status, released, product, progress, description, created_at, url."}`},
		{name: "count_without_select", stmt: "COUNT(*) FROM features WHERE product = 'DEMO'",
			want: `{"entity":"features","scope":"product DEMO","count":1,"records":[{"COUNT(*)":6}]}`},
		// id_or_entity_alone
		{name: "id_alone", stmt: "DEMO-3",
			err: "DEMO-3 is an id, not a statement. To read that record: SELECT * FROM features WHERE id = 'DEMO-3'", calls: none},
		{name: "id_alone_lower_case", stmt: "demo-3",
			err: "DEMO-3 is an id, not a statement. To read that record: SELECT * FROM features WHERE id = 'DEMO-3'"},
		{name: "entity_alone", stmt: "features",
			err: "features is an entity, not a statement. To list its records: SELECT id, name, status FROM features WHERE release = 'PROD-R-3'. To see its fields: DESCRIBE features"},
		{name: "long_id_alone", stmt: strings.Repeat("A", 41) + "-1", errPrefix: "a statement starts with SELECT or DESCRIBE."},
		// label_of_a_custom_field
		{name: "label_of_a_custom_field", stmt: "SELECT f.custom.priority, f.custom.customer AS customer FROM features f WHERE id = 'DEMO-1'",
			want: `{"entity":"features","scope":"feature DEMO-1","count":1,"records":[{"custom.priority":"High","customer":"Acme"}]}`},
		// labels_of_select_items
		{name: "count_1", stmt: "SELECT COUNT(1) FROM features WHERE product = 'DEMO'",
			want: `{"entity":"features","scope":"product DEMO","count":1,"records":[{"COUNT(*)":6}]}`},
		{name: "quoted_label", stmt: "SELECT id AS 'feature id' FROM features WHERE release = 'DEMO-R-2'",
			want: `{"entity":"features","scope":"release DEMO-R-2","count":2,"records":[{"feature id":"DEMO-1"},{"feature id":"DEMO-2"}]}`},
		// keys_and_arguments_that_are_refused
		{name: "order_by_field_not_grouped", stmt: "SELECT status, COUNT(*) FROM features WHERE product = 'DEMO' GROUP BY status ORDER BY name",
			errPrefix: "cannot read the statement at position 87 (name): expected a field of GROUP BY, a selected field or an aggregate after ORDER BY.", calls: none},
		{name: "order_by_aggregate_without_groups", stmt: "SELECT id FROM features WHERE product = 'DEMO' ORDER BY COUNT(*)",
			errPrefix: "cannot read the statement at position 57 (COUNT(*)): expected a field name."},
		{name: "sum_star", stmt: "SELECT SUM(*) FROM features WHERE product = 'DEMO'",
			errPrefix: "cannot read the statement at position 12 (*) FROM features WHERE p): expected a field inside SUM( )."},
		// a_row_has_each_label_once
		{name: "repeated_items", stmt: "SELECT id, id, f.name, name FROM features f WHERE release = 'DEMO-R-2'",
			want: `{"entity":"features","scope":"release DEMO-R-2","count":2,"records":[{"id":"DEMO-1","name":"CSV export"},{"id":"DEMO-2","name":"Offline maps"}]}`},
		{name: "count_star_and_count_1", stmt: "SELECT COUNT(*), COUNT(1) FROM features WHERE product = 'DEMO'",
			want: `{"entity":"features","scope":"product DEMO","count":1,"records":[{"COUNT(*)":6}]}`},
		{name: "group_by_twice", stmt: "SELECT COUNT(*) FROM features WHERE product = 'DEMO' GROUP BY status, workflow_status",
			want: `{"entity":"features","scope":"product DEMO","count":4,"records":[{"status":"In design","COUNT(*)":1},{"status":"Under consideration","COUNT(*)":3},{"status":"In development","COUNT(*)":1},{"status":"Shipped","COUNT(*)":1}]}`},
		{name: "two_labels_id", stmt: "SELECT id, name AS id FROM features WHERE release = 'DEMO-R-2'",
			err: "two select items have the label 'id'. Give one of them another label, in the form: field AS label", calls: none},
		{name: "label_of_group_field", stmt: "SELECT COUNT(*) AS status FROM features WHERE product = 'DEMO' GROUP BY status",
			err: "the label 'status' is also the name of a field of features. Choose another label, in the form: field AS label"},
		{name: "label_with_star", stmt: "SELECT *, name AS id FROM features WHERE release = 'DEMO-R-2'",
			err: "the label 'id' is also the name of a field of features. Choose another label, in the form: field AS label"},
		// values_that_do_not_fit_the_type
		{name: "timestamp_value", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND created_at > '01.02.2026'",
			err: "created_at is a timestamp: write the value as 'YYYY-MM-DD' or 'YYYY-MM-DDThh:mm:ssZ'. Got '01.02.2026'.", calls: none},
		{name: "date_value", stmt: "SELECT id FROM releases WHERE product = 'DEMO' AND release_date = '2026-02-30'",
			err: "release_date is a date: write the value as 'YYYY-MM-DD'. Got '2026-02-30'.", calls: none},
		{name: "number_value", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND score > 'abc'",
			err: "score is a number: write the value as 5 or 2.5. Got 'abc'."},
		{name: "boolean_order", stmt: "SELECT id FROM releases WHERE product = 'DEMO' AND released > 0",
			err: "released is true or false: compare it with = or !=, for example released = TRUE"},
		// goal_status_from_the_success_metric
		{name: "goal_status_from_the_success_metric", stmt: "SELECT id, success_metric, status FROM goals WHERE product = 'DEMO'",
			want: `{"entity":"goals","scope":"product DEMO","count":1,"records":[{"id":"DEMO-G-1","success_metric":"Monthly viewers","status":"On track"}]}`},
		// release_of_an_epic
		{name: "release_of_an_epic", stmt: "SELECT id, release FROM epics WHERE product = 'DEMO'",
			want: `{"entity":"epics","scope":"product DEMO","count":1,"records":[{"id":"DEMO-E-1","release":"DEMO-R-3"}]}`},
		{name: "epics_of_a_release", stmt: "SELECT name FROM epics WHERE release = 'demo-r-3'",
			want:  `{"entity":"epics","scope":"release DEMO-R-3","count":1,"records":[{"name":"Race day"}]}`,
			calls: []string{"GET /releases/DEMO-R-3/epics"}},
		// statuses_of_an_entity
		{name: "statuses_of_features", stmt: "SELECT name FROM statuses WHERE product = 'DEMO' AND entity = 'features'",
			want: `{"entity":"statuses","scope":"product DEMO","count":6,"records":[{"name":"Under consideration"},{"name":"In design"},{"name":"Ready to develop"},{"name":"In development"},{"name":"Shipped"},{"name":"Will not implement"}]}`},
		{name: "statuses_singular", stmt: "SELECT name FROM statuses WHERE product = 'demo' AND entity = 'feature'",
			want: `{"entity":"statuses","scope":"product DEMO","count":6,"records":[{"name":"Under consideration"},{"name":"In design"},{"name":"Ready to develop"},{"name":"In development"},{"name":"Shipped"},{"name":"Will not implement"}]}`},
		{name: "statuses_of_epics", stmt: "SELECT name FROM statuses WHERE product = 'DEMO' AND entity = 'epics'",
			want: `{"entity":"statuses","scope":"product DEMO","count":6,"records":[{"name":"Under consideration"},{"name":"In design"},{"name":"Ready to develop"},{"name":"In development"},{"name":"Shipped"},{"name":"Will not implement"}]}`},
		{name: "statuses_named_shipped", stmt: "SELECT entity FROM statuses WHERE product = 'DEMO' AND name = 'Shipped'",
			want: `{"entity":"statuses","scope":"product DEMO","count":5,"records":[{"entity":"releases"},{"entity":"features"},{"entity":"epics"},{"entity":"requirements"},{"entity":"ideas"}]}`},
		// current_user
		{name: "current_user", stmt: "SELECT email FROM me",
			want: `{"entity":"me","scope":"current user","count":1,"records":[{"email":"test.user@example.com"}]}`, calls: []string{"GET /me"}},
		// comments_of_a_record
		{name: "comments_of_a_record", stmt: "SELECT body, user FROM comments WHERE parent = 'DEMO-3'",
			want: `{"entity":"comments","scope":"feature DEMO-3","count":1,"records":[{"body":"Verified with the provider.","user":"Test User"}]}`},
		{name: "comments_of_a_feature", stmt: "SELECT body, user FROM comments WHERE feature = 'demo-3'",
			want: `{"entity":"comments","scope":"feature DEMO-3","count":1,"records":[{"body":"Verified with the provider.","user":"Test User"}]}`},
		// custom_fields_are_read_by_name
		{name: "custom_fields_are_read_by_name", stmt: "SELECT id, custom.priority, custom.go_live FROM features WHERE release = 'DEMO-R-2'",
			want:  `{"entity":"features","scope":"release DEMO-R-2","count":2,"records":[{"id":"DEMO-1","custom.priority":"High","custom.go_live":"2026-04-15"},{"id":"DEMO-2","custom.priority":"Medium","custom.go_live":null}]}`,
			calls: []string{"GET /custom_field_definitions", "GET /releases/DEMO-R-2/features"}},
		// unknown_custom_field_lists_the_custom_fields
		{name: "unknown_custom_field", stmt: "SELECT id, custom.severity FROM features WHERE product = 'DEMO'",
			err:   "unknown custom field 'custom.severity' on features. Custom fields of features: " + featureCustomList + ". To see their types: DESCRIBE features",
			calls: []string{"GET /custom_field_definitions"}},
		// custom_field_of_a_type_that_is_not_supported
		{name: "custom_field_not_supported", stmt: "SELECT id, custom.business_case FROM features WHERE id = 'DEMO-1'",
			err:   "custom.business_case has the type EquationField, and the server cannot read or set custom fields of that type. Custom fields of features: " + featureCustomList + ".",
			calls: []string{"GET /custom_field_definitions"}},
		// entity_without_custom_fields
		{name: "comments_without_custom_fields", stmt: "SELECT body, custom.priority FROM comments WHERE parent = 'DEMO-3'",
			err: "comments have no custom fields that can be used here. Fields of comments: id, body, user, parent, created_at, url. Example: SELECT body, user, created_at FROM comments WHERE parent = 'PROD-23'", calls: none},
		{name: "goals_without_custom_fields", stmt: "SELECT id, custom.priority FROM goals WHERE product = 'DEMO'",
			err: "goals have no custom fields that can be used here. Fields of goals: id, name, success_metric, status, product, progress, value, effort, description, created_at, updated_at, url. Example: SELECT id, name FROM goals WHERE product = 'PROD'"},
		// own_name_of_the_entity
		{name: "own_name_of_the_entity", stmt: "SELECT feature_id, feature_name FROM features WHERE feature = 'DEMO-5'",
			want:  `{"entity":"features","scope":"feature DEMO-5","count":1,"records":[{"feature_id":"DEMO-5","feature_name":"Rider's handbook"}]}`,
			calls: []string{"GET /features/DEMO-5"}},
		// unknown_field_lists_the_fields
		{name: "unknown_field_lists_the_fields", stmt: "SELECT id, severity FROM features WHERE product = 'DEMO'",
			err:   "unknown field 'severity' on features. Fields of features: " + featureFieldList + ". Custom fields of features: " + featureCustomList + ". Example: SELECT id, name, status FROM features WHERE release = 'PROD-R-3'",
			calls: []string{"GET /custom_field_definitions"}},
		// unknown_entity_lists_the_entities
		{name: "unknown_entity", stmt: "SELECT * FROM tickets",
			err: "unknown entity 'tickets'. Entities: products, releases, features, epics, requirements, initiatives, goals, ideas, comments, users, statuses, me. Example: SELECT id, name, status FROM features WHERE release = 'PROD-R-3'"},
		// users_cannot_be_filtered_by_product
		{name: "users_by_product", stmt: "SELECT name FROM users WHERE product = 'DEMO'",
			err: "users cannot be filtered by product. Fields of users: id, name, email, created_at. Example: SELECT name, email FROM users"},
		// bare_key_of_a_custom_field
		{name: "bare_key_of_a_custom_field", stmt: "SELECT id, priority FROM features WHERE id = 'demo-1'",
			want: `{"entity":"features","scope":"feature DEMO-1","count":1,"records":[{"id":"DEMO-1","priority":"High"}]}`},
		{name: "custom_word_any_case", stmt: "SELECT id FROM features WHERE release = 'DEMO-R-2' AND Custom.Priority = 'medium'",
			want: `{"entity":"features","scope":"release DEMO-R-2","count":1,"records":[{"id":"DEMO-2"}]}`},
		// product_in_three_spellings
		{name: "product_key_lower_case", stmt: "SELECT id FROM releases WHERE product = 'demo'",
			want: `{"entity":"releases","scope":"product DEMO","count":4,"records":[{"id":"DEMO-R-1"},{"id":"DEMO-R-2"},{"id":"DEMO-R-3"},{"id":"DEMO-R-4"}]}`},
		{name: "product_numeric_id", stmt: "SELECT id FROM releases WHERE product = '7000000000000000001'",
			want: `{"entity":"releases","scope":"product DEMO","count":4,"records":[{"id":"DEMO-R-1"},{"id":"DEMO-R-2"},{"id":"DEMO-R-3"},{"id":"DEMO-R-4"}]}`},
		{name: "product_name", stmt: "SELECT id FROM releases WHERE product = 'Demo Product'",
			want: `{"entity":"releases","scope":"product DEMO","count":4,"records":[{"id":"DEMO-R-1"},{"id":"DEMO-R-2"},{"id":"DEMO-R-3"},{"id":"DEMO-R-4"}]}`},
		// products_are_not_mixed
		{name: "products_are_not_mixed", stmt: "SELECT id, name FROM goals WHERE product = 'other'",
			want: `{"entity":"goals","scope":"product OTHER","count":1,"records":[{"id":"OTHER-G-1","name":"Other goal"}]}`},
		// unknown_product_lists_the_keys
		{name: "unknown_product", stmt: "SELECT id FROM releases WHERE product = 'DEMOX'",
			err: "unknown product 'DEMOX'. Product keys: DEMO, OTHER. To see their names: SELECT key, name FROM products"},
		// release_id_where_a_product_is_needed
		{name: "release_id_as_product", stmt: "SELECT id FROM features WHERE product = 'DEMO-R-3'",
			err: "'DEMO-R-3' is a release, not a product. Use: WHERE release = 'DEMO-R-3'"},
		// in_list_reads_each_parent
		{name: "in_list_reads_each_parent", stmt: "SELECT id, release FROM features WHERE release IN ('DEMO-R-1', 'DEMO-R-2')",
			want:  `{"entity":"features","scope":"release DEMO-R-1, release DEMO-R-2","count":3,"records":[{"id":"DEMO-6","release":"DEMO-R-1"},{"id":"DEMO-1","release":"DEMO-R-2"},{"id":"DEMO-2","release":"DEMO-R-2"}]}`,
			calls: []string{"GET /releases/DEMO-R-1/features", "GET /releases/DEMO-R-2/features"}},
		// release_by_name_lists_the_releases
		{name: "release_by_name", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND release = 'Summer release'",
			err: "release = needs the id of the release, not its name. The releases of DEMO: DEMO-R-1 (What's next), DEMO-R-2 (Spring release), DEMO-R-3 (Summer release), DEMO-R-4 (Rider's cup release)"},
		// parent_that_does_not_exist
		{name: "parent_that_does_not_exist", stmt: "SELECT id FROM features WHERE release = 'DEMO-R-99'",
			err: "there is no release with the id 'DEMO-R-99'. To find it: SELECT id, name, release_date FROM releases WHERE product = 'PROD'"},
		// release_id_where_a_feature_id_is_needed
		{name: "release_id_as_feature_id", stmt: "SELECT * FROM features WHERE id = 'DEMO-R-3'",
			err: "'DEMO-R-3' is the id of a release, not of a feature. For the features of that release: SELECT * FROM features WHERE release = 'DEMO-R-3'", calls: none},
		// comments_need_a_parent
		{name: "comments_need_a_parent", stmt: "SELECT body FROM comments",
			err: "comments are listed per record: add parent = '...' to WHERE. Example: SELECT body, user, created_at FROM comments WHERE parent = 'PROD-23'"},
		// answers_in_the_json_form_of_aha
		{name: "list_answer_form", stmt: "SELECT id, status FROM features WHERE release = 'DEMO-R-2'",
			want: `{"entity":"features","scope":"release DEMO-R-2","count":2,"records":[{"id":"DEMO-1","status":"In design"},{"id":"DEMO-2","status":"Under consideration"}]}`},
		{name: "record_answer_form", stmt: "SELECT id, status FROM features WHERE id = 'DEMO-1'",
			want: `{"entity":"features","scope":"feature DEMO-1","count":1,"records":[{"id":"DEMO-1","status":"In design"}]}`},
		// custom_fields_are_requested_only_when_used
		{name: "custom_order_in_release", stmt: "SELECT id, custom.effort_days FROM features WHERE release = 'DEMO-R-2' ORDER BY custom.effort_days",
			want:  `{"entity":"features","scope":"release DEMO-R-2","count":2,"records":[{"id":"DEMO-2","custom.effort_days":8},{"id":"DEMO-1","custom.effort_days":12.5}]}`,
			calls: []string{"GET /custom_field_definitions", "GET /releases/DEMO-R-2/features"}},
		// in_list_is_checked_before_the_first_request
		{name: "in_list_checked_first", stmt: "SELECT id FROM features WHERE id IN ('DEMO-1', 'DEMO-R-2')",
			err: "'DEMO-R-2' is the id of a release, not of a feature. For the features of that release: SELECT * FROM features WHERE release = 'DEMO-R-2'", calls: none},
		{name: "in_list_same_value_once", stmt: "SELECT id FROM features WHERE id IN ('DEMO-1', 'demo-1', 'DEMO-2')",
			want:  `{"entity":"features","scope":"feature DEMO-1, feature DEMO-2","count":2,"records":[{"id":"DEMO-1"},{"id":"DEMO-2"}]}`,
			calls: []string{"GET /features/DEMO-1", "GET /features/DEMO-2"}},
		// custom_field_of_a_product
		{name: "custom_field_of_a_product", stmt: "SELECT key, custom.cost_center FROM products",
			want: `{"entity":"products","scope":"all products","count":2,"records":[{"key":"DEMO","custom.cost_center":"CC-100"},{"key":"OTHER","custom.cost_center":null}]}`},
		// parking_lot_and_missing_date
		{name: "parking_lot_and_missing_date", stmt: "SELECT id, release_date, parking_lot FROM releases WHERE product = 'DEMO'",
			want: `{"entity":"releases","scope":"product DEMO","count":4,"records":[{"id":"DEMO-R-1","release_date":null,"parking_lot":true},{"id":"DEMO-R-2","release_date":"2026-03-31","parking_lot":false},{"id":"DEMO-R-3","release_date":"2026-06-30","parking_lot":false},{"id":"DEMO-R-4","release_date":"2026-12-15","parking_lot":false}]}`},
		// description_is_plain_text
		{name: "description_is_plain_text", stmt: "SELECT description FROM features WHERE id = 'DEMO-1'",
			want: `{"entity":"features","scope":"feature DEMO-1","count":1,"records":[{"description":"Export all columns.\nKeep the order."}]}`},
		// custom_values_by_kind
		{name: "custom_values_by_kind", stmt: "SELECT custom.effort_days, custom.markets, custom.reviewers, custom.release_notes, custom.value_score FROM features WHERE id = 'DEMO-1'",
			want: `{"entity":"features","scope":"feature DEMO-1","count":1,"records":[{"custom.effort_days":12.5,"custom.markets":"EMEA, APAC","custom.reviewers":"second.user@example.com","custom.release_notes":"Adds the export.\nSee the handbook.","custom.value_score":31}]}`},
		{name: "custom_values_missing", stmt: "SELECT custom.effort_days, custom.markets, custom.go_live FROM features WHERE id = 'DEMO-2'",
			want: `{"entity":"features","scope":"feature DEMO-2","count":1,"records":[{"custom.effort_days":8,"custom.markets":null,"custom.go_live":null}]}`},
		// or_and_not_are_evaluated
		{name: "or_is_evaluated", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND (status = 'Shipped' OR status = 'In design')",
			want: `{"entity":"features","scope":"product DEMO","count":2,"records":[{"id":"DEMO-1"},{"id":"DEMO-5"}]}`},
		{name: "not_is_evaluated", stmt: "SELECT id FROM features WHERE release = 'DEMO-R-3' AND NOT status = 'Shipped'",
			want: `{"entity":"features","scope":"release DEMO-R-3","count":2,"records":[{"id":"DEMO-3"},{"id":"DEMO-4"}]}`},
		// me_as_a_value
		{name: "me_as_a_value", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND assigned_to = 'me'",
			want: `{"entity":"features","scope":"product DEMO","count":1,"records":[{"id":"DEMO-1"}]}`},
		// fields_without_a_value_in_conditions
		{name: "is_null", stmt: "SELECT id FROM releases WHERE product = 'DEMO' AND release_date IS NULL",
			want: `{"entity":"releases","scope":"product DEMO","count":1,"records":[{"id":"DEMO-R-1"}]}`},
		{name: "false_by_default", stmt: "SELECT id FROM releases WHERE product = 'DEMO' AND parking_lot = false",
			want: `{"entity":"releases","scope":"product DEMO","count":3,"records":[{"id":"DEMO-R-2"},{"id":"DEMO-R-3"},{"id":"DEMO-R-4"}]}`},
		{name: "not_equal_without_value", stmt: "SELECT id FROM features WHERE release = 'DEMO-R-2' AND assigned_to != 'test.user@example.com'",
			want: `{"entity":"features","scope":"release DEMO-R-2","count":1,"records":[{"id":"DEMO-2"}]}`},
		// conditions_on_custom_fields
		{name: "custom_equal", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND custom.priority = 'high'",
			want: `{"entity":"features","scope":"product DEMO","count":2,"records":[{"id":"DEMO-1"},{"id":"DEMO-3"}]}`},
		{name: "custom_number", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND custom.effort_days > 5",
			want: `{"entity":"features","scope":"product DEMO","count":2,"records":[{"id":"DEMO-1"},{"id":"DEMO-2"}]}`},
		{name: "custom_date", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND custom.go_live < '2026-06-01'",
			want: `{"entity":"features","scope":"product DEMO","count":1,"records":[{"id":"DEMO-1"}]}`},
		{name: "custom_users_contains_me", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND custom.reviewers CONTAINS 'me'",
			want: `{"entity":"features","scope":"product DEMO","count":1,"records":[{"id":"DEMO-3"}]}`},
		{name: "custom_users_contains_name", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND custom.reviewers CONTAINS 'second user'",
			want: `{"entity":"features","scope":"product DEMO","count":2,"records":[{"id":"DEMO-1"},{"id":"DEMO-3"}]}`},
		{name: "custom_is_null", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND custom.priority IS NULL",
			want: `{"entity":"features","scope":"product DEMO","count":3,"records":[{"id":"DEMO-4"},{"id":"DEMO-5"},{"id":"DEMO-6"}]}`},
		// fields_with_several_values
		{name: "several_values_equal", stmt: "SELECT id, custom.markets FROM features WHERE product = 'DEMO' AND custom.markets = 'emea'",
			want: `{"entity":"features","scope":"product DEMO","count":2,"records":[{"id":"DEMO-1","custom.markets":"EMEA, APAC"},{"id":"DEMO-3","custom.markets":"EMEA"}]}`},
		{name: "several_values_list", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND custom.markets = 'APAC, EMEA'",
			want: `{"entity":"features","scope":"product DEMO","count":1,"records":[{"id":"DEMO-1"}]}`},
		{name: "several_values_not_equal", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND custom.markets != 'APAC'",
			want: `{"entity":"features","scope":"product DEMO","count":5,"records":[{"id":"DEMO-2"},{"id":"DEMO-3"},{"id":"DEMO-4"},{"id":"DEMO-5"},{"id":"DEMO-6"}]}`},
		{name: "users_equal_me", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND custom.reviewers = 'me'",
			want: `{"entity":"features","scope":"product DEMO","count":1,"records":[{"id":"DEMO-3"}]}`},
		{name: "users_list_with_me", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND custom.reviewers = 'second.user@example.com, me'",
			want: `{"entity":"features","scope":"product DEMO","count":1,"records":[{"id":"DEMO-3"}]}`},
		{name: "users_in", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND custom.reviewers IN ('Second User', 'nobody@example.com')",
			want: `{"entity":"features","scope":"product DEMO","count":2,"records":[{"id":"DEMO-1"},{"id":"DEMO-3"}]}`},
		{name: "tags_equal", stmt: "SELECT id, tags FROM features WHERE product = 'DEMO' AND tags = 'LIVE'",
			want: `{"entity":"features","scope":"product DEMO","count":2,"records":[{"id":"DEMO-3","tags":"live, dashboard"},{"id":"DEMO-4","tags":"live"}]}`},
		{name: "tags_list", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND tags = 'dashboard, live'",
			want: `{"entity":"features","scope":"product DEMO","count":1,"records":[{"id":"DEMO-3"}]}`},
		{name: "tags_contains", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND tags CONTAINS 'board'",
			want: `{"entity":"features","scope":"product DEMO","count":1,"records":[{"id":"DEMO-3"}]}`},
		// timestamps_are_points_in_time
		{name: "timestamp_equal", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND updated_at = '2026-02-02T08:00:00Z'",
			want: `{"entity":"features","scope":"product DEMO","count":1,"records":[{"id":"DEMO-1"}]}`},
		{name: "timestamp_offset", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND updated_at <= '2026-02-02T09:00:00+01:00'",
			want: `{"entity":"features","scope":"product DEMO","count":1,"records":[{"id":"DEMO-1"}]}`},
		{name: "timestamp_greater", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND updated_at > '2026-02-04T00:15:00+01:00'",
			want: `{"entity":"features","scope":"product DEMO","count":5,"records":[{"id":"DEMO-2"},{"id":"DEMO-3"},{"id":"DEMO-4"},{"id":"DEMO-5"},{"id":"DEMO-6"}]}`},
		{name: "timestamp_day", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND updated_at = '2026-02-02'",
			want: `{"entity":"features","scope":"product DEMO","count":1,"records":[{"id":"DEMO-1"}]}`},
		{name: "date_with_timestamp", stmt: "SELECT id FROM releases WHERE product = 'DEMO' AND release_date >= '2026-06-30T00:00:00Z'",
			want: `{"entity":"releases","scope":"product DEMO","count":2,"records":[{"id":"DEMO-R-3"},{"id":"DEMO-R-4"}]}`},
		// empty_text_and_null_stand_for_no_value
		{name: "empty_text_is_null", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND initiative = ''",
			want: `{"entity":"features","scope":"product DEMO","count":4,"records":[{"id":"DEMO-1"},{"id":"DEMO-2"},{"id":"DEMO-5"},{"id":"DEMO-6"}]}`},
		{name: "empty_text_not_null", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND initiative != ''",
			want: `{"entity":"features","scope":"product DEMO","count":2,"records":[{"id":"DEMO-3"},{"id":"DEMO-4"}]}`},
		// grouping_without_group_by
		{name: "grouping_without_group_by", stmt: "SELECT release, COUNT(*) FROM features WHERE product = 'DEMO'",
			want: `{"entity":"features","scope":"product DEMO","count":3,"records":[{"release":"DEMO-R-2","COUNT(*)":2},{"release":"DEMO-R-3","COUNT(*)":3},{"release":"DEMO-R-1","COUNT(*)":1}]}`},
		// rows_without_a_value_sort_last
		{name: "null_sorts_last_asc", stmt: "SELECT id FROM releases WHERE product = 'DEMO' ORDER BY release_date",
			want: `{"entity":"releases","scope":"product DEMO","count":4,"records":[{"id":"DEMO-R-2"},{"id":"DEMO-R-3"},{"id":"DEMO-R-4"},{"id":"DEMO-R-1"}]}`},
		{name: "null_sorts_last_desc", stmt: "SELECT id FROM releases WHERE product = 'DEMO' ORDER BY release_date DESC",
			want: `{"entity":"releases","scope":"product DEMO","count":4,"records":[{"id":"DEMO-R-4"},{"id":"DEMO-R-3"},{"id":"DEMO-R-2"},{"id":"DEMO-R-1"}]}`},
		// count_of_nothing_is_zero
		{name: "count_of_nothing_is_zero", stmt: "SELECT COUNT(*) FROM features WHERE product = 'DEMO' AND status = 'Will not implement'",
			want: `{"entity":"features","scope":"product DEMO","count":1,"records":[{"COUNT(*)":0}]}`},
		// limit_of_the_statement_keeps_the_total
		{name: "limit_keeps_the_total", stmt: "SELECT id FROM features WHERE product = 'DEMO' LIMIT 2",
			want: `{"entity":"features","scope":"product DEMO","count":2,"total":6,"records":[{"id":"DEMO-1"},{"id":"DEMO-2"}]}`},
		// order_by_a_label_and_by_an_aggregate
		{name: "order_by_label", stmt: "SELECT name AS n FROM features WHERE release = 'DEMO-R-2' ORDER BY n DESC",
			want: `{"entity":"features","scope":"release DEMO-R-2","count":2,"records":[{"n":"Offline maps"},{"n":"CSV export"}]}`},
		{name: "order_by_aggregate", stmt: "SELECT status FROM features WHERE product = 'DEMO' GROUP BY status ORDER BY COUNT(*) DESC, status",
			want: `{"entity":"features","scope":"product DEMO","count":4,"records":[{"status":"Under consideration"},{"status":"In design"},{"status":"In development"},{"status":"Shipped"}]}`},
		// records_without_a_value_are_one_group
		{name: "null_group", stmt: "SELECT initiative, COUNT(*) FROM features WHERE product = 'DEMO' GROUP BY initiative",
			want: `{"entity":"features","scope":"product DEMO","count":2,"records":[{"initiative":null,"COUNT(*)":4},{"initiative":"DEMO-S-1","COUNT(*)":2}]}`},
		// articles_and_ids_in_messages
		{name: "article_an_epic", stmt: "SELECT * FROM features WHERE epic = 'DEMO'",
			err: "'DEMO' is a product, not an epic. Use: WHERE product = 'DEMO'"},
		{name: "article_an_initiative", stmt: "SELECT * FROM epics WHERE id = 'DEMO-S-1'",
			err: "'DEMO-S-1' is the id of an initiative, not of an epic. For the epics of that initiative: SELECT * FROM epics WHERE initiative = 'DEMO-S-1'"},
		{name: "no_product_with_key", stmt: "SELECT * FROM products WHERE key = 'NOPE'",
			want: `{"entity":"products","scope":"all products","count":0,"records":[],"note":"There is no product with the key 'NOPE'."}`},
		// join_reads_the_other_side_by_its_ids
		{name: "join_by_ids", stmt: "SELECT f.id, r.name FROM features f JOIN releases r ON f.release = r.id WHERE f.product = 'DEMO' AND f.status = 'Under consideration'",
			want:  `{"entity":"features, releases","scope":"product DEMO, release DEMO-R-2, release DEMO-R-3, release DEMO-R-1","count":3,"records":[{"f.id":"DEMO-2","r.name":"Spring release"},{"f.id":"DEMO-4","r.name":"Summer release"},{"f.id":"DEMO-6","r.name":"What's next"}]}`,
			calls: []string{"GET /products", "GET /products/" + demoID + "/features", "GET /releases/DEMO-R-2", "GET /releases/DEMO-R-3", "GET /releases/DEMO-R-1"}},
		// join_reads_the_other_side_by_its_references
		{name: "join_by_references", stmt: "SELECT r.id, f.name FROM releases r JOIN features f ON f.release = r.id WHERE r.product = 'DEMO' AND r.parking_lot = false",
			want:  `{"entity":"releases, features","scope":"product DEMO, release DEMO-R-2, release DEMO-R-3, release DEMO-R-4","count":5,"records":[{"r.id":"DEMO-R-2","f.name":"CSV export"},{"r.id":"DEMO-R-2","f.name":"Offline maps"},{"r.id":"DEMO-R-3","f.name":"Live dashboard"},{"r.id":"DEMO-R-3","f.name":"Live video feed"},{"r.id":"DEMO-R-3","f.name":"Rider's handbook"}]}`,
			calls: []string{"GET /products", "GET /products/" + demoID + "/releases", "GET /releases/DEMO-R-2/features", "GET /releases/DEMO-R-3/features", "GET /releases/DEMO-R-4/features"}},
		// join_with_groups
		{name: "join_with_groups", stmt: "SELECT r.name, COUNT(*) AS n FROM features f JOIN releases r ON f.release = r.id WHERE f.product = 'DEMO' GROUP BY r.name ORDER BY n DESC",
			want: `{"entity":"features, releases","scope":"product DEMO, release DEMO-R-2, release DEMO-R-3, release DEMO-R-1","count":3,"records":[{"r.name":"Summer release","n":3},{"r.name":"Spring release","n":2},{"r.name":"What's next","n":1}]}`},
		// join_needs_a_reference_and_clear_names
		{name: "join_on_names", stmt: "SELECT f.name FROM features f JOIN releases r ON f.name = r.name",
			errPrefix: "cannot read the statement at position 50 (f.name = r.name): expected a reference between features and releases, in the form: features.release = releases.id.", calls: none},
		{name: "join_without_reference", stmt: "SELECT f.name FROM features f JOIN goals g ON f.id = g.id",
			errPrefix: "cannot read the statement at position 36 (goals g ON f.id = g.id): expected an entity with a reference to features: products, releases, epics, requirements, initiatives, ideas."},
		{name: "join_same_qualifier", stmt: "SELECT key FROM products JOIN products ON parent = key",
			errPrefix: "cannot read the statement at position 31 (products ON parent = key): expected an alias for each of the two entities, in the form: FROM products a JOIN products b."},
		{name: "join_unknown_qualifier", stmt: "SELECT x.name FROM features f JOIN releases r ON f.release = r.id",
			err: "unknown qualifier 'x' in x.name. Write f.field for a field of features and r.field for a field of releases"},
		{name: "join_ambiguous_field", stmt: "SELECT name FROM features f JOIN releases r ON f.release = r.id",
			err: "name is a field of features and of releases. Write f.name or r.name"},
		// having_keeps_groups
		{name: "having_count", stmt: "SELECT release, COUNT(*) AS n FROM features WHERE product = 'DEMO' GROUP BY release HAVING COUNT(*) > 1",
			want: `{"entity":"features","scope":"product DEMO","count":2,"records":[{"release":"DEMO-R-2","n":2},{"release":"DEMO-R-3","n":3}]}`},
		{name: "having_label", stmt: "SELECT release, COUNT(*) AS n FROM features WHERE product = 'DEMO' GROUP BY release HAVING n > 2",
			want: `{"entity":"features","scope":"product DEMO","count":1,"records":[{"release":"DEMO-R-3","n":3}]}`},
		{name: "having_one_group", stmt: "SELECT COUNT(*) FROM features WHERE product = 'DEMO' HAVING COUNT(*) > 10",
			want: `{"entity":"features","scope":"product DEMO","count":0,"records":[]}`},
		// having_needs_groups
		{name: "having_without_groups", stmt: "SELECT id FROM features WHERE product = 'DEMO' HAVING status = 'Shipped'",
			errPrefix: "cannot read the statement at position 55 (status = 'Shipped'): expected GROUP BY before HAVING, or an aggregate in the select list. Without groups, use WHERE.", calls: none},
		{name: "having_other_field", stmt: "SELECT status, COUNT(*) FROM features WHERE product = 'DEMO' GROUP BY status HAVING name = 'x'",
			errPrefix: "cannot read the statement at position 85 (name = 'x'): expected a field of GROUP BY, a label or an aggregate in HAVING."},
		// subquery_gives_the_values_of_a_list
		{name: "subquery_in", stmt: "SELECT id, name FROM features WHERE release IN (SELECT id FROM releases WHERE product = 'DEMO' AND parking_lot = false)",
			want:  `{"entity":"features","scope":"release DEMO-R-2, release DEMO-R-3, release DEMO-R-4","count":5,"records":[{"id":"DEMO-1","name":"CSV export"},{"id":"DEMO-2","name":"Offline maps"},{"id":"DEMO-3","name":"Live dashboard"},{"id":"DEMO-4","name":"Live video feed"},{"id":"DEMO-5","name":"Rider's handbook"}]}`,
			calls: []string{"GET /products", "GET /products/" + demoID + "/releases", "GET /releases/DEMO-R-2/features", "GET /releases/DEMO-R-3/features", "GET /releases/DEMO-R-4/features"}},
		{name: "subquery_not_in", stmt: "SELECT id FROM features WHERE product = 'DEMO' AND release NOT IN (SELECT id FROM releases WHERE product = 'DEMO' AND parking_lot = false)",
			want: `{"entity":"features","scope":"product DEMO","count":1,"records":[{"id":"DEMO-6"}]}`},
		// error_of_a_subquery
		{name: "error_of_a_subquery", stmt: "SELECT id FROM features WHERE release IN (SELECT id FROM releases)",
			err: "in the subquery: releases are listed per product: add product = '...' to WHERE. Example: SELECT id, name, release_date FROM releases WHERE product = 'PROD'", calls: none},
		// match_is_answered_by_aha
		{name: "match", stmt: "SELECT id, name FROM features WHERE name MATCH 'live'",
			want: `{"entity":"features","scope":"all products","count":2,"records":[{"id":"DEMO-3","name":"Live dashboard"},{"id":"DEMO-4","name":"Live video feed"}]}`, calls: []string{"GET /features"}},
		{name: "match_and_condition", stmt: "SELECT id FROM features WHERE name MATCH 'live' AND status = 'In development'",
			want: `{"entity":"features","scope":"all products","count":1,"records":[{"id":"DEMO-3"}]}`},
		// match_has_its_place
		{name: "match_without_search", stmt: "SELECT id FROM releases WHERE product = 'DEMO' AND name MATCH 'spring'",
			errPrefix: "cannot read the statement at position 52 (name MATCH 'spring'): expected name CONTAINS 'text', because releases have no search. MATCH is for the name of features, epics, initiatives, goals, ideas.", calls: none},
		{name: "match_under_or", stmt: "SELECT id FROM features WHERE name MATCH 'live' OR status = 'Shipped'",
			errPrefix: "cannot read the statement at position 31 (name MATCH 'live' OR sta): expected MATCH as a condition of its own, joined with AND and without NOT."},
		{name: "match_other_field", stmt: "SELECT id FROM features WHERE description MATCH 'x'",
			errPrefix: "cannot read the statement at position 31 (description MATCH 'x'): expected the field name before MATCH. For other fields use CONTAINS."},
		// rules_of_the_server_have_the_wording_of_libaql
		{name: "empty_label", stmt: "SELECT name AS '' FROM features WHERE release = 'DEMO-R-2'",
			errPrefix: "cannot read the statement at position 8 (name AS '' FROM features): expected a name after AS."},
		{name: "id_guard_boolean", tool: "execute", stmt: "UPDATE features SET name = 'X' WHERE id = TRUE",
			err: "expected the id of the record in single quotes at position 38 (id = TRUE). Forms: INSERT INTO entity (field, ...) VALUES ('value', ...) | UPDATE entity SET field = 'value', ... WHERE id = 'id' | DELETE FROM entity WHERE id = 'id'", calls: none},
	})
}

// TestReadExamplesRequests covers the THEN parts that are about the
// requests: parameters of list requests and the calls of a statement.
func TestReadExamplesRequests(t *testing.T) {
	t.Parallel()
	f, s := fixtureServer(t)

	t.Run("query_result_envelope_page_1", func(t *testing.T) {
		f.reset()
		s.query("SELECT id, name, status FROM features WHERE release = 'DEMO-R-3'")
		c := f.getCalls()
		if len(c) != 1 || c[0].Query.Get("page") != "1" || c[0].Query.Get("per_page") != "200" {
			t.Errorf("want one call with page 1 and per_page 200, got %+v", c)
		}
	})
	t.Run("goal_fields_parameter", func(t *testing.T) {
		f.reset()
		s.query("SELECT id, success_metric, status FROM goals WHERE product = 'DEMO'")
		for _, c := range f.getCalls() {
			if c.Path == "/products/"+demoID+"/goals" {
				fl := strings.Split(c.Query.Get("fields"), ",")
				n := 0
				for _, x := range fl {
					if x == "success_metric" {
						n++
					}
					if x == "workflow_status" {
						t.Errorf("fields names workflow_status: %v", fl)
					}
				}
				if n != 1 {
					t.Errorf("fields names success_metric %d times: %v", n, fl)
				}
				return
			}
		}
		t.Errorf("no list call on the goals of DEMO: %q", f.callList())
	})
	t.Run("epic_fields_parameter", func(t *testing.T) {
		f.reset()
		s.query("SELECT id, release FROM epics WHERE product = 'DEMO'")
		found := false
		for _, c := range f.getCalls() {
			if c.Path == "/products/"+demoID+"/epics" {
				found = true
				fl := "," + c.Query.Get("fields") + ","
				if !strings.Contains(fl, ",release,") || strings.Contains(fl, ",release_reference_num,") || strings.Contains(fl, ",color,") {
					t.Errorf("fields of the epic list is %q", fl)
				}
			}
		}
		if !found {
			t.Errorf("no ApiList call on /products/%s/epics: %q", demoID, f.callList())
		}
	})
	t.Run("statuses_requests", func(t *testing.T) {
		f.reset()
		s.query("SELECT name FROM statuses WHERE product = 'DEMO' AND entity = 'features'")
		if f.countCalls("GET", "/products/"+demoID) != 1 || f.countCalls("GET", "/products/"+demoID+"/workflows") != 1 {
			t.Errorf("calls: %q", f.callList())
		}
	})
	t.Run("list_fields_have_no_dot", func(t *testing.T) {
		f.reset()
		s.query("SELECT id, status FROM features WHERE release = 'DEMO-R-2'")
		c := f.getCalls()
		if len(c) != 1 {
			t.Fatalf("calls: %q", f.callList())
		}
		fl := "," + c[0].Query.Get("fields") + ","
		if !strings.Contains(fl, ",reference_num,") || !strings.Contains(fl, ",workflow_status,") || strings.Contains(fl, ".") {
			t.Errorf("fields is %q", fl)
		}
		if strings.Contains(fl, "custom_fields") {
			t.Errorf("fields names custom_fields: %q", fl)
		}
	})
	t.Run("custom_fields_requested_when_used", func(t *testing.T) {
		f.reset()
		s.query("SELECT id, custom.effort_days FROM features WHERE release = 'DEMO-R-2' ORDER BY custom.effort_days")
		for _, c := range f.getCalls() {
			if c.Path == "/releases/DEMO-R-2/features" && !strings.Contains(","+c.Query.Get("fields")+",", ",custom_fields,") {
				t.Errorf("fields does not name custom_fields: %q", c.Query.Get("fields"))
			}
		}
	})
	t.Run("description_of_products", func(t *testing.T) {
		f.reset()
		s.query("SELECT key, name FROM products")
		c := f.getCalls()
		if len(c) != 1 || c[0].Path != "/products" || strings.Contains(c[0].Query.Get("fields"), "description") {
			t.Errorf("calls: %+v", c)
		}
		f.reset()
		res, _ := s.query("SELECT key, description FROM products")
		c = f.getCalls()
		if len(c) != 1 || c[0].Path != "/products" || !strings.Contains(c[0].Query.Get("fields"), "description") {
			t.Errorf("calls: %+v", c)
		}
		for _, r := range rows(t, res) {
			if k := objectKeys(t, r); !equalStrings(k, []string{"key", "description"}) {
				t.Errorf("row labels %v", k)
			}
		}
	})
	t.Run("custom_field_of_a_product_fields", func(t *testing.T) {
		f.reset()
		s.query("SELECT key, custom.cost_center FROM products")
		ok := false
		for _, c := range f.getCalls() {
			if c.Path == "/products" && strings.Contains(c.Query.Get("fields"), "custom_fields") {
				ok = true
			}
		}
		if !ok {
			t.Errorf("no list of products with custom_fields: %q", f.callList())
		}
	})
	t.Run("match_parameter_q", func(t *testing.T) {
		f.reset()
		s.query("SELECT id, name FROM features WHERE name MATCH 'live'")
		c := f.getCalls()
		if len(c) != 1 || c[0].Path != "/features" || c[0].Query.Get("q") != "live" {
			t.Errorf("calls: %+v", c)
		}
	})
	t.Run("null_in_list_is_no_route", func(t *testing.T) {
		f.reset()
		res, isErr := s.query("SELECT id FROM features WHERE product = 'DEMO' AND initiative IN ('DEMO-S-1', NULL)")
		if isErr || !strings.HasPrefix(res, `{"entity":"features","scope":"product DEMO","count":6,`) {
			t.Errorf("result: %s", res)
		}
		if f.countCalls("GET", "/initiatives/DEMO-S-1/features") != 0 {
			t.Errorf("the list with NULL was taken as a route: %q", f.callList())
		}
	})
	t.Run("the_product_list_is_not_kept", func(t *testing.T) {
		f.reset()
		want := `{"entity":"releases","scope":"product DEMO","count":4,"records":[{"id":"DEMO-R-1"},{"id":"DEMO-R-2"},{"id":"DEMO-R-3"},{"id":"DEMO-R-4"}]}`
		for i := 0; i < 2; i++ {
			if res, _ := s.query("SELECT id FROM releases WHERE product = 'DEMO'"); res != want {
				t.Errorf("result %s", res)
			}
		}
		n := 0
		for _, c := range f.getCalls() {
			if c.Path == "/products" {
				n++
				if strings.Contains(c.Query.Get("fields"), "description") {
					t.Errorf("fields names description: %q", c.Query.Get("fields"))
				}
			}
		}
		if n != 2 {
			t.Errorf("%d list calls on /products, want 2", n)
		}
	})
	t.Run("star_without_an_id_has_catalog_fields_only", func(t *testing.T) {
		f.reset()
		res, _ := s.query("SELECT * FROM features WHERE release = 'DEMO-R-2'")
		for _, r := range rows(t, res) {
			if k := objectKeys(t, r); !equalStrings(k, []string{"id", "name", "status", "release"}) {
				t.Errorf("labels %v", k)
			}
		}
		if !strings.Contains(string(member(t, []byte(res), "note")), "* shows id, name, status, release.") {
			t.Errorf("note: %s", res)
		}
		for _, c := range f.getCalls() {
			if c.Path == "/custom_field_definitions" || strings.Contains(c.Query.Get("fields"), "custom_fields") {
				t.Errorf("custom fields were requested: %q", f.callList())
			}
		}
		f.reset()
		res, _ = s.query("SELECT * FROM products")
		for _, r := range rows(t, res) {
			if k := objectKeys(t, r); !equalStrings(k, []string{"key", "name"}) {
				t.Errorf("labels %v", k)
			}
		}
		f.expectCalls(t, "GET /products")
	})
	t.Run("star_shows_name_once", func(t *testing.T) {
		res, _ := s.query("SELECT *, name FROM features WHERE release = 'DEMO-R-2'")
		rs := rows(t, res)
		if len(rs) != 2 {
			t.Fatalf("result %s", res)
		}
		for _, r := range rs {
			if k := objectKeys(t, r); !equalStrings(k, []string{"id", "name", "status", "release"}) {
				t.Errorf("labels %v", k)
			}
		}
	})
	t.Run("articles_note_of_me", func(t *testing.T) {
		res, isErr := s.query("SELECT * FROM me WHERE name = 'x'")
		note := ""
		_ = jsonString(member(t, []byte(res), "note"), &note)
		if isErr || !strings.HasSuffix(note, "No user has exactly the name 'x'. name = compares the whole name; to search inside names use: name CONTAINS 'x'") {
			t.Errorf("result %s", res)
		}
	})
}
