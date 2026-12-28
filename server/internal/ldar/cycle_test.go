package ldar

import (
	"math/rand"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/emission"
	"github.com/HoneyMeta/SmartLDAR/server/params"
)

// events reads "2026-01-05" as a clean detection, with a suffix: L leak, X unusable record,
// V a leak seen by eye.
func events(ss ...string) []cycleEvent {
	var out []cycleEvent
	for _, s := range ss {
		k := strings.TrimLeft(s, "0123456789-")
		out = append(out, cycleEvent{at: day(strings.TrimSuffix(s, k)).Add(10 * time.Hour), reading: k != "V", clean: k == ""})
	}
	return out
}

func TestFollowCycles(t *testing.T) {
	quarterly := cycleRule{months: 3, longer: 6, after: 3}
	halfYearly := cycleRule{months: 6, longer: 12, after: 3}
	cases := []struct {
		name     string
		rule     cycleRule
		ev       []cycleEvent
		end      string
		idle     []emission.Window
		late     bool
		missed   bool
		extended bool
		clean    int
		due      string
	}{
		{"three clean quarters", quarterly, events("2026-01-20", "2026-04-15", "2026-07-10"), "2026-08-01", nil, false, false, true, 3, "2027-01-10"},
		{"two are not enough", quarterly, events("2026-04-15", "2026-07-10"), "2026-08-01", nil, false, false, false, 2, "2026-10-10"},
		{"the fourth quarter may be skipped", quarterly, events("2026-01-20", "2026-04-15", "2026-07-10"), "2027-01-05", nil, false, false, true, 3, "2027-01-10"},
		{"but only one", quarterly, events("2026-01-20", "2026-04-15", "2026-07-10"), "2027-04-02", nil, true, true, false, 0, ""},
		{"it goes on after a long interval", quarterly, events("2026-01-20", "2026-04-15", "2026-07-10", "2027-01-09"), "2027-06-30", nil, false, false, true, 4, "2027-07-09"},
		{"three detections in a month are one cycle", quarterly, events("2026-07-01", "2026-07-10", "2026-07-20"), "2026-08-01", nil, false, false, false, 1, "2026-10-20"},
		{"a leak starts again", quarterly, events("2026-01-20", "2026-04-15L", "2026-07-10", "2026-10-08"), "2026-10-20", nil, false, false, false, 2, "2027-01-08"},
		{"a leak ends the longer interval", quarterly, events("2026-01-20", "2026-04-15", "2026-07-10", "2026-10-08L"), "2027-02-01", nil, true, false, false, 0, ""},
		{"clean again in the quarter of a leak", quarterly, events("2026-01-20", "2026-04-15L", "2026-04-20", "2026-07-10", "2026-10-08"), "2026-10-20", nil, false, false, false, 2, "2027-01-08"},
		{"an unusable record starts again", quarterly, events("2026-01-20", "2026-04-15X", "2026-07-10", "2026-10-08"), "2026-10-20", nil, false, false, false, 2, "2027-01-08"},
		{"a leak seen between detections", quarterly, events("2026-01-20", "2026-04-15", "2026-07-10", "2026-11-20V"), "2026-12-01", nil, false, false, false, 0, "2027-01-10"},
		{"does not put off the next one", quarterly, events("2026-01-20", "2026-04-15", "2026-07-10", "2026-11-20V"), "2027-01-15", nil, true, true, false, 0, "2027-01-10"},
		{"a leak seen soon after a detection", quarterly, events("2026-01-20", "2026-04-15", "2026-07-10", "2026-08-05V"), "2026-10-20", nil, false, false, false, 0, "2026-11-05"},
		{"which brings the regular interval back", quarterly, events("2026-01-20", "2026-04-15", "2026-07-10", "2026-11-20V"), "2027-04-02", nil, true, true, false, 0, ""},
		{"a missed quarter starts again", quarterly, events("2026-01-20", "2026-07-10", "2026-10-08"), "2026-10-20", nil, true, true, false, 2, "2027-01-08"},
		{"a quarter without medium", quarterly, events("2025-10-20", "2026-01-20", "2026-07-10"), "2026-08-01", []emission.Window{win("2026-03-25", "2026-07-05")}, false, false, true, 3, "2027-01-10"},
		{"half-yearly", halfYearly, events("2025-03-20", "2025-09-15", "2026-03-10"), "2026-12-31", nil, false, false, true, 3, "2027-03-10"},
		{"a few days late, but every quarter", quarterly, events("2026-01-20", "2026-04-28", "2026-08-03"), "2026-08-20", nil, true, false, true, 3, "2027-02-03"},
		{"the same, by interval only", cycleRule{3, 6, 3, true}, events("2026-01-20", "2026-04-28", "2026-08-03"), "2026-08-20", nil, true, false, false, 1, "2026-11-03"},
		{"nine months are too long", quarterly, events("2025-01-15", "2025-04-10", "2025-07-01", "2026-03-31"), "2026-06-20", nil, true, false, false, 1, "2026-06-30"},
		{"with a quarter of this year in them", quarterly, events("2025-05-15", "2025-08-10", "2025-11-08", "2026-06-20"), "2026-06-21", nil, true, true, false, 1, "2026-09-20"},
		{"two quarters are too many", quarterly, events("2025-08-10", "2025-11-08", "2026-03-31", "2026-10-01"), "2026-10-20", nil, true, true, false, 1, "2027-01-01"},
		{"the end of a month", quarterly, events("2026-03-10", "2026-05-31", "2026-08-31"), "2026-09-10", nil, false, false, true, 3, "2027-02-28"},
		{"a unit that is stopped", quarterly, events("2025-08-15", "2025-11-12", "2026-02-10"), "2026-11-01", []emission.Window{win("2026-02-20", "2026-11-01")}, false, false, true, 3, "2027-04-01"},
		{"no longer interval", cycleRule{months: 3}, events("2026-01-20", "2026-04-15", "2026-07-10"), "2026-12-31", nil, true, false, false, 3, ""},
	}
	for _, c := range cases {
		start := day("2025-01-01")
		if c.ev[0].at.After(day("2026-01-01")) {
			start = c.ev[0].at.AddDate(0, 0, -5)
		}
		v := followCycles(c.ev, c.rule, day("2026-01-01"), start, start, day(c.end), c.idle, cst)
		if v.late != c.late || v.missed != c.missed || v.extended != c.extended || v.cleanCycles != c.clean {
			t.Errorf("%s: %+v", c.name, v)
		}
		if c.due != "" && dayOf(v.due, cst) != day(c.due) {
			t.Errorf("%s: due %v, want %s", c.name, v.due, c.due)
		}
	}
}

