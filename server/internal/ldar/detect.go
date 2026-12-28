package ldar

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/params"
)

// PlanInput creates a detection plan and its tasks.
type PlanInput struct {
	EnterpriseID string   `json:"enterprise_id"`
	Name         string   `json:"name"`
	Year         int      `json:"year"`
	Period       string   `json:"period"`
	StartsOn     string   `json:"starts_on"`
	DueOn        string   `json:"due_on"`
	UnitIDs      []string `json:"unit_ids"`
	Kind         string   `json:"kind"`   // periodic (default) or visual
	Months       []int    `json:"months"` // include points whose frequency is one of these (e.g. [3] for a quarterly round)
	SplitBy      string   `json:"split_by"`
	Assignees    []string `json:"assignees"`
	// IncludeExempt adds the points exempt from detection to a periodic plan, for a voluntary
	// survey: with detection values they are accounted by the correlation method.
	IncludeExempt bool `json:"include_exempt"`
	// SkipExtended leaves out the points that can wait until after the plan: no leak in enough
	// detection cycles, and the longer interval of their standard is not over by DueOn.
	SkipExtended bool `json:"skip_extended"`
}

// PlanResult is what a plan contains, or would contain (PreviewPlan).
type PlanResult struct {
	ID     string `json:"id,omitempty"`
	Tasks  int    `json:"tasks"`
	Points int    `json:"points"`
	Exempt int    `json:"exempt"` // left out as exempt from detection
	// Points that may wait under the longer interval: left out with SkipExtended, else only
	// counted, and that in the preview. CanWaitUntil is the last day for the first of them.
	CanWait      int    `json:"can_wait"`
	CanWaitUntil string `json:"can_wait_until,omitempty"`
	Longer       bool   `json:"longer"` // a standard of the units has a longer interval, and it is used
}

type planPoint struct {
	id, code, comp, med, area, group, exempt string
	acc                                      bool
	since                                    time.Time
}

// planTask is a task of a plan with its points in route order.
type planTask struct {
	unit, area, name string
	points           []planPoint
}

