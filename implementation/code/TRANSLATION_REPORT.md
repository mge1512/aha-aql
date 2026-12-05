# TRANSLATION_REPORT — mcp-server-aha-aql

| Field | Value |
|---|---|
| Spec-SHA256 | `3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd` |
| Spec-SHA256 (host) | `3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd` |
| Spec | `aha-aql.spec.md`, Version 0.25.0, Spec-Schema 0.4.0 |
| LLM-Name | `claude-opus-5-5` |
| Mode | `translator` |
| Deployment-Template | `mcp-server.template.md` v0.3.24 |
| Date | 2026-12-05 |

Dependency-libaql-Version: 0.8.0
Dependency-libaql-Spec-SHA256: 5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638

**Included-Specs:** none. The spec declares Spec-Schema 0.4.0 and has no `Includes:` directive. The merged text is the host file, so both hashes are the same.

| Path | SHA256 |
|------|--------|
| (none) | |

## Translation Inputs (provenance)

- Spec-SHA256 (merged): `3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd`
- Spec-SHA256 (host): `3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd`
- Decisions-Hints-SHA256: none
- Milestones-Hints-SHA256: none
- Template-SHA256: `mcp-server.template.md` `22c55b355e28a6f2635413e72f2281faa3f7f1c79f79ea4eca76aba0b5b37b3e`
- Prompt-SHA256: `prompt.md` `702ec28de611ff65d76b2819cb53c675867fb58b1c090c6b17192cc73470d7d3`
- Library-Hints-SHA256: `mcp-server.go.mcp-go.hints.md` `3f5898ed241676f5503b22c7f13005dc3d67732c36bbae840718ec0cbf148b70`
- Library-Hints-SHA256: `mcp-server.go.aql.hints.md` `4d111e6466fc05a0f4c23b9074da230857d68f77b75318e75fadbcd32beccf20`
- Style-Hints-SHA256: none. There is no `/etc/pcd/hints/` and no `.pcd/hints/`.
- Upgrade-Brief-SHA256: none
- Directive-SHA256: none

## Tests-First-Compliance

**yes.** I wrote all six files in `independent_tests/claude-opus-5-5/` first. Then I ran `go vet` and `gofmt -l` on them. Only after that did I write the first implementation file. The only file written before the guard check was `go.mod`, because `go vet` needs a module. `go.mod` is a manifest, not implementation code.

## Continuity-Check

Not applicable: there is no test-author input. The input directory has no `independent_tests/<other-llm>/` and no `TEST_REPORT.md`. This is a single-LLM run.

## Target language, framework and module identity

- Language: **Go**, the template default. No preset overrides it.
- **GO-FRAMEWORK: mcp-go (template default).** I used `github.com/mark3labs/mcp-go v1.6.0`, the verified string from the mcp-go hints. It covers both required transports: `server.ServeStdio`, and `server.NewStreamableHTTPServer` with `WithStateLess(true)`. The stateless mode matters because the spec forbids `Mcp-Session-Id`.
- libaql: `github.com/mge1512/aql/go/aql v0.8.0`, as the aql hints require. Both `go.sum` lines from the hints are in `go.sum`, and `go mod tidy` kept them unchanged.
- **Module identity:** `github.com/mge1512/aha-aql`. Source 1, the `Module:` field of spec META.
- Go version: `go 1.25.5`, because mcp-go v1.6.0 needs it. The toolchain on the build host was go1.27.4.

## Delivery mode

Filesystem: I wrote all files directly to `/tmp/pcd-output/code/`. I did not commit or push anything.

`vendor/` was made with `go mod vendor` and used for the gate (`make build`, `make test`, `make check-libaql`). I then removed it, because the hints say that `vendor/` is never committed and goes into its own tarball (`make vendor-tarball`). I also removed the built binary. The working tree has only source and packaging files.

## Deliverables

