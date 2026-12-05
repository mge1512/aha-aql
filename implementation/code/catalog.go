// generated from spec: aha-aql.spec.md sha256:3826ed91af1f035bdf6002bdf1a63d0d55ee619da62e4c14ef3a27bc423edffd

package main

// entity-catalog: the single table of entities, fields, types, API sources,
// routes, parents and operations. Every other part of the server takes these
// facts from here.

import (
	"regexp"
	"strings"
)

// FieldType is the type of a catalog field.
type FieldType int

const (
	tString FieldType = iota
	tText
	tNumber
	tBoolean
	tDate
	tDatetime
	tStatus
	tUser
	tKey
	tReference
)

// Writable says whether a field can be set.
type Writable int

const (
	wNo Writable = iota
	wYes
	wInsertOnly
)

// FieldDef is one field of an entity.
type FieldDef struct {
	Name          string
	Type          FieldType
	RefKind       string // for tReference
	Source        string // member of the API record; "" for none
	Heavy         bool
	Writable      Writable
	RequestMember string
	FalseDefault  bool // false when the API record has no value
	ReadAsName    bool // a user field that is read as the name of the user
}

// ReadRoute is one read route of an entity.
type ReadRoute struct {
	Field string
	Route string
}

// EntityDef is one entry of the catalog.
type EntityDef struct {
	Name            string
	Singular        string
	OtherNames      []string
	Kind            string
	About           string
	Fields          []*FieldDef
	DefaultFields   []string
	OtherFieldNames map[string]string
	ReadRoutes      []ReadRoute
	AccountList     string
	NameSearch      bool
	ParentFilters   []string
	ParentKind      string // product, release, feature, any, or ""
	ParentField     string // the field that the parent of a new record is
	CreateRoute     string
	UpdateRoute     string
	DeleteRoute     string
	CustomTypes     []string
	Example         string
	Fixed           string // products, users, statuses, me: a fixed source
}

func (e *EntityDef) field(name string) *FieldDef {
	for _, f := range e.Fields {
		if f.Name == name {
			return f
		}
	}
	return nil
}

func (e *EntityDef) hasOps() bool {
	return e.CreateRoute != "" || e.UpdateRoute != "" || e.DeleteRoute != ""
}

func (e *EntityDef) hasParentFilter(f string) bool {
	for _, p := range e.ParentFilters {
		if p == f {
			return true
		}
	}
	return false
}

// idField is the id field of the entity: key for products, id for every
// other entity that has a field id, and none for statuses.
func (e *EntityDef) idField() string {
	if e.Name == "products" {
		return "key"
	}
	if e.field("id") != nil {
		return "id"
	}
	return ""
}

func (e *EntityDef) readRoute(field string) string {
	for _, r := range e.ReadRoutes {
		if r.Field == field {
			return r.Route
		}
	}
	return ""
}

func fd(name string, t FieldType, source string, w Writable, opts ...func(*FieldDef)) *FieldDef {
	f := &FieldDef{Name: name, Type: t, Source: source, Writable: w}
	for _, o := range opts {
		o(f)
	}
	return f
}

func ref(kind string) func(*FieldDef) {
	return func(f *FieldDef) { f.Type = tReference; f.RefKind = kind }
}
func heavy(f *FieldDef)               { f.Heavy = true }
func falseDefault(f *FieldDef)        { f.FalseDefault = true }
func asName(f *FieldDef)              { f.ReadAsName = true }
func member(m string) func(*FieldDef) { return func(f *FieldDef) { f.RequestMember = m } }

func names(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, ",")
}

var catalog = buildCatalog()

