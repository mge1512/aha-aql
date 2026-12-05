// generated from spec: aha-aql.spec.md sha256:3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd

package main

// insert-statement, update-statement, delete-statement, check-write-values
// and write-request.

import (
	"fmt"
	"net/url"
	"regexp"
	"strings"
)

// WriteResult is the result of a write statement.
type WriteResult struct {
	ID     string
	Values *Obj
	Msg    string
}

func (w *WriteResult) object() *Obj {
	o := newObj()
	if w.ID != "" {
		o.Set("id", w.ID)
	}
	if w.Values != nil {
		for _, k := range w.Values.Keys() {
			o.Set(k, w.Values.Get(k))
		}
	}
	o.Set("message", w.Msg)
	return o
}

// checked is a checked value: a string, a number, a bool or a TextList.
type checked struct {
	Field RField
	Val   any // string, float64, bool, []string
}

var reEmail = regexp.MustCompile(`^[^@\s]+@[^@\s]+$`)

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

// msgW25 is the message for a record of a kind that does not exist.
func (s *Session) msgW25(kind, value string, product *Product) *AqlError {
	if kind == "requirement" {
		up := strings.ToUpper(value)
		feat := up
		if i := strings.LastIndex(up, "-"); i > 0 {
			feat = up[:i]
		}
		return aqlErr("not_found", fmt.Sprintf("there is no requirement with the id %s. To find the id, use the query tool: SELECT id, name FROM requirements WHERE feature = '%s'", quote(value), feat))
	}
	key := ""
	if product != nil {
		key = product.Key
	} else if p := s.productByKey(refPrefix(value)); p != nil && isRefNum(value) {
		key = p.Key
	} else {
		key = s.key()
	}
	ke := entityOfKind(kind)
	en := kind + "s"
	if ke != nil {
		en = ke.Name
	}
	return aqlErr("not_found", fmt.Sprintf("there is no %s with the id %s. To find the id, use the query tool: SELECT id, name FROM %s WHERE product = '%s'", kind, quote(value), en, key))
}

// msgW24 lists the records of a kind in a product.
func (s *Session) msgW24(kind, value string, p *Product) *AqlError {
	ke := entityOfKind(kind)
	route := buildRoute("/products/{product}/"+ke.Name, map[string]string{"product": p.ID})
	recs, f := s.readList(route, url.Values{"fields": {"reference_num,name"}}, false, 0)
	if f != nil {
		return s.failErr(f)
	}
	return aqlErr("wrong_kind", fmt.Sprintf("%s is a product, not %s. Use the id of one of its %s: %s", quote(value), withArticle(kind), ke.Name, recordList(recs)))
}

// statusNames gives the workflow statuses of the entity in the product.
func (s *Session) statusNames(e *EntityDef, p *Product) ([]string, *AqlError) {
	sts, f := s.statusesOf(p)
	if f != nil {
		return nil, s.failErr(f)
	}
	var out []string
	for _, st := range sts {
		if st.Entity == e.Name {
			out = append(out, st.Name)
		}
	}
	return out, nil
}