| Template deliverable | File(s) |
|---|---|
| source | `main.go`, plus `aha.go`, `catalog.go`, `config.go`, `messages.go`, `read.go`, `resolve.go`, `session.go`, `tools.go`, `values.go`, `write.go` (the template allows a split for larger servers), `go.mod`, `go.sum` (required by the aql hints) |
| build | `Makefile`: `build`, `test`, `install`, `clean`, `man`, plus `vendor`, `check-libaql` and `vendor-tarball` from the hints. It sets `SPEC_SHA256` |
| docs | `README.md` |
| man | `mcp-server-aha-aql.1.md`, `mcp-server-aha-aql.1` (made with pandoc 2.18) |
| license | `LICENSE`: the SPDX identifier MIT and the URL of the license text |
| RPM | `aha-aql.spec` (`{n}.spec` with `{n}` = `aha-aql`). It has the `# pcd-spec-sha256:` comment, `BuildRequires: pandoc`, pandoc in `%build`, `Source1` for the vendor tarball, and `%autosetup -a 1` |
| unit | `mcp-server-aha-aql.service`. The RPM, `debian/rules` and `make install` all install this one file |
| DEB | `debian/control` (`X-PCD-Spec-SHA256`, pandoc in `Build-Depends`), `debian/changelog`, `debian/rules`, `debian/copyright` (DEP-5), and `debian/source/format` = `3.0 (quilt)`, which the mcp-go hints require for the `orig-vendor` component tarball |
| OCI | `Containerfile`: builder `registry.suse.com/bci/golang:latest`, final stage `FROM scratch`, `LABEL pcd.spec.sha256`, `EXPOSE 8080`, entry point http mode. It copies the CA bundle of the builder, `/etc/ssl/ca-bundle.pem`, so that the image has a trust store, as DEPLOYMENT requires |
| auxiliary | `translation_report/translation-workflow.pikchr` (checked with `pikchr --svg-only`) |
| report | this file |

Spec hash embedding: every Go file and test file has the header comment; test files also have `// tests by: claude-opus-5-5`. The hash is also in `--version` (`mcp-server-aha-aql 0.25.0 spec:<hash>`), the RPM comment, the DEB control field, the Containerfile label, the Makefile variable, the README, the man page source and troff, the unit file and the pikchr file.

The spec has no DELIVERABLES section with COMPONENT entries, so there was nothing to map.

## Tools

| Tool | Parameter | Description (first line) | Annotations |
|---|---|---|---|
| `query` | `query` (string, required, "One AQL statement") | Read from Aha! with one AQL statement. | readOnly true, destructive false, idempotent true, openWorld true |
| `execute` | `statement` (string, required, "One AQL statement") | Change ONE record in Aha! with one AQL statement. Three forms: | readOnly false, destructive true, idempotent false, openWorld true. Not registered when read_only is true |

Prompt `start` ("How to start with AQL", no argument). There are no resources. The server instructions are given with `WithInstructions`, and mcp-go returns them in both `initialize` and `server/discover`. The `{KEY}` placeholders in the tool descriptions are replaced in an `AfterListTools` hook, with the ExampleKey of the Account that asks. Tool input-schema validation stays off, so an unknown parameter reaches the tool and gets A02 (tool-registration, step 5).

## Transport implementation notes

- **stdio:** `server.ServeStdio`. The Account of the process is a process-wide state. The ExampleKey is chosen once per process and protected by a mutex. EOF and SIGTERM/SIGINT end the server with exit 0.
- **http:** `net.Listen` comes first. A bind error writes a diagnostic and exits 1. `/mcp` goes to the request-account middleware and then to the stateless `StreamableHTTPServer`. The middleware applies steps 3 to 7 of request-account to every request, also to requests that call no tool. A refused request gets status 400 or 403 and the body `{"jsonrpc":"2.0","id":null,"error":{"code":-32600,"message":...}}`. The middleware removes `Mcp-Session-Id` from the request and from every answer. Each request gets its own Account and its own ExampleKey state through `WithHTTPContextFunc`. SIGTERM/SIGINT call `Shutdown` with a 30-second drain, then exit 0.
- **manual mode:** the command words `query` and `execute` call the same `runQuery` and `runExecute` functions as the MCP tools, so stdout is byte-identical to the tool result. Manual mode writes no log line.
- **aha-request:** one `http.Client` for the whole process, so a tunnel is kept and used again. It uses `http.ProxyFromEnvironment` (HTTPS_PROXY/NO_PROXY), the system trust store (SSL_CERT_FILE/SSL_CERT_DIR on Linux), and `CheckRedirect` = `ErrUseLastResponse`. A non-200 CONNECT answer is detected with `OnProxyConnectResponse`. Each attempt has a 60-second deadline. A 429 answer is retried at most twice, with the wait time taken from `X-Ratelimit-Reset` (clamped to 1 to 30 seconds) or 5 seconds without the header.

