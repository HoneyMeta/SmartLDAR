package ldar

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/xuri/excelize/v2"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/params"
)

// Import of past detection records from a sheet in the layout of 表 B.2 (HJ 1230 修改单), so that
// a new user can bring along earlier years. The values are taken over as they stand: nothing is
// filled in, and no time, value or instrument is guessed. Every record is marked as imported and
// belongs to a batch that keeps the original file; a wrong batch is voided as a whole.

// HistoryInput describes one import.
type HistoryInput struct {
	EnterpriseID string
	FileName     string
	Provider     string // who made the detections (原检测单位)
	Note         string
	// ChecksConfirmed: the importer has checked the original records of the daily instrument
	// checks (HJ 1230 8.3.1). Without it, records whose check the system does not hold fail C4.
	ChecksConfirmed bool
	// SubstantiveConfirmed: the repair times in the sheet are those of substantive repairs
	// (实质性维修). Without it, a passing re-test does not end the leak in the accounting (修改单 10.1).
	SubstantiveConfirmed bool
	Commit               bool
}

// HistoryResult is returned for the preview and the import. Rows lists the rows with something
// to say, errors first, at most historyMaxRows of them; Summary counts all rows.
type HistoryResult struct {
	ID        string          `json:"id,omitempty"`
	Sheet     string          `json:"sheet"`
	Columns   []string        `json:"columns"` // recognised headers, as written in the sheet
	Rows      []ImportRow     `json:"rows"`
	Sample    []HistorySample `json:"sample"` // the first records as they were read, to spot shifted columns
	Truncated int             `json:"truncated"`
	Summary   map[string]int  `json:"summary"`
	FirstAt   *time.Time      `json:"first_at"`
	LastAt    *time.Time      `json:"last_at"`
	Committed bool            `json:"committed"`
	Message   string          `json:"message"`
	Notes     []string        `json:"notes"` // remarks on the sheet as a whole
}

// HistorySample shows how a row was read.
type HistorySample struct {
	Row        int       `json:"row"`
	Code       string    `json:"code"`
	Started    time.Time `json:"started_at"`
	Ended      time.Time `json:"ended_at"`
	Detector   string    `json:"detector"`
	Model      string    `json:"model"`
	Serial     string    `json:"serial"`
	Reading    *float64  `json:"reading"`
	Background *float64  `json:"background"`
	Factor     *float64  `json:"factor"`
	SV         *float64  `json:"sv"`
	Leak       bool      `json:"leak"`
}

const (
	historySamples  = 3
	historyMaxRows  = 500
	historyMaxLines = 100000
	historyMaxCols  = 100
	// A passing row this soon after a leak without a re-test of its own is most likely that re-test.
	historyRetestDays = 30
	historyMaxValue   = 1e7 // μmol/mol; 100 % is 1e6
)

var historyColumns = []columnDef{
	{"code", []string{"密封点编号", "密封点编码"}},
	{"unit", []string{"装置单元名称", "装置名称", "装置单元", "装置"}},
	{"group", []string{"密封点群组编号", "群组编号", "群组号"}},
	{"ext", []string{"密封点扩展号", "扩展号"}},
	{"started", []string{"检测开始时间", "开始时间", "检测时间"}},
	{"ended", []string{"检测结束时间", "结束时间"}},
	{"detector", []string{"检测人姓名", "检测人员", "检测人"}},
	{"model", []string{"检测设备型号", "仪器型号"}},
	{"serial", []string{"检测设备编号", "仪器编号"}},
	{"reading", []string{"仪器示值", "示值"}},
	{"factor", []string{"响应因子"}},
	{"background", []string{"环境本底值", "本底值"}},
	{"sv", []string{"泄漏检测值", "净检测值"}},
	{"repaired", []string{"修复完成时间"}},
	{"retest_at", []string{"复测时间"}},
	{"retest", []string{"复测值"}},
	{"delayed", []string{"是否延迟修复", "延迟修复"}},
	{"delay_reason", []string{"延迟修复原因", "延迟原因"}},
	{"kind", []string{"检测类型", "检测类别", "检测性质"}}, // not in 表 B.2; optional
}

// How exact a time in a sheet is.
const (
	precDay = iota
	precHour
	precMinute
	precSecond
)

var sheetTimeRe = regexp.MustCompile(`^(\d{4})[-/.](\d{1,2})[-/.](\d{1,2})(?:\s+(\d{1,2})(?::(\d{1,2})(?::(\d{1,2})(?:\.\d+)?)?)?:?)?$`)

// sheetTime reads a time from a raw cell value: an Excel serial number or text. Nothing is
// assumed about missing parts; prec says how exact the value is.
func sheetTime(raw string, date1904 bool, loc *time.Location) (t time.Time, prec int, ok bool) {
	s := strings.TrimSpace(raw)
	if v, err := strconv.ParseFloat(s, 64); err == nil {
		if date1904 {
			v += 1462
		}
		if v < 30000 || v > 80000 { // 1982 to 2119; anything else is not a date
			return time.Time{}, 0, false
		}
		day := math.Floor(v)
		sec := int(math.Round((v - day) * 86400))
		t = time.Date(1899, 12, 30+int(day), 0, 0, sec, 0, loc)
		if sec == 0 {
			return t, precDay, true
		}
		return t, precSecond, true
	}
	s = strings.NewReplacer("年", "-", "月", "-", "日", " ", "时", ":", "点", ":", "分", ":", "秒", "", "：", ":", "T", " ", "　", " ").Replace(s)
	m := sheetTimeRe.FindStringSubmatch(strings.Join(strings.Fields(s), " "))
	if m == nil {
		return time.Time{}, 0, false
	}
	n := make([]int, 7)
	for i := 1; i < 7; i++ {
		if m[i] != "" {
			n[i], _ = strconv.Atoi(m[i])
			if i >= 4 {
				prec = i - 3
			}
		}
	}
	t = time.Date(n[1], time.Month(n[2]), n[3], n[4], n[5], n[6], 0, loc)
	if t.Year() != n[1] || int(t.Month()) != n[2] || t.Day() != n[3] || n[4] > 23 || n[5] > 59 || n[6] > 59 || n[1] < 1982 {
		return time.Time{}, 0, false
	}
	return t, prec, true
}

