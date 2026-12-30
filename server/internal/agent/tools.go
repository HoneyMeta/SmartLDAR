package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/ldar"
)

// JSON-schema helpers.
type props map[string]any

func object(p props, required ...string) map[string]any {
	o := map[string]any{"type": "object", "properties": map[string]any(p), "additionalProperties": false}
	if len(required) > 0 {
		o["required"] = required
	}
	return o
}
func str(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }
func boolean(desc string) map[string]any {
	return map[string]any{"type": "boolean", "description": desc}
}
func integer(desc string, min, max int) map[string]any {
	return map[string]any{"type": "integer", "description": desc, "minimum": min, "maximum": max}
}
func number(desc string, min, max float64) map[string]any {
	return map[string]any{"type": "number", "description": desc, "minimum": min, "maximum": max}
}
func enum(desc string, vals ...string) map[string]any {
	return map[string]any{"type": "string", "description": desc, "enum": vals}
}

var componentCodes = []string{"pump", "compressor", "agitator", "valve", "relief", "sampling", "open_ended", "flange", "connector", "other"}

// pages the assistant may point to.
var pages = map[string]Link{
	"dashboard": {"工作台", "/"}, "groups": {"群组与标点", "/groups"}, "plans": {"检测计划", "/plans"}, "repairs": {"维修任务", "/repairs"},
	"qc": {"仪器检查与本底", "/qc"}, "selfcheck": {"合规自查", "/selfcheck"}, "emission": {"排放核算", "/emission"}, "estimate": {"排放量试算", "/estimate"}, "leaks": {"泄漏分析", "/leaks"},
	"reports": {"报告与导出", "/reports"},
	"drafts":  {"AI 待批", "/ai/drafts"}, "workers": {"数字员工", "/ai/workers"}, "kb": {"法规知识库", "/ai/kb"}, "detections": {"检测记录", "/e/detection"},
	"points": {"密封点", "/e/point"}, "instruments": {"检测仪器", "/e/instrument"}, "users": {"账号与角色", "/admin/users"},
	"audit": {"审计日志", "/admin/audit"}, "settings": {"系统设置", "/admin/settings"},
}

func pageKeys() []string {
	keys := make([]string, 0, len(pages))
	for k := range pages {
		keys = append(keys, k)
	}
	return keys
}