## How STEPS ordering was applied

Each BEHAVIOR was implemented in its STEPS order, in these places:

| BEHAVIOR | Implementation |
|---|---|
| query, execute | `runQuery`, `runExecute` (A02, then A01/A03, then resolve, then run, then JSON) |
| tool-registration | `newMCPServer` |
| manual-mode | `runManual` (G10, then reading stdin, then G11, then the call, then the output) |
| load-configuration | `loadConfiguration`, steps 1 to 11 in order |
| request-account | `accountOf` |
| read-statement | `readStatement` (subqueries, then star, then used fields, then plan-fetch or join, then convert, then evaluate, then build-rows, then notes) |
| describe-statement | `describe` |
| insert/update/delete | `insert`, `readTarget` + `update`, `delete` |
| resolve-statement | `resolveStatement`, with the MECHANISM of step 3 in `parseWithGuide`. The ExampleKey is chosen only when the message of libaql has the raw example |
| plan-fetch | `planFetch`, steps 1 to 7, then `readPaged` (step 8), `lookups` (step 9) and `failErr` (step 10) |
| join-records | `joinRecords` |
| convert-record | `convert`, `customValue` |
| evaluate-condition | `evaluator` |
| build-rows | `buildRows` |
| check-write-values | `checkWriteValues`, `checkCustom` |
| write-request | `writeBody` |
| aha-request | `ahaRequest` |
| custom-fields | `customFields`, `customField` |
| resolve-names | `resolveField` |
| resolve-product | `resolveProduct` |
| choose-example-key | `Session.key` |

The MECHANISM annotations were implemented as written. Update and delete read one record by its id and never list records. Every list request has the `fields` parameter, with only the top-level member names, and it names `custom_fields` only when the statement uses a custom field. The standard library reads the proxy variables. libaql parses every statement: the server has no tokenizer and no parser of its own, and it uses no `YY*` names.

## INTERFACES

- `Aql`: production is libaql v0.8.0. As the spec says, no test double exists, and the tests use the library itself through the binary.
- `AhaAPI`: production is `ahaRequest`, `apiList`, `apiRecord`, `apiGetList` and `apiDelete`. The test double **FakeAha** is in `independent_tests/claude-opus-5-5/fakeaha_test.go`. It is an HTTPS proxy outside the server process. It answers CONNECT for `example.aha.io:443`, ends TLS with a certificate signed by a test CA (given to the server through SSL_CERT_FILE), and serves the fixture account from memory. It can also record calls and CONNECTs, return given statuses, headers and bodies, give no answer, refuse CONNECT, leave out `custom_fields`, and add definitions. The tests never use the real Aha! API.

## TYPE-BINDINGS / GENERATED-FILE-BINDINGS

The template has neither section, so neither applies.

## Constraint fields

Every BEHAVIOR of the spec has `Constraint: required`, and all were implemented. Of the template's supported keys, the spec declares COMMAND-WORDS (query, execute), CONFIG-ENV-VARS (the four AHA_ variables) and TOOL-EXECUTION-ERRORS (every AqlError becomes a tool result with `isError`). All three are implemented. MCP-CAPABILITY prompts is active, because of the `start` prompt. Resources are not used.

## Public API Surface

The template declares no `PUBLIC-API-SURFACE` constraint, so this section does not apply. The binary is a `main` package with no exported library API.

## Active MILESTONE