// checkWriteValues is check-write-values.
func (s *Session) checkWriteValues(e *EntityDef, fields []Assign, product func() (*Product, *AqlError)) ([]checked, *AqlError) {
	var out []checked
	for _, a := range fields {
		v := a.Val
		name := a.Field.Name
		if cf := a.Field.Custom; cf != nil {
			c, err := s.checkCustom(cf, v)
			if err != nil {
				return nil, err
			}
			out = append(out, checked{Field: a.Field, Val: c})
			continue
		}
		fdef := e.field(name)
		switch fdef.Type {
		case tString, tText:
			if v.Kind != 't' {
				return nil, aqlErr("bad_value", name+" must be text in single quotes")
			}
			if name == "tags" && e.Name == "features" {
				out = append(out, checked{Field: a.Field, Val: splitCommas(v.S)})
				continue
			}
			out = append(out, checked{Field: a.Field, Val: v.S})
		case tNumber:
			n, ok := toNumber(v.S)
			if (v.Kind != 'n' && v.Kind != 't') || !ok {
				return nil, aqlErr("bad_value", name+" must be a number")
			}
			out = append(out, checked{Field: a.Field, Val: n})
		case tBoolean:
			switch {
			case v.Kind == 'b':
				out = append(out, checked{Field: a.Field, Val: v.B})
			case v.Kind == 't' && strings.EqualFold(strings.TrimSpace(v.S), "true"):
				out = append(out, checked{Field: a.Field, Val: true})
			case v.Kind == 't' && strings.EqualFold(strings.TrimSpace(v.S), "false"):
				out = append(out, checked{Field: a.Field, Val: false})
			default:
				return nil, aqlErr("bad_value", name+" must be true or false")
			}
		case tDate:
			d, ok := checkDate(v)
			if !ok {
				return nil, aqlErr("bad_value", fmt.Sprintf("%s: invalid date %s, use YYYY-MM-DD", name, quote(v.text())))
			}
			out = append(out, checked{Field: a.Field, Val: d})
		case tUser:
			u, err := s.checkUser(name, v, false)
			if err != nil {
				return nil, err
			}
			out = append(out, checked{Field: a.Field, Val: u})
		case tReference:
			val := v.text()
			if v.Kind == 'b' {
				return nil, aqlErr("bad_value", name+" must be text in single quotes")
			}
			if isNumericID(val) || refKind(val) == fdef.RefKind {
				out = append(out, checked{Field: a.Field, Val: strings.ToUpper(val)})
				continue
			}
			ps, f := s.productList()
			if f != nil {
				return nil, s.failErr(f)
			}
			if p := findProduct(ps, val); p != nil {
				return nil, s.msgW24(fdef.RefKind, val, p)
			}
			return nil, s.msgW25(fdef.RefKind, val, nil)
		case tStatus:
			if v.Kind != 't' {
				return nil, aqlErr("bad_value", fmt.Sprintf("workflow status %s not found for %s; valid statuses: (none)", quote(v.text()), e.Singular))
			}
			p, err := product()
			if err != nil {
				return nil, err
			}
			var names []string
			if p != nil {
				names, err = s.statusNames(e, p)
				if err != nil {
					return nil, err
				}
			}
			found := ""
			for _, n := range names {
				if textEq(n, v.S) {
					found = n
					break
				}
			}
			if found == "" {
				list := "(none)"
				if len(names) > 0 {
					list = strings.Join(names, ", ")
				}
				return nil, aqlErr("bad_value", fmt.Sprintf("workflow status %s not found for %s; valid statuses: %s", quote(v.S), e.Singular, list))
			}
			out = append(out, checked{Field: a.Field, Val: found})
		default:
			out = append(out, checked{Field: a.Field, Val: v.text()})
		}
	}
	return out, nil
}

func checkDate(v SVal) (string, bool) {
	if v.Kind != 't' {
		return "", false
	}
	s := strings.TrimSpace(v.S)
	if isCalendarDay(s) {
		return s, true
	}
	if len(s) > 10 && isCalendarDay(s[:10]) && isTimestamp(s) {
		return s[:10], true
	}
	return "", false
}

// checkUser is step 6 (catalog) or step 10 f (custom users) of
// check-write-values for one part.
func (s *Session) checkUser(name string, v SVal, numericMe bool) (string, *AqlError) {
	val := strings.TrimSpace(v.text())
	if v.Kind == 't' && isMe(val) {
		me, err := s.currentUser()
		if err != nil {
			return "", err
		}
		if numericMe {
			return digits(me["id"]), nil
		}
		return textOf(me["email"]), nil
	}
	if (v.Kind == 't' || v.Kind == 'n') && (reEmail.MatchString(val) || isNumericID(val)) {
		return val, nil
	}
	return "", aqlErr("bad_value", fmt.Sprintf("%s: there is no user %s. Use an e-mail address, or 'me' for yourself", name, quote(v.text())))
}

