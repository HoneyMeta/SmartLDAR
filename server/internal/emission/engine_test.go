package emission

import (
	"math"
	"testing"
	"time"
)

var cst = time.FixedZone("CST", 8*3600)

func d(y, m, day int) time.Time { return time.Date(y, time.Month(m), day, 0, 0, 0, 0, cst) }

func near(t *testing.T, name string, got, want, relTol float64) {
	t.Helper()
	if want == 0 {
		if math.Abs(got) > 1e-12 {
			t.Errorf("%s = %g, want 0", name, got)
		}
		return
	}
	if math.Abs(got-want)/math.Abs(want) > relTol {
		t.Errorf("%s = %.10g, want %.10g", name, got, want)
	}
}

// Golden values computed independently (Python) from the printed tables E.1/E.2.
func TestRatesBoundaries(t *testing.T) {
	ms := HJ1230Draft2026
	cases := []struct {
		ind  Industry
		c    Component
		m    Medium
		sv   float64
		want float64
		band Band
	}{
		{OtherIndustry, Valve, Gas, 0, 6.6e-07, BandZero},
		{OtherIndustry, Valve, Gas, 0.999, 6.6e-07, BandZero},
		{OtherIndustry, Valve, Gas, 1, 1.87e-06, BandEquation},
		{OtherIndustry, Valve, Gas, 10000, 0.0058055264298000255, BandEquation},
		{OtherIndustry, Valve, Gas, 49999.9, 0.02366146671992974, BandEquation},
		{OtherIndustry, Valve, Gas, 50000, 0.11, BandPegged},
		{OtherIndustry, Valve, LightLiquid, 50000, 0.15, BandPegged},
		{OtherIndustry, Connector, Gas, 0.5, 6.1e-07, BandZero},
		{Refining, Pump, LightLiquid, 500, 0.0022281256986076913, BandEquation},
		{Refining, Flange, Gas, 2000, 0.0009645505929406489, BandEquation},
		{Refining, Connector, Gas, 60000, 0.030, BandPegged},
		{Refining, ReliefDevice, Gas, 0, 4.0e-06, BandZero},
		{Refining, SamplingConnection, Gas, 0, 4.0e-06, BandZero},
	}
	for _, c := range cases {
		got, band, _, _ := ms.CorrelationRate(c.ind, c.c, c.m, c.sv)
		near(t, string(c.ind)+"/"+string(c.c)+"/"+string(c.m), got, c.want, 1e-12)
		if band != c.band {
			t.Errorf("%s %s sv=%g band %s want %s", c.ind, c.c, c.sv, band, c.band)
		}
	}
}

// 修改单编制说明的对比：一个气体阀门一年。
func TestOneValveYear(t *testing.T) {
	ms := HJ1230Draft2026
	base := PointInput{Component: Valve, Medium: Gas, Accessible: true, WFTOC: 1,
		Periodic: []Measurement{{At: d(2027, 3, 1), SV: 0.5}, {At: d(2027, 9, 1), SV: 0.2}}}

	in := base
	in.Industry = Refining
	r := ms.ComputePoint(2027, cst, in)
	near(t, "refining compliant", r.EmissionKG, 0.068328, 1e-9)
	near(t, "hours", r.Hours, 8760, 1e-12)
	if r.Category != CatNoLeak {
		t.Errorf("category %s", r.Category)
	}

	in.Accessible = false
	r = ms.ComputePoint(2027, cst, in)
	near(t, "refining average", r.EmissionKG, 234.768, 1e-9)
	if r.Category != CatAverage {
		t.Errorf("category %s", r.Category)
	}

	in = base
	in.Industry = OtherIndustry
	r = ms.ComputePoint(2027, cst, in)
	near(t, "other compliant", r.EmissionKG, 0.0057816, 1e-9)
	in.ForceAverage, in.AverageReason = true, "检测频次不满足"
	r = ms.ComputePoint(2027, cst, in)
	near(t, "other average", r.EmissionKG, 52.2972, 1e-9)

	// Leap year has 8784 hours.
	in = base
	in.Industry = Refining
	in.Periodic = []Measurement{{At: d(2028, 5, 1), SV: 0}}
	r = ms.ComputePoint(2028, cst, in)
	near(t, "leap hours", r.Hours, 8784, 1e-12)
}

func otherGasValve(sv float64) float64 {
	r, _, _, _ := HJ1230Draft2026.CorrelationRate(OtherIndustry, Valve, Gas, sv)
	return r
}

func quarterly(sv [4]float64, leak [4]bool) []Measurement {
	ts := []time.Time{d(2027, 3, 1), d(2027, 6, 1), d(2027, 9, 1), d(2027, 12, 1)}
	out := make([]Measurement, 4)
	for i := range ts {
		out[i] = Measurement{At: ts[i], SV: sv[i], Leak: leak[i], RecordID: string(rune('a' + i))}
	}
	return out
}