No MILESTONE has `Status: active`: all six (0.0.0 to 0.5.0) are `pending`. So I translated the full spec. I still ran the acceptance commands of milestones 0.0.0, 0.1.0 and 0.5.0 against the built binary: all 16 commands passed. Milestones 0.2.0 to 0.4.0 have only `make test`, which passed.

## Specification ambiguities and decisions

1. **Qualifier without an alias:** I use the canonical entity name (for example `features`), as in "has the name of its entity as its qualifier". A qualifier that resolve-names accepts as the entity of exactly one side is also accepted.
2. **Conjuncts:** a nested `AllOf`, as libaql makes it for BETWEEN or for AND in parentheses, is merged into the top-level conjunct list.
3. **Custom-field hints** (W16 `<custom write hint>`, W17 `<custom guard hint>`, N02 `<custom hint>`): these appear only when the statement has already read the definitions. The reason is the invariant that a statement whose field words are all catalog names makes no request for definitions. All EXAMPLES agree with this.
4. **Product list:** when the product list was already read without `description` or `custom_fields` (for example for the ExampleKey), and the statement on products then needs one of these, the list is read again with the extra member. Otherwise the result would lack values.
5. **max_pages (C02)** also applies to IN-route lists and to the side statements of a join, because of the invariant "at most max_pages pages of one list".
6. **Ids that Aha! writes as JSON numbers**, in fields of the type string, are delivered as text.
7. **Log line `id`:** the id of the statement is shown in capital letters when it has the form ReferenceNumber, NumericId or ProductKey. For an insert, it is the id of the new record.
8. **Version flag:** `--version` (and `-version`) prints `mcp-server-aha-aql <version> spec:<hash>`. The spec names the flag only as "a flag that the deployment template defines".
9. **server/discover:** mcp-go v1.6.0 answers it only for a client of protocol version 2026-07-28, which declares this version in `_meta` (SEP-2575). That matches the spec ("a client of the protocol version 2026-07-28 sends no initialize"). An older client that sends `server/discover` after `initialize` gets a JSON-RPC error from the framework.
10. **Inserting with a status under a NumericId parent:** the parent kind of the entity decides which id route the parent record is read from.
11. **The `X-Ratelimit-Reset` wait** is rounded up to whole seconds.

## Rules that could not be implemented exactly as written

None is known. One note on the template's systemd example: its description `{component name} MCP server` was filled in as `aha-aql MCP server`.

## Compile gate (Phase 6)

| Step | Command | Result |
|---|---|---|
| 1 Framework | mcp-go v1.6.0 (template default) | — |
| 2 Dependencies | `go mod tidy` | pass. The indirect dependencies were written by tidy. The libaql `go.sum` lines are unchanged |
| hints | `make check-libaql` | pass (VERSION 0.8.0, SPEC_SHA256 5b571ff4…d638) |
| 3 Compilation | `go build ./...` and `make build` (CGO_ENABLED=0, `-mod=vendor`) | pass |
| — | `go vet . ./independent_tests/...`, `gofmt -l` | pass, clean |
| 4 Translator tests | `make test` and `go test -mod=vendor ./independent_tests/claude-opus-5-5/...` | **pass: 18 top-level tests, 336 subtests, 0 failures, 0 skips** (Linux, about 61 s) |
| 5 Test-author tests | — | not applicable (single-LLM run) |

## Test results — translator suite

All tests ran on Linux, where FakeAha is supported, and all passed. The suite skips every FakeAha test on macOS and Windows, with a reason that names the platform. There it runs only the tests that send no request: TestStartErrors, TestKeyFile (on macOS only; it is skipped on Windows), TestVersion and TestHTTPStartWarnings.

