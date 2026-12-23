package ldar

import (
	"testing"
	"time"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/emission"
	"github.com/HoneyMeta/SmartLDAR/server/params"
)

var cst = time.FixedZone("CST", 8*3600)

func day(s string) time.Time {
	t, err := time.ParseInLocation("2006-01-02", s, cst)
	if err != nil {
		panic(err)
	}
	return t
}

func days(ss ...string) []time.Time {
	out := make([]time.Time, len(ss))
	for i, s := range ss {
		out[i] = day(s)
	}
	return out
}

func win(a, b string) emission.Window { return emission.Window{From: day(a), To: day(b)} }

func TestIdle(t *testing.T) {
	from, to := day("2026-01-01"), day("2026-01-31")
	cases := []struct {
		ws   []emission.Window
		want int
	}{
		{nil, 0},
		{[]emission.Window{win("2026-01-10", "2026-01-15")}, 5},
		{[]emission.Window{win("2025-12-01", "2026-01-03"), win("2026-01-30", "2026-03-01")}, 3},                                   // cut at both ends
		{[]emission.Window{win("2026-01-12", "2026-01-20"), win("2026-01-10", "2026-01-15"), win("2026-01-11", "2026-01-12")}, 10}, // overlapping, unsorted
		{[]emission.Window{win("2025-01-01", "2027-01-01")}, 30},
		{[]emission.Window{win("2026-02-01", "2026-03-01")}, 0},
	}
	for _, c := range cases {
		if got := idle(c.ws, from, to); got != time.Duration(c.want)*24*time.Hour {
			t.Errorf("%v: %v, want %d days", c.ws, got, c.want)
		}
	}
}

func TestLateInterval(t *testing.T) {
	stop := []emission.Window{win("2026-03-01", "2026-04-01")}
	cases := []struct {
		from, end string
		dets      []time.Time
		noMedium  []emission.Window
		want      bool
	}{
		{"2025-12-20", "2026-06-30", days("2026-03-20", "2026-06-20"), nil, false},
		{"2025-12-20", "2026-06-30", days("2026-03-21", "2026-06-20"), nil, false}, // three months and a day
		{"2025-12-20", "2026-06-30", days("2026-03-22", "2026-06-20"), nil, true},
		{"2025-12-20", "2026-09-30", days("2026-03-20", "2026-06-20"), nil, true},   // the last one is too long ago
		{"2025-12-20", "2026-06-30", days("2026-04-15", "2026-06-20"), stop, false}, // a month without medium does not count
		{"2025-12-20", "2026-06-30", days("2026-04-25", "2026-06-20"), stop, true},
	}
	for i, c := range cases {
		if got := lateInterval(day(c.from), day(c.end), c.dets, 3, c.noMedium); got != c.want {
			t.Errorf("case %d: %v", i, got)
		}
	}
}

func TestMissedPeriod(t *testing.T) {
	y0 := day("2026-01-01")
	cases := []struct {
		from, end string
		dets      []time.Time
		months    int
		noMedium  []emission.Window
		missed    bool
		ok        bool
	}{
		{"2026-01-01", "2027-01-01", days("2026-01-05", "2026-06-25", "2026-07-05", "2026-12-25"), 3, nil, false, true},
		{"2026-01-01", "2027-01-01", days("2026-02-01", "2026-05-01", "2026-08-01"), 3, nil, true, true},
		{"2026-01-01", "2026-11-15", days("2026-02-01", "2026-05-01", "2026-08-01"), 3, nil, false, true}, // the fourth quarter is not over
		{"2026-02-10", "2026-07-15", days("2026-05-01"), 3, nil, false, true},                             // in service since February
		{"2026-01-01", "2027-01-01", days("2026-06-30", "2026-07-01"), 6, nil, false, true},
		{"2026-01-01", "2027-01-01", days("2026-07-01"), 6, nil, true, true},
		{"2026-01-01", "2027-01-01", days("2026-07-01"), 12, nil, false, true},
		{"2026-01-01", "2027-01-01", days("2026-07-01"), 5, nil, false, false},  // does not divide a year
		{"2026-01-01", "2027-01-01", days("2026-07-01"), 24, nil, false, false}, // nor does two years
		{"2026-01-01", "2026-07-01", days("2026-05-01"), 3, []emission.Window{win("2025-12-01", "2026-04-02")}, false, true},
		{"2026-01-01", "2026-07-01", days("2026-05-01"), 3, []emission.Window{win("2025-12-01", "2026-03-30")}, true, true},
	}
	for i, c := range cases {
		if c.dets[0].Before(day(c.from)) {
			t.Fatal("bad case", i)
		}
		if missed, ok := missedPeriod(y0, day(c.from), day(c.end), c.dets, c.months, c.noMedium); missed != c.missed || ok != c.ok {
			t.Errorf("case %d: %v %v", i, missed, ok)
		}
	}
}

