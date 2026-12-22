package ext

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/HoneyMeta/SmartLDAR/server/internal/meta"
)

// Item is one version of a published extension item.
type Item struct {
	ID      string          `json:"id"`
	Kind    string          `json:"kind"` // field, entity, rule, report, skill
	Entity  string          `json:"entity"`
	Name    string          `json:"name"`
	Version int             `json:"version"`
	Def     json.RawMessage `json:"def"`
}

type itemKey struct{ Kind, Entity, Name string }

func (k itemKey) String() string {
	if k.Entity == "" || k.Kind == "entity" {
		return k.Kind + " " + k.Name
	}
	return k.Kind + " " + k.Entity + "." + k.Name
}

// state is a set of extensions: the published ones, possibly with a change set applied.
type state struct {
	fields   map[string][]FieldDef // extended entity (built-in or runtime) -> fields in order
	entities []*EntityDef          // runtime entities in order, without fields
	rules    map[string][]RuleDef
	reports  []*ReportDef
	skills   []*SkillDef
}

func newState() *state {
	return &state{fields: map[string][]FieldDef{}, rules: map[string][]RuleDef{}}
}

// fromItems builds the state of active items (ordered by first publication).
func fromItems(items []Item) (*state, error) {
	s := newState()
	for _, it := range items {
		var err error
		switch it.Kind {
		case "field":
			var f FieldDef
			if err = json.Unmarshal(it.Def, &f); err == nil {
				s.fields[it.Entity] = append(s.fields[it.Entity], f)
			}
		case "entity":
			var e EntityDef
			if err = json.Unmarshal(it.Def, &e); err == nil {
				e.Fields = nil
				s.entities = append(s.entities, &e)
			}
		case "rule":
			var r RuleDef
			if err = json.Unmarshal(it.Def, &r); err == nil {
				s.rules[it.Entity] = append(s.rules[it.Entity], r)
			}
		case "report":
			var r ReportDef
			if err = json.Unmarshal(it.Def, &r); err == nil {
				s.reports = append(s.reports, &r)
			}
		case "skill":
			var k SkillDef
			if err = json.Unmarshal(it.Def, &k); err == nil {
				s.skills = append(s.skills, &k)
			}
		default:
			err = fmt.Errorf("unknown kind %s", it.Kind)
		}
		if err != nil {
			return nil, fmt.Errorf("ext item %s: %w", it.ID, err)
		}
	}
	return s, nil
}

func (s *state) clone() *state {
	c := newState()
	for k, v := range s.fields {
		c.fields[k] = slices.Clone(v)
	}
	for k, v := range s.rules {
		c.rules[k] = slices.Clone(v)
	}
	for _, e := range s.entities {
		x := *e
		c.entities = append(c.entities, &x)
	}
	for _, r := range s.reports {
		x := *r
		c.reports = append(c.reports, &x)
	}
	for _, k := range s.skills {
		x := *k
		c.skills = append(c.skills, &x)
	}
	return c
}

// items lists the state as item keys and definitions, in order.
func (s *state) items() ([]itemKey, map[itemKey]json.RawMessage) {
	var keys []itemKey
	defs := map[itemKey]json.RawMessage{}
	add := func(k itemKey, v any) {
		b, _ := json.Marshal(v)
		keys = append(keys, k)
		defs[k] = b
	}
	for _, e := range s.entities {
		add(itemKey{"entity", e.Name, e.Name}, e)
	}
	ents := make([]string, 0, len(s.fields))
	for e := range s.fields {
		ents = append(ents, e)
	}
	slices.Sort(ents)
	for _, e := range ents {
		for _, f := range s.fields[e] {
			add(itemKey{"field", e, f.Name}, f)
		}
	}
	ents = ents[:0]
	for e := range s.rules {
		ents = append(ents, e)
	}
	slices.Sort(ents)
	for _, e := range ents {
		for _, r := range s.rules[e] {
			add(itemKey{"rule", e, r.Name}, r)
		}
	}
	for _, r := range s.reports {
		add(itemKey{"report", "", r.Name}, r)
	}
	for _, k := range s.skills {
		add(itemKey{"skill", "", k.Name}, k)
	}
	return keys, defs
}

