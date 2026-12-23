package main

import (
	"bytes"
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

// TestExemptPoints follows points exempt from detection through the ledger, a plan, the import,
// the self-check and the accounting, and the setting for how the detection frequency is read.
func TestExemptPoints(t *testing.T) {
	a, hs := testApp(t)
	ctx := context.Background()
	if _, err := createOrgAdmin(ctx, a, "免检测试机构", "agency", "admin-e", "管理员", testPW, false); err != nil {
		t.Fatal(err)
	}
	A := newClient(t, hs.URL)
	A.login("admin-e")
	ent := str(A.do("POST", "/api/e/enterprise", map[string]any{"name": "免检测试石化", "industry": "refining"}, 201), "id")
	unit := str(A.do("POST", "/api/e/unit", map[string]any{"enterprise_id": ent, "code": "601001", "name": "加氢装置", "unit_type": "petrochemical",
		"accounting_industry": "refining", "standard": "GB31570"}, 201), "id")
	area := str(A.do("POST", "/api/e/area", map[string]any{"enterprise_id": ent, "unit_id": unit, "code": "01", "name": "一区"}, 201), "id")
	group := str(A.do("POST", "/api/groups", map[string]any{"enterprise_id": ent, "unit_id": unit, "area_id": area}, 201), "id")
	photo := str(A.do("POST", "/api/groups/"+group+"/photos", map[string]any{"sha256": A.upload("p.png", testPNG(400, 300)), "kind": "overview"}, 201), "id")
	var marks []any
	for i, c := range []string{"valve", "valve", "valve", "flange"} {
		marks = append(marks, map[string]any{"component": c, "medium": "gas", "x": 0.2 + 0.2*float64(i), "y": 0.5})
	}
	var ids []string
	for _, c := range A.do("POST", "/api/groups/"+group+"/marking", map[string]any{"photo_id": photo, "points": marks}, 200)["created"].([]any) {
		ids = append(ids, str(c.(map[string]any), "id"))
	}
	if len(ids) != 4 {
		t.Fatal("points", ids)
	}
	sealless, normal, wrong, vacuum := ids[0], ids[1], ids[2], ids[3]

	// A reason needs evidence, and has to be a known one.
	set := func(id, reason, evidence string, want int) {
		t.Helper()
		A.do("PATCH", "/api/e/point/"+id, map[string]any{"exempt_reason": reason, "exempt_evidence": evidence}, want)
	}
	A.do("PATCH", "/api/e/point/"+sealless, map[string]any{"exempt_reason": "sealless"}, 400)
	set(sealless, "sealless", "  ", 400)
	set(sealless, "made_up", "x", 400)
	set(sealless, "sealless", "波纹管阀，铭牌见照片", 200)
	A.do("PATCH", "/api/e/point/"+sealless, map[string]any{"exempt_evidence": ""}, 400) // the reason would lose its evidence
	set(vacuum, "negative_pressure", "P&ID 01-12", 200)
	set(wrong, "low_voc_liquid", "物料分析单", 200) // recorded, but GB 31570 5.3.3 f) is about liquids and this is a gas
	if v := A.do("GET", "/api/e/point/"+sealless, nil, 200); v["exempt_reason"] != "sealless" || v["exempt_evidence"] != "波纹管阀，铭牌见照片" {
		t.Fatal("exemption not stored", v)
	}
	if s := A.do("GET", "/api/units/"+unit+"/stats", nil, 200); s["points"] != 4.0 || s["exempt"] != 3.0 {
		t.Fatal("stats", s)
	}

	// A periodic plan leaves out the points whose exemption holds; include_exempt brings them back.
	year := time.Now().In(a.Loc).Year()
	inPlan := func(name string, extra map[string]any) map[string]bool {
		t.Helper()
		in := map[string]any{"enterprise_id": ent, "name": name, "year": year, "period": name, "starts_on": fmt.Sprintf("%d-01-01", year),
			"due_on": fmt.Sprintf("%d-12-31", year), "unit_ids": []string{unit}}
		for k, v := range extra {
			in[k] = v
		}
		A.do("POST", "/api/plans", in, 201)
		rows, err := a.DB.Query(ctx, `SELECT tp.point_id::text FROM task_point tp JOIN detect_task t ON t.id = tp.task_id JOIN detect_plan p ON p.id = t.plan_id WHERE p.name = $1`, name)
		if err != nil {
			t.Fatal(err)
		}
		defer rows.Close()
		got := map[string]bool{}
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil {
				t.Fatal(err)
			}
			got[id] = true
		}
		return got
	}
	if got := inPlan("常规", nil); len(got) != 2 || !got[normal] || !got[wrong] {
		t.Fatal("plan points", got, ids)
	}
	if got := inPlan("自愿", map[string]any{"include_exempt": true}); len(got) != 4 {
		t.Fatal("plan with exempt points", got)
	}

	// Self-check: nothing is asked of the two exempt points; the wrong reason is pointed out.
	check := func() (map[string]any, map[string]any, map[string]map[string]string) {
		t.Helper()
		sc := A.do("GET", fmt.Sprintf("/api/selfcheck?enterprise_id=%s&year=%d", ent, year), nil, 200)
		found := map[string]map[string]string{}
		for _, it := range sc["items"].([]any) {
			m := it.(map[string]any)
			f := map[string]string{"method": str(m, "method")}
			for _, x := range m["findings"].([]any) {
				f[str(x.(map[string]any), "rule")] = str(x.(map[string]any), "severity")
			}
			found[str(m, "point_id")] = f
		}
		return sc, sc["summary"].(map[string]any), found
	}
	sc, sum, found := check()
	if sc["frequency_basis"] != "either" || sum["exempt"] != 3.0 || sum["C1"] != 2.0 {
		t.Fatal("self-check", sc["frequency_basis"], sum)
	}
	for _, id := range []string{sealless, vacuum} {
		if f := found[id]; f["exempt"] != "info" || f["C1"] != "" || f["method"] != "average" {
			t.Fatal("exempt point", id, f)
		}
	}
	if f := found[wrong]; f["exempt"] != "warn" || f["C1"] != "fail" {
		t.Fatal("reason that does not apply", f)
	}

	// Accounting: average factors, and none of the reasons blames the exempt points.
	run := A.do("POST", "/api/emission/runs", map[string]any{"enterprise_id": ent, "year": year, "kind": "provisional"}, 200)
	var basis string
	var assumed bool
	if err := a.DB.QueryRow(ctx, `SELECT params->>'frequency_basis', params->'assumptions' @> to_jsonb(ARRAY(SELECT x FROM jsonb_array_elements_text(params->'assumptions') x WHERE x LIKE 'A7 %'))
		AND EXISTS (SELECT 1 FROM jsonb_array_elements_text(params->'assumptions') x WHERE x LIKE 'A7 %') FROM emission_run WHERE id = $1`, str(run, "id")).Scan(&basis, &assumed); err != nil || basis != "either" || !assumed {
		t.Fatal("run parameters", basis, assumed, err)
	}

	// The setting takes the three readings only, and goes into the self-check.
	A.do("PUT", "/api/admin/settings/qc.frequency_basis", "sometimes", 400)
	A.do("PUT", "/api/admin/settings/qc.frequency_basis", 3, 400)
	for _, b := range []string{"interval", "calendar", "either"} {
		A.do("PUT", "/api/admin/settings/qc.frequency_basis", b, 200)
		if sc, _, _ := check(); sc["frequency_basis"] != b {
			t.Fatal("setting not used", b, sc["frequency_basis"])
		}
	}

	// Import: a sheet without the column keeps the exemptions; with it they are set and cleared.
	xb, _ := A.raw(fmt.Sprintf("/api/reports/ledger.xlsx?enterprise_id=%s&year=%d", ent, year), 200)
	if s := A.importLedger(ent, xb, true)["summary"].(map[string]any); s["unchanged"] != 4.0 {
		t.Fatal("re-import", s)
	}
	wb, err := excelize.OpenReader(bytes.NewReader(xb))
	if err != nil {
		t.Fatal(err)
	}
	sheet := wb.GetSheetList()[0]
	put := func(cells map[string]string) []byte {
		t.Helper()
		for k, v := range cells {
			if err := wb.SetCellValue(sheet, k, v); err != nil {
				t.Fatal(err)
			}
		}
		b, err := wb.WriteToBuffer()
		if err != nil {
			t.Fatal(err)
		}
		return b.Bytes()
	}
	// Rows 4 to 7 are the points in code order; the evidence of the second one is missing.
	bad := A.importLedger(ent, put(map[string]string{"Z3": "豁免原因", "AA3": "豁免依据", "Z4": "无（低）泄漏设备", "AA4": "波纹管阀，铭牌见照片", "Z5": "负压状态", "Z6": "不想测", "AA6": "x"}), true)
	if s := bad["summary"].(map[string]any); bad["committed"] != false || s["error"] != 2.0 {
		t.Fatal("import errors", bad)
	}
	good := A.importLedger(ent, put(map[string]string{"AA5": "P&ID 02-01", "Z6": "", "AA6": ""}), true)
	if s := good["summary"].(map[string]any); good["committed"] != true || s["unchanged"] != 1.0 || s["update"] != 3.0 {
		t.Fatal("import", good)
	}
	for id, want := range map[string]string{sealless: "sealless", normal: "negative_pressure", wrong: "", vacuum: ""} {
		if v := A.do("GET", "/api/e/point/"+id, nil, 200); v["exempt_reason"] != want {
			t.Fatal("imported exemption", id, v["exempt_reason"], want)
		}
	}
}
