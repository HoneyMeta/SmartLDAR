package params

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// testPack is synthetic: its values only exercise the strictest-wins rules.
const testPack = `
key: testprov
name: 测试省地方标准包
kind: province
region: 测试省
version: "1"
checked: "2026-12-21"
standards:
  - key: TEST_LOCAL
    code: "DB99/ 1—2026"
    title: 测试用地方标准
    applies_to: [GB37822, GB31570]
    leak:
      comparator: ge
      clause: "5.1"
      values:
        - {medium_class: gas, general: 1000}
        - {medium_class: volatile_liquid, general: 2000}
        - {medium_class: other_liquid, components: [pump], general: 300}
    frequency:
      - {components: [valve, agitator], months: 3, clause: "5.2"}
    repair: {first_days: 3, complete_days: 20, clause: "5.3"}
    record_years: {value: 6, clause: "5.4"}
  - key: TEST_LOCAL2
    code: "DB99/ 2—2026"
    title: 测试用地方标准二
    repair: {first_days: 5, complete_days: 10, clause: "6.1", delay_text: 测试延迟条款}
    initial: {days: 15, clause: "6.2"}
  - key: TEST_REF
    code: "DB99/ 3—2026"
    title: 只列出、未核对数值的标准
pending:
  - {code: "DB99/ 3—2026", title: 只列出, text: 待核对原文}
notes: |
  ## 测试省：说明
  source: DB99/ 1—2026
  测试条目。
`

func testLibrary(t *testing.T) *Library {
	t.Helper()
	l, err := parse()
	if err != nil {
		t.Fatal(err)
	}
	p, err := ParsePack([]byte(testPack))
	if err != nil {
		t.Fatal(err)
	}
	if err := l.AddPack(p); err != nil {
		t.Fatal(err)
	}
	return l
}