func (g *Agent) readTools() []*Tool {
	yearParam := props{"year": integer("年度，默认今年", 2000, 2100)}
	return []*Tool{
		{Name: "search_regulations", Title: "查法规条款", Level: "L0", Perm: auth.PermAIUse,
			Description: "检索法规知识库（排放标准、HJ 1230 及修改单、环保税办法、本单位上传的资料），返回带标准号和条款号的条目，每条有编号 n。回答法规问题前先调用。",
			Params:      object(props{"query": str("检索词，例如“GB 31570 泄漏认定浓度”“不可达密封点认定”")}, "query"), Run: g.searchRegulations},
		{Name: "find_points", Title: "查密封点", Worker: "archivist", Level: "L0", Perm: auth.PermLedgerRead,
			Description: "按编号、群组编号、标签号或装置名查密封点，可筛选类型、泄漏未修复、不可达。返回总数和最多 limit 条。",
			Params: object(props{"query": str("编号、群组编号、标签号或装置名的一部分，可为空"), "component": enum("密封点类型", componentCodes...),
				"leaking": boolean("只看泄漏未修复的点"), "inaccessible": boolean("只看不可达点"), "limit": integer("最多返回条数，默认 20", 1, 50)}),
			Run: g.findPoints},
		{Name: "open_repairs", Title: "查维修任务", Worker: "dispatcher", Level: "L0", Perm: auth.PermDetectRead,
			Description: "列出未关闭的泄漏维修任务：密封点、发现时间、首次维修时限、修复时限、是否超期、是否延迟修复。",
			Params:      object(props{"overdue_only": boolean("只看已超过修复时限的"), "due_within_days": integer("只看这么多天内到期的", 0, 90)}),
			Run:         g.openRepairs},
		{Name: "survey_tasks", Title: "查检测任务", Worker: "dispatcher", Level: "L0", Perm: auth.PermDetectRead,
			Description: "列出未完成的检测任务及进度（已检点数/应检点数）、截止日期、是否逾期。",
			Params:      object(props{"overdue_only": boolean("只看已逾期的")}), Run: g.surveyTasks},
		{Name: "overview", Title: "工作台概况", Level: "L0", Perm: auth.PermLedgerRead,
			Description: "当前企业（或全部企业）的概况：受控密封点数、不可达数、今年检测点次和泄漏数、泄漏率、待修复和超期数、未完成任务。",
			Params:      object(props{}), Run: g.overview},
		{Name: "year_statistics", Title: "年度统计（表 D.3）", Worker: "accountant", Level: "L0", Perm: auth.PermLedgerRead,
			Description: "某企业某年度按装置的 LDAR 统计（HJ 1230 表 D.3）：受控点数、检测点次、泄漏点次、≥10000 点次、平均泄漏率、严重泄漏率、修复、延迟修复、年排放量；以及按密封点类型的统计。需要已选定企业。",
			Params:      object(yearParam), Run: g.yearStatistics},
		{Name: "self_check", Title: "合规自查", Worker: "qc", Level: "L0", Perm: auth.PermDetectRead,
			Description: "某企业某年度的合规自查：各规则命中数、不满足相关方程法条件而按平均系数法核算的点、过程类提示（检测间隔过短、照片复用、超期未修）。需要已选定企业。",
			Params:      object(yearParam), Run: g.selfCheck},
		{Name: "emission_summary", Title: "排放核算结果", Worker: "accountant", Level: "L0", Perm: auth.PermDetectRead,
			Description: "某企业某年度最近一次排放核算：合计、三部分构成、按装置、按类型、排放最大的密封点。需要已选定企业。",
			Params:      object(yearParam), Run: g.emissionSummary},
		{Name: "leak_analysis", Title: "泄漏分析", Worker: "qc", Level: "L0", Perm: auth.PermDetectRead,
			Description: "回看最近几年的泄漏规律：按季度、密封点类型、装置的检测点次和泄漏点次，修好后又漏的密封点清单，修复是否按期，各种维修方法修好后再次泄漏的情况。",
			Params:      object(props{"years": integer("回看几年，默认 1", 1, 5)}), Run: g.leakAnalysis},
		{Name: "estimate_emission", Title: "排放量试算", Worker: "accountant", Level: "L0", Perm: auth.PermEmissionRun,
			Description: "只凭密封点数量试算年排放量和环保税范围，不需要台账，结果不保存。数量和检测值只能用用户给出的数，用户没说的不要替他假设，先问清楚。没有检测值的按平均排放系数法，有检测值的按相关方程法。",
			Params: object(props{"industry": enum("核算行业：refining 石油炼制，other 其他行业", "refining", "other"), "hours": number("一年接触工艺介质的小时数，默认 8760", 1, 8784),
				"methane_pct": number("物料中甲烷质量分数（%），默认 0", 0, 100), "tax_rate": number("当地税额标准，元/污染当量；不知道就不填，按 8～12 元给范围", 8, 12),
				"rows": map[string]any{"type": "array", "description": "各类密封点", "maxItems": 100, "items": object(props{"component": enum("密封点类型", componentCodes...),
					"medium": enum("物料状态：gas 气体，light_liquid 轻液，heavy_liquid 重液", "gas", "light_liquid", "heavy_liquid"), "count": integer("数量", 0, 1000000),
					"sv": number("这些点的检测值 μmol/mol；没有就不填", 0, 1000000)}, "component", "medium", "count")}}, "industry", "rows"), Run: g.estimateEmission},
		{Name: "instruments", Title: "仪器与质控", Worker: "qc", Level: "L0", Perm: auth.PermDetectRead,
			Description: "检测仪器清单：型号、编号、检定/校准有效期、最近一次仪器检查结果。",
			Params:      object(props{}), Run: g.instruments},
		{Name: "open_page", Title: "打开页面", Level: "L0",
			Description: "给用户一个页面链接（用户要去操作时用）。",
			Params:      object(props{"page": enum("页面", pageKeys()...)}, "page"), Run: g.openPage},
	}
}

