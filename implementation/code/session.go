// generated from spec: aha-aql.spec.md sha256:3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd

package main

// The lookups of one statement (product list, custom field definitions,
// options, current user, product records and workflows), resolve-product,
// custom-fields and choose-example-key.

import (
	"fmt"
	"net/url"
	"os"
	"sort"
	"strings"
	"sync"
)

// AqlError is the error of a statement.
type AqlError struct {
	Kind string
	Msg  string
}

func (e *AqlError) Error() string { return e.Msg }

func aqlErr(kind, msg string) *AqlError { return &AqlError{Kind: kind, Msg: msg} }

// Product is one product of the account.
type Product struct {
	Key  string
	ID   string
	Name string
	Rec  map[string]any
}

// CustomKind is the kind of a custom field.
type CustomKind struct {
	Kind      string
	Type      FieldType
	Describe  string
	CanBeSet  bool
	MultiText bool // tags, fixed_tags, users
}

var customKinds = map[string]CustomKind{
	"textfield":              {"text", tString, "string", true, false},
	"urlfield":               {"url", tString, "string (web address)", true, false},
	"notefield":              {"note", tText, "text", true, false},
	"numberfield":            {"number", tNumber, "number", true, false},
	"datefield":              {"date", tDate, "date (YYYY-MM-DD)", true, false},
	"selecteditable":         {"choice", tString, "string", true, false},
	"selectconstant":         {"fixed_choice", tString, "one option of a list", true, false},
	"selectmultipleeditable": {"tags", tString, "tags, separated by commas", true, true},
	"selectmultipleconstant": {"fixed_tags", tString, "options of a list, separated by commas", true, true},
	"usersfield":             {"users", tUser, "users (e-mail addresses), separated by commas", true, true},
	"scorecardfield":         {"scorecard", tNumber, "number", false, false},
}

// CustomField is one custom field of an entity that the server can use.
type CustomField struct {
	Name       string // custom.<key in lower case>
	Key        string
	Label      string
	Definition string
	TypeName   string
	Kind       CustomKind
}

// exampleKeyState keeps the ExampleKey: once per process in stdio mode and
// manual mode, once per request in http mode.
type exampleKeyState struct {
	mu             sync.Mutex
	chosen         bool
	key            string
	defaultProduct string
}

// Session is the context of one statement.
type Session struct {
	acct     Account
	exKey    *exampleKeyState
	warn     func(string)
	choosing bool

	products     []*Product
	productsRead bool
	productsFail *ApiFailure
	productsWith map[string]bool // extra members of the fields parameter

	defs       []map[string]any
	defsRead   bool
	defsStatus int // status when the credential cannot read them
	defsFail   *ApiFailure

	options map[string][]string

	me     map[string]any
	meFail *ApiFailure

	productRecs map[string]map[string]any
	workflows   map[string][]map[string]any
}

func newSession(acct Account, ek *exampleKeyState) *Session {
	return &Session{acct: acct, exKey: ek, warn: func(s string) { fmt.Fprintln(os.Stderr, s) },
		options: map[string][]string{}, productRecs: map[string]map[string]any{}, workflows: map[string][]map[string]any{}}
}

// failErr maps a failure that no step names otherwise: X04, X01, X02, X03.
func (s *Session) failErr(f *ApiFailure) *AqlError {
	switch f.Kind {
	case fNotAuthorized:
		return aqlErr("not_authorized", msgX04(f.Status, s.acct.Subdomain))
	case fRateLimited:
		return aqlErr("rate_limited", "aha: API error (status 429): too many requests")
	case fUnreachable:
		return aqlErr("network", msgX02(f, s.acct.Subdomain))
	}
	return aqlErr("api_error", msgX03(f))
}

// ---------------------------------------------------------------------
// The product list

// productFields is the parameter fields of the product list.
func (s *Session) productFieldsParam(extra map[string]bool) string {
	var out []string
	seen := map[string]bool{}
	add := func(x string) {
		if !seen[x] {
			seen[x] = true
			out = append(out, x)
		}
	}
	for _, f := range entityByName("products").Fields {
		if !f.Heavy || extra[f.Name] {
			add(strings.Split(f.Source, ".")[0])
		}
	}
	if extra["custom_fields"] {
		add("custom_fields")
	}
	return strings.Join(out, ",")
}

// productList reads the product list at most once per statement.
func (s *Session) productList() ([]*Product, *ApiFailure) {
	return s.productListWith(nil)
}