func (s *Session) checkCustom(cf *CustomField, v SVal) (any, *AqlError) {
	name := cf.Name
	mustText := func() *AqlError {
		if v.Kind != 't' {
			return aqlErr("bad_value", name+" must be text in single quotes")
		}
		return nil
	}
	switch cf.Kind.Kind {
	case "text", "url", "note", "choice":
		if err := mustText(); err != nil {
			return nil, err
		}
		return v.S, nil
	case "number":
		n, ok := toNumber(v.S)
		if (v.Kind != 'n' && v.Kind != 't') || !ok {
			return nil, aqlErr("bad_value", name+" must be a number")
		}
		return n, nil
	case "date":
		d, ok := checkDate(v)
		if !ok {
			return nil, aqlErr("bad_value", fmt.Sprintf("%s: invalid date %s, use YYYY-MM-DD", name, quote(v.text())))
		}
		return d, nil
	case "fixed_choice":
		if err := mustText(); err != nil {
			return nil, err
		}
		if v.S == "" {
			return "", nil
		}
		opts, err := s.optionsOf(cf)
		if err != nil {
			return nil, err
		}
		for _, o := range opts {
			if textEq(o, v.S) {
				return o, nil
			}
		}
		return nil, aqlErr("bad_value", fmt.Sprintf("%s: there is no option %s. Options: %s", name, quote(v.S), joinLimited(opts)))
	case "tags", "fixed_tags":
		if err := mustText(); err != nil {
			return nil, err
		}
		tags := splitCommas(v.S)
		if tags == nil {
			tags = []string{}
		}
		if cf.Kind.Kind == "fixed_tags" && len(tags) > 0 {
			opts, err := s.optionsOf(cf)
			if err != nil {
				return nil, err
			}
			for i, t := range tags {
				found := ""
				for _, o := range opts {
					if textEq(o, t) {
						found = o
						break
					}
				}
				if found == "" {
					return nil, aqlErr("bad_value", fmt.Sprintf("%s: there is no option %s. Options: %s", name, quote(t), joinLimited(opts)))
				}
				tags[i] = found
			}
		}
		return tags, nil
	case "users":
		if err := mustText(); err != nil {
			return nil, err
		}
		parts := []string{}
		for _, p := range splitCommas(v.S) {
			u, err := s.checkUser(name, SVal{Kind: 't', S: p}, true)
			if err != nil {
				return nil, err
			}
			parts = append(parts, u)
		}
		return parts, nil
	}
	return nil, aqlErr("bad_name", fmt.Sprintf("the field %s cannot be set", name))
}

// writeBody is write-request.
func writeBody(e *EntityDef, fields []checked, create bool) *Obj {
	inner := newObj()
	var custom *Obj
	var metric *Obj
	for _, c := range fields {
		if c.Field.Custom != nil {
			if custom == nil {
				custom = newObj()
				inner.Set("custom_fields", custom)
			}
			custom.Set(c.Field.Custom.Key, c.Val)
			continue
		}
		fdef := e.field(c.Field.Name)
		m := c.Field.Name
		if fdef.RequestMember != "" {
			m = fdef.RequestMember
		}
		val := c.Val
		if c.Field.Name == "tags" && e.Name == "features" {
			if l, ok := val.([]string); ok {
				val = strings.Join(l, ",")
			}
		}
		if e.Name == "goals" && create {
			if c.Field.Name == "success_metric" {
				if metric == nil {
					metric = newObj()
				}
				metric.Set("name", val)
				inner.Set("success_metric", metric)
				continue
			}
			if c.Field.Name == "status" {
				if metric == nil {
					metric = newObj()
					inner.Set("success_metric", metric)
				}
				metric.Set("workflow_status", val)
				continue
			}
		}
		inner.Set(m, val)
	}
	if metric != nil && metric.Has("workflow_status") && metric.Has("name") && metric.Keys()[0] != "name" {
		re := newObj()
		re.Set("name", metric.Get("name"))
		re.Set("workflow_status", metric.Get("workflow_status"))
		inner.Set("success_metric", re)
		*metric = *re
	}
	body := newObj()
	body.Set(e.Singular, inner)
	return body
}

// writeFail maps a failure of a write request.
func (s *Session) writeFail(f *ApiFailure) *AqlError {
	switch f.Kind {
	case fNotAuthorized, fRateLimited, fUnreachable:
		return s.failErr(f)
	}
	return aqlErr("api_error", msgX03(f))
}

// checkedValue is the value of a checked field as a result shows it.
func checkedValue(v any) any {
	if l, ok := v.([]string); ok {
		return strings.Join(l, ", ")
	}
	return v
}

// ---------------------------------------------------------------------
// insert-statement

