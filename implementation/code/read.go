// generated from spec: aha-aql.spec.md sha256:3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd

package main

// read-statement, plan-fetch, join-records, convert-record,
// evaluate-condition and build-rows.

import (
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
)

// Rec is one record as convert-record returns it.
type Rec struct {
	E     *EntityDef
	Vals  map[string]any
	Spell map[string][]string
	Multi map[string][]string    // single values of a field with several values
	Users map[string][][3]string // email, name, id of the users of a users field
	API   map[string]any
	Order int
}

// ReadResult is the result of a read statement.
type ReadResult struct {
	Entity    string
	Scope     string
	Rows      []*Obj
	Count     int
	Total     *int
	Truncated bool
	Notes     []string
}

// fetched is one API record with what its route knows.
type fetched struct {
	rec     map[string]any
	product string // known product key
	parent  string // known parent id
}

type idInfo struct {
	found bool
	id    string
}

type fetchResult struct {
	recs      []fetched
	scope     string
	total     *int
	applied   map[Cond]bool
	countOnly bool
	idConj    map[Cond]*idInfo
	complete  bool // a fixed list that is complete (products, users)
	statuses  []statusRecord
	product   *Product
}

// fetchOpts is the input of plan-fetch.
type fetchOpts struct {
	rs      *ReadStmt
	side    int
	e       *EntityDef
	conjs   []Cond
	used    map[string]bool
	customs []*CustomField
	sideSt  bool
}

func (o *fetchOpts) eqConj(field string) (*Cmp, bool) {
	for _, c := range o.conjs {
		if m, ok := c.(*Cmp); ok && m.Opr == "=" && m.Op.Kind == opField && m.Op.Field.Side == o.side && m.Op.Field.Custom == nil &&
			m.Op.Field.Name == field && (m.Val.Kind == 't' || m.Val.Kind == 'n') {
			return m, true
		}
	}
	return nil, false
}

// fieldsParam is the MECHANISM of plan-fetch, step 8.
func (o *fetchOpts) fieldsParam() string {
	var out []string
	seen := map[string]bool{}
	for _, f := range o.e.Fields {
		if f.Source == "" || (f.Heavy && !o.used[f.Name]) {
			continue
		}
		top := strings.Split(f.Source, ".")[0]
		if !seen[top] {
			seen[top] = true
			out = append(out, top)
		}
	}
	if len(o.customs) > 0 {
		out = append(out, "custom_fields")
	}
	return strings.Join(out, ",")
}

// listMode controls step 8 of plan-fetch.
type listMode struct {
	countOnly bool
	early     int // 0: no early end
	hint      func() string
}

// readPaged is step 8 of plan-fetch for one list.
func (s *Session) readPaged(o *fetchOpts, route string, q string, mode listMode) ([]map[string]any, *int, bool, *AqlError) {
	var out []map[string]any
	for page := 1; ; page++ {
		p := url.Values{}
		p.Set("page", fmt.Sprint(page))
		p.Set("per_page", fmt.Sprint(pageSize))
		p.Set("fields", o.fieldsParam())
		if q != "" {
			p.Set("q", q)
		}
		lp, f := apiList(s.acct, route, p)
		if f != nil {
			if f.Kind == fNotFound {
				return nil, nil, false, &AqlError{Kind: "\x00notfound"}
			}
			return nil, nil, false, s.failErr(f)
		}
		if page == 1 && len(o.customs) > 0 && len(lp.Records) > 0 {
			has := false
			for _, r := range lp.Records {
				if _, ok := r["custom_fields"]; ok {
					has = true
				}
			}
			if !has {
				return nil, nil, false, aqlErr("api_error", fmt.Sprintf("Aha! returned this list of %s without custom fields. A record that is read by its id has them: add %s = '...' to WHERE.", o.e.Name, o.e.idField()))
			}
		}
		out = append(out, lp.Records...)
		if page == 1 && mode.countOnly {
			t := lp.TotalRecords
			return out, &t, true, nil
		}
		end := page >= lp.TotalPages || len(lp.Records) == 0
		if mode.early > 0 && len(out) >= mode.early && !end {
			t := lp.TotalRecords
			return out, &t, false, nil
		}
		if end {
			return out, nil, false, nil
		}
		if page == 1 && lp.TotalPages > maxPages {
			return nil, nil, false, aqlErr("scope", fmt.Sprintf("this would read %d records. %s", lp.TotalRecords, mode.hint()))
		}
		if page >= maxPages {
			return out, nil, false, nil
		}
	}
}

func (s *Session) narrowHint(o *fetchOpts, accountWide bool) func() string {
	return func() string {
		if accountWide {
			return fmt.Sprintf("Narrow it down, for example with product = '%s'", s.key())
		}
		usedInWhere := map[string]bool{}
		walkCond(o.rs.Where, func(c Cond) {
			if op, ok := condOperand(c); ok && op.Kind == opField && op.Field.Side == o.side {
				usedInWhere[op.Field.Name] = true
			}
		})
		for _, pf := range o.e.ParentFilters {
			if pf == "product" || usedInWhere[pf] {
				continue
			}
			kind := ""
			if fd := o.e.field(pf); fd != nil {
				kind = fd.RefKind
			}
			return fmt.Sprintf("Narrow it down, for example with %s = '%s'", pf, exampleID(kind, s.key()))
		}
		return "Use LIMIT without ORDER BY, GROUP BY and DISTINCT to read the first records, or COUNT(*) alone to count them."
	}
}

func walkCond(c Cond, fn func(Cond)) {
	if c == nil {
		return
	}
	fn(c)
	switch x := c.(type) {
	case *AllOf:
		for _, m := range x.M {
			walkCond(m, fn)
		}
	case *AnyOf:
		for _, m := range x.M {
			walkCond(m, fn)
		}
	case *NotC:
		walkCond(x.M, fn)
	}
}

func condOperand(c Cond) (Operand, bool) {
	switch x := c.(type) {
	case *Cmp:
		return x.Op, true
	case *NullT:
		return x.Op, true
	case *InL:
		return x.Op, true
	case *InQ:
		return x.Op, true
	}
	return Operand{}, false
}

// allApplied reports whether every conjunct is applied.
func allApplied(conjs []Cond, applied map[Cond]bool) bool {
	for _, c := range conjs {
		if !applied[c] {
			return false
		}
	}
	return true
}

// listModeFor gives steps 8 a and 8 b for a list whose route applied the
// conjuncts in applied.
func (s *Session) listModeFor(o *fetchOpts, applied map[Cond]bool, accountWide bool) listMode {
	m := listMode{hint: s.narrowHint(o, accountWide)}
	if o.sideSt {
		return m
	}
	rs := o.rs
	all := allApplied(o.conjs, applied)
	if all && len(rs.Items) == 1 && rs.Items[0].Kind == itAgg && rs.Items[0].Agg.Fn == "count" && rs.Items[0].Agg.Field == nil &&
		len(rs.GroupBy) == 0 && rs.Having == nil {
		m.countOnly = true
		return m
	}
	if all && len(rs.OrderBy) == 0 && len(rs.GroupBy) == 0 && !rs.Distinct && !rs.hasAgg() {
		if rs.Sub {
			if rs.Limit != nil {
				m.early = int(*rs.Limit)
				if m.early == 0 {
					m.early = 1
				}
			}
		} else {
			n := defaultLimit
			if rs.Limit != nil {
				n = int(*rs.Limit)
			}
			if n > maxLimit {
				n = maxLimit
			}
			if n == 0 {
				n = 1
			}
			m.early = n
		}
	}
	return m
}

// wrongKind is step 4 of plan-fetch.
func (s *Session) wrongKind(o *fetchOpts, field, value string) *AqlError {
	e := o.e
	k := refKind(value)
	up := strings.ToUpper(value)
	expected := e.Kind
	if field != "id" {
		if fd := e.field(field); fd != nil {
			expected = fd.RefKind
		}
	}
	if k != "" && field == "id" {
		for _, r := range e.ReadRoutes {
			if fd := e.field(r.Field); fd != nil && fd.RefKind == k {
				return aqlErr("wrong_kind", fmt.Sprintf("%s is the id of %s, not of %s. For the %s of that %s: SELECT * FROM %s WHERE %s = '%s'",
					quote(value), withArticle(k), withArticle(singularOf(e)), e.Name, k, e.Name, r.Field, up))
			}
		}
	}
	if k != "" {
		return aqlErr("wrong_kind", fmt.Sprintf("%s is the id of %s, not of %s. To read it: SELECT * FROM %s WHERE id = '%s'",
			quote(value), withArticle(k), withArticle(expected), entityOfKind(k).Name, up))
	}
	ps, f := s.productList()
	if f != nil {
		return s.failErr(f)
	}
	if p := findProduct(ps, value); p != nil && e.hasParentFilter("product") {
		return aqlErr("wrong_kind", fmt.Sprintf("%s is a product, not %s. Use: WHERE product = '%s'", quote(value), withArticle(expected), p.Key))
	}
	if field == "id" {
		if e.Name == "comments" {
			return aqlErr("wrong_kind", fmt.Sprintf("%s is not the id of a comment. To find the id: SELECT id, body FROM comments WHERE parent = '%s-23'", quote(value), s.key()))
		}
		return aqlErr("wrong_kind", fmt.Sprintf("%s is not an id. An id looks like '%s'. To search by name: SELECT * FROM %s WHERE name CONTAINS %s",
			quote(value), exampleID(e.Kind, s.key()), e.Name, quote(value)))
	}
	fe := entityOfKind(expected)
	if field == "release" || field == "initiative" || field == "epic" {
		if pc, ok := o.eqConj("product"); ok {
			if p := findProduct(ps, pc.Val.S); p != nil {
				recs, f := s.readList(buildRoute("/products/{product}/"+fe.Name, map[string]string{"product": p.ID}),
					url.Values{"fields": {"reference_num,name"}}, false, 0)
				if f != nil {
					return s.failErr(f)
				}
				return aqlErr("wrong_kind", fmt.Sprintf("%s = needs the id of the %s, not its name. The %s of %s: %s", field, field, fe.Name, p.Key, recordList(recs)))
			}
		}
	}
	return aqlErr("wrong_kind", fmt.Sprintf("%s = needs the id of the %s, for example '%s', not its name. To find the id: SELECT id, name FROM %s WHERE product = '%s'",
		field, field, exampleID(expected, s.key()), fe.Name, s.key()))
}

