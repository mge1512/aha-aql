// generated from spec: aha-aql.spec.md sha256:3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd

package main

// resolve-names and resolve-statement: the server reads every statement
// with libaql and resolves the Statement of libaql into a statement with
// canonical names.

import (
	"errors"
	"fmt"
	"strings"

	"github.com/mge1512/aql/go/aql"
)

// SVal is a value of a statement.
type SVal struct {
	Kind byte // 't' text, 'n' number, 'b' boolean, '0' null
	S    string
	B    bool
}

func fromAql(v aql.Value) SVal {
	switch x := v.(type) {
	case aql.Text:
		return SVal{Kind: 't', S: string(x)}
	case aql.Number:
		return SVal{Kind: 'n', S: string(x)}
	case aql.Boolean:
		return SVal{Kind: 'b', B: bool(x)}
	}
	return SVal{Kind: '0'}
}

func (v SVal) text() string {
	switch v.Kind {
	case 'b':
		if v.B {
			return "TRUE"
		}
		return "FALSE"
	}
	return v.S
}

func (v SVal) isNullish() bool { return v.Kind == '0' || (v.Kind == 't' && v.S == "") }

// RField is a field of a statement: a catalog field or a custom field, of
// one side.
type RField struct {
	Name   string
	Side   int // 0 first, 1 second
	Custom *CustomField
}

func (f RField) same(g RField) bool { return f.Name == g.Name && f.Side == g.Side }

// Agg is an aggregate.
type Agg struct {
	Fn       string // count sum avg min max
	Field    *RField
	Distinct bool
	Pos      uint32
	Label    string
}

func (a Agg) same(b Agg) bool {
	if a.Fn != b.Fn || a.Distinct != b.Distinct || (a.Field == nil) != (b.Field == nil) {
		return false
	}
	return a.Field == nil || a.Field.same(*b.Field)
}

// Item kinds.
const (
	itStar = iota
	itSideStar
	itField
	itAgg
)

// Item is a select item.
type Item struct {
	Kind  int
	Side  int
	Field RField
	Agg   Agg
	Label string
	AS    bool
	Pos   uint32
}

// Operand kinds.
const (
	opField = iota
	opAgg
	opItem
)

// Operand is a field, an aggregate or (in HAVING) a select item by label.
type Operand struct {
	Kind  int
	Field RField
	Agg   Agg
	Item  int
	Pos   uint32
}

// Conditions.
type (
	Cond interface{}
	Cmp  struct {
		Op  Operand
		Opr string
		Val SVal
	}
	NullT struct {
		Op  Operand
		Neg bool
	}
	InL struct {
		Op        Operand
		Vals      []SVal
		Unchecked bool // values from a subquery or a join
	}
	InQ struct {
		Op    Operand
		Query *ReadStmt
	}
	AllOf struct{ M []Cond }
	AnyOf struct{ M []Cond }
	NotC  struct{ M Cond }
)

// OKey is a key of ORDER BY.
type OKey struct {
	Op   Operand
	Desc bool
}

// JoinSpec is the join of a read statement.
type JoinSpec struct {
	Entity *EntityDef
	Qual   string
	Ref    RField
	ID     RField
}

// ReadStmt is a read statement of the server.
type ReadStmt struct {
	Entity   *EntityDef
	Qual     string
	Join     *JoinSpec
	Items    []Item
	Distinct bool
	Where    Cond
	GroupBy  []RField
	Having   Cond
	OrderBy  []OKey
	Limit    *uint32
	Sub      bool // a subquery
	Side     bool // a side statement of join-records
}

func (r *ReadStmt) entityOf(side int) *EntityDef {
	if side == 1 && r.Join != nil {
		return r.Join.Entity
	}
	return r.Entity
}

func (r *ReadStmt) qualOf(side int) string {
	if side == 1 && r.Join != nil {
		return r.Join.Qual
	}
	return r.Qual
}

func (r *ReadStmt) hasAgg() bool {
	for _, it := range r.Items {
		if it.Kind == itAgg {
			return true
		}
	}
	return false
}

func (r *ReadStmt) grouped() bool { return r.hasAgg() || len(r.GroupBy) > 0 }

// DescribeStmt is a describe statement.
type DescribeStmt struct{ Entity *EntityDef }

// Assign is one field of a write statement.
type Assign struct {
	Field RField
	Val   SVal
	Pos   uint32
}

// WriteStmt is an insert, update or delete statement.
type WriteStmt struct {
	Op     string // insert update delete
	Entity *EntityDef
	Parent *SVal
	ID     SVal
	Fields []Assign
	Guards []Assign
}

// ---------------------------------------------------------------------

type resolver struct {
	s     *Session
	text  string
	kind  aql.StatementKind
	write bool
}

func (rv *resolver) guide() aql.Guide {
	return aql.Guide{Entities: entityNames(), Example: rv.s.withKey(entityByName("features").Example)}
}

func (rv *resolver) refuse(pos uint32, what string) *AqlError {
	var g aql.Guide
	if rv.write {
		g = aql.Guide{Entities: entityNames(), Example: entityByName("features").Example}
	} else {
		g = rv.guide()
	}
	e := aql.RefuseAt(rv.text, rv.kind, pos, what, g)
	if !rv.write && strings.Contains(e.Message, entityByName("features").Example) {
		g = rv.guide()
		e = aql.RefuseAt(rv.text, rv.kind, pos, what, g)
	}
	return aqlErr(string(e.Kind), e.Message)
}

// parse runs ParseStatement with the MECHANISM of resolve-statement, step 3.
func parseWithGuide(s *Session, text string, kinds []aql.StatementKind) (aql.Statement, *AqlError) {
	raw := entityByName("features").Example
	g := aql.Guide{Entities: entityNames(), Example: raw}
	st, err := aql.ParseStatement(text, kinds, g)
	if err == nil {
		return st, nil
	}
	var ae *aql.AqlError
	if !errors.As(err, &ae) {
		return nil, aqlErr("syntax", err.Error())
	}
	if strings.Contains(ae.Message, raw) {
		g.Example = s.withKey(raw)
		_, err2 := aql.ParseStatement(text, kinds, g)
		var ae2 *aql.AqlError
		if errors.As(err2, &ae2) {
			return nil, aqlErr(string(ae2.Kind), ae2.Message)
		}
	}
	return nil, aqlErr(string(ae.Kind), ae.Message)
}

