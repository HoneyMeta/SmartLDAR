package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/HoneyMeta/SmartLDAR/server/internal/agent"
	"github.com/HoneyMeta/SmartLDAR/server/internal/api"
	"github.com/HoneyMeta/SmartLDAR/server/internal/kb"
	"github.com/HoneyMeta/SmartLDAR/server/internal/ldar"
	"github.com/HoneyMeta/SmartLDAR/server/internal/meta"
	"github.com/HoneyMeta/SmartLDAR/server/internal/report"
)

// Acceptance of runtime extensions and AI customization (docs/design-ai-customization.md §9).

var extOps = map[string]string{
	"防爆合格证号": `{"title":"仪器增加防爆合格证号","ops":[
 {"op":"add_field","entity":"instrument","field":{"name":"x_ex_cert","type":"text","label":"防爆合格证号","label_en":"Ex certificate no.","list":true,"search":true}},
 {"op":"add_rule","entity":"instrument","rule":{"name":"x_ex_cert_len","when":"x_ex_cert != '' && len(x_ex_cert) < 6","level":"warn","message":"防爆合格证号位数不对"}}],
 "tests":[{"create":"instrument","values":{"x_ex_cert":"12"},"expect":{"warning":"x_ex_cert_len"}},{"create":"instrument","values":{"x_ex_cert":"EX2026001"}}]}`,
	"按区域统计": `{"title":"按区域统计本年泄漏","ops":[
 {"op":"add_report","report":{"name":"x_leaks_by_area","title":"按区域统计本年泄漏","from":"repair",
  "where":[{"field":"found_at","op":"in_period","value":"@this_year"}],
  "group_by":[{"path":"point.group.area","label":"区域"}],
  "measures":[{"name":"leaks","agg":"count_distinct","field":"point_id","label":"泄漏点数"},
   {"name":"avg_days","agg":"avg_days","from":"found_at","to":"repaired_at","label":"平均修复天数"},
   {"name":"overdue","agg":"count","where":[{"field":"status","op":"in","value":["open","attempted"]},{"field":"repair_due","op":"lt","value":"@now"},{"field":"delayed","op":"eq","value":false}],"label":"超期未修数"}],
  "order_by":[{"measure":"leaks","desc":true}]}},
 {"op":"add_skill","skill":{"name":"x_leaks_by_area","report":"x_leaks_by_area"}}]}`,
	"巡检记录": `{"title":"新建巡检记录","ops":[
 {"op":"add_entity","entity_def":{"name":"x_inspection","label":"巡检记录","label_en":"Inspections","read_perm":"ledger.read","write_perm":"ledger.write",
  "fields":[{"name":"x_date","type":"date","label":"巡检日期","required":true,"list":true},
            {"name":"x_unit","type":"ref","ref":"unit","label":"装置","list":true},
            {"name":"x_issue","type":"longtext","label":"发现问题"}]}},
 {"op":"add_rule","entity":"x_inspection","rule":{"name":"x_issue_found","when":"trim(x_issue) != ''","level":"warn","message":"巡检发现问题，请跟进"}}],
 "tests":[{"create":"x_inspection","values":{"x_issue":"法兰渗漏"},"expect":{"warning":"x_issue_found"}},{"create":"x_inspection"}]}`,
}

// extLLM keeps what the customization assistant sent to the model.
var extLLM struct {
	sync.Mutex
	bodies []string
}

// fakeCustomizer answers the customization assistant by the user's request (its first user
// message); "测试纠错" first answers with a forbidden change set and corrects it once the
// structured errors come back.
func fakeCustomizer(msgs []json.RawMessage) string {
	raw, _ := json.Marshal(msgs)
	extLLM.Lock()
	extLLM.bodies = append(extLLM.bodies, string(raw))
	extLLM.Unlock()
	var request, last string
	for _, m := range msgs {
		var x struct {
			Role    string `json:"role"`
			Content string `json:"content"`
		}
		_ = json.Unmarshal(m, &x)
		if x.Role == "user" {
			if request == "" {
				request = x.Content
			}
			last = x.Content
		}
	}
	if strings.Contains(request, "测试纠错") {
		if strings.Contains(last, "forbidden_entity") {
			return `{"title":"装置加备注","ops":[{"op":"add_field","entity":"unit","field":{"name":"x_memo","type":"text","label":"装置备注"}}]}`
		}
		return `{"title":"检测记录加备注","ops":[{"op":"add_field","entity":"detection","field":{"name":"x_memo","type":"text","label":"备注"}}]}`
	}
	for k, v := range extOps {
		if strings.Contains(request, k) {
			return v
		}
	}
	return `not json`
}

