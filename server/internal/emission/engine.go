package emission

import (
	"fmt"
	"math"
	"sort"
	"time"
)

// Band says which branch of formula (10) produced a rate.
type Band string

const (
	BandZero     Band = "zero"     // SV < 1: 默认零值排放速率
	BandEquation Band = "equation" // 1 ≤ SV < 50000: 相关方程
	BandPegged   Band = "pegged"   // SV ≥ 50000: 限定排放速率
	BandAverage  Band = "average"  // 平均排放系数法
)

// CorrelationRate returns the TOC emission rate (kg/h) of an accessible seal point by formula (10)
// and table E.1.
func (ms *MethodSet) CorrelationRate(ind Industry, c Component, m Medium, sv float64) (rate float64, band Band, row string, note string) {
	key, note := correlationKey(ind, c, m)
	r, ok := ms.Correlation[ind][key]
	if !ok {
		panic(fmt.Sprintf("emission: no table E.1 row %q for %s", key, ind))
	}
	switch {
	case sv < ms.ZeroBelow:
		return r.Zero, BandZero, key, note
	case sv >= ms.PeggedFrom:
		return r.Pegged, BandPegged, key, note
	default:
		return r.Coef * math.Pow(sv, r.Exponent), BandEquation, key, note
	}
}

// AverageRate returns the TOC emission rate (kg/h) by the average emission factor method:
// formula (11) for refining, formula (12) for other industries, with factors from table E.2.
func (ms *MethodSet) AverageRate(ind Industry, c Component, m Medium, wfTOC, wfCH4 float64) (rate float64, row string, note string) {
	key, note := averageKey(c, m)
	r := ms.Average[key]
	wfTOC = ms.wfTOC(wfTOC)
	if ind == Refining {
		ch4 := ms.capMethane(wfCH4)
		if wfTOC-ch4 <= 0 {
			return 0, key, joinNote(note, "WF_TOC−WF_甲烷 ≤ 0，排放速率记 0")
		}
		return r.Refining * wfTOC / (wfTOC - ch4) * wfTOC, key, note
	}
	return r.Other * wfTOC, key, note
}

// VOCRate is the VOCs emission rate (kg/h) of one seal point for an estimate without a ledger:
// by the correlation equations when a detection value is given, otherwise by the average emission
// factors. ComputePoint applies the same formulas to a point of the ledger.
func (ms *MethodSet) VOCRate(ind Industry, c Component, m Medium, wfCH4 float64, sv *float64) (rate float64, row, note string) {
	wfTOC := ms.wfTOC(1)
	if sv != nil {
		r, _, row, note := ms.CorrelationRate(ind, c, m, *sv)
		return r * vocFraction(wfTOC, wfCH4), row, note
	}
	rate, row, note = ms.AverageRate(ind, c, m, 1, wfCH4)
	if ind == Refining {
		wfCH4 = ms.capMethane(wfCH4)
	}
	return rate * vocFraction(wfTOC, wfCH4), row, note
}

func (ms *MethodSet) wfTOC(v float64) float64 {
	if ms.FixedWFTOC > 0 {
		return ms.FixedWFTOC
	}
	return v
}

func (ms *MethodSet) capMethane(v float64) float64 {
	if v < 0 {
		return 0
	}
	if ms.MethaneCap > 0 && v > ms.MethaneCap {
		return ms.MethaneCap
	}
	return v
}

// vocFraction is (WF_TOC − WF_甲烷)/WF_TOC of formulas (7), (8) and (9).
func vocFraction(wfTOC, wfCH4 float64) float64 {
	if wfTOC <= 0 {
		return 0
	}
	if wfCH4 < 0 {
		wfCH4 = 0
	}
	f := (wfTOC - wfCH4) / wfTOC
	if f < 0 {
		return 0
	}
	return f
}

// Measurement is a detection value that counts for accounting: a periodic detection (周期性检测值).
type Measurement struct {
	At       time.Time
	SV       float64 // 泄漏检测值, μmol/mol
	Leak     bool    // judged as a leak by the applicable leak definition
	RecordID string
}

// Retest is the passing re-test after a substantive repair (完成实质性修复后复测达标检测值).
type Retest struct {
	At       time.Time
	SV       float64
	RecordID string
}

// Window is a half-open time interval [From, To).
type Window struct {
	From, To time.Time
}

// PointInput is everything the engine needs for one seal point and one calendar year.
type PointInput struct {
	PointID    string
	Industry   Industry
	Component  Component
	Medium     Medium
	Accessible bool
	WFTOC      float64 // TOC mass fraction of the material, 0..1
	WFCH4      float64 // methane mass fraction of the material, 0..1

	// ForceAverage applies the average emission factor method to an accessible point, e.g. when
	// the compliance self-check finds its data does not meet the conditions of 10.1.
	ForceAverage  bool
	AverageReason string

	Periodic  []Measurement // periodic detections of the year
	Retests   []Retest      // passing re-tests after substantive repair in the year
	CarryLeak *Measurement  // last periodic detection of the previous year, if it was a leak still unrepaired at year end
	Active    []Window      // in-service windows; empty means the whole year
	NoMedium  []Window      // periods without process medium (附录 B.3)
}