func (s *Session) insert(ws *WriteStmt, dryRun bool) (*WriteResult, *AqlError) {
	e := ws.Entity
	if ws.Parent == nil {
		pt := map[string]string{"release": "a release", "product": "a product", "feature": "a feature", "any": "the record to comment on"}[e.ParentKind]
		return nil, aqlErr("bad_value", fmt.Sprintf("parent is required: INSERT needs the column parent with the id of %s. Form: INSERT INTO entity (parent, field, ...) VALUES ('parent id', 'value', ...)", pt))
	}
	pv := ws.Parent.text()
	var product *Product
	var parentRec string // the parent as a route value
	route := ""
	switch e.ParentKind {
	case "product":
		p, err := s.resolveProduct(pv, e, false)
		if err != nil {
			return nil, err
		}
		product = p
		route = buildRoute(e.CreateRoute, map[string]string{"product": p.ID})
	case "any":
		k := refKind(pv)
		switch k {
		case "feature", "epic", "idea", "release", "initiative", "goal", "requirement":
		default:
			return nil, aqlErr("wrong_kind", fmt.Sprintf("parent = needs the id of the commented record, for example '%s-23'. Got %s.", s.key(), quote(pv)))
		}
		parentRec = strings.ToUpper(pv)
		route = buildRoute("/"+entityOfKind(k).Name+"/{parent}/comments", map[string]string{"parent": parentRec})
	default:
		if !(isNumericID(pv) || refKind(pv) == e.ParentKind) {
			ps, f := s.productList()
			if f != nil {
				return nil, s.failErr(f)
			}
			if p := findProduct(ps, pv); p != nil {
				return nil, s.msgW24(e.ParentKind, pv, p)
			}
			return nil, s.msgW25(e.ParentKind, pv, nil)
		}
		parentRec = pv
		if isRefNum(pv) {
			parentRec = strings.ToUpper(pv)
		}
		route = buildRoute(e.CreateRoute, map[string]string{e.ParentKind: parentRec})
	}
	required := "name"
	if e.Name == "comments" {
		required = "body"
	}
	has := func(f string) bool {
		for _, a := range ws.Fields {
			if a.Field.Name == f && a.Field.Custom == nil && !(a.Val.Kind == 't' && a.Val.S == "") {
				return true
			}
		}
		return false
	}
	if !has(required) {
		return nil, aqlErr("bad_value", fmt.Sprintf("%s is required to create %s", required, withArticle(e.Singular)))
	}
	if e.Name == "goals" && !has("success_metric") {
		return nil, aqlErr("bad_value", "success_metric is required to create a goal")
	}
	productOf := func() (*Product, *AqlError) {
		if product != nil {
			return product, nil
		}
		pe := entityOfKind(refKind(parentRec))
		if pe == nil && isNumericID(parentRec) {
			pe = entityOfKind(e.ParentKind)
		}
		if pe == nil {
			return nil, nil
		}
		rec, f := apiRecord(s.acct, "GET", buildRoute(pe.readRoute("id"), map[string]string{"id": parentRec}), pe.Singular, nil)
		if f != nil {
			if f.Kind == fNotFound {
				return nil, s.msgW25(pe.Kind, pv, nil)
			}
			return nil, s.failErr(f)
		}
		return s.productByID(digits(rec["product_id"])), nil
	}
	vals, err := s.checkWriteValues(e, ws.Fields, productOf)
	if err != nil {
		return nil, err
	}
	if dryRun {
		o := newObj()
		for _, c := range vals {
			o.Set(c.Field.Name, checkedValue(c.Val))
		}
		where := strings.ToUpper(pv)
		if product != nil {
			where = product.Key
		}
		return &WriteResult{Values: o, Msg: fmt.Sprintf("would create %s under %s", e.Singular, where)}, nil
	}
	body := writeBody(e, vals, true)
	rec, f := apiRecord(s.acct, "POST", route, e.Singular, body)
	if f != nil {
		switch f.Kind {
		case fNotFound:
			k := e.ParentKind
			if k == "any" {
				k = refKind(pv)
			}
			return nil, s.msgW25(k, pv, nil)
		}
		return nil, s.writeFail(f)
	}
	conv := s.convert(e, rec, "", parentRec, nil, map[string]bool{})
	id := textOf(conv.Vals[e.idField()])
	parentShown := parentRec
	if product != nil {
		parentShown = product.Key
	}
	o := newObj()
	if e.Name == "comments" {
		o.Set("parent", parentShown)
		o.Set("body", conv.Vals["body"])
		o.Set("created_at", conv.Vals["created_at"])
		return &WriteResult{ID: id, Values: o, Msg: "Comment added to " + parentShown}, nil
	}
	o.Set("name", conv.Vals["name"])
	o.Set("parent", parentShown)
	return &WriteResult{ID: id, Values: o, Msg: fmt.Sprintf("%s %s created", capitalize(e.Singular), id)}, nil
}