// planTasks picks the points of a plan. It writes nothing. Which points can wait is worked out
// from all their detections, so only when canWait asks for it.
func (s *Service) planTasks(ctx context.Context, q querier, in PlanInput, due time.Time, canWait bool) ([]planTask, PlanResult, error) {
	var out []planTask
	var res PlanResult
	periodic := in.Kind == "periodic"
	basis := s.frequencyBasis(ctx, q, in.EnterpriseID)
	now := s.A.Now()
	allow := false
	var windows idleTimes
	var evid evidence
	if canWait && periodic {
		var err error
		if allow, err = s.frequencyExtension(ctx, q, in.EnterpriseID); err != nil {
			return nil, res, err
		}
		if allow {
			if windows, err = readIdleTimes(ctx, q, in.EnterpriseID, now); err != nil {
				return nil, res, err
			}
			if evid, err = readEvidence(ctx, q, s.A.Loc, in.EnterpriseID, now); err != nil {
				return nil, res, err
			}
		}
	}
	afterPlan := due.AddDate(0, 0, 1)
	var until time.Time // the first time one of the waiting points is due
	for _, unitID := range in.UnitIDs {
		var std, ent, unitName string
		if err := one(ctx, q, `SELECT ldar_std(u.standard, e.local_standards), u.enterprise_id::text, u.code || ' ' || u.name
			FROM unit u JOIN enterprise e ON e.id = u.enterprise_id WHERE u.id = $1`, []any{unitID}, &std, &ent, &unitName); err != nil || ent != in.EnterpriseID {
			return nil, res, app.Fail("unit", "装置不属于该企业")
		}
		rows, err := q.Query(ctx, `SELECT p.id::text, p.code, p.component, p.medium, p.accessible, coalesce(g.area_id::text, ''), p.group_id::text, p.exempt_reason,
				coalesce(p.in_service_from::timestamptz, p.created_at)
			FROM point p JOIN point_group g ON g.id = p.group_id
			WHERE p.unit_id = $1 AND NOT p.removed AND p.controlled ORDER BY p.code`, unitID)
		if err != nil {
			return nil, res, err
		}
		var pts []planPoint
		var longer []string // the points a longer interval is possible for
		rules := map[string]cycleRule{}
		for rows.Next() {
			var x planPoint
			if err := rows.Scan(&x.id, &x.code, &x.comp, &x.med, &x.acc, &x.area, &x.group, &x.exempt, &x.since); err != nil {
				rows.Close()
				return nil, res, err
			}
			if periodic && x.exempt != "" && !in.IncludeExempt {
				if _, err := s.A.Params.Exemption(std, x.exempt, x.comp, x.med); err == nil {
					res.Exempt++
					continue
				}
			}
			if periodic {
				k := x.comp + "|" + x.med
				r, ok := rules[k]
				if !ok {
					r, _, _ = s.ruleOf(std, x.comp, x.med, basis, allow)
					rules[k] = r
				}
				if len(in.Months) > 0 && !containsInt(in.Months, r.months) {
					continue
				}
				if r.longer > 0 && x.acc {
					longer = append(longer, x.id)
				}
			}
			pts = append(pts, x)
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, res, err
		}
		waits := map[string]bool{}
		if len(longer) > 0 {
			res.Longer = true
			history, err := cycleHistory(ctx, q, evid, in.EnterpriseID, longer, now)
			if err != nil {
				return nil, res, err
			}
			for _, x := range pts {
				ev := history[uuid.MustParse(x.id)]
				if len(ev) == 0 {
					continue
				}
				v := followCycles(ev, rules[x.comp+"|"+x.med], now, x.since, x.since, now, windows.of(x.id, x.group, unitID), s.A.Loc)
				if v.extended && !v.due.Before(afterPlan) {
					waits[x.id] = true
					if until.IsZero() || v.due.Before(until) {
						until = v.due
					}
				}
			}
			res.CanWait += len(waits)
		}
		first := len(out)
		for _, x := range pts {
			if in.SkipExtended && waits[x.id] {
				continue
			}
			k := ""
			if in.SplitBy == "area" {
				k = x.area
			}
			i := slices.IndexFunc(out[first:], func(t planTask) bool { return t.area == k })
			if i < 0 {
				name := unitName
				if k != "" {
					var an string
					_ = one(ctx, q, `SELECT name FROM area WHERE id = $1`, []any{k}, &an)
					name += " / " + an
				}
				i = len(out) - first
				out = append(out, planTask{unit: unitID, area: k, name: name})
			}
			out[first+i].points = append(out[first+i].points, x)
			res.Points++
		}
	}
	res.Tasks = len(out)
	if !until.IsZero() {
		res.CanWaitUntil = until.In(s.A.Loc).AddDate(0, 0, -1).Format("2006-01-02")
	}
	return out, res, nil
}

// one reads a single row.
func one(ctx context.Context, q querier, sql string, args []any, dest ...any) error {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	if !rows.Next() {
		if err := rows.Err(); err != nil {
			return err
		}
		return pgx.ErrNoRows
	}
	return rows.Scan(dest...)
}

// checkPlan checks the permission and the dates of a plan and fills in its defaults.
func (s *Service) checkPlan(ctx context.Context, p *auth.Principal, in *PlanInput) (due time.Time, err error) {
	if !p.Can(auth.PermPlanWrite) {
		return due, app.ErrForbidden
	}
	if err := s.A.CheckEnterprise(ctx, p, in.EnterpriseID); err != nil {
		return due, err
	}
	starts, err1 := time.ParseInLocation("2006-01-02", in.StartsOn, s.A.Loc)
	due, err2 := time.ParseInLocation("2006-01-02", in.DueOn, s.A.Loc)
	if err1 != nil || err2 != nil || due.Before(starts) {
		return due, app.Fail("date", "开始和截止日期无效")
	}
	if in.Year == 0 {
		in.Year = starts.Year()
	}
	if in.Kind != "visual" {
		in.Kind = "periodic"
	}
	if strings.TrimSpace(in.Name) == "" {
		in.Name = fmt.Sprintf("%d %s 检测计划", in.Year, in.Period)
	}
	return due, nil
}

// PreviewPlan tells what CreatePlan would put into a plan.
func (s *Service) PreviewPlan(ctx context.Context, p *auth.Principal, in PlanInput) (*PlanResult, error) {
	due, err := s.checkPlan(ctx, p, &in)
	if err != nil {
		return nil, err
	}
	_, res, err := s.planTasks(ctx, s.A.DB, in, due, true)
	if err != nil {
		return nil, err
	}
	return &res, nil
}