// checkPoint on one valve of a GB 31570 unit (every 3 months) with complete, well made records.
func TestCheckPointFrequencyAndExemption(t *testing.T) {
	s := &Service{A: &app.App{Params: params.MustLoad(), Loc: cst}}
	key, inst := uid{1}, uid{2}
	check := func(basis, exempt string, override map[string]string, dets ...string) PointCheck {
		d := &dataset{year: 2026, y0: day("2026-01-01"), y1: day("2027-01-01"), asOf: day("2027-02-01"), freqBasis: basis, minDwell: 10,
			periodic: map[uid][]detRow{}, prevLast: map[uid]detRow{key: {start: day("2025-12-20").UnixNano(), hasSV: true}},
			checks: map[uid]map[int64][]checkRow{inst: {}}, freq: map[string]freqMemo{}, overrides: map[string]map[string]string{"p": override}}
		for _, x := range dets {
			at := day(x).Add(10 * time.Hour)
			d.periodic[key] = append(d.periodic[key], detRow{point: key, instrument: inst, start: at.UnixNano(), end: at.Add(30 * time.Second).UnixNano(), hasSV: true, periodic: true})
			d.checks[inst][day(x).Unix()] = []checkRow{{kind: "prep", at: day(x).Add(8 * time.Hour), passed: true}}
		}
		return s.checkPoint(d, pointRow{key: key, id: "p", comp: "valve", medium: "gas", std: "GB31570", accessible: true, exempt: exempt, createdAt: day("2024-01-01")})
	}
	find := func(pc PointCheck, rule string) string {
		for _, f := range pc.Findings {
			if f.Rule == rule {
				return f.Severity
			}
		}
		return ""
	}
	regular := []string{"2026-03-15", "2026-06-10", "2026-09-05", "2026-12-01"}
	spread := []string{"2026-01-10", "2026-06-20", "2026-07-10", "2026-12-20"} // once a quarter, five months apart
	skip := []string{"2026-03-20", "2026-06-20", "2026-09-20"}                 // every three months from 12-20, then nothing
	drift := []string{"2026-03-19", "2026-06-18", "2026-09-17", "2026-12-16"}
	for _, c := range []struct {
		name, basis string
		dets        []string
		sev, method string
	}{
		{"regular", "either", regular, "", "correlation"},
		{"regular", "interval", regular, "", "correlation"},
		{"regular", "calendar", regular, "", "correlation"},
		{"drift", "either", drift, "", "correlation"},
		{"spread", "either", spread, "warn", "correlation"}, // the data stay valid
		{"spread", "interval", spread, "fail", "average"},
		{"spread", "calendar", spread, "", "correlation"},
		{"skip", "either", skip, "fail", "average"}, // neither reading is met
		{"skip", "interval", skip, "fail", "average"},
		{"skip", "calendar", skip, "fail", "average"},
	} {
		pc := check(c.basis, "", nil, c.dets...)
		if find(pc, "C2") != c.sev || pc.Method != c.method || (c.sev == "") != (len(pc.Findings) == 0) {
			t.Errorf("%s, %s: C2 %q, method %s, %+v", c.name, c.basis, find(pc, "C2"), pc.Method, pc.Findings)
		}
	}
	// A person can still refuse data that pass with a notice.
	if pc := check("either", "", map[string]string{"C2": "reject"}, spread...); pc.Method != "average" {
		t.Error("rejected notice", pc.Method)
	}

	// Exempt and not detected: no C1 and C2, average method, nothing failed.
	pc := check("either", "sealless", nil)
	if !pc.Exempt || pc.Method != "average" || find(pc, "exempt") != "info" || len(pc.Findings) != 1 {
		t.Errorf("exempt: %+v", pc)
	}
	// Exempt but detected once: its value counts, the frequency does not apply.
	pc = check("either", "sealless", nil, "2026-05-05")
	if !pc.Exempt || pc.Method != "correlation" || len(pc.Findings) != 1 || pc.Detections != 1 {
		t.Errorf("exempt, detected: %+v", pc)
	}
	// A reason the standard does not know: checked like any other point.
	pc = check("either", "made_up", nil)
	if pc.Exempt || pc.Method != "average" || find(pc, "exempt") != "warn" || find(pc, "C1") != "fail" {
		t.Errorf("not exempt: %+v", pc)
	}
	if pc = check("either", "low_voc_liquid", nil, skip...); pc.Exempt || find(pc, "C2") != "fail" { // a gas
		t.Errorf("not exempt, detected: %+v", pc)
	}
}