// ---------------------------------------------------------------------
// update-statement and delete-statement

// readTarget is steps 1 to 4 of update-statement and delete-statement.
func (s *Session) readTarget(ws *WriteStmt) (*Rec, string, *Product, *AqlError) {
	e := ws.Entity
	idv := strings.TrimSpace(ws.ID.text())
	ok := isNumericID(idv)
	if e.Name != "comments" && e.Kind != "" && refKind(idv) == e.Kind {
		ok = true
	}
	if !ok {
		if k := refKind(idv); k != "" {
			return nil, "", nil, aqlErr("wrong_kind", fmt.Sprintf("%s is the id of %s, not of %s. To read it: SELECT * FROM %s WHERE id = '%s'",
				quote(idv), withArticle(k), withArticle(e.Kind), entityOfKind(k).Name, strings.ToUpper(idv)))
		}
		if e.Name == "comments" {
			return nil, "", nil, aqlErr("wrong_kind", fmt.Sprintf("%s is not the id of a comment. To find the id: SELECT id, body FROM comments WHERE parent = '%s-23'", quote(idv), s.key()))
		}
		return nil, "", nil, aqlErr("wrong_kind", fmt.Sprintf("%s is not an id. An id looks like '%s'. To search by name: SELECT * FROM %s WHERE name CONTAINS %s",
			quote(idv), exampleID(e.Kind, s.key()), e.Name, quote(idv)))
	}
	if isRefNum(idv) {
		idv = strings.ToUpper(idv)
	}
	rec, f := apiRecord(s.acct, "GET", buildRoute(e.readRoute("id"), map[string]string{"id": idv}), e.Singular, nil)
	if f != nil {
		if f.Kind == fNotFound {
			return nil, "", nil, aqlErr("not_found", fmt.Sprintf("there is no %s with the id %s", e.Singular, quote(ws.ID.text())))
		}
		return nil, "", nil, s.failErr(f)
	}
	var customs []*CustomField
	used := map[string]bool{}
	for _, g := range append(append([]Assign{}, ws.Guards...), ws.Fields...) {
		used[g.Field.Name] = true
		if g.Field.Custom != nil {
			customs = append(customs, g.Field.Custom)
		}
	}
	conv := s.convert(e, rec, "", "", customs, used)
	// lookups for the guards
	for _, g := range ws.Guards {
		t := fieldDefOf(e, g.Field).Type
		if t == tUser && g.Val.Kind == 't' {
			need := isMe(g.Val.S)
			for _, p := range splitCommas(g.Val.S) {
				if isMe(p) && g.Field.Custom != nil {
					need = true
				}
			}
			if need {
				if _, err := s.currentUser(); err != nil {
					return nil, "", nil, err
				}
			}
		}
		if t == tKey {
			if _, f := s.productList(); f != nil {
				return nil, "", nil, s.failErr(f)
			}
		}
	}
	rs := &ReadStmt{Entity: e}
	ev := &evaluator{s: s, rs: rs, applied: map[Cond]bool{}}
	shownID := textOf(conv.Vals[e.idField()])
	if shownID == "" {
		shownID = idv
	}
	for _, g := range ws.Guards {
		var c Cond
		if g.Val.isNullish() {
			c = &NullT{Op: Operand{Kind: opField, Field: g.Field}}
		} else {
			c = &Cmp{Op: Operand{Kind: opField, Field: g.Field}, Opr: "=", Val: g.Val}
		}
		if !ev.eval(c, recSet{conv}) {
			cur := conv.Vals[g.Field.Name]
			if isEmptyValue(cur) {
				return nil, "", nil, aqlErr("guard_failed", fmt.Sprintf("nothing was changed: %s %s has no %s, not %s", e.Singular, shownID, g.Field.Name, quote(g.Val.text())))
			}
			return nil, "", nil, aqlErr("guard_failed", fmt.Sprintf("nothing was changed: %s %s has %s = %s, not %s", e.Singular, shownID, g.Field.Name, quote(textOf(cur)), quote(g.Val.text())))
		}
	}
	var product *Product
	pid := digits(rec["product_id"])
	if pid != "" {
		product = &Product{ID: pid}
	}
	return conv, idv, product, nil
}

