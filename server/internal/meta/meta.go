// Package meta holds static entity definitions. One definition drives the generic list, detail
// and edit API (/api/e/{entity}) and the generic list and form pages of the web client.
// Business rules (codes, append-only detections, deadlines) live in the domain services; an
// entity whose writes need such rules is marked read-only here.
package meta

// Field types.
const (
	Text     = "text"
	LongText = "longtext"
	Int      = "int"
	Num      = "num"
	Bool     = "bool"
	Date     = "date"
	DateTime = "datetime"
	Enum     = "enum"
	Ref      = "ref"
	JSON     = "json"
	UUIDs    = "uuids"
	Tags     = "tags" // text[]; values from the option set named by Field.Options
	File     = "file"
)

// Options are the option sets of Tags fields: each reports whether a value is allowed. They are
// registered by the packages that own the values (the API registers "local_standards").
var Options = map[string]func(string) bool{}

// Field is one column.
type Field struct {
	Name     string   `json:"name"`
	Type     string   `json:"type"`
	Label    string   `json:"label"`
	LabelEN  string   `json:"label_en"`
	Ref      string   `json:"ref,omitempty"`
	Enum     []string `json:"enum,omitempty"`
	Options  string   `json:"options,omitempty"`
	Required bool     `json:"required,omitempty"`
	ReadOnly bool     `json:"readonly,omitempty"`
	List     bool     `json:"list,omitempty"`
	Search   bool     `json:"search,omitempty"`
	Hidden   bool     `json:"hidden,omitempty"`
	Help     string   `json:"help,omitempty"`
	// Sensitive marks fields that decide thresholds or tax (红线二): the UI never offers bulk
	// confirmation for AI suggestions on them.
	Sensitive bool `json:"sensitive,omitempty"`
	// Ext marks an extension field of a built-in entity: its value lives under its name in the
	// row's custom jsonb column (docs/design-ai-customization.md).
	Ext bool `json:"ext,omitempty"`
}

// Entity is one table.
type Entity struct {
	Name      string  `json:"name"`
	Table     string  `json:"-"`
	Label     string  `json:"label"`
	LabelEN   string  `json:"label_en"`
	Scope     string  `json:"scope"` // enterprise, org, global
	ReadPerm  string  `json:"read_perm"`
	WritePerm string  `json:"write_perm"`
	Display   string  `json:"display"` // SQL expression over the row alias t used as the label of references
	Order     string  `json:"-"`
	Fields    []Field `json:"fields"`
	NoCreate  bool    `json:"no_create,omitempty"`
	NoUpdate  bool    `json:"no_update,omitempty"`
	NoDelete  bool    `json:"no_delete,omitempty"`
	Archive   bool    `json:"archive,omitempty"` // delete sets archived = true
	Group     string  `json:"group"`             // menu group
	// Runtime marks an entity defined by an extension: its rows live in ext_record, its fields
	// in the row's data jsonb column.
	Runtime bool `json:"runtime,omitempty"`
	// Rules are evaluated when a row is created or changed (extensions only).
	Rules []Rule `json:"rules,omitempty"`
}

// Rule is a check on a row. Warn rules add a warning to the answer; block rules (runtime entities
// only) refuse the write. Eval receives the row's field values and reports whether the rule fires.
type Rule struct {
	Name    string                                 `json:"name"`
	Level   string                                 `json:"level"` // warn or block
	Message string                                 `json:"message"`
	Eval    func(row map[string]any) (bool, error) `json:"-"`
}

// Warning is a rule that fired on a write.
type Warning struct {
	Rule    string `json:"rule"`
	Message string `json:"message"`
}

// Clone returns a copy whose field and rule lists can be changed without touching e.
func (e *Entity) Clone() *Entity {
	c := *e
	c.Fields = append([]Field(nil), e.Fields...)
	c.Rules = append([]Rule(nil), e.Rules...)
	return &c
}

// Field returns a field by name.
func (e *Entity) Field(name string) (Field, bool) {
	for _, f := range e.Fields {
		if f.Name == name {
			return f, true
		}
	}
	return Field{}, false
}

// HasEnterprise reports whether rows carry enterprise_id.
func (e *Entity) HasEnterprise() bool { return e.Scope == "enterprise" }

var registry = map[string]*Entity{}
var order []string

// Register adds entities.
func Register(es ...*Entity) {
	for _, e := range es {
		registry[e.Name] = e
		order = append(order, e.Name)
	}
}

// Get returns an entity by name.
func Get(name string) (*Entity, bool) {
	e, ok := registry[name]
	return e, ok
}

// All returns entities in registration order.
func All() []*Entity {
	out := make([]*Entity, 0, len(order))
	for _, n := range order {
		out = append(out, registry[n])
	}
	return out
}

// Catalog is the set of entities one organization sees: the static ones, possibly extended.
// A catalog is never changed after it is built.
type Catalog struct {
	byName map[string]*Entity
	order  []string
}

// NewCatalog builds a catalog from entities in menu order.
func NewCatalog(es []*Entity) *Catalog {
	c := &Catalog{byName: map[string]*Entity{}}
	for _, e := range es {
		c.byName[e.Name] = e
		c.order = append(c.order, e.Name)
	}
	return c
}

// Static returns the catalog of the built-in entities.
func Static() *Catalog { return NewCatalog(All()) }

// Get returns an entity by name.
func (c *Catalog) Get(name string) (*Entity, bool) {
	e, ok := c.byName[name]
	return e, ok
}

// All returns the entities in order.
func (c *Catalog) All() []*Entity {
	out := make([]*Entity, 0, len(c.order))
	for _, n := range c.order {
		out = append(out, c.byName[n])
	}
	return out
}
