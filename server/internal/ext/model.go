// Package ext holds the runtime extensions of an organization: extension fields on built-in
// entities, runtime entities, rules, reports and skills (docs/design-ai-customization.md).
// Extensions are metadata only. They are proposed as change sets, checked statically, tried in a
// transaction that is rolled back, approved item by item where it matters, published as
// immutable versions and can be rolled back.
package ext

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
)

// FieldDef is an extension field, or a field of a runtime entity.
type FieldDef struct {
	Name     string   `json:"name"`
	Type     string   `json:"type"`
	Label    string   `json:"label"`
	LabelEN  string   `json:"label_en,omitempty"`
	Enum     []string `json:"enum,omitempty"`
	Ref      string   `json:"ref,omitempty"` // runtime entities only: unit, area, equipment or pipeline
	Required bool     `json:"required,omitempty"`
	List     bool     `json:"list,omitempty"`
	Search   bool     `json:"search,omitempty"`
	Help     string   `json:"help,omitempty"`
}

// EntityDef is a runtime entity. Fields are given when it is added; they are stored as field
// items of the entity.
type EntityDef struct {
	Name      string     `json:"name"`
	Label     string     `json:"label"`
	LabelEN   string     `json:"label_en,omitempty"`
	ReadPerm  string     `json:"read_perm"`
	WritePerm string     `json:"write_perm"`
	Fields    []FieldDef `json:"fields,omitempty"`
}

// RuleDef is a check evaluated when a row is created or changed.
type RuleDef struct {
	Name    string `json:"name"`
	When    string `json:"when"`  // expr expression over the row's fields; true means the rule fires
	Level   string `json:"level"` // warn, or block (runtime entities only)
	Message string `json:"message"`
}

// Filter is a condition of a report.
type Filter struct {
	Field string `json:"field"` // a column, an extension field, or a path such as point.component
	Op    string `json:"op"`
	Value any    `json:"value,omitempty"`
}

// GroupBy is a grouping of a report: a column, or an entity reached by a path.
type GroupBy struct {
	Path  string `json:"path"`
	By    string `json:"by,omitempty"` // date and time columns: year, month or day
	Label string `json:"label,omitempty"`
}

// Measure is an aggregate of a report.
type Measure struct {
	Name  string   `json:"name"`
	Agg   string   `json:"agg"`
	Field string   `json:"field,omitempty"`
	From  string   `json:"from,omitempty"` // avg_days
	To    string   `json:"to,omitempty"`   // avg_days
	Where []Filter `json:"where,omitempty"`
	Label string   `json:"label"`
}

// OrderBy orders a report by a measure or a grouping.
type OrderBy struct {
	Measure string `json:"measure,omitempty"`
	Group   string `json:"group,omitempty"` // the path of a grouping
	Desc    bool   `json:"desc,omitempty"`
}

// ReportDef is a summary table.
type ReportDef struct {
	Name     string    `json:"name"`
	Title    string    `json:"title"`
	TitleEN  string    `json:"title_en,omitempty"`
	From     string    `json:"from"`
	Where    []Filter  `json:"where,omitempty"`
	GroupBy  []GroupBy `json:"group_by,omitempty"`
	Measures []Measure `json:"measures"`
	OrderBy  []OrderBy `json:"order_by,omitempty"`
}

// SkillDef opens a published report to the assistant and MCP clients as a read-only tool.
type SkillDef struct {
	Name   string `json:"name"`
	Report string `json:"report"`
}

// Op is one operation of a change set.
type Op struct {
	Op     string     `json:"op"`
	Entity string     `json:"entity,omitempty"` // field and rule operations: the entity they extend
	Name   string     `json:"name,omitempty"`   // remove operations: the item's name
	Field  *FieldDef  `json:"field,omitempty"`
	Ent    *EntityDef `json:"entity_def,omitempty"`
	Rule   *RuleDef   `json:"rule,omitempty"`
	Report *ReportDef `json:"report,omitempty"`
	Skill  *SkillDef  `json:"skill,omitempty"`
}

// Operations.
var opNames = []string{"add_field", "update_field", "remove_field", "add_entity", "update_entity", "remove_entity",
	"add_rule", "update_rule", "remove_rule", "add_report", "update_report", "remove_report", "add_skill", "remove_skill"}

// Test creates a row (a valid baseline row overlaid with Values) and checks the outcome.
type Test struct {
	Create string         `json:"create"`
	Values map[string]any `json:"values,omitempty"`
	Expect Expect         `json:"expect"`
}

// Expect is the outcome a test wants. With nothing set the write must succeed without warnings.
type Expect struct {
	Warning string `json:"warning,omitempty"` // the write succeeds and this rule warns
	Blocked string `json:"blocked,omitempty"` // this block rule refuses the write
	Invalid bool   `json:"invalid,omitempty"` // the write is refused by validation
}

// Problem is a structured validation or trial error. Only Code, Where and Field are fed back to
// the model; Msg is for people.
type Problem struct {
	Code  string `json:"code"`
	Where string `json:"where"` // ops[3], tests[0], report x_name, …
	Field string `json:"field,omitempty"`
	Msg   string `json:"message"`
}

func (p Problem) Error() string { return p.Where + ": " + p.Msg }

func opAt(i int) string   { return fmt.Sprintf("ops[%d]", i) }
func testAt(i int) string { return fmt.Sprintf("tests[%d]", i) }

// Content is what a trial is bound to: the operations and tests of a change set.
type Content struct {
	Ops   []Op   `json:"ops"`
	Tests []Test `json:"tests"`
}

// Hash returns the content hash.
func (c Content) Hash() string {
	b, _ := json.Marshal(c)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// Limits.
const (
	maxOps            = 100
	maxTests          = 30
	maxReportsPerSet  = 10
	maxRulesPerEntity = 20
	maxFieldsPerEnt   = 50
	maxRuntimeEnts    = 20
	maxReports        = 50
	maxGroupBy        = 3
	maxMeasures       = 10
	maxInList         = 50
	maxEnumValues     = 50
	maxHops           = 3
	maxRuleSource     = 500
	maxRuleNodes      = 200
	webRows           = 1000
	skillRows         = 50
	previewRows       = 20
)