func (s *Session) update(ws *WriteStmt, dryRun bool) (*WriteResult, *AqlError) {
	e := ws.Entity
	conv, idv, prod, err := s.readTarget(ws)
	if err != nil {
		return nil, err
	}
	shownID := textOf(conv.Vals[e.idField()])
	if shownID == "" {
		shownID = idv
	}
	productOf := func() (*Product, *AqlError) {
		if prod == nil {
			return nil, nil
		}
		return prod, nil
	}
	vals, err := s.checkWriteValues(e, ws.Fields, productOf)
	if err != nil {
		if err.Kind == "not_found" && strings.Contains(err.Msg, "WHERE product = '") && prod != nil {
			// <PRODUCT> is the product of the record that the statement changes
			for _, c := range ws.Fields {
				if fd := e.field(c.Field.Name); fd != nil && fd.Type == tReference {
					if p := s.productByID(prod.ID); p != nil {
						return nil, s.msgW25(fd.RefKind, c.Val.text(), p)
					}
				}
			}
		}
		return nil, err
	}
	if dryRun {
		o := newObj()
		for _, c := range vals {
			o.Set(c.Field.Name, checkedValue(c.Val))
		}
		return &WriteResult{ID: shownID, Values: o, Msg: fmt.Sprintf("would update %s %s", e.Singular, shownID)}, nil
	}
	body := writeBody(e, vals, false)
	route := buildRoute(e.UpdateRoute, map[string]string{"id": idv})
	rec, f := apiRecord(s.acct, "PUT", route, e.Singular, body)
	if f != nil {
		if f.Kind == fNotFound {
			var refs []checked
			for _, c := range vals {
				if fd := e.field(c.Field.Name); c.Field.Custom == nil && fd != nil && fd.Type == tReference {
					refs = append(refs, c)
				}
			}
			if len(refs) == 1 && len(vals) >= 1 {
				fd := e.field(refs[0].Field.Name)
				var p *Product
				if prod != nil {
					p = s.productByID(prod.ID)
				}
				return nil, s.msgW25(fd.RefKind, textOf(refs[0].Val), p)
			}
		}
		return nil, s.writeFail(f)
	}
	var customs []*CustomField
	used := map[string]bool{"name": true}
	for _, c := range vals {
		used[c.Field.Name] = true
		if c.Field.Custom != nil {
			customs = append(customs, c.Field.Custom)
		}
	}
	after := s.convert(e, rec, "", "", customs, used)
	o := newObj()
	if e.Name == "comments" {
		o.Set("parent", after.Vals["parent"])
	} else {
		o.Set("name", after.Vals["name"])
	}
	for _, c := range vals {
		if !o.Has(c.Field.Name) {
			o.Set(c.Field.Name, after.Vals[c.Field.Name])
		}
	}
	msg := fmt.Sprintf("%s %s updated", capitalize(e.Singular), shownID)
	if len(vals) == 1 && vals[0].Field.Name == "status" && vals[0].Field.Custom == nil {
		msg = fmt.Sprintf("%s %s status changed to '%s'", capitalize(e.Singular), shownID, textOf(after.Vals["status"]))
	}
	return &WriteResult{ID: shownID, Values: o, Msg: msg}, nil
}

func (s *Session) delete(ws *WriteStmt, dryRun bool) (*WriteResult, *AqlError) {
	e := ws.Entity
	conv, idv, prod, err := s.readTarget(ws)
	if err != nil {
		return nil, err
	}
	shownID := textOf(conv.Vals[e.idField()])
	if shownID == "" {
		shownID = idv
	}
	if dryRun {
		return &WriteResult{ID: shownID, Msg: fmt.Sprintf("would delete %s %s", e.Singular, shownID)}, nil
	}
	params := map[string]string{"id": idv}
	if prod != nil {
		params["product"] = prod.ID
	}
	if f := apiDelete(s.acct, buildRoute(e.DeleteRoute, params)); f != nil {
		return nil, s.writeFail(f)
	}
	return &WriteResult{ID: shownID, Msg: fmt.Sprintf("%s %s deleted", capitalize(e.Singular), shownID)}, nil
}