// resolveStatement is resolve-statement.
func resolveStatement(s *Session, text string, read bool) (any, *AqlError) {
	if read {
		t := strings.Trim(strings.TrimSpace(text), "'\"; \t\r\n")
		if len([]rune(t)) <= maxIDEcho && refKind(t) != "" {
			id := strings.ToUpper(t)
			e := entityOfKind(refKind(t))
			return nil, aqlErr("syntax", fmt.Sprintf("%s is an id, not a statement. To read that record: SELECT * FROM %s WHERE id = '%s'", id, e.Name, id))
		}
	}
	kinds := aql.WriteSet()
	if read {
		kinds = aql.ReadSet()
	}
	st, perr := parseWithGuide(s, text, kinds)
	if perr != nil {
		if read {
			w := strings.TrimSpace(text)
			if e := lookupEntity(w); e != nil {
				return nil, aqlErr("syntax", fmt.Sprintf("%s is an entity, not a statement. To list its records: %s. To see its fields: DESCRIBE %s", w, s.example(e), e.Name))
			}
		}
		return nil, perr
	}
	rv := &resolver{s: s, text: text}
	switch x := st.(type) {
	case aql.DescribeStatement:
		rv.kind = aql.KindDescribe
		if x.Entity == nil {
			return &DescribeStmt{}, nil
		}
		e, err := rv.entityWord(x.Entity.Name)
		if err != nil {
			return nil, err
		}
		return &DescribeStmt{Entity: e}, nil
	case aql.ReadStatement:
		rv.kind = aql.KindSelect
		return rv.readStmt(&x, false)
	case aql.InsertStatement:
		rv.kind, rv.write = aql.KindInsert, true
		return rv.insertStmt(&x)
	case aql.UpdateStatement:
		rv.kind, rv.write = aql.KindUpdate, true
		return rv.updateStmt(&x)
	case aql.DeleteStatement:
		rv.kind, rv.write = aql.KindDelete, true
		return rv.deleteStmt(&x)
	}
	return nil, aqlErr("syntax", "the statement cannot be read")
}

// entityWord is resolve-names for an entity word of a read statement.
func (rv *resolver) entityWord(word string) (*EntityDef, *AqlError) {
	if e := lookupEntity(word); e != nil {
		return e, nil
	}
	return nil, aqlErr("bad_name", fmt.Sprintf("unknown entity %s. Entities: %s. Example: %s", quote(word), strings.Join(entityNames(), ", "), rv.s.example(entityByName("features"))))
}

// splitWord splits a field word into its qualifier, its name and the mark
// of a custom field word.
func splitWord(word string) (qual, name string, custom bool) {
	i := strings.LastIndex(word, ".")
	if i < 0 {
		return "", word, false
	}
	prefix, name := word[:i], word[i+1:]
	lp := strings.ToLower(prefix)
	if lp == "custom" {
		return "", name, true
	}
	if strings.HasSuffix(lp, ".custom") {
		return prefix[:len(prefix)-len(".custom")], name, true
	}
	return prefix, name, false
}

// resolveField is resolve-names for a field word (without its qualifier).
// It returns nil and no error when writing is true and the word is unknown.
func (s *Session) resolveField(e *EntityDef, name string, custom, writing bool) (*RField, *AqlError) {
	if custom {
		cf, err := s.customField(e, name, true)
		if err != nil {
			return nil, err
		}
		return &RField{Name: cf.Name, Custom: cf}, nil
	}
	w := strings.ToLower(name)
	if f := e.field(w); f != nil {
		return &RField{Name: f.Name}, nil
	}
	if t, ok := e.OtherFieldNames[w]; ok && e.field(t) != nil {
		return &RField{Name: t}, nil
	}
	if e.Name != "products" {
		if t, ok := commonOtherNames[w]; ok && e.field(t) != nil {
			return &RField{Name: t}, nil
		}
	}
	if id := e.idField(); id != "" && (w == e.Singular || w == e.Singular+"_id") {
		return &RField{Name: id}, nil
	}
	if w == e.Singular+"_name" && e.field("name") != nil {
		return &RField{Name: "name"}, nil
	}
	cf, err := s.customField(e, name, false)
	if err != nil {
		return nil, err
	}
	if cf != nil {
		return &RField{Name: cf.Name, Custom: cf}, nil
	}
	if writing {
		return nil, nil
	}
	if e.Name == "users" {
		if t, ok := commonOtherNames[w]; (ok && t == "product") || w == "product" {
			return nil, aqlErr("bad_name", fmt.Sprintf("users cannot be filtered by product. Fields of users: %s. Example: %s", fieldList(e), s.example(e)))
		}
	}
	return nil, aqlErr("bad_name", s.msgN02(e, name))
}

func (s *Session) msgN02(e *EntityDef, word string) string {
	hint := ""
	if e.Name == "features" && (strings.EqualFold(word, "goal") || strings.EqualFold(word, "goal_id")) {
		hint = " Features cannot be filtered by goal."
	}
	return fmt.Sprintf("unknown field %s on %s.%s Fields of %s: %s.%s Example: %s", quote(word), e.Name, hint, e.Name, fieldList(e),
		customHint(e, s.customFieldsIfRead(e)), s.example(e))
}

// fieldType gives the field type of a field of a statement.
func fieldTypeOf(rs *ReadStmt, f RField) FieldType {
	if f.Custom != nil {
		return f.Custom.Kind.Type
	}
	if fd := rs.entityOf(f.Side).field(f.Name); fd != nil {
		return fd.Type
	}
	return tString
}

func fieldDefOf(e *EntityDef, f RField) *FieldDef {
	if f.Custom != nil {
		return &FieldDef{Name: f.Name, Type: f.Custom.Kind.Type}
	}
	return e.field(f.Name)
}

// ---------------------------------------------------------------------
// Read statements