func checkSegs(t *testing.T, r PointResult, want [][3]any) {
	t.Helper()
	if len(r.Segments) != len(want) {
		for _, s := range r.Segments {
			t.Logf("%s → %s sv=%g %s", s.From, s.To, s.SV, s.Source)
		}
		t.Fatalf("got %d segments, want %d", len(r.Segments), len(want))
	}
	for i, w := range want {
		s := r.Segments[i]
		if !s.From.Equal(w[0].(time.Time)) || !s.To.Equal(w[1].(time.Time)) || s.SV != w[2].(float64) {
			t.Errorf("segment %d = %s→%s sv=%g, want %s→%s sv=%g", i, s.From, s.To, s.SV, w[0], w[1], w[2])
		}
	}
}

// 附录 F.2：全年周期性检测未发现泄漏，中点法。
func TestAppendixF2(t *testing.T) {
	in := PointInput{Industry: OtherIndustry, Component: Valve, Medium: Gas, Accessible: true, WFTOC: 1,
		Periodic: quarterly([4]float64{50, 30, 80, 5}, [4]bool{})}
	r := HJ1230Draft2026.ComputePoint(2027, cst, in)
	m1, m2 := d(2027, 4, 16), d(2027, 7, 17)
	m3 := time.Date(2027, 10, 16, 12, 0, 0, 0, cst)
	checkSegs(t, r, [][3]any{{d(2027, 1, 1), m1, 50.0}, {m1, m2, 30.0}, {m2, m3, 80.0}, {m3, d(2028, 1, 1), 5.0}})
	want := otherGasValve(50)*2520 + otherGasValve(30)*2208 + otherGasValve(80)*2196 + otherGasValve(5)*1836
	near(t, "F.2 total", r.EmissionKG, want, 1e-12)
	if r.Category != CatNoLeak {
		t.Errorf("category %s", r.Category)
	}
}

// 附录 F.3：第 2 次周期检测发现泄漏，实质性修复并复测合格。
func TestAppendixF3(t *testing.T) {
	in := PointInput{Industry: OtherIndustry, Component: Valve, Medium: Gas, Accessible: true, WFTOC: 1,
		Periodic: quarterly([4]float64{50, 12000, 80, 5}, [4]bool{false, true, false, false}),
		Retests:  []Retest{{At: d(2027, 6, 10), SV: 20, RecordID: "r"}}}
	r := HJ1230Draft2026.ComputePoint(2027, cst, in)
	m1, m2 := d(2027, 4, 16), d(2027, 7, 17)
	m3 := time.Date(2027, 10, 16, 12, 0, 0, 0, cst)
	checkSegs(t, r, [][3]any{
		{d(2027, 1, 1), m1, 50.0}, {m1, d(2027, 6, 10), 12000.0}, {d(2027, 6, 10), m2, 20.0},
		{m2, m3, 80.0}, {m3, d(2028, 1, 1), 5.0}})
	near(t, "F.3 total (python)", r.EmissionKG, 9.353838038164783, 1e-12)
	if r.Category != CatLeak {
		t.Errorf("category %s", r.Category)
	}
}

// A3：修复复测在中点之后，泄漏时段延续到复测合格时间。
func TestRepairAfterMidpoint(t *testing.T) {
	in := PointInput{Industry: OtherIndustry, Component: Valve, Medium: Gas, Accessible: true, WFTOC: 1,
		Periodic: quarterly([4]float64{50, 12000, 80, 5}, [4]bool{false, true, false, false}),
		Retests:  []Retest{{At: d(2027, 8, 10), SV: 20}}}
	r := HJ1230Draft2026.ComputePoint(2027, cst, in)
	m1 := d(2027, 4, 16)
	m3 := time.Date(2027, 10, 16, 12, 0, 0, 0, cst)
	checkSegs(t, r, [][3]any{
		{d(2027, 1, 1), m1, 50.0}, {m1, d(2027, 8, 10), 12000.0}, {d(2027, 8, 10), m3, 80.0}, {m3, d(2028, 1, 1), 5.0}})
	near(t, "extension total (python)", r.EmissionKG, 19.24744634073938, 1e-12)
}

// 附录 F.4：纳入延迟修复，本年未修复；次年在第 3 次周期检测后修复。
func TestAppendixF4(t *testing.T) {
	in := PointInput{Industry: OtherIndustry, Component: Valve, Medium: Gas, Accessible: true, WFTOC: 1,
		Periodic: quarterly([4]float64{50, 12000, 15000, 20000}, [4]bool{false, true, true, true})}
	r := HJ1230Draft2026.ComputePoint(2027, cst, in)
	if len(r.Segments) != 4 || r.Category != CatLeak {
		t.Fatalf("segments %d category %s", len(r.Segments), r.Category)
	}
	// Next year: still leaking at the first periodic detections, repaired after the 3rd.
	ts := []time.Time{d(2028, 3, 1), d(2028, 6, 1), d(2028, 9, 1), d(2028, 12, 1)}
	in2 := PointInput{Industry: OtherIndustry, Component: Valve, Medium: Gas, Accessible: true, WFTOC: 1,
		CarryLeak: &Measurement{At: d(2027, 12, 1), SV: 20000, Leak: true},
		Periodic: []Measurement{{At: ts[0], SV: 21000, Leak: true}, {At: ts[1], SV: 22000, Leak: true},
			{At: ts[2], SV: 23000, Leak: true}, {At: ts[3], SV: 3}},
		Retests: []Retest{{At: d(2028, 9, 20), SV: 10}}}
	r2 := HJ1230Draft2026.ComputePoint(2028, cst, in2)
	m1, m2 := d(2028, 4, 16), d(2028, 7, 17)
	m3 := time.Date(2028, 10, 16, 12, 0, 0, 0, cst)
	checkSegs(t, r2, [][3]any{
		{d(2028, 1, 1), m1, 21000.0}, {m1, m2, 22000.0}, {m2, d(2028, 9, 20), 23000.0},
		{d(2028, 9, 20), m3, 10.0}, {m3, d(2029, 1, 1), 3.0}})
}

