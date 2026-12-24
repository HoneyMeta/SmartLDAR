package main

import (
	"bytes"
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/xuri/excelize/v2"
)

// b2Sheet makes a workbook in the layout of 表 B.2: a title, a note, the headers and the rows.
func b2Sheet(t *testing.T, header []string, rows ...[]any) []byte {
	t.Helper()
	f := excelize.NewFile()
	defer f.Close()
	_ = f.SetCellValue("Sheet1", "A1", "密封点检测台账")
	h := make([]any, len(header))
	for i, v := range header {
		h[i] = v
	}
	_ = f.SetSheetRow("Sheet1", "A3", &h)
	for i, r := range rows {
		_ = f.SetSheetRow("Sheet1", fmt.Sprintf("A%d", i+4), &r)
	}
	b, err := f.WriteToBuffer()
	if err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

var b2Full = []string{"装置单元名称", "密封点群组编号", "密封点扩展号", "检测开始时间（精确至秒）", "检测结束时间（精确至秒）", "检测人姓名", "检测设备型号", "检测设备编号",
	"仪器示值（µmol/mol）", "响应因子", "环境本底值（µmol/mol）", "泄漏检测值（µmol/mol）", "修复完成时间（精确至小时）", "复测时间（精确至秒）", "复测值（µmol/mol）", "是否延迟修复", "延迟修复原因"}

// TestImportHistory brings in past detection records and follows them through the ledger, the
// self-check, the accounting and the reports, and takes a batch back.
func TestImportHistory(t *testing.T) {
	a, hs := testApp(t)
	ctx := context.Background()
	for i, org := range []string{"导入测试机构", "别的机构"} {
		if _, err := createOrgAdmin(ctx, a, org, "agency", fmt.Sprintf("admin-h%d", i), "管理员", testPW, false); err != nil {
			t.Fatal(err)
		}
	}
	A, B := newClient(t, hs.URL), newClient(t, hs.URL)
	A.login("admin-h0")
	B.login("admin-h1")
	// Two enterprises with the same ledger: four gas valves in one group.
	setup := func(name string) (ent, group string, ids []string) {
		ent = str(A.do("POST", "/api/e/enterprise", map[string]any{"name": name, "industry": "refining"}, 201), "id")
		unit := str(A.do("POST", "/api/e/unit", map[string]any{"enterprise_id": ent, "code": "701001", "name": "重整装置", "unit_type": "petrochemical",
			"accounting_industry": "refining", "standard": "GB31570"}, 201), "id")
		area := str(A.do("POST", "/api/e/area", map[string]any{"enterprise_id": ent, "unit_id": unit, "code": "01", "name": "一区"}, 201), "id")
		g := A.do("POST", "/api/groups", map[string]any{"enterprise_id": ent, "unit_id": unit, "area_id": area}, 201)
		photo := str(A.do("POST", "/api/groups/"+str(g, "id")+"/photos", map[string]any{"sha256": A.upload("p.png", testPNG(400, 300)), "kind": "overview"}, 201), "id")
		var marks []any
		for i := 0; i < 4; i++ {
			marks = append(marks, map[string]any{"component": "valve", "medium": "gas", "x": 0.2 + 0.2*float64(i), "y": 0.5})
		}
		for _, c := range A.do("POST", "/api/groups/"+str(g, "id")+"/marking", map[string]any{"photo_id": photo, "points": marks}, 200)["created"].([]any) {
			ids = append(ids, str(c.(map[string]any), "id"))
		}
		return ent, str(g, "code"), ids
	}
	ent, group, ids := setup("导入测试石化")
	year := time.Now().In(a.Loc).Year() - 1 // last year: over, and before the ledger was entered here
	at := func(month, day int, clock string) string {
		return fmt.Sprintf("%d-%02d-%02d %s", year, month, day, clock)
	}
	row := func(ext int, start, end string, vals ...any) []any {
		return append([]any{"重整装置", group, fmt.Sprintf("%03d", ext), start, end, "张三", "EXPEC 3100", "H-01"}, vals...)
	}
	post := func(c *client, e string, data []byte, extra map[string]string, want int) map[string]any {
		t.Helper()
		f := map[string]string{"enterprise_id": e, "provider": "某检测公司"}
		for k, v := range extra {
			f[k] = v
		}
		return c.postFile("/api/import/detections", "历史.xlsx", data, f, want)
	}
	commit := map[string]string{"commit": "1"}
	count := func(q string, args ...any) (n int) {
		t.Helper()
		if err := a.DB.QueryRow(ctx, q, args...).Scan(&n); err != nil {
			t.Fatal(q, err)
		}
		return n
	}
	texts := func(r map[string]any, key string) string {
		var out []string
		for _, x := range r["rows"].([]any) {
			m := x.(map[string]any)
			if l, ok := m[key].([]any); ok {
				out = append(out, fmt.Sprint(m["row"], l))
			}
		}
		return strings.Join(out, "\n")
	}

	// Rows with errors: nothing is written, and each says what is wrong. No time is made up.
	bad := b2Sheet(t, b2Full,
		row(9, at(2, 1, "09:00:00"), at(2, 1, "09:00:20"), 30, 1, 2, 28),
		row(1, fmt.Sprintf("%d-02-01", year), "", 30, 1, 2, 28),
		row(1, at(2, 30, "09:00:00"), "", 30, 1, 2, 28),
		row(1, at(2, 1, "09:00:00"), at(2, 1, "08:00:00"), 30, 1, 2, 28),
		row(2, at(2, 1, "09:00:00"), at(2, 1, "09:00:20"), "未检出", 1, 2, 28),
		row(2, at(2, 1, "09:01:00"), at(2, 1, "09:01:20"), "", "", 2, ""),
		row(3, at(2, 1, "09:02:00"), at(2, 1, "09:02:20"), 30, 1, 2, 28),
		row(3, at(2, 1, "09:02:00"), at(2, 1, "09:02:20"), 30, 1, 2, 28),
		row(4, at(2, 1, "09:03:00"), at(2, 1, "09:03:20"), 9000, 1, 2, 8998, at(2, 3, "10时"), at(2, 3, "15:00:00"), ""),
		row(4, fmt.Sprintf("%d-02-01 09:03:00", year+2), "", 30, 1, 2, 28),
	)
	r := post(A, ent, bad, commit, 200)
	if r["committed"] != false || r["summary"].(map[string]any)["error"] != 9.0 || count(`SELECT count(*) FROM detection`) != 0 {
		t.Fatal("bad rows", r)
	}
	for _, want := range []string{"4 [台账里没有这个密封点", "5 [检测开始时间“", "只有日期，缺少时刻", "6 [检测开始时间无法识别", "7 [检测结束时间早于开始时间", "8 [仪器示值应为不小于 0 的数字：“未检出”",
		"9 [缺少仪器示值和泄漏检测值", "11 [与第 10 行是同一密封点", "12 [复测时间和复测值要一起填写", "13 [检测开始时间晚于当前时间"} {
		if !strings.Contains(texts(r, "errors"), want) {
			t.Errorf("missing %q in\n%s", want, texts(r, "errors"))
		}
	}

	// What would make the data look better than it is: a value that hides the leak its reading shows,
	// a re-test before the repair, a re-test entered as a detection of its own.
	kinds := append(append([]string{}, b2Full...), "检测类型")
	bad = b2Sheet(t, kinds,
		row(1, at(2, 1, "09:00:00"), at(2, 1, "09:00:20"), 9000, 1, 2, 600),
		row(2, at(3, 1, "09:01:00"), at(3, 1, "09:01:20"), 9000, 1, 2, 8998, at(3, 10, ""), at(3, 2, "09:00:00"), 20),
		row(3, at(2, 1, "09:02:00"), at(2, 1, "09:02:20"), 9000, 1, 2, 8998),
		row(3, at(2, 9, "09:02:00"), at(2, 9, "09:02:20"), 20, 1, 2, 18),
		row(4, at(2, 1, "09:03:00"), at(2, 1, "09:03:20"), 20, 1, 2, 18, "", "", "", "", "", "复测"),
		row(4, at(2, 2, "09:03:00"), at(2, 2, "09:03:20"), 20, 1, 2, 18, "", "", "", "", "", "抽查"),
		row(4, at(4, 2, "09:03:00"), at(4, 2, "09:03:20"), 2030, 1, 10, 1985),
	)
	r = post(A, ent, bad, commit, 200)
	if r["committed"] != false || r["summary"].(map[string]any)["error"] != 6.0 {
		t.Fatal("rows that flatter", r)
	}
	for _, want := range []string{"4 [按示值算出的 8998 达到泄漏认定浓度", "10 [按示值算出的 2020 达到泄漏认定浓度 2000，表中的泄漏检测值 1985 却没有达到", "5 [复测时间早于修复完成时间", "7 [第 6 行 02-01 刚检出泄漏、没有复测，本行像是它的复测", "8 [复测不单独成行", "9 [检测类型无法识别：“抽查”"} {
		if !strings.Contains(texts(r, "errors"), want) {
			t.Errorf("missing %q in\n%s", want, texts(r, "errors"))
		}
	}
	said := b2Sheet(t, kinds, row(3, at(2, 1, "09:02:00"), at(2, 1, "09:02:20"), 9000, 1, 2, 8998),
		row(3, at(2, 9, "09:02:00"), at(2, 9, "09:02:20"), 20, 1, 2, 18, "", "", "", "", "", "定期检测"), row(4, at(2, 9, "09:02"), "", 20, 1, 40, 0, "", "", "", "", "", "初始检测"))
	r = post(A, ent, said, nil, 200)
	if r["summary"].(map[string]any)["create"] != 3.0 || len(r["sample"].([]any)) != 3 || !strings.Contains(fmt.Sprint(r["notes"]), "有 1 行的检测或复测时间没有精确到秒") || !strings.Contains(fmt.Sprint(r["notes"]), "有 1 行在检出泄漏后 30 天内合格") || !strings.Contains(texts(r, "warnings"), "环境本底值 40 高于仪器示值 20") {
		t.Fatal("kind named in the sheet", r)
	}

	// A good sheet. Point 1: four quarters, times as Excel dates. Point 2: a leak repaired and
	// re-tested. Point 3: a leak without repair, and a value that does not match its reading.
	// Point 4: one detection in the year.
	serial := func(s string) float64 {
		tm, err := time.ParseInLocation("2006-01-02 15:04:05", s, time.UTC)
		if err != nil {
			t.Fatal(err)
		}
		return float64(tm.Unix())/86400 + 25569
	}
	var rows [][]any
	for i, m := range []int{2, 5, 8, 11} {
		rows = append(rows, row(1, "", "", 30+i, 1, 2, 28+i))
		rows[i][3], rows[i][4] = serial(at(m, 10, "09:00:05")), serial(at(m, 10, "09:00:35"))
	}
	for _, m := range []int{2, 8, 11} {
		rows = append(rows, row(2, at(m, 10, "09:01:00"), at(m, 10, "09:01:30"), 20, 1, 2, 18))
	}
	rows = append(rows, row(2, at(5, 10, "09:01:00"), at(5, 10, "09:01:30"), 9002, 1, 2, 9000, at(5, 12, "10时"), at(5, 12, "15:00:00"), 40, "否", ""))
	for _, m := range []int{2, 5, 8} {
		rows = append(rows, row(3, at(m, 10, "09:02:00"), at(m, 10, "09:02:30"), 20, 1, 2, 18))
	}
	rows = append(rows, row(3, at(11, 10, "09:02:00"), at(11, 10, "09:02:30"), 9000, 1, 2, 7000, "", "", "", "是", "须停工检修"))
	rows = append(rows, row(4, at(2, 10, "09:03:00"), at(2, 10, "09:03:30"), 20, 1, 2, 18))
	visual := row(4, at(5, 10, "09:03:00"), "", "")
	visual[6] = "目视"
	rows = append(rows, visual)
	good := b2Sheet(t, b2Full, rows...)
	r = post(A, ent, good, nil, 200)
	sum := r["summary"].(map[string]any)
	if r["committed"] != false || sum["create"] != 13.0 || sum["skip"] != 1.0 || sum["leak"] != 2.0 || sum["retest"] != 1.0 || sum["mismatch"] != 1.0 || sum["error"] != nil {
		t.Fatal("preview", r)
	}
	if !strings.Contains(texts(r, "warnings"), "7000 与按示值、本底值、响应因子算出的 8998 不一致") || count(`SELECT count(*) FROM detection`) != 0 {
		t.Fatal("preview warnings", texts(r, "warnings"))
	}
	// Who may import: not a detector, not another organisation; the original agency is required.
	A.do("POST", "/api/admin/users", map[string]any{"username": "det-h", "display_name": "检测员", "roles": []string{"detector"}, "password": testPW}, 201)
	D := newClient(t, hs.URL)
	D.login("det-h")
	post(D, ent, good, commit, 403)
	post(B, ent, good, commit, 404)
	post(A, ent, good, map[string]string{"commit": "1", "provider": " "}, 400)

	r = post(A, ent, good, commit, 200)
	batch := str(r, "id")
	if r["committed"] != true || batch == "" || r["summary"].(map[string]any)["repair_open"] != 1.0 {
		t.Fatal("import", r)
	}
	if n := count(`SELECT count(*) FROM detection WHERE import_id = $1 AND source_level = 'import' AND device_sig = '' AND NOT device_verified AND source_file <> ''`, batch); n != 14 {
		t.Fatal("records", n)
	}
	// Values as in the sheet, times to the second.
	if n := count(`SELECT count(*) FROM detection WHERE point_id = $1 AND started_at = $2 AND ended_at = $2 + interval '30 seconds' AND sv = 28 AND detector_name = '张三'`,
		ids[0], time.Date(year, 2, 10, 9, 0, 5, 0, a.Loc)); n != 1 {
		t.Fatal("Excel time not kept")
	}
	if n := count(`SELECT count(*) FROM detection WHERE point_id = $1 AND sv = 7000 AND reading = 9000 AND is_leak`, ids[2]); n != 1 {
		t.Fatal("the sheet's value must stand")
	}
	if n := count(`SELECT count(*) FROM repair WHERE point_id = $1 AND status = 'closed' AND retest_id IS NOT NULL AND closed_at = $2`, ids[1], time.Date(year, 5, 12, 15, 0, 0, 0, a.Loc)); n != 1 {
		t.Fatal("repair of point 2")
	}
	if n := count(`SELECT count(*) FROM detection WHERE point_id = $1 AND kind = 'retest' AND detector_name = '原表未载' AND sv = 40`, ids[1]); n != 1 {
		t.Fatal("the detector of the re-test is not in the sheet")
	}
	if n := count(`SELECT count(*) FROM repair WHERE point_id = $1 AND status = 'open' AND NOT delayed AND delay_status = 'requested' AND delay_reason = '须停工检修'`, ids[2]); n != 1 {
		t.Fatal("repair of point 3")
	}
	// The same sheet again adds nothing.
	if r := post(A, ent, good, commit, 200); r["committed"] != false || r["summary"].(map[string]any)["unchanged"] != 13.0 {
		t.Fatal("second time", r)
	}
	// Nor does a sheet that says something else for a record already here; it is only pointed out.
	other := b2Sheet(t, b2Full, row(1, at(2, 10, "09:00:05"), at(2, 10, "09:00:35"), 90, 1, 2, 88), row(1, at(2, 10, "10:00:00"), at(2, 10, "10:00:30"), 30, 1, 2, 28))
	if r := post(A, ent, other, nil, 200); !strings.Contains(texts(r, "warnings"), "检测值 28 与表中的 88 不同；没有更新") || !strings.Contains(texts(r, "warnings"), "系统内当天 09:00:05 已有该密封点的检测记录") {
		t.Fatal("other values", r)
	}
	// Records stay append-only.
	if _, err := a.DB.Exec(ctx, `UPDATE detection SET import_id = NULL, source_level = 'direct' WHERE import_id = $1`, batch); err == nil {
		t.Fatal("the origin of a record can be changed")
	}

	// Self-check: without the importer's word on the instrument checks C4 fails everywhere, and C2
	// judges the whole year although the points were registered only now.
	check := func() (summary map[string]any, items map[string]string, process string) {
		t.Helper()
		sc := A.do("GET", fmt.Sprintf("/api/selfcheck?enterprise_id=%s&year=%d", ent, year), nil, 200)
		items = map[string]string{}
		for _, x := range sc["items"].([]any) {
			m := x.(map[string]any)
			for _, f := range m["findings"].([]any) {
				items[str(m, "point_id")] += str(f.(map[string]any), "rule") + ":" + str(f.(map[string]any), "severity") + " "
			}
		}
		return sc["summary"].(map[string]any), items, fmt.Sprint(sc["process"])
	}
	s, items, process := check()
	if s["C4"] != 4.0 || s["average"] != 4.0 || !strings.Contains(items[ids[3]], "C2:fail") || strings.Contains(items[ids[0]], "C2") || !strings.Contains(process, "其中 0 条") {
		t.Fatal("self-check", s, items, process)
	}
	emission := func() (cat string, hours float64) {
		t.Helper()
		run := str(A.do("POST", "/api/emission/runs", map[string]any{"enterprise_id": ent, "year": year, "kind": "annual"}, 200), "id")
		if err := a.DB.QueryRow(ctx, `SELECT category, hours FROM emission_point WHERE run_id = $1 AND point_id = $2`, run, ids[1]).Scan(&cat, &hours); err != nil {
			t.Fatal(err)
		}
		return cat, hours
	}
	if cat, _ := emission(); cat != "average" {
		t.Fatal("category", cat)
	}

	// Taking the batch back voids the records and cancels the orders; then the sheet goes in again.
	A.do("POST", "/api/import/detections/"+batch+"/void", map[string]any{"reason": " "}, 400)
	B.do("POST", "/api/import/detections/"+batch+"/void", map[string]any{"reason": "x"}, 404)
	D.do("POST", "/api/import/detections/"+batch+"/void", map[string]any{"reason": "x"}, 403)
	A.do("POST", "/api/import/detections/"+batch+"/void", map[string]any{"reason": "声明勾错了"}, 200)
	A.do("POST", "/api/import/detections/"+batch+"/void", map[string]any{"reason": "again"}, 400)
	if count(`SELECT count(*) FROM detection WHERE NOT voided`) != 0 || count(`SELECT count(*) FROM repair WHERE status <> 'cancelled'`) != 0 {
		t.Fatal("batch not voided")
	}
	r = post(A, ent, good, map[string]string{"commit": "1", "checks_confirmed": "1", "substantive_confirmed": "1", "note": "已核对纸质记录"}, 200)
	if r["committed"] != true {
		t.Fatal("import after void", r)
	}
	batch = str(r, "id")
	if s, _, process = check(); s["C4"] != nil || s["correlation"] != 3.0 || !strings.Contains(process, "其中 13 条") || !strings.Contains(process, "1 条的检测值与表中示值对不上") {
		t.Fatal("self-check with the importer's word", s, process)
	}
	if cat, hours := emission(); cat != "accessible_leak" || hours <= 0 {
		t.Fatal("accounting", cat, hours)
	}
	if l := A.do("GET", "/api/import/detections?enterprise_id="+ent, nil, 200)["items"].([]any); len(l) != 2 || str(l[0].(map[string]any), "provider") != "某检测公司" || l[1].(map[string]any)["voided"] != true {
		t.Fatal("batches", l)
	}

	// The importer's word does not outweigh a failed check in the system.
	A.do("POST", "/api/e/instrument", map[string]any{"model": "EXPEC 3100", "serial": "H-01", "detector_type": "FID"}, 201)

	// Reports: the annual report names the source; a detection report signed here leaves them out.
	if an := A.do("GET", fmt.Sprintf("/api/reports/annual?enterprise_id=%s&year=%d", ent, year), nil, 200); an["sources"].(map[string]any)["import"] != 14.0 {
		t.Fatal("annual sources", an["sources"])
	}

	// Round trip: our own 表 B.2 export goes into another enterprise with the same ledger and comes
	// out the same.
	ledger := func(e string) ([]byte, [][]string) {
		t.Helper()
		b, _ := A.raw(fmt.Sprintf("/api/reports/ledger.xlsx?enterprise_id=%s&year=%d", e, year), 200)
		f, err := excelize.OpenReader(bytes.NewReader(b))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		rs, err := f.GetRows("表B.2 检测台账")
		if err != nil {
			t.Fatal(err)
		}
		return b, rs[3:]
	}
	b, first := ledger(ent)
	ent2, group2, _ := setup("导入测试石化二")
	if group2 != group {
		t.Fatal("the two ledgers differ", group, group2)
	}
	if r := post(A, ent2, b, map[string]string{"commit": "1", "checks_confirmed": "1", "substantive_confirmed": "1"}, 200); r["committed"] != true {
		t.Fatal("round trip", r)
	}
	if _, second := ledger(ent2); len(first) != 13 || fmt.Sprint(first) != fmt.Sprint(second) {
		t.Fatalf("round trip differs\n%v\n%v", first, second)
	}

	if _, err := a.DB.Exec(ctx, `INSERT INTO instrument_check(id, org_id, instrument_id, kind, checked_at, passed, checked_by, values) SELECT gen_random_uuid(), i.org_id, i.id, 'zero_span', $1, false, u.id, '{}'
		FROM instrument i, app_user u WHERE i.serial = 'H-01' AND u.username = 'admin-h0'`, time.Date(year, 2, 10, 8, 0, 0, 0, a.Loc)); err != nil {
		t.Fatal(err)
	}
	if sc := A.do("GET", fmt.Sprintf("/api/selfcheck?enterprise_id=%s&year=%d", ent2, year), nil, 200); sc["summary"].(map[string]any)["C4"] != 4.0 {
		t.Fatal("failed check in the system", sc["summary"])
	}

	// A later leak from another sheet relies on the open order: no second order, and the first
	// batch cannot be taken back while it does.
	more := b2Sheet(t, b2Full, row(3, at(12, 1, "09:00:00"), at(12, 1, "09:00:30"), 9000, 1, 2, 8998))
	r = post(A, ent, more, commit, 200)
	if r["committed"] != true || !strings.Contains(texts(r, "warnings"), "已有未关闭的维修单") || count(`SELECT count(*) FROM repair WHERE point_id = $1 AND status <> 'cancelled'`, ids[2]) != 1 {
		t.Fatal("second order", r)
	}
	A.do("POST", "/api/import/detections/"+batch+"/void", map[string]any{"reason": "x"}, 400)
	A.do("POST", "/api/import/detections/"+str(r, "id")+"/void", map[string]any{"reason": "x"}, 200)
	// A manager imports, but voiding takes the right to void detections.
	A.do("POST", "/api/admin/users", map[string]any{"username": "mgr-h", "display_name": "经理", "roles": []string{"manager"}, "password": testPW}, 201)
	M := newClient(t, hs.URL)
	M.login("mgr-h")
	post(M, ent, more, nil, 200)
	M.do("POST", "/api/import/detections/"+batch+"/void", map[string]any{"reason": "x"}, 403)

	// Once an order of the batch has been worked on here, the batch stays.
	var rep string
	if err := a.DB.QueryRow(ctx, `SELECT id::text FROM repair WHERE point_id = $1 AND status = 'open'`, ids[2]).Scan(&rep); err != nil {
		t.Fatal(err)
	}
	A.do("POST", "/api/repairs/"+rep+"/actions", map[string]any{"at": time.Now().Add(-time.Hour), "method": "更换填料", "substantive": true}, 200)
	A.do("POST", "/api/import/detections/"+batch+"/void", map[string]any{"reason": "x"}, 400)
	if b, ct := A.raw("/api/import/detections/template.xlsx", 200); len(b) < 3000 || !strings.Contains(ct, "spreadsheetml") {
		t.Fatal("template", len(b), ct)
	}
}
