package main

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"html"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// miniDocx is the smallest Word file the template whitelist accepts, with body as the document body.
func miniDocx(body string) []byte {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name, s string) {
		w, _ := zw.Create(name)
		_, _ = w.Write([]byte(s))
	}
	const head = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>`
	add("[Content_Types].xml", head+`<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">`+
		`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/>`+
		`<Default Extension="png" ContentType="image/png"/>`+
		`<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`)
	add("_rels/.rels", head+`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`+
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`)
	add("word/_rels/document.xml.rels", head+`<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"></Relationships>`)
	add("word/document.xml", head+`<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" `+
		`xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><w:body>`+body+
		`<w:sectPr><w:pgSz w:w="11906" w:h="16838"/></w:sectPr></w:body></w:document>`)
	_ = zw.Close()
	return buf.Bytes()
}

func wp(text string) string {
	return `<w:p><w:r><w:t xml:space="preserve">` + text + `</w:t></w:r></w:p>`
}

func loopTable(text string) string {
	return `<w:tbl><w:tr><w:tc>` + wp(text) + `</w:tc></w:tr></w:tbl>`
}

// docxPart reads one part of a Word file.
func docxPart(t *testing.T, docx []byte, name string) string {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(docx), int64(len(docx)))
	if err != nil {
		t.Fatal("not a zip:", err)
	}
	for _, f := range zr.File {
		if f.Name == name {
			rc, _ := f.Open()
			b, _ := io.ReadAll(rc)
			rc.Close()
			return string(b)
		}
	}
	return ""
}

var tagRe = regexp.MustCompile(`<[^>]+>`)

// docLines is the text of the document body, one line per paragraph.
func docLines(t *testing.T, docx []byte) []string {
	t.Helper()
	x := strings.ReplaceAll(docxPart(t, docx, "word/document.xml"), "</w:p>", "\n")
	return strings.Split(html.UnescapeString(tagRe.ReplaceAllString(x, "")), "\n")
}

// line returns the fields of the line that starts with prefix|.
func line(t *testing.T, lines []string, prefix string) []string {
	t.Helper()
	for _, l := range lines {
		if strings.HasPrefix(l, prefix+"|") {
			return strings.Split(l, "|")[1:]
		}
	}
	t.Fatalf("no line %s| in %q", prefix, lines)
	return nil
}

func linesWith(lines []string, prefix string) []string {
	var out []string
	for _, l := range lines {
		if strings.HasPrefix(l, prefix+"|") {
			out = append(out, l)
		}
	}
	return out
}

// sendFile is postFile for any method.
func (c *client) sendFile(method, path, name string, data []byte, fields map[string]string, want int) map[string]any {
	c.t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	for k, v := range fields {
		_ = mw.WriteField(k, v)
	}
	fw, _ := mw.CreateFormFile("file", name)
	_, _ = fw.Write(data)
	_ = mw.Close()
	req, _ := http.NewRequest(method, c.base+path, &buf)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("X-SmartLDAR", "1")
	return c.send(req, want)
}

func packZip(t *testing.T, yml string, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.Create("pack.yaml")
	_, _ = w.Write([]byte(yml))
	for n, b := range files {
		w, _ := zw.Create(n)
		_, _ = w.Write(b)
	}
	_ = zw.Close()
	return buf.Bytes()
}

