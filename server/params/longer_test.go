package params

import (
	"strings"
	"testing"
)

func TestLonger(t *testing.T) {
	l := testLibrary(t)
	pack := `
key: longprov
name: 测试省延长周期
kind: province
region: 测试省
version: "1"
checked: "2026-12-28"
standards:
  - key: LONG_HEAVY
    code: "DB99/ 7—2026"
    title: 只许重液延长
    frequency:
      - {components: [valve, pump], months: 3, clause: "5.2"}
      - {components: [flange], months: 6, clause: "5.2"}
    extension: {after_periods: 4, max_factor: 2, media: [heavy_liquid], clause: "5.3", text: 重液可延长一倍}
  - key: LONG_VAGUE
    code: "DB99/ 8—2026"
    title: 没写适用哪些介质
    frequency:
      - {components: [valve], months: 3, clause: "6.2"}
    extension: {after_periods: 3, max_factor: 2, clause: "6.3", text: 可延长一倍}
`
	p, err := ParsePack([]byte(pack))
	if err != nil {
		t.Fatal(err)
	}
	if err := l.AddPack(p); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		std, comp, medium string
		months, after     int // 0: no longer interval
	}{
		{"GB31570", "valve", "gas", 6, 3},
		{"GB31571", "flange", "light_liquid", 12, 3},
		{"GB31572", "pump", "heavy_liquid", 6, 3},
		{"GB37822", "valve", "gas", 0, 0},
		{"GB31570+LONG_HEAVY", "valve", "gas", 0, 0}, // the local standard keeps its three months
		{"GB31570+LONG_HEAVY", "valve", "heavy_liquid", 6, 4},
		{"GB31570+LONG_HEAVY", "compressor", "gas", 6, 3},     // no local interval for it
		{"GB37822+LONG_HEAVY", "valve", "heavy_liquid", 6, 4}, // GB 37822 asks for every six months anyway
		{"GB37822+LONG_HEAVY", "flange", "heavy_liquid", 12, 4},
		{"GB31570+LONG_VAGUE", "valve", "heavy_liquid", 0, 0},
		{"GB31570+TEST_LOCAL", "valve", "gas", 0, 0},  // three months without a word on longer ones
		{"GB31570+TEST_LOCAL2", "valve", "gas", 6, 3}, // sets no interval
	} {
		x, ok := l.Longer(c.std, c.comp, c.medium)
		if ok != (c.months > 0) || (ok && (x.Months != c.months || x.After != c.after || x.Ref == "")) {
			t.Errorf("%s %s %s: %+v %v", c.std, c.comp, c.medium, x, ok)
		}
	}
	for _, bad := range []string{"max_factor: 3, clause", "max_factor: 2, media: [steam], clause"} {
		text := `
key: badprov
name: x
kind: province
region: x
version: "1"
checked: "2026-12-28"
standards:
  - {key: BAD, code: "DB99/ 9", title: x, extension: {after_periods: 3, ` + bad + `: "1", text: x}}
`
		p, err := ParsePack([]byte(text))
		if err == nil {
			err = l.AddPack(p)
		}
		if err == nil || !strings.Contains(err.Error(), "extension") {
			t.Error("accepted", bad, err)
		}
	}
}