func TestPackLayers(t *testing.T) {
	l := testLibrary(t)
	if s, _ := l.Standard("TEST_LOCAL"); s.Layer != "local" || s.Region != "测试省" || s.Pack != "testprov" || s.Status != "verified" {
		t.Fatalf("layer fields: %+v", s)
	}
	if s, _ := l.Standard("TEST_REF"); s.Status != "reference" {
		t.Fatalf("status of a standard without values: %s", s.Status)
	}
	if !l.IsLocal("TEST_LOCAL") || l.IsLocal("GB37822") || countPack(l.LocalStandards(), "testprov") != 3 {
		t.Fatal("local listing")
	}

	leak := func(key, medium, comp string, keyRegion bool) LeakThreshold {
		t.Helper()
		th, err := l.LeakFor(key, keyRegion, medium, comp)
		if err != nil {
			t.Fatal(key, err)
		}
		return th
	}
	// Local lower value wins and says so.
	th := leak("GB37822+TEST_LOCAL", "gas", "valve", false)
	if th.Value != 1000 || th.Comparator != "ge" || th.Ref.Standard != "TEST_LOCAL" || !strings.Contains(th.Ref.String(), "就严执行，国家标准为 5000") {
		t.Fatalf("gas: %+v %s", th, th.Ref)
	}
	// Equal value: GB 37822 key region 2000 “超过” against local 2000 “大于等于” → the local one.
	if th := leak("GB37822+TEST_LOCAL", "light_liquid", "valve", true); th.Value != 2000 || th.Comparator != "ge" {
		t.Fatalf("tie: %+v", th)
	}
	// GB 31570 already 2000 “大于等于”: stays national.
	if th := leak("GB31570+TEST_LOCAL", "light_liquid", "valve", false); th.Ref.Standard != "GB31570" {
		t.Fatalf("national kept: %+v", th)
	}
	// Component rows.
	if th := leak("GB37822+TEST_LOCAL", "heavy_liquid", "pump", false); th.Value != 300 {
		t.Fatalf("component row: %+v", th)
	}
	if th := leak("GB37822+TEST_LOCAL", "heavy_liquid", "valve", false); th.Value != 2000 || th.Ref.Standard != "GB37822" {
		t.Fatalf("component row must not apply to valve: %+v", th)
	}
	// applies_to: not for GB 31571 units.
	if th := leak("GB31571+TEST_LOCAL", "gas", "valve", false); th.Value != 2000 || th.Ref.Standard != "GB31571" {
		t.Fatalf("applies_to: %+v", th)
	}
	// A plain key behaves as before.
	if th := leak("GB37822", "gas", "", false); th.Value != 5000 {
		t.Fatalf("plain: %+v", th)
	}
	// A removed pack is an error, never a silent fallback to the national value.
	if _, err := l.Leak("GB37822+GONE", false, "gas"); err == nil {
		t.Fatal("unknown local standard accepted")
	}

	// Frequency: shorter wins; equal replaces an assumption; undefined components keep national.
	f, err := l.Frequency("GB37822+TEST_LOCAL", "valve", "gas")
	if err != nil || f.Months != 3 || f.Ref.Standard != "TEST_LOCAL" || !strings.Contains(f.Ref.Note, "每 6 个月") {
		t.Fatalf("valve: %+v %v", f, err)
	}
	if f, _ := l.Frequency("GB37822+TEST_LOCAL", "flange", "gas"); f.Months != 12 {
		t.Fatalf("flange: %+v", f)
	}
	if f, _ := l.Frequency("GB31570+TEST_LOCAL", "agitator", "gas"); f.Months != 3 || f.Assumption || f.Ref.Standard != "TEST_LOCAL" {
		t.Fatalf("assumption replaced: %+v", f)
	}

	// Repair: shortest first and completion deadlines, possibly from different standards.
	r, ref, err := l.RepairRule("GB37822+TEST_LOCAL+TEST_LOCAL2")
	if err != nil || r.FirstDays != 3 || r.CompleteDays != 10 || r.DelayText != "测试延迟条款" {
		t.Fatalf("repair: %+v %v", r, err)
	}
	if s := ref.String(); !strings.Contains(s, "DB99/ 1—2026 5.3（首次维修）") || !strings.Contains(s, "DB99/ 2—2026 6.1（完成修复）") {
		t.Fatalf("repair ref: %s", s)
	}
	if _, ref, _ := l.RepairRule("GB37822+TEST_REF"); ref.Standard != "GB37822" || strings.Contains(ref.String(), "（") {
		t.Fatalf("plain repair ref: %s", ref)
	}
	if d, ref, _ := l.InitialDays("GB37822+TEST_LOCAL2"); d != 15 || ref.Standard != "TEST_LOCAL2" {
		t.Fatalf("initial: %d %v", d, ref)
	}
	if d, _, _ := l.InitialDays("GB37822"); d != 90 {
		t.Fatalf("initial national: %d", d)
	}
	if y := l.RecordYears("GB37822+TEST_LOCAL"); y != 6 {
		t.Fatalf("record years: %d", y)
	}
	if y := l.RecordYears("GB31571+TEST_LOCAL"); y != 5 {
		t.Fatalf("record years outside applies_to: %d", y)
	}
	if k := ComposeKey("GB37822", []string{"A", "B"}); k != "GB37822+A+B" {
		t.Fatal(k)
	}
	if b, ls := SplitKey("GB37822"); b != "GB37822" || len(ls) != 0 {
		t.Fatal("split plain")
	}
}