func recordList(recs []map[string]any) string {
	if len(recs) == 0 {
		return "none"
	}
	var out []string
	for _, r := range recs {
		id := textOf(r["reference_num"])
		if id == "" {
			id = digits(r["id"])
		}
		out = append(out, fmt.Sprintf("%s (%s)", id, textOf(r["name"])))
	}
	return joinLimited(out)
}

// readOne is step 3 of plan-fetch: one route for one value.
func (s *Session) readOne(o *fetchOpts, field, value string, mode *listMode, applied map[Cond]bool) ([]fetched, string, *int, bool, *idInfo, *AqlError) {
	e := o.e
	up := strings.ToUpper(value)
	switch field {
	case "id":
		ok := isNumericID(value)
		if e.Name != "comments" && refKind(value) == e.Kind && e.Kind != "" {
			ok = true
		}
		if !ok {
			return nil, "", nil, false, nil, s.wrongKind(o, "id", value)
		}
		idv := value
		if isRefNum(value) {
			idv = up
		}
		route := buildRoute(e.readRoute("id"), map[string]string{"id": idv})
		rec, f := apiRecord(s.acct, "GET", route, e.Singular, nil)
		if f != nil {
			if f.Kind == fNotFound {
				return nil, e.Singular + " " + up, nil, false, &idInfo{found: false}, nil
			}
			return nil, "", nil, false, nil, s.failErr(f)
		}
		rid := textOf(rec["reference_num"])
		if rid == "" {
			rid = digits(rec["id"])
		}
		return []fetched{{rec: rec}}, e.Singular + " " + rid, nil, false, &idInfo{found: true, id: rid}, nil
	case "product":
		p, err := s.resolveProduct(value, e, true)
		if err != nil {
			return nil, "", nil, false, nil, err
		}
		route := buildRoute(e.readRoute("product"), map[string]string{"product": p.ID})
		if e.Name == "comments" {
			route = buildRoute("/products/{product}/comments", map[string]string{"product": p.ID})
		}
		recs, total, co, err := s.readPagedMode(o, route, "", mode)
		if err != nil {
			if err.Kind == "\x00notfound" {
				return nil, "", nil, false, nil, s.msgK07("product", value)
			}
			return nil, "", nil, false, nil, err
		}
		return wrap(recs, p.Key, p.Key), "product " + p.Key, total, co, nil, nil
	case "parent":
		k := refKind(value)
		var route, scope string
		switch k {
		case "feature", "release", "epic", "idea", "initiative", "goal", "requirement":
			route = buildRoute("/"+entityOfKind(k).Name+"/{parent}/comments", map[string]string{"parent": up})
			scope = k + " " + up
		default:
			ps, f := s.productList()
			if f != nil {
				return nil, "", nil, false, nil, s.failErr(f)
			}
			p := findProduct(ps, value)
			if p == nil {
				return nil, "", nil, false, nil, aqlErr("wrong_kind", fmt.Sprintf("parent = needs the id of the commented record, for example '%s-23'. Got %s.", s.key(), quote(value)))
			}
			route = buildRoute("/products/{product}/comments", map[string]string{"product": p.ID})
			scope = "product " + p.Key
			up = p.Key
		}
		recs, total, co, err := s.readPagedMode(o, route, "", mode)
		if err != nil {
			if err.Kind == "\x00notfound" {
				return nil, "", nil, false, nil, s.msgK07(k, value)
			}
			return nil, "", nil, false, nil, err
		}
		return wrap(recs, "", up), scope, total, co, nil, nil
	}
	fd := e.field(field)
	if !(isNumericID(value) || (refKind(value) == fd.RefKind && fd.RefKind != "")) {
		return nil, "", nil, false, nil, s.wrongKind(o, field, value)
	}
	idv := value
	if isRefNum(value) {
		idv = up
	}
	route := buildRoute(e.readRoute(field), map[string]string{field: idv})
	recs, total, co, err := s.readPagedMode(o, route, "", mode)
	if err != nil {
		if err.Kind == "\x00notfound" {
			return nil, "", nil, false, nil, s.msgK07(fd.RefKind, value)
		}
		return nil, "", nil, false, nil, err
	}
	return wrap(recs, "", idv), field + " " + strings.ToUpper(value), total, co, nil, nil
}

func (s *Session) msgK07(kind, value string) *AqlError {
	ke := entityOfKind(kind)
	ex := ""
	if ke != nil {
		ex = s.example(ke)
	}
	return aqlErr("not_found", fmt.Sprintf("there is no %s with the id %s. To find it: %s", kind, quote(value), ex))
}

func (s *Session) readPagedMode(o *fetchOpts, route, q string, mode *listMode) ([]map[string]any, *int, bool, *AqlError) {
	m := listMode{hint: s.narrowHint(o, false)}
	if mode != nil {
		m = *mode
	}
	return s.readPaged(o, route, q, m)
}

func wrap(recs []map[string]any, product, parent string) []fetched {
	out := make([]fetched, 0, len(recs))
	for _, r := range recs {
		out = append(out, fetched{rec: r, product: product, parent: parent})
	}
	return out
}