func (s *Session) productListWith(extra map[string]bool) ([]*Product, *ApiFailure) {
	if s.productsRead {
		missing := false
		for k, v := range extra {
			if v && !s.productsWith[k] {
				missing = true
			}
		}
		if !missing || s.productsFail != nil {
			return s.products, s.productsFail
		}
		s.products = nil
	}
	s.productsRead = true
	s.productsWith = extra
	recs, f := s.readList("/products", url.Values{"fields": {s.productFieldsParam(extra)}}, false, 0)
	if f != nil {
		s.productsFail = f
		return nil, f
	}
	for _, r := range recs {
		s.products = append(s.products, &Product{Key: digits(r["reference_prefix"]), ID: digits(r["id"]), Name: textOf(r["name"]), Rec: r})
	}
	return s.products, nil
}

// readList reads a list page by page to its end (used for lookups).
func (s *Session) readList(route string, params url.Values, _ bool, _ int) ([]map[string]any, *ApiFailure) {
	var out []map[string]any
	for page := 1; ; page++ {
		p := url.Values{}
		for k, v := range params {
			p[k] = v
		}
		p.Set("page", fmt.Sprint(page))
		p.Set("per_page", fmt.Sprint(pageSize))
		lp, f := apiList(s.acct, route, p)
		if f != nil {
			return nil, f
		}
		out = append(out, lp.Records...)
		if page >= lp.TotalPages || len(lp.Records) == 0 || page >= maxPages {
			return out, nil
		}
	}
}

// findProduct is step 2 of resolve-product: the key and the NumericId of
// every product, then the name of every product.
func findProduct(products []*Product, value string) *Product {
	for _, p := range products {
		if textEq(p.Key, value) || textEq(p.ID, value) {
			return p
		}
	}
	for _, p := range products {
		if textEq(p.Name, value) {
			return p
		}
	}
	return nil
}

func (s *Session) productByID(id string) *Product {
	ps, _ := s.productList()
	for _, p := range ps {
		if p.ID == id {
			return p
		}
	}
	return nil
}

func (s *Session) productByKey(key string) *Product {
	ps, _ := s.productList()
	for _, p := range ps {
		if strings.EqualFold(p.Key, key) {
			return p
		}
	}
	return nil
}

// resolveProduct is resolve-product.
func (s *Session) resolveProduct(value string, entity *EntityDef, hints bool) (*Product, *AqlError) {
	ps, f := s.productList()
	if f != nil {
		return nil, s.failErr(f)
	}
	if p := findProduct(ps, value); p != nil {
		return p, nil
	}
	if hints && entity != nil {
		k := refKind(value)
		up := strings.ToUpper(value)
		if k != "" {
			pe := entityOfKind(k)
			if pe != nil && entity.hasParentFilter(k) {
				return nil, aqlErr("wrong_kind", fmt.Sprintf("%s is %s, not a product. Use: WHERE %s = '%s'", quote(value), withArticle(k), k, up))
			}
			if k == entity.Kind {
				return nil, aqlErr("wrong_kind", fmt.Sprintf("%s is the id of %s, not a product. Use: WHERE id = '%s'", quote(value), withArticle(k), up))
			}
			if p := findKey(ps, refPrefix(value)); p != nil {
				return nil, aqlErr("wrong_kind", fmt.Sprintf("%s is %s, not a product. Its product is %s: WHERE product = '%s'", quote(value), withArticle(k), p.Key, p.Key))
			}
		}
	}
	return nil, aqlErr("bad_product", s.msgP01(value, ps))
}

func findKey(ps []*Product, key string) *Product {
	for _, p := range ps {
		if strings.EqualFold(p.Key, key) {
			return p
		}
	}
	return nil
}

func (s *Session) msgP01(value string, ps []*Product) string {
	var keys []string
	for _, p := range ps {
		keys = append(keys, p.Key)
	}
	return fmt.Sprintf("unknown product %s. Product keys: %s. To see their names: SELECT key, name FROM products", quote(value), joinLimited(sortedStrings(keys)))
}

// ---------------------------------------------------------------------
// choose-example-key

// key gives the ExampleKey, and chooses it when it is first needed.
func (s *Session) key() string {
	ek := s.exKey
	ek.mu.Lock()
	defer ek.mu.Unlock()
	if ek.chosen {
		return ek.key
	}
	ek.chosen = true
	ps, f := s.productList()
	if f != nil {
		ek.key = "PROD"
		s.warn("warning: the product list could not be read. Examples use the key PROD")
		return ek.key
	}
	if ek.defaultProduct != "" {
		if p := findProduct(ps, ek.defaultProduct); p != nil {
			ek.key = p.Key
			return ek.key
		}
	}
	k := "PROD"
	for findKey(ps, k) != nil {
		k += "X"
	}
	ek.key = k
	if ek.defaultProduct != "" {
		s.warn("warning: default-product names no product of the account. Examples use the key " + k)
	}
	return ek.key
}

func (s *Session) withKey(text string) string {
	if !strings.Contains(text, "{KEY}") {
		return text
	}
	return strings.ReplaceAll(text, "{KEY}", s.key())
}

