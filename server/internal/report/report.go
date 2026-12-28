// Package report builds the LDAR ledgers (HJ 1230 修改单附录 B) and the annual report
// (HJ 1230 9.2, 表 D.3). Every number is taken from the records by query; nothing is generated.
package report

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/xuri/excelize/v2"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/ldar"
)

// Service produces reports and exports.
type Service struct {
	A *app.App
	L *ldar.Service
}

func (s *Service) yearRange(year int) (time.Time, time.Time, time.Time) {
	y0 := time.Date(year, 1, 1, 0, 0, 0, 0, s.A.Loc)
	y1 := y0.AddDate(1, 0, 0)
	asOf := y1
	if now := s.A.Now(); now.Before(asOf) {
		asOf = now
	}
	return y0, y1, asOf
}

func fnum(v *float64, prec int) string {
	if v == nil {
		return ""
	}
	return strconv.FormatFloat(*v, 'f', prec, 64)
}

func yesNo(b bool) string {
	if b {
		return "是"
	}
	return "否"
}

func (s *Service) tfmt(t *time.Time, layout string) string {
	if t == nil || t.IsZero() {
		return ""
	}
	return t.In(s.A.Loc).Format(layout)
}

const (
	toSecond = "2006-01-02 15:04:05"
	toHour   = "2006-01-02 15时"
)

// sheet writes a titled table with a streaming writer (large ledgers stay within memory).
func sheet(f *excelize.File, name, title, note string, header []string, widths []float64, rows func(add func([]any) error) error) error {
	idx, err := f.NewSheet(name)
	if err != nil {
		return err
	}
	_ = idx
	sw, err := f.NewStreamWriter(name)
	if err != nil {
		return err
	}
	for i, w := range widths {
		if err := sw.SetColWidth(i+1, i+1, w); err != nil {
			return err
		}
	}
	if err := sw.SetPanes(&excelize.Panes{Freeze: true, YSplit: 3, TopLeftCell: "A4", ActivePane: "bottomLeft"}); err != nil {
		return err
	}
	titleStyle, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Size: 14}})
	noteStyle, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Size: 9, Color: "595959"}})
	headStyle, _ := f.NewStyle(&excelize.Style{Font: &excelize.Font{Bold: true, Size: 10}, Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center", WrapText: true},
		Fill:   excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"F2F2F2"}},
		Border: []excelize.Border{{Type: "left", Color: "999999", Style: 1}, {Type: "right", Color: "999999", Style: 1}, {Type: "top", Color: "999999", Style: 1}, {Type: "bottom", Color: "999999", Style: 1}}})
	if err := sw.SetRow("A1", []any{excelize.Cell{Value: title, StyleID: titleStyle}}); err != nil {
		return err
	}
	if err := sw.SetRow("A2", []any{excelize.Cell{Value: note, StyleID: noteStyle}}); err != nil {
		return err
	}
	hc := make([]any, len(header))
	for i, h := range header {
		hc[i] = excelize.Cell{Value: h, StyleID: headStyle}
	}
	if err := sw.SetRow("A3", hc, excelize.RowOpts{Height: 42}); err != nil {
		return err
	}
	r := 4
	err = rows(func(vals []any) error {
		cell, _ := excelize.CoordinatesToCellName(1, r)
		r++
		return sw.SetRow(cell, vals)
	})
	if err != nil {
		return err
	}
	return sw.Flush()
}

// B1Header is the column list of 表 B.1 密封点基础台账 (HJ 1230 修改单).
var B1Header = []string{"序号", "装置单元名称", "装置类型（石化或其他）", "区域名称", "楼层", "群组编号", "密封点扩展号", "密封点类型", "物料名称", "温度（℃）",
	"物料状态", "是否保温", "是否不可达", "不可达原因", "工艺描述", "定位设备", "定位方位", "定位距离（m）", "公称直径（mm）", "建档时间", "是否永久移除",
	"永久移除日期", "永久移除原因", "TOC 平均质量分数（%）", "甲烷平均质量分数（%）"}

// B2Header is the column list of 表 B.2 密封点检测台账.
var B2Header = []string{"序号", "装置单元名称", "密封点群组编号", "密封点扩展号", "密封点类型", "检测开始时间（精确至秒）", "检测结束时间（精确至秒）", "检测人姓名",
	"检测设备型号", "检测设备编号", "仪器示值（µmol/mol）", "响应因子", "环境本底值（µmol/mol）", "泄漏检测值（µmol/mol）", "修复完成时间（精确至小时）",
	"复测时间（精确至秒）", "复测值（µmol/mol）", "是否延迟修复", "延迟修复原因"}