// allowed looks at the time between the last detection in ev before t and t in another way than
// followCycles: does the longer interval cover it, and is it also short enough after a leak?
func allowed(ev []cycleEvent, t time.Time, months int, stop []emission.Window) (longer, inTime bool) {
	clean, bad := map[int]bool{}, map[int]bool{}
	var last, leak time.Time
	for _, e := range ev {
		if !e.at.Before(t) {
			break
		}
		k := periodOf(e.at, months, cst)
		switch {
		case !e.clean && e.reading:
			clean, bad[k], last, leak = map[int]bool{}, true, e.at, time.Time{}
		case !e.reading:
			if leak.IsZero() {
				leak = e.at
			}
		default:
			if !leak.IsZero() {
				clean, bad[periodOf(leak, months, cst)], leak = map[int]bool{}, true, time.Time{}
			}
			last = e.at
			if !bad[k] {
				clean[k] = true
			}
		}
	}
	if len(clean) < 3 || t.After(last.AddDate(0, 2*months, 1).Add(idle(stop, last, t))) {
		return false, false
	}
	return true, leak.IsZero() || !t.After(leak.AddDate(0, months, 1).Add(idle(stop, leak, t)))
}

// Without a longer interval followCycles agrees with the two plain readings. With one it never
// finds more breaches than they do, and lets no interval pass that is not allowed.
func TestFollowCyclesAgrees(t *testing.T) {
	rng := rand.New(rand.NewSource(3))
	y0, y1 := day("2026-01-01"), day("2027-01-01")
	eased := 0
	for n := range 20000 {
		months := []int{3, 6, 12}[rng.Intn(3)]
		end := day("2026-06-01").AddDate(0, 0, rng.Intn(214))
		var stop []emission.Window
		if rng.Intn(3) == 0 {
			a := y0.AddDate(0, 0, rng.Intn(300)-60)
			stop = append(stop, emission.Window{From: a, To: a.AddDate(0, 0, rng.Intn(120))})
		}
		spread := []float64{1.4, 3.5}[rng.Intn(2)]
		var ev []cycleEvent
		for at := y0.AddDate(-1-rng.Intn(3), 0, rng.Intn(60)); at.Before(end); at = at.Add(time.Duration(float64(months)*30.4*24*(0.6+rng.Float64()*rng.Float64()*spread)) * time.Hour) {
			ev = append(ev, cycleEvent{at: at, reading: true, clean: rng.Intn(12) > 0})
			if rng.Intn(15) == 0 {
				ev = append(ev, cycleEvent{at: at.AddDate(0, 0, 1+rng.Intn(months*15))}) // a leak seen by eye, always before the next detection
			}
		}
		if n := len(ev); n > 0 && !ev[n-1].at.Before(end) {
			ev = ev[:n-1]
		}
		var before time.Time
		var dets []time.Time
		for _, e := range ev {
			if e.reading && e.at.Before(y0) {
				before = e.at
			} else if e.reading {
				dets = append(dets, e.at)
			}
		}
		if before.IsZero() {
			continue
		}
		late := lateInterval(before, end, dets, months, stop)
		missed, _ := missedPeriod(y0, y0, end, dets, months, stop)
		plain := followCycles(ev, cycleRule{months: months}, y0, before, y0, end, stop, cst)
		if plain.late != late || plain.missed != missed || plain.extended {
			t.Fatalf("case %d, %d months to %v, %v: %+v, want late %v missed %v\n%v", n, months, end, stop, plain, late, missed, ev)
		}
		long := followCycles(ev, cycleRule{months, 2 * months, 3, n%2 == 0}, y0, before, y0, end, stop, cst)
		if (long.late && !late) || (long.missed && !missed) {
			t.Fatalf("case %d: stricter with the longer interval: %+v %+v\n%v", n, long, plain, ev)
		}
		if late && !long.late {
			eased++
		}
		prev := before
		for _, at := range append(slices.Clone(dets), end) {
			tooLong := at.After(prev.AddDate(0, months, 1).Add(idle(stop, prev, at)))
			longer, inTime := allowed(ev, at, months, stop)
			if tooLong && !inTime && !long.late {
				t.Fatalf("case %d, %d months, %v: %v to %v let pass: %+v\n%v", n, months, stop, prev, at, long, ev)
			}
			empty := 0
			for k := periodOf(prev, months, cst) + 1; k < periodOf(at, months, cst); k++ {
				a, b := periodStart(k, months, cst), periodStart(k+1, months, cst)
				if idle(stop, a, b) >= b.Sub(a) {
					continue
				}
				if empty++; (empty > 1 || !longer) && !a.Before(y0) && !long.missed {
					t.Fatalf("case %d, %d months, %v: no detection from %v, let pass: %+v\n%v", n, months, stop, a, long, ev)
				}
			}
			prev = at
		}
		if long.extended && long.due.AddDate(0, 0, 1).Before(end) { // late from a day after the due time
			t.Fatalf("case %d: extended, but overdue: %+v\n%v", n, long, ev)
		}
	}
	if eased < 100 || !y1.After(y0) {
		t.Fatal("the longer interval was hardly used", eased)
	}
}

