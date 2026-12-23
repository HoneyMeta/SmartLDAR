package ext

import (
	"regexp"
	"strings"

	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/meta"
)

// What extensions may touch is decided here, on the server, never by a prompt or by the
// Sensitive marks of the static definitions.

// namePattern is the name of every extension item.
var namePattern = regexp.MustCompile(`^x_[a-z][a-z0-9_]{0,30}$`)

// extensible are the built-in entities that may get extension fields. Groups, points and repairs
// have other write paths (ldar service, mobile upload, import) and are not open in M4; detections,
// instrument checks, background records, emission runs, the audit chain and AI drafts never are.
var extensible = map[string]bool{"enterprise": true, "unit": true, "area": true, "equipment": true,
	"pipeline": true, "material": true, "instrument": true}

// noRequired are entities whose rows are also created by other paths, so a required extension
// field would break them.
var noRequired = map[string]string{"area": "台账导入会直接建区域，区域上不能有必填扩展字段"}

// refTargets are the entities a runtime entity may reference: archivable, never deleted.
var refTargets = map[string]bool{"unit": true, "area": true, "equipment": true, "pipeline": true}

// fieldTypes are the types of extension fields; runtime entities may also have meta.Ref.
var fieldTypes = map[string]bool{meta.Text: true, meta.LongText: true, meta.Int: true, meta.Num: true,
	meta.Bool: true, meta.Date: true, meta.Enum: true}

// forbiddenFields are fields rules may not reference, besides every field marked Sensitive
// (decisions and deadlines).
var forbiddenFields = map[string][]string{
	"instrument": {"calibrated_on", "calibration_due", "certificate", "serial"},
	"enterprise": {"industry", "key_region", "local_standards", "performance_grade", "tax_rate"},
	"unit":       {"standard", "accounting_industry"},
}

// ruleForbidden reports whether a rule on entity e may not reference field f.
func ruleForbidden(e *meta.Entity, f meta.Field) bool {
	if f.Sensitive {
		return true
	}
	for _, n := range forbiddenFields[e.Name] {
		if n == f.Name {
			return true
		}
	}
	return false
}

// Permissions a runtime entity may require. No admin.* and no ai.approve.
var (
	readPerms  = map[string]bool{auth.PermLedgerRead: true, auth.PermDetectRead: true}
	writePerms = map[string]bool{auth.PermLedgerWrite: true}
)

// statutory are terms labels may not use: extension data never is a statutory value, and a label
// must not make it look like one. Matched case-insensitively.
var statutory = []string{
	"检测值", "示值", "本底值", "泄漏认定", "认定浓度", "泄漏率", "排放量", "排放速率", "排放核算", "核算结果",
	"税额", "环保税", "应纳税", "修复期限", "修复时限", "维修时限", "延迟修复", "法定", "合规结论",
	"leak value", "leak definition", "leak rate", "emission", "tax", "repair deadline", "statutory",
}

func statutoryTerm(s string) string {
	l := strings.ToLower(s)
	for _, t := range statutory {
		if strings.Contains(l, t) {
			return t
		}
	}
	return ""
}

// unreachable are tables reports can never reach (documented; there is no path to them).
var unreachable = []string{"app_user", "app_session", "setting", "org_setting", "audit_log", "ai_turn", "device",
	"ai_draft", "ext_changeset", "ext_item", "ext_active"}

// rel is a many-to-one reference a report may follow.
type rel struct {
	col    string
	target string
}

// source is an entity reports may read.
type source struct {
	name   string
	table  string
	scope  string // enterprise, org, or self (the enterprise table)
	fixed  string // condition the DSL cannot turn off, over the alias written as %[1]s
	perm   string
	cols   map[string]string // readable built-in columns and their meta types
	rels   map[string]rel
	ext    bool   // has extension fields
	entity string // static entity for labels and display
}

var sources = map[string]*source{}