func (s *Session) example(e *EntityDef) string { return s.withKey(e.Example) }

// ---------------------------------------------------------------------
// custom-fields

func lastSegment(s string) string {
	if i := strings.LastIndex(s, "::"); i >= 0 {
		return s[i+2:]
	}
	return s
}

// loadDefs reads the custom field definitions at most once per statement.
func (s *Session) loadDefs() *AqlError {
	if s.defsRead {
		if s.defsFail != nil {
			return s.failErr(s.defsFail)
		}
		return nil
	}
	s.defsRead = true
	recs, f := s.readList("/custom_field_definitions", url.Values{}, false, 0)
	if f != nil {
		if f.Kind == fNotAuthorized || f.Kind == fNotFound {
			s.defsStatus = f.Status
			return nil
		}
		s.defsFail = f
		return s.failErr(f)
	}
	s.defs = recs
	return nil
}

// entityDefs gives the definitions of the entity in API order, the first of
// one key only. supported tells whether the type is in the table of kinds.
func (s *Session) entityDefs(e *EntityDef) []map[string]any {
	types := map[string]bool{}
	for _, t := range e.CustomTypes {
		types[strings.ToLower(t)] = true
	}
	var out []map[string]any
	seen := map[string]bool{}
	for _, d := range s.defs {
		rt := strings.ToLower(lastSegment(textOf(d["custom_fieldable_type"])))
		if !types[rt] {
			continue
		}
		k := strings.ToLower(textOf(d["key"]))
		if seen[k] || k == "" {
			continue
		}
		seen[k] = true
		out = append(out, d)
	}
	return out
}

func toCustomField(d map[string]any) (*CustomField, bool) {
	tn := lastSegment(textOf(d["type"]))
	k, ok := customKinds[strings.ToLower(tn)]
	key := textOf(d["key"])
	cf := &CustomField{Name: "custom." + strings.ToLower(key), Key: key, Label: textOf(d["name"]), Definition: digits(d["id"]), TypeName: tn, Kind: k}
	return cf, ok
}