| Test (file) | Subtests | Result | Covers |
|---|---|---|---|
| TestReadExamples (query_test.go) | 160 | pass | every read-side EXAMPLE with an exact result or message: query, read-statement, resolve-statement, resolve-names, resolve-product, plan-fetch, convert-record, evaluate-condition, build-rows, entity-catalog, custom-fields, join-records, error-messages |
| TestReadExamplesRequests | 15 | pass | request parameters: `fields`, `page`/`per_page`, `q`, product list not kept, no custom fields for `*`, NULL in IN is no route |
| TestWriteExamples (execute_test.go) | 63 | pass | insert, update, delete, check-write-values, write-request, the write rules of resolve-statement, articles |
| TestExecuteLogLine | 4 | pass | execute_writes_a_log_line, execute_logs_a_refused_statement, A02, A03 |
| TestStartErrors (config_test.go) | 29 | pass | G01–G12, unknown_first_word, start_without_an_account, credential_is_not_an_option, values_of_the_wrong_form, read_only_variable_of_the_wrong_form, manual G10/G11 |
| TestKeyFile | 1 | pass | key_file_that_other_users_can_read and the G07 reasons |
| TestVersion | 1 | pass | MILESTONE 0.0.0: version output with the spec hash |
| TestHTTPStartWarnings | 4 | pass | G14, no warning, G13 (listen_address_that_is_not_loopback), http_bind_error |
| TestManualMode | 13 | pass | the manual-mode EXAMPLES, dry_run_of_an_insert, dry_run_shows_a_list_as_text, example_key_is_chosen_when_it_is_needed, example_key_for_an_error_of_libaql |
| TestSettings | 4 | pass | account_from_the_environment, arguments_take_precedence, settings_from_the_environment, other variables have no effect |
| TestToolRegistration (transport_test.go) | 6 | pass | tools with and without read-only mode, server_instructions_and_entry_point, start_prompt, query_rejects_product_parameter, query_requires_a_statement, exit 0 on EOF |
| TestExampleKey | 5 | pass | all choose-example-key EXAMPLES (G15, G16) |
| TestDescribe | 5 | pass | describe_one_entity, describe_without_entity, the insert-only field, describe_and_read_have_the_same_fields, custom_fields_per_record_type |
| TestStarAndCustomFields | 8 | pass | record_by_id_has_all_fields, star_with_an_id_shows_custom_values, star_shows_the_custom_values_of_a_product, custom_fields_that_the_key_cannot_read, custom_field_that_was_added_later, catalog_name_wins_over_a_custom_key, list_without_custom_fields_is_an_error, answer_with_an_unknown_form, join_with_star |
| TestLargeLists | 6 | pass | default_limit_is_reported, count_needs_one_list_request, ids_are_sorted_by_their_numbers, every_page_is_read_once, too_many_pages, join_side_with_too_many_values |
| TestAhaRequest | 11 | pass | every aha-request EXAMPLE (CONNECT, certificate, refused tunnel, 429 once and three times, 302, 403, a write without an answer), the connection kept, describe_when_aha_cannot_be_reached |
| TestHTTPMode | 9 | pass | every request-account EXAMPLE, definitions_are_not_kept_in_http_mode, the http ExampleKey, the http log line |
| TestInvariantsNoCredential | — | pass | the credential is in no result and no output |

The FakeAha test suite is black-box. It builds the binary from the project root into a temporary directory in `TestMain`. It starts the binary with `exec.Command`, with a sandboxed `HOME` and a minimal environment. All fixture files (the CA, the key files) are created in `t.TempDir()`, and every write goes through a helper that refuses paths outside the sandbox. No EXAMPLE path (`/home/user/aha-key`, `/run/user/1000/aha-key`) is ever written.

## Test Refinements

| Test | Result before | Action | Rationale |
|------|---------------|--------|-----------|
| TestToolRegistration/server_instructions_and_entry_point | failed | test edited | The test sent `server/discover` after `initialize` of protocol 2025-06-18. tool-registration, step 6, says that `server/discover` comes from "a client of the protocol version 2026-07-28 [that] sends no initialize". The edited test sends it from a fresh process, with the protocol version 2026-07-28 and the client capabilities in `_meta`. The assertion (the same instructions text, no FakeAha request) is unchanged. |
| TestAhaRequest/request_through_the_proxy_of_the_environment | failed | test edited | The test answered the tool list first and then cleared the CONNECT records. The tunnel of the tool list was used again, so no new CONNECT was recorded. aha-request ("Connections") says that a connection and its tunnel are kept and used again, and that the number of CONNECTs depends on timing. The edited test sends the statement without an earlier tool list. The assertions (at least one CONNECT, every one for `example.aha.io:443`, no credential in a CONNECT, exactly one request in the tunnel, the exact result) are unchanged. |
| all other tests | passed | none | — |