func (s *state) entity(name string) *EntityDef {
	for _, e := range s.entities {
		if e.Name == name {
			return e
		}
	}
	return nil
}

func (s *state) report(name string) *ReportDef {
	for _, r := range s.reports {
		if r.Name == name {
			return r
		}
	}
	return nil
}

func (s *state) skill(name string) *SkillDef {
	for _, k := range s.skills {
		if k.Name == name {
			return k
		}
	}
	return nil
}

func fieldIndex(fs []FieldDef, name string) int {
	return slices.IndexFunc(fs, func(f FieldDef) bool { return f.Name == name })
}

func ruleIndex(rs []RuleDef, name string) int {
	return slices.IndexFunc(rs, func(r RuleDef) bool { return r.Name == name })
}

// text checks a label-like text: not empty (unless optional), short, no control characters, no
// statutory terms.
func text(s string, max int, optional bool) string {
	switch {
	case strings.TrimSpace(s) == "":
		if optional && s == "" {
			return ""
		}
		return "不能为空"
	case utf8.RuneCountInString(s) > max:
		return fmt.Sprintf("最多 %d 个字", max)
	case strings.IndexFunc(s, unicode.IsControl) >= 0:
		return "不能含换行或控制字符"
	}
	if t := statutoryTerm(s); t != "" {
		return "不能使用法定用语“" + t + "”"
	}
	return ""
}

// checkField checks a field definition for entity ent (runtime: whether ent is a runtime entity).
func checkField(where string, ent string, runtime bool, f FieldDef) []Problem {
	var ps []Problem
	bad := func(code, field, msg string) { ps = append(ps, Problem{code, where, field, msg}) }
	if !namePattern.MatchString(f.Name) {
		bad("bad_name", "name", "名字须为 x_ 开头的小写字母、数字和下划线（最多 32 个字符）")
	}
	switch {
	case f.Type == meta.Ref && runtime:
		if !refTargets[f.Ref] {
			bad("bad_ref", "ref", "只能引用装置、区域、设备、管线")
		}
	case !fieldTypes[f.Type]:
		bad("bad_type", "type", "类型只能是 text、longtext、int、num、bool、date、enum"+map[bool]string{true: "、ref", false: ""}[runtime])
	case f.Ref != "":
		bad("bad_ref", "ref", "只有引用类型的字段能有 ref")
	}
	if m := text(f.Label, 30, false); m != "" {
		bad("bad_label", "label", "中文标签"+m)
	}
	if m := text(f.LabelEN, 60, true); m != "" {
		bad("bad_label", "label_en", "英文标签"+m)
	}
	if m := text(f.Help, 200, true); m != "" {
		bad("bad_label", "help", "帮助文字"+m)
	}
	if f.Type == meta.Enum {
		if len(f.Enum) == 0 || len(f.Enum) > maxEnumValues {
			bad("bad_enum", "enum", fmt.Sprintf("枚举须有 1～%d 个取值", maxEnumValues))
		}
		seen := map[string]bool{}
		for _, v := range f.Enum {
			if m := text(v, 30, false); m != "" || seen[v] {
				bad("bad_enum", "enum", "枚举取值不能为空、重复、超过 30 字或含控制字符")
				break
			}
			seen[v] = true
		}
	} else if len(f.Enum) > 0 {
		bad("bad_enum", "enum", "只有枚举类型能有取值列表")
	}
	if f.Required && !runtime && noRequired[ent] != "" {
		bad("required_not_allowed", "required", noRequired[ent])
	}
	return ps
}

// labelClash reports whether a label repeats a built-in field's label (an extension must not
// shadow a built-in field).
func labelClash(ent string, f FieldDef) bool {
	e, ok := meta.Get(ent)
	if !ok {
		return false
	}
	for _, b := range e.Fields {
		if b.Label == f.Label || (f.LabelEN != "" && strings.EqualFold(b.LabelEN, f.LabelEN)) {
			return true
		}
	}
	return false
}

// tombstoneType returns the type a field name had in an earlier version, if any.
func tombstoneType(tomb map[itemKey]json.RawMessage, k itemKey) string {
	b, ok := tomb[k]
	if !ok {
		return ""
	}
	var f FieldDef
	_ = json.Unmarshal(b, &f)
	return f.Type
}