// HistoryTemplate is an empty workbook for the import of past detection records: 表 B.2 and notes.
func HistoryTemplate() ([]byte, error) {
	f := excelize.NewFile()
	defer f.Close()
	if err := sheet(f, "表B.2 检测台账", "表 B.2 密封点检测台账（历史检测记录导入表）", "从第 4 行开始填写；填写要求见“填写说明”", B2Header,
		[]float64{6, 18, 18, 9, 12, 19, 19, 10, 12, 12, 11, 8, 11, 11, 16, 19, 10, 7, 20}, func(func([]any) error) error { return nil }); err != nil {
		return nil, err
	}
	notes := [][]any{
		{"装置单元名称、群组编号、扩展号", "与系统台账一致；也可以删去这三列，改用一列“密封点编号”（完整编号）"},
		{"检测开始、结束时间", "如 2026-03-04 10:21:35；必须有时刻，系统不会替你补"},
		{"检测人、检测设备", "按原始记录填写；缺型号、编号、示值或本底值的，自查 C3 不合格，按平均排放系数法核算"},
		{"仪器示值、泄漏检测值", "至少填一项；两项都有时以泄漏检测值为准，并核对两者是否一致"},
		{"修复完成时间、复测时间、复测值", "只有泄漏点填写；没有合格复测的，系统会开出未关闭的维修单"},
		{"复测", "填在发现泄漏那一行的复测时间、复测值，不单独成行"},
		{"检测类型（可选，自己加一列）", "定期检测、初始检测或非常规检测；不写按定期检测"},
		{"目视检查", "检测设备型号填“目视”的行不导入"},
	}
	if err := sheet(f, "填写说明", "填写说明", "列名可以保留或去掉括号里的单位；列的顺序不限", []string{"列", "要求"}, []float64{34, 90}, func(add func([]any) error) error {
		for _, n := range notes {
			if err := add(n); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return nil, err
	}
	_ = f.DeleteSheet("Sheet1")
	f.SetActiveSheet(0)
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// B3Header is the column list of 表 B.3 未接触工艺介质密封点台账.
var B3Header = []string{"序号", "装置单元名称", "密封点群组编号", "密封点扩展号", "未接触工艺介质开始时间（精确至小时）", "未接触工艺介质停止时间（精确至小时）"}

// LedgerWorkbook exports 表 B.1、B.2、B.3 for an enterprise (B.2 and B.3 for the year).
func (s *Service) LedgerWorkbook(ctx context.Context, p *auth.Principal, ent string, year int) ([]byte, string, error) {
	if !p.Can(auth.PermLedgerRead) {
		return nil, "", app.ErrForbidden
	}
	if err := s.A.CheckEnterprise(ctx, p, ent); err != nil {
		return nil, "", err
	}
	var entName string
	if err := s.A.DB.QueryRow(ctx, `SELECT name FROM enterprise WHERE id = $1`, ent).Scan(&entName); err != nil {
		return nil, "", err
	}
	y0, y1, _ := s.yearRange(year)
	f := excelize.NewFile()
	defer f.Close()
	stamp := fmt.Sprintf("%s · 导出时间 %s · 蜂元智能LDAR %s", entName, s.A.Now().In(s.A.Loc).Format("2006-01-02 15:04"), app.Version)

	err := sheet(f, "表B.1 基础台账", "表 B.1 密封点基础台账", stamp+" · 含已永久移除的密封点", B1Header,
		[]float64{6, 18, 10, 10, 10, 18, 9, 14, 14, 8, 14, 7, 7, 22, 16, 12, 10, 9, 9, 17, 7, 12, 16, 10, 10},
		func(add func([]any) error) error {
			rows, err := s.A.DB.Query(ctx, `SELECT u.name, u.unit_type, coalesce(a.name, ''), coalesce(fl.name, ''), g.code, p.ext_no, p.component,
					coalesce(m.name, ''), m.temperature_c::float8, p.medium, p.insulated, p.accessible, p.inaccessible_reason, g.process_desc,
					g.locate_equipment, g.direction, g.distance_m::float8, p.size_mm::float8, p.created_at, p.removed, p.removed_on, p.removed_reason,
					(m.wf_toc * 100)::float8, (m.wf_ch4 * 100)::float8
				FROM point p JOIN unit u ON u.id = p.unit_id JOIN point_group g ON g.id = p.group_id
				LEFT JOIN area a ON a.id = g.area_id LEFT JOIN floor fl ON fl.id = g.floor_id
				LEFT JOIN material m ON m.id = coalesce(p.material_id, g.material_id)
				WHERE p.enterprise_id = $1 AND p.controlled ORDER BY u.code, g.code, p.ext_no`, ent)
			if err != nil {
				return err
			}
			defer rows.Close()
			n := 0
			for rows.Next() {
				var unit, utype, area, floor, gcode, ext, comp, mat, medium, reason, proc, leq, dir, rmReason string
				var temp, dist, size, toc, ch4 *float64
				var insulated, accessible, removed bool
				var created time.Time
				var removedOn *time.Time
				if err := rows.Scan(&unit, &utype, &area, &floor, &gcode, &ext, &comp, &mat, &temp, &medium, &insulated, &accessible, &reason, &proc,
					&leq, &dir, &dist, &size, &created, &removed, &removedOn, &rmReason, &toc, &ch4); err != nil {
					return err
				}
				n++
				ut := "其他"
				if utype == "petrochemical" {
					ut = "石化"
				}
				rm := ""
				if removedOn != nil {
					rm = removedOn.Format("2006-01-02")
				}
				if err := add([]any{n, unit, ut, area, floor, gcode, ext, ldar.ComponentName(comp), mat, fnum(temp, 1), ldar.MediumName(medium),
					yesNo(insulated), yesNo(!accessible), reason, proc, leq, dir, fnum(dist, 2), fnum(size, 0), s.tfmt(&created, toSecond),
					yesNo(removed), rm, rmReason, fnum(toc, 2), fnum(ch4, 2)}); err != nil {
					return err
				}
			}
			return rows.Err()
		})
	if err != nil {
		return nil, "", err
	}

	err = sheet(f, "表B.2 检测台账", fmt.Sprintf("表 B.2 密封点检测台账（%d 年）", year), stamp+" · 不含已作废记录；复测值列在对应泄漏记录行", B2Header,
		[]float64{6, 18, 18, 9, 12, 19, 19, 10, 12, 12, 11, 8, 11, 11, 16, 19, 10, 7, 20},
		func(add func([]any) error) error {
			rows, err := s.A.DB.Query(ctx, `SELECT u.name, g.code, p.ext_no, p.component, t.started_at, t.ended_at, t.detector_name, t.instrument_model,
					t.instrument_serial, t.reading::float8, t.response_factor::float8, t.background::float8, t.sv::float8, t.method,
					r.repaired_at, rt.started_at, rt.sv::float8, coalesce(r.delayed, false), coalesce(r.delay_reason, '')
				FROM detection t JOIN point p ON p.id = t.point_id JOIN unit u ON u.id = p.unit_id JOIN point_group g ON g.id = p.group_id
				LEFT JOIN repair r ON r.detection_id = t.id
				LEFT JOIN LATERAL (SELECT d2.started_at, d2.sv FROM detection d2 WHERE d2.repair_id = r.id AND d2.kind = 'retest' AND NOT d2.voided
					ORDER BY (d2.id = r.retest_id) DESC, d2.started_at DESC LIMIT 1) rt ON true
				WHERE t.enterprise_id = $1 AND NOT t.voided AND t.kind <> 'retest' AND t.started_at >= $2 AND t.started_at < $3
				ORDER BY u.code, t.started_at, g.code, p.ext_no`, ent, y0, y1)
			if err != nil {
				return err
			}
			defer rows.Close()
			n := 0
			for rows.Next() {
				var unit, gcode, ext, comp, detector, model, serial, method, delayReason string
				var started, ended time.Time
				var reading, rf, bg, sv, rtSV *float64
				var repaired, rtAt *time.Time
				var delayed bool
				if err := rows.Scan(&unit, &gcode, &ext, &comp, &started, &ended, &detector, &model, &serial, &reading, &rf, &bg, &sv, &method,
					&repaired, &rtAt, &rtSV, &delayed, &delayReason); err != nil {
					return err
				}
				n++
				if method != "instrument" {
					model, serial = "目视", ""
				}
				if err := add([]any{n, unit, gcode, ext, ldar.ComponentName(comp), s.tfmt(&started, toSecond), s.tfmt(&ended, toSecond), detector, model, serial,
					fnum(reading, 2), fnum(rf, 3), fnum(bg, 2), fnum(sv, 2), s.tfmt(repaired, toHour), s.tfmt(rtAt, toSecond), fnum(rtSV, 2),
					yesNo(delayed), delayReason}); err != nil {
					return err
				}
			}
			return rows.Err()
		})
	if err != nil {
		return nil, "", err
	}

	err = sheet(f, "表B.3 未接触工艺介质", fmt.Sprintf("表 B.3 未接触工艺介质密封点台账（%d 年）", year), stamp+" · 整个装置或群组停用时逐点列出", B3Header,
		[]float64{6, 20, 20, 10, 24, 24},
		func(add func([]any) error) error {
			rows, err := s.A.DB.Query(ctx, `SELECT u.name, g.code, p.ext_no, nm.started_at, nm.ended_at
				FROM no_medium_period nm JOIN unit u ON u.id = nm.unit_id
				JOIN point p ON p.unit_id = nm.unit_id AND (nm.group_id IS NULL OR p.group_id = nm.group_id) AND (nm.point_id IS NULL OR p.id = nm.point_id)
				JOIN point_group g ON g.id = p.group_id
				WHERE nm.enterprise_id = $1 AND p.controlled AND nm.started_at < $3 AND (nm.ended_at IS NULL OR nm.ended_at >= $2)
				ORDER BY u.code, nm.started_at, g.code, p.ext_no`, ent, y0, y1)
			if err != nil {
				return err
			}
			defer rows.Close()
			n := 0
			for rows.Next() {
				var unit, gcode, ext string
				var st time.Time
				var en *time.Time
				if err := rows.Scan(&unit, &gcode, &ext, &st, &en); err != nil {
					return err
				}
				n++
				if err := add([]any{n, unit, gcode, ext, s.tfmt(&st, toHour), s.tfmt(en, toHour)}); err != nil {
					return err
				}
			}
			return rows.Err()
		})
	if err != nil {
		return nil, "", err
	}
	_ = f.DeleteSheet("Sheet1")
	f.SetActiveSheet(0)
	buf, err := f.WriteToBuffer()
	if err != nil {
		return nil, "", err
	}
	_ = s.audit(ctx, p, ent, "ledger_export", map[string]any{"year": year})
	return buf.Bytes(), fmt.Sprintf("%s-密封点台账-%d.xlsx", entName, year), nil
}

func (s *Service) audit(ctx context.Context, p *auth.Principal, ent, action string, detail any) error {
	return s.A.Tx(ctx, func(tx pgx.Tx) error {
		return s.A.Audit(ctx, tx, p, action, "report", ent, ent, detail)
	})
}

// UnitStats is one row of 表 D.3 (and the totals row).
type UnitStats struct {
	UnitID     string   `json:"unit_id"`
	Name       string   `json:"name"`
	Controlled int      `json:"controlled"`  // a
	Detected   int      `json:"detected"`    // b
	Leaks      int      `json:"leaks"`       // c
	Severe     int      `json:"severe"`      // d ≥10000
	Recurring  int      `json:"recurring"`   // e
	Repaired   int      `json:"repaired"`    // 累计修复
	Delayed    int      `json:"delayed"`     // 累计延迟修复
	EmissionKG *float64 `json:"emission_kg"` // 实际年排放量（修改单）
}

// LeakRate is f (%): leak counts over detection counts.
func (u UnitStats) LeakRate() string { return pct(u.Leaks, u.Detected) }

// SevereRate is g (%).
func (u UnitStats) SevereRate() string { return pct(u.Severe, u.Detected) }

func pct(a, b int) string {
	if b == 0 {
		return "—"
	}
	return strconv.FormatFloat(float64(a)*100/float64(b), 'f', 2, 64) + "%"
}

// ComponentStats is one row of the per-type table (after 表 D.2).
type ComponentStats struct {
	Component    string `json:"component"`
	Controlled   int    `json:"controlled"`
	Inaccessible int    `json:"inaccessible"`
	Detected     int    `json:"detected"`
	Leaks        int    `json:"leaks"`
	Severe       int    `json:"severe"`
	Within5      int    `json:"within_5d"`
	Within15     int    `json:"within_15d"`
	Repaired     int    `json:"repaired"`
	Delayed      int    `json:"delayed"`
}

// Annual holds the data of the annual report.
type Annual struct {
	Year       int               `json:"year"`
	AsOf       time.Time         `json:"as_of"`
	Enterprise map[string]any    `json:"enterprise"`
	Units      []UnitStats       `json:"units"`
	Total      UnitStats         `json:"total"`
	Components []ComponentStats  `json:"components"`
	OpenLeaks  []map[string]any  `json:"open_leaks"`
	Emission   map[string]any    `json:"emission"`
	QC         map[string]any    `json:"qc"`
	SelfCheck  map[string]any    `json:"self_check"`
	Sources    map[string]int    `json:"sources"`
	Signed     int               `json:"signed"`
	Settings   map[string]string `json:"settings"`
	Analysis   *Note             `json:"analysis"` // approved analysis section, if any
	unitByID   map[string]*UnitStats
	compByKey  map[string]*ComponentStats
}

func (s *Service) countBy(ctx context.Context, sql string, args []any, set func(key string, vals []int)) error {
	rows, err := s.A.DB.Query(ctx, sql, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		vals, err := rows.Values()
		if err != nil {
			return err
		}
		key := fmt.Sprint(vals[0])
		nums := make([]int, 0, len(vals)-1)
		for _, v := range vals[1:] {
			switch x := v.(type) {
			case int64:
				nums = append(nums, int(x))
			case int32:
				nums = append(nums, int(x))
			default:
				nums = append(nums, 0)
			}
		}
		set(key, nums)
	}
	return rows.Err()
}

// AnnualData gathers the annual statistics of an enterprise.
func (s *Service) AnnualData(ctx context.Context, p *auth.Principal, ent string, year int) (*Annual, error) {
	if !p.Can(auth.PermReportMake) && !p.Can(auth.PermDetectRead) {
		return nil, app.ErrForbidden
	}
	if err := s.A.CheckEnterprise(ctx, p, ent); err != nil {
		return nil, err
	}
	// The self-check summary is the slowest part: compute it alongside the counts below.
	selfCheck := make(chan map[string]any, 1)
	go func() {
		sc, err := s.L.SelfCheck(ctx, p, ent, year)
		if err != nil {
			sc = nil
		} else {
			delete(sc, "items")
		}
		selfCheck <- sc
	}()
	y0, y1, asOf := s.yearRange(year)
	a := &Annual{Year: year, AsOf: asOf, unitByID: map[string]*UnitStats{}, compByKey: map[string]*ComponentStats{}, Sources: map[string]int{}, Settings: map[string]string{}}
	var info json.RawMessage
	if err := s.A.DB.QueryRow(ctx, `SELECT to_jsonb(e) - 'custom' FROM enterprise e WHERE e.id = $1`, ent).Scan(&info); err != nil {
		return nil, err
	}
	_ = json.Unmarshal(info, &a.Enterprise)
	var orgName string
	_ = s.A.DB.QueryRow(ctx, `SELECT o.name FROM enterprise e JOIN org o ON o.id = e.org_id WHERE e.id = $1`, ent).Scan(&orgName)
	a.Settings["org_name"] = orgName
	srows, err := s.A.DB.Query(ctx, `SELECT st.key, st.value #>> '{}' FROM org_setting st JOIN enterprise e ON e.org_id = st.org_id WHERE e.id = $1 AND st.key LIKE 'report.%'`, ent)
	if err == nil {
		for srows.Next() {
			var k, v string
			if srows.Scan(&k, &v) == nil && strings.TrimSpace(v) != "" {
				a.Settings[strings.TrimPrefix(k, "report.")] = v
			}
		}
		srows.Close()
	}

	urows, err := s.A.DB.Query(ctx, `SELECT id::text, code || ' ' || name FROM unit WHERE enterprise_id = $1 AND NOT archived ORDER BY code`, ent)
	if err != nil {
		return nil, err
	}
	for urows.Next() {
		var id, name string
		if err := urows.Scan(&id, &name); err != nil {
			urows.Close()
			return nil, err
		}
		a.Units = append(a.Units, UnitStats{UnitID: id, Name: name})
	}
	urows.Close()
	for i := range a.Units {
		a.unitByID[a.Units[i].UnitID] = &a.Units[i]
	}
	for _, c := range ldar.Components {
		a.Components = append(a.Components, ComponentStats{Component: c})
	}
	for i := range a.Components {
		a.compByKey[a.Components[i].Component] = &a.Components[i]
	}
	unit := func(k string) *UnitStats {
		if u := a.unitByID[k]; u != nil {
			return u
		}
		return &UnitStats{}
	}
	comp := func(k string) *ComponentStats {
		if c := a.compByKey[k]; c != nil {
			return c
		}
		return &ComponentStats{}
	}
	// The counts below are independent: each writes its own fields, so they run side by side.
	// Points in service at the report date (表 D.3 注 a).
	live := `p.enterprise_id = $1 AND p.controlled AND p.created_at < $2 AND (NOT p.removed OR p.removed_on IS NULL OR p.removed_on >= $2::date)`
	// Detections of the year: instrument checks of periodic, initial and non-routine kinds (表 D.3 注 b–d).
	det := `FROM detection t JOIN point p ON p.id = t.point_id WHERE t.enterprise_id = $1 AND NOT t.voided AND t.method = 'instrument'
		AND t.kind IN ('periodic', 'initial', 'nonroutine') AND t.started_at >= $2 AND t.started_at < $3`
	agg := `count(*), count(*) FILTER (WHERE t.is_leak), count(*) FILTER (WHERE t.is_leak AND t.sv >= 10000) `
	rep := `FROM repair r JOIN point p ON p.id = r.point_id WHERE r.enterprise_id = $1 AND r.status <> 'cancelled' AND r.found_at >= $2 AND r.found_at < $3`
	qc := map[string]any{}
	var bgN int
	err = app.Parallel(4,
		func() error {
			return s.countBy(ctx, `SELECT p.unit_id::text, count(*) FROM point p WHERE `+live+` GROUP BY 1`, []any{ent, asOf},
				func(k string, v []int) { unit(k).Controlled = v[0] })
		},
		func() error {
			return s.countBy(ctx, `SELECT p.component, count(*), count(*) FILTER (WHERE NOT p.accessible) FROM point p WHERE `+live+` GROUP BY 1`, []any{ent, asOf},
				func(k string, v []int) { comp(k).Controlled, comp(k).Inaccessible = v[0], v[1] })
		},
		// One pass over the year's detections, by unit and component.
		func() error {
			return s.countBy(ctx, `SELECT p.unit_id::text || '|' || p.component, `+agg+det+` GROUP BY p.unit_id, p.component`, []any{ent, y0, y1},
				func(k string, v []int) {
					uk, ck, _ := strings.Cut(k, "|")
					u, c := unit(uk), comp(ck)
					u.Detected, u.Leaks, u.Severe = u.Detected+v[0], u.Leaks+v[1], u.Severe+v[2]
					c.Detected, c.Leaks, c.Severe = c.Detected+v[0], c.Leaks+v[1], c.Severe+v[2]
				})
		},
		// 注 e: points that leaked again at ≥10000 after a repair closed in the year. Driven by
		// the repairs, which are few, rather than by the year's detections.
		func() error {
			return s.countBy(ctx, `SELECT p.unit_id::text, count(DISTINCT t.point_id)
					FROM repair r JOIN point p ON p.id = r.point_id JOIN detection t ON t.point_id = r.point_id AND t.started_at > r.closed_at
					WHERE r.enterprise_id = $1 AND r.closed_at IS NOT NULL AND r.found_at >= $2
						AND t.enterprise_id = $1 AND NOT t.voided AND t.method = 'instrument' AND t.kind IN ('periodic', 'initial', 'nonroutine')
						AND t.started_at >= $2 AND t.started_at < $3 AND t.is_leak AND t.sv >= 10000
					GROUP BY 1`,
				[]any{ent, y0, y1}, func(k string, v []int) { unit(k).Recurring = v[0] })
		},
		func() error {
			return s.countBy(ctx, `SELECT p.unit_id::text, count(*) FILTER (WHERE r.status = 'closed'), count(*) FILTER (WHERE r.delayed) `+rep+` GROUP BY 1`,
				[]any{ent, y0, y1}, func(k string, v []int) { u := unit(k); u.Repaired, u.Delayed = v[0], v[1] })
		},
		func() error {
			return s.countBy(ctx, `SELECT p.component,
					count(*) FILTER (WHERE r.status = 'closed' AND r.repaired_at <= r.first_attempt_due),
					count(*) FILTER (WHERE r.status = 'closed' AND r.repaired_at > r.first_attempt_due AND r.repaired_at <= r.repair_due),
					count(*) FILTER (WHERE r.status = 'closed'), count(*) FILTER (WHERE r.delayed) `+rep+` GROUP BY 1`,
				[]any{ent, y0, y1}, func(k string, v []int) {
					c := comp(k)
					c.Within5, c.Within15, c.Repaired, c.Delayed = v[0], v[1], v[2], v[3]
				})
		},
		// Emission: the annual run if there is one, otherwise the latest provisional run.
		func() error {
			var runID, kind string
			var runAsOf time.Time
			var totals, byUnit, params json.RawMessage
			err := s.A.DB.QueryRow(ctx, `SELECT id::text, kind, as_of, totals, by_unit, params FROM emission_run WHERE enterprise_id = $1 AND year = $2
				ORDER BY (kind = 'annual') DESC, created_at DESC LIMIT 1`, ent, year).Scan(&runID, &kind, &runAsOf, &totals, &byUnit, &params)
			if err == pgx.ErrNoRows {
				return nil
			} else if err != nil {
				return err
			}
			em := map[string]any{"id": runID, "kind": kind, "as_of": runAsOf}
			var t, pm map[string]any
			_ = json.Unmarshal(totals, &t)
			_ = json.Unmarshal(params, &pm)
			em["totals"], em["params"] = t, pm
			var bu map[string]struct {
				Totals struct {
					TotalKG float64 `json:"total_kg"`
				} `json:"totals"`
			}
			_ = json.Unmarshal(byUnit, &bu)
			for id, v := range bu {
				kg := v.Totals.TotalKG
				unit(id).EmissionKG = &kg
			}
			a.Emission = em
			return nil
		},
		// Leaks still open at the report date.
		func() error {
			open, err := s.A.DB.Query(ctx, `SELECT pt.code, r.found_at, r.repair_due, r.status, r.delayed, r.delay_reason, r.delay_until, d.sv::float8
				FROM repair r JOIN point pt ON pt.id = r.point_id JOIN detection d ON d.id = r.detection_id
				WHERE r.enterprise_id = $1 AND r.status IN ('open', 'attempted', 'delayed') AND r.found_at < $2 ORDER BY r.repair_due`, ent, y1)
			if err != nil {
				return err
			}
			defer open.Close()
			for open.Next() {
				var code, status, reason string
				var found, due time.Time
				var delayed bool
				var until *time.Time
				var sv *float64
				if err := open.Scan(&code, &found, &due, &status, &delayed, &reason, &until, &sv); err != nil {
					return err
				}
				a.OpenLeaks = append(a.OpenLeaks, map[string]any{"code": code, "found_at": found, "repair_due": due, "status": status, "delayed": delayed,
					"delay_reason": reason, "delay_until": until, "sv": sv, "overdue": !delayed && due.Before(asOf)})
			}
			return open.Err()
		},
		// Quality control of the year.
		func() error {
			// Same scope as the instrument records report (templates.go qcScope).
			return s.countBy(ctx, `SELECT c.kind, count(*), count(*) FILTER (WHERE NOT c.passed) FROM instrument_check c WHERE `+qcScope("c", "$1", "$4")+`
					AND c.checked_at >= $2 AND c.checked_at < $3 GROUP BY 1`, []any{ent, y0, y1, s.A.Loc.String()},
				func(k string, v []int) { qc[k] = map[string]int{"count": v[0], "failed": v[1]} })
		},
		func() error {
			_ = s.A.DB.QueryRow(ctx, `SELECT count(*) FROM background_record WHERE enterprise_id = $1 AND measured_at >= $2 AND measured_at < $3`, ent, y0, y1).Scan(&bgN)
			return nil
		},
		func() error {
			return s.countBy(ctx, `SELECT source_level, count(*), count(*) FILTER (WHERE device_verified) FROM detection WHERE enterprise_id = $1 AND NOT voided
					AND started_at >= $2 AND started_at < $3 GROUP BY 1`, []any{ent, y0, y1},
				func(k string, v []int) { a.Sources[k] = v[0]; a.Signed += v[1] })
		},
		func() error {
			var n Note
			err := s.A.DB.QueryRow(ctx, `SELECT r.body, coalesce(u.display_name, ''), r.approved_at, r.draft_id IS NOT NULL FROM report_note r LEFT JOIN app_user u ON u.id = r.approved_by
				WHERE r.enterprise_id = $1 AND r.year = $2 AND r.kind = 'analysis'`, ent, year).Scan(&n.Body, &n.ApprovedBy, &n.ApprovedAt, &n.AIDrafted)
			if err == nil {
				a.Analysis = &n
			}
			return nil
		},
	)
	if err != nil {
		return nil, err
	}
	qc["background"] = bgN
	a.QC = qc
	for _, u := range a.Units {
		t := &a.Total
		t.Controlled += u.Controlled
		t.Detected += u.Detected
		t.Leaks += u.Leaks
		t.Severe += u.Severe
		t.Recurring += u.Recurring
		t.Repaired += u.Repaired
		t.Delayed += u.Delayed
		if u.EmissionKG != nil {
			if t.EmissionKG == nil {
				t.EmissionKG = new(float64)
			}
			*t.EmissionKG += *u.EmissionKG
		}
	}
	a.Total.Name = "合计"
	if sc := <-selfCheck; sc != nil {
		a.SelfCheck = sc
	}
	return a, nil
}

// Note is an approved text section of a report.
type Note struct {
	Body       string    `json:"body"`
	ApprovedBy string    `json:"approved_by"`
	ApprovedAt time.Time `json:"approved_at"`
	AIDrafted  bool      `json:"ai_drafted"`
}

var levelName = map[string]string{"direct": "仪器直连原始读数", "file": "仪器数据文件导入", "manual": "手工录入", "import": "历史表格导入（没有终端签名）"}

// AnnualReport renders the annual report (HJ 1230 9.2) as .docx.
func (s *Service) AnnualReport(ctx context.Context, p *auth.Principal, ent string, year int) ([]byte, string, error) {
	if !p.Can(auth.PermReportMake) {
		return nil, "", app.ErrForbidden
	}
	a, err := s.AnnualData(ctx, p, ent, year)
	if err != nil {
		return nil, "", err
	}
	str := func(k string) string {
		if v, ok := a.Enterprise[k]; ok && v != nil {
			return fmt.Sprint(v)
		}
		return ""
	}
	name := str("name")
	now := s.A.Now().In(s.A.Loc)
	d := &Doc{Landscape: true, Title: fmt.Sprintf("%s %d 年度 LDAR 报告", name, year),
		Footer: fmt.Sprintf("蜂元智能LDAR %s · 参数库 %s · 生成于 %s", app.Version, s.A.Params.Version, now.Format("2006-01-02 15:04"))}
	d.TitleBlock(fmt.Sprintf("%s\n%d 年度泄漏检测与修复（LDAR）报告", name, year),
		fmt.Sprintf("报告期 %d-01-01 至 %s　·　依据 HJ 1230—2021 第 9.2 条及附录 D（含 2026 年修改单）", year, a.AsOf.In(s.A.Loc).Add(-time.Second).Format("2006-01-02")))

	d.Heading(1, "一、企业基本信息")
	industry := map[string]string{"refining": "石油炼制", "petrochemical": "石油化学", "resin": "合成树脂", "other": "其他"}[str("industry")]
	maker := a.Settings["org_name"]
	if v := a.Settings["org_name_override"]; v != "" {
		maker = v
	}
	kv := [][2]string{{"企业名称", name}, {"统一社会信用代码", str("credit_code")}, {"地址", strings.TrimSpace(str("province") + str("city") + str("address"))},
		{"行业", industry}, {"是否位于重点地区", yesNo(str("key_region") == "true")}, {"排污许可证编号", str("permit_no")},
		{"联系人", str("contact")}, {"电话", str("phone")}, {"编制单位", maker}}
	if v := a.Settings["cma_no"]; v != "" {
		kv = append(kv, [2]string{"检验检测机构资质认定证书编号", v})
	}
	d.KeyValues(kv)

	d.Heading(1, "二、年度 LDAR 统计")
	d.Note(fmt.Sprintf("对应 HJ 1230 表 D.3；修改单在“累计延迟修复泄漏点数”右侧增加“实际年排放量（kg）”。受控密封点数截至 %s。", a.AsOf.In(s.A.Loc).Add(-time.Second).Format("2006-01-02")))
	head := []string{"装置名称", "受控密封点数 a", "检测密封点次 b", "泄漏点次 c", "≥10000 μmol/mol 的泄漏点次 d", "多次 ≥10000 μmol/mol 的泄漏点数量 e",
		"本年度平均泄漏率 f", "本年度平均严重泄漏率 g", "累计修复泄漏点数量", "累计延迟修复泄漏点数", "实际年排放量（kg）"}
	rows := [][]string{}
	for _, u := range append(append([]UnitStats{}, a.Units...), a.Total) {
		rows = append(rows, []string{u.Name, itoa(u.Controlled), itoa(u.Detected), itoa(u.Leaks), itoa(u.Severe), itoa(u.Recurring),
			u.LeakRate(), u.SevereRate(), itoa(u.Repaired), itoa(u.Delayed), fnum(u.EmissionKG, 2)})
	}
	d.Table(head, rows, []int{2600, 1250, 1250, 1100, 1450, 1450, 1250, 1350, 1250, 1250, 1350})
	d.Note("a 截至报告日的受控密封点数；b 一年内各次检测密封点之和（仪器检测，不含复测）；c 一年内各次检测发现的泄漏点之和，未修复或延迟修复的泄漏点重复计算；" +
		"d 其中泄漏检测值达到或超过 10000 μmol/mol 的点次；e 泄漏点修复后在本年度再次复发为 ≥10000 μmol/mol 的点数；f = c / b；g = d / b。")
	if a.Emission == nil {
		d.Note("本年度尚无排放核算结果，“实际年排放量”一列为空。")
	} else if a.Emission["kind"] != "annual" {
		d.Note("排放量取自暂估核算（年度核算完成前的结果），年终按中点法整体重算后以年度核算为准。")
	}

	d.Heading(1, "三、按密封点类型统计")
	d.Note("参照 HJ 1230 表 D.2 的分类。“5 日内”“15 日内”按执行标准的首次维修时限与实质性修复时限计，发现当日不计入。")
	crow := [][]string{}
	var ct ComponentStats
	for _, c := range a.Components {
		if c.Controlled == 0 && c.Detected == 0 {
			continue
		}
		crow = append(crow, []string{ldar.ComponentName(c.Component), itoa(c.Controlled), itoa(c.Inaccessible), itoa(c.Detected), itoa(c.Leaks), itoa(c.Severe),
			itoa(c.Within5), itoa(c.Within15), itoa(c.Repaired), itoa(c.Delayed)})
		ct.Controlled += c.Controlled
		ct.Inaccessible += c.Inaccessible
		ct.Detected += c.Detected
		ct.Leaks += c.Leaks
		ct.Severe += c.Severe
		ct.Within5 += c.Within5
		ct.Within15 += c.Within15
		ct.Repaired += c.Repaired
		ct.Delayed += c.Delayed
	}
	crow = append(crow, []string{"合计", itoa(ct.Controlled), itoa(ct.Inaccessible), itoa(ct.Detected), itoa(ct.Leaks), itoa(ct.Severe),
		itoa(ct.Within5), itoa(ct.Within15), itoa(ct.Repaired), itoa(ct.Delayed)})
	d.Table([]string{"密封点类型", "受控密封点数", "不可达密封点数", "检测密封点次", "泄漏点次", "≥10000 μmol/mol 的泄漏点次", "首次维修时限内修复",
		"实质性修复时限内修复", "至今修复", "延迟修复"}, crow, []int{2400, 1350, 1350, 1350, 1200, 1600, 1500, 1600, 1200, 1200})
	if ct.Controlled > 0 {
		d.Note(fmt.Sprintf("不可达密封点占受控密封点的 %s。", pct(ct.Inaccessible, ct.Controlled)))
	}

	d.Heading(1, "四、未完成修复的泄漏点")
	if len(a.OpenLeaks) == 0 {
		d.Para("截至报告日，没有未完成修复的泄漏点。")
	} else {
		lr := [][]string{}
		for _, l := range a.OpenLeaks {
			found := l["found_at"].(time.Time)
			due := l["repair_due"].(time.Time)
			st := map[string]string{"open": "待处理", "attempted": "已尝试维修", "delayed": "延迟修复"}[l["status"].(string)]
			if l["overdue"].(bool) {
				st += "（已超期）"
			}
			note := ""
			if l["delayed"].(bool) {
				note = l["delay_reason"].(string)
				if u, ok := l["delay_until"].(*time.Time); ok && u != nil {
					note += "；计划修复 " + u.In(s.A.Loc).Format("2006-01-02")
				}
			}
			sv, _ := l["sv"].(*float64)
			lr = append(lr, []string{l["code"].(string), found.In(s.A.Loc).Format("2006-01-02 15:04"), fnum(sv, 1), due.In(s.A.Loc).Format("2006-01-02 15:04"), st, note})
		}
		d.Table([]string{"密封点编号", "发现时间", "泄漏检测值（μmol/mol）", "修复时限", "状态", "延迟修复原因与计划"}, lr, []int{3200, 1900, 1700, 1900, 1800, 4300})
	}

	d.Heading(1, "五、排放量核算")
	if a.Emission == nil {
		d.Para("本年度尚未进行排放量核算。")
	} else {
		t, _ := a.Emission["totals"].(map[string]any)
		pm, _ := a.Emission["params"].(map[string]any)
		f := func(k string) string {
			if v, ok := t[k].(float64); ok {
				return strconv.FormatFloat(v, 'f', 2, 64)
			}
			return ""
		}
		kindName := "暂估"
		if a.Emission["kind"] == "annual" {
			kindName = "年度核算"
		}
		d.Para(fmt.Sprintf("核算方法：%v（%v）。结果类型：%s，核算时间 %s。", pm["method_title"], pm["method_source"], kindName,
			a.Emission["as_of"].(time.Time).In(s.A.Loc).Format("2006-01-02 15:04")))
		d.Table([]string{"类别", "排放量（kg/年）"}, [][]string{{"可达且未泄漏（相关方程法）", f("no_leak_kg")}, {"可达且泄漏（相关方程法）", f("leak_kg")},
			{"不可达或数据不满足条件（平均排放系数法）", f("average_kg")}, {"合计", f("total_kg")}, {"其中 18 种单项物质（按物料组成）", f("deductible_substances_kg")}},
			[]int{7000, 3000})
		if as, ok := pm["assumptions"].([]any); ok && len(as) > 0 {
			d.Heading(3, "核算中的显式假设")
			items := []string{}
			for _, x := range as {
				items = append(items, fmt.Sprint(x))
			}
			d.Bullets(items)
		}
		d.Note(fmt.Sprintf("参数库版本 %v，自查规则版本 %v。环保税估算见核算模块，仅供参考，不作为申报依据。", pm["params_version"], pm["check_rules"]))
	}

	d.Heading(1, "六、质量保证与控制")
	kindName := map[string]string{"prep": "检测前准备（响应时间）", "zero_span": "零点与示值误差检查", "drift": "漂移核查"}
	qr := [][]string{}
	keys := []string{}
	for k := range a.QC {
		if k != "background" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := a.QC[k].(map[string]int)
		n := kindName[k]
		if n == "" {
			n = k
		}
		qr = append(qr, []string{n, itoa(v["count"]), itoa(v["failed"])})
	}
	qr = append(qr, []string{"环境本底值记录", fmt.Sprint(a.QC["background"]), ""})
	d.Table([]string{"项目", "次数", "不合格次数"}, qr, []int{5000, 2000, 2000})
	if sc := a.SelfCheck; sc != nil {
		d.Heading(3, "合规自查结果")
		sr := [][]string{}
		sum, _ := sc["summary"].(map[string]int)
		for _, k := range []string{"C1", "C2", "C3", "C4", "C5"} {
			n := sum[k]
			if k == "C2" {
				n -= sum["notice_C2"] + sum["longer_C2"]
			}
			sr = append(sr, []string{k, ruleText[k], itoa(n)})
			for _, notice := range []string{"notice_" + k, "longer_" + k} {
				if sum[notice] > 0 {
					sr = append(sr, []string{k, ruleText[notice], itoa(sum[notice])})
				}
			}
		}
		sr = append(sr, []string{"—", ruleText["inaccessible"], itoa(sum["inaccessible"])})
		if sum["exempt"] > 0 {
			sr = append(sr, []string{"—", ruleText["exempt"], itoa(sum["exempt"])})
		}
		if pr, ok := sc["process"].([]map[string]any); ok {
			for _, x := range pr {
				sr = append(sr, []string{fmt.Sprint(x["rule"]), fmt.Sprint(x["message"]), fmt.Sprint(x["count"])})
			}
		}
		d.Table([]string{"规则", "内容", "数量"}, sr, []int{1000, 7000, 1500})
		d.Note(fmt.Sprintf("自查规则版本 %v。合规自查只反映系统按明示规则的判断；检测数据是否采信由主管部门认定。", sc["rules_version"]))
	}

	sec := "七"
	if a.Analysis != nil {
		d.Heading(1, "七、年度分析与建议")
		for _, para := range strings.Split(a.Analysis.Body, "\n") {
			if strings.TrimSpace(para) != "" {
				d.Para(strings.TrimSpace(para))
			}
		}
		by := "由 AI 起草，"
		if !a.Analysis.AIDrafted {
			by = ""
		}
		d.Note(fmt.Sprintf("本节%s经 %s 于 %s 审定。文中数字取自本报告各表。", by, a.Analysis.ApprovedBy, a.Analysis.ApprovedAt.In(s.A.Loc).Format("2006-01-02")))
		sec = "八"
	}

	d.Heading(1, sec+"、数据来源")
	total := 0
	for _, v := range a.Sources {
		total += v
	}
	srcRows := [][]string{}
	for _, k := range []string{"direct", "file", "manual", "import"} {
		if k == "import" && a.Sources[k] == 0 {
			continue
		}
		srcRows = append(srcRows, []string{levelName[k], itoa(a.Sources[k]), pct(a.Sources[k], total)})
	}
	d.Table([]string{"来源等级", "检测记录数", "占比"}, srcRows, []int{5000, 2000, 2000})
	d.Note(fmt.Sprintf("其中 %d 条记录带有已登记终端的设备签名。检测记录只追加不改写，更正以作废加新记录的方式进行，作废原因留痕。", a.Signed))
	d.Note("本报告表格中的数字均由系统按检测、维修、质控记录自动取数，未经人工或模型改写。")

	b, err := d.Bytes()
	if err != nil {
		return nil, "", err
	}
	_ = s.audit(ctx, p, ent, "annual_report", map[string]any{"year": year})
	return b, fmt.Sprintf("%s-%d年度LDAR报告.docx", name, year), nil
}

var ruleText = map[string]string{
	"inaccessible": "不可达密封点（按平均排放系数法核算）",
	"C1":           "本年没有周期性检测值的密封点",
	"exempt":       "登记了豁免原因的密封点（免检条件成立且本年没有检测值的，按平均排放系数法核算）",
	"C2":           "检测频次不符合规定的密封点",
	"notice_C2":    "检测频次只满足“相邻间隔”或“自然周期”一种读法的密封点（提示，数据照常采用）",
	"longer_C2":    "连续三个检测周期无泄漏、按延长后的检测周期没有超期的密封点（GB 31570、31571、31572 的 5.3.3 e) 或地方标准的同类条款；数据照常采用）",
	"C3":           "检测记录缺仪器型号、编号、示值或本底值的密封点",
	"C4":           "当日检测前没有合格仪器检查的密封点",
	"C5":           "单点检测耗时过短的密封点",
}

func itoa(n int) string { return strconv.Itoa(n) }