type readCtx struct {
	rv     *resolver
	rs     *ReadStmt
	labels map[string]int // label -> item index
}

// sideField resolves a field word of a read statement to a side.
func (rc *readCtx) sideField(w aql.Word) (*RField, *AqlError) {
	rs, s := rc.rs, rc.rv.s
	qual, name, custom := splitWord(w.Name)
	if rs.Join == nil {
		f, err := s.resolveField(rs.Entity, name, custom, false)
		if err != nil {
			return nil, err
		}
		return f, nil
	}
	if qual != "" {
		side := -1
		for i := 0; i < 2; i++ {
			if strings.EqualFold(rs.qualOf(i), qual) {
				side = i
				break
			}
		}
		if side < 0 {
			if e := lookupEntity(qual); e != nil {
				m0, m1 := e == rs.Entity, e == rs.Join.Entity
				if m0 != m1 {
					if m0 {
						side = 0
					} else {
						side = 1
					}
				}
			}
		}
		if side < 0 {
			return nil, aqlErr("bad_name", fmt.Sprintf("unknown qualifier %s in %s. Write %s.field for a field of %s and %s.field for a field of %s",
				quote(qual), w.Name, rs.Qual, rs.Entity.Name, rs.Join.Qual, rs.Join.Entity.Name))
		}
		f, err := s.resolveField(rs.entityOf(side), name, custom, false)
		if err != nil {
			return nil, err
		}
		f.Side = side
		return f, nil
	}
	var found []*RField
	for i := 0; i < 2; i++ {
		f, err := s.resolveField(rs.entityOf(i), name, custom, true)
		if err != nil {
			if err.Kind == "bad_name" {
				continue
			}
			return nil, err
		}
		if f != nil {
			f.Side = i
			found = append(found, f)
		}
	}
	switch len(found) {
	case 1:
		return found[0], nil
	case 2:
		return nil, aqlErr("bad_name", fmt.Sprintf("%s is a field of %s and of %s. Write %s.%s or %s.%s", w.Name, rs.Entity.Name, rs.Join.Entity.Name,
			rs.Qual, w.Name, rs.Join.Qual, w.Name))
	}
	if rs.Entity == rs.Join.Entity {
		return nil, aqlErr("bad_name", s.msgN02(rs.Entity, w.Name))
	}
	return nil, aqlErr("bad_name", fmt.Sprintf("unknown field %s. Fields of %s: %s. Fields of %s: %s", quote(w.Name), rs.Entity.Name, fieldList(rs.Entity),
		rs.Join.Entity.Name, fieldList(rs.Join.Entity)))
}

// labelOfWord is the label of a field item without AS.
func (rc *readCtx) labelOfWord(w string) string {
	if rc.rs.Join != nil {
		return w
	}
	qual, name, custom := splitWord(w)
	if custom {
		// keep the part custom. as written
		if qual != "" {
			return w[len(qual)+1:]
		}
		return w
	}
	_ = qual
	return name
}

func aggName(fn aql.AggregateFunction) string { return strings.ToUpper(string(fn)) }

// aggregate resolves an aggregate of the statement.
func (rc *readCtx) aggregate(a aql.Aggregate) (Agg, *AqlError) {
	out := Agg{Fn: string(a.Function), Distinct: a.Distinct, Pos: a.Position}
	if a.Argument == nil {
		out.Label = "COUNT(*)"
		if a.Function != aql.FuncCount {
			out.Label = aggName(a.Function) + "(*)"
		}
		return out, nil
	}
	arg := a.Argument.Name
	if a.Function == aql.FuncCount && !a.Distinct {
		if e := lookupEntity(arg); e != nil && (e == rc.rs.Entity || (rc.rs.Join != nil && e == rc.rs.Join.Entity)) {
			// COUNT(entity) is COUNT(*) when the word is no field of a side
			if f, _ := rc.sideFieldQuiet(*a.Argument); f == nil {
				out.Label = "COUNT(*)"
				return out, nil
			}
		}
	}
	f, err := rc.sideField(*a.Argument)
	if err != nil {
		return out, err
	}
	out.Field = f
	inner := arg
	if a.Distinct {
		inner = "DISTINCT " + arg
	}
	out.Label = aggName(a.Function) + "(" + inner + ")"
	return out, nil
}

func (rc *readCtx) sideFieldQuiet(w aql.Word) (*RField, *AqlError) {
	rs, s := rc.rs, rc.rv.s
	_, name, custom := splitWord(w.Name)
	if custom {
		return nil, nil
	}
	for i := 0; i < 2; i++ {
		if i == 1 && rs.Join == nil {
			break
		}
		e := rs.entityOf(i)
		l := strings.ToLower(name)
		if e.field(l) != nil || e.OtherFieldNames[l] != "" || (e.Name != "products" && commonOtherNames[l] != "" && e.field(commonOtherNames[l]) != nil) {
			return &RField{Name: l, Side: i}, nil
		}
	}
	_ = s
	return nil, nil
}