// apply applies operations to the state, checking each against the policy.
func (s *state) apply(ops []Op, tomb map[itemKey]json.RawMessage) []Problem {
	var ps []Problem
	if len(ops) == 0 {
		return []Problem{{"empty", "ops", "", "变更集没有任何操作"}}
	}
	if len(ops) > maxOps {
		return []Problem{{"too_many", "ops", "", fmt.Sprintf("一个变更集最多 %d 个操作", maxOps)}}
	}
	reports := 0
	for i, op := range ops {
		w := opAt(i)
		bad := func(code, field, msg string) { ps = append(ps, Problem{code, w, field, msg}) }
		// target checks the entity of a field or rule operation.
		target := func() (runtime, ok bool) {
			if extensible[op.Entity] {
				return false, true
			}
			if s.entity(op.Entity) != nil {
				return true, true
			}
			if _, static := meta.Get(op.Entity); static {
				bad("forbidden_entity", "entity", "实体“"+op.Entity+"”不开放扩展")
			} else {
				bad("unknown_entity", "entity", "实体不存在："+op.Entity)
			}
			return false, false
		}
		switch op.Op {
		case "add_field", "update_field":
			if op.Field == nil {
				bad("missing", "field", "缺少 field")
				continue
			}
			runtime, ok := target()
			if !ok {
				continue
			}
			f := *op.Field
			fs := s.fields[op.Entity]
			idx := fieldIndex(fs, f.Name)
			if op.Op == "add_field" {
				if p := checkField(w, op.Entity, runtime, f); len(p) > 0 {
					ps = append(ps, p...)
					continue
				}
				if idx >= 0 {
					bad("duplicate", "name", "字段已存在："+f.Name)
					continue
				}
				if t := tombstoneType(tomb, itemKey{"field", op.Entity, f.Name}); t != "" && t != f.Type {
					bad("tombstone_type", "name", "这个名字以前是 "+t+" 类型的字段，不能换类型复用")
					continue
				}
				if labelClash(op.Entity, f) {
					bad("label_clash", "label", "标签与内置字段相同")
					continue
				}
				if len(fs) >= maxFieldsPerEnt {
					bad("too_many", "field", fmt.Sprintf("每个实体最多 %d 个扩展字段", maxFieldsPerEnt))
					continue
				}
				s.fields[op.Entity] = append(fs, f)
				continue
			}
			if idx < 0 {
				bad("not_found", "name", "要修改的扩展字段不存在："+f.Name)
				continue
			}
			old := fs[idx]
			if f.Type != old.Type || f.Ref != old.Ref || f.Required != old.Required {
				bad("bad_update", "type", "修改只能改标签、列表显示、搜索、帮助文字和增加枚举值")
				continue
			}
			for _, v := range old.Enum {
				if !slices.Contains(f.Enum, v) {
					bad("bad_update", "enum", "不能删除枚举值："+v)
				}
			}
			if p := checkField(w, op.Entity, runtime, f); len(p) > 0 {
				ps = append(ps, p...)
				continue
			}
			s.fields[op.Entity][idx] = f
		case "remove_field":
			if _, ok := target(); !ok {
				continue
			}
			idx := fieldIndex(s.fields[op.Entity], op.Name)
			if idx < 0 {
				bad("not_found", "name", "要删除的扩展字段不存在："+op.Name)
				continue
			}
			s.fields[op.Entity] = slices.Delete(s.fields[op.Entity], idx, idx+1)
		case "add_entity", "update_entity":
			if op.Ent == nil {
				bad("missing", "entity_def", "缺少 entity_def")
				continue
			}
			e := *op.Ent
			if !namePattern.MatchString(e.Name) {
				bad("bad_name", "name", "名字须为 x_ 开头的小写字母、数字和下划线（最多 32 个字符）")
				continue
			}
			if m := text(e.Label, 20, false); m != "" {
				bad("bad_label", "label", "中文名称"+m)
				continue
			}
			if m := text(e.LabelEN, 40, true); m != "" {
				bad("bad_label", "label_en", "英文名称"+m)
				continue
			}
			if !readPerms[e.ReadPerm] {
				bad("bad_perm", "read_perm", "读权限只能是 ledger.read 或 detect.read")
				continue
			}
			if !writePerms[e.WritePerm] {
				bad("bad_perm", "write_perm", "写权限只能是 ledger.write")
				continue
			}
			old := s.entity(e.Name)
			if op.Op == "update_entity" {
				if old == nil {
					bad("not_found", "name", "要修改的实体不存在："+e.Name)
					continue
				}
				if e.ReadPerm != old.ReadPerm || e.WritePerm != old.WritePerm || len(e.Fields) > 0 {
					bad("bad_update", "read_perm", "修改实体只能改名称；字段用 add_field、update_field")
					continue
				}
				old.Label, old.LabelEN = e.Label, e.LabelEN
				continue
			}
			if old != nil {
				bad("duplicate", "name", "实体已存在："+e.Name)
				continue
			}
			if len(s.entities) >= maxRuntimeEnts {
				bad("too_many", "entity_def", fmt.Sprintf("每个单位最多 %d 个运行时实体", maxRuntimeEnts))
				continue
			}
			if len(e.Fields) == 0 || len(e.Fields) > maxFieldsPerEnt {
				bad("bad_fields", "fields", fmt.Sprintf("新实体须有 1～%d 个字段", maxFieldsPerEnt))
				continue
			}
			var fps []Problem
			seen := map[string]bool{}
			for j, f := range e.Fields {
				fw := fmt.Sprintf("%s.fields[%d]", w, j)
				fps = append(fps, checkField(fw, e.Name, true, f)...)
				if seen[f.Name] {
					fps = append(fps, Problem{"duplicate", fw, "name", "字段重名：" + f.Name})
				}
				seen[f.Name] = true
				if t := tombstoneType(tomb, itemKey{"field", e.Name, f.Name}); t != "" && t != f.Type {
					fps = append(fps, Problem{"tombstone_type", fw, "name", "这个名字以前是 " + t + " 类型的字段，不能换类型复用"})
				}
			}
			if len(fps) > 0 {
				ps = append(ps, fps...)
				continue
			}
			fields := e.Fields
			e.Fields = nil
			s.entities = append(s.entities, &e)
			s.fields[e.Name] = slices.Clone(fields)
		case "remove_entity":
			i := slices.IndexFunc(s.entities, func(e *EntityDef) bool { return e.Name == op.Name })
			if i < 0 {
				bad("not_found", "name", "要删除的实体不存在："+op.Name)
				continue
			}
			s.entities = slices.Delete(s.entities, i, i+1)
			delete(s.fields, op.Name)
			delete(s.rules, op.Name)
		case "add_rule", "update_rule":
			if op.Rule == nil {
				bad("missing", "rule", "缺少 rule")
				continue
			}
			runtime, ok := target()
			if !ok {
				continue
			}
			r := *op.Rule
			if !namePattern.MatchString(r.Name) {
				bad("bad_name", "name", "名字须为 x_ 开头的小写字母、数字和下划线（最多 32 个字符）")
				continue
			}
			if r.Level != "warn" && r.Level != "block" {
				bad("bad_level", "level", "级别只能是 warn（提醒）或 block（拦截）")
				continue
			}
			if r.Level == "block" && !runtime {
				bad("block_on_builtin", "level", "内置实体上的规则只能提醒，不能拦截")
				continue
			}
			if m := text(r.Message, 100, false); m != "" {
				bad("bad_label", "message", "提示语"+m)
				continue
			}
			rs := s.rules[op.Entity]
			idx := ruleIndex(rs, r.Name)
			if op.Op == "update_rule" {
				if idx < 0 {
					bad("not_found", "name", "要修改的规则不存在："+r.Name)
					continue
				}
				if rs[idx].When != r.When || rs[idx].Level != r.Level {
					bad("bad_update", "when", "修改规则只能改提示语；改条件请删除后新建")
					continue
				}
				s.rules[op.Entity][idx] = r
				continue
			}
			if idx >= 0 {
				bad("duplicate", "name", "规则已存在："+r.Name)
				continue
			}
			if len(rs) >= maxRulesPerEntity {
				bad("too_many", "rule", fmt.Sprintf("每个实体最多 %d 条规则", maxRulesPerEntity))
				continue
			}
			s.rules[op.Entity] = append(rs, r)
		case "remove_rule":
			if _, ok := target(); !ok {
				continue
			}
			idx := ruleIndex(s.rules[op.Entity], op.Name)
			if idx < 0 {
				bad("not_found", "name", "要删除的规则不存在："+op.Name)
				continue
			}
			s.rules[op.Entity] = slices.Delete(s.rules[op.Entity], idx, idx+1)
		case "add_report", "update_report":
			if op.Report == nil {
				bad("missing", "report", "缺少 report")
				continue
			}
			reports++
			r := *op.Report
			if !namePattern.MatchString(r.Name) {
				bad("bad_name", "name", "名字须为 x_ 开头的小写字母、数字和下划线（最多 32 个字符）")
				continue
			}
			if p := checkReportText(w, r); len(p) > 0 {
				ps = append(ps, p...)
				continue
			}
			old := s.report(r.Name)
			if op.Op == "update_report" {
				if old == nil {
					bad("not_found", "name", "要修改的报表不存在："+r.Name)
					continue
				}
				if !sameReportShape(*old, r) {
					bad("bad_update", "report", "修改报表只能改标题和标签；改口径请删除后新建")
					continue
				}
				*old = r
				continue
			}
			if old != nil {
				bad("duplicate", "name", "报表已存在："+r.Name)
				continue
			}
			if len(s.reports) >= maxReports {
				bad("too_many", "report", fmt.Sprintf("每个单位最多 %d 张报表", maxReports))
				continue
			}
			s.reports = append(s.reports, &r)
		case "remove_report":
			i := slices.IndexFunc(s.reports, func(r *ReportDef) bool { return r.Name == op.Name })
			if i < 0 {
				bad("not_found", "name", "要删除的报表不存在："+op.Name)
				continue
			}
			s.reports = slices.Delete(s.reports, i, i+1)
		case "add_skill":
			if op.Skill == nil {
				bad("missing", "skill", "缺少 skill")
				continue
			}
			k := *op.Skill
			if !namePattern.MatchString(k.Name) {
				bad("bad_name", "name", "名字须为 x_ 开头的小写字母、数字和下划线（最多 32 个字符）")
				continue
			}
			if s.skill(k.Name) != nil {
				bad("duplicate", "name", "技能已存在："+k.Name)
				continue
			}
			s.skills = append(s.skills, &k)
		case "remove_skill":
			i := slices.IndexFunc(s.skills, func(k *SkillDef) bool { return k.Name == op.Name })
			if i < 0 {
				bad("not_found", "name", "要删除的技能不存在："+op.Name)
				continue
			}
			s.skills = slices.Delete(s.skills, i, i+1)
		default:
			bad("bad_op", "op", "不支持的操作："+op.Op+"（可用："+strings.Join(opNames, "、")+"）")
		}
	}
	if reports > maxReportsPerSet {
		ps = append(ps, Problem{"too_many", "ops", "report", fmt.Sprintf("一个变更集最多 %d 张报表", maxReportsPerSet)})
	}
	return ps
}