func TestPackValidation(t *testing.T) {
	bad := map[string]string{
		"comparator": `{comparator: lt, clause: "1", values: [{medium_class: gas, general: 1}]}`,
		"medium":     `{comparator: gt, clause: "1", values: [{medium_class: liquid, general: 1}]}`,
		"component":  `{comparator: gt, clause: "1", values: [{medium_class: gas, components: [pipe], general: 1}]}`,
		"value":      `{comparator: gt, clause: "1", values: [{medium_class: gas, general: 0}]}`,
	}
	for name, leak := range bad {
		l, _ := parse()
		p, err := ParsePack([]byte("key: x\nname: x\nkind: province\nstandards:\n  - {key: X1, code: c, title: t, leak: " + leak + "}\n"))
		if err != nil {
			t.Fatal(name, err)
		}
		if err := l.AddPack(p); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	for name, doc := range map[string]string{
		"national key":   "key: x\nname: x\nkind: province\nstandards:\n  - {key: GB37822, code: c, title: t}\n",
		"applies_to":     "key: x\nname: x\nkind: province\nstandards:\n  - {key: X1, code: c, title: t, applies_to: [DB1]}\n",
		"kind":           "key: x\nname: x\nkind: other\n",
		"plus in key":    "key: x\nname: x\nkind: province\nstandards:\n  - {key: A+B, code: c, title: t}\n",
		"repair":         "key: x\nname: x\nkind: province\nstandards:\n  - {key: X1, code: c, title: t, repair: {first_days: 10, complete_days: 5, clause: c}}\n",
		"national layer": "key: x\nname: x\nkind: province\nstandards:\n  - {key: X1, layer: national, code: c, title: t}\n",
	} {
		l, _ := parse()
		p, err := ParsePack([]byte(doc))
		if err != nil {
			t.Fatal(name, err)
		}
		if err := l.AddPack(p); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if _, err := ParsePack([]byte("key: x\nname: x\nkind: province\nunknown_field: 1\n")); err == nil {
		t.Error("unknown field accepted")
	}
	l := testLibrary(t)
	p, _ := ParsePack([]byte(testPack))
	if err := l.AddPack(p); err == nil {
		t.Error("pack loaded twice")
	}
}

func TestPackDirAndSignature(t *testing.T) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	old := TrustedKeys
	TrustedKeys = []string{base64.StdEncoding.EncodeToString(pub)}
	defer func() { TrustedKeys = old }()

	dir := t.TempDir()
	write := func(key, body string, sign bool) {
		d := filepath.Join(dir, key)
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "pack.yaml"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		if sign {
			sig, err := SignPack(priv.Seed(), []byte(body))
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(d, "pack.yaml.sig"), sig, 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	write("a", testPack, true)
	write("b", "key: b\nname: 自定义\nkind: industry\nstandards:\n  - {key: B1, code: Q/B 1, title: 企业内控}\n", false)
	write("c", "key: c\nname: 坏包\nkind: nope\n", false)

	l, _ := parse()
	loaded, problems := l.LoadDir(dir)
	if strings.Join(loaded, ",") != "testprov,b" || len(problems) != 1 {
		t.Fatalf("loaded %v problems %v", loaded, problems)
	}
	if p, _ := l.Pack("testprov"); !p.Signed || p.Builtin {
		t.Fatalf("signed pack: %+v", p)
	}
	if p, _ := l.Pack("b"); p.Signed {
		t.Fatal("unsigned pack marked signed")
	}
	if s, _ := l.Standard("B1"); s.Layer != "industry" {
		t.Fatalf("industry layer: %s", s.Layer)
	}
	// Loading the same directory again changes nothing.
	if loaded, problems := l.LoadDir(dir); len(loaded) != 0 || len(problems) != 1 {
		t.Fatalf("reload: %v %v", loaded, problems)
	}
	// A modified file no longer verifies.
	if VerifyPack([]byte(testPack+"#"), []byte(mustRead(t, filepath.Join(dir, "a", "pack.yaml.sig")))) {
		t.Fatal("tampered pack verified")
	}
}

func mustRead(t *testing.T, f string) string {
	t.Helper()
	b, err := os.ReadFile(f)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func countPack(ss []*Standard, pack string) int {
	n := 0
	for _, s := range ss {
		if s.Pack == pack {
			n++
		}
	}
	return n
}

func TestInstallUninstall(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	old := TrustedKeys
	TrustedKeys = []string{base64.StdEncoding.EncodeToString(pub)}
	defer func() { TrustedKeys = old }()
	l, _ := parse()
	dir := t.TempDir()
	g0 := l.Generation()

	sig, _ := SignPack(priv.Seed(), []byte(testPack))
	if _, err := l.InstallPack(dir, []byte(testPack+"# changed\n"), sig); err == nil {
		t.Fatal("bad signature accepted")
	}
	if _, ok := l.Pack("testprov"); ok {
		t.Fatal("loaded despite bad signature")
	}
	p, err := l.InstallPack(dir, []byte(testPack), sig)
	if err != nil || !p.Signed {
		t.Fatal(err, p)
	}
	if _, err := os.Stat(filepath.Join(dir, "testprov", "pack.yaml.sig")); err != nil {
		t.Fatal(err)
	}
	if l.Generation() == g0 {
		t.Fatal("generation unchanged")
	}
	// Upgrade: same key, one standard less, unsigned → replaces in one step; the old signature goes.
	v2 := strings.Replace(testPack, `version: "1"`, `version: "2"`, 1)
	v2 = v2[:strings.Index(v2, "  - key: TEST_REF")] + v2[strings.Index(v2, "pending:"):]
	if p, err = l.InstallPack(dir, []byte(v2), nil); err != nil || p.Version != "2" || p.Signed {
		t.Fatal("upgrade", err, p)
	}
	if _, ok := l.Standard("TEST_REF"); ok {
		t.Fatal("standard of the old version still loaded")
	}
	if _, err := os.Stat(filepath.Join(dir, "testprov", "pack.yaml.sig")); !os.IsNotExist(err) {
		t.Fatal("stale signature kept")
	}
	if len(countPacks(l, "testprov")) != 1 {
		t.Fatal("pack listed twice")
	}
	// A pack that does not validate leaves the installed one untouched.
	if _, err := l.InstallPack(dir, []byte(strings.Replace(v2, "comparator: ge", "comparator: lt", 1)), nil); err == nil {
		t.Fatal("invalid upgrade accepted")
	}
	if p, _ := l.Pack("testprov"); p.Version != "2" {
		t.Fatal("installed version changed by a failed upgrade")
	}
	if err := l.UninstallPack(dir, "testprov"); err != nil {
		t.Fatal(err)
	}
	if _, ok := l.Standard("TEST_LOCAL"); ok {
		t.Fatal("standard still loaded")
	}
	if _, err := os.Stat(filepath.Join(dir, "testprov")); !os.IsNotExist(err) {
		t.Fatal("folder kept")
	}
	if err := l.UninstallPack(dir, "testprov"); err == nil {
		t.Fatal("uninstalled twice")
	}
	for _, b := range l.Packs() {
		if err := l.RemovePack(b.Key); err == nil && b.Builtin {
			t.Fatal("built-in pack removed")
		}
	}
}

func countPacks(l *Library, key string) []*Pack {
	var out []*Pack
	for _, p := range l.Packs() {
		if p.Key == key {
			out = append(out, p)
		}
	}
	return out
}

// A local standard with a list of its own restricts the exemptions; one without leaves them.
func TestPackExemptions(t *testing.T) {
	const pack = `
key: testexempt
name: 测试免检情形
kind: province
region: 测试省
version: "1"
checked: "2026-12-21"
standards:
  - key: TEST_EX
    code: "DB99/ 8—2026"
    title: 测试用地方标准
    applies_to: [GB37822]
    exemptions:
      - {reason: sealless, components: [pump], clause: "7.1", text: 屏蔽泵}
  - key: TEST_SILENT
    code: "DB99/ 9—2026"
    title: 没有写免检情形的标准
    repair: {first_days: 5, complete_days: 10, clause: "6.1"}
`
	l, err := parse()
	if err != nil {
		t.Fatal(err)
	}
	p, err := ParsePack([]byte(pack))
	if err != nil {
		t.Fatal(err)
	}
	if err := l.AddPack(p); err != nil {
		t.Fatal(err)
	}
	if s, _ := l.Standard("TEST_EX"); s.Status != "verified" {
		t.Error("status", s.Status)
	}
	if ref, err := l.Exemption("GB37822+TEST_EX", "sealless", "pump", "gas"); err != nil || !strings.Contains(ref.String(), "8.3.2 b)") || !strings.Contains(ref.Note, "DB99/ 8—2026 7.1") {
		t.Error("both provide", ref, err)
	}
	for _, c := range [][2]string{{"sealless", "valve"}, {"negative_pressure", "pump"}, {"short_contact", "pump"}} {
		var no *NotExempt
		if _, err := l.Exemption("GB37822+TEST_EX", c[0], c[1], "gas"); !errors.As(err, &no) || no.Code != "DB99/ 8—2026" {
			t.Error("restricted", c, err)
		}
	}
	if _, err := l.Exemption("GB37822+TEST_SILENT", "sealless", "valve", "gas"); err != nil {
		t.Error("a silent local standard does not restrict", err)
	}
	if _, err := l.Exemption("GB31571+TEST_EX", "sealless", "valve", "gas"); err != nil {
		t.Error("applies_to", err)
	}
	for _, bad := range []string{
		`      - {reason: made_up, clause: "7.1", text: x}`,
		`      - {reason: sealless, clause: "", text: x}`,
		`      - {reason: sealless, clause: "7.1", text: ""}`,
		`      - {reason: sealless, components: [teapot], clause: "7.1", text: x}`,
		"      - {reason: sealless, clause: \"7.1\", text: x}\n    exempt_as: {standard: GB37822, clause: \"7\"}",
	} {
		s := strings.Replace(pack, `      - {reason: sealless, components: [pump], clause: "7.1", text: 屏蔽泵}`, bad, 1)
		l, _ := parse()
		p, err := ParsePack([]byte(s))
		if err == nil {
			err = l.AddPack(p)
		}
		if err == nil {
			t.Error("accepted", bad)
		}
	}
}