// planFetch is plan-fetch.
func (s *Session) planFetch(o *fetchOpts) (*fetchResult, *AqlError) {
	e := o.e
	res := &fetchResult{applied: map[Cond]bool{}, idConj: map[Cond]*idInfo{}}
	// Step 1: fixed sources.
	switch e.Fixed {
	case "me":
		rec, err := s.currentUser()
		if err != nil {
			return nil, err
		}
		res.recs, res.scope, res.complete = []fetched{{rec: rec}}, "current user", true
		return res, nil
	case "products":
		extra := map[string]bool{}
		if o.used["description"] {
			extra["description"] = true
		}
		if len(o.customs) > 0 {
			extra["custom_fields"] = true
		}
		ps, f := s.productListWith(extra)
		if f != nil {
			return nil, s.failErr(f)
		}
		if len(o.customs) > 0 && len(ps) > 0 {
			has := false
			for _, p := range ps {
				if _, ok := p.Rec["custom_fields"]; ok {
					has = true
				}
			}
			if !has {
				return nil, aqlErr("api_error", "Aha! returned this list of products without custom fields. A record that is read by its id has them: add key = '...' to WHERE.")
			}
		}
		for _, p := range ps {
			res.recs = append(res.recs, fetched{rec: p.Rec, product: p.Key})
		}
		res.scope, res.complete = "all products", true
		return res, nil
	case "users":
		mode := s.listModeFor(o, res.applied, false)
		recs, total, co, err := s.readPaged(o, "/users", "", mode)
		if err != nil {
			return nil, err
		}
		res.recs, res.scope, res.total, res.countOnly, res.complete = wrap(recs, "", ""), "all users", total, co, total == nil
		return res, nil
	case "statuses":
		pc, ok := o.eqConj("product")
		if !ok {
			return nil, s.msgC01(e)
		}
		p, err := s.resolveProduct(pc.Val.S, e, true)
		if err != nil {
			return nil, err
		}
		sts, f := s.statusesOf(p)
		if f != nil {
			return nil, s.failErr(f)
		}
		res.statuses, res.product = sts, p
		for _, st := range sts {
			res.recs = append(res.recs, fetched{rec: map[string]any{"name": st.Name, "entity": st.Entity, "position": st.Position,
				"complete": st.Complete, "\x00member": st.Member}, product: p.Key})
		}
		res.applied[pc] = true
		res.scope = "product " + p.Key
		return res, nil
	}
	// Step 1 e: MATCH.
	for _, c := range o.conjs {
		if m, ok := c.(*Cmp); ok && m.Opr == "match" && m.Op.Field.Side == o.side {
			res.applied[m] = true
			mode := s.listModeFor(o, res.applied, true)
			recs, total, co, err := s.readPaged(o, e.AccountList, m.Val.S, mode)
			if err != nil {
				return nil, s.notFoundAsFail(err, e.AccountList)
			}
			res.recs, res.scope, res.total, res.countOnly = wrap(recs, "", ""), "all products", total, co
			return res, nil
		}
	}
	// Step 2: route by an id or a parent.
	for _, r := range e.ReadRoutes {
		if r.Field == "product" {
			continue
		}
		m, ok := o.eqConj(r.Field)
		if !ok {
			continue
		}
		res.applied[m] = true
		mode := s.listModeFor(o, res.applied, false)
		recs, scope, total, co, info, err := s.readOne(o, r.Field, m.Val.S, &mode, res.applied)
		if err != nil {
			return nil, err
		}
		if info != nil {
			res.idConj[m] = info
		}
		res.recs, res.scope, res.total, res.countOnly = recs, scope, total, co
		return res, nil
	}
	// Step 5: route by a list of values.
	for _, c := range o.conjs {
		in, ok := c.(*InL)
		if !ok || in.Op.Kind != opField || in.Op.Field.Side != o.side || in.Op.Field.Custom != nil || len(in.Vals) > maxInValues {
			continue
		}
		field := in.Op.Field.Name
		if e.readRoute(field) == "" && !(e.Name == "comments" && field == "parent") {
			if !(field == "parent" && e.Name == "comments") {
				continue
			}
		}
		nullish := false
		for _, v := range in.Vals {
			if v.isNullish() || v.Kind == 'b' {
				nullish = true
			}
		}
		if nullish || len(in.Vals) == 0 {
			continue
		}
		// a. check every value first
		var values []string
		var prods []*Product
		for _, v := range in.Vals {
			val := v.S
			switch field {
			case "product":
				p, err := s.resolveProduct(val, e, true)
				if err != nil {
					return nil, err
				}
				dup := false
				for _, q := range prods {
					if q == p {
						dup = true
					}
				}
				if !dup {
					prods = append(prods, p)
					values = append(values, val)
				}
				continue
			case "id":
				if !(isNumericID(val) || (e.Name != "comments" && refKind(val) == e.Kind)) {
					return nil, s.wrongKind(o, "id", val)
				}
			case "parent":
				k := refKind(val)
				switch k {
				case "feature", "release", "epic", "idea", "initiative", "goal", "requirement":
				default:
					ps, f := s.productList()
					if f != nil {
						return nil, s.failErr(f)
					}
					if findProduct(ps, val) == nil {
						return nil, aqlErr("wrong_kind", fmt.Sprintf("parent = needs the id of the commented record, for example '%s-23'. Got %s.", s.key(), quote(val)))
					}
				}
			default:
				fd := e.field(field)
				if !(isNumericID(val) || (fd.RefKind != "" && refKind(val) == fd.RefKind)) {
					return nil, s.wrongKind(o, field, val)
				}
			}
			dup := false
			for _, p := range values {
				if strings.EqualFold(p, val) {
					dup = true
				}
			}
			if !dup {
				values = append(values, val)
			}
		}
		res.applied[in] = true
		var scopes []string
		seenRec := map[string]bool{}
		for _, val := range values {
			mode := listMode{hint: s.narrowHint(o, false)}
			recs, scope, _, _, _, err := s.readOne(o, field, val, &mode, res.applied)
			if err != nil {
				return nil, err
			}
			dupScope := false
			for _, sc := range scopes {
				if sc == scope {
					dupScope = true
				}
			}
			if !dupScope {
				scopes = append(scopes, scope)
			}
			for _, r := range recs {
				k := digits(r.rec["id"]) + "|" + textOf(r.rec["reference_num"])
				if seenRec[k] {
					continue
				}
				seenRec[k] = true
				res.recs = append(res.recs, r)
			}
		}
		res.scope = strings.Join(scopes, ", ")
		return res, nil
	}
	// Step 6: route by product.
	if e.readRoute("product") != "" {
		if m, ok := o.eqConj("product"); ok {
			res.applied[m] = true
			mode := s.listModeFor(o, res.applied, false)
			recs, scope, total, co, _, err := s.readOne(o, "product", m.Val.S, &mode, res.applied)
			if err != nil {
				return nil, err
			}
			res.recs, res.scope, res.total, res.countOnly = recs, scope, total, co
			return res, nil
		}
	}
	// Step 7: account-wide list.
	if e.AccountList == "" {
		return nil, s.msgC01(e)
	}
	q := ""
	if e.NameSearch {
		for _, c := range o.conjs {
			if m, ok := c.(*Cmp); ok && m.Op.Kind == opField && m.Op.Field.Side == o.side && m.Op.Field.Name == "name" && m.Op.Field.Custom == nil &&
				(m.Opr == "=" || m.Opr == "contains") && m.Val.Kind == 't' && m.Val.S != "" {
				q = m.Val.S
				break
			}
		}
	}
	mode := s.listModeFor(o, res.applied, true)
	recs, total, co, err := s.readPaged(o, e.AccountList, q, mode)
	if err != nil {
		return nil, s.notFoundAsFail(err, e.AccountList)
	}
	res.recs, res.scope, res.total, res.countOnly = wrap(recs, "", ""), "all products", total, co
	return res, nil
}

func (s *Session) notFoundAsFail(err *AqlError, route string) *AqlError {
	if err.Kind == "\x00notfound" {
		return aqlErr("api_error", fmt.Sprintf("aha: API error (status 404) on GET %s: (no text)", route))
	}
	return err
}

func (s *Session) msgC01(e *EntityDef) *AqlError {
	if e.Name == "comments" {
		return aqlErr("scope", "comments are listed per record: add parent = '...' to WHERE. Example: "+s.example(e))
	}
	var parents []string
	if e.Name == "statuses" {
		parents = []string{"product"}
	}
	for _, r := range e.ReadRoutes {
		if r.Field != "id" {
			parents = append(parents, r.Field)
		}
	}
	var conds []string
	for _, p := range parents {
		conds = append(conds, p+" = '...'")
	}
	return aqlErr("scope", fmt.Sprintf("%s are listed per %s: add %s to WHERE. Example: %s", e.Name, strings.Join(parents, " or "), strings.Join(conds, " or "), s.example(e)))
}

// ---------------------------------------------------------------------
// convert-record

func (s *Session) convert(e *EntityDef, api map[string]any, knownProduct, knownParent string, customs []*CustomField, used map[string]bool) *Rec {
	r := &Rec{E: e, Vals: map[string]any{}, Spell: map[string][]string{}, Multi: map[string][]string{}, Users: map[string][][3]string{}, API: api}
	for _, f := range e.Fields {
		var v any
		if e.Name == "statuses" {
			v = api[f.Name]
		} else {
			v = path(api, f.Source)
		}
		switch f.Type {
		case tText:
			if m, ok := v.(map[string]any); ok {
				v = m["body"]
			}
			if str, ok := v.(string); ok {
				t := htmlToText(str)
				if t == "" {
					v = nil
				} else {
					v = t
				}
			} else if v != nil {
				v = textOf(v)
			}
		case tDate:
			if str, ok := v.(string); ok {
				if str == "" {
					v = nil
				} else {
					v = first10(str)
				}
			} else {
				v = nil
			}
		case tBoolean:
			b, ok := v.(bool)
			if ok {
				v = b
			} else if f.FalseDefault {
				v = false
			} else {
				v = nil
			}
		case tNumber:
			if n, ok := toNumber(v); ok {
				v = n
			} else {
				v = nil
			}
		case tKey:
			switch {
			case e.Name == "statuses":
				v = knownProduct
			case e.Name == "products" && f.Name == "key":
				v = textOf(v)
			case f.Name == "product" && knownProduct != "":
				v = knownProduct
			default:
				id := digits(v)
				v = nil
				if id != "" && (used == nil || used[f.Name]) {
					if p := s.productByID(id); p != nil {
						v = p.Key
					}
				}
			}
		default:
			if jn := digits(v); jn != "" {
				v = jn
			} else if v != nil {
				if _, isStr := v.(string); !isStr {
					v = textOf(v)
				}
			}
			if str, ok := v.(string); ok && str == "" {
				v = nil
			}
		}
		r.Vals[f.Name] = v
	}
	// Step 3: notes of the catalog.
	switch e.Name {
	case "features":
		var tags []string
		if l, ok := api["tags"].([]any); ok {
			for _, t := range l {
				if s := textOf(t); s != "" {
					tags = append(tags, s)
				}
			}
		}
		if len(tags) == 0 {
			r.Vals["tags"] = nil
		} else {
			r.Vals["tags"] = strings.Join(tags, ", ")
			r.Multi["tags"] = tags
		}
	case "requirements":
		if r.Vals["feature"] == nil && knownParent != "" {
			r.Vals["feature"] = knownParent
		}
	case "comments":
		if u, ok := r.Vals["parent"].(string); ok && u != "" {
			parts := strings.Split(strings.TrimRight(u, "/"), "/")
			r.Vals["parent"] = parts[len(parts)-1]
		} else if knownParent != "" {
			r.Vals["parent"] = knownParent
		}
	}
	// Step 4: custom fields.
	entries, _ := api["custom_fields"].([]any)
	for _, cf := range customs {
		r.Vals[cf.Name] = nil
		for _, en := range entries {
			m, ok := en.(map[string]any)
			if !ok || textOf(m["key"]) != cf.Key {
				continue
			}
			s.customValue(r, cf, m)
			break
		}
	}
	// Step 5: other spellings.
	add := func(f string, vals ...any) {
		for _, v := range vals {
			if t := digits(v); t != "" {
				r.Spell[f] = append(r.Spell[f], t)
			} else if str, ok := v.(string); ok && str != "" {
				r.Spell[f] = append(r.Spell[f], str)
			}
		}
	}
	if e.Name == "products" {
		add("key", api["id"])
	} else if e.field("id") != nil {
		add("id", api["id"])
	}
	if e.field("product") != nil && e.Name != "statuses" {
		add("product", api["product_id"])
	}
	if e.field("assigned_to") != nil {
		add("assigned_to", path(api, "assigned_to_user.name"), path(api, "assigned_to_user.id"))
	}
	for _, f := range e.Fields {
		if f.Type == tReference {
			obj := strings.Split(f.Source, ".")[0]
			if strings.Contains(f.Source, ".") {
				add(f.Name, path(api, obj+".id"), path(api, obj+".name"))
			}
		}
	}
	switch e.Name {
	case "comments":
		add("user", path(api, "user.email"), path(api, "user.id"))
		add("parent", path(api, "commentable.id"))
	case "statuses":
		if ent := entityByName(textOf(api["entity"])); ent != nil {
			add("entity", ent.Singular)
		}
		add("entity", api["\x00member"])
	}
	for _, t := range r.Multi["tags"] {
		add("tags", t)
	}
	return r
}