func hexSHA(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// TestReportTemplates covers docs/design-templates.md: the report data against the records,
// the permissions, the seal, defaults and archiving, template packs in use and unit templates.
func TestReportTemplates(t *testing.T) {
	a, hs := testApp(t)
	ctx := context.Background()
	if _, err := createOrgAdmin(ctx, a, "测试检测公司", "agency", "admin-t", "管理员", testPW, false); err != nil {
		t.Fatal(err)
	}
	if _, err := createOrgAdmin(ctx, a, "另一家单位", "agency", "admin-u", "管理员乙", testPW, false); err != nil {
		t.Fatal(err)
	}
	A := newClient(t, hs.URL)
	A.login("admin-t")
	U := newClient(t, hs.URL)
	U.login("admin-u")

	ent := str(A.do("POST", "/api/e/enterprise", map[string]any{"name": "模板测试化工", "industry": "other", "province": "测试省"}, 201), "id")
	A.do("POST", "/api/admin/users", map[string]any{"username": "rep-t", "display_name": "维修员", "roles": []string{"repairer"}, "password": testPW}, 201)
	A.do("POST", "/api/admin/users", map[string]any{"username": "view-t", "display_name": "查看者", "roles": []string{"viewer"}, "password": testPW}, 201)
	A.do("POST", "/api/admin/users", map[string]any{"username": "cli-t", "display_name": "企业用户", "roles": []string{"client"}, "enterprise_ids": []string{ent}, "password": testPW}, 201)
	R, V, C := newClient(t, hs.URL), newClient(t, hs.URL), newClient(t, hs.URL)
	R.login("rep-t")
	V.login("view-t")
	C.login("cli-t")

	unit := str(A.do("POST", "/api/e/unit", map[string]any{"enterprise_id": ent, "code": "401001", "name": "测试装置", "unit_type": "other",
		"accounting_industry": "other", "standard": "GB37822"}, 201), "id")
	area := str(A.do("POST", "/api/e/area", map[string]any{"enterprise_id": ent, "unit_id": unit, "code": "01", "name": "一区"}, 201), "id")
	sha := A.upload("p.png", testPNG(400, 300))
	point := func() string {
		g := str(A.do("POST", "/api/groups", map[string]any{"enterprise_id": ent, "unit_id": unit, "area_id": area}, 201), "id")
		photo := str(A.do("POST", "/api/groups/"+g+"/photos", map[string]any{"sha256": sha, "kind": "overview"}, 201), "id")
		mk := A.do("POST", "/api/groups/"+g+"/marking", map[string]any{"photo_id": photo, "points": []any{map[string]any{"component": "valve", "medium": "gas", "x": 0.5, "y": 0.5}}}, 200)
		return str(mk["created"].([]any)[0].(map[string]any), "id")
	}
	p1, p2 := point(), point()
	point()
	inst := str(A.do("POST", "/api/e/instrument", map[string]any{"model": "EXPEC 3100", "serial": "TPL-1", "detector_type": "FID"}, 201), "id")

	// Yesterday at 10:00: the checks below fall on that day or the day before, whatever the time now.
	y := time.Now().In(a.Loc).AddDate(0, 0, -1)
	at := time.Date(y.Year(), y.Month(), y.Day(), 10, 0, 0, 0, a.Loc)
	from, to := at.AddDate(0, 0, -10).Format("2006-01-02"), time.Now().In(a.Loc).Format("2006-01-02")
	detect := func(pt string, reading float64) map[string]any {
		res := A.do("POST", "/api/detections", map[string]any{"items": []any{map[string]any{"id": uuid.NewString(), "point_id": pt, "kind": "initial",
			"started_at": at, "ended_at": at.Add(20 * time.Second), "instrument_id": inst, "reading": reading, "background": 0, "source_level": "manual"}}}, 200)["results"].([]any)
		r := res[0].(map[string]any)
		if r["status"] != "created" {
			t.Fatal("detection", r)
		}
		return r
	}
	leak := detect(p1, 12000)
	detect(p2, 50)
	if leak["is_leak"] != true || str(leak, "repair_id") == "" {
		t.Fatal("leak", leak)
	}
	repair := str(leak, "repair_id")

	// Checks: one for the enterprise; one without an enterprise on the day the instrument worked
	// here (counted); one without an enterprise the day before (not counted); one voided.
	check := func(entID any, when time.Time) string {
		id := uuid.NewString()
		A.do("POST", "/api/qc/checks", map[string]any{"id": id, "instrument_id": inst, "enterprise_id": entID, "kind": "zero_span", "checked_at": when,
			"zero": 0.5, "spans": []any{map[string]any{"standard": 2000, "reading": 2010}}}, 200)
		return id
	}
	check(ent, at.Add(-2*time.Hour))
	check(nil, at.Add(-time.Hour))
	check(nil, at.Add(-24*time.Hour))
	voided := check(ent, at.Add(-3*time.Hour))
	if _, err := a.DB.Exec(ctx, `UPDATE instrument_check SET voided = true WHERE id = $1`, voided); err != nil {
		t.Fatal(err)
	}

	// Dictionaries and the list: the built-in templates are there for everyone allowed.
	list := A.do("GET", "/api/report-templates", nil, 200)
	if len(list["kinds"].([]any)) != 3 || list["can"].(map[string]any)["manage"] != true || list["can"].(map[string]any)["seal"] != true {
		t.Fatal("template list", list["kinds"], list["can"])
	}
	if rl := R.do("GET", "/api/report-templates", nil, 200); rl["can"].(map[string]any)["repair_order"] != true || rl["can"].(map[string]any)["detection"] != false || rl["seal"] != nil {
		t.Fatal("repairer list", rl["can"], rl["seal"])
	}
	V.do("GET", "/api/report-templates", nil, 403)
	C.do("GET", "/api/report-templates", nil, 403)

	// Uploads: refused with every problem listed; then accepted.
	bad := A.postFile("/api/report-templates", "bad.docx", miniDocx(wp("{{nosuch.key}}")+wp("{{#leaks}}")), map[string]string{"kind": "detection", "name": "坏模板"}, 400)
	probs := bad["error"].(map[string]any)["problems"].([]any)
	if len(probs) < 2 || str(probs[0].(map[string]any), "code") == "" {
		t.Fatal("problems", bad)
	}
	R.postFile("/api/report-templates", "t.docx", miniDocx(wp("x")), map[string]string{"kind": "detection", "name": "x"}, 403)
	detTpl := miniDocx(wp("T|{{total.controlled}}|{{total.detected}}|{{total.leaks}}|{{total.severe}}|{{enterprise.name}}") +
		loopTable("{{#leaks}}L|{{code}}|{{sv}}|{{severe}}{{/leaks}}") + wp("{{%seal}}"))
	up := A.postFile("/api/report-templates", "检测报告.docx", detTpl, map[string]string{"kind": "detection", "name": "测试检测报告"}, 200)
	ref := str(up, "ref")
	qcRef := str(A.postFile("/api/report-templates", "qc.docx", miniDocx(wp("Q|{{checks.count}}|{{checks.failed}}")+
		loopTable("{{#checks}}C|{{time}}|{{passed}}{{/checks}}")), map[string]string{"kind": "qc_records", "name": "测试质控记录"}, 200), "ref")

	render := func(c *client, q url.Values, want int) []byte {
		t.Helper()
		b, _ := c.raw("/api/reports/template.docx?"+q.Encode(), want)
		return b
	}
	period := func(kind, tpl string) url.Values {
		return url.Values{"kind": {kind}, "enterprise_id": {ent}, "from": {from}, "to": {to}, "template": {tpl}}
	}
	count := func(where string) string {
		var n int
		if err := a.DB.QueryRow(ctx, `SELECT count(*) FROM detection WHERE enterprise_id = $1 AND NOT voided AND kind IN ('periodic', 'initial', 'nonroutine') AND `+where, ent).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(n)
	}
	expectTotals := func(lines []string) {
		t.Helper()
		got := line(t, lines, "T")
		want := []string{"3", count("true"), count("is_leak"), count("is_leak AND sv >= 10000"), "模板测试化工"}
		if strings.Join(got, "|") != strings.Join(want, "|") {
			t.Fatalf("totals %v, want %v", got, want)
		}
	}
	lines := docLines(t, render(A, period("detection", ref), 200))
	expectTotals(lines)
	if l := linesWith(lines, "L"); len(l) != 1 || !strings.Contains(l[0], "|12000.00|是") {
		t.Fatal("leak rows", l)
	}
	q := line(t, docLines(t, render(A, period("qc_records", qcRef), 200)), "Q")
	if q[0] != "2" || q[1] != "0" {
		t.Fatal("checks in scope (own + same-day null enterprise, not voided)", q)
	}

	// Permissions: the repairer prints repair orders only; viewer and client print nothing.
	ro := url.Values{"kind": {"repair_order"}, "repair_id": {repair}}
	ord := strings.Join(docLines(t, render(R, ro, 200)), "\n")
	if !strings.Contains(ord, "12000.00") || !strings.Contains(ord, "24:00") {
		t.Fatal("repair order", ord)
	}
	render(R, period("detection", ""), 403)
	render(V, ro, 403)
	render(C, ro, 403)
	render(C, period("detection", ""), 403)
	render(U, ro, 404)                       // another organization's repair
	render(U, period("detection", ref), 404) // another organization's enterprise
	render(A, url.Values{"kind": {"repair_order"}, "repair_id": {"not-a-uuid"}}, 404)

	// The seal: needs report.seal and an uploaded seal; audited with the hashes.
	sealed := period("detection", ref)
	sealed.Set("seal", "1")
	render(A, sealed, 400) // no seal yet
	A.sendFile("PUT", "/api/report-templates/seal", "seal.txt", []byte("not an image"), nil, 400)
	R.sendFile("PUT", "/api/report-templates/seal", "seal.png", testPNG(300, 300), nil, 403)
	si := A.sendFile("PUT", "/api/report-templates/seal", "seal.png", testPNG(300, 300), nil, 200)
	if si["width"] != 300.0 {
		t.Fatal("seal", si)
	}
	if img, mime := A.raw("/api/report-templates/seal", 200); mime != "image/png" || len(img) == 0 {
		t.Fatal("seal image", mime)
	}
	R.raw("/api/report-templates/seal", 403)
	ro.Set("seal", "1")
	render(R, ro, 400) // the repairer has no report.seal
	out := render(A, sealed, 200)
	if docxPart(t, out, "word/media/smartldar_seal1.png") == "" {
		t.Fatal("seal image not in the report")
	}
	var tsum, osum string
	if err := a.DB.QueryRow(ctx, `SELECT detail->>'template_sha256', detail->>'output_sha256' FROM audit_log WHERE action = 'seal' ORDER BY at DESC LIMIT 1`).Scan(&tsum, &osum); err != nil {
		t.Fatal("seal audit", err)
	}
	if osum != hexSHA(out) || tsum != str(up, "sha256") {
		t.Fatal("seal audit hashes", tsum, osum)
	}
	// The seal never leaves through the other report and file routes.
	annual, _ := A.raw(fmt.Sprintf("/api/reports/annual.docx?enterprise_id=%s&year=%d", ent, at.Year()), 200)
	if strings.Contains(string(annual), "smartldar_seal") {
		t.Fatal("seal in the annual report")
	}
	var sealSHA string
	_ = a.DB.QueryRow(ctx, `SELECT sha256 FROM org_seal`).Scan(&sealSHA)
	A.raw("/api/files/"+sealSHA, 404)

	// Defaults: chosen per kind, used when no template is given; the default cannot be archived.
	A.do("PUT", "/api/report-templates/default", map[string]any{"kind": "qc_records", "ref": ref}, 400) // another kind
	R.do("PUT", "/api/report-templates/default", map[string]any{"kind": "detection", "ref": ref}, 403)
	A.do("PUT", "/api/report-templates/default", map[string]any{"kind": "detection", "ref": ref}, 200)
	expectTotals(docLines(t, render(A, period("detection", ""), 200)))
	id := strings.TrimPrefix(ref, "upload:")
	A.do("POST", "/api/report-templates/"+id+"/archive", map[string]any{"archived": true}, 400)
	A.do("PUT", "/api/report-templates/default", map[string]any{"kind": "detection", "ref": "builtin:detection"}, 200)
	A.do("POST", "/api/report-templates/"+id+"/archive", map[string]any{"archived": true}, 200)
	render(A, period("detection", ref), 400) // archived: an error, never a fallback
	if f, _ := A.raw("/api/report-templates/file?ref="+url.QueryEscape(ref), 200); hexSHA(f) != str(up, "sha256") {
		t.Fatal("download of the cleaned template")
	}
	U.raw("/api/report-templates/file?ref="+url.QueryEscape(ref), 400)
	A.do("PUT", "/api/report-templates/default", map[string]any{"kind": "detection", "ref": ref}, 400) // archived

	// Voided records leave the report.
	A.do("POST", "/api/detections/"+str(leak, "id")+"/void", map[string]any{"reason": "测试作废"}, 200)
	A.do("POST", "/api/report-templates/"+id+"/archive", map[string]any{"archived": false}, 200)
	lines = docLines(t, render(A, period("detection", ref), 200))
	expectTotals(lines)
	if line(t, lines, "T")[2] != "0" {
		t.Fatal("voided leak still counted", lines)
	}

	// Template packs: installed from a zip; a pack template that is a default cannot go away.
	tplDoc := miniDocx(wp("P|{{total.detected}}"))
	pack := func(withReport bool) []byte {
		y := "key: ittpl\nname: 集成测试模板包\nkind: template\nversion: \"1\"\n"
		if !withReport {
			return packZip(t, y, nil)
		}
		y += "reports:\n  - {key: det, kind: detection, name: 包内检测报告, file: reports/det.docx, source: 集成测试}\n" +
			"files:\n  - {path: reports/det.docx, sha256: " + hexSHA(tplDoc) + "}\n"
		return packZip(t, y, map[string][]byte{"reports/det.docx": tplDoc})
	}
	A.postFile("/api/params/packs", "ittpl.zip", packZip(t, "key: ittpl\nname: x\nkind: template\nversion: \"1\"\n", map[string][]byte{"reports/x.docx": tplDoc}), nil, 400) // unlisted file
	A.postFile("/api/params/packs", "ittpl.zip", pack(true), nil, 200)
	t.Cleanup(func() { _ = a.Params.RemovePack("ittpl") })
	A.do("PUT", "/api/report-templates/default", map[string]any{"kind": "detection", "ref": "pack:ittpl/det"}, 200)
	if p := line(t, docLines(t, render(A, period("detection", ""), 200)), "P"); p[0] != count("true") {
		t.Fatal("pack template", p)
	}
	A.postFile("/api/params/packs", "ittpl.zip", pack(false), nil, 409)
	A.do("DELETE", "/api/params/packs/ittpl", nil, 409)
	A.do("PUT", "/api/report-templates/default", map[string]any{"kind": "detection", "ref": "builtin:detection"}, 200)
	A.do("DELETE", "/api/params/packs/ittpl", nil, 200)
	render(A, period("detection", "pack:ittpl/det"), 400)

	// Unit templates: a unit and its areas in one step; no standard or accounting industry is set
	// for the user, and a failing area takes the unit back with it.
	ut := A.do("GET", "/api/unit-templates", nil, 200)
	if len(ut["unit_types"].([]any)) < wantUnitTypes || len(ut["equipment_kinds"].([]any)) < 14 {
		t.Fatal("unit templates", len(ut["unit_types"].([]any)), len(ut["equipment_kinds"].([]any)))
	}
	C.do("POST", "/api/units/from-template", map[string]any{"pack": "generic", "template": "cdu", "unit": map[string]any{"enterprise_id": ent}}, 403)
	A.do("POST", "/api/units/from-template", map[string]any{"pack": "generic", "template": "cdu",
		"unit": map[string]any{"enterprise_id": ent, "code": "402001", "name": "常减压"}}, 400) // standard and industry are the user's
	nu := A.do("POST", "/api/units/from-template", map[string]any{"pack": "generic", "template": "cdu",
		"unit": map[string]any{"enterprise_id": ent, "code": "402001", "name": "常减压", "standard": "GB31570", "accounting_industry": "refining"}}, 200)
	var areas int
	_ = a.DB.QueryRow(ctx, `SELECT count(*) FROM area WHERE unit_id = $1`, str(nu, "id")).Scan(&areas)
	if nu["unit_type"] != "petrochemical" || areas != 5 {
		t.Fatal("unit from template", nu["unit_type"], areas)
	}
	A.do("POST", "/api/units/from-template", map[string]any{"pack": "generic", "template": "cdu", "areas": []any{map[string]any{"code": "01", "name": "甲"}, map[string]any{"code": "01", "name": "乙"}},
		"unit": map[string]any{"enterprise_id": ent, "code": "402002", "name": "x", "standard": "GB31570", "accounting_industry": "refining"}}, 400)
	A.do("POST", "/api/units/from-template", map[string]any{"pack": "generic", "template": "cdu", "areas": []any{map[string]any{"code": "01", "name": "甲"}, map[string]any{"code": "02", "name": "乙\u0000"}},
		"unit": map[string]any{"enterprise_id": ent, "code": "402003", "name": "回滚", "standard": "GB31570", "accounting_industry": "refining"}}, 500)
	var n int
	_ = a.DB.QueryRow(ctx, `SELECT count(*) FROM unit WHERE code IN ('402002', '402003')`).Scan(&n)
	if n != 0 {
		t.Fatal("unit kept after a failed area", n)
	}
}
