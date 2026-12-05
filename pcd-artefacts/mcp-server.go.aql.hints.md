# Hints: mcp-server.go.aql

Template:  mcp-server
Language:  Go
Library:   github.com/mge1512/aql/go/aql
Version:   v0.8.0
Release:   2

`Version` is the version of the library. `Release` counts the changes of
this file since `Version` was last set; a new library version removes the
line.

The library is libaql, the front end of AQL. Its specification is
`specification/libaql.spec.md` in https://github.com/mge1512/aql. The Go
binding is the directory `go/aql/` of that repository, and its release tag
is `go/aql/v0.8.0`. The package has the name `aql`.

---

## Verified dependency string

```
require github.com/mge1512/aql/go/aql v0.8.0
```

Use exactly this string in `go.mod`, next to the line for mcp-go. Do not
invent a different version. `go.sum` has these two lines for the library:

```
github.com/mge1512/aql/go/aql v0.8.0 h1:QqwT1coD6wk4fAHR4byjiDygzbnOdbwoUs4n0c8DVyw=
github.com/mge1512/aql/go/aql v0.8.0/go.mod h1:YMolJCk4qbBxmWHRmr8NgnCukZ3sOG65qI/SAinXv5c=
```

The two checksums are those of the tag `go/aql/v0.8.0`. Write the two lines
into `go.sum` before the first `go` command that needs the library. If a
`go` command then reports another checksum for the library, stop and report
it. Do not change the two lines, and do not write `go.sum` again without
them.

The library needs Go 1.24 or later and has no dependency of its own. The
server keeps the `go` line that mcp-go needs.

---

## Vendoring

libaql comes into the build as mcp-go does. `go mod vendor` puts it into
`vendor/`, the Makefile makes `vendor/`, and the vendor tarball has it (see
the hints for mcp-go).

- No file of libaql is copied into the source tree of the server.
- The vendored copy has the tokenizer and the parser as Go files. The
  build of the server does not need the tools lemongrass and re2c.
- The server has no tokenizer and no parser of its own, and no copy of a
  message of libaql.

---

## The library that the build finds

DEPENDENCIES of the specification pins the Version of libaql and the hash
of its specification. The vendored copy names both: its file `VERSION`
has the Version, and its `Makefile` has the line `SPEC_SHA256 = ` with the
hash. The Makefile of the server checks them:

```makefile
LIBAQL_DIR     = vendor/github.com/mge1512/aql/go/aql
LIBAQL_VERSION = 0.8.0
LIBAQL_SHA256  = 5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638

check-libaql: vendor
	@test "$$(cat $(LIBAQL_DIR)/VERSION)" = "$(LIBAQL_VERSION)" || \
	  { echo "check-libaql: libaql $(LIBAQL_VERSION) is needed" >&2; exit 1; }
	@grep -qx 'SPEC_SHA256 = $(LIBAQL_SHA256)' $(LIBAQL_DIR)/Makefile || \
	  { echo "check-libaql: the specification of libaql has another hash" >&2; exit 1; }
```

- `check-libaql` is a phony target. The targets `build`, `test` and
  `vendor-tarball` get it as one more prerequisite, after `vendor`. They
  keep the prerequisites and the recipes that they have.
- The compile gate of the template calls `go` and not `make`. Run
  `make check-libaql` in the gate, after `go mod tidy` and before
  `go build`. If it fails, stop and report it. Do not change
  `LIBAQL_VERSION`, `LIBAQL_SHA256` or the vendored copy.
- A package build does not call `make build` (see the hints for mcp-go).
  It gets `vendor/` from the vendor tarball, and `make vendor-tarball`
  makes that tarball only from a `vendor/` that passed the check.

The translation report has these two lines, with the values of
DEPENDENCIES:

```
Dependency-libaql-Version: 0.8.0
Dependency-libaql-Spec-SHA256: 5b571ff4c9f706301edc911e62c936badb3abde9c910bb1babf4abb79a93d638
```

---

## The interface (v0.8.0)

The package exports these names. They are the interface of the
specification of libaql in Go.