// CreatePlan creates a plan with one task per unit (or per area) and freezes the point lists
// in code order (route order).
func (s *Service) CreatePlan(ctx context.Context, p *auth.Principal, in PlanInput) (*PlanResult, error) {
	due, err := s.checkPlan(ctx, p, &in)
	if err != nil {
		return nil, err
	}
	planID := app.NewID()
	var res PlanResult
	err = s.A.Tx(ctx, func(tx pgx.Tx) error {
		tasks, r, err := s.planTasks(ctx, tx, in, due, in.SkipExtended)
		if err != nil {
			return err
		}
		res = r
		res.ID = planID
		// The rule tells later why points are not in the plan.
		how := map[string]any{"months": in.Months, "split_by": in.SplitBy, "kind": in.Kind, "include_exempt": in.IncludeExempt, "skip_extended": in.SkipExtended}
		if in.SkipExtended {
			how["left_out_extended"], how["left_out_until"] = r.CanWait, r.CanWaitUntil
		}
		rule, _ := json.Marshal(how)
		if _, err := tx.Exec(ctx, `INSERT INTO detect_plan(id, enterprise_id, name, year, period, starts_on, due_on, unit_ids, rule, status, created_by)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8::uuid[],$9,'released',$10)`, planID, in.EnterpriseID, in.Name, in.Year, in.Period, in.StartsOn, in.DueOn, in.UnitIDs, string(rule), p.UserID); err != nil {
			return err
		}
		for _, t := range tasks {
			taskID := app.NewID()
			var areaID any
			if t.area != "" {
				areaID = t.area
			}
			if _, err := tx.Exec(ctx, `INSERT INTO detect_task(id, enterprise_id, plan_id, name, kind, unit_id, area_id, assignees, due_on)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8::uuid[],$9)`, taskID, in.EnterpriseID, planID, t.name, in.Kind, t.unit, areaID, nonNil(in.Assignees), in.DueOn); err != nil {
				return err
			}
			batch := &pgx.Batch{}
			for i, x := range t.points {
				batch.Queue(`INSERT INTO task_point(task_id, point_id, seq, code, component, medium, accessible) VALUES ($1,$2,$3,$4,$5,$6,$7)`,
					taskID, x.id, i+1, x.code, x.comp, x.med, x.acc)
			}
			if err := tx.SendBatch(ctx, batch).Close(); err != nil {
				return err
			}
		}
		return s.A.Audit(ctx, tx, p, "create", "detect_plan", planID, in.EnterpriseID, in)
	})
	if err != nil {
		return nil, err
	}
	return &res, nil
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

func containsInt(list []int, v int) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

// DetectionInput is one detection record from the mobile app, an instrument file import or
// manual entry. Values come only from the instrument or a person; never from AI.
type DetectionInput struct {
	ID             string          `json:"id"` // generated by the device; resubmitting the same id is a no-op
	PointID        string          `json:"point_id"`
	TaskID         string          `json:"task_id"`
	RepairID       string          `json:"repair_id"`
	Kind           string          `json:"kind"`
	Method         string          `json:"method"`
	StartedAt      time.Time       `json:"started_at"`
	EndedAt        time.Time       `json:"ended_at"`
	InstrumentID   string          `json:"instrument_id"`
	Reading        *float64        `json:"reading"`
	Background     *float64        `json:"background"`
	ResponseFactor *float64        `json:"response_factor"`
	Dilution       float64         `json:"dilution"`
	Flameout       bool            `json:"flameout"`
	VisualLeak     *bool           `json:"visual_leak"`
	SourceLevel    string          `json:"source_level"`
	SourceFile     string          `json:"source_file"`
	Raw            json.RawMessage `json:"raw"`
	Lat            *float64        `json:"lat"`
	Lon            *float64        `json:"lon"`
	PhotoSHA256    string          `json:"photo_sha256"`
	DeviceID       string          `json:"device_id"`
	DeviceSig      string          `json:"device_sig"`
	DeviceTime     *time.Time      `json:"device_time"`
	Note           string          `json:"note"`

	verified bool  // signature checked against the registered device key (DecodeDetections)
	preErr   error // set by DecodeDetections when the item is rejected before processing
}

// DetectionResult reports the outcome of one submission.
type DetectionResult struct {
	ID        string   `json:"id"`
	Status    string   `json:"status"`         // created, duplicate, rejected
	Code      string   `json:"code,omitempty"` // rejection code, e.g. device_unknown, bad_signature
	Error     string   `json:"error,omitempty"`
	SV        *float64 `json:"sv,omitempty"`
	IsLeak    bool     `json:"is_leak"`
	Threshold *float64 `json:"threshold,omitempty"`
	RuleRef   string   `json:"rule_ref,omitempty"`
	RepairID  string   `json:"repair_id,omitempty"`
	Warnings  []string `json:"warnings,omitempty"`
}

// SubmitDetections stores a batch; each record is processed in its own transaction so one bad
// record does not block the others (offline uploads).
func (s *Service) SubmitDetections(ctx context.Context, p *auth.Principal, items []DetectionInput) []DetectionResult {
	out := make([]DetectionResult, 0, len(items))
	for _, it := range items {
		r, err := (*DetectionResult)(nil), it.preErr
		if err == nil {
			r, err = s.submitOne(ctx, p, it)
		}
		if err != nil {
			var ue *app.UserError
			code, msg := "internal", "服务器内部错误"
			switch {
			case errors.As(err, &ue):
				code, msg = ue.Code, ue.Msg
			case errors.Is(err, app.ErrNotFound):
				code, msg = "not_found", "密封点不存在或没有权限"
			case errors.Is(err, app.ErrForbidden):
				code, msg = "forbidden", "没有权限"
			default:
				s.A.Log.Error("detection rejected", "id", it.ID, "err", err)
			}
			out = append(out, DetectionResult{ID: it.ID, Status: "rejected", Code: code, Error: msg})
			continue
		}
		out = append(out, *r)
	}
	return out
}

func (s *Service) submitOne(ctx context.Context, p *auth.Principal, in DetectionInput) (*DetectionResult, error) {
	if !p.Can(auth.PermDetectWrite) {
		return nil, app.ErrForbidden
	}
	if _, err := uuid.Parse(in.ID); err != nil {
		return nil, app.Fail("id", "记录 ID 无效（应由终端生成 UUID）")
	}
	ent, err := s.A.EnterpriseOf(ctx, s.A.DB, p, "point", in.PointID)
	if err != nil {
		return nil, err
	}
	// Idempotency.
	var existingPoint string
	if err := s.A.DB.QueryRow(ctx, `SELECT point_id::text FROM detection WHERE id = $1`, in.ID).Scan(&existingPoint); err == nil {
		if existingPoint != in.PointID {
			return nil, app.Fail("id", "记录 ID 已被其他密封点使用")
		}
		r := &DetectionResult{ID: in.ID, Status: "duplicate"}
		_ = s.A.DB.QueryRow(ctx, `SELECT sv, is_leak, coalesce((SELECT id::text FROM repair WHERE detection_id = $1), '') FROM detection WHERE id = $1`, in.ID).Scan(&r.SV, &r.IsLeak, &r.RepairID)
		return r, nil
	}
	switch in.Kind {
	case "periodic", "initial", "nonroutine", "retest", "visual":
	default:
		return nil, app.Fail("kind", "检测类型无效")
	}
	if in.Method == "" {
		in.Method = "instrument"
		if in.Kind == "visual" {
			in.Method = "visual"
		}
	}
	if in.StartedAt.IsZero() || in.EndedAt.IsZero() || in.EndedAt.Before(in.StartedAt) {
		return nil, app.Fail("time", "检测起止时间无效")
	}
	now := s.A.Now()
	if in.StartedAt.After(now.Add(10 * time.Minute)) {
		return nil, app.Fail("time", "检测时间晚于服务器时间")
	}
	switch in.SourceLevel {
	case "direct", "file", "manual":
	default:
		in.SourceLevel = "manual"
	}
	for _, sha := range []string{in.PhotoSHA256, in.SourceFile} {
		if sha != "" && !s.A.Files.Readable(ctx, sha, p.OrgID) {
			return nil, app.Fail("file", "附件不存在，请先上传")
		}
	}
	var std, unitID, comp, medium, special string
	var keyRegion, accessible, lowHAP bool
	err = s.A.DB.QueryRow(ctx, `SELECT ldar_std(u.standard, e.local_standards), u.id::text, p.component, p.medium, e.key_region, p.accessible, p.special, coalesce(m.low_hap, false)
		FROM point p JOIN unit u ON u.id = p.unit_id JOIN enterprise e ON e.id = p.enterprise_id LEFT JOIN material m ON m.id = p.material_id WHERE p.id = $1`, in.PointID).
		Scan(&std, &unitID, &comp, &medium, &keyRegion, &accessible, &special, &lowHAP)
	if err != nil {
		return nil, err
	}
	res := &DetectionResult{ID: in.ID, Status: "created"}
	var sv, threshold *float64
	isLeak := false
	ruleRef := ""
	var rawSteps any
	if in.Method == "instrument" {
		if in.Reading == nil {
			return nil, app.Fail("reading", "仪器检测须有仪器示值")
		}
		bg := 0.0
		if in.Background != nil {
			bg = *in.Background
		} else {
			res.Warnings = append(res.Warnings, "未记录环境本底值，按 0 计")
		}
		if in.ResponseFactor == nil && in.InstrumentID != "" {
			// 响应因子按仪器型号和密封点物料取库内值（HJ 1230 6.1.5）。
			var rf float64
			if err := s.A.DB.QueryRow(ctx, `SELECT rf.factor FROM response_factor rf
				JOIN instrument i ON i.model = rf.model JOIN point pt ON pt.id = $2 JOIN material m ON m.id = pt.material_id
				WHERE i.id = $1 AND rf.material_name = m.name`, in.InstrumentID, in.PointID).Scan(&rf); err == nil {
				in.ResponseFactor = &rf
			}
		}
		r := params.ComputeSV(params.SVInput{Reading: *in.Reading, Background: bg, ResponseFactor: in.ResponseFactor, Dilution: in.Dilution})
		sv = &r.SV
		res.Warnings = append(res.Warnings, r.Warnings...)
		rawSteps = r.Steps
		th, err := s.A.Params.LeakFor(std, keyRegion, medium, comp, params.PointFlags(special, lowHAP)...)
		if err != nil {
			return nil, app.Fail("params", "未找到适用的泄漏认定浓度："+err.Error())
		}
		th = s.applyOverride(ctx, ent, std, medium, th)
		threshold = &th.Value
		isLeak = th.IsLeak(r.SV)
		ruleRef = th.Ref.String()
		if in.Flameout {
			res.Warnings = append(res.Warnings, "仪器熄火读数：应稀释后重测（HJ 1230 6.1.6）")
		}
	}
	if in.VisualLeak != nil && *in.VisualLeak {
		isLeak = true
		if ruleRef == "" {
			ruleRef = "可见泄漏（GB 37822 8.2 a)；HJ 1230 6.2.2）"
		}
	}
	// Daily instrument check (HJ 1230 8.3.1).
	var instModel, instSerial string
	if in.InstrumentID != "" {
		var org string
		if err := s.A.DB.QueryRow(ctx, `SELECT model, serial, org_id::text FROM instrument WHERE id = $1`, in.InstrumentID).Scan(&instModel, &instSerial, &org); err != nil || org != p.OrgID {
			return nil, app.Fail("instrument", "仪器不存在")
		}
		day := in.StartedAt.In(s.A.Loc)
		d0 := time.Date(day.Year(), day.Month(), day.Day(), 0, 0, 0, 0, s.A.Loc)
		var ok bool
		_ = s.A.DB.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM instrument_check WHERE instrument_id = $1 AND kind IN ('prep', 'zero_span') AND passed AND NOT voided AND checked_at >= $2 AND checked_at < $3 AND checked_at <= $4)`,
			in.InstrumentID, d0, d0.AddDate(0, 0, 1), in.StartedAt).Scan(&ok)
		if !ok {
			res.Warnings = append(res.Warnings, "当日检测前没有合格的仪器零点与示值检查记录（HJ 1230 8.3.1）")
		}
	} else if in.Method == "instrument" {
		return nil, app.Fail("instrument", "仪器检测须选择检测仪器")
	}
	if in.TaskID != "" {
		var taskEnt string
		if err := s.A.DB.QueryRow(ctx, `SELECT enterprise_id::text FROM detect_task WHERE id = $1`, in.TaskID).Scan(&taskEnt); err != nil || taskEnt != ent {
			return nil, app.Fail("task", "检测任务不存在")
		}
	}
	// Re-test of a repair.
	if in.Kind == "retest" {
		if in.RepairID == "" {
			return nil, app.Fail("repair", "复测须关联维修任务")
		}
		var rp string
		if err := s.A.DB.QueryRow(ctx, `SELECT point_id::text FROM repair WHERE id = $1`, in.RepairID).Scan(&rp); err != nil || rp != in.PointID {
			return nil, app.Fail("repair", "维修任务与密封点不符")
		}
	}
	counts := false
	switch {
	case in.Method != "instrument":
	case in.Kind == "periodic":
		counts = true
	case in.Kind == "retest" && !isLeak:
		// Counts only after a substantive repair (修改单 10.1).
		_ = s.A.DB.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM repair_action WHERE repair_id = $1 AND substantive)`, in.RepairID).Scan(&counts)
	}
	var skew *int64
	if in.DeviceTime != nil {
		v := now.Sub(*in.DeviceTime).Milliseconds()
		skew = &v
		if math.Abs(float64(v)) > 5*60*1000 {
			res.Warnings = append(res.Warnings, "终端时钟与服务器相差超过 5 分钟")
		}
	}
	// raw is the instrument's reading series [{"t","v"}] from the app, or an object of extra
	// fields from other clients; the series is kept as raw.series.
	raw := map[string]any{}
	if len(in.Raw) > 0 {
		var series []any
		if json.Unmarshal(in.Raw, &series) == nil {
			raw["series"] = series
		} else {
			_ = json.Unmarshal(in.Raw, &raw)
		}
	}
	if rawSteps != nil {
		raw["sv_steps"] = rawSteps
	}
	if len(res.Warnings) > 0 {
		raw["warnings"] = res.Warnings
	}
	rawB, _ := json.Marshal(raw)
	h := sha256.New()
	fmt.Fprintf(h, "%s|%s|%s|%s|%s|%s|%v|%v|%v|%v|%s", in.ID, in.PointID, in.Kind, in.StartedAt.UTC().Format(time.RFC3339Nano), in.EndedAt.UTC().Format(time.RFC3339Nano),
		p.UserID, deref(in.Reading), deref(in.Background), deref(in.ResponseFactor), deref(sv), in.SourceLevel)
	contentHash := hex.EncodeToString(h.Sum(nil))

	err = s.A.Tx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `INSERT INTO detection(id, enterprise_id, point_id, task_id, repair_id, kind, method, started_at, ended_at, detector_id, detector_name,
				instrument_id, instrument_model, instrument_serial, reading, response_factor, background, sv, leak_threshold, is_leak, visual_leak, flameout,
				params_version, rule_ref, source_level, source_file, raw, lat, lon, photo_sha256, device_id, device_sig, device_clock_skew_ms, counts_for_emission, note, content_hash, created_by, device_verified)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28,$29,$30,$31,$32,$33,$34,$35,$36,$37,$38)
			ON CONFLICT (id) DO NOTHING`,
			in.ID, ent, in.PointID, nullable(in.TaskID), nullable(in.RepairID), in.Kind, in.Method, in.StartedAt, in.EndedAt, p.UserID, p.Name,
			nullable(in.InstrumentID), instModel, instSerial, in.Reading, in.ResponseFactor, in.Background, sv, threshold, isLeak, in.VisualLeak, in.Flameout,
			s.A.Params.Version, ruleRef, in.SourceLevel, in.SourceFile, string(rawB), in.Lat, in.Lon, in.PhotoSHA256, in.DeviceID, in.DeviceSig, skew, counts, in.Note, contentHash, p.UserID, in.verified)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			res.Status = "duplicate"
			return nil
		}
		if in.TaskID != "" {
			if _, err := tx.Exec(ctx, `UPDATE task_point SET done = true WHERE task_id = $1 AND point_id = $2`, in.TaskID, in.PointID); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `UPDATE detect_task SET status = CASE WHEN NOT EXISTS (SELECT 1 FROM task_point WHERE task_id = $1 AND NOT done) THEN 'done' ELSE 'in_progress' END
				WHERE id = $1 AND status IN ('open', 'in_progress')`, in.TaskID); err != nil {
				return err
			}
		}
		if in.Kind == "retest" {
			if err := s.applyRetest(ctx, tx, p, ent, in.RepairID, in.ID, in.EndedAt, isLeak); err != nil {
				return err
			}
		} else if isLeak {
			svv := 0.0
			if sv != nil {
				svv = *sv
			}
			rid, err := s.openRepair(ctx, tx, p, ent, std, in.PointID, in.ID, in.EndedAt, svv, in.VisualLeak != nil && *in.VisualLeak)
			if err != nil {
				return err
			}
			res.RepairID = rid
		}
		return s.A.Audit(ctx, tx, p, "detect", "detection", in.ID, ent, map[string]any{"point": in.PointID, "kind": in.Kind, "sv": sv, "leak": isLeak, "hash": contentHash})
	})
	if err != nil {
		return nil, err
	}
	res.SV, res.IsLeak, res.Threshold, res.RuleRef = sv, isLeak, threshold, ruleRef
	return res, nil
}