func (rv *resolver) readStmt(x *aql.ReadStatement, sub bool) (*ReadStmt, *AqlError) {
	e, err := rv.entityWord(x.Source.Entity.Name)
	if err != nil {
		return nil, err
	}
	rs := &ReadStmt{Entity: e, Qual: e.Name, Distinct: x.Distinct, Limit: x.Limit, Sub: sub}
	if x.Source.Alias != nil {
		rs.Qual = x.Source.Alias.Name
	}
	rc := &readCtx{rv: rv, rs: rs, labels: map[string]int{}}
	if x.Join != nil {
		je, err := rv.entityWord(x.Join.Source.Entity.Name)
		if err != nil {
			return nil, err
		}
		js := &JoinSpec{Entity: je, Qual: je.Name}
		if x.Join.Source.Alias != nil {
			js.Qual = x.Join.Source.Alias.Name
		}
		rs.Join = js
		if strings.EqualFold(rs.Qual, js.Qual) {
			return nil, rv.refuse(x.Join.Source.Entity.Position, fmt.Sprintf("an alias for each of the two entities, in the form: FROM %s a JOIN %s b", e.Name, je.Name))
		}
		if err := rc.joinOn(x.Join); err != nil {
			return nil, err
		}
	}
	// Select items.
	for _, si := range x.Items {
		var it Item
		switch y := si.(type) {
		case aql.Star:
			it = Item{Kind: itStar}
		case aql.QualifiedStar:
			if rs.Join == nil {
				it = Item{Kind: itStar}
				break
			}
			side := -1
			for i := 0; i < 2; i++ {
				if strings.EqualFold(rs.qualOf(i), y.Qualifier.Name) {
					side = i
				}
			}
			if side < 0 {
				if le := lookupEntity(y.Qualifier.Name); le != nil && (le == rs.Entity) != (le == rs.Join.Entity) {
					side = 0
					if le == rs.Join.Entity {
						side = 1
					}
				}
			}
			if side < 0 {
				return nil, aqlErr("bad_name", fmt.Sprintf("unknown qualifier %s in %s.*. Write %s.field for a field of %s and %s.field for a field of %s",
					quote(y.Qualifier.Name), y.Qualifier.Name, rs.Qual, rs.Entity.Name, rs.Join.Qual, rs.Join.Entity.Name))
			}
			it = Item{Kind: itSideStar, Side: side}
		case aql.OperandItem:
			switch op := y.Operand.(type) {
			case aql.Word:
				f, err := rc.sideField(op)
				if err != nil {
					return nil, err
				}
				it = Item{Kind: itField, Field: *f, Label: rc.labelOfWord(op.Name), Pos: op.Position}
			case aql.Aggregate:
				a, err := rc.aggregate(op)
				if err != nil {
					return nil, err
				}
				it = Item{Kind: itAgg, Agg: a, Label: a.Label, Pos: op.Position}
			}
			if y.Label != nil {
				if *y.Label == "" {
					return nil, rv.refuse(it.Pos, "a name after AS")
				}
				it.Label, it.AS = *y.Label, true
			}
		}
		rs.Items = append(rs.Items, it)
	}
	// Each label once.
	var items []Item
	for _, it := range rs.Items {
		dup := false
		if it.Kind == itField || it.Kind == itAgg {
			for _, prev := range items {
				if prev.Kind != itField && prev.Kind != itAgg {
					continue
				}
				if prev.Label != it.Label {
					continue
				}
				sameContent := prev.Kind == it.Kind && ((it.Kind == itField && prev.Field.same(it.Field)) || (it.Kind == itAgg && prev.Agg.same(it.Agg)))
				if !sameContent {
					return nil, aqlErr("syntax", fmt.Sprintf("two select items have the label %s. Give one of them another label, in the form: field AS label", quote(it.Label)))
				}
				dup = true
				break
			}
		}
		if !dup {
			items = append(items, it)
		}
	}
	rs.Items = items
	// GROUP BY
	for _, g := range x.GroupBy {
		f, err := rc.sideField(g)
		if err != nil {
			return nil, err
		}
		dup := false
		for _, p := range rs.GroupBy {
			if p.same(*f) {
				dup = true
			}
		}
		if !dup {
			rs.GroupBy = append(rs.GroupBy, *f)
		}
	}
	for i, it := range rs.Items {
		if it.Kind == itField || it.Kind == itAgg {
			rc.labels[it.Label] = i
		}
	}
	// S16
	hasStar := false
	for _, it := range rs.Items {
		if it.Kind == itStar || it.Kind == itSideStar {
			hasStar = true
		}
	}
	for _, it := range rs.Items {
		if !it.AS {
			continue
		}
		for _, g := range rs.GroupBy {
			if rc.selected(g) {
				continue
			}
			if rc.fieldLabel(g) == it.Label {
				return nil, rc.msgS16(it.Label, g.Side)
			}
		}
		if hasStar {
			for side := 0; side < 2; side++ {
				if side == 1 && rs.Join == nil {
					break
				}
				for _, fdef := range rs.entityOf(side).Fields {
					f := RField{Name: fdef.Name, Side: side}
					if rc.fieldLabel(f) == it.Label && !(it.Kind == itField && it.Field.same(f)) {
						return nil, rc.msgS16(it.Label, side)
					}
				}
			}
		}
	}
	// WHERE
	if x.Where != nil {
		c, err := rc.cond(x.Where, false, true, 0)
		if err != nil {
			return nil, err
		}
		rs.Where = c
		if err := rc.checkMatch(); err != nil {
			return nil, err
		}
	}
	// HAVING
	if x.Having != nil {
		if !rs.grouped() {
			return nil, rv.refuse(firstOperandPos(x.Having), "GROUP BY before HAVING, or an aggregate in the select list. Without groups, use WHERE")
		}
		c, err := rc.cond(x.Having, true, false, 0)
		if err != nil {
			return nil, err
		}
		rs.Having = c
	}
	// ORDER BY
	for _, k := range x.OrderBy {
		ok, err := rc.orderKey(k)
		if err != nil {
			return nil, err
		}
		rs.OrderBy = append(rs.OrderBy, ok)
	}
	return rs, nil
}

func (rc *readCtx) msgS16(label string, side int) *AqlError {
	return aqlErr("syntax", fmt.Sprintf("the label %s is also the name of a field of %s. Choose another label, in the form: field AS label", quote(label), rc.rs.entityOf(side).Name))
}

// fieldLabel is the label under which a field without AS is shown by a
// star or by GROUP BY.
func (rc *readCtx) fieldLabel(f RField) string {
	if rc.rs.Join != nil {
		return rc.rs.qualOf(f.Side) + "." + f.Name
	}
	return f.Name
}

func (rc *readCtx) selected(f RField) bool {
	for _, it := range rc.rs.Items {
		if it.Kind == itField && it.Field.same(f) {
			return true
		}
	}
	return false
}

func firstOperandPos(c aql.Condition) uint32 {
	switch x := c.(type) {
	case aql.Comparison:
		return operandPos(x.Operand)
	case aql.NullTest:
		return operandPos(x.Operand)
	case aql.InList:
		return operandPos(x.Operand)
	case aql.InQuery:
		return operandPos(x.Operand)
	case aql.AllOf:
		if len(x.Members) > 0 {
			return firstOperandPos(x.Members[0])
		}
	case aql.AnyOf:
		if len(x.Members) > 0 {
			return firstOperandPos(x.Members[0])
		}
	case aql.Negation:
		return firstOperandPos(x.Member)
	}
	return 0
}

