package params

import (
	"testing"
	"time"
)

func TestLibraryLoads(t *testing.T) {
	l, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	national := 0
	for _, s := range l.Standards() {
		if s.Layer == "national" {
			national++
		}
	}
	if national != 7 {
		t.Fatalf("national standards: %d", national)
	}
	for _, k := range l.Keys() {
		if l.Describe(k) == "" {
			t.Errorf("describe %s empty", k)
		}
	}
}

// Boundary tests: GB 37822 uses “超过” (>), GB 3157x uses “大于等于” (≥).
func TestLeakBoundaries(t *testing.T) {
	l := MustLoad()
	cases := []struct {
		std       string
		keyRegion bool
		medium    string
		ldc       float64
		atLDC     bool // is a value equal to the LDC a leak?
	}{
		{"GB37822", false, "gas", 5000, false},
		{"GB37822", true, "gas", 2000, false},
		{"GB37822", false, "light_liquid", 5000, false},
		{"GB37822", true, "light_liquid", 2000, false},
		{"GB37822", false, "heavy_liquid", 2000, false},
		{"GB37822", true, "heavy_liquid", 500, false},
		{"GB31570", false, "gas", 2000, true},
		{"GB31570", true, "gas", 2000, true},
		{"GB31571", false, "light_liquid", 2000, true},
		{"GB31572", false, "heavy_liquid", 500, true},
		{"GB37823", true, "heavy_liquid", 500, false}, // inherits GB 37822
		{"GB37824", false, "gas", 5000, false},
		{"GB39728", true, "gas", 2000, false},
		{"GB39728", true, "heavy_liquid", 500, false},
	}
	for _, c := range cases {
		th, err := l.Leak(c.std, c.keyRegion, c.medium)
		if err != nil {
			t.Fatalf("%s: %v", c.std, err)
		}
		if th.Value != c.ldc {
			t.Errorf("%s kr=%v %s: ldc %g want %g", c.std, c.keyRegion, c.medium, th.Value, c.ldc)
		}
		if th.IsLeak(c.ldc) != c.atLDC {
			t.Errorf("%s at LDC leak=%v want %v", c.std, th.IsLeak(c.ldc), c.atLDC)
		}
		if !th.IsLeak(c.ldc+0.001) || th.IsLeak(c.ldc-0.001) {
			t.Errorf("%s around LDC wrong", c.std)
		}
		if th.Ref.Clause == "" || th.Ref.Code == "" {
			t.Errorf("%s: missing reference", c.std)
		}
	}
	// GB 39728 defines no general-region values.
	if _, err := l.Leak("GB39728", false, "gas"); err == nil {
		t.Error("GB39728 general region should be undefined")
	}
}

func TestFrequencies(t *testing.T) {
	l := MustLoad()
	cases := []struct {
		std, comp, medium string
		months            int
		assumption        bool
	}{
		{"GB37822", "valve", "gas", 6, false},
		{"GB37822", "agitator", "light_liquid", 6, false},
		{"GB37822", "flange", "gas", 12, false},
		{"GB37822", "connector", "heavy_liquid", 12, false},
		{"GB37822", "other", "gas", 12, false},
		{"GB31570", "pump", "light_liquid", 3, false},
		{"GB31570", "relief", "gas", 3, false},
		{"GB31570", "relief", "light_liquid", 3, true},
		{"GB31571", "agitator", "gas", 3, true},
		{"GB31572", "flange", "gas", 6, false},
		{"GB37823", "valve", "gas", 6, false},
		{"GB39728", "flange", "gas", 12, false},
	}
	for _, c := range cases {
		f, err := l.Frequency(c.std, c.comp, c.medium)
		if err != nil {
			t.Fatalf("%s %s: %v", c.std, c.comp, err)
		}
		if f.Months != c.months || f.Assumption != c.assumption {
			t.Errorf("%s %s %s: %d months (assumption %v), want %d (%v)", c.std, c.comp, c.medium, f.Months, f.Assumption, c.months, c.assumption)
		}
	}
}

func TestRepairAndDeadline(t *testing.T) {
	l := MustLoad()
	for _, s := range l.Standards() {
		if s.Layer != "national" {
			continue // provincial packs: provinces_test.go
		}
		k := s.Key
		r, ref, err := l.RepairRule(k)
		if err != nil {
			t.Fatalf("%s: %v", k, err)
		}
		if r.FirstDays != 5 || r.CompleteDays != 15 || ref.Clause == "" {
			t.Errorf("%s repair %+v", k, r)
		}
	}
	loc := time.FixedZone("CST", 8*3600)
	found := time.Date(2027, 3, 1, 15, 30, 0, 0, loc)
	// Day of discovery not counted: 5 days → end of 6 March.
	if got, want := Deadline(found, 5, loc), time.Date(2027, 3, 7, 0, 0, 0, 0, loc); !got.Equal(want) {
		t.Errorf("deadline %s want %s", got, want)
	}
	if got, want := Deadline(found, 15, loc), time.Date(2027, 3, 17, 0, 0, 0, 0, loc); !got.Equal(want) {
		t.Errorf("deadline %s want %s", got, want)
	}
	if l.RecordYears("GB31570") != 5 || l.RecordYears("GB37822") != 5 {
		t.Error("record years should be the strictest (5)")
	}
}

func TestComputeSV(t *testing.T) {
	rf := func(v float64) *float64 { return &v }
	cases := []struct {
		in   SVInput
		want float64
		warn bool
	}{
		{SVInput{Reading: 2100, Background: 50}, 2050, false},
		{SVInput{Reading: 30, Background: 50}, 0, false},
		{SVInput{Reading: 1050, Background: 50, ResponseFactor: rf(3)}, 1000, false},
		{SVInput{Reading: 1050, Background: 50, ResponseFactor: rf(3.5)}, 3500, false},
		{SVInput{Reading: 1050, Background: 50, ResponseFactor: rf(10)}, 10000, false},
		{SVInput{Reading: 1050, Background: 50, ResponseFactor: rf(10.5)}, 1000, true},
		{SVInput{Reading: 1050, Background: 50, Dilution: 4}, 4000, false},
	}
	for i, c := range cases {
		r := ComputeSV(c.in)
		if r.SV != c.want || (len(r.Warnings) > 0) != c.warn || !r.Inference {
			t.Errorf("case %d: %+v", i, r)
		}
	}
}

func TestDriftBand(t *testing.T) {
	if _, _, ok := DriftRetestBand(2000, 10); ok {
		t.Error("10% is within limit")
	}
	if _, _, ok := DriftRetestBand(2000, -10); ok {
		t.Error("-10% is within limit")
	}
	lo, hi, ok := DriftRetestBand(2000, -12)
	if !ok || lo != 1760 || hi != 2000 {
		t.Errorf("negative drift band %g..%g", lo, hi)
	}
	lo, hi, ok = DriftRetestBand(500, 20)
	if !ok || lo != 500 || hi != 600 {
		t.Errorf("positive drift band %g..%g", lo, hi)
	}
}