func deref(v *float64) any {
	if v == nil {
		return nil
	}
	return *v
}

// applyOverride applies a stricter enterprise-specific leak definition (provincial pack or
// permit). Only stricter values are taken.
func (s *Service) applyOverride(ctx context.Context, ent, std, medium string, th params.LeakThreshold) params.LeakThreshold {
	rows, err := s.A.DB.Query(ctx, `SELECT value, source FROM param_override WHERE (enterprise_id = $1 OR enterprise_id IS NULL) AND key = 'leak.' || $2`, ent, params.MediumClass(medium))
	if err != nil {
		return th
	}
	defer rows.Close()
	for rows.Next() {
		var v json.RawMessage
		var src string
		if rows.Scan(&v, &src) != nil {
			continue
		}
		var o struct {
			Value      float64 `json:"value"`
			Comparator string  `json:"comparator"`
			Standards  []string
		}
		if json.Unmarshal(v, &o) != nil || o.Value <= 0 {
			continue
		}
		if o.Value < th.Value || (o.Value == th.Value && o.Comparator == "ge" && th.Comparator == "gt") {
			th = params.LeakThreshold{Value: o.Value, Comparator: o.Comparator, Ref: params.Ref{Code: src, Clause: "", Note: "地方或许可要求，较严"}}
			if th.Comparator == "" {
				th.Comparator = "gt"
			}
		}
	}
	return th
}