Neither failure was a defect of the implementation, and no implementation code was changed because of a test.

## Per-example confidence

Tests-First-Compliance is `yes`, and there is no test-author suite. By the definitions in the prompt, the best possible level for a covered EXAMPLE is therefore **Medium** ("test-author tests are absent"). Medium here means that a named translator test passes against FakeAha without any live service.

| EXAMPLE | Confidence | Verification method | Unverified claims |
|---|---|---|---|
| All 201 spec EXAMPLES are Medium, except as listed in the next rows | Medium | the named test in the table above (`TestReadExamples/<name>`, `TestWriteExamples/<name>` and so on) | none beyond the rows below |
| query_result_envelope, query_rejects_product_parameter, query_requires_a_statement, query_refuses_write_statements | Medium | TestReadExamples, TestToolRegistration | — |
| execute_result_envelope, execute_rejects_unknown_parameter, execute_refuses_read_statements, execute_writes_a_log_line, execute_logs_a_refused_statement | Medium | TestWriteExamples, TestExecuteLogLine, TestReadExamples | — |
| tools_without_read_only_mode, tools_in_read_only_mode, server_instructions_and_entry_point, start_prompt | Medium | TestToolRegistration | — |
| manual-mode EXAMPLES (6) | Medium | TestManualMode, TestStartErrors | — |
| load-configuration EXAMPLES (11) | Medium | TestStartErrors, TestKeyFile, TestSettings, TestHTTPStartWarnings | http_mode_uses_no_credential_of_the_process: "sends no request to Aha!" is not checked against FakeAha (no proxy is set in that test) |
| request-account EXAMPLES (6) | Medium | TestHTTPMode | — |
| read-statement, describe, insert, update, delete, resolve-*, entity-catalog, custom-fields, plan-fetch, convert-record, evaluate-condition, build-rows, check-write-values, write-request, join-records EXAMPLES | Medium | TestReadExamples, TestReadExamplesRequests, TestWriteExamples, TestDescribe, TestStarAndCustomFields, TestLargeLists | — |
| aha-request EXAMPLES (9) | Medium | TestAhaRequest | — |
| choose-example-key EXAMPLES (6) | Medium | TestExampleKey, TestManualMode | — |
| statements_in_messages_can_be_sent | Low | code review only | No test sends each listed statement through resolve-statement. Many of them are run as real statements by other tests, for example the examples of features, releases and statuses. |
| articles_and_ids_in_messages | Medium | TestReadExamples, TestWriteExamples, TestReadExamplesRequests/articles_note_of_me | — |
| Template: minimal_tool_server_stdio / _http, tool_error_handling, declared_tool_execution_error | Medium | the stdio and http tests; isError results throughout | tool_error_handling (a panic in a handler becomes a JSON-RPC error and a log line) is not triggered by any test |
| Template: graceful_shutdown_http | Low | code review | Shutdown on SIGINT is used in test cleanup, but exit 0 and the drain of in-flight requests are not asserted |
| Template: unknown_transport_argument, unknown_first_word_with_command_words, http_bind_error, setting_from_declared_environment_variable | Medium | TestStartErrors, TestHTTPStartWarnings, TestSettings | — |
| Template: framework_mcp_go_default | Medium | `go.mod` has `require github.com/mark3labs/mcp-go`. GO-FRAMEWORK: mcp-go (template default) | — |
| Template: framework_go_sdk_override | n/a | no preset override | — |

Other unverified claims, all checked by code review only:

- The certificate check through the macOS keychain or the Windows certificate store. All tests ran on Linux.
- Behaviour against the real Aha! API.
- The RPM, DEB and OCI packaging. No OBS, dpkg-buildpackage or podman build was run.
- The `[implementation]` invariants. The kept connection is checked indirectly by `TestAhaRequest/connection_is_kept`.