// customValue converts the value of a custom field entry.
func (s *Session) customValue(r *Rec, cf *CustomField, m map[string]any) {
	v := m["value"]
	if v == nil {
		return
	}
	if str, ok := v.(string); ok && str == "" {
		return
	}
	if l, ok := v.([]any); ok && len(l) == 0 {
		return
	}
	switch cf.Kind.Kind {
	case "text", "url", "choice", "fixed_choice":
		if str, ok := v.(string); ok {
			r.Vals[cf.Name] = str
			return
		}
	case "note":
		if str, ok := v.(string); ok {
			if t := htmlToText(str); t != "" {
				r.Vals[cf.Name] = t
			}
			return
		}
	case "number", "scorecard":
		if n, ok := toNumber(v); ok {
			r.Vals[cf.Name] = n
			return
		}
	case "date":
		if str, ok := v.(string); ok {
			r.Vals[cf.Name] = first10(str)
			return
		}
	case "tags", "fixed_tags":
		if l, ok := v.([]any); ok {
			var parts []string
			for _, x := range l {
				parts = append(parts, textOf(x))
			}
			r.Vals[cf.Name] = strings.Join(parts, ", ")
			r.Multi[cf.Name] = parts
			r.Spell[cf.Name] = append(r.Spell[cf.Name], parts...)
			return
		}
	case "users":
		if l, ok := v.([]any); ok {
			var emails, nms, ids []string
			full, _ := m["full_value"].([]any)
			ev, hasEmail := m["email_value"].([]any)
			for i, x := range l {
				id := digits(x)
				if id == "" {
					id = textOf(x)
				}
				var email, name string
				if hasEmail && i < len(ev) {
					email = textOf(ev[i])
				}
				for _, fu := range full {
					fm, _ := fu.(map[string]any)
					if fm != nil && digits(fm["id"]) == id {
						name = textOf(fm["name"])
						if email == "" {
							email = textOf(fm["email"])
						}
					}
				}
				if email == "" && !hasEmail && full == nil {
					email = id
				}
				emails = append(emails, email)
				nms = append(nms, name)
				ids = append(ids, id)
				r.Users[cf.Name] = append(r.Users[cf.Name], [3]string{email, name, id})
			}
			r.Vals[cf.Name] = strings.Join(emails, ", ")
			r.Spell[cf.Name] = append(r.Spell[cf.Name], strings.Join(nms, ", "), strings.Join(ids, ", "))
			for _, u := range r.Users[cf.Name] {
				r.Spell[cf.Name] = append(r.Spell[cf.Name], u[0], u[1], u[2])
			}
			r.Multi[cf.Name] = emails
			return
		}
	}
	if str, ok := v.(string); ok {
		r.Vals[cf.Name] = str
	} else {
		r.Vals[cf.Name] = jsonText(v)
	}
}

// ---------------------------------------------------------------------
// evaluate-condition

// recSet is a record, or with a join a pair of records.
type recSet []*Rec

type evaluator struct {
	s       *Session
	rs      *ReadStmt
	applied map[Cond]bool
}

func (ev *evaluator) ftype(f RField) FieldType { return fieldTypeOf(ev.rs, f) }

func (ev *evaluator) eval(c Cond, rec recSet) bool {
	if ev.applied[c] {
		return true
	}
	switch x := c.(type) {
	case *AllOf:
		for _, m := range x.M {
			if !ev.eval(m, rec) {
				return false
			}
		}
		return true
	case *AnyOf:
		for _, m := range x.M {
			if ev.eval(m, rec) {
				return true
			}
		}
		return false
	case *NotC:
		return !ev.eval(x.M, rec)
	case *NullT:
		v := rec[x.Op.Field.Side].Vals[x.Op.Field.Name]
		return isEmptyValue(v) == !x.Neg
	case *InL:
		r := rec[x.Op.Field.Side]
		for _, v := range x.Vals {
			if v.isNullish() {
				if isEmptyValue(r.Vals[x.Op.Field.Name]) {
					return true
				}
				continue
			}
			if ev.compare(r, x.Op.Field, "=", v, x.Unchecked) {
				return true
			}
		}
		return false
	case *Cmp:
		if x.Opr == "match" {
			return true
		}
		return ev.compare(rec[x.Op.Field.Side], x.Op.Field, x.Opr, x.Val, false)
	}
	return true
}

func isMe(s string) bool {
	l := strings.ToLower(strings.TrimSpace(s))
	return l == "me" || l == "myself" || l == "current_user"
}

// replaceValue is step 4 of evaluate-condition.
func (ev *evaluator) replaceValue(e *EntityDef, f RField, t FieldType, v SVal) SVal {
	if v.Kind != 't' {
		return v
	}
	switch {
	case t == tUser && isMe(v.S) && ev.s.me != nil:
		fd := e.field(f.Name)
		if f.Custom == nil && fd != nil && fd.ReadAsName {
			return SVal{Kind: 't', S: textOf(ev.s.me["name"])}
		}
		return SVal{Kind: 't', S: textOf(ev.s.me["email"])}
	case t == tKey && ev.s.productsRead:
		if p := findProduct(ev.s.products, v.S); p != nil {
			return SVal{Kind: 't', S: p.Key}
		}
	case e.Name == "statuses" && f.Name == "entity":
		if en := lookupEntity(v.S); en != nil {
			return SVal{Kind: 't', S: en.Name}
		}
	}
	return v
}

func truth(v any) (bool, bool) {
	switch x := v.(type) {
	case bool:
		return x, true
	case float64:
		if x == 1 {
			return true, true
		}
		if x == 0 {
			return false, true
		}
	case string:
		switch strings.ToLower(strings.TrimSpace(x)) {
		case "true", "1":
			return true, true
		case "false", "0":
			return false, true
		}
	}
	return false, false
}

func svalAny(v SVal) any {
	switch v.Kind {
	case 'b':
		return v.B
	case 'n':
		if n, ok := toNumber(v.S); ok {
			return n
		}
		return v.S
	case '0':
		return nil
	}
	return v.S
}

// scalarEq compares a value of a field with a value of the statement.
func scalarEq(fv any, t FieldType, v SVal, spell []string) bool {
	if isEmptyValue(fv) {
		return false
	}
	if t == tBoolean || v.Kind == 'b' {
		a, ok1 := truth(fv)
		b, ok2 := truth(svalAny(v))
		if ok1 && ok2 {
			return a == b
		}
		if t == tBoolean {
			return false
		}
	}
	switch t {
	case tNumber:
		a, ok1 := toNumber(fv)
		b, ok2 := toNumber(v.S)
		if ok1 && ok2 {
			return a == b
		}
		return false
	case tDate:
		return first10(textOf(fv)) == first10(v.S)
	case tDatetime:
		fs := textOf(fv)
		if isCalendarDay(v.S) {
			return dayUTC(fs) == v.S
		}
		a, ok1 := parseTimestamp(fs)
		b, ok2 := parseTimestamp(v.S)
		if ok1 && ok2 {
			return a.Equal(b)
		}
	}
	vt := cform(v.text())
	if cform(textOf(fv)) == vt {
		return true
	}
	for _, sp := range spell {
		if cform(sp) == vt {
			return true
		}
	}
	return false
}

// scalarOrder gives the order of a field value and a value of the statement
// (step 9), and false when they cannot be compared.
func scalarOrder(fv any, t FieldType, v SVal) (int, bool) {
	if isEmptyValue(fv) {
		return 0, false
	}
	switch t {
	case tNumber:
		a, ok1 := toNumber(fv)
		b, ok2 := toNumber(v.S)
		if !ok1 || !ok2 {
			return 0, false
		}
		switch {
		case a < b:
			return -1, true
		case a > b:
			return 1, true
		}
		return 0, true
	case tDate:
		return strings.Compare(first10(textOf(fv)), first10(v.S)), true
	case tDatetime:
		fs := textOf(fv)
		if ft, ok := parseTimestamp(fs); ok {
			if isCalendarDay(v.S) {
				return strings.Compare(ft.UTC().Format("2006-01-02"), v.S), true
			}
			if vt, ok := parseTimestamp(v.S); ok {
				switch {
				case ft.Before(vt):
					return -1, true
				case ft.After(vt):
					return 1, true
				}
				return 0, true
			}
		}
		return strings.Compare(fs, v.S), true
	}
	return naturalCompare(textOf(fv), v.text()), true
}