func items(m map[string]any) []map[string]any {
	var out []map[string]any
	list, _ := m["items"].([]any)
	if list == nil {
		list, _ = m["rows"].([]any)
	}
	for _, x := range list {
		out = append(out, x.(map[string]any))
	}
	return out
}

func entityMeta(c *client, name string) map[string]any {
	for _, e := range c.do("GET", "/api/meta", nil, 200)["entities"].([]any) {
		if m := e.(map[string]any); m["name"] == name {
			return m
		}
	}
	return nil
}

func fieldMeta(c *client, entity, field string) map[string]any {
	e := entityMeta(c, entity)
	if e == nil {
		return nil
	}
	for _, f := range e["fields"].([]any) {
		if m := f.(map[string]any); m["name"] == field {
			return m
		}
	}
	return nil
}

func warningRules(m map[string]any) []string {
	var out []string
	ws, _ := m["__warnings"].([]any)
	for _, w := range ws {
		out = append(out, str(w.(map[string]any), "rule"))
	}
	return out
}

// shipped runs a human change set through trial, approval and publication.
func shipped(t *testing.T, c *client, body string, ticks []int) map[string]any {
	t.Helper()
	var d map[string]any
	if err := json.Unmarshal([]byte(body), &d); err != nil {
		t.Fatal(err)
	}
	if d["title"] == nil {
		d["title"] = "人工变更"
	}
	cs := c.do("POST", "/api/ext/changesets", d, 200)
	id := str(cs, "id")
	tr := c.do("POST", "/api/ext/changesets/"+id+"/trial", nil, 200)
	if tr["ok"] != true {
		t.Fatalf("trial failed: %v", tr)
	}
	if ticks == nil {
		ticks = []int{}
	}
	c.do("POST", "/api/ext/changesets/"+id+"/approve", map[string]any{"ticks": ticks}, 200)
	return c.do("POST", "/api/ext/changesets/"+id+"/publish", nil, 200)
}