func buildCatalog() []*EntityDef {
	products := &EntityDef{
		Name: "products", Singular: "product", OtherNames: names("project,projects,workspace,workspaces"), Kind: "product",
		About:         "Products (workspaces). The key of a product, for example {KEY}, starts the id of its records.",
		DefaultFields: names("key,name"),
		OtherFieldNames: map[string]string{"id": "key", "reference_prefix": "key", "prefix": "key", "reference_num": "key", "ref_num": "key",
			"ref": "key", "product": "key", "product_key": "key", "product_id": "key", "parent_id": "parent", "title": "name"},
		Fixed:       "products",
		CustomTypes: names("Project"),
		Example:     "SELECT key, name FROM products",
		Fields: []*FieldDef{
			fd("key", tKey, "reference_prefix", wNo),
			fd("name", tString, "name", wNo),
			fd("product_line", tBoolean, "product_line", wNo, falseDefault),
			fd("parent", tKey, "parent_id", wNo),
			fd("description", tText, "description", wNo, heavy),
			fd("created_at", tDatetime, "created_at", wNo),
			fd("url", tString, "url", wNo),
		},
	}
	releases := &EntityDef{
		Name: "releases", Singular: "release", OtherNames: names("versions"), Kind: "release",
		About:           "Releases of a product. The parking lot is a release with parking_lot = true and no date.",
		DefaultFields:   names("id,name,release_date,parking_lot"),
		OtherFieldNames: map[string]string{"parent": "product", "parent_id": "product", "theme": "description", "date": "release_date", "ship_date": "release_date"},
		ReadRoutes:      []ReadRoute{{"id", "/releases/{id}"}, {"product", "/products/{product}/releases"}},
		ParentFilters:   names("product"),
		CustomTypes:     names("Release"),
		ParentKind:      "product", ParentField: "product",
		CreateRoute: "/products/{product}/releases", UpdateRoute: "/releases/{id}", DeleteRoute: "/products/{product}/releases/{id}",
		Example: "SELECT id, name, release_date FROM releases WHERE product = '{KEY}'",
		Fields: []*FieldDef{
			fd("id", tString, "reference_num", wNo),
			fd("name", tString, "name", wYes),
			fd("release_date", tDate, "release_date", wYes),
			fd("start_date", tDate, "start_date", wYes),
			fd("status", tStatus, "workflow_status.name", wNo),
			fd("parking_lot", tBoolean, "parking_lot", wYes, falseDefault),
			fd("released", tBoolean, "released", wNo, falseDefault),
			fd("product", tKey, "product_id", wNo),
			fd("progress", tNumber, "progress", wNo),
			fd("description", tText, "theme", wYes, heavy, member("theme")),
			fd("created_at", tDatetime, "created_at", wNo),
			fd("url", tString, "url", wNo),
		},
	}
	features := &EntityDef{
		Name: "features", Singular: "feature", Kind: "feature",
		About:         "Features. Each feature is in one release.",
		DefaultFields: names("id,name,status,release"),
		OtherFieldNames: map[string]string{"release_id": "release", "release_ref": "release", "release_reference_num": "release",
			"parent": "release", "parent_id": "release", "initiative_id": "initiative", "epic_id": "epic"},
		ReadRoutes: []ReadRoute{{"id", "/features/{id}"}, {"release", "/releases/{release}/features"}, {"epic", "/epics/{epic}/features"},
			{"initiative", "/initiatives/{initiative}/features"}, {"product", "/products/{product}/features"}},
		AccountList: "/features", NameSearch: true,
		ParentFilters: names("product,release,initiative,epic"),
		CustomTypes:   names("Feature"),
		ParentKind:    "release", ParentField: "release",
		CreateRoute: "/releases/{release}/features", UpdateRoute: "/features/{id}", DeleteRoute: "/features/{id}",
		Example: "SELECT id, name, status FROM features WHERE release = '{KEY}-R-3'",
		Fields: []*FieldDef{
			fd("id", tString, "reference_num", wNo),
			fd("name", tString, "name", wYes),
			fd("status", tStatus, "workflow_status.name", wYes, member("workflow_status")),
			fd("release", tReference, "release_reference_num", wYes, ref("release")),
			fd("initiative", tReference, "initiative_reference_num", wYes, ref("initiative")),
			fd("epic", tReference, "epic_reference_num", wNo, ref("epic")),
			fd("assigned_to", tUser, "assigned_to_user.email", wYes, member("assigned_to_user")),
			fd("product", tKey, "product_id", wNo),
			fd("start_date", tDate, "start_date", wYes),
			fd("due_date", tDate, "due_date", wYes),
			fd("tags", tString, "tags", wYes),
			fd("score", tNumber, "score", wNo),
			fd("progress", tNumber, "progress", wNo),
			fd("description", tText, "description", wYes, heavy),
			fd("created_at", tDatetime, "created_at", wNo),
			fd("updated_at", tDatetime, "updated_at", wNo),
			fd("url", tString, "url", wNo),
		},
	}
	epics := &EntityDef{
		Name: "epics", Singular: "epic", OtherNames: names("master_features"), Kind: "epic",
		About:           "Epics. An epic is in one release and groups features.",
		DefaultFields:   names("id,name,status,release"),
		OtherFieldNames: map[string]string{"release_id": "release", "parent": "release", "parent_id": "release", "initiative_id": "initiative"},
		ReadRoutes: []ReadRoute{{"id", "/epics/{id}"}, {"release", "/releases/{release}/epics"},
			{"initiative", "/initiatives/{initiative}/epics"}, {"product", "/products/{product}/epics"}},
		AccountList: "/epics", NameSearch: true,
		ParentFilters: names("product,release,initiative"),
		CustomTypes:   names("Epic,MasterFeature"),
		ParentKind:    "release", ParentField: "release",
		CreateRoute: "/releases/{release}/epics", UpdateRoute: "/epics/{id}", DeleteRoute: "/epics/{id}",
		Example: "SELECT id, name, status FROM epics WHERE product = '{KEY}'",
		Fields: []*FieldDef{
			fd("id", tString, "reference_num", wNo),
			fd("name", tString, "name", wYes),
			fd("status", tStatus, "workflow_status.name", wYes, member("workflow_status")),
			fd("release", tReference, "release.reference_num", wNo, ref("release")),
			fd("initiative", tReference, "initiative_reference_num", wYes, ref("initiative")),
			fd("assigned_to", tUser, "assigned_to_user.email", wNo, member("assigned_to_user")),
			fd("product", tKey, "product_id", wNo),
			fd("start_date", tDate, "start_date", wYes),
			fd("due_date", tDate, "due_date", wYes),
			fd("progress", tNumber, "progress", wYes),
			fd("description", tText, "description", wYes, heavy),
			fd("created_at", tDatetime, "created_at", wNo),
			fd("updated_at", tDatetime, "updated_at", wNo),
			fd("url", tString, "url", wNo),
		},
	}
	requirements := &EntityDef{
		Name: "requirements", Singular: "requirement", Kind: "requirement",
		About:           "Requirements of a feature.",
		DefaultFields:   names("id,name,status,feature"),
		OtherFieldNames: map[string]string{"feature_id": "feature", "parent": "feature", "parent_id": "feature"},
		ReadRoutes:      []ReadRoute{{"id", "/requirements/{id}"}, {"feature", "/features/{feature}/requirements"}},
		ParentFilters:   names("feature"),
		CustomTypes:     names("Requirement"),
		ParentKind:      "feature", ParentField: "feature",
		CreateRoute: "/features/{feature}/requirements", UpdateRoute: "/requirements/{id}", DeleteRoute: "/requirements/{id}",
		Example: "SELECT id, name, status FROM requirements WHERE feature = '{KEY}-23'",
		Fields: []*FieldDef{
			fd("id", tString, "reference_num", wNo),
			fd("name", tString, "name", wYes),
			fd("status", tStatus, "workflow_status.name", wYes, member("workflow_status")),
			fd("feature", tReference, "feature.reference_num", wNo, ref("feature")),
			fd("assigned_to", tUser, "assigned_to_user.email", wYes, member("assigned_to_user")),
			fd("original_estimate", tNumber, "original_estimate", wYes),
			fd("work_done", tNumber, "work_done", wYes),
			fd("description", tText, "description", wYes, heavy),
			fd("created_at", tDatetime, "created_at", wNo),
			fd("url", tString, "url", wNo),
		},
	}
	initiatives := &EntityDef{
		Name: "initiatives", Singular: "initiative", Kind: "initiative",
		About:           "Initiatives of a product. Features can be linked to an initiative.",
		DefaultFields:   names("id,name,status"),
		OtherFieldNames: map[string]string{"parent": "product", "parent_id": "product"},
		ReadRoutes:      []ReadRoute{{"id", "/initiatives/{id}"}, {"product", "/products/{product}/initiatives"}},
		AccountList:     "/initiatives", NameSearch: true,
		ParentFilters: names("product"),
		CustomTypes:   names("Initiative"),
		ParentKind:    "product", ParentField: "product",
		CreateRoute: "/products/{product}/initiatives", UpdateRoute: "/initiatives/{id}", DeleteRoute: "/products/{product}/initiatives/{id}",
		Example: "SELECT id, name, status FROM initiatives WHERE product = '{KEY}'",
		Fields: []*FieldDef{
			fd("id", tString, "reference_num", wNo),
			fd("name", tString, "name", wYes),
			fd("status", tStatus, "workflow_status.name", wYes, member("workflow_status")),
			fd("product", tKey, "product_id", wNo),
			fd("start_date", tDate, "start_date", wYes),
			fd("end_date", tDate, "end_date", wYes),
			fd("progress", tNumber, "progress", wNo),
			fd("value", tNumber, "value", wYes),
			fd("effort", tNumber, "effort", wYes),
			fd("color", tString, "color", wYes),
			fd("presented", tBoolean, "presented", wYes),
			fd("description", tText, "description", wYes, heavy),
			fd("created_at", tDatetime, "created_at", wNo),
			fd("updated_at", tDatetime, "updated_at", wNo),
			fd("url", tString, "url", wNo),
		},
	}
	goals := &EntityDef{
		Name: "goals", Singular: "goal", OtherNames: names("strategic_imperatives"), Kind: "goal",
		About:           "Goals of a product. A new goal needs a success metric.",
		DefaultFields:   names("id,name"),
		OtherFieldNames: map[string]string{"parent": "product", "parent_id": "product"},
		ReadRoutes:      []ReadRoute{{"id", "/goals/{id}"}, {"product", "/products/{product}/goals"}},
		AccountList:     "/goals", NameSearch: true,
		ParentFilters: names("product"),
		CustomTypes:   names("StrategicImperative,Goal"),
		ParentKind:    "product", ParentField: "product",
		CreateRoute: "/products/{product}/goals", UpdateRoute: "/goals/{id}", DeleteRoute: "/products/{product}/goals/{id}",
		Example: "SELECT id, name FROM goals WHERE product = '{KEY}'",
		Fields: []*FieldDef{
			fd("id", tString, "reference_num", wNo),
			fd("name", tString, "name", wYes),
			fd("success_metric", tString, "success_metric.name", wInsertOnly, member("success_metric")),
			fd("status", tStatus, "success_metric.workflow_status.name", wYes, member("workflow_status")),
			fd("product", tKey, "product_id", wNo),
			fd("progress", tNumber, "progress", wYes),
			fd("value", tNumber, "value", wNo),
			fd("effort", tNumber, "effort", wNo),
			fd("description", tText, "description", wYes, heavy),
			fd("created_at", tDatetime, "created_at", wNo),
			fd("updated_at", tDatetime, "updated_at", wNo),
			fd("url", tString, "url", wNo),
		},
	}
	ideas := &EntityDef{
		Name: "ideas", Singular: "idea", Kind: "idea",
		About:           "Ideas submitted for a product. feature is the feature an idea was promoted to.",
		DefaultFields:   names("id,name,status,votes"),
		OtherFieldNames: map[string]string{"parent": "product", "parent_id": "product", "votes_count": "votes", "feature_id": "feature"},
		ReadRoutes:      []ReadRoute{{"id", "/ideas/{id}"}, {"product", "/products/{product}/ideas"}},
		AccountList:     "/ideas", NameSearch: true,
		ParentFilters: names("product"),
		CustomTypes:   names("Idea"),
		ParentKind:    "product", ParentField: "product",
		CreateRoute: "/products/{product}/ideas", UpdateRoute: "/ideas/{id}", DeleteRoute: "/ideas/{id}",
		Example: "SELECT id, name, votes FROM ideas WHERE product = '{KEY}' ORDER BY votes DESC LIMIT 5",
		Fields: []*FieldDef{
			fd("id", tString, "reference_num", wNo),
			fd("name", tString, "name", wYes),
			fd("status", tStatus, "workflow_status.name", wYes, member("workflow_status")),
			fd("votes", tNumber, "votes", wNo),
			fd("product", tKey, "product_id", wNo),
			fd("feature", tReference, "feature.reference_num", wNo, ref("feature")),
			fd("visibility", tString, "visibility", wYes),
			fd("description", tText, "description", wYes, heavy),
			fd("created_at", tDatetime, "created_at", wNo),
			fd("updated_at", tDatetime, "updated_at", wNo),
			fd("url", tString, "url", wNo),
		},
	}
	commentParents := map[string]string{}
	for _, w := range names("feature,feature_id,epic,epic_id,idea,idea_id,release,release_id,initiative,initiative_id,goal,goal_id,requirement,requirement_id,record,record_id,parent_id,commentable,product,product_id,product_key") {
		commentParents[w] = "parent"
	}
	for _, w := range names("content,text,comment,message,description") {
		commentParents[w] = "body"
	}
	for _, w := range names("author,created_by,author_name,user_name") {
		commentParents[w] = "user"
	}
	comments := &EntityDef{
		Name: "comments", Singular: "comment", Kind: "comment",
		About:           "Comments on a record. parent is the id of the commented record.",
		DefaultFields:   names("id,body,user,parent,created_at"),
		OtherFieldNames: commentParents,
		ReadRoutes:      []ReadRoute{{"id", "/comments/{id}"}, {"parent", ""}},
		ParentFilters:   names("parent"),
		ParentKind:      "any", ParentField: "parent",
		CreateRoute: "comment route", UpdateRoute: "/comments/{id}", DeleteRoute: "/comments/{id}",
		Example: "SELECT body, user, created_at FROM comments WHERE parent = '{KEY}-23'",
		Fields: []*FieldDef{
			fd("id", tString, "id", wNo),
			fd("body", tText, "body", wYes),
			fd("user", tUser, "user.name", wNo, asName),
			fd("parent", tString, "commentable.url", wNo),
			fd("created_at", tDatetime, "created_at", wNo),
			fd("url", tString, "url", wNo),
		},
	}
	users := &EntityDef{
		Name: "users", Singular: "user", Kind: "user",
		About:           "Users of the account. For the user you are working as, use: SELECT name, email FROM me",
		DefaultFields:   names("id,name,email"),
		OtherFieldNames: map[string]string{"mail": "email", "e_mail": "email", "user_id": "id"},
		Fixed:           "users",
		Example:         "SELECT name, email FROM users",
		Fields: []*FieldDef{
			fd("id", tString, "id", wNo),
			fd("name", tString, "name", wNo),
			fd("email", tString, "email", wNo),
			fd("created_at", tDatetime, "created_at", wNo),
		},
	}
	statuses := &EntityDef{
		Name: "statuses", Singular: "status", OtherNames: names("workflow_statuses,workflows,workflow"),
		About:         "The workflow statuses a record can have, per product and entity.",
		DefaultFields: names("name,entity"),
		OtherFieldNames: map[string]string{"status": "name", "id": "name", "title": "name", "type": "entity",
			"entity_type": "entity", "kind": "entity"},
		ParentFilters: names("product,entity"),
		Fixed:         "statuses",
		Example:       "SELECT name FROM statuses WHERE product = '{KEY}' AND entity = 'features'",
		Fields: []*FieldDef{
			fd("name", tString, "name", wNo),
			fd("entity", tString, "entity", wNo),
			fd("position", tNumber, "position", wNo),
			fd("complete", tBoolean, "complete", wNo, falseDefault),
			fd("product", tKey, "", wNo),
		},
	}
	me := &EntityDef{
		Name: "me", Singular: "me", OtherNames: names("current_user,myself,whoami"),
		About:           "The user you are working as. One record.",
		DefaultFields:   names("name,email"),
		OtherFieldNames: map[string]string{"mail": "email", "user": "name", "user_id": "id"},
		Fixed:           "me",
		Example:         "SELECT name, email FROM me",
		Fields: []*FieldDef{
			fd("id", tString, "id", wNo),
			fd("name", tString, "name", wNo),
			fd("email", tString, "email", wNo),
		},
	}
	return []*EntityDef{products, releases, features, epics, requirements, initiatives, goals, ideas, comments, users, statuses, me}
}