var likeCache = map[string]*regexp.Regexp{}

func likeMatch(text, pattern string) bool {
	re, ok := likeCache[pattern]
	if !ok {
		var b strings.Builder
		b.WriteString("(?s)^")
		for _, r := range pattern {
			switch r {
			case '%':
				b.WriteString(".*")
			case '_':
				b.WriteString(".")
			default:
				b.WriteString(regexp.QuoteMeta(string(r)))
			}
		}
		b.WriteString("$")
		re = regexp.MustCompile(b.String())
		likeCache[pattern] = re
	}
	return re.MatchString(text)
}

func (ev *evaluator) compare(r *Rec, f RField, opr string, v SVal, unchecked bool) bool {
	t := ev.ftype(f)
	if unchecked && !valueFits(t, v) {
		return opr == "!="
	}
	v = ev.replaceValue(r.E, f, t, v)
	fv := r.Vals[f.Name]
	spell := r.Spell[f.Name]
	multi, isMulti := r.Multi[f.Name]
	isUsers := f.Custom != nil && f.Custom.Kind.Kind == "users"
	switch opr {
	case "=", "!=":
		eq := false
		if isMulti || r.Users[f.Name] != nil || (f.Custom != nil && f.Custom.Kind.MultiText) || (f.Custom == nil && f.Name == "tags" && r.E.Name == "features") {
			eq = ev.multiEq(r, f, fv, multi, spell, v, isUsers, t)
		} else {
			eq = scalarEq(fv, t, v, spell)
		}
		if opr == "=" {
			return eq
		}
		return !eq
	case "contains":
		if isEmptyValue(fv) {
			return false
		}
		needle := cform(v.text())
		if strings.Contains(cform(textOf(fv)), needle) {
			return true
		}
		for _, sp := range spell {
			if strings.Contains(cform(sp), needle) {
				return true
			}
		}
		return false
	case "like":
		if isEmptyValue(fv) {
			return false
		}
		return likeMatch(cform(textOf(fv)), cform(v.text()))
	case "<", "<=", ">", ">=":
		c, ok := scalarOrder(fv, t, v)
		if !ok {
			return false
		}
		switch opr {
		case "<":
			return c < 0
		case "<=":
			return c <= 0
		case ">":
			return c > 0
		}
		return c >= 0
	}
	return false
}

// multiEq is step 11 of evaluate-condition.
func (ev *evaluator) multiEq(r *Rec, f RField, fv any, multi, spell []string, v SVal, isUsers bool, t FieldType) bool {
	if isEmptyValue(fv) {
		return false
	}
	matchOne := func(part string) bool {
		if isUsers && isMe(part) && ev.s.me != nil {
			part = textOf(ev.s.me["email"])
		}
		p := cform(part)
		if isUsers {
			for _, u := range r.Users[f.Name] {
				if cform(u[0]) == p || cform(u[1]) == p || cform(u[2]) == p {
					return true
				}
			}
			return false
		}
		for _, m := range multi {
			if cform(m) == p {
				return true
			}
		}
		return false
	}
	whole := v.text()
	if matchOne(whole) || cform(textOf(fv)) == cform(whole) {
		return true
	}
	if strings.Contains(whole, ",") {
		parts := splitCommas(whole)
		if len(parts) == 0 {
			return false
		}
		for _, p := range parts {
			if !matchOne(p) {
				return false
			}
		}
		return true
	}
	return false
}

// ---------------------------------------------------------------------
// read-statement

type usedSets struct {
	fields  [2]map[string]bool
	customs [2][]*CustomField
}

func (u *usedSets) add(f RField) {
	if u.fields[f.Side] == nil {
		u.fields[f.Side] = map[string]bool{}
	}
	if u.fields[f.Side][f.Name] {
		return
	}
	u.fields[f.Side][f.Name] = true
	if f.Custom != nil {
		u.customs[f.Side] = append(u.customs[f.Side], f.Custom)
	}
}

func collectUsed(rs *ReadStmt) *usedSets {
	u := &usedSets{}
	u.fields[0], u.fields[1] = map[string]bool{}, map[string]bool{}
	for _, it := range rs.Items {
		switch it.Kind {
		case itField:
			u.add(it.Field)
		case itAgg:
			if it.Agg.Field != nil {
				u.add(*it.Agg.Field)
			}
		}
	}
	addOp := func(op Operand) {
		switch op.Kind {
		case opField:
			u.add(op.Field)
		case opAgg:
			if op.Agg.Field != nil {
				u.add(*op.Agg.Field)
			}
		}
	}
	walkCond(rs.Where, func(c Cond) {
		if op, ok := condOperand(c); ok {
			addOp(op)
		}
	})
	for _, g := range rs.GroupBy {
		u.add(g)
	}
	walkCond(rs.Having, func(c Cond) {
		if op, ok := condOperand(c); ok {
			addOp(op)
		}
	})
	for _, k := range rs.OrderBy {
		addOp(k.Op)
	}
	if rs.Join != nil {
		u.add(rs.Join.Ref)
		u.add(rs.Join.ID)
	}
	return u
}

// runSubqueries is step 1 of read-statement.
func (s *Session) runSubqueries(c Cond) (Cond, *AqlError) {
	switch x := c.(type) {
	case *AllOf:
		out := &AllOf{}
		for _, m := range x.M {
			r, err := s.runSubqueries(m)
			if err != nil {
				return nil, err
			}
			out.M = append(out.M, r)
		}
		return out, nil
	case *AnyOf:
		out := &AnyOf{}
		for _, m := range x.M {
			r, err := s.runSubqueries(m)
			if err != nil {
				return nil, err
			}
			out.M = append(out.M, r)
		}
		return out, nil
	case *NotC:
		r, err := s.runSubqueries(x.M)
		if err != nil {
			return nil, err
		}
		return &NotC{M: r}, nil
	case *InQ:
		res, err := s.readStatement(x.Query)
		if err != nil {
			return nil, aqlErr(err.Kind, "in the subquery: "+err.Msg)
		}
		out := &InL{Op: x.Op, Unchecked: true}
		seen := map[string]bool{}
		for _, row := range res.Rows {
			if len(row.Keys()) == 0 {
				continue
			}
			v := row.Get(row.Keys()[0])
			if isEmptyValue(v) {
				continue
			}
			var sv SVal
			switch y := v.(type) {
			case float64:
				sv = SVal{Kind: 'n', S: formatNumber(y)}
			case bool:
				sv = SVal{Kind: 'b', B: y}
			default:
				sv = SVal{Kind: 't', S: textOf(v)}
			}
			k := cform(sv.text())
			if seen[k] {
				continue
			}
			seen[k] = true
			out.Vals = append(out.Vals, sv)
		}
		return out, nil
	}
	return c, nil
}

// lookups is step 9 of plan-fetch: the current user and the product list.
func (s *Session) lookups(rs *ReadStmt, applied map[Cond]bool) *AqlError {
	needMe, needProducts := false, false
	check := func(c Cond) {
		var op Operand
		var vals []SVal
		switch x := c.(type) {
		case *Cmp:
			op, vals = x.Op, []SVal{x.Val}
		case *InL:
			op, vals = x.Op, x.Vals
		default:
			return
		}
		if op.Kind != opField {
			return
		}
		t := fieldTypeOf(rs, op.Field)
		for _, v := range vals {
			if v.Kind != 't' {
				continue
			}
			if t == tUser {
				if isMe(v.S) {
					needMe = true
				}
				if op.Field.Custom != nil {
					for _, p := range splitCommas(v.S) {
						if isMe(p) {
							needMe = true
						}
					}
				}
			}
			if t == tKey && !applied[c] {
				needProducts = true
			}
		}
	}
	walkCond(rs.Where, check)
	walkCond(rs.Having, check)
	if needMe {
		if _, err := s.currentUser(); err != nil {
			return err
		}
	}
	if needProducts {
		if _, f := s.productList(); f != nil {
			return s.failErr(f)
		}
	}
	return nil
}

// expandStar is step 2 of read-statement.
func (s *Session) expandStar(rs *ReadStmt, idConj bool) []string {
	var notes []string
	var items []Item
	noted := [2]bool{}
	fieldsOf := func(side int, all bool) []Item {
		e := rs.entityOf(side)
		var names []string
		if all {
			for _, f := range e.Fields {
				names = append(names, f.Name)
			}
		} else {
			names = e.DefaultFields
		}
		var out []Item
		for _, n := range names {
			label := n
			if rs.Join != nil {
				label = rs.qualOf(side) + "." + n
			}
			out = append(out, Item{Kind: itField, Field: RField{Name: n, Side: side}, Label: label})
		}
		if !all && !noted[side] {
			noted[side] = true
			var others []string
			def := map[string]bool{}
			for _, d := range e.DefaultFields {
				def[d] = true
			}
			for _, f := range e.Fields {
				if !def[f.Name] {
					others = append(others, f.Name)
				}
			}
			notes = append(notes, fmt.Sprintf("* shows %s. Other fields of %s: %s.", strings.Join(e.DefaultFields, ", "), e.Name, strings.Join(others, ", ")))
		}
		return out
	}
	for _, it := range rs.Items {
		switch it.Kind {
		case itStar:
			if rs.Join == nil {
				items = append(items, fieldsOf(0, idConj)...)
			} else {
				items = append(items, fieldsOf(0, false)...)
				items = append(items, fieldsOf(1, false)...)
			}
		case itSideStar:
			items = append(items, fieldsOf(it.Side, false)...)
		default:
			items = append(items, it)
		}
	}
	var out []Item
	for _, it := range items {
		dup := false
		for _, p := range out {
			if p.Kind == itField && it.Kind == itField && p.Label == it.Label && p.Field.same(it.Field) {
				dup = true
			}
		}
		if !dup {
			out = append(out, it)
		}
	}
	rs.Items = out
	// the order of the notes: the first side first
	sort.SliceStable(notes, func(i, j int) bool { return false })
	return notes
}