func operandPos(o aql.Operand) uint32 {
	switch x := o.(type) {
	case aql.Word:
		return x.Position
	case aql.Aggregate:
		return x.Position
	}
	return 0
}

// joinOn checks the two Words of ON.
func (rc *readCtx) joinOn(j *aql.Join) *AqlError {
	rs := rc.rs
	a, b := rs.Entity, rs.Join.Entity
	refs := joinRefs(a, b)
	if len(refs) == 0 {
		if hasAnyReference(a) {
			var list []string
			for _, e := range catalog {
				if len(joinRefs(a, e)) > 0 {
					list = append(list, e.Name)
				}
			}
			return rc.rv.refuse(j.Source.Entity.Position, fmt.Sprintf("an entity with a reference to %s: %s", a.Name, strings.Join(list, ", ")))
		}
		return rc.rv.refuse(j.Source.Entity.Position, fmt.Sprintf("a statement without JOIN, because %s have no reference to another entity", a.Name))
	}
	l, errL := rc.sideField(j.Left)
	r, errR := rc.sideField(j.Right)
	if errL == nil && errR == nil {
		for _, pair := range [][2]*RField{{l, r}, {r, l}} {
			x, y := pair[0], pair[1]
			if x.Side == y.Side || x.Custom != nil || y.Custom != nil {
				continue
			}
			xe, ye := rs.entityOf(x.Side), rs.entityOf(y.Side)
			fdx := xe.field(x.Name)
			if fdx != nil && x.Name != xe.idField() && isReference(fdx, ye) && y.Name == ye.idField() {
				rs.Join.Ref, rs.Join.ID = *x, *y
				return nil
			}
		}
	}
	var forms []string
	if a == b {
		for _, f := range a.Fields {
			if f.Name != a.idField() && isReference(f, a) {
				forms = append(forms, fmt.Sprintf("a.%s = b.%s", f.Name, a.idField()), fmt.Sprintf("b.%s = a.%s", f.Name, a.idField()))
			}
		}
	} else {
		for _, f := range a.Fields {
			if f.Name != a.idField() && isReference(f, b) {
				forms = append(forms, fmt.Sprintf("%s.%s = %s.%s", a.Name, f.Name, b.Name, b.idField()))
			}
		}
		for _, f := range b.Fields {
			if f.Name != b.idField() && isReference(f, a) {
				forms = append(forms, fmt.Sprintf("%s.%s = %s.%s", b.Name, f.Name, a.Name, a.idField()))
			}
		}
	}
	return rc.rv.refuse(j.Left.Position, fmt.Sprintf("a reference between %s and %s, in the form: %s", a.Name, b.Name, strings.Join(forms, " or ")))
}

// joinRefs gives the reference fields between a and b in either direction.
func joinRefs(a, b *EntityDef) []string {
	var out []string
	for _, f := range a.Fields {
		if f.Name != a.idField() && isReference(f, b) && b.idField() != "" {
			out = append(out, a.Name+"."+f.Name)
		}
	}
	for _, f := range b.Fields {
		if f.Name != b.idField() && isReference(f, a) && a.idField() != "" {
			out = append(out, b.Name+"."+f.Name)
		}
	}
	return out
}

func hasAnyReference(a *EntityDef) bool {
	for _, e := range catalog {
		if len(joinRefs(a, e)) > 0 {
			return true
		}
	}
	return false
}

// cond resolves a condition. top is true for a conjunct of the WHERE.
func (rc *readCtx) cond(c aql.Condition, having, top bool, depth int) (Cond, *AqlError) {
	switch x := c.(type) {
	case aql.AllOf:
		out := &AllOf{}
		for _, m := range x.Members {
			r, err := rc.cond(m, having, top, depth)
			if err != nil {
				return nil, err
			}
			out.M = append(out.M, r)
		}
		return out, nil
	case aql.AnyOf:
		out := &AnyOf{}
		for _, m := range x.Members {
			r, err := rc.cond(m, having, false, depth+1)
			if err != nil {
				return nil, err
			}
			out.M = append(out.M, r)
		}
		return out, nil
	case aql.Negation:
		r, err := rc.cond(x.Member, having, false, depth+1)
		if err != nil {
			return nil, err
		}
		return &NotC{M: r}, nil
	case aql.Comparison:
		if having && x.Operator == aql.OpMatch {
			return nil, rc.rv.refuse(operandPos(x.Operand), "MATCH in WHERE, not in HAVING")
		}
		op, err := rc.operand(x.Operand, having)
		if err != nil {
			return nil, err
		}
		v := fromAql(x.Value)
		opr := string(x.Operator)
		if opr == "match" {
			return &Cmp{Op: op, Opr: opr, Val: v}, nil
		}
		if v.Kind == 't' && v.S == "" && (opr == "=" || opr == "!=") {
			return &NullT{Op: op, Neg: opr == "!="}, nil
		}
		if err := rc.checkValue(op, opr, v); err != nil {
			return nil, err
		}
		return &Cmp{Op: op, Opr: opr, Val: v}, nil
	case aql.NullTest:
		op, err := rc.operand(x.Operand, having)
		if err != nil {
			return nil, err
		}
		return &NullT{Op: op, Neg: x.Negated}, nil
	case aql.InList:
		op, err := rc.operand(x.Operand, having)
		if err != nil {
			return nil, err
		}
		out := &InL{Op: op}
		for _, v := range x.Values {
			sv := fromAql(v)
			if !sv.isNullish() {
				if err := rc.checkValue(op, "=", sv); err != nil {
					return nil, err
				}
			}
			out.Vals = append(out.Vals, sv)
		}
		return out, nil
	case aql.InQuery:
		op, err := rc.operand(x.Operand, having)
		if err != nil {
			return nil, err
		}
		sub, err := rc.rv.readStmt(&x.Query, true)
		if err != nil {
			return nil, err
		}
		return &InQ{Op: op, Query: sub}, nil
	}
	return nil, aqlErr("syntax", "the condition cannot be read")
}