// checkReportText checks the texts of a report.
func checkReportText(w string, r ReportDef) []Problem {
	var ps []Problem
	if m := text(r.Title, 40, false); m != "" {
		ps = append(ps, Problem{"bad_label", w, "title", "标题" + m})
	}
	if m := text(r.TitleEN, 80, true); m != "" {
		ps = append(ps, Problem{"bad_label", w, "title_en", "英文标题" + m})
	}
	for i, g := range r.GroupBy {
		if m := text(g.Label, 30, true); m != "" {
			ps = append(ps, Problem{"bad_label", w, fmt.Sprintf("group_by[%d].label", i), "标签" + m})
		}
	}
	for i, m := range r.Measures {
		if msg := text(m.Label, 30, false); msg != "" {
			ps = append(ps, Problem{"bad_label", w, fmt.Sprintf("measures[%d].label", i), "标签" + msg})
		}
	}
	return ps
}

// sameReportShape reports whether two reports differ only in title and labels.
func sameReportShape(a, b ReportDef) bool {
	strip := func(r ReportDef) string {
		r.Title, r.TitleEN = "", ""
		r.GroupBy = slices.Clone(r.GroupBy)
		for i := range r.GroupBy {
			r.GroupBy[i].Label = ""
		}
		r.Measures = slices.Clone(r.Measures)
		for i := range r.Measures {
			r.Measures[i].Label = ""
		}
		x, _ := json.Marshal(r)
		return string(x)
	}
	return strip(a) == strip(b)
}