// commonOtherNames are the common other names for fields of every entity
// except products.
var commonOtherNames = func() map[string]string {
	m := map[string]string{}
	for _, w := range names("reference_num,ref_num,ref,reference,reference_number,ref_number,refnum") {
		m[w] = "id"
	}
	for _, w := range names("product_id,product_key,key,project,project_id,workspace,product_name") {
		m[w] = "product"
	}
	for _, w := range names("workflow_status,state") {
		m[w] = "status"
	}
	m["title"] = "name"
	m["created"] = "created_at"
	m["updated"] = "updated_at"
	for _, w := range names("assignee,assigned_to_user,assigned_user,owner,assigned") {
		m[w] = "assigned_to"
	}
	return m
}()

func entityByName(name string) *EntityDef {
	for _, e := range catalog {
		if e.Name == name {
			return e
		}
	}
	return nil
}

func entityOfKind(kind string) *EntityDef {
	for _, e := range catalog {
		if e.Kind == kind {
			return e
		}
	}
	return nil
}

func entityNames() []string {
	var out []string
	for _, e := range catalog {
		out = append(out, e.Name)
	}
	return out
}

// lookupEntity is step 2 of resolve-names for an entity word.
func lookupEntity(word string) *EntityDef {
	w := strings.ToLower(word)
	for _, e := range catalog {
		if e.Name == w || e.Singular == w {
			return e
		}
		for _, o := range e.OtherNames {
			if o == w {
				return e
			}
		}
	}
	return nil
}