func (rc *readCtx) operand(o aql.Operand, having bool) (Operand, *AqlError) {
	rs := rc.rs
	switch x := o.(type) {
	case aql.Aggregate:
		if !having {
			return Operand{}, rc.rv.refuse(x.Position, "a field name")
		}
		a, err := rc.aggregate(x)
		if err != nil {
			return Operand{}, err
		}
		return Operand{Kind: opAgg, Agg: a, Pos: x.Position}, nil
	case aql.Word:
		if having {
			if i, ok := rc.labels[x.Name]; ok {
				return Operand{Kind: opItem, Item: i, Pos: x.Position}, nil
			}
			f, err := rc.sideField(x)
			if err == nil {
				for _, g := range rs.GroupBy {
					if g.same(*f) {
						return Operand{Kind: opField, Field: *f, Pos: x.Position}, nil
					}
				}
			} else if err.Kind != "bad_name" {
				return Operand{}, err
			}
			return Operand{}, rc.rv.refuse(x.Position, "a field of GROUP BY, a label or an aggregate in HAVING")
		}
		f, err := rc.sideField(x)
		if err != nil {
			return Operand{}, err
		}
		return Operand{Kind: opField, Field: *f, Pos: x.Position}, nil
	}
	return Operand{}, aqlErr("syntax", "the operand cannot be read")
}

// operandType gives the field type of an operand.
func (rc *readCtx) operandType(op Operand) (FieldType, string) {
	rs := rc.rs
	switch op.Kind {
	case opField:
		return fieldTypeOf(rs, op.Field), op.Field.Name
	case opAgg:
		if op.Agg.Fn == "min" || op.Agg.Fn == "max" {
			if op.Agg.Field != nil {
				return fieldTypeOf(rs, *op.Agg.Field), op.Agg.Label
			}
		}
		return tNumber, op.Agg.Label
	case opItem:
		it := rs.Items[op.Item]
		if it.Kind == itAgg {
			return rc.operandType(Operand{Kind: opAgg, Agg: it.Agg})
		}
		return fieldTypeOf(rs, it.Field), it.Field.Name
	}
	return tString, ""
}

// checkValue: the value must fit the type of its field (V01, V02).
func (rc *readCtx) checkValue(op Operand, opr string, v SVal) *AqlError {
	switch opr {
	case "contains", "like", "match":
		return nil
	}
	t, name := rc.operandType(op)
	return checkValueType(t, name, opr, v)
}

func checkValueType(t FieldType, name, opr string, v SVal) *AqlError {
	if t == tBoolean && (opr == "<" || opr == "<=" || opr == ">" || opr == ">=") {
		return aqlErr("bad_value", fmt.Sprintf("%s is true or false: compare it with = or !=, for example %s = TRUE", name, name))
	}
	if !valueFits(t, v) {
		var tt, form string
		switch t {
		case tNumber:
			tt, form = "a number", "5 or 2.5"
		case tBoolean:
			tt, form = "true or false", "TRUE or FALSE"
		case tDate:
			tt, form = "a date", "'YYYY-MM-DD'"
		case tDatetime:
			tt, form = "a timestamp", "'YYYY-MM-DD' or 'YYYY-MM-DDThh:mm:ssZ'"
		}
		return aqlErr("bad_value", fmt.Sprintf("%s is %s: write the value as %s. Got %s.", name, tt, form, quote(v.text())))
	}
	return nil
}

// valueFits is the table of values in a condition.
func valueFits(t FieldType, v SVal) bool {
	if v.Kind == '0' {
		return true
	}
	switch t {
	case tNumber:
		if v.Kind == 'n' {
			return true
		}
		_, ok := toNumber(v.S)
		return v.Kind == 't' && ok
	case tBoolean:
		switch v.Kind {
		case 'b':
			return true
		case 'n':
			f, ok := toNumber(v.S)
			return ok && (f == 0 || f == 1)
		case 't':
			l := strings.ToLower(strings.TrimSpace(v.S))
			return l == "true" || l == "false"
		}
		return false
	case tDate, tDatetime:
		return v.Kind == 't' && (isCalendarDay(v.S) || isTimestamp(v.S))
	}
	return true
}

// conjuncts gives the conjuncts of a WHERE condition; nested AllOf are
// joined into the top level.
func conjuncts(c Cond) []Cond {
	if c == nil {
		return nil
	}
	if a, ok := c.(*AllOf); ok {
		var out []Cond
		for _, m := range a.M {
			out = append(out, conjuncts(m)...)
		}
		return out
	}
	return []Cond{c}
}

// checkMatch applies the rules of MATCH.
func (rc *readCtx) checkMatch() *AqlError {
	rs := rc.rs
	top := map[*Cmp]bool{}
	for _, c := range conjuncts(rs.Where) {
		if m, ok := c.(*Cmp); ok && m.Opr == "match" {
			top[m] = true
		}
	}
	seen := map[int]bool{}
	var walk func(c Cond, under bool) *AqlError
	walk = func(c Cond, under bool) *AqlError {
		switch x := c.(type) {
		case *AllOf:
			for _, m := range x.M {
				if err := walk(m, under); err != nil {
					return err
				}
			}
		case *AnyOf:
			for _, m := range x.M {
				if err := walk(m, true); err != nil {
					return err
				}
			}
		case *NotC:
			return walk(x.M, true)
		case *Cmp:
			if x.Opr != "match" {
				return nil
			}
			e := rs.entityOf(x.Op.Field.Side)
			if !e.NameSearch {
				var se []string
				for _, ce := range catalog {
					if ce.NameSearch {
						se = append(se, ce.Name)
					}
				}
				return rc.rv.refuse(x.Op.Pos, fmt.Sprintf("name CONTAINS 'text', because %s have no search. MATCH is for the name of %s", e.Name, strings.Join(se, ", ")))
			}
			if x.Op.Field.Name != "name" || x.Op.Field.Custom != nil {
				return rc.rv.refuse(x.Op.Pos, "the field name before MATCH. For other fields use CONTAINS")
			}
			if under || !top[x] {
				return rc.rv.refuse(x.Op.Pos, "MATCH as a condition of its own, joined with AND and without NOT")
			}
			if x.Val.Kind == 't' && x.Val.S == "" {
				return rc.rv.refuse(x.Op.Pos, "a text that is not empty after MATCH")
			}
			if seen[x.Op.Field.Side] {
				return rc.rv.refuse(x.Op.Pos, "one MATCH for each entity. Put the words into one text, or use CONTAINS")
			}
			seen[x.Op.Field.Side] = true
		}
		return nil
	}
	return walk(rs.Where, false)
}

