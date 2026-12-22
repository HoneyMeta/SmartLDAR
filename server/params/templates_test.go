package params

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenericPack(t *testing.T) {
	l, err := parse()
	if err != nil {
		t.Fatal(err)
	}
	p, ok := l.Pack("generic")
	if !ok || p.Kind != "template" || !p.Builtin {
		t.Fatal("generic template pack not loaded")
	}
	if len(l.UnitTypes()) != wantUnitTypes {
		t.Errorf("unit types = %d", len(l.UnitTypes()))
	}
	u, ok := l.UnitType("generic", "cdu")
	if !ok || len(u.Areas) == 0 || u.Pack != "generic" || !strings.Contains(u.Source, "示例") {
		t.Errorf("cdu template: %+v", u)
	}
	for _, u := range l.UnitTypes() {
		if !strings.Contains(u.Source, "净室") {
			t.Errorf("%s: source must say it is a clean-room example", u.Key)
		}
	}
	if len(l.EquipmentKinds()) < 10 {
		t.Errorf("equipment kinds = %d", len(l.EquipmentKinds()))
	}
}

func TestTemplatePackRules(t *testing.T) {
	bad := map[string]string{
		"standards in template pack": "key: x\nname: x\nkind: template\nstandards: [{key: A, code: a, title: a}]\n",
		"unit types in province":     "key: x\nname: x\nkind: province\nunit_types: [{key: a, name: a, source: s}]\n",
		"unknown equipment kind":     "key: x\nname: x\nkind: template\nunit_types: [{key: a, name: a, source: s, equipment_kinds: [nope]}]\n",
		"unknown component":          "key: x\nname: x\nkind: template\nequipment_kinds: [{key: a, name: a, components: [wheel]}]\n",
		"no source":                  "key: x\nname: x\nkind: template\nunit_types: [{key: a, name: a}]\n",
		"report not listed":          "key: x\nname: x\nkind: template\nreports: [{key: a, kind: detection, name: a, file: reports/a.docx, source: s}]\n",
		"report kind":                "key: x\nname: x\nkind: template\nreports: [{key: a, kind: annual, name: a, file: reports/a.docx, source: s}]\nfiles: [{path: reports/a.docx, sha256: " + strings.Repeat("0", 64) + "}]\n",
		"path traversal":             "key: x\nname: x\nkind: template\nfiles: [{path: reports/../a.docx, sha256: " + strings.Repeat("0", 64) + "}]\n",
		"sub folder":                 "key: x\nname: x\nkind: template\nfiles: [{path: reports/x/a.docx, sha256: " + strings.Repeat("0", 64) + "}]\n",
	}
	for name, y := range bad {
		l, _ := parse()
		p, err := ParsePack([]byte(y))
		if err == nil {
			err = l.AddPack(p)
		}
		if err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

const tplPack = `key: acme
name: 某集团版式
kind: template
version: "%s"
reports:
  - {key: detect, kind: detection, name: 集团检测报告, file: reports/detect.docx, source: 集团提供, license: 客户授权}
files:
  - {path: reports/detect.docx, sha256: %s}
`

func packZip(t *testing.T, files map[string][]byte) []byte {
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	for name, data := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write(data)
	}
	_ = zw.Close()
	return b.Bytes()
}

func TestInstallPackZip(t *testing.T) {
	l, err := parse()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	docx := []byte("PK fake docx for the hash")
	yml := func(ver, hash string) []byte { return []byte(fmt.Sprintf(tplPack, ver, hash)) }
	ok := func(r *PackReport, b []byte) error { return nil }

	// Wrong hash, unlisted file, file outside reports/, failing template check.
	cases := map[string][]byte{
		"hash":     packZip(t, map[string][]byte{"pack.yaml": yml("1", strings.Repeat("a", 64)), "reports/detect.docx": docx}),
		"unlisted": packZip(t, map[string][]byte{"pack.yaml": yml("1", sha(docx)), "reports/detect.docx": docx, "reports/extra.docx": docx}),
		"outside":  packZip(t, map[string][]byte{"pack.yaml": yml("1", sha(docx)), "reports/detect.docx": docx, "evil.exe": docx}),
		"missing":  packZip(t, map[string][]byte{"pack.yaml": yml("1", sha(docx))}),
		"bad sig":  packZip(t, map[string][]byte{"pack.yaml": yml("1", sha(docx)), "pack.yaml.sig": []byte("AAAA"), "reports/detect.docx": docx}),
	}
	for name, z := range cases {
		if _, err := l.InstallPackZip(dir, z, ok); err == nil {
			t.Errorf("%s: installed", name)
		}
	}
	good := packZip(t, map[string][]byte{"pack.yaml": yml("1", sha(docx)), "reports/detect.docx": docx})
	if _, err := l.InstallPackZip(dir, good, func(*PackReport, []byte) error { return errors.New("macro") }); err == nil {
		t.Error("template check ignored")
	}
	if _, ok := l.Pack("acme"); ok {
		t.Fatal("a refused install loaded the pack")
	}

	p, err := l.InstallPackZip(dir, good, ok)
	if err != nil {
		t.Fatal(err)
	}
	b, r, err := l.ReportFile("acme", "detect")
	if err != nil || !bytes.Equal(b, docx) || r.SHA256 != sha(docx) || p.Signed {
		t.Fatalf("read back: %v", err)
	}
	// Upgrade in place; no .old or temporary folder is left.
	docx2 := []byte("PK second version")
	if _, err := l.InstallPackZip(dir, packZip(t, map[string][]byte{"pack.yaml": yml("2", sha(docx2)), "reports/detect.docx": docx2}), ok); err != nil {
		t.Fatal(err)
	}
	if b, _, _ := l.ReportFile("acme", "detect"); !bytes.Equal(b, docx2) {
		t.Error("upgrade not in place")
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 || entries[0].Name() != "acme" {
		t.Errorf("leftovers: %v", entries)
	}
	// A file changed on disk is refused on read and marked when loading.
	if err := os.WriteFile(filepath.Join(dir, "acme", "reports", "detect.docx"), []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := l.ReportFile("acme", "detect"); err == nil {
		t.Error("tampered file read")
	}
	_ = os.MkdirAll(filepath.Join(dir, "acme.old"), 0o755)
	_ = os.MkdirAll(filepath.Join(dir, ".tmp-acme-1"), 0o755)
	l2, _ := parse()
	_, problems := l2.LoadDir(dir)
	if len(problems) != 1 {
		t.Errorf("problems = %v", problems)
	}
	if p, _ := l2.Pack("acme"); p == nil || p.Reports[0].Broken == "" {
		t.Error("tampered report not marked")
	}
	if _, err := os.Stat(filepath.Join(dir, "acme.old")); err == nil {
		t.Error(".old not cleaned")
	}
	// A pack with files cannot come as a bare pack.yaml.
	if _, err := l.InstallPack(dir, yml("3", sha(docx)), nil); err == nil {
		t.Error("pack.yaml with files installed without them")
	}
}