```go
const MaxStatementLength = 65536
const MaxTokens = 1000
const MaxNesting = 16
const MaxPatternLength = 200
const MaxEcho = 40
const ExcerptLength = 24

func ParseStatement(text string, allowedKinds []StatementKind, guide Guide) (Statement, error)
func RefuseAt(text string, kind StatementKind, position uint32, what string, guide Guide) *AqlError
func RefuseWithoutID() *AqlError
func ReadSet() []StatementKind
func WriteSet() []StatementKind

type StatementKind string
const KindSelect, KindDescribe, KindInsert, KindUpdate, KindDelete StatementKind  // "select" "describe" "insert" "update" "delete"
type Guide struct { Entities []string; Example string }
type ErrorKind string
const ErrorSyntax ErrorKind = "syntax"
type AqlError struct { Kind ErrorKind; Message string }
func (e *AqlError) Error() string

type Word struct { Name string; Position uint32 }
type Value interface{ /* Text | Number | Boolean | Null */ }
type Text string
type Number string
type Boolean bool
type Null struct{}
type AggregateFunction string
const FuncCount, FuncSum, FuncAvg, FuncMin, FuncMax AggregateFunction  // "count" "sum" "avg" "min" "max"
type Aggregate struct { Function AggregateFunction; Argument *Word; Distinct bool; Position uint32 }
type Operand interface{ /* Word | Aggregate */ }
type SelectItem interface{ /* Star | QualifiedStar | OperandItem */ }
type Star struct{}
type QualifiedStar struct { Qualifier Word }
type OperandItem struct { Operand Operand; Label *string }
type Operator string
const OpEq, OpNe, OpLt, OpLe, OpGt, OpGe, OpContains, OpLike, OpMatch Operator  // "=" "!=" "<" "<=" ">" ">=" "contains" "like" "match"
type Condition interface{ /* Comparison | NullTest | InList | InQuery | AllOf | AnyOf | Negation */ }
type Comparison struct { Operand Operand; Operator Operator; Value Value }
type NullTest struct { Operand Operand; Negated bool }
type InList struct { Operand Operand; Values []Value }
type InQuery struct { Operand Operand; Query ReadStatement; Position uint32 }
type AllOf struct { Members []Condition }
type AnyOf struct { Members []Condition }
type Negation struct { Member Condition }
type Source struct { Entity Word; Alias *Word }
type Join struct { Source Source; Left Word; Right Word }
type QuotedLabel struct { Label Text; Position uint32 }
type SortKey interface{ /* Word | Aggregate | QuotedLabel */ }
type OrderKey struct { Key SortKey; Descending bool }
type Statement interface{ /* ReadStatement | DescribeStatement | InsertStatement | UpdateStatement | DeleteStatement */ }
type ReadStatement struct { Items []SelectItem; Distinct bool; Source Source; Join *Join; Where Condition; GroupBy []Word; Having Condition; OrderBy []OrderKey; Limit *uint32 }
type DescribeStatement struct { Entity *Word }
type Assignment struct { Field Word; Value Value }
type InsertStatement struct { Entity Word; Columns []Word; Values []Value }
type UpdateStatement struct { Entity Word; Assignments []Assignment; Guards []Assignment }
type DeleteStatement struct { Entity Word; Guards []Assignment }
```

The file `TRANSLATION_REPORT.md` of the vendored copy has the same list
under `## Public API Surface`. The package also exports names that start
with `YY`. They come from the parser generator and are not part of the
interface. Do not use them.

---

## Use

- Call `aql.ParseStatement(text, aql.ReadSet(), guide)` for the tool query
  and `aql.ParseStatement(text, aql.WriteSet(), guide)` for the tool
  execute.
- The second result of `ParseStatement` is an `error`. Get the message with
  `errors.As` and a variable of the type `*aql.AqlError`. Pass the message
  on as it is.
- The guide is an `aql.Guide`. `Entities` has the names of the catalog
  entities in catalog order. `Example` has the example statement of
  features.
- resolve-statement, step 3, chooses the ExampleKey only when a message
  shows the example. Call `ParseStatement` first with the example in which
  `{KEY}` is not replaced. When the message of the error has that text
  (`strings.Contains`), choose the key and call `ParseStatement` again.
- `aql.RefuseAt` and `aql.RefuseWithoutID` return a `*aql.AqlError` that is
  never nil. Return it as the error of the statement.
- A position is the member `Position` of an `aql.Word`, an `aql.Aggregate`,
  an `aql.QuotedLabel` or an `aql.InQuery`. Give it to `RefuseAt` as it is.
  It counts characters from 1, not bytes, and the server does not count a
  position itself.
- Read a `Statement`, a `SelectItem`, a `Condition`, an `Operand`, a
  `SortKey` and a `Value` with a type switch. The comment beside each of
  these interfaces names its types.
- `aql.Number` is text with every digit of the statement. The server
  converts it where it needs a number.
- `Label` of an `OperandItem` is nil for an item without AS. A pointer to
  empty text is an empty label, which resolve-statement refuses.
- `aql.Null` is a value of an IN list only. libaql gives `field = NULL` as
  a `NullTest`.

---

## Known gotchas

- Do not compare an `error` from `ParseStatement` with nil after you have
  put it into a variable of the type `*aql.AqlError`. Keep it as `error`
  until `errors.As` has run.
- The types of the server for a statement are not the types of libaql.
  The server has its own types with canonical names, as the specification
  says. Do not put a catalog name into an `aql.Word`.
- A statement that libaql has read can still be refused by the server.
  The message for that comes from `RefuseAt` or `RefuseWithoutID`, never
  from text of the server that looks like a message of libaql.