// orderKey resolves a key of ORDER BY.
func (rc *readCtx) orderKey(k aql.OrderKey) (OKey, *AqlError) {
	rs := rc.rs
	switch x := k.Key.(type) {
	case aql.QuotedLabel:
		if i, ok := rc.labels[string(x.Label)]; ok {
			return OKey{Op: Operand{Kind: opItem, Item: i}, Desc: k.Descending}, nil
		}
		return OKey{}, rc.rv.refuse(x.Position, "a label of a select item, a field or an aggregate after ORDER BY")
	case aql.Aggregate:
		if !rs.grouped() {
			return OKey{}, rc.rv.refuse(x.Position, "a field name")
		}
		a, err := rc.aggregate(x)
		if err != nil {
			return OKey{}, err
		}
		return OKey{Op: Operand{Kind: opAgg, Agg: a}, Desc: k.Descending}, nil
	case aql.Word:
		if i, ok := rc.labels[x.Name]; ok {
			return OKey{Op: Operand{Kind: opItem, Item: i}, Desc: k.Descending}, nil
		}
		f, err := rc.sideField(x)
		if err != nil {
			return OKey{}, err
		}
		if rs.grouped() {
			ok := rc.selected(*f)
			for _, g := range rs.GroupBy {
				if g.same(*f) {
					ok = true
				}
			}
			if !ok {
				return OKey{}, rc.rv.refuse(x.Position, "a field of GROUP BY, a selected field or an aggregate after ORDER BY")
			}
		}
		return OKey{Op: Operand{Kind: opField, Field: *f}, Desc: k.Descending}, nil
	}
	return OKey{}, aqlErr("syntax", "the key cannot be read")
}

// ---------------------------------------------------------------------
// Write statements

func changeable() []string {
	var out []string
	for _, e := range catalog {
		if e.hasOps() {
			out = append(out, e.Name)
		}
	}
	return out
}

func (rv *resolver) writeEntity(w aql.Word, op string) (*EntityDef, *AqlError) {
	e := lookupEntity(w.Name)
	if e == nil {
		return nil, aqlErr("bad_name", fmt.Sprintf("unknown entity %s. Entities that can be changed: %s", quote(w.Name), strings.Join(changeable(), ", ")))
	}
	if !e.hasOps() {
		return nil, aqlErr("bad_name", fmt.Sprintf("%s cannot be changed. Entities that can be changed: %s", e.Name, strings.Join(changeable(), ", ")))
	}
	has := map[string]bool{"insert": e.CreateRoute != "", "update": e.UpdateRoute != "", "delete": e.DeleteRoute != ""}
	if !has[op] {
		done := map[string]string{"insert": "created", "update": "changed", "delete": "deleted"}[op]
		var list []string
		for _, c := range catalog {
			if (op == "insert" && c.CreateRoute != "") || (op == "update" && c.UpdateRoute != "") || (op == "delete" && c.DeleteRoute != "") {
				list = append(list, c.Name)
			}
		}
		return nil, aqlErr("bad_name", fmt.Sprintf("%s cannot be %s. Entities that can be %s: %s", e.Name, done, done, strings.Join(list, ", ")))
	}
	return e, nil
}

func (s *Session) writableList(e *EntityDef) string {
	var out []string
	for _, f := range e.Fields {
		switch f.Writable {
		case wYes:
			out = append(out, f.Name)
		case wInsertOnly:
			out = append(out, f.Name+" (INSERT only)")
		}
	}
	return strings.Join(out, ", ")
}

func (s *Session) msgW16(e *EntityDef, opening string) string {
	parent := ""
	if e.CreateRoute != "" {
		parent = ", and parent in INSERT"
	}
	hint := ""
	if w := customNames(s.customFieldsIfRead(e), true); len(w) > 0 {
		hint = ". Custom fields, with UPDATE only: " + joinLimited(w)
	}
	return fmt.Sprintf("%s Fields of %s that can be set: %s%s%s", opening, e.Name, s.writableList(e), parent, hint)
}

// writeField resolves a column or an assigned field.
func (rv *resolver) writeField(e *EntityDef, w aql.Word, insert bool) (*RField, *AqlError) {
	s := rv.s
	_, name, custom := splitWord(w.Name)
	f, err := s.resolveField(e, name, custom, true)
	if err != nil {
		return nil, err
	}
	if f == nil {
		return nil, aqlErr("bad_name", s.msgW16(e, fmt.Sprintf("unknown field %s on %s.", quote(w.Name), e.Name)))
	}
	if f.Custom != nil {
		if !f.Custom.Kind.CanBeSet {
			return nil, aqlErr("bad_name", s.msgW16(e, fmt.Sprintf("the field %s of %s cannot be set.", f.Name, e.Name)))
		}
		if insert {
			return nil, aqlErr("bad_name", fmt.Sprintf("custom fields cannot be set in INSERT. Leave out %s, create the record, and then send: UPDATE %s SET %s = '...' WHERE id = '...'", f.Name, e.Name, f.Name))
		}
		return f, nil
	}
	if f.Name == e.idField() {
		return nil, aqlErr("bad_name", fmt.Sprintf("the id of a record cannot be set. Fields of %s that can be set: %s", e.Name, s.writableList(e)))
	}
	fdef := e.field(f.Name)
	switch {
	case fdef.Writable == wNo:
		return nil, aqlErr("bad_name", s.msgW16(e, fmt.Sprintf("the field %s of %s cannot be set.", f.Name, e.Name)))
	case fdef.Writable == wInsertOnly && !insert:
		return nil, aqlErr("bad_name", s.msgW16(e, fmt.Sprintf("the field %s of %s can be set in INSERT only.", f.Name, e.Name)))
	}
	return f, nil
}