// sheetValue reads a concentration or factor; an empty cell gives nil.
func sheetValue(raw string) (*float64, bool) {
	s := strings.NewReplacer(",", "", "，", "", " ", "", "　", "").Replace(strings.TrimSpace(raw))
	if s == "" || s == "-" || s == "—" || s == "/" {
		return nil, true
	}
	v, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsNaN(v) || v < 0 || v > historyMaxValue {
		return nil, false
	}
	return &v, true
}

type historyPoint struct {
	id, code, comp, medium, std string
	flags                       []string
	removed                     bool
}

// historyKinds are the entries of the optional column 检测类型; empty means a periodic detection.
var historyKinds = map[string]string{"": "", "定期": "periodic", "定期检测": "periodic", "例行检测": "periodic", "常规检测": "periodic", "初始": "initial", "初始检测": "initial", "首次检测": "initial",
	"非常规": "nonroutine", "非常规检测": "nonroutine", "复测": "retest", "复检": "retest", "目视": "visual", "目视检查": "visual"}

type sheetRow struct {
	n     int // row number in the sheet
	cells []string
}

// historyRec is one accepted row of the sheet.
type historyRec struct {
	row                     int
	pt                      *historyPoint
	started, ended          time.Time
	detector, model, serial string
	instrument              string
	reading, factor, bg, sv *float64
	threshold               float64
	ref                     string
	leak                    bool
	repaired, retestAt      *time.Time
	repairedDay             bool // only the date of the repair is known
	busy                    bool // the point has a repair order under way in the system
	retest                  *float64
	delayed                 bool
	delayReason             string
	rep                     ImportRow // what is said about the row
	kind                    string
	kindGiven               bool     // named in the sheet
	coarse                  bool     // a time without seconds
	mismatch                bool     // the value of the sheet is not what the reading gives (calc)
	calc                    *float64 // what the reading gives
	id, retestID            string
	retestLeak              bool
}

// closes reports whether the row tells of a passing re-test.
func (x *historyRec) closes() bool { return x.retestAt != nil && !x.retestLeak }