// Category is the term of formula (6) a point falls in.
type Category string

const (
	CatNoLeak  Category = "accessible_no_leak" // 未泄漏可达点
	CatLeak    Category = "accessible_leak"    // 泄漏可达点
	CatAverage Category = "average"            // 不可达点及无检测值或检测报告不可采信的点
)

// Segment is a period with one emission rate.
type Segment struct {
	From, To time.Time
	Hours    float64
	SV       float64
	Source   string // periodic, retest, carry, average
	RecordID string
	Rate     float64 // TOC kg/h
	Band     Band
	KG       float64 // VOCs kg of this segment (after the methane fraction)
}

// PointResult is the accounting result of one point for one year.
type PointResult struct {
	PointID    string
	Year       int
	MethodID   string
	Category   Category
	Row        string // table row used
	EmissionKG float64
	Hours      float64
	VOCFrac    float64
	Segments   []Segment
	Notes      []string
}

// YearBounds returns [1 Jan 00:00, next 1 Jan 00:00) of year in loc.
func YearBounds(year int, loc *time.Location) (time.Time, time.Time) {
	return time.Date(year, 1, 1, 0, 0, 0, 0, loc), time.Date(year+1, 1, 1, 0, 0, 0, 0, loc)
}

// ComputePoint accounts one seal point for one calendar year.
func (ms *MethodSet) ComputePoint(year int, loc *time.Location, in PointInput) PointResult {
	y0, y1 := YearBounds(year, loc)
	res := PointResult{PointID: in.PointID, Year: year, MethodID: ms.ID}

	periodic := make([]Measurement, 0, len(in.Periodic))
	for _, p := range in.Periodic {
		if !p.At.Before(y0) && p.At.Before(y1) {
			periodic = append(periodic, p)
		}
	}
	sort.SliceStable(periodic, func(i, j int) bool { return periodic[i].At.Before(periodic[j].At) })

	useAverage := !in.Accessible || in.ForceAverage || len(periodic) == 0
	if useAverage {
		res.Category = CatAverage
		switch {
		case !in.Accessible:
			res.Notes = append(res.Notes, "不可达点，按平均排放系数法（10.2.3、10.3.2）")
		case in.ForceAverage:
			res.Notes = append(res.Notes, "数据不满足相关方程法条件，按平均排放系数法："+in.AverageReason)
		default:
			res.Notes = append(res.Notes, "本年无周期性检测值，按平均排放系数法")
		}
		rate, row, note := ms.AverageRate(in.Industry, in.Component, in.Medium, in.WFTOC, in.WFCH4)
		res.Row = row
		res.Notes = appendNote(res.Notes, note)
		ch4 := in.WFCH4
		if in.Industry == Refining {
			ch4 = ms.capMethane(ch4) // 式 (9)：石油炼制工业甲烷质量分数最大取 10%
		}
		res.VOCFrac = vocFraction(ms.wfTOC(in.WFTOC), ch4)
		segs := clip([]Segment{{From: y0, To: y1, Source: "average", Rate: rate, Band: BandAverage}}, in.Active, in.NoMedium)
		res.finish(segs)
		return res
	}

	res.Category = CatNoLeak
	res.VOCFrac = vocFraction(ms.wfTOC(in.WFTOC), in.WFCH4)
	segs, usedCarry := buildTimeline(y0, y1, periodic, in.Retests, in.CarryLeak)
	for _, p := range periodic {
		if p.Leak {
			res.Category = CatLeak
		}
	}
	if usedCarry {
		res.Category = CatLeak
		res.Notes = append(res.Notes, "上年泄漏延续至本年修复（附录 F 注 3：跨自然年分别核算）")
	}
	for i := range segs {
		rate, band, row, note := ms.CorrelationRate(in.Industry, in.Component, in.Medium, segs[i].SV)
		segs[i].Rate, segs[i].Band = rate, band
		res.Row = row
		res.Notes = appendNote(res.Notes, note)
	}
	res.finish(clip(segs, in.Active, in.NoMedium))
	return res
}

func (r *PointResult) finish(segs []Segment) {
	r.Segments = segs
	r.EmissionKG, r.Hours = 0, 0
	for i := range r.Segments {
		s := &r.Segments[i]
		s.Hours = s.To.Sub(s.From).Hours()
		s.KG = s.Rate * s.Hours * r.VOCFrac
		r.Hours += s.Hours
		r.EmissionKG += s.KG
	}
}

func midpoint(a, b time.Time) time.Time { return a.Add(b.Sub(a) / 2) }