func parse(args json.RawMessage, v any) error {
	if err := json.Unmarshal(args, v); err != nil {
		return app.Fail("args", "参数格式不对")
	}
	return nil
}

func (g *Agent) searchRegulations(ctx context.Context, p *auth.Principal, c Context, args json.RawMessage) (*Result, error) {
	var in struct {
		Query string `json:"query"`
	}
	if err := parse(args, &in); err != nil {
		return nil, err
	}
	hits, err := g.KB.Search(ctx, p.OrgID, in.Query, 6)
	if err != nil {
		return nil, err
	}
	type item struct {
		N      int    `json:"n"`
		Source string `json:"source"`
		Clause string `json:"clause"`
		Title  string `json:"title"`
		Text   string `json:"text"`
	}
	items := make([]item, len(hits))
	for i, h := range hits {
		items[i] = item{N: i + 1, Source: h.Source, Clause: h.Clause, Title: h.Doc, Text: truncate(h.Text, 1500)}
	}
	note := "出处以 n 标注；条目为摘录或摘要，标准原文以官方发布文本为准。"
	if len(items) == 0 {
		note = "知识库里没有找到相关条目。"
	}
	return &Result{Data: map[string]any{"entries": items, "note": note}, Sources: hits, Links: []Link{pages["kb"]}}, nil
}