// check validates the whole state: rules compile against the fields that exist, reports
// compile, skills name existing reports.
func (s *state) check() []Problem {
	var ps []Problem
	cat := s.catalog(false)
	for ent, rs := range s.rules {
		e, ok := cat.Get(ent)
		if !ok {
			for _, r := range rs {
				ps = append(ps, Problem{"dependency", "rule " + r.Name, "entity", "规则所在的实体不存在：" + ent})
			}
			continue
		}
		for _, r := range rs {
			if _, err := compileRule(e, r); err != nil {
				code := "rule_compile"
				var fr *forbiddenRef
				if errors.As(err, &fr) {
					code = "forbidden_field"
				}
				ps = append(ps, Problem{code, "rule " + r.Name, "when", err.Error()})
			}
		}
	}
	for _, r := range s.reports {
		if _, err := s.compileReport(r); err != nil {
			var p Problem
			if errors.As(err, &p) {
				ps = append(ps, p)
			} else {
				ps = append(ps, Problem{"report_compile", "report " + r.Name, "", err.Error()})
			}
		}
	}
	for _, k := range s.skills {
		if s.report(k.Report) == nil {
			ps = append(ps, Problem{"dependency", "skill " + k.Name, "report", "技能引用的报表不存在：" + k.Report})
		}
	}
	return ps
}

