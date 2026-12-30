package ldar

import (
	"context"
	"math"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/emission"
)

// EstimateRow is a number of seal points of one type and material state. With SV every point of
// the row is taken to read that value (correlation equations); without it the average emission
// factors apply.
type EstimateRow struct {
	Component string   `json:"component"`
	Medium    string   `json:"medium"`
	Count     int      `json:"count"`
	SV        *float64 `json:"sv"`
}

// EstimateInput is a what-if question: nothing of it is stored.
type EstimateInput struct {
	Industry   string        `json:"industry"`    // refining or other
	Hours      float64       `json:"hours"`       // hours in contact with process medium, 0 = 8760
	MethanePct float64       `json:"methane_pct"` // methane mass fraction of the material, %
	TaxRate    *float64      `json:"tax_rate"`    // yuan per pollution equivalent, nil = the range 8–12
	Grade      string        `json:"grade"`       // performance grade A or B
	Rows       []EstimateRow `json:"rows"`
}

// EstimateLine is the result of one row.
type EstimateLine struct {
	EstimateRow
	Method     string  `json:"method"`       // average or correlation
	KGPerPoint float64 `json:"kg_per_point"` // kg/year
	KG         float64 `json:"kg"`
	Row        string  `json:"row"` // row of table E.1 or E.2
	Note       string  `json:"note,omitempty"`
}

// Estimate is the answer to an EstimateInput.
type Estimate struct {
	Rows         []EstimateLine `json:"rows"`
	Points       int            `json:"points"`
	Hours        float64        `json:"hours"`
	AverageKG    float64        `json:"average_kg"`
	MeasuredKG   float64        `json:"measured_kg"`
	TotalKG      float64        `json:"total_kg"`
	Method       string         `json:"method"`
	MethodTitle  string         `json:"method_title"`
	MethodSource string         `json:"method_source"`
	Tax          map[string]any `json:"tax"`
}

const maxEstimateRows = 100

// EstimateEmission works out yearly emissions from point counts alone, with the same method set
// as the accounting. It reads and writes no records.
func (s *Service) EstimateEmission(p *auth.Principal, in EstimateInput) (*Estimate, error) {
	if !p.Can(auth.PermEmissionRun) {
		return nil, app.ErrForbidden
	}
	return estimate(emission.Methods[0], in)
}

func estimate(ms *emission.MethodSet, in EstimateInput) (*Estimate, error) {
	ind := emission.Industry(in.Industry)
	if ind != emission.Refining && ind != emission.OtherIndustry {
		return nil, app.Fail("industry", "核算行业只能是石油炼制或其他行业")
	}
	if in.Hours == 0 {
		in.Hours = 8760
	}
	if !(in.Hours > 0 && in.Hours <= 8784) {
		return nil, app.Fail("hours", "年接触工艺介质时间应在 0～8784 小时之间")
	}
	if !(in.MethanePct >= 0 && in.MethanePct <= 100) {
		return nil, app.Fail("methane", "甲烷质量分数应在 0～100% 之间")
	}
	if in.TaxRate != nil && !(*in.TaxRate >= 8 && *in.TaxRate <= 12) {
		return nil, app.Fail("tax_rate", "税额标准应在 8～12 元之间")
	}
	if in.Grade != "" && in.Grade != "A" && in.Grade != "B" {
		return nil, app.Fail("grade", "绩效等级只能是 A 级或 B 级")
	}
	if len(in.Rows) > maxEstimateRows {
		return nil, app.Fail("rows", "一次最多试算 100 行")
	}
	out := &Estimate{Rows: []EstimateLine{}, Hours: in.Hours, Method: ms.ID, MethodTitle: ms.Title, MethodSource: ms.Source}
	for _, r := range in.Rows {
		if _, ok := componentName[r.Component]; !ok {
			return nil, app.Fail("component", "密封点类型无效")
		}
		if _, ok := mediumName[r.Medium]; !ok {
			return nil, app.Fail("medium", "物料状态无效")
		}
		if r.Count < 0 || r.Count > 1_000_000 {
			return nil, app.Fail("count", "密封点数量应在 0～1000000 之间")
		}
		if r.SV != nil && !(*r.SV >= 0 && *r.SV <= 1_000_000) {
			return nil, app.Fail("sv", "检测值应在 0～1000000 μmol/mol 之间")
		}
		if r.Count == 0 {
			continue
		}
		rate, row, note := ms.VOCRate(ind, emission.Component(r.Component), emission.Medium(r.Medium), in.MethanePct/100, r.SV)
		l := EstimateLine{EstimateRow: r, Method: "average", KGPerPoint: rate * in.Hours, Row: row, Note: note}
		l.KG = l.KGPerPoint * float64(r.Count)
		if r.SV != nil {
			l.Method = "correlation"
			out.MeasuredKG += l.KG
		} else {
			out.AverageKG += l.KG
		}
		out.TotalKG += l.KG
		out.Points += r.Count
		l.KGPerPoint, l.KG = round(l.KGPerPoint, 6), round(l.KG, 3)
		out.Rows = append(out.Rows, l)
	}
	if math.IsInf(out.TotalKG, 0) || math.IsNaN(out.TotalKG) {
		return nil, app.Fail("rows", "试算结果超出范围，请核对数量")
	}
	out.Tax = EstimateTax(out.TotalKG, 0, in.TaxRate, in.Grade, out.Points, "")
	out.TotalKG, out.AverageKG, out.MeasuredKG = round(out.TotalKG, 3), round(out.AverageKG, 3), round(out.MeasuredKG, 3)
	return out, nil
}

// LedgerCounts are the controlled seal points of the ledger by type and material state, to start
// an estimate from.
func (s *Service) LedgerCounts(ctx context.Context, p *auth.Principal, ent string) (map[string]any, error) {
	if !p.Can(auth.PermEmissionRun) || !p.Can(auth.PermLedgerRead) {
		return nil, app.ErrForbidden
	}
	if err := s.A.CheckEnterprise(ctx, p, ent); err != nil {
		return nil, err
	}
	rows, err := s.A.DB.Query(ctx, `SELECT p.component, p.medium, u.accounting_industry, count(*) FROM point p JOIN unit u ON u.id = p.unit_id
		WHERE p.enterprise_id = $1 AND p.controlled AND NOT p.removed AND NOT u.archived GROUP BY 1, 2, 3`, ent)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type key struct{ c, m string }
	n, byInd, total := map[key]int{}, map[string]int{}, 0
	for rows.Next() {
		var k key
		var ind string
		var c int
		if err := rows.Scan(&k.c, &k.m, &ind, &c); err != nil {
			return nil, err
		}
		n[k] += c
		byInd[ind] += c
		total += c
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	list := []EstimateRow{}
	for _, c := range Components {
		for _, m := range []string{"gas", "light_liquid", "heavy_liquid"} {
			if v := n[key{c, m}]; v > 0 {
				list = append(list, EstimateRow{Component: c, Medium: m, Count: v})
			}
		}
	}
	ind := "other"
	if byInd["refining"] > byInd["other"] {
		ind = "refining"
	}
	return map[string]any{"rows": list, "points": total, "industry": ind, "mixed": byInd["refining"] > 0 && byInd["other"] > 0,
		"refining": byInd["refining"], "other": byInd["other"]}, nil
}