func (rs *ReadStmt) idConjunct() bool {
	if rs.Join != nil {
		return false
	}
	idf := rs.Entity.idField()
	if idf == "" {
		return false
	}
	for _, c := range conjuncts(rs.Where) {
		if m, ok := c.(*Cmp); ok && m.Opr == "=" && m.Op.Kind == opField && m.Op.Field.Name == idf && m.Op.Field.Custom == nil {
			return true
		}
	}
	return false
}

// readStatement is read-statement.
func (s *Session) readStatement(rs *ReadStmt) (*ReadResult, *AqlError) {
	// Step 1: subqueries.
	if rs.Where != nil {
		w, err := s.runSubqueries(rs.Where)
		if err != nil {
			return nil, err
		}
		rs.Where = w
	}
	if rs.Having != nil {
		h, err := s.runSubqueries(rs.Having)
		if err != nil {
			return nil, err
		}
		rs.Having = h
	}
	// Step 2: Star.
	hasStar := false
	for _, it := range rs.Items {
		if it.Kind == itStar || it.Kind == itSideStar {
			hasStar = true
		}
	}
	idConj := rs.idConjunct()
	var notes []string
	if hasStar {
		notes = s.expandStar(rs, idConj)
	}
	// Step 3: used fields.
	used := collectUsed(rs)
	res := &ReadResult{Entity: rs.Entity.Name}
	var kept []recSet
	var fr *fetchResult
	var applied map[Cond]bool
	var allRead []*Rec
	if rs.Join == nil {
		o := &fetchOpts{rs: rs, side: 0, e: rs.Entity, conjs: conjuncts(rs.Where), used: used.fields[0], customs: used.customs[0]}
		var err *AqlError
		fr, err = s.planFetch(o)
		if err != nil {
			return nil, err
		}
		applied = fr.applied
		if err := s.lookups(rs, applied); err != nil {
			return nil, err
		}
		ev := &evaluator{s: s, rs: rs, applied: applied}
		for i, f := range fr.recs {
			r := s.convert(rs.Entity, f.rec, f.product, f.parent, used.customs[0], used.fields[0])
			r.Order = i
			allRead = append(allRead, r)
			if rs.Where == nil || ev.eval(rs.Where, recSet{r}) {
				kept = append(kept, recSet{r})
			}
		}
		res.Scope = fr.scope
	} else {
		res.Entity = rs.Entity.Name + ", " + rs.Join.Entity.Name
		pairs, scope, ap, err := s.joinRecords(rs, used)
		if err != nil {
			return nil, err
		}
		kept, res.Scope, applied = pairs, scope, ap
	}
	// Step 8: build-rows.
	var starCustom []*CustomField
	var starRec *Rec
	if hasStar && idConj && !rs.grouped() && len(kept) == 1 {
		cfs, err := s.customFields(rs.Entity)
		if err != nil {
			return nil, err
		}
		labels := map[string]bool{}
		for _, it := range rs.Items {
			labels[it.Label] = true
		}
		for _, cf := range cfs {
			if used.fields[0][cf.Name] || labels[cf.Name] {
				continue
			}
			starCustom = append(starCustom, cf)
		}
		if len(starCustom) > 0 {
			api := kept[0][0].API
			if rs.Entity.Name == "products" {
				id := digits(api["id"])
				rec, f := apiRecord(s.acct, "GET", buildRoute("/products/{product}", map[string]string{"product": id}), "product", nil)
				if f != nil {
					if f.Kind != fNotFound {
						return nil, s.failErr(f)
					}
					api = map[string]any{}
				} else {
					api = rec
				}
			}
			starRec = s.convert(rs.Entity, api, "", "", starCustom, map[string]bool{})
		}
	}
	var listTotal *int
	countOnly := false
	if fr != nil {
		listTotal, countOnly = fr.total, fr.countOnly
	}
	s.buildRows(rs, kept, starCustom, starRec, listTotal, countOnly, res, applied)
	if res.Truncated {
		notes = append(notes, fmt.Sprintf("Showing %d of %d records. Narrow the result with WHERE, raise LIMIT (up to %d), or count with COUNT(*).", res.Count, *res.Total, maxLimit))
	}
	// Step 10: notes for an empty result.
	if rs.Join == nil && len(kept) == 0 && !rs.grouped() {
		notes = append(notes, s.emptyNotes(rs, fr, allRead)...)
	}
	res.Notes = notes
	return res, nil
}

// emptyNotes is step 10 of read-statement.
func (s *Session) emptyNotes(rs *ReadStmt, fr *fetchResult, allRead []*Rec) []string {
	var out []string
	e := rs.Entity
	idf := e.idField()
	for _, c := range conjuncts(rs.Where) {
		if len(out) >= 2 {
			break
		}
		m, ok := c.(*Cmp)
		if !ok || m.Val.Kind != 't' || m.Op.Kind != opField || m.Op.Field.Custom != nil {
			continue
		}
		val := strings.TrimSuffix(strings.TrimPrefix(m.Val.S, "%"), "%")
		up := strings.ToUpper(val)
		f := m.Op.Field.Name
		switch {
		case f == idf && idf != "" && m.Opr == "=":
			if info, ok := fr.idConj[m]; ok {
				if info.found {
					out = append(out, fmt.Sprintf("The %s %s exists, and another condition of the statement is not true for it. To see the record: SELECT * FROM %s WHERE %s = '%s'", singularOf(e), info.id, e.Name, idf, info.id))
				} else {
					out = append(out, fmt.Sprintf("There is no %s with the %s %s.", singularOf(e), idf, quote(val)))
				}
			} else if fr.complete {
				var found *Rec
				for _, r := range allRead {
					if scalarEq(r.Vals[idf], tString, SVal{Kind: 't', S: val}, r.Spell[idf]) {
						found = r
						break
					}
				}
				if found == nil {
					out = append(out, fmt.Sprintf("There is no %s with the %s %s.", singularOf(e), idf, quote(val)))
				} else {
					id := textOf(found.Vals[idf])
					out = append(out, fmt.Sprintf("The %s %s exists, and another condition of the statement is not true for it. To see the record: SELECT * FROM %s WHERE %s = '%s'", singularOf(e), id, e.Name, idf, id))
				}
			}
		case f == "name" && e.Name == "products" && s.productsRead && findProduct(s.products, val) != nil:
			p := findProduct(s.products, val)
			out = append(out, fmt.Sprintf("%s is the key of a product, not its name. Use: SELECT key, name FROM products WHERE key = '%s'", quote(val), p.Key))
		case f == "name" && e.Kind != "" && refKind(val) == e.Kind:
			out = append(out, fmt.Sprintf("%s looks like an id, not a name. Use: WHERE id = '%s'", quote(val), up))
		case f == "name" && refKind(val) != "" && e.hasParentFilter(refKind(val)):
			k := refKind(val)
			out = append(out, fmt.Sprintf("%s looks like the id of %s, not a name. Use: WHERE %s = '%s'", quote(val), withArticle(k), k, up))
		case f == "name" && m.Opr == "=":
			out = append(out, fmt.Sprintf("No %s has exactly the name %s. name = compares the whole name; to search inside names use: name CONTAINS %s", singularOf(e), quote(val), quote(val)))
		case e.Name == "statuses" && f == "entity" && m.Opr == "=" && fr.product != nil:
			target := val
			if en := lookupEntity(val); en != nil {
				target = en.Name
			}
			var ents []string
			seen := map[string]bool{}
			has := false
			for _, st := range fr.statuses {
				if !seen[st.Entity] {
					seen[st.Entity] = true
					ents = append(ents, st.Entity)
				}
				if st.Entity == target || strings.EqualFold(st.Member, val) {
					has = true
				}
			}
			if !has {
				list := "(none)"
				if len(ents) > 0 {
					list = strings.Join(ents, ", ")
				}
				out = append(out, fmt.Sprintf("%s has statuses for: %s.", fr.product.Key, list))
			}
		}
	}
	return out
}