// catalog builds the entities of the state: the static ones with extension fields and rules,
// then the runtime entities. With rules false the rule programs are not compiled.
func (s *state) catalog(rules bool) *meta.Catalog {
	var out []*meta.Entity
	for _, e := range meta.All() {
		fs, rs := s.fields[e.Name], s.rules[e.Name]
		if len(fs) == 0 && len(rs) == 0 {
			out = append(out, e)
			continue
		}
		c := e.Clone()
		for _, f := range fs {
			c.Fields = append(c.Fields, metaField(f, true))
		}
		out = append(out, c)
	}
	for _, d := range s.entities {
		e := &meta.Entity{Name: d.Name, Label: d.Label, LabelEN: d.LabelEN, Scope: "enterprise", ReadPerm: d.ReadPerm,
			WritePerm: d.WritePerm, Archive: true, Runtime: true, Group: "ext"}
		e.Fields = append(e.Fields, meta.Field{Name: "enterprise_id", Type: meta.Ref, Ref: "enterprise", Label: "企业", LabelEN: "Enterprise", Required: true, List: true})
		for _, f := range s.fields[d.Name] {
			e.Fields = append(e.Fields, metaField(f, false))
		}
		e.Fields = append(e.Fields,
			meta.Field{Name: "created_by", Type: meta.Ref, Ref: "app_user", Label: "录入人", LabelEN: "Entered by", ReadOnly: true, List: true},
			meta.Field{Name: "created_at", Type: meta.DateTime, Label: "录入时间", LabelEN: "Entered", ReadOnly: true, List: true})
		out = append(out, e)
	}
	cat := meta.NewCatalog(out)
	if rules {
		for _, e := range cat.All() {
			for _, r := range s.rules[e.Name] {
				prog, err := compileRule(e, r)
				if err != nil {
					continue // check() reports it; a published rule that no longer compiles is skipped
				}
				e.Rules = append(e.Rules, meta.Rule{Name: r.Name, Level: r.Level, Message: r.Message, Eval: ruleEval(prog)})
			}
		}
	}
	return cat
}

func metaField(f FieldDef, ext bool) meta.Field {
	m := meta.Field{Name: f.Name, Type: f.Type, Label: f.Label, LabelEN: f.LabelEN, Ref: f.Ref, Required: f.Required,
		List: f.List, Search: f.Search, Help: f.Help, Ext: ext}
	if f.Type == meta.Enum {
		m.Enum = f.Enum
		if !f.Required {
			m.Enum = append([]string{""}, f.Enum...)
		}
	}
	if f.Type == meta.LongText {
		m.List = false
	}
	return m
}