// buildTimeline applies 10.4 a)–e). Periodic detection n represents [M(n−1), M(n)), where M are
// the midpoints between consecutive periodic detections, M(0) is 1 January and the last M is
// 31 December 24:00. A passing re-test after substantive repair ends the leak period (d): the
// re-test value represents the rest of the interval it falls in. When the repair comes after the
// midpoint, the leak period is extended to the repair time and the next periodic interval starts
// there (assumption A3, written into the accounting notes). A leak carried over from the previous
// year counts from 1 January to its repair only when the repair comes before the first periodic
// detection of the year; otherwise rule b) applies.
func buildTimeline(y0, y1 time.Time, periodic []Measurement, retests []Retest, carry *Measurement) ([]Segment, bool) {
	n := len(periodic)
	mids := make([]time.Time, n+1)
	mids[0] = y0
	for k := 1; k < n; k++ {
		mids[k] = midpoint(periodic[k-1].At, periodic[k].At)
	}
	mids[n] = y1

	rs := make([]Retest, 0, len(retests))
	for _, r := range retests {
		if !r.At.Before(y0) && r.At.Before(y1) {
			rs = append(rs, r)
		}
	}
	sort.SliceStable(rs, func(i, j int) bool { return rs[i].At.Before(rs[j].At) })

	var segs []Segment
	cursor := y0
	usedCarry := false
	ri := 0
	// Re-tests before the first periodic detection: they end a carried-over leak.
	for ri < len(rs) && rs[ri].At.Before(periodic[0].At) {
		if carry != nil && carry.Leak && !usedCarry && rs[ri].At.After(cursor) {
			segs = append(segs, Segment{From: y0, To: rs[ri].At, SV: carry.SV, Source: "carry", RecordID: carry.RecordID})
			cursor = rs[ri].At
			usedCarry = true
		}
		ri++
	}
	for k := 0; k < n; k++ {
		start := mids[k]
		if cursor.After(start) {
			start = cursor
		}
		end := mids[k+1]
		next := y1
		if k+1 < n {
			next = periodic[k+1].At
		}
		cur := Segment{SV: periodic[k].SV, Source: "periodic", RecordID: periodic[k].RecordID}
		curLeak := periodic[k].Leak
		for ri < len(rs) && rs[ri].At.Before(next) {
			r := rs[ri]
			ri++
			switch {
			case !r.At.After(start):
				cur = Segment{SV: r.SV, Source: "retest", RecordID: r.RecordID}
				curLeak = false
			case !r.At.Before(end):
				if curLeak {
					end = r.At // A3: leak lasts until the passing re-test
					curLeak = false
				}
			default:
				cur.From, cur.To = start, r.At
				segs = append(segs, cur)
				start = r.At
				cur = Segment{SV: r.SV, Source: "retest", RecordID: r.RecordID}
				curLeak = false
			}
		}
		if end.After(start) {
			cur.From, cur.To = start, end
			segs = append(segs, cur)
		}
		if end.After(cursor) {
			cursor = end
		}
	}
	return segs, usedCarry
}

// clip keeps the parts of segments inside the active windows and outside the no-medium windows.
func clip(segs []Segment, active, noMedium []Window) []Segment {
	out := segs
	if len(active) > 0 {
		var tmp []Segment
		for _, s := range out {
			for _, w := range active {
				f, t := maxTime(s.From, w.From), minTime(s.To, w.To)
				if t.After(f) {
					c := s
					c.From, c.To = f, t
					tmp = append(tmp, c)
				}
			}
		}
		out = tmp
	}
	for _, w := range noMedium {
		var tmp []Segment
		for _, s := range out {
			if !w.To.After(s.From) || !s.To.After(w.From) {
				tmp = append(tmp, s)
				continue
			}
			if w.From.After(s.From) {
				c := s
				c.To = w.From
				tmp = append(tmp, c)
			}
			if s.To.After(w.To) {
				c := s
				c.From = w.To
				tmp = append(tmp, c)
			}
		}
		out = tmp
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].From.Before(out[j].From) })
	return out
}

func maxTime(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}

func minTime(a, b time.Time) time.Time {
	if a.Before(b) {
		return a
	}
	return b
}

func joinNote(a, b string) string {
	if a == "" {
		return b
	}
	return a + "；" + b
}

func appendNote(notes []string, n string) []string {
	if n == "" {
		return notes
	}
	for _, x := range notes {
		if x == n {
			return notes
		}
	}
	return append(notes, n)
}

// Totals is formula (6) for a set of point results.
type Totals struct {
	NoLeakKG  float64 `json:"no_leak_kg"`
	LeakKG    float64 `json:"leak_kg"`
	AverageKG float64 `json:"average_kg"`
	TotalKG   float64 `json:"total_kg"`
	Points    int     `json:"points"`
}

// Sum adds up results by category.
func Sum(results []PointResult) Totals {
	var t Totals
	for _, r := range results {
		switch r.Category {
		case CatNoLeak:
			t.NoLeakKG += r.EmissionKG
		case CatLeak:
			t.LeakKG += r.EmissionKG
		default:
			t.AverageKG += r.EmissionKG
		}
		t.Points++
	}
	t.TotalKG = t.NoLeakKG + t.LeakKG + t.AverageKG
	return t
}