// ImportHistory previews (Commit false) or imports past detection records. Rows with errors stop
// the whole import; rows already in the system (same point, same start) are skipped, so the same
// sheet can be sent again after corrections.
func (s *Service) ImportHistory(ctx context.Context, p *auth.Principal, in HistoryInput, data []byte) (*HistoryResult, error) {
	if !p.Can(auth.PermLedgerWrite) || !p.Can(auth.PermQCReview) {
		return nil, app.ErrForbidden
	}
	if err := s.A.CheckEnterprise(ctx, p, in.EnterpriseID); err != nil {
		return nil, err
	}
	in.Provider, in.Note = strings.TrimSpace(in.Provider), strings.TrimSpace(in.Note)
	if r := []rune(in.FileName); len(r) > 200 {
		in.FileName = string(r[len(r)-200:])
	}
	if in.Commit && in.Provider == "" {
		return nil, app.Fail("provider", "请填写原检测单位")
	}
	f, err := openSheet(data)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	res := &HistoryResult{Summary: map[string]int{}, Rows: []ImportRow{}, Sample: []HistorySample{}, Notes: []string{}}
	var rows []sheetRow
	var cols map[string]int
	others := 0
	for _, sh := range f.GetSheetList() {
		it, err := f.Rows(sh)
		if err != nil {
			return nil, app.Fail("file", fmt.Sprintf("工作表“%s”读不出来，文件可能已损坏", sh))
		}
		var c map[string]int
		n := 1
		for ; it.Next(); n++ {
			r, err := it.Columns(excelize.Options{RawCellValue: true})
			if err != nil {
				_ = it.Close()
				return nil, app.Fail("file", fmt.Sprintf("工作表“%s”第 %d 行读不出来，文件可能已损坏；没有导入任何数据", sh, n))
			}
			if len(r) > historyMaxCols {
				r = r[:historyMaxCols]
			}
			if c == nil {
				if n > 15 {
					break
				}
				if c = historyHeader(r); c == nil {
					continue
				}
				if cols != nil {
					others++
					break
				}
				res.Sheet, cols = sh, c
				for j, h := range r {
					for _, k := range c {
						if k == j {
							res.Columns = append(res.Columns, strings.Join(strings.Fields(h), ""))
						}
					}
				}
				continue
			}
			if strings.TrimSpace(strings.Join(r, "")) == "" {
				continue
			}
			if len(rows) == historyMaxLines {
				_ = it.Close()
				return nil, app.Fail("size", "一次最多导入 10 万行，请按年份或装置分开")
			}
			rows = append(rows, sheetRow{n, r})
		}
		err = it.Error()
		_ = it.Close()
		if err != nil {
			return nil, app.Fail("file", fmt.Sprintf("工作表“%s”在第 %d 行之后读不出来，文件可能已损坏；没有导入任何数据", sh, n-1))
		}
	}
	if cols == nil {
		return nil, app.Fail("header", "没有找到表头：需要“检测开始时间”“检测人姓名”“仪器示值”或“泄漏检测值”，以及“密封点编号”或“装置单元名称、密封点群组编号、密封点扩展号”（参照 HJ 1230 修改单表 B.2）")
	}
	props, _ := f.GetWorkbookProps()
	date1904 := props.Date1904 != nil && *props.Date1904

	errRollback := errors.New("rollback")
	importID := app.NewID()
	err = s.A.Tx(ctx, func(tx pgx.Tx) error {
		// One import per enterprise at a time: the check for records already there must hold until commit.
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('detection_import:' || $1, 0))`, in.EnterpriseID); err != nil {
			return err
		}
		recs, err := s.readHistory(ctx, tx, p, in, res, rows, cols, date1904)
		if err != nil {
			return err
		}
		if res.Summary["error"] > 0 {
			res.Message = fmt.Sprintf("有 %d 行错误，改正后再导入；本次没有写入任何数据", res.Summary["error"])
			return errRollback
		}
		if len(recs) == 0 {
			res.Message = "没有可导入的检测记录"
			return errRollback
		}
		if !in.Commit {
			res.Message = "预览：确认无误后再导入"
			return errRollback
		}
		return s.writeHistory(ctx, tx, p, in, res, recs, importID, data)
	})
	if err != nil && !errors.Is(err, errRollback) {
		return nil, err
	}
	if others > 0 {
		res.Message += fmt.Sprintf("。另有 %d 张工作表也像检测台账，请分开导入", others)
	}
	slices.SortStableFunc(res.Rows, func(a, b ImportRow) int {
		return cmp.Or(boolInt(len(a.Errors) == 0)-boolInt(len(b.Errors) == 0), a.Row-b.Row)
	})
	if n := len(res.Rows) - historyMaxRows; n > 0 {
		res.Rows, res.Truncated = res.Rows[:historyMaxRows], n
	}
	if err == nil {
		res.Committed, res.ID, res.Message = true, importID, "已导入"
	}
	return res, nil
}

// historyHeader finds the columns when the row is the header of a detection ledger.
func historyHeader(r []string) map[string]int {
	c := mapHeaders(historyColumns, r)
	has := func(k string) bool { _, ok := c[k]; return ok }
	if has("started") && has("detector") && (has("reading") || has("sv")) && (has("code") || has("unit") && has("group") && has("ext")) {
		return c
	}
	return nil
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// readHistory turns the sheet into records, in time order, and judges each with the standard the
// unit follows.
func (s *Service) readHistory(ctx context.Context, tx pgx.Tx, p *auth.Principal, in HistoryInput, res *HistoryResult,
	rows []sheetRow, cols map[string]int, date1904 bool) ([]*historyRec, error) {
	var keyRegion bool
	if err := tx.QueryRow(ctx, `SELECT key_region FROM enterprise WHERE id = $1`, in.EnterpriseID).Scan(&keyRegion); err != nil {
		return nil, err
	}
	byCode, byParts := map[string]*historyPoint{}, map[string]*historyPoint{}
	pr, err := tx.Query(ctx, `SELECT p.id::text, p.code, p.component, p.medium, ldar_std(u.standard, e.local_standards), p.special, coalesce(m.low_hap, false), p.removed,
			u.code, u.name, g.code, p.ext_no
		FROM point p JOIN unit u ON u.id = p.unit_id JOIN enterprise e ON e.id = p.enterprise_id JOIN point_group g ON g.id = p.group_id
		LEFT JOIN material m ON m.id = p.material_id
		WHERE p.enterprise_id = $1 ORDER BY p.removed DESC`, in.EnterpriseID) // points in use come last and win over removed ones
	if err != nil {
		return nil, err
	}
	for pr.Next() {
		x := &historyPoint{}
		var special, ucode, uname, group, ext string
		var lowHAP bool
		if err := pr.Scan(&x.id, &x.code, &x.comp, &x.medium, &x.std, &special, &lowHAP, &x.removed, &ucode, &uname, &group, &ext); err != nil {
			pr.Close()
			return nil, err
		}
		x.flags = params.PointFlags(special, lowHAP)
		byCode[x.code] = x
		for _, u := range []string{ucode, uname, ucode + " " + uname} {
			byParts[u+"|"+group+"|"+ext] = x
		}
	}
	pr.Close()
	if err := pr.Err(); err != nil {
		return nil, err
	}
	instruments := map[string]string{} // model|serial -> id
	ir, err := tx.Query(ctx, `SELECT id::text, model, serial FROM instrument WHERE org_id = $1`, p.OrgID)
	if err != nil {
		return nil, err
	}
	for ir.Next() {
		var id, model, serial string
		if err := ir.Scan(&id, &model, &serial); err != nil {
			ir.Close()
			return nil, err
		}
		instruments[normName(model)+"|"+normName(serial)] = id
	}
	ir.Close()
	if err := ir.Err(); err != nil {
		return nil, err
	}

	type limit struct {
		th  params.LeakThreshold
		err error
	}
	limits := map[string]limit{}
	leakFor := func(pt *historyPoint) (params.LeakThreshold, error) {
		k := strings.Join(append([]string{pt.std, pt.medium, pt.comp}, pt.flags...), "|")
		l, ok := limits[k]
		if !ok {
			if l.th, l.err = s.A.Params.LeakFor(pt.std, keyRegion, pt.medium, pt.comp, pt.flags...); l.err == nil {
				l.th = s.applyOverride(ctx, in.EnterpriseID, pt.std, pt.medium, l.th)
			}
			limits[k] = l
		}
		return l.th, l.err
	}
	// Points with a repair under way: the import leaves those orders alone and opens no second one.
	busy := map[string]time.Time{} // point -> when the leak was found
	rr, err := tx.Query(ctx, `SELECT point_id::text, found_at FROM repair WHERE enterprise_id = $1 AND status IN ('open', 'attempted', 'repaired', 'delayed')`, in.EnterpriseID)
	if err != nil {
		return nil, err
	}
	for rr.Next() {
		var id string
		var found time.Time
		if err := rr.Scan(&id, &found); err != nil {
			rr.Close()
			return nil, err
		}
		busy[id] = found
	}
	rr.Close()
	if err := rr.Err(); err != nil {
		return nil, err
	}
	cell := func(r []string, field string) string {
		if i, ok := cols[field]; ok && i < len(r) {
			return strings.TrimSpace(r[i])
		}
		return ""
	}
	now := s.A.Now()
	var recs []*historyRec
	seen := map[string]int{} // point|start -> row
	for _, sr := range rows {
		r := sr.cells
		row := ImportRow{Row: sr.n, Action: "create"}
		fail := func(msg string, args ...any) { row.Errors = append(row.Errors, fmt.Sprintf(msg, args...)) }
		warn := func(msg string, args ...any) { row.Warnings = append(row.Warnings, fmt.Sprintf(msg, args...)) }
		done := func(action string) {
			row.Action = action
			res.Summary[action]++
			if len(row.Errors)+len(row.Warnings) > 0 {
				res.Rows = append(res.Rows, row)
			}
		}
		x := &historyRec{row: sr.n, kind: "periodic", detector: cell(r, "detector"), model: cell(r, "model"), serial: cell(r, "serial"), delayReason: cell(r, "delay_reason")}

		// The point: by its full number, or by unit, group and extension.
		if code := cell(r, "code"); code != "" {
			row.Code = code
			x.pt = byCode[code]
		} else {
			ext := cell(r, "ext")
			if n, err := strconv.Atoi(ext); err == nil && n >= 0 {
				ext = fmt.Sprintf("%03d", n)
			}
			row.Code = cell(r, "group") + "-" + ext
			x.pt = byParts[cell(r, "unit")+"|"+cell(r, "group")+"|"+ext]
		}
		if x.pt == nil {
			fail("台账里没有这个密封点，请先导入台账（表 B.1）")
		} else {
			row.Code = x.pt.code
		}
		kind, known := historyKinds[cell(r, "kind")]
		if x.model == "目视" || kind == "visual" {
			warn("目视检查记录没有检测值，不导入")
			done("skip")
			continue
		}

		switch {
		case !known:
			fail("检测类型无法识别：“%s”（可填 定期检测、初始检测、非常规检测）", cell(r, "kind"))
		case kind == "retest":
			fail("复测不单独成行：请填在发现泄漏那一行的“复测时间”“复测值”两列")
		case kind != "":
			x.kind, x.kindGiven = kind, true
		}

		time1 := func(field, name string, least int) *time.Time {
			v := cell(r, field)
			if v == "" {
				return nil
			}
			t, prec, ok := sheetTime(v, date1904, s.A.Loc)
			switch {
			case !ok:
				fail("%s无法识别：“%s”", name, v)
				return nil
			case prec < least:
				fail("%s“%s”只有日期，缺少时刻；系统不补时间，请按原始记录填写", name, v)
				return nil
			case t.After(now):
				fail("%s晚于当前时间", name)
				return nil
			case prec < precSecond && least >= precMinute:
				x.coarse = true
			}
			return &t
		}
		started := time1("started", "检测开始时间", precMinute)
		ended := time1("ended", "检测结束时间", precMinute)
		if cell(r, "started") == "" {
			fail("缺少检测开始时间")
		}
		if x.detector == "" {
			fail("缺少检测人姓名")
		}
		value := func(field, name string) *float64 {
			v, ok := sheetValue(cell(r, field))
			if !ok {
				fail("%s应为不小于 0 的数字：“%s”", name, cell(r, field))
			}
			return v
		}
		x.reading, x.factor, x.bg, x.sv = value("reading", "仪器示值"), value("factor", "响应因子"), value("background", "环境本底值"), value("sv", "泄漏检测值")
		if x.reading == nil && x.sv == nil && len(row.Errors) == 0 {
			fail("缺少仪器示值和泄漏检测值")
		}
		if x.factor != nil && (*x.factor == 0 || *x.factor > 1000) {
			fail("响应因子不合理：%s", num(*x.factor))
		}
		x.repaired, x.retestAt, x.retest = time1("repaired", "修复完成时间", precDay), time1("retest_at", "复测时间", precMinute), value("retest", "复测值")
		notBefore := x.repaired // a re-test cannot be earlier than the repair, as exactly as the sheet tells
		if _, prec, ok := sheetTime(cell(r, "repaired"), date1904, s.A.Loc); ok && x.repaired != nil {
			x.repairedDay = prec == precDay
			if prec == precHour { // may be rounded up
				h := x.repaired.Add(-time.Hour)
				notBefore = &h
			}
		}
		var ok bool
		if x.delayed, ok = ParseBool(cell(r, "delayed")); !ok {
			fail("“是否延迟修复”应填是或否")
		}
		if (x.retestAt == nil) != (x.retest == nil) && len(row.Errors) == 0 {
			fail("复测时间和复测值要一起填写")
		}
		if len(row.Errors) > 0 {
			done("error")
			continue
		}
		x.started = *started
		if x.ended = x.started; ended != nil {
			x.ended = *ended
		} else {
			warn("没有检测结束时间，按与开始时间相同记录，自查会提示单点耗时过短")
		}
		if x.ended.Before(x.started) {
			fail("检测结束时间早于开始时间")
		} else if x.ended.Sub(x.started) > 24*time.Hour {
			fail("检测起止时间相差超过 24 小时")
		}
		key := x.pt.id + "|" + strconv.FormatInt(x.started.Unix(), 10)
		if first, dup := seen[key]; dup {
			fail("与第 %d 行是同一密封点、同一开始时间", first)
		}
		seen[key] = row.Row

		// The value of the sheet stands; when the reading is there too, the two are compared.
		if x.reading != nil {
			c := params.SVInput{Reading: *x.reading, ResponseFactor: x.factor}
			if x.bg != nil {
				c.Background = *x.bg
			}
			calc := params.ComputeSV(c).SV
			if x.sv == nil {
				x.sv = &calc
			} else if math.Abs(calc-*x.sv) > math.Max(1, 0.02*math.Max(calc, *x.sv)) {
				warn("表中的泄漏检测值 %s 与按示值、本底值、响应因子算出的 %s 不一致；按表中的值导入，请核对原始记录", num(*x.sv), num(calc))
				x.mismatch = true
			}
			x.calc = &calc
		}
		if x.reading != nil && x.bg != nil && *x.bg > *x.reading {
			warn("环境本底值 %s 高于仪器示值 %s，请核对各列有没有填错位置", num(*x.bg), num(*x.reading))
		}
		if x.model == "" || x.serial == "" || x.reading == nil || x.bg == nil {
			warn("缺仪器型号、编号、示值或本底值，自查 C3 不合格，按平均排放系数法核算")
		}
		th, err := leakFor(x.pt)
		if err != nil {
			fail("未找到适用的泄漏认定浓度：%s", err)
		} else {
			x.threshold, x.ref, x.leak = th.Value, th.Ref.String(), th.IsLeak(*x.sv)
			switch {
			case x.calc == nil || th.IsLeak(*x.calc) == x.leak:
			case x.leak:
				x.mismatch = true
				warn("按示值算出的 %s 没有达到泄漏认定浓度 %s，表中的 %s 达到了；按泄漏导入，请核对原始记录", num(*x.calc), num(th.Value), num(*x.sv))
			default:
				fail("按示值算出的 %s 达到泄漏认定浓度 %s，表中的泄漏检测值 %s 却没有达到，请按原始记录更正", num(*x.calc), num(th.Value), num(*x.sv))
			}
		}
		if x.leak {
			if x.repaired != nil && x.repaired.Add(24*time.Hour).Before(x.started) {
				fail("修复完成时间早于发现泄漏的时间")
			}
			if x.retestAt != nil {
				if x.retestAt.Before(x.ended) {
					fail("复测时间早于检测结束时间")
				} else if notBefore != nil && x.retestAt.Before(*notBefore) {
					fail("复测时间早于修复完成时间")
				}
				x.retestLeak = th.IsLeak(*x.retest)
			} else if x.repaired != nil {
				warn("没有复测时间和复测值，维修单保持未关闭")
			}
			if _, x.busy = busy[x.pt.id]; x.busy && !x.closes() {
				warn("该密封点在系统内已有未关闭的维修单：不另开维修单，表中的修复信息不导入")
			}
			if x.delayed && x.delayReason == "" {
				warn("延迟修复没有写明原因")
			}
		} else if x.repaired != nil || x.retestAt != nil || x.delayed {
			warn("检测值 %s 没有达到现行标准的泄漏认定浓度 %s，修复和复测信息不导入", num(*x.sv), num(x.threshold))
			x.repaired, x.retestAt, x.retest, x.delayed, x.delayReason = nil, nil, nil, false, ""
		}
		if len(row.Errors) > 0 {
			done("error")
			continue
		}
		x.instrument = instruments[normName(x.model)+"|"+normName(x.serial)]
		x.rep = row
		recs = append(recs, x)
	}

	slices.SortStableFunc(recs, func(a, b *historyRec) int { return a.started.Compare(b.started) })
	recs, err = s.matchHistory(ctx, tx, in.EnterpriseID, recs, res)
	if err != nil {
		return nil, err
	}

	// A passing record soon after a leak that has no re-test is most likely that re-test on a row
	// of its own. As a periodic detection it would end the leak without a word on the repair.
	leaks := map[string]*historyRec{}
	labelled := 0
	for _, x := range recs {
		if x.leak {
			if delete(leaks, x.pt.id); !x.closes() {
				leaks[x.pt.id] = x
			}
			continue
		}
		soon := func(leakAt time.Time) bool {
			return !x.started.Before(leakAt) && x.started.Sub(leakAt) <= historyRetestDays*24*time.Hour
		}
		l, found := leaks[x.pt.id], busy[x.pt.id]
		inSheet, inSystem := l != nil && soon(l.ended), !found.IsZero() && soon(found)
		switch {
		case !inSheet && !inSystem:
		case x.kindGiven:
			labelled++
		case inSheet:
			x.rep.Errors = append(x.rep.Errors, fmt.Sprintf("第 %d 行 %s 刚检出泄漏、没有复测，本行像是它的复测。是复测请填到发现泄漏那一行的“复测时间”“复测值”；确是另一次检测，请加一列“检测类型”并写明", l.row, l.started.In(s.A.Loc).Format("01-02")))
		default:
			x.rep.Errors = append(x.rep.Errors, fmt.Sprintf("系统内该密封点 %s 检出泄漏、维修单没有关闭，本行像是它的复测。复测请在维修单里登记；确是另一次检测，请加一列“检测类型”并写明", found.In(s.A.Loc).Format("01-02")))
		}
	}
	if labelled > 0 {
		res.Notes = append(res.Notes, fmt.Sprintf("有 %d 行在检出泄漏后 %d 天内合格，表中写明是另一次检测，不作复测处理；请对照原始记录确认", labelled, historyRetestDays))
	}

	coarse, whole := 0, 0
	recs = slices.DeleteFunc(recs, func(x *historyRec) bool {
		if len(x.rep.Errors) > 0 {
			x.rep.Action = "error"
		}
		res.Summary[x.rep.Action]++
		if len(x.rep.Errors)+len(x.rep.Warnings) > 0 {
			res.Rows = append(res.Rows, x.rep)
		}
		if x.rep.Action != "create" {
			return true
		}
		if len(res.Sample) < historySamples {
			res.Sample = append(res.Sample, HistorySample{Row: x.row, Code: x.pt.code, Started: x.started, Ended: x.ended, Detector: x.detector, Model: x.model, Serial: x.serial,
				Reading: x.reading, Background: x.bg, Factor: x.factor, SV: x.sv, Leak: x.leak})
		}
		count := func(k string, is bool) {
			if is {
				res.Summary[k]++
			}
		}
		count("leak", x.leak)
		count("retest", x.retestAt != nil)
		count("mismatch", x.mismatch)
		if x.coarse {
			coarse++
		}
		if x.started.Second() == 0 {
			whole++
		}
		return false
	})
	if len(recs) == 0 {
		return recs, nil
	}
	res.FirstAt, res.LastAt = &recs[0].started, &recs[len(recs)-1].started
	if coarse > 0 {
		res.Notes = append(res.Notes, fmt.Sprintf("有 %d 行的检测或复测时间没有精确到秒，修改单附录 B.2 要求精确至秒", coarse))
	} else if whole == len(recs) && whole >= 5 {
		res.Notes = append(res.Notes, "所有检测开始时间的秒数都是 00，像是只记到了分钟；修改单附录 B.2 要求精确至秒")
	}
	return recs, nil
}

// matchHistory compares the records with those in the system: rows already there (same point, same
// start) become "unchanged", with a word when the sheet now says something else.
func (s *Service) matchHistory(ctx context.Context, tx pgx.Tx, ent string, recs []*historyRec, res *HistoryResult) ([]*historyRec, error) {
	if len(recs) == 0 {
		return recs, nil
	}
	n := len(recs)
	points, at, day, retest := make([]string, n), make([]time.Time, n), make([]time.Time, n), make([]*time.Time, n)
	for i, x := range recs {
		points[i], at[i], day[i], retest[i] = x.pt.id, x.started, dayOf(x.started, s.A.Loc), x.retestAt
	}
	rows, err := tx.Query(ctx, `SELECT n.i, d.started_at, d.sv::float8, d.started_at >= n.at AND d.started_at < n.at + interval '1 second',
			n.retest IS NULL OR EXISTS (SELECT 1 FROM detection r WHERE r.point_id = n.point AND r.kind = 'retest' AND NOT r.voided AND r.started_at >= n.retest AND r.started_at < n.retest + interval '1 second')
		FROM unnest($1::uuid[], $2::timestamptz[], $3::timestamptz[], $4::timestamptz[]) WITH ORDINALITY AS n(point, at, day, retest, i)
		JOIN detection d ON d.point_id = n.point AND d.started_at >= n.day AND d.started_at < n.day + interval '1 day'
		WHERE NOT d.voided AND d.method = 'instrument' ORDER BY n.i, 4, d.started_at`, points, at, day, retest)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var i int64
		var t time.Time
		var sv *float64
		var same, retested bool
		if err := rows.Scan(&i, &t, &sv, &same, &retested); err != nil {
			return nil, err
		}
		x := recs[i-1]
		if !same {
			x.rep.Warnings = append(x.rep.Warnings, fmt.Sprintf("系统内当天 %s 已有该密封点的检测记录，请确认不是同一次检测", t.In(s.A.Loc).Format("15:04:05")))
			continue
		}
		x.rep.Action, x.rep.Warnings = "unchanged", nil
		if sv != nil && math.Abs(*sv-*x.sv) > 0.005 {
			x.rep.Warnings = append(x.rep.Warnings, fmt.Sprintf("系统内已有这条记录，检测值 %s 与表中的 %s 不同；没有更新。要更正，请先撤销原来那批再导入", num(*sv), num(*x.sv)))
		} else if !retested {
			x.rep.Warnings = append(x.rep.Warnings, "系统内已有这条记录，但没有表中的复测；没有更新。要补复测，请在维修单里登记，或撤销原来那批再导入")
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Records from the time the system was already in use belong to the app or the manual entry.
	var late int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM unnest($2::uuid[], $3::timestamptz[]) AS n(point, at)
		JOIN (SELECT point_id, min(started_at) AS first FROM detection WHERE enterprise_id = $1 AND import_id IS NULL AND NOT voided GROUP BY point_id) d ON d.point_id = n.point
		WHERE n.at > d.first + interval '1 second'`, ent, points, at).Scan(&late); err != nil {
		return nil, err
	}
	if late > 0 {
		res.Notes = append(res.Notes, fmt.Sprintf("有 %d 行晚于系统内该密封点的首条检测记录；系统启用以后的检测，请用手机端或手工录入", late))
	}
	return recs, nil
}