// sideCase is step 3 of join-records.
func sideCase(e *EntityDef, side int, conjs []Cond) int {
	switch e.Fixed {
	case "products", "users", "me":
		return 1
	}
	eqField := func(field string) bool {
		for _, c := range conjs {
			if m, ok := c.(*Cmp); ok && m.Opr == "=" && m.Op.Kind == opField && m.Op.Field.Side == side && m.Op.Field.Name == field && m.Op.Field.Custom == nil &&
				(m.Val.Kind == 't' || m.Val.Kind == 'n') {
				return true
			}
		}
		return false
	}
	if e.Fixed == "statuses" {
		if eqField("product") {
			return 1
		}
		return 3
	}
	for _, c := range conjs {
		if m, ok := c.(*Cmp); ok && m.Opr == "match" {
			return 1
		}
	}
	for _, r := range e.ReadRoutes {
		if eqField(r.Field) {
			return 1
		}
	}
	for _, c := range conjs {
		if in, ok := c.(*InL); ok && in.Op.Kind == opField && in.Op.Field.Side == side && in.Op.Field.Custom == nil && len(in.Vals) <= maxInValues && len(in.Vals) > 0 &&
			(e.readRoute(in.Op.Field.Name) != "" || (e.Name == "comments" && in.Op.Field.Name == "parent")) {
			ok := true
			for _, v := range in.Vals {
				if v.isNullish() || v.Kind == 'b' {
					ok = false
				}
			}
			if ok {
				return 1
			}
		}
	}
	if e.AccountList != "" {
		return 2
	}
	return 3
}

func condSides(c Cond) map[int]bool {
	out := map[int]bool{}
	walkCond(c, func(x Cond) {
		if op, ok := condOperand(x); ok && op.Kind == opField {
			out[op.Field.Side] = true
		}
	})
	return out
}

// joinRecords is join-records.
func (s *Session) joinRecords(rs *ReadStmt, used *usedSets) ([]recSet, string, map[Cond]bool, *AqlError) {
	var sideConjs [2][]Cond
	for _, c := range conjuncts(rs.Where) {
		sd := condSides(c)
		if len(sd) == 1 {
			for k := range sd {
				sideConjs[k] = append(sideConjs[k], c)
			}
		}
	}
	cases := [2]int{sideCase(rs.Entity, 0, sideConjs[0]), sideCase(rs.Join.Entity, 1, sideConjs[1])}
	first := 0
	if cases[1] < cases[0] {
		first = 1
	}
	other := 1 - first
	onField := func(side int) RField {
		if rs.Join.Ref.Side == side {
			return rs.Join.Ref
		}
		return rs.Join.ID
	}
	applied := map[Cond]bool{}
	var kept [2][]*Rec
	var scopes [2]string
	readSide := func(side int, conjs []Cond) *AqlError {
		e := rs.entityOf(side)
		side0 := &ReadStmt{Entity: e, Side: true}
		_ = side0
		o := &fetchOpts{rs: rs, side: side, e: e, conjs: conjs, used: used.fields[side], customs: used.customs[side], sideSt: true}
		fr, err := s.planFetch(o)
		if err != nil {
			return err
		}
		for c := range fr.applied {
			applied[c] = true
		}
		if err := s.lookups(rs, applied); err != nil {
			return err
		}
		ev := &evaluator{s: s, rs: rs, applied: applied}
		for i, f := range fr.recs {
			r := s.convert(e, f.rec, f.product, f.parent, used.customs[side], used.fields[side])
			r.Order = i
			ok := true
			for _, c := range conjs {
				set := recSet{nil, nil}
				set[side] = r
				if !ev.eval(c, set) {
					ok = false
					break
				}
			}
			if ok {
				kept[side] = append(kept[side], r)
			}
		}
		scopes[side] = fr.scope
		return nil
	}
	if err := readSide(first, sideConjs[first]); err != nil {
		return nil, "", nil, err
	}
	jf := onField(first)
	var values []SVal
	seen := map[string]bool{}
	for _, r := range kept[first] {
		v := r.Vals[jf.Name]
		if isEmptyValue(v) {
			continue
		}
		t := textOf(v)
		if seen[cform(t)] {
			continue
		}
		seen[cform(t)] = true
		values = append(values, SVal{Kind: 't', S: t})
	}
	if len(values) == 0 {
		return nil, scopes[first], applied, nil
	}
	conjs := sideConjs[other]
	if cases[other] != 1 {
		conjs = append(append([]Cond{}, conjs...), &InL{Op: Operand{Kind: opField, Field: onField(other)}, Vals: values, Unchecked: true})
	}
	if err := readSide(other, conjs); err != nil {
		return nil, "", nil, err
	}
	refSide := rs.Join.Ref.Side
	idSide := rs.Join.ID.Side
	var pairs []recSet
	for _, a := range kept[0] {
		for _, b := range kept[1] {
			set := recSet{a, b}
			refRec, idRec := set[refSide], set[idSide]
			rv := refRec.Vals[rs.Join.Ref.Name]
			if isEmptyValue(rv) {
				continue
			}
			if !scalarEq(idRec.Vals[rs.Join.ID.Name], tString, SVal{Kind: 't', S: textOf(rv)}, idRec.Spell[rs.Join.ID.Name]) {
				continue
			}
			pairs = append(pairs, set)
		}
	}
	ev := &evaluator{s: s, rs: rs, applied: applied}
	var out []recSet
	for _, p := range pairs {
		if rs.Where == nil || ev.eval(rs.Where, p) {
			out = append(out, p)
		}
	}
	return out, scopes[0] + ", " + scopes[1], applied, nil
}

// ---------------------------------------------------------------------
// build-rows

func groupKey(v any) string {
	switch x := v.(type) {
	case nil:
		return "\x00"
	case float64:
		return "n:" + formatNumber(x)
	case bool:
		return "b:" + textOf(x)
	case string:
		if x == "" {
			return "\x00"
		}
		return "t:" + cform(x)
	}
	return "t:" + cform(textOf(v))
}

func aggregateOf(a Agg, recs []recSet) any {
	if a.Field == nil {
		return float64(len(recs))
	}
	f := *a.Field
	var vals []any
	for _, r := range recs {
		v := r[f.Side].Vals[f.Name]
		if !isEmptyValue(v) {
			vals = append(vals, v)
		}
	}
	switch a.Fn {
	case "count":
		if a.Distinct {
			seen := map[string]bool{}
			for _, v := range vals {
				seen[groupKey(v)] = true
			}
			return float64(len(seen))
		}
		return float64(len(vals))
	case "sum", "avg":
		sum, n := 0.0, 0
		for _, v := range vals {
			if x, ok := v.(float64); ok {
				sum += x
				n++
			}
		}
		if n == 0 {
			return nil
		}
		if a.Fn == "avg" {
			return round2(sum / float64(n))
		}
		return round2(sum)
	case "min", "max":
		if len(vals) == 0 {
			return nil
		}
		best := vals[0]
		for _, v := range vals[1:] {
			c := orderCompare(v, best)
			if (a.Fn == "min" && c < 0) || (a.Fn == "max" && c > 0) {
				best = v
			}
		}
		if x, ok := best.(float64); ok {
			return round2(x)
		}
		return best
	}
	return nil
}

type group struct {
	recs []recSet
	row  *Obj
	keys []any
}

func sortRows[T any](items []T, keys func(T) []any, desc []bool) {
	sort.SliceStable(items, func(i, j int) bool {
		a, b := keys(items[i]), keys(items[j])
		for k := range a {
			va, vb := a[k], b[k]
			ea, eb := isEmptyValue(va), isEmptyValue(vb)
			if ea && eb {
				continue
			}
			if ea {
				return false
			}
			if eb {
				return true
			}
			c := orderCompare(va, vb)
			if c == 0 {
				continue
			}
			if desc[k] {
				return c > 0
			}
			return c < 0
		}
		return false
	})
}