// VoidDetection voids a record with a reason; the record stays in the ledger.
func (s *Service) VoidDetection(ctx context.Context, p *auth.Principal, id, reason, replacedBy string) error {
	if !p.Can(auth.PermDetectVoid) {
		return app.ErrForbidden
	}
	if strings.TrimSpace(reason) == "" {
		return app.Fail("reason", "作废须说明原因")
	}
	ent, err := s.A.EnterpriseOf(ctx, s.A.DB, p, "detection", id)
	if err != nil {
		return err
	}
	return s.A.Tx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE detection SET voided = true, void_reason = $2, voided_by = $3, voided_at = now(), replaced_by = $4, counts_for_emission = false WHERE id = $1 AND NOT voided`,
			id, reason, p.UserID, nullable(replacedBy))
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return app.Fail("voided", "记录已作废")
		}
		return s.A.Audit(ctx, tx, p, "void", "detection", id, ent, map[string]any{"reason": reason, "replaced_by": replacedBy})
	})
}

// TaskPoints returns the frozen point list of a task with the latest detection of each point.
func (s *Service) TaskPoints(ctx context.Context, p *auth.Principal, taskID string) ([]json.RawMessage, error) {
	if !p.Can(auth.PermDetectRead) {
		return nil, app.ErrForbidden
	}
	if _, err := s.A.EnterpriseOf(ctx, s.A.DB, p, "detect_task", taskID); err != nil {
		return nil, err
	}
	return jsonRows(ctx, s.A.DB, `SELECT to_jsonb(tp) || jsonb_build_object(
			'group_code', g.code, 'group_id', g.id, 'tag_no', g.tag_no, 'size_mm', pt.size_mm, 'material', m.name,
			'photo_id', pt.photo_id, 'x', pt.x, 'y', pt.y,
			'last', (SELECT jsonb_build_object('id', d.id, 'sv', d.sv, 'is_leak', d.is_leak, 'started_at', d.started_at, 'detector', d.detector_name)
				FROM detection d WHERE d.point_id = tp.point_id AND d.task_id = tp.task_id AND NOT d.voided ORDER BY d.started_at DESC LIMIT 1))
		FROM task_point tp JOIN point pt ON pt.id = tp.point_id JOIN point_group g ON g.id = pt.group_id LEFT JOIN material m ON m.id = pt.material_id
		WHERE tp.task_id = $1 ORDER BY tp.seq`, taskID)
}