func num(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }

func normName(s string) string { return strings.ToUpper(strings.Join(strings.Fields(s), "")) }

// historyRepair is a repair order created by an import.
type historyRepair struct {
	id        string
	rec       *historyRec // the leak it was opened for
	first     time.Time
	due       time.Time
	ref       string
	status    string
	delayed   bool
	delayWhy  string
	delayStat string
	repaired  *time.Time
	retest    string
	closed    *time.Time
}

// retestDetector stands for the detector of a re-test, whom 表 B.2 does not name.
const retestDetector = "原表未载"

// writeHistory stores the records with their repairs and re-tests.
func (s *Service) writeHistory(ctx context.Context, tx pgx.Tx, p *auth.Principal, in HistoryInput, res *HistoryResult, recs []*historyRec, importID string, data []byte) error {
	file, err := s.A.Files.PutBytes(ctx, in.FileName, data, p.UserID, p.OrgID)
	if err != nil {
		return err
	}
	entID, err := uuid.Parse(in.EnterpriseID)
	if err != nil {
		return app.ErrNotFound
	}
	// The detector has no account here; the same name gives the same id, so that the check of
	// adjacent records (C6) works on imported ones too.
	detector := func(name string) string {
		return uuid.NewSHA1(entID, []byte("imported-detector|"+normName(name))).String()
	}
	all := sha256.New()
	hash := func(id, point, kind string, start, end time.Time, who string, vals ...any) string {
		h := sha256.New()
		fmt.Fprintf(h, "%s|%s|%s|%s|%s|%s|%s", id, point, kind, start.UTC().Format(time.RFC3339Nano), end.UTC().Format(time.RFC3339Nano), who, importID)
		for _, v := range vals {
			fmt.Fprintf(h, "|%v", v)
		}
		sum := hex.EncodeToString(h.Sum(nil))
		fmt.Fprintln(all, sum)
		return sum
	}
	type ruleMemo struct {
		rule params.Repair
		ref  string
	}
	rules := map[string]ruleMemo{}
	open := map[string]*historyRepair{} // point -> order of this import still open
	var repairs []*historyRepair
	var dets, actions [][]any
	last := recs[len(recs)-1].ended
	add := func(id string, x *historyRec, repairID, kind, whoID, who string, start, end time.Time, model, serial, instrument string, reading, factor, bg, sv *float64, leak, counts bool, sum string, raw map[string]any) {
		b, _ := json.Marshal(raw)
		dets = append(dets, []any{id, in.EnterpriseID, x.pt.id, nullable(repairID), kind, "instrument", start, end, whoID, who, nullable(instrument), model, serial,
			reading, factor, bg, sv, x.threshold, leak, s.A.Params.Version, x.ref, "import", importID, file.SHA256, string(b), counts, sum, p.UserID})
		if end.After(last) {
			last = end
		}
	}
	for _, x := range recs {
		x.id = app.NewID()
		raw := map[string]any{"import_row": x.row}
		if len(x.rep.Warnings) > 0 {
			raw["warnings"] = x.rep.Warnings
		}
		if x.coarse {
			raw["time_precision"] = "minute"
		}
		if x.mismatch {
			raw["mismatch"] = true // counted in C9
		}
		if x.kindGiven {
			raw["kind_given"] = true
		}
		add(x.id, x, "", x.kind, detector(x.detector), x.detector, x.started, x.ended, x.model, x.serial, x.instrument, x.reading, x.factor, x.bg, x.sv, x.leak, x.kind == "periodic",
			hash(x.id, x.pt.id, x.kind, x.started, x.ended, x.detector, deref(x.reading), deref(x.bg), deref(x.factor), deref(x.sv)), raw)
		if !x.leak {
			continue
		}
		rp := open[x.pt.id]
		if rp == nil {
			if x.busy && !x.closes() {
				continue // the order under way covers it
			}
			m, ok := rules[x.pt.std]
			if !ok {
				rule, ref, err := s.A.Params.RepairRule(x.pt.std)
				if err != nil {
					return app.Fail("params", "未找到适用的修复时限："+err.Error())
				}
				m = ruleMemo{rule, ref.String()}
				rules[x.pt.std] = m
			}
			first, _ := m.rule.FirstAttemptDue(x.ended, *x.sv, false, s.A.Loc)
			rp = &historyRepair{id: app.NewID(), rec: x, first: first, due: params.Deadline(x.ended, m.rule.CompleteDays, s.A.Loc), ref: m.ref, status: "open"}
			repairs = append(repairs, rp)
			open[x.pt.id] = rp
		}
		if x.repaired != nil {
			rp.repaired, rp.status = x.repaired, "attempted"
			note := fmt.Sprintf("第 %d 行", x.row)
			if x.repairedDay {
				note += "；原表只有日期，没有时刻"
			}
			actions = append(actions, []any{app.NewID(), rp.id, *x.repaired, "历史导入：原表只有修复完成时间", in.SubstantiveConfirmed, "", note, p.UserID})
		}
		if x.delayed || x.delayReason != "" { // a reason without "是": asked for, not approved
			rp.delayed, rp.delayWhy = x.delayed, x.delayReason
		}
		if x.retestAt != nil {
			x.retestID = app.NewID()
			counts := !x.retestLeak && x.repaired != nil && in.SubstantiveConfirmed
			// The sheet does not say who made the re-test.
			add(x.retestID, x, rp.id, "retest", detector("|"+x.retestID), retestDetector, *x.retestAt, *x.retestAt, "", "", "", nil, nil, nil, x.retest, x.retestLeak, counts,
				hash(x.retestID, x.pt.id, "retest", *x.retestAt, *x.retestAt, retestDetector, deref(x.retest)), map[string]any{"import_row": x.row, "note": "原表只有复测时间和复测值"})
			if x.retestLeak {
				rp.status = "attempted"
			} else {
				rp.status, rp.retest, rp.closed = "closed", x.retestID, x.retestAt
				if rp.repaired == nil {
					rp.repaired = x.retestAt
				}
				delete(open, x.pt.id)
			}
		}
	}
	for _, rp := range open {
		// Who approved a delay is not in the sheet: an order still open waits for a decision here.
		if rp.delayed || rp.delayWhy != "" {
			rp.delayed, rp.delayStat = false, "requested"
		}
	}

	if _, err := tx.Exec(ctx, `INSERT INTO detection_import(id, enterprise_id, file_sha256, file_name, sheet, provider, note, checks_confirmed, substantive_confirmed, records, leaks, first_at, last_at, content_hash, created_by)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15)`, importID, in.EnterpriseID, file.SHA256, in.FileName, res.Sheet, in.Provider, in.Note, in.ChecksConfirmed, in.SubstantiveConfirmed,
		len(dets), res.Summary["leak"], recs[0].started, last, hex.EncodeToString(all.Sum(nil)), p.UserID); err != nil {
		return err
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"detection"}, []string{"id", "enterprise_id", "point_id", "repair_id", "kind", "method", "started_at", "ended_at", "detector_id", "detector_name",
		"instrument_id", "instrument_model", "instrument_serial", "reading", "response_factor", "background", "sv", "leak_threshold", "is_leak", "params_version", "rule_ref", "source_level", "import_id",
		"source_file", "raw", "counts_for_emission", "content_hash", "created_by"}, pgx.CopyFromRows(dets)); err != nil {
		return err
	}
	rows := make([][]any, len(repairs))
	for i, rp := range repairs {
		rows[i] = []any{rp.id, in.EnterpriseID, rp.rec.pt.id, rp.rec.id, rp.rec.ended, rp.first, rp.due, rp.ref, rp.status, rp.delayed, rp.delayWhy, rp.delayStat, rp.repaired, nullable(rp.retest), rp.closed}
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"repair"}, []string{"id", "enterprise_id", "point_id", "detection_id", "found_at", "first_attempt_due", "repair_due", "rule_ref", "status",
		"delayed", "delay_reason", "delay_status", "repaired_at", "retest_id", "closed_at"}, pgx.CopyFromRows(rows)); err != nil {
		return err
	}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"repair_action"}, []string{"id", "repair_id", "at", "method", "substantive", "done_by", "note", "created_by"}, pgx.CopyFromRows(actions)); err != nil {
		return err
	}
	res.Summary["repair_open"] = len(open)
	return s.A.Audit(ctx, tx, p, "import", "detection_import", importID, in.EnterpriseID, map[string]any{"sha256": file.SHA256, "file": in.FileName, "sheet": res.Sheet, "provider": in.Provider,
		"checks_confirmed": in.ChecksConfirmed, "substantive_confirmed": in.SubstantiveConfirmed, "records": len(dets), "repairs": len(repairs), "hash": hex.EncodeToString(all.Sum(nil))})
}