// customFields is custom-fields without a key: the supported custom fields
// of the entity, sorted by name.
func (s *Session) customFields(e *EntityDef) ([]*CustomField, *AqlError) {
	if len(e.CustomTypes) == 0 {
		return nil, nil
	}
	if err := s.loadDefs(); err != nil {
		return nil, err
	}
	var out []*CustomField
	for _, d := range s.entityDefs(e) {
		if cf, ok := toCustomField(d); ok {
			out = append(out, cf)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// customFieldsIfRead gives the custom fields only when the statement has
// already read the definitions; it sends no request.
func (s *Session) customFieldsIfRead(e *EntityDef) []*CustomField {
	if !s.defsRead || s.defsFail != nil {
		return nil
	}
	cfs, _ := s.customFields(e)
	return cfs
}

func customNames(cfs []*CustomField, writableOnly bool) []string {
	var out []string
	for _, c := range cfs {
		if !writableOnly || c.Kind.CanBeSet {
			out = append(out, c.Name)
		}
	}
	return out
}

// customField is custom-fields with a key. It returns nil and no error when
// explicit is false and no definition has the key.
func (s *Session) customField(e *EntityDef, key string, explicit bool) (*CustomField, *AqlError) {
	if len(e.CustomTypes) == 0 {
		if explicit {
			return nil, aqlErr("bad_name", s.msgN06(e))
		}
		return nil, nil
	}
	if err := s.loadDefs(); err != nil {
		return nil, err
	}
	if s.defs == nil && s.defsStatus != 0 {
		if explicit {
			return nil, aqlErr("bad_name", fmt.Sprintf("the custom fields of the account cannot be read with this API key (status %d). Fields of %s: %s. Example: %s",
				s.defsStatus, e.Name, fieldList(e), s.example(e)))
		}
		return nil, nil
	}
	defs := s.entityDefs(e)
	supported := 0
	for _, d := range defs {
		cf, ok := toCustomField(d)
		if ok {
			supported++
		}
		if strings.EqualFold(cf.Key, key) {
			if ok {
				return cf, nil
			}
			all, _ := s.customFields(e)
			return nil, aqlErr("bad_name", fmt.Sprintf("%s has the type %s, and the server cannot read or set custom fields of that type.%s", cf.Name, cf.TypeName, customHint(e, all)))
		}
	}
	if !explicit {
		return nil, nil
	}
	if supported > 0 {
		all, _ := s.customFields(e)
		return nil, aqlErr("bad_name", fmt.Sprintf("unknown custom field 'custom.%s' on %s. Custom fields of %s: %s. To see their types: DESCRIBE %s",
			key, e.Name, e.Name, joinLimited(customNames(all, false)), e.Name))
	}
	return nil, aqlErr("bad_name", s.msgN06(e))
}

func (s *Session) msgN06(e *EntityDef) string {
	return fmt.Sprintf("%s have no custom fields that can be used here. Fields of %s: %s. Example: %s", e.Name, e.Name, fieldList(e), s.example(e))
}

func customHint(e *EntityDef, cfs []*CustomField) string {
	if len(cfs) == 0 {
		return ""
	}
	return fmt.Sprintf(" Custom fields of %s: %s.", e.Name, joinLimited(customNames(cfs, false)))
}

func fieldList(e *EntityDef) string {
	var out []string
	for _, f := range e.Fields {
		out = append(out, f.Name)
	}
	return strings.Join(out, ", ")
}

// optionsOf reads the options of a definition at most once per statement.
func (s *Session) optionsOf(cf *CustomField) ([]string, *AqlError) {
	if o, ok := s.options[cf.Definition]; ok {
		return o, nil
	}
	recs, f := apiGetList(s.acct, buildRoute("/custom_field_definitions/{definition}/options", map[string]string{"definition": cf.Definition}), "options")
	if f != nil {
		return nil, s.failErr(f)
	}
	var out []string
	for _, r := range recs {
		out = append(out, textOf(r["text"]))
	}
	s.options[cf.Definition] = out
	return out, nil
}

// ---------------------------------------------------------------------
// Current user, product record and workflows

func (s *Session) currentUser() (map[string]any, *AqlError) {
	if s.me != nil {
		return s.me, nil
	}
	if s.meFail != nil {
		return nil, s.failErr(s.meFail)
	}
	rec, f := apiRecord(s.acct, "GET", "/me", "user", nil)
	if f != nil {
		s.meFail = f
		return nil, s.failErr(f)
	}
	s.me = rec
	return rec, nil
}

func (s *Session) productRecord(id string) (map[string]any, *ApiFailure) {
	if r, ok := s.productRecs[id]; ok {
		return r, nil
	}
	rec, f := apiRecord(s.acct, "GET", buildRoute("/products/{product}", map[string]string{"product": id}), "product", nil)
	if f != nil {
		return nil, f
	}
	s.productRecs[id] = rec
	return rec, nil
}

func (s *Session) productWorkflows(id string) ([]map[string]any, *ApiFailure) {
	if w, ok := s.workflows[id]; ok {
		return w, nil
	}
	ws, f := apiGetList(s.acct, buildRoute("/products/{product}/workflows", map[string]string{"product": id}), "workflows")
	if f != nil {
		return nil, f
	}
	s.workflows[id] = ws
	return ws, nil
}

// statusRecord is one record of the entity statuses.
type statusRecord struct {
	Name     string
	Entity   string
	Member   string // the part of the member name before _workflow
	Position any
	Complete any
}

var workflowOrder = []struct{ member, entity string }{
	{"release_workflow", "releases"}, {"feature_workflow", "features"}, {"epic_workflow", "epics"},
	{"requirement_workflow", "requirements"}, {"initiative_workflow", "initiatives"},
	{"strategic_imperative_workflow", "goals"}, {"idea_workflow", "ideas"},
	{"key_result_workflow", "key_results"}, {"page_workflow", "pages"},
}

// statusesOf gives the records of the entity statuses for one product.
func (s *Session) statusesOf(p *Product) ([]statusRecord, *ApiFailure) {
	rec, f := s.productRecord(p.ID)
	if f != nil {
		return nil, f
	}
	wfs, f := s.productWorkflows(p.ID)
	if f != nil {
		return nil, f
	}
	known := map[string]bool{}
	var members []struct{ member, entity string }
	for _, w := range workflowOrder {
		known[w.member] = true
		members = append(members, w)
	}
	var others []string
	for k := range rec {
		if strings.HasSuffix(k, "_workflow") && !known[k] {
			others = append(others, k)
		}
	}
	sort.Strings(others)
	for _, k := range others {
		members = append(members, struct{ member, entity string }{k, strings.TrimSuffix(k, "_workflow")})
	}
	var out []statusRecord
	for _, m := range members {
		o, ok := rec[m.member].(map[string]any)
		if !ok {
			continue
		}
		id := digits(o["id"])
		for _, w := range wfs {
			if digits(w["id"]) != id || id == "" {
				continue
			}
			sts, _ := w["workflow_statuses"].([]any)
			for _, st := range sts {
				so, ok := st.(map[string]any)
				if !ok {
					continue
				}
				out = append(out, statusRecord{Name: textOf(so["name"]), Entity: m.entity, Member: strings.TrimSuffix(m.member, "_workflow"),
					Position: so["position"], Complete: so["complete"]})
			}
			break
		}
	}
	return out, nil
}
