package main

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
)

// TestLongerInterval follows points without leaks through the self-check, a plan and the point
// list: GB 31570 5.3.3 e) lets them go twice as long between detections.
func TestLongerInterval(t *testing.T) {
	a, hs := testApp(t)
	ctx := context.Background()
	if _, err := createOrgAdmin(ctx, a, "延长周期测试机构", "agency", "admin-l", "管理员", testPW, false); err != nil {
		t.Fatal(err)
	}
	A := newClient(t, hs.URL)
	A.login("admin-l")
	ent := str(A.do("POST", "/api/e/enterprise", map[string]any{"name": "延长周期测试石化", "industry": "refining"}, 201), "id")
	unit := str(A.do("POST", "/api/e/unit", map[string]any{"enterprise_id": ent, "code": "701001", "name": "重整装置", "unit_type": "petrochemical",
		"accounting_industry": "refining", "standard": "GB31570"}, 201), "id")
	area := str(A.do("POST", "/api/e/area", map[string]any{"enterprise_id": ent, "unit_id": unit, "code": "01", "name": "一区"}, 201), "id")
	group := str(A.do("POST", "/api/groups", map[string]any{"enterprise_id": ent, "unit_id": unit, "area_id": area}, 201), "id")
	photo := str(A.do("POST", "/api/groups/"+group+"/photos", map[string]any{"sha256": A.upload("p.png", testPNG(400, 300)), "kind": "overview"}, 201), "id")
	var marks []any
	for i := range 7 {
		marks = append(marks, map[string]any{"component": "valve", "medium": "gas", "x": 0.1 + 0.12*float64(i), "y": 0.5})
	}
	var ids []string
	for _, c := range A.do("POST", "/api/groups/"+group+"/marking", map[string]any{"photo_id": photo, "points": marks}, 200)["created"].([]any) {
		ids = append(ids, str(c.(map[string]any), "id"))
	}
	steady, leaked, waiting, recent, flameout, unchecked, unrepaired := ids[0], ids[1], ids[2], ids[3], ids[4], ids[5], ids[6]

	inst := str(A.do("POST", "/api/e/instrument", map[string]any{"model": "EXPEC 3100", "serial": "T-1", "detector_type": "FID"}, 201), "id")
	first := "2023-05-08"
	detect := func(point string, at time.Time, leak bool) {
		t.Helper()
		var instrument any // without one the check of the day is not asked for
		if point == unchecked {
			instrument = inst
		}
		sv := 12.0
		if leak {
			sv = 9000
		}
		if _, err := a.DB.Exec(ctx, `INSERT INTO detection(id, enterprise_id, point_id, kind, started_at, ended_at, detector_id, detector_name, instrument_model, instrument_serial,
				reading, background, sv, is_leak, source_level, content_hash, created_by, flameout, instrument_id)
			SELECT $1, $2, $3, 'periodic', $4::timestamptz, $4::timestamptz + interval '30 seconds', u.id, '检测员', 'EXPEC 3100', 'T-1', $5::numeric + 2, 2, $5::numeric, $6::boolean, 'direct', 'x', u.id, $7, $8::uuid
			FROM app_user u WHERE u.username = 'admin-l'`, app.NewID(), ent, point, at, sv, leak, point == flameout && at.Format("2006-01-02") == first, instrument); err != nil {
			t.Fatal(err)
		}
	}
	date := func(s string) time.Time {
		at, err := time.ParseInLocation("2006-01-02 15:04", s+" 10:00", a.Loc)
		if err != nil {
			t.Fatal(err)
		}
		return at
	}
	// 2023: three quarters; 2024: every six months. One of the two leaked in between.
	for _, d := range []string{first, "2023-08-07", "2023-11-06", "2024-05-05", "2024-11-03"} {
		detect(steady, date(d), false)
		detect(leaked, date(d), d == "2023-08-07")
		detect(flameout, date(d), false)
		detect(unchecked, date(d), false)
		detect(unrepaired, date(d), false)
	}
	// No proof of a clean cycle either: the instrument went out or did not pass its check that
	// day, or a leak found before was still open.
	if _, err := a.DB.Exec(ctx, `INSERT INTO repair(id, enterprise_id, point_id, detection_id, found_at, first_attempt_due, repair_due, status, closed_at)
		SELECT gen_random_uuid(), enterprise_id, point_id, id, '2023-01-10', '2023-01-15', '2023-01-25', 'closed', '2023-06-01' FROM detection WHERE point_id = $1 AND started_at < '2023-06-01'`, unrepaired); err != nil {
		t.Fatal(err)
	}
	if _, err := a.DB.Exec(ctx, `INSERT INTO instrument_check(id, org_id, instrument_id, kind, checked_at, values, passed, checked_by)
		SELECT gen_random_uuid(), i.org_id, i.id, 'zero_span', d.started_at - interval '2 hours', '{}', d.started_at > '2023-06-01', d.detector_id
		FROM detection d JOIN instrument i ON i.id = d.instrument_id WHERE d.point_id = $1`, unchecked); err != nil {
		t.Fatal(err)
	}
	// The three quarters before this one, and only the last two of them.
	now := time.Now().In(a.Loc)
	quarter := time.Date(now.Year(), (now.Month()-1)/3*3+1, 1, 10, 0, 0, 0, a.Loc)
	for k := 1; k <= 3; k++ {
		detect(waiting, quarter.AddDate(0, -3*k, 40), false)
		if k < 3 {
			detect(recent, quarter.AddDate(0, -3*k, 40), false)
		}
	}

	// Self-check of 2024: the steady point passes with a notice that names the clause.
	c2 := func() map[string]string {
		t.Helper()
		out := map[string]string{}
		for _, it := range A.do("GET", fmt.Sprintf("/api/selfcheck?enterprise_id=%s&year=2024", ent), nil, 200)["items"].([]any) {
			m := it.(map[string]any)
			for _, x := range m["findings"].([]any) {
				if f := x.(map[string]any); f["rule"] == "C2" {
					out[str(m, "point_id")] = str(f, "severity") + " " + str(m, "method")
				}
			}
		}
		return out
	}
	summary := A.do("GET", fmt.Sprintf("/api/selfcheck?enterprise_id=%s&year=2024", ent), nil, 200)["summary"].(map[string]any)
	if summary["longer_C2"] != 1.0 || summary["notice_C2"] != nil {
		t.Fatal("summary", summary)
	}
	if got := c2(); got[steady] != "warn correlation" || got[leaked] != "fail average" || got[flameout] != "fail average" || got[unchecked] != "fail average" || got[unrepaired] != "fail average" {
		t.Fatal("C2", got, ids)
	}
	run := A.do("POST", "/api/emission/runs", map[string]any{"enterprise_id": ent, "year": 2024, "kind": "annual"}, 200)
	if p := run["params"].(map[string]any); p["frequency_extension"] != "allow" {
		t.Fatal("run parameters", p)
	}
	A.do("PUT", "/api/admin/settings/qc.frequency_extension", "maybe", 400)
	A.do("PUT", "/api/admin/settings/qc.frequency_extension", "off", 200)
	if got := c2(); got[steady] != "fail average" || got[leaked] != "fail average" {
		t.Fatal("C2 without the longer interval", got)
	}

	// Plan of this quarter: one point may wait; it stays in unless asked for.
	plan := map[string]any{"enterprise_id": ent, "name": "本季度", "year": now.Year(), "period": "本季度", "starts_on": quarter.Format("2006-01-02"),
		"due_on": quarter.AddDate(0, 3, -1).Format("2006-01-02"), "unit_ids": []string{unit}, "months": []int{3}, "skip_extended": true}
	if r := A.do("POST", "/api/plans/preview", plan, 200); r["points"] != 7.0 || r["can_wait"] != 0.0 || r["longer"] != false {
		t.Fatal("preview while switched off", r)
	}
	A.do("PUT", "/api/admin/settings/qc.frequency_extension", "allow", 200)
	last := quarter.AddDate(0, -3, 40)
	until := last.AddDate(0, 6, -1).Format("2006-01-02")
	r := A.do("POST", "/api/plans/preview", plan, 200)
	if r["points"] != 6.0 || r["tasks"] != 1.0 || r["can_wait"] != 1.0 || r["can_wait_until"] != until || r["longer"] != true || r["id"] != nil {
		t.Fatal("preview", r, until)
	}
	var plans int
	if err := a.DB.QueryRow(ctx, `SELECT count(*) FROM detect_plan`).Scan(&plans); err != nil || plans != 0 {
		t.Fatal("a preview was stored", plans, err)
	}
	r = A.do("POST", "/api/plans", plan, 201)
	var inPlan, left int
	if err := a.DB.QueryRow(ctx, `SELECT count(*) FILTER (WHERE tp.point_id <> $2), count(*) FILTER (WHERE tp.point_id = $2) FROM task_point tp JOIN detect_task t ON t.id = tp.task_id
		WHERE t.plan_id = $1`, str(r, "id"), waiting).Scan(&inPlan, &left); err != nil || inPlan != 6 || left != 0 {
		t.Fatal("plan points", inPlan, left, err)
	}
	var noted bool
	if err := a.DB.QueryRow(ctx, `SELECT rule @> '{"skip_extended": true, "left_out_extended": 1}' FROM detect_plan WHERE id = $1`, str(r, "id")).Scan(&noted); err != nil || !noted {
		t.Fatal("the plan does not tell what was left out", err)
	}
	plan["skip_extended"] = false
	if r := A.do("POST", "/api/plans/preview", plan, 200); r["points"] != 7.0 || r["can_wait"] != 1.0 {
		t.Fatal("preview with all points", r)
	}
	// A plan that ends after the point is due has to have it.
	plan["skip_extended"], plan["due_on"] = true, quarter.AddDate(0, 6, -1).Format("2006-01-02")
	if r := A.do("POST", "/api/plans/preview", plan, 200); r["points"] != 7.0 || r["can_wait"] != 0.0 {
		t.Fatal("preview of a longer plan", r)
	}

	// The point list of the group.
	cycles := A.do("GET", "/api/groups/"+group, nil, 200)["cycles"].(map[string]any)
	w, n := cycles[waiting].(map[string]any), cycles[recent].(map[string]any)
	if w["months"] != 3.0 || w["longer"] != 6.0 || w["extended"] != true || w["clean"] != 3.0 || w["due"] != until || w["last"] != last.Format("2006-01-02") {
		t.Fatal("cycle of the waiting point", w)
	}
	if n["extended"] == true || n["clean"] != 2.0 {
		t.Fatal("cycle of a point with two clean quarters", n)
	}

	// Data of an earlier year that a reviewer refused prove nothing.
	A.do("POST", "/api/selfcheck/overrides", map[string]any{"point_id": steady, "year": 2023, "rule": "C4", "decision": "reject", "reason": "当日没有仪器检查"}, 200)
	if got := c2(); got[steady] != "fail average" {
		t.Fatal("C2 after the review", got)
	}
}