// HistoryImports lists the import batches of an enterprise, latest first.
func (s *Service) HistoryImports(ctx context.Context, p *auth.Principal, ent string) ([]json.RawMessage, error) {
	if !p.Can(auth.PermDetectRead) {
		return nil, app.ErrForbidden
	}
	if err := s.A.CheckEnterprise(ctx, p, ent); err != nil {
		return nil, err
	}
	return jsonRows(ctx, s.A.DB, `SELECT to_jsonb(i) || jsonb_build_object('created_by_name', u.display_name, 'voided_by_name', v.display_name)
		FROM detection_import i JOIN app_user u ON u.id = i.created_by LEFT JOIN app_user v ON v.id = i.voided_by
		WHERE i.enterprise_id = $1 ORDER BY i.created_at DESC`, ent)
}

// VoidHistory voids every record of an import and cancels the repair orders it opened. Once
// someone has worked on one of those orders in the system, or a later leak from elsewhere relies
// on one, the batch can no longer be taken back.
func (s *Service) VoidHistory(ctx context.Context, p *auth.Principal, id, reason string) error {
	if !p.Can(auth.PermDetectVoid) || !p.Can(auth.PermQCReview) {
		return app.ErrForbidden
	}
	if _, err := uuid.Parse(id); err != nil {
		return app.ErrNotFound
	}
	if reason = strings.TrimSpace(reason); reason == "" {
		return app.Fail("reason", "撤销须说明原因")
	}
	var ent string
	if err := s.A.DB.QueryRow(ctx, `SELECT enterprise_id::text FROM detection_import WHERE id = $1`, id).Scan(&ent); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return app.ErrNotFound
		}
		return err
	}
	if err := s.A.CheckEnterprise(ctx, p, ent); err != nil {
		return err
	}
	return s.A.Tx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE detection_import SET voided = true, void_reason = $2, voided_by = $3, voided_at = now() WHERE id = $1 AND NOT voided`, id, reason, p.UserID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return app.Fail("voided", "该批导入已撤销")
		}
		if _, err := tx.Exec(ctx, `SELECT 1 FROM repair WHERE detection_id IN (SELECT id FROM detection WHERE import_id = $1) FOR UPDATE`, id); err != nil {
			return err
		}
		// Actions of the import carry its transaction time; anything else was entered afterwards.
		var worked int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM repair r JOIN detection_import i ON i.id = $1
			WHERE r.detection_id IN (SELECT id FROM detection WHERE import_id = $1) AND (
				EXISTS (SELECT 1 FROM repair_action a WHERE a.repair_id = r.id AND a.created_at <> i.created_at)
				OR EXISTS (SELECT 1 FROM detection d WHERE d.repair_id = r.id AND d.import_id IS DISTINCT FROM $1)
				OR EXISTS (SELECT 1 FROM detection d WHERE d.point_id = r.point_id AND d.import_id IS DISTINCT FROM $1 AND d.is_leak AND NOT d.voided
					AND (r.closed_at IS NULL OR d.started_at >= r.found_at AND d.started_at <= r.closed_at)
					AND NOT EXISTS (SELECT 1 FROM repair o WHERE o.detection_id = d.id AND o.id <> r.id))
				OR r.delay_reviewed_by IS NOT NULL)`, id).Scan(&worked); err != nil {
			return err
		}
		if worked > 0 {
			return app.Fail("worked", fmt.Sprintf("这批记录开出的维修单有 %d 张已在系统内处理过，或已有别的泄漏记录挂在上面，不能整批撤销；个别记录有误请逐条作废", worked))
		}
		if _, err := tx.Exec(ctx, `UPDATE repair SET status = 'cancelled' WHERE detection_id IN (SELECT id FROM detection WHERE import_id = $1)`, id); err != nil {
			return err
		}
		n, err := tx.Exec(ctx, `UPDATE detection SET voided = true, void_reason = $2, voided_by = $3, voided_at = now(), counts_for_emission = false WHERE import_id = $1 AND NOT voided`,
			id, "撤销导入："+reason, p.UserID)
		if err != nil {
			return err
		}
		return s.A.Audit(ctx, tx, p, "void", "detection_import", id, ent, map[string]any{"reason": reason, "records": n.RowsAffected()})
	})
}