// The self-check of a quarterly valve and what the longer interval changes.
func TestCheckPointLongerInterval(t *testing.T) {
	s := &Service{A: &app.App{Params: params.MustLoad(), Loc: cst}}
	key, inst := uid{1}, uid{2}
	check := func(std, basis string, allow bool, before []string, dets ...string) (PointCheck, string) {
		prev := before[len(before)-1]
		d := &dataset{year: 2026, y0: day("2026-01-01"), y1: day("2027-01-01"), asOf: day("2027-02-01"), freqBasis: basis, freqLong: allow, minDwell: 10,
			periodic: map[uid][]detRow{}, prevLast: map[uid]detRow{key: {start: day(strings.TrimRight(prev, "LX")).Add(10 * time.Hour).UnixNano(), hasSV: true}},
			checks: map[uid]map[int64][]checkRow{inst: {}}, freq: map[string]freqMemo{}, overrides: map[string]map[string]string{}}
		for _, x := range dets {
			at := day(x).Add(10 * time.Hour)
			d.periodic[key] = append(d.periodic[key], detRow{point: key, instrument: inst, start: at.UnixNano(), end: at.Add(30 * time.Second).UnixNano(), hasSV: true, periodic: true})
			d.checks[inst][day(x).Unix()] = []checkRow{{kind: "prep", at: day(x).Add(8 * time.Hour), passed: true}}
		}
		pt := pointRow{key: key, id: "p", comp: "valve", medium: "gas", std: std, accessible: true, createdAt: day("2024-01-01")}
		pc := s.checkPoint(d, pt)
		if pc.needsHistory {
			d.history = map[uid][]cycleEvent{key: events(append(slices.Clone(before), dets...)...)}
			pc = s.checkPoint(d, pt)
		}
		for _, f := range pc.Findings {
			if f.Rule == "C2" {
				return pc, f.Severity + " " + f.Message + " " + f.Ref
			}
		}
		return pc, ""
	}
	clean := []string{"2025-05-10", "2025-08-10", "2025-11-08"}
	leaky := []string{"2025-05-10", "2025-08-10L", "2025-11-08"}
	twice := []string{"2026-05-07", "2026-11-05"} // every six months
	for _, c := range []struct {
		name, std, basis string
		allow            bool
		before, dets     []string
		want, method     string
	}{
		{"extended", "GB31570", "either", true, clean, twice, "warn 没有按每 3 个月检测，但此前连续 3 个检测周期没有泄漏，按延长后的 6 个月没有超期", "correlation"},
		{"extended, by interval", "GB31570", "interval", true, clean, twice, "warn 没有按每 3 个月", "correlation"},
		{"extended, by quarter", "GB31570", "calendar", true, clean, twice, "warn 没有按每 3 个月", "correlation"},
		{"switched off", "GB31570", "either", false, clean, twice, "fail 检测间隔超过 3 个月", "average"},
		{"a leak a year ago", "GB31570", "either", true, leaky, twice, "fail 检测间隔超过 3 个月", "average"},
		{"not in GB 37822", "GB37822", "either", true, clean, []string{"2026-05-07"}, "fail 检测间隔超过 6 个月", "average"},
		{"longer than the longer one", "GB31570", "either", true, clean, []string{"2026-07-20", "2026-12-20"}, "fail 检测间隔超过 6 个月，且有自然周期没有检测", "average"},
		{"regular", "GB31570", "interval", true, clean, []string{"2026-02-05", "2026-05-03", "2026-08-02", "2026-11-01"}, "", "correlation"},
	} {
		pc, got := check(c.std, c.basis, c.allow, c.before, c.dets...)
		if !strings.HasPrefix(got, c.want) || (c.want == "") != (got == "") || pc.Method != c.method {
			t.Errorf("%s: %q, method %s", c.name, got, pc.Method)
		}
		if strings.HasPrefix(c.name, "extended") && !strings.Contains(got, "5.3.3 e)") {
			t.Errorf("%s: no clause in %q", c.name, got)
		}
	}
}