func TestExt(t *testing.T) {
	a, hs := testApp(t)
	ctx := context.Background()
	if _, err := createOrgAdmin(ctx, a, "演示检测技术有限公司", "agency", "admin", "管理员", testPW, false); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SMARTLDAR_ADMIN_PASSWORD", testPW)
	if err := seedDemo(ctx, a); err != nil {
		t.Fatal(err)
	}
	if _, err := createOrgAdmin(ctx, a, "测试企业乙", "enterprise", "admin-b", "管理员乙", testPW, false); err != nil {
		t.Fatal(err)
	}
	q1 := func(sql string, args ...any) int {
		t.Helper()
		var n int
		if err := a.DB.QueryRow(ctx, sql, args...).Scan(&n); err != nil {
			t.Fatal(sql, err)
		}
		return n
	}
	A := newClient(t, hs.URL)
	A.login("admin")
	B := newClient(t, hs.URL)
	B.login("admin-b")
	var demo string
	for _, e := range items(A.do("GET", "/api/e/enterprise", nil, 200)) {
		if e["name"] == demoEnterprise {
			demo = str(e, "id")
		}
	}
	demoUnit := str(items(A.do("GET", "/api/e/unit?f.enterprise_id="+demo, nil, 200))[0], "id")
	ent2 := str(A.do("POST", "/api/e/enterprise", map[string]any{"name": "扩展测试二厂", "industry": "other"}, 201), "id")
	unit2 := str(A.do("POST", "/api/e/unit", map[string]any{"enterprise_id": ent2, "code": "309001", "name": "二厂装置", "unit_type": "other",
		"accounting_industry": "other", "standard": "GB37822"}, 201), "id")
	entB := str(B.do("POST", "/api/e/enterprise", map[string]any{"name": "乙厂", "industry": "other"}, 201), "id")
	A.do("POST", "/api/admin/users", map[string]any{"username": "mgr-2", "display_name": "二厂经理", "roles": []string{"manager"}, "enterprise_ids": []string{ent2}, "password": testPW}, 201)
	A.do("POST", "/api/admin/users", map[string]any{"username": "client-2", "display_name": "二厂门户", "roles": []string{"client"}, "enterprise_ids": []string{ent2}, "password": testPW}, 201)
	M := newClient(t, hs.URL)
	M.login("mgr-2")
	C := newClient(t, hs.URL)
	C.login("client-2")

	// Statutory outputs before any extension, to compare later.
	year := a.Now().In(a.Loc).Year()
	annQ := fmt.Sprintf("/api/reports/annual?enterprise_id=%s&year=%d", demo, year)
	statutory := func() string {
		ann := A.do("GET", annQ, nil, 200)
		run := A.do("POST", "/api/emission/runs", map[string]any{"enterprise_id": demo, "year": year, "kind": "provisional"}, 200)
		var hash string
		if err := a.DB.QueryRow(ctx, `SELECT input_hash FROM emission_run WHERE id = $1`, str(run, "id")).Scan(&hash); err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal([]any{ann["enterprise"], ann["units"], ann["total"], ann["components"], ann["open_leaks"], ann["sources"], hash, run["totals"]})
		return string(b)
	}
	before := statutory()

	// Off by default; only administrators manage extensions (managers have ai.approve, not admin.settings).
	if fieldMeta(A, "instrument", "x_ex_cert") != nil || A.do("GET", "/api/ext", nil, 200)["enabled"] != false {
		t.Fatal("extensions must start off")
	}
	M.do("GET", "/api/ext/changesets", nil, 403)
	if proEdition {
		M.do("POST", "/api/ext/generate", map[string]any{"request": "给仪器加防爆合格证号"}, 403)
	}
	A.do("POST", "/api/ext/enabled", map[string]any{"enabled": true}, 200)

	// Example 1: extension field and warn rule, from one sentence.
	g1 := draftCS(t, A, "给仪器加一个“防爆合格证号”字段，列表里显示，位数不对时提醒")
	cs1 := g1["changeset"].(map[string]any)
	id1 := str(cs1, "id")
	if str(cs1, "status") != "trial_passed" || g1["rounds"] != 1.0 || str(cs1, "source") != draftSource {
		t.Fatalf("example 1: %v", g1)
	}
	A.do("POST", "/api/ext/changesets/"+id1+"/approve", map[string]any{"ticks": []int{}}, 200)
	A.do("POST", "/api/ext/changesets/"+id1+"/publish", nil, 200)
	if fieldMeta(A, "instrument", "x_ex_cert") == nil {
		t.Fatal("x_ex_cert not published")
	}
	if fieldMeta(B, "instrument", "x_ex_cert") != nil {
		t.Fatal("organization B sees A's extension field")
	}
	in1 := A.do("POST", "/api/e/instrument", map[string]any{"model": "TVA", "serial": "EXT-1", "detector_type": "FID", "x_ex_cert": "12"}, 201)
	if w := warningRules(in1); len(w) != 1 || w[0] != "x_ex_cert_len" || in1["x_ex_cert"] != "12" {
		t.Fatal("warn rule", in1)
	}
	in2 := A.do("POST", "/api/e/instrument", map[string]any{"model": "TVA", "serial": "EXT-2", "detector_type": "FID", "x_ex_cert": "EX2026001"}, 201)
	if len(warningRules(in2)) != 0 {
		t.Fatal("unexpected warning", in2)
	}
	if l := A.do("GET", "/api/e/instrument?f.x_ex_cert=12", nil, 200); l["total"] != 1.0 {
		t.Fatal("filter on extension field", l)
	}
	if l := A.do("GET", "/api/e/instrument?q=EX2026", nil, 200); l["total"] != 1.0 {
		t.Fatal("search on extension field", l)
	}
	if A.do("GET", "/api/e/instrument/"+str(in1, "id"), nil, 200)["custom"] != nil {
		t.Fatal("the raw custom column is never returned")
	}

	// Example 2: report and skill. Opening a skill needs its own tick.
	g2 := draftCS(t, A, "按区域统计本年泄漏点数、平均修复天数、超期未修数，并开放给助手")
	cs2 := g2["changeset"].(map[string]any)
	id2 := str(cs2, "id")
	if str(cs2, "status") != "trial_passed" || fmt.Sprint(cs2["need_ticks"]) != "[1]" {
		t.Fatalf("example 2: %v", g2)
	}
	if pv := g2["trial"].(map[string]any)["previews"].(map[string]any)["x_leaks_by_area"]; pv == nil {
		t.Fatal("report preview missing", g2["trial"])
	}
	A.do("POST", "/api/ext/changesets/"+id2+"/approve", map[string]any{"ticks": []int{}}, 400)
	A.do("POST", "/api/ext/changesets/"+id2+"/approve", map[string]any{"ticks": []int{1}}, 200)
	A.do("POST", "/api/ext/changesets/"+id2+"/publish", nil, 200)
	rep := A.do("GET", "/api/ext/reports/x_leaks_by_area", nil, 200)
	if rep["note"] == nil || len(rep["columns"].([]any)) != 4 {
		t.Fatal("report", rep)
	}
	sum := 0
	for _, r := range items(rep) {
		sum += int(r["c1"].(float64))
	}
	yearStart := time.Date(year, 1, 1, 0, 0, 0, 0, a.Loc)
	want := q1(`SELECT count(DISTINCT r.point_id) FROM repair r JOIN enterprise e ON e.id = r.enterprise_id JOIN org o ON o.id = e.org_id
		WHERE e.name = $1 AND r.status <> 'cancelled' AND r.found_at >= $2 AND r.found_at < $3`, demoEnterprise, yearStart, yearStart.AddDate(1, 0, 0))
	if sum != want || want == 0 {
		t.Fatalf("leaks by area: report %d, SQL %d", sum, want)
	}
	// A user who sees only the second enterprise gets nothing of the demo enterprise.
	if r := M.do("GET", "/api/ext/reports/x_leaks_by_area", nil, 200); len(items(r)) != 0 {
		t.Fatal("scoped user sees other enterprises", r)
	}
	M.do("GET", "/api/ext/reports/x_leaks_by_area?enterprise_id="+demo, nil, 404)
	// The skill: listed and callable for A, unknown for B (also over MCP).
	hasSkill := func(c *client) bool {
		for _, s := range items(c.do("GET", "/api/ai/skills", nil, 200)) {
			if s["name"] == "x_leaks_by_area" {
				return true
			}
		}
		return false
	}
	if !hasSkill(A) || hasSkill(B) {
		t.Fatal("skill visibility")
	}
	sk := A.do("POST", "/api/ai/skills/x_leaks_by_area/run", map[string]any{"enterprise_id": demo}, 200)
	if rows := sk["data"].(map[string]any)["rows"].([]any); len(rows) == 0 {
		t.Fatal("skill run", sk)
	}
	// The customizer is a digital employee: its published change sets and its skills (commercial).
	custom := !proEdition
	for _, x := range A.do("GET", "/api/ai/workers", nil, 200)["workers"].([]any) {
		m := x.(map[string]any)
		if m["key"] != "customizer" {
			continue
		}
		custom = m["applied"] == 2.0 && len(m["skills"].([]any)) == 1 && m["skills"].([]any)[0].(map[string]any)["name"] == "x_leaks_by_area"
	}
	if !custom {
		t.Fatal("customizer stats")
	}
	B.do("POST", "/api/ai/skills/x_leaks_by_area/run", map[string]any{}, 404)
	B.do("GET", "/api/ext/reports/x_leaks_by_area", nil, 404)
	tk := B.do("POST", "/api/auth/tokens", map[string]any{"name": "MCP", "password": testPW, "days": 1}, 201)
	mc := newClient(t, hs.URL)
	mc.csrf, mc.bearer = false, str(tk, "token")
	for _, x := range mc.do("POST", "/api/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/list"}, 200)["result"].(map[string]any)["tools"].([]any) {
		if x.(map[string]any)["name"] == "x_leaks_by_area" {
			t.Fatal("B lists A's skill over MCP")
		}
	}
	if e, _ := mc.do("POST", "/api/mcp", map[string]any{"jsonrpc": "2.0", "id": 2, "method": "tools/call", "params": map[string]any{"name": "x_leaks_by_area"}}, 200)["error"].(map[string]any); e == nil || e["code"] != -32602.0 {
		t.Fatal("B calls A's skill over MCP", e)
	}

	// Example 3: runtime entity with a reference and a warn rule.
	g3 := draftCS(t, A, "新建巡检记录：日期、装置、发现问题；发现问题不为空时提醒")
	cs3 := g3["changeset"].(map[string]any)
	id3 := str(cs3, "id")
	if str(cs3, "status") != "trial_passed" || len(cs3["notes"].([]any)) == 0 {
		t.Fatalf("example 3: %v", g3)
	}
	A.do("POST", "/api/ext/changesets/"+id3+"/approve", map[string]any{"ticks": []int{}}, 200)
	A.do("POST", "/api/ext/changesets/"+id3+"/publish", nil, 200)
	if m := entityMeta(A, "x_inspection"); m == nil || m["group"] != "ext" || m["runtime"] != true {
		t.Fatal("runtime entity", m)
	}
	A.do("POST", "/api/e/x_inspection", map[string]any{"enterprise_id": demo, "x_date": "2026-12-01", "x_unit": unit2, "x_issue": "法兰渗漏"}, 400)
	A.do("POST", "/api/e/x_inspection", map[string]any{"enterprise_id": demo, "x_unit": demoUnit}, 400) // x_date required
	r1 := A.do("POST", "/api/e/x_inspection", map[string]any{"enterprise_id": demo, "x_date": "2026-12-01", "x_unit": demoUnit, "x_issue": "法兰渗漏"}, 201)
	if w := warningRules(r1); len(w) != 1 || w[0] != "x_issue_found" || str(r1, "x_unit__label") == "" || str(r1, "created_by__label") != "管理员" {
		t.Fatal("runtime row", r1)
	}
	r2 := A.do("POST", "/api/e/x_inspection", map[string]any{"enterprise_id": ent2, "x_date": "2026-12-02", "x_unit": unit2}, 201)
	if len(warningRules(r2)) != 0 {
		t.Fatal("no issue, no warning", r2)
	}
	A.do("PATCH", "/api/e/x_inspection/"+str(r2, "id"), map[string]any{"x_issue": "保温层破损"}, 200)
	if l := A.do("GET", "/api/e/x_inspection", nil, 200); l["total"] != 2.0 {
		t.Fatal("list", l)
	}
	if l := C.do("GET", "/api/e/x_inspection", nil, 200); l["total"] != 1.0 || str(items(l)[0], "enterprise_id") != ent2 {
		t.Fatal("portal user scope", l)
	}
	C.do("POST", "/api/e/x_inspection", map[string]any{"enterprise_id": ent2, "x_date": "2026-12-03"}, 403)
	B.do("GET", "/api/e/x_inspection", nil, 404)

	// Organization B builds its own x_inspection by hand, without the model.
	usage := func() int { return q1(`SELECT count(*) FROM ai_usage`) }
	u0 := usage()
	B.do("POST", "/api/ext/enabled", map[string]any{"enabled": true}, 200)
	shipped(t, B, `{"title":"乙的巡检","ops":[{"op":"add_entity","entity_def":{"name":"x_inspection","label":"乙巡检","read_perm":"ledger.read","write_perm":"ledger.write",
		"fields":[{"name":"x_note","type":"text","label":"备注"}]}}]}`, nil)
	B.do("POST", "/api/e/x_inspection", map[string]any{"enterprise_id": entB, "x_note": "乙"}, 201)
	if l := B.do("GET", "/api/e/x_inspection", nil, 200); l["total"] != 1.0 {
		t.Fatal("B list", l)
	}
	if l := A.do("GET", "/api/e/x_inspection", nil, 200); l["total"] != 2.0 {
		t.Fatal("A list after B", l)
	}
	if usage() != u0 {
		t.Fatal("a human change set called the model")
	}

	// Rollback only the latest publication; data stays and comes back with a new publication.
	A.do("POST", "/api/ext/changesets/"+id1+"/rollback", nil, 400)
	A.do("POST", "/api/ext/changesets/"+id3+"/rollback", nil, 200)
	A.do("GET", "/api/e/x_inspection", nil, 404)
	if n := q1(`SELECT count(*) FROM ext_record WHERE entity = 'x_inspection' AND org_id = (SELECT org_id FROM enterprise WHERE id = $1)`, demo); n != 2 {
		t.Fatal("rollback must keep the data", n)
	}
	ops3, _ := json.Marshal(map[string]any{"title": "再次发布巡检记录", "ops": cs3["ops"], "tests": cs3["tests"]})
	shipped(t, A, string(ops3), nil)
	if l := A.do("GET", "/api/e/x_inspection", nil, 200); l["total"] != 2.0 {
		t.Fatal("data back after republishing", l)
	}

	// Updating a label and rolling it back restores the old definition.
	upd := shipped(t, A, `{"ops":[{"op":"update_field","entity":"instrument","field":{"name":"x_ex_cert","type":"text","label":"防爆证号","list":true,"search":true}}]}`, nil)
	if str(fieldMeta(A, "instrument", "x_ex_cert"), "label") != "防爆证号" {
		t.Fatal("update not published")
	}
	A.do("POST", "/api/ext/changesets/"+str(upd, "id")+"/rollback", nil, 200)
	if str(fieldMeta(A, "instrument", "x_ex_cert"), "label") != "防爆合格证号" {
		t.Fatal("rollback did not restore the label")
	}

	// A trial is bound to the generation: after another publication it must run again.
	mk := func(body string) string {
		var d map[string]any
		_ = json.Unmarshal([]byte(body), &d)
		return str(A.do("POST", "/api/ext/changesets", d, 200), "id")
	}
	c5 := mk(`{"title":"甲","ops":[{"op":"add_field","entity":"unit","field":{"name":"x_a","type":"text","label":"甲"}}]}`)
	c6 := mk(`{"title":"乙","ops":[{"op":"add_field","entity":"unit","field":{"name":"x_b","type":"text","label":"乙"}}]}`)
	A.do("POST", "/api/ext/changesets/"+c5+"/trial", nil, 200)
	A.do("POST", "/api/ext/changesets/"+c6+"/trial", nil, 200)
	A.do("POST", "/api/ext/changesets/"+c5+"/approve", map[string]any{"ticks": []int{}}, 200)
	A.do("POST", "/api/ext/changesets/"+c5+"/publish", nil, 200)
	A.do("POST", "/api/ext/changesets/"+c6+"/approve", map[string]any{"ticks": []int{}}, 400)
	A.do("POST", "/api/ext/changesets/"+c6+"/trial", nil, 200)
	A.do("POST", "/api/ext/changesets/"+c6+"/approve", map[string]any{"ticks": []int{}}, 200)
	// … and so is any edit.
	A.do("PUT", "/api/ext/changesets/"+c6, map[string]any{"title": "乙", "ops": []any{map[string]any{"op": "add_field", "entity": "unit",
		"field": map[string]any{"name": "x_b", "type": "text", "label": "乙改"}}}}, 200)
	A.do("POST", "/api/ext/changesets/"+c6+"/publish", nil, 400)
	A.do("POST", "/api/ext/changesets/"+c6+"/approve", map[string]any{"ticks": []int{}}, 400)

	// Forbidden zones are refused before any trial.
	c8 := mk(`{"title":"禁区","ops":[{"op":"add_field","entity":"detection","field":{"name":"x_memo","type":"text","label":"备注"}}]}`)
	if p := A.do("GET", "/api/ext/changesets/"+c8, nil, 200)["problems"].([]any); len(p) == 0 || str(p[0].(map[string]any), "code") != "forbidden_entity" {
		t.Fatal("forbidden zone", p)
	}
	if tr := A.do("POST", "/api/ext/changesets/"+c8+"/trial", nil, 200); tr["ok"] != false {
		t.Fatal("forbidden trial passed", tr)
	}

	// The model gets only structured errors back, and corrects in a second round (commercial).
	if proEdition {
		extFeedbackRound(t, A)
	}

	// Sandbox: a trial leaves every table as it was, except the trial's own audit entry, and it
	// does not need the global audit lock (held here by someone else).
	c10 := mk(`{"title":"沙箱","ops":[{"op":"add_field","entity":"instrument","field":{"name":"x_c","type":"int","label":"丙","required":true}},
		{"op":"add_entity","entity_def":{"name":"x_log","label":"日志","read_perm":"ledger.read","write_perm":"ledger.write","fields":[{"name":"x_t","type":"text","label":"内容","required":true},{"name":"x_area","type":"ref","ref":"area","label":"区域"}]}},
		{"op":"add_rule","entity":"x_log","rule":{"name":"x_t_short","when":"len(x_t) < 3","level":"block","message":"太短"}}],
		"tests":[{"create":"x_log","values":{"x_t":"ab"},"expect":{"blocked":"x_t_short"}},{"create":"x_log","values":{"x_t":"abcd"}},{"create":"instrument","values":{"x_c":"x"},"expect":{"invalid":true}}]}`)
	counts := func() string {
		var out []string
		for _, tb := range []string{"enterprise", "unit", "area", "instrument", "ext_record", "ext_item", "ext_active"} {
			out = append(out, fmt.Sprint(q1(`SELECT count(*) FROM `+tb)))
		}
		return strings.Join(out, ",")
	}
	var head string
	_ = a.DB.QueryRow(ctx, `SELECT hash FROM audit_log ORDER BY seq DESC LIMIT 1`).Scan(&head)
	c0 := counts()
	lock, err := a.DB.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := lock.Exec(ctx, `SELECT pg_advisory_xact_lock(727002)`); err != nil {
		t.Fatal(err)
	}
	done := make(chan map[string]any, 1)
	go func() { done <- A.do("POST", "/api/ext/changesets/"+c10+"/trial", nil, 200) }()
	time.Sleep(2500 * time.Millisecond)
	_ = lock.Rollback(ctx)
	tr := <-done
	if tr["ok"] != true {
		t.Fatalf("sandbox trial: %v", tr)
	}
	if c1 := counts(); c1 != c0 {
		t.Fatalf("trial changed tables: %s -> %s", c0, c1)
	}
	var prev, action string
	_ = a.DB.QueryRow(ctx, `SELECT prev_hash, action FROM audit_log ORDER BY seq DESC LIMIT 1`).Scan(&prev, &action)
	if prev != head || action != "ext.trial" {
		t.Fatalf("audit after trial: %s %s", action, prev)
	}
	// The new required field and the block rule need their own ticks.
	if cs := A.do("GET", "/api/ext/changesets/"+c10, nil, 200); fmt.Sprint(cs["need_ticks"]) != "[0 2]" {
		t.Fatal("ticks", cs["need_ticks"])
	}
	A.do("POST", "/api/ext/changesets/"+c10+"/approve", map[string]any{"ticks": []int{0}}, 400)
	A.do("POST", "/api/ext/changesets/"+c10+"/approve", map[string]any{"ticks": []int{0, 2}}, 200)

	// A second server process on the same database sees a publication at once.
	srv2 := &api.Server{A: a, Store: &meta.Store{DB: a.DB}, L: &ldar.Service{A: a}, R: &report.Service{A: a, L: &ldar.Service{A: a}},
		G: agent.New(a, &ldar.Service{A: a}, &report.Service{A: a}, &kb.Store{DB: a.DB})}
	hs2 := httptest.NewServer(srv2.Router(nil))
	defer hs2.Close()
	A2 := newClient(t, hs2.URL)
	A2.login("admin")
	if fieldMeta(A2, "instrument", "x_c") != nil {
		t.Fatal("not published yet")
	}
	A.do("POST", "/api/ext/changesets/"+c10+"/publish", nil, 200)
	if fieldMeta(A2, "instrument", "x_c") == nil || entityMeta(A2, "x_log") == nil {
		t.Fatal("the other process did not see the publication")
	}
	A2.do("POST", "/api/e/x_log", map[string]any{"enterprise_id": demo, "x_t": "ab"}, 400) // block rule

	// Statutory outputs are the same with extensions on and off.
	on := statutory()
	A.do("POST", "/api/ext/enabled", map[string]any{"enabled": false}, 200)
	if fieldMeta(A, "instrument", "x_ex_cert") != nil {
		t.Fatal("extensions off must hide extension fields")
	}
	if A.do("GET", "/api/e/instrument/"+str(in1, "id"), nil, 200)["x_ex_cert"] != nil {
		t.Fatal("inactive extension values leak")
	}
	off := statutory()
	if on != before || off != before {
		t.Fatalf("statutory outputs changed:\nbefore %s\non     %s\noff    %s", before, on, off)
	}
}