func noNull(v SVal) *AqlError {
	if v.Kind == '0' {
		return aqlErr("syntax", "NULL cannot be written. Leave the field out.")
	}
	return nil
}

func (rv *resolver) insertStmt(x *aql.InsertStatement) (*WriteStmt, *AqlError) {
	e, err := rv.writeEntity(x.Entity, "insert")
	if err != nil {
		return nil, err
	}
	ws := &WriteStmt{Op: "insert", Entity: e}
	for i, col := range x.Columns {
		v := fromAql(x.Values[i])
		if err := noNull(v); err != nil {
			return nil, err
		}
		lw := strings.ToLower(col.Name)
		isParent := lw == "parent" || (e.ParentKind != "" && e.ParentKind != "any" && lw == e.ParentKind)
		if !isParent && e.ParentField != "" {
			if t, ok := e.OtherFieldNames[lw]; ok && t == e.ParentField {
				isParent = true
			}
			if lw == e.ParentField {
				isParent = true
			}
		}
		if isParent {
			if ws.Parent != nil && !(ws.Parent.Kind == v.Kind && ws.Parent.S == v.S) {
				return nil, aqlErr("syntax", "the parent is given twice with different values")
			}
			vv := v
			ws.Parent = &vv
			continue
		}
		f, err := rv.writeField(e, col, true)
		if err != nil {
			return nil, err
		}
		for _, a := range ws.Fields {
			if a.Field.Name == f.Name {
				return nil, aqlErr("syntax", fmt.Sprintf("the field %s is given twice. A statement sets each field once.", f.Name))
			}
		}
		ws.Fields = append(ws.Fields, Assign{Field: *f, Val: v, Pos: col.Position})
	}
	return ws, nil
}

func (rv *resolver) guards(e *EntityDef, guards []aql.Assignment, ws *WriteStmt) *AqlError {
	s := rv.s
	if len(guards) == 0 {
		e := aql.RefuseWithoutID()
		return aqlErr(string(e.Kind), e.Message)
	}
	g0 := guards[0]
	_, name, custom := splitWord(g0.Field.Name)
	idf := e.idField()
	isID := false
	if !custom && idf != "" {
		if f, _ := s.resolveFieldCatalog(e, name); f == idf {
			isID = true
		}
	}
	if !isID {
		e := aql.RefuseWithoutID()
		return aqlErr(string(e.Kind), e.Message)
	}
	v := fromAql(g0.Value)
	if v.Kind == 'b' {
		return rv.refuse(g0.Field.Position, "the id of the record in single quotes")
	}
	if v.Kind == '0' {
		e := aql.RefuseWithoutID()
		return aqlErr(string(e.Kind), e.Message)
	}
	ws.ID = v
	for _, g := range guards[1:] {
		_, gname, gcustom := splitWord(g.Field.Name)
		f, err := s.resolveField(e, gname, gcustom, true)
		if err != nil {
			return err
		}
		if f == nil {
			hint := ""
			if cl := customNames(s.customFieldsIfRead(e), false); len(cl) > 0 {
				hint = ". Custom fields of " + e.Name + ": " + joinLimited(cl)
			}
			return aqlErr("bad_name", fmt.Sprintf("unknown field %s on %s. Fields of %s: %s%s", quote(g.Field.Name), e.Name, e.Name, fieldList(e), hint))
		}
		gv := fromAql(g.Value)
		if !gv.isNullish() {
			if err := checkValueType(fieldDefOf(e, *f).Type, f.Name, "=", gv); err != nil {
				return err
			}
		}
		ws.Guards = append(ws.Guards, Assign{Field: *f, Val: gv, Pos: g.Field.Position})
	}
	return nil
}

// resolveFieldCatalog resolves a word by the catalog alone (steps 4 a to d).
func (s *Session) resolveFieldCatalog(e *EntityDef, name string) (string, bool) {
	w := strings.ToLower(name)
	if f := e.field(w); f != nil {
		return f.Name, true
	}
	if t, ok := e.OtherFieldNames[w]; ok && e.field(t) != nil {
		return t, true
	}
	if e.Name != "products" {
		if t, ok := commonOtherNames[w]; ok && e.field(t) != nil {
			return t, true
		}
	}
	if id := e.idField(); id != "" && (w == e.Singular || w == e.Singular+"_id") {
		return id, true
	}
	if w == e.Singular+"_name" && e.field("name") != nil {
		return "name", true
	}
	return "", false
}

func (rv *resolver) updateStmt(x *aql.UpdateStatement) (*WriteStmt, *AqlError) {
	e, err := rv.writeEntity(x.Entity, "update")
	if err != nil {
		return nil, err
	}
	ws := &WriteStmt{Op: "update", Entity: e}
	for _, a := range x.Assignments {
		v := fromAql(a.Value)
		if err := noNull(v); err != nil {
			return nil, err
		}
		f, err := rv.writeField(e, a.Field, false)
		if err != nil {
			return nil, err
		}
		for _, p := range ws.Fields {
			if p.Field.Name == f.Name {
				return nil, aqlErr("syntax", fmt.Sprintf("the field %s is given twice. A statement sets each field once.", f.Name))
			}
		}
		ws.Fields = append(ws.Fields, Assign{Field: *f, Val: v, Pos: a.Field.Position})
	}
	if err := rv.guards(e, x.Guards, ws); err != nil {
		return nil, err
	}
	return ws, nil
}

func (rv *resolver) deleteStmt(x *aql.DeleteStatement) (*WriteStmt, *AqlError) {
	e, err := rv.writeEntity(x.Entity, "delete")
	if err != nil {
		return nil, err
	}
	ws := &WriteStmt{Op: "delete", Entity: e}
	if err := rv.guards(e, x.Guards, ws); err != nil {
		return nil, err
	}
	return ws, nil
}