func (s *Session) buildRows(rs *ReadStmt, recs []recSet, starCustom []*CustomField, starRec *Rec, listTotal *int, countOnly bool, res *ReadResult, applied map[Cond]bool) {
	desc := make([]bool, len(rs.OrderBy))
	for i, k := range rs.OrderBy {
		desc[i] = k.Desc
	}
	var rows []*Obj
	if countOnly {
		row := newObj()
		row.Set(rs.Items[0].Label, float64(*listTotal))
		res.Rows, res.Count = []*Obj{row}, 1
		return
	}
	if rs.grouped() {
		var gfields []RField
		gfields = append(gfields, rs.GroupBy...)
		for _, it := range rs.Items {
			if it.Kind == itField {
				in := false
				for _, g := range gfields {
					if g.same(it.Field) {
						in = true
					}
				}
				if !in {
					gfields = append(gfields, it.Field)
				}
			}
		}
		var groups []*group
		index := map[string]*group{}
		for _, r := range recs {
			var kb strings.Builder
			for _, g := range gfields {
				kb.WriteString(groupKey(r[g.Side].Vals[g.Name]))
				kb.WriteString("\x01")
			}
			k := kb.String()
			g, ok := index[k]
			if !ok {
				g = &group{}
				index[k] = g
				groups = append(groups, g)
			}
			g.recs = append(g.recs, r)
		}
		if len(gfields) == 0 && len(groups) == 0 {
			groups = []*group{{}}
		}
		itemValue := func(g *group, it Item) any {
			if it.Kind == itAgg {
				return aggregateOf(it.Agg, g.recs)
			}
			if len(g.recs) == 0 {
				return nil
			}
			return g.recs[0][it.Field.Side].Vals[it.Field.Name]
		}
		opValue := func(g *group, op Operand) any {
			switch op.Kind {
			case opAgg:
				return aggregateOf(op.Agg, g.recs)
			case opItem:
				return itemValue(g, rs.Items[op.Item])
			}
			if len(g.recs) == 0 {
				return nil
			}
			return g.recs[0][op.Field.Side].Vals[op.Field.Name]
		}
		var keptGroups []*group
		for _, g := range groups {
			row := newObj()
			for _, gf := range rs.GroupBy {
				sel := false
				for _, it := range rs.Items {
					if it.Kind == itField && it.Field.same(gf) {
						sel = true
					}
				}
				if !sel {
					label := gf.Name
					if rs.Join != nil {
						label = rs.qualOf(gf.Side) + "." + gf.Name
					}
					var v any
					if len(g.recs) > 0 {
						v = g.recs[0][gf.Side].Vals[gf.Name]
					}
					row.Set(label, v)
				}
			}
			for _, it := range rs.Items {
				row.Set(it.Label, itemValue(g, it))
			}
			g.row = row
			if rs.Having != nil && !s.evalHaving(rs, rs.Having, g, opValue) {
				continue
			}
			for _, k := range rs.OrderBy {
				g.keys = append(g.keys, opValue(g, k.Op))
			}
			keptGroups = append(keptGroups, g)
		}
		sortRows(keptGroups, func(g *group) []any { return g.keys }, desc)
		for _, g := range keptGroups {
			rows = append(rows, g.row)
		}
	} else {
		type plain struct {
			r    recSet
			keys []any
		}
		var ps []plain
		for _, r := range recs {
			p := plain{r: r}
			for _, k := range rs.OrderBy {
				var v any
				switch k.Op.Kind {
				case opItem:
					f := rs.Items[k.Op.Item].Field
					v = r[f.Side].Vals[f.Name]
				case opField:
					v = r[k.Op.Field.Side].Vals[k.Op.Field.Name]
				}
				p.keys = append(p.keys, v)
			}
			ps = append(ps, p)
		}
		sortRows(ps, func(p plain) []any { return p.keys }, desc)
		seen := map[string]bool{}
		for _, p := range ps {
			row := newObj()
			for _, it := range rs.Items {
				row.Set(it.Label, p.r[it.Field.Side].Vals[it.Field.Name])
			}
			if rs.Distinct {
				k := jsonText(row)
				if seen[k] {
					continue
				}
				seen[k] = true
			}
			if starRec != nil {
				for _, cf := range starCustom {
					if v := starRec.Vals[cf.Name]; !isEmptyValue(v) {
						row.Set(cf.Name, v)
					}
				}
			}
			rows = append(rows, row)
		}
	}
	limit := -1
	if rs.Sub {
		if rs.Limit != nil {
			limit = int(*rs.Limit)
		}
	} else {
		limit = defaultLimit
		if rs.Limit != nil {
			limit = int(*rs.Limit)
		}
		if limit > maxLimit {
			limit = maxLimit
		}
	}
	var total *int
	if limit >= 0 && len(rows) > limit {
		t := len(rows)
		total = &t
		rows = rows[:limit]
	}
	if listTotal != nil {
		t := *listTotal
		total = &t
	}
	res.Rows, res.Count, res.Total = rows, len(rows), total
	res.Truncated = total != nil && (rs.Limit == nil || *rs.Limit > maxLimit)
	_ = applied
}

// evalHaving evaluates the HAVING condition for a group (step 14).
func (s *Session) evalHaving(rs *ReadStmt, c Cond, g *group, opValue func(*group, Operand) any) bool {
	optype := func(op Operand) FieldType {
		rc := &readCtx{rs: rs}
		t, _ := rc.operandType(op)
		return t
	}
	switch x := c.(type) {
	case *AllOf:
		for _, m := range x.M {
			if !s.evalHaving(rs, m, g, opValue) {
				return false
			}
		}
		return true
	case *AnyOf:
		for _, m := range x.M {
			if s.evalHaving(rs, m, g, opValue) {
				return true
			}
		}
		return false
	case *NotC:
		return !s.evalHaving(rs, x.M, g, opValue)
	case *NullT:
		return isEmptyValue(opValue(g, x.Op)) == !x.Neg
	case *InL:
		v := opValue(g, x.Op)
		for _, sv := range x.Vals {
			if sv.isNullish() {
				if isEmptyValue(v) {
					return true
				}
				continue
			}
			if scalarEq(v, optype(x.Op), sv, nil) {
				return true
			}
		}
		return false
	case *Cmp:
		v := opValue(g, x.Op)
		t := optype(x.Op)
		switch x.Opr {
		case "=":
			return scalarEq(v, t, x.Val, nil)
		case "!=":
			return !scalarEq(v, t, x.Val, nil)
		case "contains":
			return !isEmptyValue(v) && strings.Contains(cform(textOf(v)), cform(x.Val.text()))
		case "like":
			return !isEmptyValue(v) && likeMatch(cform(textOf(v)), cform(x.Val.text()))
		}
		cmp, ok := scalarOrder(v, t, x.Val)
		if !ok {
			return false
		}
		switch x.Opr {
		case "<":
			return cmp < 0
		case "<=":
			return cmp <= 0
		case ">":
			return cmp > 0
		case ">=":
			return cmp >= 0
		}
	}
	return true
}

// ---------------------------------------------------------------------
// The result object of the tool query.

func (r *ReadResult) object() *Obj {
	o := newObj()
	o.Set("entity", r.Entity)
	o.Set("scope", r.Scope)
	o.Set("count", r.Count)
	if r.Total != nil {
		o.Set("total", *r.Total)
	}
	if r.Truncated {
		o.Set("truncated", true)
	}
	rows := r.Rows
	if rows == nil {
		rows = []*Obj{}
	}
	o.Set("records", rows)
	if len(r.Notes) > 0 {
		o.Set("note", strings.Join(r.Notes, " "))
	}
	return o
}

// ---------------------------------------------------------------------
// describe-statement

var typeTexts = map[FieldType]string{tString: "string", tText: "text", tNumber: "number", tBoolean: "boolean", tKey: "product key",
	tStatus: "status name", tDate: "date (YYYY-MM-DD)", tDatetime: "timestamp"}

func describeType(f *FieldDef) string {
	switch f.Type {
	case tUser:
		if f.ReadAsName {
			return "user (name)"
		}
		return "user (e-mail address)"
	case tReference:
		return "id of " + withArticle(f.RefKind)
	}
	return typeTexts[f.Type]
}

func (s *Session) describe(d *DescribeStmt) (*Obj, *AqlError) {
	if d.Entity == nil {
		o := newObj()
		var list []*Obj
		for _, e := range catalog {
			x := newObj()
			x.Set("entity", e.Name)
			x.Set("about", s.withKey(e.About))
			list = append(list, x)
		}
		o.Set("entities", list)
		o.Set("note", "DESCRIBE entity lists the fields of one entity, for example: DESCRIBE features. Most lists need a product key: SELECT key, name FROM products")
		return o, nil
	}
	e := d.Entity
	o := newObj()
	o.Set("entity", e.Name)
	o.Set("about", s.withKey(e.About))
	var fields []*Obj
	for _, f := range e.Fields {
		x := newObj()
		x.Set("name", f.Name)
		x.Set("type", describeType(f))
		switch f.Writable {
		case wYes:
			x.Set("writable", true)
		case wInsertOnly:
			x.Set("writable", "INSERT only")
		}
		fields = append(fields, x)
	}
	o.Set("fields", fields)
	cfs, err := s.customFields(e)
	if err != nil {
		return nil, err
	}
	if len(cfs) > 0 {
		var list []*Obj
		for _, cf := range cfs {
			x := newObj()
			x.Set("name", cf.Name)
			x.Set("label", cf.Label)
			x.Set("type", cf.Kind.Describe)
			if cf.Kind.CanBeSet && e.UpdateRoute != "" {
				x.Set("writable", true)
			}
			list = append(list, x)
		}
		o.Set("custom_fields", list)
		idf := e.idField()
		o.Set("custom_fields_note", fmt.Sprintf("* shows custom fields only with %s = '...', and only those that have a value. To select one by name: SELECT %s, %s FROM %s WHERE %s = '%s'",
			idf, idf, cfs[0].Name, e.Name, idf, exampleID(e.Kind, s.key())))
	}
	if len(e.ParentFilters) > 0 {
		var pf []string
		for _, p := range e.ParentFilters {
			pf = append(pf, p+" = '...'")
		}
		o.Set("filter_by_parent", pf)
	}
	if e.field("status") != nil {
		o.Set("status_values", fmt.Sprintf("SELECT name FROM statuses WHERE product = '%s' AND entity = '%s'", s.key(), e.Name))
	}
	if !e.hasOps() {
		o.Set("change_with_execute", "read-only")
	} else {
		var ops []string
		if e.CreateRoute != "" {
			what := ""
			switch e.ParentKind {
			case "product":
				what = "a product key"
			case "any":
				what = "the id of the commented record"
			default:
				what = "the id of " + withArticle(e.ParentKind)
			}
			ops = append(ops, fmt.Sprintf("INSERT INTO %s (parent, ...) VALUES (...): parent is %s", e.Name, what))
		}
		if e.UpdateRoute != "" {
			ops = append(ops, fmt.Sprintf("UPDATE %s SET field = 'value' WHERE id = '...'", e.Name))
		}
		if e.DeleteRoute != "" {
			ops = append(ops, fmt.Sprintf("DELETE FROM %s WHERE id = '...'", e.Name))
		}
		o.Set("change_with_execute", ops)
	}
	o.Set("example", s.example(e))
	return o, nil
}