func addSource(name, scope, fixed string, cols []string, extra map[string]string, rels map[string]rel) {
	e, _ := meta.Get(name)
	s := &source{name: name, table: e.Table, scope: scope, fixed: fixed, perm: e.ReadPerm, cols: map[string]string{},
		rels: rels, ext: extensible[name], entity: name}
	for _, c := range cols {
		f, ok := e.Field(c)
		if !ok {
			panic("ext: unknown column " + name + "." + c)
		}
		s.cols[c] = f.Type
	}
	for c, t := range extra {
		s.cols[c] = t
	}
	if s.rels == nil {
		s.rels = map[string]rel{}
	}
	if scope == "enterprise" {
		s.rels["enterprise"] = rel{"enterprise_id", "enterprise"}
	}
	sources[name] = s
}

func init() {
	notArchived := "NOT %[1]s.archived"
	addSource("repair", "enterprise", "%[1]s.status <> 'cancelled'",
		[]string{"point_id", "found_at", "first_attempt_due", "repair_due", "status", "delayed", "delay_status", "repaired_at", "rule_ref"},
		map[string]string{"closed_at": meta.DateTime}, map[string]rel{"point": {"point_id", "point"}})
	addSource("detection", "enterprise", "NOT %[1]s.voided",
		[]string{"point_id", "kind", "started_at", "ended_at", "detector_name", "instrument_model", "instrument_serial", "reading",
			"response_factor", "background", "sv", "leak_threshold", "is_leak", "source_level", "rule_ref", "counts_for_emission"},
		map[string]string{"method": meta.Text}, map[string]rel{"point": {"point_id", "point"}})
	addSource("point", "enterprise", "",
		[]string{"unit_id", "group_id", "material_id", "code", "component", "medium", "size_mm", "insulated", "accessible", "exempt_reason", "controlled",
			"special", "in_service_from", "removed", "removed_on", "origin", "created_at"},
		nil, map[string]rel{"unit": {"unit_id", "unit"}, "group": {"group_id", "point_group"}, "material": {"material_id", "material"}})
	addSource("point_group", "enterprise", notArchived,
		[]string{"unit_id", "area_id", "code", "tag_no", "locate_equipment", "process_desc", "created_at"},
		nil, map[string]rel{"unit": {"unit_id", "unit"}, "area": {"area_id", "area"}, "material": {"material_id", "material"}, "pipeline": {"pipeline_id", "pipeline"}})
	addSource("detect_task", "enterprise", "",
		[]string{"unit_id", "area_id", "name", "kind", "due_on", "status"},
		nil, map[string]rel{"unit": {"unit_id", "unit"}, "area": {"area_id", "area"}})
	addSource("unit", "enterprise", notArchived,
		[]string{"code", "name", "unit_type", "accounting_industry", "standard", "commissioned_on", "status", "created_at"}, nil, nil)
	addSource("area", "enterprise", notArchived, []string{"unit_id", "code", "name", "created_at"}, nil, map[string]rel{"unit": {"unit_id", "unit"}})
	addSource("equipment", "enterprise", notArchived, []string{"unit_id", "tag", "name", "kind", "created_at"}, nil, map[string]rel{"unit": {"unit_id", "unit"}})
	addSource("pipeline", "enterprise", notArchived, []string{"unit_id", "line_no", "size_mm", "controlled", "exempt_reason", "created_at"},
		nil, map[string]rel{"unit": {"unit_id", "unit"}, "material": {"material_id", "material"}})
	addSource("material", "enterprise", notArchived,
		[]string{"name", "state", "temperature_c", "wf_toc", "wf_ch4", "voc_content", "vapor_kpa", "low_hap", "source", "controlled", "created_at"}, nil, nil)
	addSource("enterprise", "self", notArchived,
		[]string{"name", "credit_code", "industry", "province", "city", "key_region", "performance_grade", "created_at"}, nil, nil)
	addSource("instrument", "org", "",
		[]string{"model", "serial", "detector_type", "manufacturer", "driver", "calibrated_on", "calibration_due", "certificate", "status", "created_at"}, nil, nil)
}
