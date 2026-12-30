package ldar

import (
	"math"
	"testing"
	"time"

	"github.com/HoneyMeta/SmartLDAR/server/internal/emission"
)

// An estimate gives the same figure as the accounting of the same points for a whole year.
func TestEstimateAgreesWithAccounting(t *testing.T) {
	ms := emission.HJ1230Draft2026
	loc := time.FixedZone("CST", 8*3600)
	for _, ind := range []emission.Industry{emission.Refining, emission.OtherIndustry} {
		for _, c := range Components {
			for _, m := range []string{"gas", "light_liquid", "heavy_liquid"} {
				for _, ch4 := range []float64{0, 5, 40, 100} {
					for _, sv := range []float64{-1, 0, 0.99, 1, 480, 49999, 50000, 90000} {
						in := emission.PointInput{Industry: ind, Component: emission.Component(c), Medium: emission.Medium(m), Accessible: sv >= 0, WFTOC: 1, WFCH4: ch4 / 100}
						row := EstimateRow{Component: c, Medium: m, Count: 7}
						if sv >= 0 {
							in.Periodic = []emission.Measurement{{At: time.Date(2027, 5, 1, 9, 0, 0, 0, loc), SV: sv}}
							row.SV = &sv
						}
						want := ms.ComputePoint(2027, loc, in).EmissionKG * 7
						got, err := estimate(ms, EstimateInput{Industry: string(ind), MethanePct: ch4, Rows: []EstimateRow{row}})
						if err != nil {
							t.Fatal(err)
						}
						if math.Abs(got.TotalKG-want) > 0.0006 {
							t.Fatalf("%s %s %s CH4 %v SV %v: estimate %v, accounting %v", ind, c, m, ch4, sv, got.TotalKG, want)
						}
					}
				}
			}
		}
	}
}

func TestEstimateByHand(t *testing.T) {
	sv := 1000.0
	got, err := estimate(emission.HJ1230Draft2026, EstimateInput{Industry: "other", Hours: 8000, Rows: []EstimateRow{
		{Component: "valve", Medium: "gas", Count: 1500},                 // 0.00597 kg/h
		{Component: "flange", Medium: "light_liquid", Count: 500},        // 0.00183 kg/h
		{Component: "pump", Medium: "light_liquid", Count: 0},            // left out
		{Component: "valve", Medium: "light_liquid", Count: 10, SV: &sv}, // 6.41e-6 × 1000^0.797
	}})
	if err != nil {
		t.Fatal(err)
	}
	avg := 0.00597*8000*1500 + 0.00183*8000*500
	meas := 6.41e-6 * math.Pow(1000, 0.797) * 8000 * 10
	near := func(name string, a, b float64) {
		t.Helper()
		if math.Abs(a-b) > 0.001 {
			t.Errorf("%s = %v, want %v", name, a, b)
		}
	}
	near("average", got.AverageKG, avg)
	near("measured", got.MeasuredKG, meas)
	near("total", got.TotalKG, avg+meas)
	if got.Points != 2010 || len(got.Rows) != 3 || got.Rows[2].Method != "correlation" || got.Tax["applies"] != true {
		t.Fatalf("%+v", got)
	}
	r := got.Tax["tax_range_yuan"].([]float64)
	near("tax from", r[0], math.Round((avg+meas)/0.95*8*100)/100)
	near("tax to", r[1], math.Round((avg+meas)/0.95*12*100)/100)
}

func TestEstimateRejects(t *testing.T) {
	bad := math.NaN()
	neg, low := -1.0, 7.0
	ok := EstimateRow{Component: "valve", Medium: "gas", Count: 1}
	for name, in := range map[string]EstimateInput{
		"industry":  {Industry: "x", Rows: []EstimateRow{ok}},
		"hours":     {Industry: "other", Hours: 9000, Rows: []EstimateRow{ok}},
		"hours -":   {Industry: "other", Hours: -1, Rows: []EstimateRow{ok}},
		"hours nan": {Industry: "other", Hours: bad, Rows: []EstimateRow{ok}},
		"methane":   {Industry: "other", MethanePct: 101, Rows: []EstimateRow{ok}},
		"rate":      {Industry: "other", TaxRate: &low, Rows: []EstimateRow{ok}},
		"grade":     {Industry: "other", Grade: "C", Rows: []EstimateRow{ok}},
		"component": {Industry: "other", Rows: []EstimateRow{{Component: "x", Medium: "gas", Count: 1}}},
		"medium":    {Industry: "other", Rows: []EstimateRow{{Component: "valve", Medium: "x", Count: 1}}},
		"count":     {Industry: "other", Rows: []EstimateRow{{Component: "valve", Medium: "gas", Count: -1}}},
		"sv":        {Industry: "other", Rows: []EstimateRow{{Component: "valve", Medium: "gas", Count: 1, SV: &neg}}},
		"rows":      {Industry: "other", Rows: make([]EstimateRow, maxEstimateRows+1)},
	} {
		if _, err := estimate(emission.HJ1230Draft2026, in); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if got, err := estimate(emission.HJ1230Draft2026, EstimateInput{Industry: "other"}); err != nil || got.TotalKG != 0 || got.Rows == nil {
		t.Errorf("empty: %+v %v", got, err)
	}
}