// 上年泄漏在本年首次周期检测前修复：1 月 1 日至修复时间按上年泄漏值计。
func TestCarryLeakRepairedEarly(t *testing.T) {
	in := PointInput{Industry: OtherIndustry, Component: Valve, Medium: Gas, Accessible: true, WFTOC: 1,
		CarryLeak: &Measurement{At: d(2027, 12, 1), SV: 20000, Leak: true},
		Periodic:  []Measurement{{At: d(2028, 3, 1), SV: 4}, {At: d(2028, 9, 1), SV: 6}},
		Retests:   []Retest{{At: d(2028, 1, 15), SV: 10}}}
	r := HJ1230Draft2026.ComputePoint(2028, cst, in)
	m1 := midpoint(d(2028, 3, 1), d(2028, 9, 1))
	checkSegs(t, r, [][3]any{{d(2028, 1, 1), d(2028, 1, 15), 20000.0}, {d(2028, 1, 15), m1, 4.0}, {m1, d(2029, 1, 1), 6.0}})
	if r.Category != CatLeak {
		t.Errorf("category %s", r.Category)
	}
}

// 附录 B.3 未接触工艺介质时段不计入；年中投用按日期裁剪（A4）。
func TestWindows(t *testing.T) {
	in := PointInput{Industry: Refining, Component: Valve, Medium: Gas, Accessible: true, WFTOC: 1,
		Periodic: []Measurement{{At: d(2027, 7, 1), SV: 0}},
		Active:   []Window{{From: d(2027, 7, 1), To: d(2028, 1, 1)}},
		NoMedium: []Window{{From: d(2027, 10, 1), To: d(2027, 10, 11)}}}
	r := HJ1230Draft2026.ComputePoint(2027, cst, in)
	wantH := float64(184*24 - 10*24)
	near(t, "hours", r.Hours, wantH, 1e-12)
	near(t, "kg", r.EmissionKG, 7.8e-06*wantH, 1e-12)
	if len(r.Segments) != 2 {
		t.Errorf("segments %d", len(r.Segments))
	}
}

// 甲烷：式 (7) 不设上限；式 (9)、(11) 石油炼制最大取 10%；式 (12) 其他行业。
func TestMethane(t *testing.T) {
	ms := HJ1230Draft2026
	acc := PointInput{Industry: Refining, Component: Valve, Medium: Gas, Accessible: true, WFTOC: 1, WFCH4: 0.3,
		Periodic: []Measurement{{At: d(2027, 6, 1), SV: 0}}}
	r := ms.ComputePoint(2027, cst, acc)
	near(t, "accessible 0.7", r.EmissionKG, 7.8e-06*8760*0.7, 1e-12)

	inacc := acc
	inacc.Accessible = false
	r = ms.ComputePoint(2027, cst, inacc)
	// e = F × 1/(1−0.1) × 1; E = e × T × (1−0.1) = F × T
	near(t, "refining inaccessible", r.EmissionKG, 0.0268*8760, 1e-12)

	other := inacc
	other.Industry = OtherIndustry
	r = ms.ComputePoint(2027, cst, other)
	near(t, "other inaccessible", r.EmissionKG, 0.00597*8760*0.7, 1e-12)
}

func TestNoPeriodicFallsBackToAverage(t *testing.T) {
	in := PointInput{Industry: OtherIndustry, Component: Flange, Medium: Gas, Accessible: true, WFTOC: 1}
	r := HJ1230Draft2026.ComputePoint(2027, cst, in)
	if r.Category != CatAverage {
		t.Fatalf("category %s", r.Category)
	}
	near(t, "flange average", r.EmissionKG, 0.00183*8760, 1e-12)
}

func TestSum(t *testing.T) {
	rs := []PointResult{{Category: CatNoLeak, EmissionKG: 1}, {Category: CatLeak, EmissionKG: 2}, {Category: CatAverage, EmissionKG: 4}}
	s := Sum(rs)
	if s.TotalKG != 7 || s.Points != 3 || s.AverageKG != 4 {
		t.Fatalf("%+v", s)
	}
}