// rows runs a query that returns one jsonb column per row.
func (g *Agent) rows(ctx context.Context, sql string, args ...any) ([]map[string]any, error) {
	rs, err := g.A.DB.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rs.Close()
	out := []map[string]any{}
	for rs.Next() {
		var m map[string]any
		if err := rs.Scan(&m); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rs.Err()
}

// scope adds the user's data scope and the header enterprise for alias.
func (g *Agent) scope(p *auth.Principal, c Context, alias string, args *[]any) string {
	cond := ldar.ScopeSQL(p, alias, args)
	if c.Enterprise != "" {
		*args = append(*args, c.Enterprise)
		cond += " AND " + alias + ".enterprise_id = $" + strconv.Itoa(len(*args))
	}
	return cond
}

func ph(args *[]any, v any) string {
	*args = append(*args, v)
	return "$" + strconv.Itoa(len(*args))
}

func (g *Agent) findPoints(ctx context.Context, p *auth.Principal, c Context, args json.RawMessage) (*Result, error) {
	var in struct {
		Query        string `json:"query"`
		Component    string `json:"component"`
		Leaking      bool   `json:"leaking"`
		Inaccessible bool   `json:"inaccessible"`
		Limit        int    `json:"limit"`
	}
	if err := parse(args, &in); err != nil {
		return nil, err
	}
	if in.Limit <= 0 || in.Limit > 50 {
		in.Limit = 20
	}
	a := []any{}
	where := g.scope(p, c, "p", &a) + " AND NOT p.removed"
	if q := strings.TrimSpace(in.Query); q != "" {
		x := ph(&a, "%"+q+"%")
		where += " AND (p.code ILIKE " + x + " OR g.code ILIKE " + x + " OR g.tag_no ILIKE " + x + " OR u.name ILIKE " + x + " OR u.code ILIKE " + x + ")"
	}
	if in.Component != "" {
		where += " AND p.component = " + ph(&a, in.Component)
	}
	if in.Inaccessible {
		where += " AND NOT p.accessible"
	}
	openLeak := "EXISTS (SELECT 1 FROM repair r WHERE r.point_id = p.id AND r.status NOT IN ('repaired', 'closed', 'cancelled'))"
	if in.Leaking {
		where += " AND " + openLeak
	}
	from := " FROM point p JOIN point_group g ON g.id = p.group_id JOIN unit u ON u.id = p.unit_id WHERE " + where
	var total int
	if err := g.A.DB.QueryRow(ctx, "SELECT count(*)"+from, a...).Scan(&total); err != nil {
		return nil, err
	}
	items, err := g.rows(ctx, `SELECT jsonb_build_object('code', p.code, 'group', g.code, 'group_id', g.id, 'tag_no', g.tag_no, 'unit', u.code || ' ' || u.name,
		'component', p.component, 'medium', p.medium, 'accessible', p.accessible, 'insulated', p.insulated, 'open_leak', `+openLeak+`)`+from+
		" ORDER BY p.code LIMIT "+strconv.Itoa(in.Limit), a...)
	if err != nil {
		return nil, err
	}
	var links []Link
	seen := map[string]bool{}
	for _, it := range items {
		gid := fmt.Sprint(it["group_id"])
		if !seen[gid] && len(links) < 5 {
			seen[gid] = true
			links = append(links, Link{"群组 " + fmt.Sprint(it["group"]), "/groups/" + gid})
		}
		delete(it, "group_id")
	}
	return &Result{Data: map[string]any{"total": total, "shown": len(items), "points": items}, Links: links}, nil
}

func (g *Agent) openRepairs(ctx context.Context, p *auth.Principal, c Context, args json.RawMessage) (*Result, error) {
	var in struct {
		OverdueOnly   bool `json:"overdue_only"`
		DueWithinDays *int `json:"due_within_days"`
	}
	if err := parse(args, &in); err != nil {
		return nil, err
	}
	a := []any{}
	where := g.scope(p, c, "r", &a) + " AND r.status NOT IN ('repaired', 'closed', 'cancelled')"
	if in.OverdueOnly {
		where += " AND r.repair_due < now() AND NOT r.delayed"
	}
	if in.DueWithinDays != nil {
		where += " AND r.repair_due < now() + make_interval(days => " + ph(&a, *in.DueWithinDays) + ")"
	}
	from := " FROM repair r JOIN point pt ON pt.id = r.point_id JOIN unit u ON u.id = pt.unit_id LEFT JOIN detection d ON d.id = r.detection_id WHERE " + where
	var total int
	if err := g.A.DB.QueryRow(ctx, "SELECT count(*)"+from, a...).Scan(&total); err != nil {
		return nil, err
	}
	items, err := g.rows(ctx, `SELECT jsonb_build_object('id', r.id, 'point', pt.code, 'unit', u.code || ' ' || u.name, 'component', pt.component,
		'found_at', r.found_at, 'sv', d.sv, 'first_attempt_due', r.first_attempt_due, 'repair_due', r.repair_due, 'status', r.status,
		'delayed', r.delayed, 'delay_status', r.delay_status, 'overdue', (r.repair_due < now() AND NOT r.delayed))`+from+" ORDER BY r.repair_due LIMIT 30", a...)
	if err != nil {
		return nil, err
	}
	links := []Link{pages["repairs"]}
	for i, it := range items {
		if i < 4 {
			links = append(links, Link{"维修 " + fmt.Sprint(it["point"]), "/repairs/" + fmt.Sprint(it["id"])})
		}
		delete(it, "id")
	}
	return &Result{Data: map[string]any{"total": total, "shown": len(items), "repairs": items, "now": g.A.Now().In(g.A.Loc).Format("2006-01-02 15:04")}, Links: links}, nil
}

func (g *Agent) surveyTasks(ctx context.Context, p *auth.Principal, c Context, args json.RawMessage) (*Result, error) {
	var in struct {
		OverdueOnly bool `json:"overdue_only"`
	}
	if err := parse(args, &in); err != nil {
		return nil, err
	}
	a := []any{}
	where := g.scope(p, c, "t", &a) + " AND t.status IN ('open', 'in_progress')"
	if in.OverdueOnly {
		where += " AND t.due_on < current_date"
	}
	items, err := g.rows(ctx, `SELECT jsonb_build_object('id', t.id, 'name', t.name, 'unit', u.code || ' ' || u.name, 'due_on', t.due_on, 'status', t.status,
		'points', (SELECT count(*) FROM task_point tp WHERE tp.task_id = t.id),
		'done', (SELECT count(DISTINCT d.point_id) FROM detection d WHERE d.task_id = t.id AND NOT d.voided),
		'overdue', t.due_on < current_date)
		FROM detect_task t LEFT JOIN unit u ON u.id = t.unit_id WHERE `+where+` ORDER BY t.due_on LIMIT 30`, a...)
	if err != nil {
		return nil, err
	}
	links := []Link{pages["plans"]}
	for i, it := range items {
		if i < 3 {
			links = append(links, Link{fmt.Sprint(it["name"]), "/tasks/" + fmt.Sprint(it["id"])})
		}
		delete(it, "id")
	}
	return &Result{Data: map[string]any{"tasks": items}, Links: links}, nil
}

func (g *Agent) overview(ctx context.Context, p *auth.Principal, c Context, _ json.RawMessage) (*Result, error) {
	d, err := g.L.Dashboard(ctx, p, c.Enterprise)
	if err != nil {
		return nil, err
	}
	delete(d, "monthly")
	return &Result{Data: d, Links: []Link{pages["dashboard"]}}, nil
}

func (g *Agent) year(args json.RawMessage) (int, error) {
	var in struct {
		Year int `json:"year"`
	}
	if err := parse(args, &in); err != nil {
		return 0, err
	}
	if in.Year == 0 {
		in.Year = g.A.Now().In(g.A.Loc).Year()
	}
	return in.Year, nil
}

func (g *Agent) yearStatistics(ctx context.Context, p *auth.Principal, c Context, args json.RawMessage) (*Result, error) {
	year, err := g.year(args)
	if err != nil {
		return nil, err
	}
	ent, err := g.enterprise(ctx, p, c)
	if err != nil {
		return nil, err
	}
	a, err := g.R.AnnualData(ctx, p, ent, year)
	if err != nil {
		return nil, err
	}
	return &Result{Data: map[string]any{"year": a.Year, "as_of": a.AsOf, "enterprise": a.Enterprise["name"], "units": a.Units, "total": a.Total,
		"by_component": a.Components, "open_leaks": len(a.OpenLeaks), "emission": a.Emission,
		"columns": "a 受控密封点数，b 检测点次，c 泄漏点次，d ≥10000 点次，e 多次 ≥10000，f=c/b 平均泄漏率，g=d/b 严重泄漏率"},
		Links: []Link{pages["reports"]}}, nil
}

func (g *Agent) leakAnalysis(ctx context.Context, p *auth.Principal, c Context, args json.RawMessage) (*Result, error) {
	in := struct {
		Years int `json:"years"`
	}{1}
	if err := parse(args, &in); err != nil {
		return nil, err
	}
	a, err := g.L.AnalyseLeaks(ctx, p, c.Enterprise, max(in.Years, 1))
	if err != nil {
		return nil, err
	}
	if len(a.Repeats) > 15 {
		a.Repeats = a.Repeats[:15]
	}
	if len(a.Units) > 20 {
		a.Units = a.Units[:20]
	}
	return &Result{Data: map[string]any{"analysis": a, "note": "leaks/detected 是泄漏率；repeat 是修好后又漏的密封点数；repeats 最多列 15 个，总数见 repeat_total。检测点次少的类型，泄漏率不能当规律。"}, Links: []Link{pages["leaks"]}}, nil
}

func (g *Agent) estimateEmission(_ context.Context, p *auth.Principal, _ Context, args json.RawMessage) (*Result, error) {
	var in ldar.EstimateInput
	if err := parse(args, &in); err != nil {
		return nil, err
	}
	e, err := g.L.EstimateEmission(p, in)
	if err != nil {
		return nil, err
	}
	return &Result{Data: map[string]any{"estimate": e, "note": "试算，不是申报依据。没有检测值的按平均排放系数法；用检测值的前提是检测数据满足修改单 10.1 的条件。未扣除 18 种单项物质。"}, Links: []Link{pages["estimate"]}}, nil
}

func (g *Agent) selfCheck(ctx context.Context, p *auth.Principal, c Context, args json.RawMessage) (*Result, error) {
	year, err := g.year(args)
	if err != nil {
		return nil, err
	}
	ent, err := g.enterprise(ctx, p, c)
	if err != nil {
		return nil, err
	}
	r, err := g.L.SelfCheck(ctx, p, ent, year)
	if err != nil {
		return nil, err
	}
	items, _ := r["items"].([]ldar.PointCheck)
	type brief struct {
		Code     string   `json:"code"`
		Method   string   `json:"method"`
		Findings []string `json:"findings"`
	}
	var flagged []brief
	for _, it := range items {
		if len(it.Findings) == 0 {
			continue
		}
		b := brief{Code: it.Code, Method: it.Method}
		for _, f := range it.Findings {
			b.Findings = append(b.Findings, f.Rule+" "+f.Severity+"："+f.Message)
		}
		if len(flagged) < 20 {
			flagged = append(flagged, b)
		}
	}
	return &Result{Data: map[string]any{"year": year, "points": r["points"], "summary": r["summary"], "process": r["process"],
		"flagged_points_shown": flagged, "note": r["note"]}, Links: []Link{pages["selfcheck"]}}, nil
}

func (g *Agent) emissionSummary(ctx context.Context, p *auth.Principal, c Context, args json.RawMessage) (*Result, error) {
	year, err := g.year(args)
	if err != nil {
		return nil, err
	}
	ent, err := g.enterprise(ctx, p, c)
	if err != nil {
		return nil, err
	}
	if err := g.A.CheckEnterprise(ctx, p, ent); err != nil {
		return nil, err
	}
	var runID string
	err = g.A.DB.QueryRow(ctx, `SELECT id::text FROM emission_run WHERE enterprise_id = $1 AND year = $2 ORDER BY (kind = 'annual') DESC, created_at DESC LIMIT 1`, ent, year).Scan(&runID)
	if err != nil {
		return &Result{Data: map[string]any{"year": year, "message": "这一年还没有排放核算记录，可在“排放核算”页运行"}, Links: []Link{pages["emission"]}}, nil
	}
	d, err := g.L.RunDetail(ctx, p, runID)
	if err != nil {
		return nil, err
	}
	run := map[string]any{}
	if b, ok := d["run"].(json.RawMessage); ok {
		_ = json.Unmarshal(b, &run)
	}
	top := d["top"]
	if t, ok := top.([]json.RawMessage); ok && len(t) > 10 {
		top = t[:10]
	}
	return &Result{Data: map[string]any{"year": year, "kind": run["kind"], "as_of": run["as_of"], "created_at": run["created_at"], "totals": run["totals"],
		"by_unit": run["by_unit"], "by_component": d["by_component"], "top_points": top,
		"note": "单位 kg；三部分：可达未泄漏、可达泄漏、平均排放系数法；暂估结果年终按中点法重算"},
		Links: []Link{{"排放核算", "/emission?run=" + runID}}}, nil
}

func (g *Agent) instruments(ctx context.Context, p *auth.Principal, c Context, _ json.RawMessage) (*Result, error) {
	items, err := g.rows(ctx, `SELECT jsonb_build_object('model', i.model, 'serial', i.serial, 'detector', i.detector_type, 'status', i.status,
		'calibrated_on', i.calibrated_on, 'calibration_due', i.calibration_due, 'calibration_expired', i.calibration_due < current_date,
		'last_check', (SELECT jsonb_build_object('kind', k.kind, 'checked_at', k.checked_at, 'passed', k.passed) FROM instrument_check k
			WHERE k.instrument_id = i.id AND NOT k.voided ORDER BY k.checked_at DESC LIMIT 1))
		FROM instrument i WHERE i.org_id = $1 AND i.status <> 'retired' ORDER BY i.model, i.serial`, p.OrgID)
	if err != nil {
		return nil, err
	}
	return &Result{Data: map[string]any{"instruments": items}, Links: []Link{pages["instruments"], pages["qc"]}}, nil
}

func (g *Agent) openPage(_ context.Context, _ *auth.Principal, _ Context, args json.RawMessage) (*Result, error) {
	var in struct {
		Page string `json:"page"`
	}
	if err := parse(args, &in); err != nil {
		return nil, err
	}
	l, ok := pages[in.Page]
	if !ok {
		return nil, app.Fail("page", "没有这个页面")
	}
	return &Result{Data: map[string]any{"title": l.Title, "path": l.Path}, Links: []Link{l}}, nil
}