var (
	reRefNum    = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9]*)-(([A-Za-z])-)?([0-9]+)(-([0-9]+))?$`)
	reNumericID = regexp.MustCompile(`^[0-9]{6,}$`)
	reKey       = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9]*$`)
)

func isRefNum(s string) bool    { return reRefNum.MatchString(s) }
func isNumericID(s string) bool { return reNumericID.MatchString(s) }

// refKind gives the kind of a ReferenceNumber, or "" for none.
func refKind(s string) string {
	m := reRefNum.FindStringSubmatch(s)
	if m == nil {
		return ""
	}
	letter := strings.ToUpper(m[3])
	second := m[6] != ""
	switch {
	case letter == "" && !second:
		return "feature"
	case letter == "" && second:
		return "requirement"
	case second:
		return ""
	}
	switch letter {
	case "R":
		return "release"
	case "E":
		return "epic"
	case "S":
		return "initiative"
	case "G":
		return "goal"
	case "I":
		return "idea"
	}
	return ""
}

func refPrefix(s string) string {
	if i := strings.Index(s, "-"); i > 0 {
		return s[:i]
	}
	return s
}

// exampleID is the example id of error-messages for a kind.
func exampleID(kind, key string) string {
	switch kind {
	case "feature":
		return key + "-23"
	case "release":
		return key + "-R-3"
	case "initiative":
		return key + "-S-1"
	case "epic":
		return key + "-E-1"
	case "goal":
		return key + "-G-1"
	case "idea":
		return key + "-I-1"
	case "requirement":
		return key + "-23-1"
	case "product":
		return key
	}
	return key + "-23"
}

// article gives "a" or "an" for the word that follows.
func article(word string) string {
	if word != "" && strings.ContainsRune("aeiouAEIOU", rune(word[0])) {
		return "an"
	}
	return "a"
}

func withArticle(word string) string { return article(word) + " " + word }

// singularOf is the singular for messages; for me it is user.
func singularOf(e *EntityDef) string {
	if e.Name == "me" {
		return "user"
	}
	return e.Singular
}

// isReference reports whether field f of entity a is a reference to entity b.
func isReference(f *FieldDef, b *EntityDef) bool {
	if f.Type == tReference && b.Kind != "" && f.RefKind == b.Kind {
		return true
	}
	return f.Type == tKey && b.Name == "products"
}
