package main

import (
	"context"
	"encoding/json"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
)

// TestLeakAnalysis checks what counts as a leak, a repeated leak and a repair in time, and that
// the estimate works from the ledger's own counts.
func TestLeakAnalysis(t *testing.T) {
	a, hs := testApp(t)
	ctx := context.Background()
	for _, o := range [][2]string{{"泄漏分析测试机构", "admin-k"}, {"另一家机构", "admin-k2"}} {
		if _, err := createOrgAdmin(ctx, a, o[0], "agency", o[1], "管理员", testPW, false); err != nil {
			t.Fatal(err)
		}
	}
	A := newClient(t, hs.URL)
	A.login("admin-k")
	ent := str(A.do("POST", "/api/e/enterprise", map[string]any{"name": "泄漏分析测试石化", "industry": "refining"}, 201), "id")
	unit := str(A.do("POST", "/api/e/unit", map[string]any{"enterprise_id": ent, "code": "801001", "name": "芳烃装置", "unit_type": "petrochemical",
		"accounting_industry": "refining", "standard": "GB31570"}, 201), "id")
	area := str(A.do("POST", "/api/e/area", map[string]any{"enterprise_id": ent, "unit_id": unit, "code": "01", "name": "一区"}, 201), "id")
	group := str(A.do("POST", "/api/groups", map[string]any{"enterprise_id": ent, "unit_id": unit, "area_id": area}, 201), "id")
	photo := str(A.do("POST", "/api/groups/"+group+"/photos", map[string]any{"sha256": A.upload("p.png", testPNG(400, 300)), "kind": "overview"}, 201), "id")
	var marks []any
	for i, c := range []string{"valve", "pump", "valve", "flange", "flange"} {
		marks = append(marks, map[string]any{"component": c, "medium": "gas", "x": 0.1 + 0.15*float64(i), "y": 0.5})
	}
	marks[1].(map[string]any)["medium"] = "light_liquid"
	var ids []string
	for _, c := range A.do("POST", "/api/groups/"+group+"/marking", map[string]any{"photo_id": photo, "points": marks}, 200)["created"].([]any) {
		ids = append(ids, str(c.(map[string]any), "id"))
	}
	again, delayed, cancelled, gone, clean := ids[0], ids[1], ids[2], ids[3], ids[4]

	now := time.Now().In(a.Loc)
	day := func(ago int) time.Time { return now.AddDate(0, 0, -ago) }
	detect := func(point, kind, method string, at time.Time, sv float64, voided bool) string {
		t.Helper()
		id := app.NewID()
		if _, err := a.DB.Exec(ctx, `INSERT INTO detection(id, enterprise_id, point_id, kind, method, started_at, ended_at, detector_id, detector_name, sv, is_leak, source_level, content_hash, created_by, voided)
			SELECT $1, $2, $3, $4, $5, $6::timestamptz, $6::timestamptz + interval '30 seconds', u.id, '检测员', $7::numeric, $7::numeric >= 2000, 'direct', 'x', u.id, $8
			FROM app_user u WHERE u.username = 'admin-k'`, id, ent, point, kind, method, at, sv, voided); err != nil {
			t.Fatal(err)
		}
		return id
	}
	// A leak found ago days back; fixed < 0 leaves it open. The time limit is 15 days.
	leak := func(point string, ago int, sv float64, status string, fixed int, isDelayed bool, method string) {
		t.Helper()
		found := day(ago)
		det, id := detect(point, "periodic", "instrument", found, sv, false), app.NewID()
		var at, closedAt any
		if fixed >= 0 {
			at, closedAt = found.AddDate(0, 0, fixed), found.AddDate(0, 0, fixed).Add(2*time.Hour)
		}
		if _, err := a.DB.Exec(ctx, `INSERT INTO repair(id, enterprise_id, point_id, detection_id, found_at, first_attempt_due, repair_due, status, repaired_at, closed_at, delayed)
			VALUES ($1, $2, $3, $4, $5::timestamptz, $5::timestamptz + interval '5 days', $5::timestamptz + interval '15 days', $6, $7, $8, $9)`, id, ent, point, det, found, status, at, closedAt, isDelayed); err != nil {
			t.Fatal(err)
		}
		if method != "" {
			for i, m := range []string{"紧固", method} {
				if _, err := a.DB.Exec(ctx, `INSERT INTO repair_action(id, repair_id, at, method, substantive, created_by) SELECT $1, $2, $3::timestamptz + make_interval(hours => $4), $5, $6, id FROM app_user WHERE username = 'admin-k'`,
					app.NewID(), id, found, i, m, i == 1); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	leak(again, 200, 12000, "closed", 4, false, " 更换填料 ") // in time, leaked again
	leak(again, 110, 3000, "closed", 20, false, "更换填料")   // late, leaked again
	leak(again, 25, 8000, "attempted", -1, false, "")     // overdue
	leak(delayed, 100, 2500, "closed", 60, true, "更换机封")  // late, but the delay was approved; checked since, no leak
	leak(cancelled, 90, 9000, "cancelled", -1, false, "") // not a leak that was dealt with
	leak(gone, 150, 4000, "closed", 10, false, "更换垫片")    // point removed since
	leak(gone, 60, 4000, "closed", 10, false, "更换垫片")
	leak(clean, 3, 2100, "open", -1, false, "")                   // within the time limit
	detect(delayed, "periodic", "instrument", day(10), 15, false) // clean
	detect(clean, "periodic", "instrument", day(100), 15, false)
	detect(clean, "periodic", "instrument", day(95), 50000, true) // voided
	detect(clean, "visual", "visual", day(94), 0, false)
	detect(again, "retest", "instrument", day(190), 10, false)
	leak(clean, 5*366, 5000, "closed", 3, false, "更换垫片") // long before the period
	if _, err := a.DB.Exec(ctx, `UPDATE point SET removed = true, removed_on = current_date WHERE id = $1`, gone); err != nil {
		t.Fatal(err)
	}

	d := A.do("GET", "/api/analysis/leaks?years=1&enterprise_id="+ent, nil, 200)
	// The year may start in the middle of the oldest records: count what lies inside.
	from, err := time.Parse(time.RFC3339, str(d, "from"))
	if err != nil || from.After(day(270)) || from.Before(day(366)) {
		t.Fatal("period", d["from"], err)
	}
	num := func(m any, k string) float64 { v, _ := m.(map[string]any)[k].(float64); return v }
	if tot := d["total"]; num(tot, "detected") != 10 || num(tot, "leaks") != 8 || num(tot, "severe") != 1 {
		t.Fatal("total", tot)
	}
	want := map[string]float64{"total": 7, "in_time": 3, "late": 1, "late_delayed": 1, "open": 1, "overdue": 1, "delayed": 0}
	for k, v := range want {
		if num(d["repairs"], k) != v {
			t.Errorf("repairs.%s = %v, want %v", k, num(d["repairs"], k), v)
		}
	}
	if m := num(d["repairs"], "median_days"); math.Abs(m-10) > 0.06 { // 4, 10, 10, 20, 60 days (an hour more or less over a clock change)
		t.Error("median", m)
	}
	reps := d["repeats"].([]any)
	if len(reps) != 1 || d["repeat_total"] != 1.0 || str(reps[0].(map[string]any), "point_id") != again {
		t.Fatal("repeats", reps, d["repeat_total"])
	}
	if r := reps[0].(map[string]any); r["leaks"] != 3.0 || r["max_sv"] != 12000.0 || r["open"] != true || strings.TrimSpace(str(r, "last_method")) != "更换填料" {
		t.Fatal("repeat", r)
	}
	methods := map[string]string{}
	for _, x := range d["methods"].([]any) {
		b, _ := json.Marshal([]any{num(x, "closed"), num(x, "checked"), num(x, "again")})
		methods[str(x.(map[string]any), "method")] = string(b)
	}
	if len(methods) != 3 || methods["更换填料"] != "[2,2,2]" || methods["更换机封"] != "[1,1,0]" || methods["更换垫片"] != "[2,1,1]" {
		t.Fatal("methods", methods)
	}
	q := 0.0
	for _, x := range d["quarters"].([]any) {
		q += num(x, "leaks")
	}
	if len(d["quarters"].([]any)) != 4 || q != 8 {
		t.Fatal("quarters", d["quarters"])
	}
	for _, x := range d["components"].([]any) {
		if k := str(x.(map[string]any), "key"); k == "valve" && (num(x, "detected") != 4 || num(x, "leaks") != 4 || num(x, "repeat") != 1) {
			t.Fatal("valve", x)
		}
	}
	if u := d["units"].([]any); len(u) != 1 || num(u[0], "leaks") != 8 || str(u[0].(map[string]any), "name") != "801001 芳烃装置" {
		t.Fatal("units", u)
	}
	if x := A.do("GET", "/api/analysis/leaks", nil, 200); num(x["total"], "leaks") != 8 {
		t.Fatal("all enterprises", x["total"])
	}
	A.do("GET", "/api/analysis/leaks?years=9", nil, 400)
	A.do("GET", "/api/analysis/leaks?years=x", nil, 400)

	// The estimate starts from the ledger's counts and stores nothing.
	c := A.do("GET", "/api/emission/estimate/ledger?enterprise_id="+ent, nil, 200)
	if c["points"] != 4.0 || c["industry"] != "refining" || c["mixed"] != false || len(c["rows"].([]any)) != 3 {
		t.Fatal("ledger counts", c)
	}
	e := A.do("POST", "/api/emission/estimate", map[string]any{"industry": "refining", "rows": c["rows"]}, 200)
	if v := (0.0268*2 + 0.114 + 0.00025) * 8760; math.Abs(num(e, "total_kg")-v) > 0.001 || num(e["tax"], "threshold") != 2000 {
		t.Fatal("estimate", e, v)
	}
	A.do("POST", "/api/emission/estimate", map[string]any{"industry": "mars", "rows": c["rows"]}, 400)
	if n := A.do("GET", "/api/e/emission_run", nil, 200)["total"]; n != 0.0 {
		t.Fatal("an estimate must not leave a run", n)
	}

	// Another organisation sees none of it.
	B := newClient(t, hs.URL)
	B.login("admin-k2")
	B.do("GET", "/api/analysis/leaks?enterprise_id="+ent, nil, 404)
	B.do("GET", "/api/emission/estimate/ledger?enterprise_id="+ent, nil, 404)
	if x := B.do("GET", "/api/analysis/leaks", nil, 200); num(x["total"], "detected") != 0 || num(x["repairs"], "total") != 0 || len(x["repeats"].([]any)) != 0 {
		t.Fatal("other organisation", x)
	}

	// The assistant's tools give the same figures over MCP; an estimate needs its permission.
	tk := A.do("POST", "/api/auth/tokens", map[string]any{"name": "分析", "password": testPW, "days": 7}, 201)
	mc := newClient(t, hs.URL)
	mc.csrf, mc.bearer = false, str(tk, "token")
	call := func(name string, args map[string]any) map[string]any {
		t.Helper()
		return mc.do("POST", "/api/mcp", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call", "params": map[string]any{"name": name, "arguments": args}}, 200)["result"].(map[string]any)
	}
	if r := call("leak_analysis", map[string]any{"enterprise": "泄漏分析测试石化"}); r["isError"] != false || !strings.Contains(r["content"].([]any)[0].(map[string]any)["text"].(string), "repeat_total") {
		t.Fatal("leak_analysis", r)
	}
	if r := call("estimate_emission", map[string]any{"industry": "other", "rows": []any{map[string]any{"component": "valve", "medium": "gas", "count": 100}}}); r["isError"] != false ||
		!strings.Contains(r["content"].([]any)[0].(map[string]any)["text"].(string), "5229.72") { // 0.00597 × 8760 × 100
		t.Fatal("estimate_emission", r)
	}
}
