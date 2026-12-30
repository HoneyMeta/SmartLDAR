package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"io"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/ldar"
	"github.com/HoneyMeta/SmartLDAR/server/internal/meta"
)

// The demo enterprise and everyone in it are invented. Readings come from a seeded
// pseudo-random generator, not from any instrument or model, and every record says so.
const (
	demoEnterprise = "示例炼化有限公司（演示）"
	demoNote       = "演示数据"
)

// demoOut takes the progress messages of seedDemo.
var demoOut io.Writer = os.Stdout

type demoSeeder struct {
	ctx   context.Context
	a     *app.App
	st    *meta.Store
	L     *ldar.Service
	rng   *rand.Rand
	again *rand.Rand      // leaks at points repaired before: a sequence of its own, so the rest of the data stays as it was
	fixed map[string]bool // points with a repaired leak
	admin *auth.Principal
	users map[string]*auth.Principal
	ent   string
	inst  string
	gases map[string]string
	units []demoUnit
	photo string // directory with photos (and optional <name>.json annotations)
	stats map[string]int
}

type demoUnit struct {
	id, code, name, standard string
	groups                   []string
}

// seedDemo loads the fictional demo enterprise through the same services the API uses.
func seedDemo(ctx context.Context, a *app.App) error {
	var userID string
	err := a.DB.QueryRow(ctx, `SELECT id::text FROM app_user WHERE 'admin' = ANY(roles) AND active ORDER BY created_at LIMIT 1`).Scan(&userID)
	if errors.Is(err, pgx.ErrNoRows) {
		return errors.New("no administrator yet: run `smartldar admin create` first")
	}
	if err != nil {
		return err
	}
	admin, err := auth.LoadPrincipal(ctx, a.DB, userID)
	if err != nil || admin == nil {
		return fmt.Errorf("load administrator: %v", err)
	}
	var exists bool
	_ = a.DB.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM enterprise WHERE org_id = $1 AND name = $2)`, admin.OrgID, demoEnterprise).Scan(&exists)
	if exists {
		fmt.Fprintln(demoOut, "demo data already present")
		return nil
	}
	d := &demoSeeder{ctx: ctx, a: a, st: &meta.Store{DB: a.DB}, L: &ldar.Service{A: a}, rng: rand.New(rand.NewSource(20260101)), again: rand.New(rand.NewSource(20260102)), fixed: map[string]bool{},
		admin: admin, users: map[string]*auth.Principal{}, gases: map[string]string{}, photo: os.Getenv("SMARTLDAR_DEMO_PHOTOS"), stats: map[string]int{}}
	steps := []struct {
		name string
		f    func() error
	}{
		{"master data", d.master},
		{"users", d.makeUsers},
		{"ledger", d.ledger},
		{"detection rounds", d.rounds},
		{"emission run", d.emission},
	}
	for _, s := range steps {
		if err := s.f(); err != nil {
			return fmt.Errorf("%s: %w", s.name, err)
		}
		fmt.Fprintln(demoOut, "demo:", s.name, "done")
	}
	keys := make([]string, 0, len(d.stats))
	for k := range d.stats {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		fmt.Fprintf(demoOut, "  %-22s %d\n", k, d.stats[k])
	}
	return nil
}

func (d *demoSeeder) create(entity string, vals map[string]any) (string, error) {
	e, ok := meta.Get(entity)
	if !ok {
		return "", fmt.Errorf("unknown entity %s", entity)
	}
	raw, err := d.st.Create(d.ctx, e, d.admin, vals)
	if err != nil {
		var ve *meta.ValidationError
		if errors.As(err, &ve) {
			return "", fmt.Errorf("%s.%s: %s", entity, ve.Field, ve.Msg)
		}
		return "", fmt.Errorf("%s: %w", entity, err)
	}
	var r struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(raw, &r)
	return r.ID, nil
}

func (d *demoSeeder) master() error {
	var err error
	d.ent, err = d.create("enterprise", map[string]any{"name": demoEnterprise, "industry": "refining", "province": "示例省", "city": "示例市",
		"address": "示例工业园区 1 号（虚构）", "key_region": false, "performance_grade": "B", "tax_rate": 12.0, "contact": "示例联系人", "portal_enabled": true})
	if err != nil {
		return err
	}
	// The administrator's principal must see the new enterprise.
	site, err := d.create("site", map[string]any{"enterprise_id": d.ent, "name": "一厂区", "address": "示例工业园区"})
	if err != nil {
		return err
	}
	unitSpecs := []struct{ code, name, utype, acc, std string }{
		{"101001", "常减压蒸馏装置", "petrochemical", "refining", "GB31570"},
		{"102001", "溶剂回收装置", "other", "other", "GB37822"},
	}
	for _, u := range unitSpecs {
		id, err := d.create("unit", map[string]any{"enterprise_id": d.ent, "site_id": site, "code": u.code, "name": u.name, "unit_type": u.utype,
			"accounting_industry": u.acc, "standard": u.std, "commissioned_on": "2008-06-01", "status": "running"})
		if err != nil {
			return err
		}
		d.units = append(d.units, demoUnit{id: id, code: u.code, name: u.name, standard: u.std})
	}
	d.inst, err = d.create("instrument", map[string]any{"model": "EXPEC 3100", "serial": "DEMO-0001", "detector_type": "FID", "manufacturer": "（演示）",
		"driver": "expec3100", "calibrated_on": fmt.Sprintf("%d-01-05", d.year()), "calibration_due": fmt.Sprintf("%d-01-04", d.year()+1), "certificate": "DEMO-CERT-001", "status": "in_service"})
	if err != nil {
		return err
	}
	for _, g := range []struct {
		name string
		c    float64
	}{{"零气", 0}, {"甲烷/空气 500", 500}, {"甲烷/空气 2000", 2000}, {"甲烷/空气 10000", 10000}} {
		id, err := d.create("calibration_gas", map[string]any{"name": g.name, "concentration": g.c, "lot_no": "DEMO", "cert_no": "DEMO-GAS", "expires_on": fmt.Sprintf("%d-12-31", d.year()+1)})
		if err != nil {
			return err
		}
		d.gases[g.name] = id
	}
	return nil
}

func (d *demoSeeder) year() int {
	now := d.a.Now().In(d.a.Loc)
	if now.Month() < 3 {
		return now.Year() - 1
	}
	return now.Year()
}

func (d *demoSeeder) makeUsers() error {
	pw := os.Getenv("SMARTLDAR_ADMIN_PASSWORD")
	if pw == "" {
		pw = uuid.NewString()
	}
	hash, err := auth.HashPassword(pw)
	if err != nil {
		return err
	}
	for _, u := range []struct {
		user, name string
		roles      []string
		ents       []string
	}{
		{"demo-archivist", "建档员一（演示）", []string{"archivist"}, nil},
		{"demo-detector", "检测员一（演示）", []string{"detector"}, nil},
		{"demo-qc", "质控员一（演示）", []string{"qc"}, nil},
		{"demo-repair", "维修员一（演示）", []string{"repairer"}, []string{d.ent}},
		{"demo-manager", "项目经理一（演示）", []string{"manager"}, nil},
		{"demo-client", "企业用户一（演示）", []string{"client"}, []string{d.ent}},
	} {
		id := app.NewID()
		if u.ents == nil {
			u.ents = []string{}
		}
		if _, err := d.a.DB.Exec(d.ctx, `INSERT INTO app_user(id, org_id, username, display_name, password_hash, roles, enterprise_ids, cert_no)
			VALUES ($1,$2,$3,$4,$5,$6,$7::uuid[],$8) ON CONFLICT (username) DO NOTHING`, id, d.admin.OrgID, u.user, u.name, hash, u.roles, u.ents, "DEMO"); err != nil {
			return err
		}
		var uid string
		if err := d.a.DB.QueryRow(d.ctx, `SELECT id::text FROM app_user WHERE username = $1`, u.user).Scan(&uid); err != nil {
			return err
		}
		p, err := auth.LoadPrincipal(d.ctx, d.a.DB, uid)
		if err != nil || p == nil {
			return fmt.Errorf("load %s: %v", u.user, err)
		}
		d.users[u.roles[0]] = p
	}
	return nil
}

type demoMaterial struct {
	id, name, state string
}

func (d *demoSeeder) ledger() error {
	mats := map[string][]demoMaterial{}
	matSpecs := map[string][]struct {
		name, state string
		ch4         float64
		comp        map[string]any
	}{
		"101001": {{"原油", "light_liquid", 0, nil}, {"石脑油", "light_liquid", 0, map[string]any{"benzene": 0.02, "toluene": 0.05, "xylene": 0.04}},
			{"常顶瓦斯", "gas", 0.32, nil}, {"减压渣油", "heavy_liquid", 0, nil}},
		"102001": {{"回收溶剂（甲苯）", "light_liquid", 0, map[string]any{"toluene": 0.95}}, {"不凝气", "gas", 0.05, map[string]any{"toluene": 0.2}}},
	}
	for _, u := range d.units {
		for _, m := range matSpecs[u.code] {
			vals := map[string]any{"enterprise_id": d.ent, "name": m.name, "state": m.state, "wf_toc": 1.0, "wf_ch4": m.ch4,
				"voc_content": 0.9, "source": "演示数据（虚构）", "controlled": true}
			if m.comp != nil {
				vals["composition"] = m.comp
			}
			id, err := d.create("material", vals)
			if err != nil {
				return err
			}
			mats[u.code] = append(mats[u.code], demoMaterial{id, m.name, m.state})
		}
	}
	// Response factors of the demo instrument for the demo materials: invented values (one above 3,
	// so the correction path of HJ 1230 6.1.4 shows up), labelled as such. Kept if they already exist.
	for name, f := range map[string]float64{"原油": 1.4, "石脑油": 1.1, "常顶瓦斯": 0.9, "减压渣油": 2.6, "回收溶剂（甲苯）": 3.4, "不凝气": 1.0} {
		if _, err := d.a.DB.Exec(d.ctx, `INSERT INTO response_factor(id, model, material_name, factor, source) VALUES ($1, 'EXPEC 3100', $2, $3, '演示数据（虚构），不得用于实际检测')
			ON CONFLICT (model, material_name) DO NOTHING`, app.NewID(), name, f); err != nil {
			return err
		}
	}
	type areaSpec struct {
		code, name string
		floors     []string
		groups     int
		pumps      bool
	}
	areas := map[string][]areaSpec{
		"101001": {{"01", "塔区", []string{"地面", "一层平台"}, 8, false}, {"02", "泵区", []string{"地面"}, 6, true}},
		"102001": {{"01", "回收区", []string{"地面"}, 6, true}},
	}
	photos := d.photoFiles()
	photoIdx := 0
	for ui := range d.units {
		u := &d.units[ui]
		for _, a := range areas[u.code] {
			areaID, err := d.create("area", map[string]any{"enterprise_id": d.ent, "unit_id": u.id, "code": a.code, "name": a.name})
			if err != nil {
				return err
			}
			var floors []string
			for fi, fname := range a.floors {
				fid, err := d.create("floor", map[string]any{"enterprise_id": d.ent, "unit_id": u.id, "area_id": areaID, "code": fmt.Sprintf("%02d", fi+1), "name": fname})
				if err != nil {
					return err
				}
				floors = append(floors, fid)
			}
			for g := 0; g < a.groups; g++ {
				mat := mats[u.code][d.rng.Intn(len(mats[u.code]))]
				tag := fmt.Sprintf("%s-%s-%03d", u.code[:3], a.code, g+1)
				gid, _, err := d.L.CreateGroup(d.ctx, d.admin, ldar.GroupInput{EnterpriseID: d.ent, UnitID: u.id, AreaID: areaID, FloorID: floors[g%len(floors)],
					TagNo: tag, LocateEquipment: fmt.Sprintf("%s%d", map[bool]string{true: "P-", false: "E-"}[a.pumps], 101+g), Direction: []string{"东", "南", "西", "北"}[g%4],
					ProcessDesc: mat.name + "管线", MaterialID: mat.id})
				if err != nil {
					return err
				}
				u.groups = append(u.groups, gid)
				var pts []ldar.PointSpec
				var img []byte
				if photoIdx < len(photos) {
					img, pts, err = d.loadPhoto(photos[photoIdx], mat)
					photoIdx++
					if err != nil {
						return err
					}
				}
				if img == nil {
					img, pts = d.drawGroup(mat, a.pumps && g%2 == 0)
				}
				info, err := d.a.Files.PutBytes(d.ctx, fmt.Sprintf("demo-%s.jpg", tag), img, d.admin.UserID, d.admin.OrgID)
				if err != nil {
					return err
				}
				phID, _, _, err := d.L.AddPhoto(d.ctx, d.admin, gid, "", info.SHA256, "overview", nil, "demo", "照片中全部管线受控（演示）")
				if err != nil {
					return err
				}
				if u.code == "101001" && a.code == "01" && g%3 == 1 && len(pts) > 2 {
					// Points on a pipe rack without a platform: inaccessible (HJ 1230 5.7), average method.
					no := false
					pts[len(pts)-1].Accessible = &no
					pts[len(pts)-1].Reason = "位于距地面 8 m 的管廊上方，无固定平台（演示）"
				}
				res, err := d.L.SavePoints(d.ctx, d.admin, gid, ldar.SaveMarking{PhotoID: phID, Points: pts})
				if err != nil {
					return err
				}
				d.stats["groups"]++
				d.stats["points"] += len(res.Created)
			}
		}
	}
	return nil
}

// photoFiles lists demo photos supplied with SMARTLDAR_DEMO_PHOTOS (e.g. generated pictures).
func (d *demoSeeder) photoFiles() []string {
	if d.photo == "" {
		return nil
	}
	var out []string
	for _, pat := range []string{"*.jpg", "*.jpeg", "*.png"} {
		m, _ := filepath.Glob(filepath.Join(d.photo, pat))
		out = append(out, m...)
	}
	sort.Strings(out)
	return out
}

// loadPhoto reads a supplied photo and its annotation file (<name>.json: [{"component","x","y"}]).
// Without annotations it returns no image so the synthetic drawing is used instead.
func (d *demoSeeder) loadPhoto(path string, mat demoMaterial) ([]byte, []ldar.PointSpec, error) {
	ann, err := os.ReadFile(strings.TrimSuffix(path, filepath.Ext(path)) + ".json")
	if err != nil {
		return nil, nil, nil
	}
	type mark struct {
		Component string  `json:"component"`
		X         float64 `json:"x"`
		Y         float64 `json:"y"`
	}
	var marks []mark
	if err := json.Unmarshal(ann, &marks); err != nil {
		// The evaluation format (eval/README.md): {"points": [...], ...}.
		var obj struct {
			Points []mark `json:"points"`
		}
		if err2 := json.Unmarshal(ann, &obj); err2 != nil {
			return nil, nil, fmt.Errorf("%s: %w", path, err)
		}
		marks = obj.Points
	}
	img, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	var pts []ldar.PointSpec
	for _, m := range marks {
		x, y := m.X, m.Y
		pts = append(pts, ldar.PointSpec{Component: m.Component, Medium: mat.state, MaterialID: mat.id, X: &x, Y: &y, Origin: "manual"})
	}
	return img, pts, nil
}

// drawGroup draws a simple pipe diagram standing in for a site photo and returns the points on it.
func (d *demoSeeder) drawGroup(mat demoMaterial, pump bool) ([]byte, []ldar.PointSpec) {
	const W, H = 1600, 1200
	img := image.NewRGBA(image.Rect(0, 0, W, H))
	bg := color.RGBA{0xE9, 0xEC, 0xEF, 0xFF}
	for y := 0; y < H; y++ {
		for x := 0; x < W; x++ {
			n := uint8(d.rng.Intn(6))
			img.SetRGBA(x, y, color.RGBA{bg.R - n, bg.G - n, bg.B - n, 0xFF})
		}
	}
	pipe := color.RGBA{0x6B, 0x75, 0x80, 0xFF}
	dark := color.RGBA{0x34, 0x3A, 0x40, 0xFF}
	rect := func(x0, y0, x1, y1 int, c color.RGBA) {
		for y := y0; y < y1; y++ {
			for x := x0; x < x1; x++ {
				if x >= 0 && y >= 0 && x < W && y < H {
					img.SetRGBA(x, y, c)
				}
			}
		}
	}
	rows := []int{300, 600, 900}
	cols := []int{480, 1120}
	for _, y := range rows {
		rect(80, y-22, W-80, y+22, pipe)
	}
	for _, x := range cols {
		rect(x-18, 300, x+18, 900, pipe)
	}
	var pts []ldar.PointSpec
	add := func(comp string, x, y int) {
		fx, fy := float64(x)/W, float64(y)/H
		medium := mat.state
		if comp == "relief" {
			medium = "gas"
		}
		pts = append(pts, ldar.PointSpec{Component: comp, Medium: medium, MaterialID: mat.id, X: &fx, Y: &fy, Origin: "manual"})
	}
	if pump {
		rect(1250, 980, 1480, 1120, dark)
		rect(1300, 940, 1340, 985, pipe)
		if mat.state == "gas" {
			add("compressor", 1365, 1050)
		} else {
			add("pump", 1365, 1050)
		}
	}
	n := 8 + d.rng.Intn(9)
	used := map[int]bool{}
	for i := 0; i < n; i++ {
		row := rows[d.rng.Intn(len(rows))]
		x := 140 + d.rng.Intn(W-280)
		slot := row*10 + x/70
		if used[slot] {
			continue
		}
		used[slot] = true
		r := d.rng.Float64()
		switch {
		case r < 0.42: // valve: bow tie and hand wheel
			for k := 0; k < 34; k++ {
				rect(x-34+k, row-34+k, x-33+k, row+34-k, dark)
				rect(x+33-k, row-34+k, x+34-k, row+34-k, dark)
			}
			rect(x-3, row-70, x+3, row-34, dark)
			rect(x-28, row-76, x+28, row-68, dark)
			add("valve", x, row)
		case r < 0.80: // flange: two thick plates
			rect(x-12, row-40, x-3, row+40, dark)
			rect(x+3, row-40, x+12, row+40, dark)
			add("flange", x, row)
		case r < 0.92: // threaded connector
			rect(x-14, row-28, x+14, row+28, color.RGBA{0x49, 0x50, 0x57, 0xFF})
			add("connector", x, row)
		case r < 0.97: // open-ended line with a cap
			rect(x-6, row-110, x+6, row-22, pipe)
			rect(x-14, row-122, x+14, row-110, dark)
			add("open_ended", x, row-116)
		default:
			rect(x-10, row-120, x+10, row-22, pipe)
			rect(x-26, row-170, x+26, row-120, color.RGBA{0xC9, 0x2A, 0x2A, 0xFF})
			add("relief", x, row-145)
		}
	}
	var buf bytes.Buffer
	_ = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 85})
	return buf.Bytes(), pts
}

// --------------------------------------------------------------------------- detection rounds

type demoRound struct {
	period string
	month  time.Month
	months []int
}

func (d *demoSeeder) rounds() error {
	y := d.year()
	now := d.a.Now().In(d.a.Loc)
	all := []demoRound{
		{"Q1", time.February, []int{3, 6, 12}},
		{"Q2", time.May, []int{3}},
		{"Q3", time.August, []int{3, 6}},
		{"Q4", time.November, []int{3}},
	}
	unitIDs := []string{}
	for _, u := range d.units {
		unitIDs = append(unitIDs, u.id)
	}
	for ri, r := range all {
		start := time.Date(y, r.month, 10, 0, 0, 0, 0, d.a.Loc)
		if start.AddDate(0, 0, 25).After(now) {
			break
		}
		q0 := time.Date(y, time.Month(3*ri+1), 1, 0, 0, 0, 0, d.a.Loc)
		plan, err := d.L.CreatePlan(d.ctx, d.users["manager"], ldar.PlanInput{EnterpriseID: d.ent, Name: fmt.Sprintf("%d年%s 定期检测（演示）", y, r.period),
			Year: y, Period: fmt.Sprintf("%d%s", y, r.period), StartsOn: q0.Format("2006-01-02"), DueOn: q0.AddDate(0, 3, -1).Format("2006-01-02"),
			UnitIDs: unitIDs, Months: r.months, Assignees: []string{d.users["detector"].UserID}})
		if err != nil {
			return err
		}
		d.stats["plans"]++
		d.stats["tasks"] += plan.Tasks
		if err := d.detectPlan(plan.ID, start, ri == len(all)-1 || start.AddDate(0, 3, 25).After(now)); err != nil {
			return fmt.Errorf("%s: %w", r.period, err)
		}
	}
	return nil
}

type demoTaskPoint struct {
	task, point, code, comp, medium, unit string
	accessible                            bool
}

func (d *demoSeeder) detectPlan(planID string, day time.Time, last bool) error {
	rows, err := d.a.DB.Query(d.ctx, `SELECT tp.task_id::text, tp.point_id::text, tp.code, tp.component, tp.medium, t.unit_id::text, tp.accessible
		FROM task_point tp JOIN detect_task t ON t.id = tp.task_id WHERE t.plan_id = $1 ORDER BY t.name, tp.seq`, planID)
	if err != nil {
		return err
	}
	var pts []demoTaskPoint
	for rows.Next() {
		var x demoTaskPoint
		if err := rows.Scan(&x.task, &x.point, &x.code, &x.comp, &x.medium, &x.unit, &x.accessible); err != nil {
			rows.Close()
			return err
		}
		pts = append(pts, x)
	}
	rows.Close()
	det := d.users["detector"]
	var t time.Time
	var bg map[string]float64
	startDay := func() error {
		for day.Weekday() == time.Saturday || day.Weekday() == time.Sunday {
			day = day.AddDate(0, 0, 1)
		}
		at := func(h, m int) time.Time { return time.Date(day.Year(), day.Month(), day.Day(), h, m, 0, 0, d.a.Loc) }
		zero := 0.4 + d.rng.Float64()
		if _, err := d.L.SubmitCheck(d.ctx, det, ldar.CheckInput{InstrumentID: d.inst, EnterpriseID: d.ent, Kind: "zero_span", CheckedAt: at(8, 20), GasID: d.gases["甲烷/空气 2000"],
			Zero: &zero, Spans: []ldar.SpanCheck{{Standard: 500, Reading: 500 * (1 + (d.rng.Float64()-0.5)*0.08)}, {Standard: 2000, Reading: 2000 * (1 + (d.rng.Float64()-0.5)*0.06)},
				{Standard: 10000, Reading: 10000 * (1 + (d.rng.Float64()-0.5)*0.06)}}}); err != nil {
			return err
		}
		bg = map[string]float64{}
		for _, u := range d.units {
			vals := make([]float64, 5)
			for i := range vals {
				vals[i] = math.Round((1.2+d.rng.Float64()*2.5)*10) / 10
			}
			r, err := d.L.SubmitBackground(d.ctx, det, ldar.BackgroundInput{EnterpriseID: d.ent, UnitID: u.id, InstrumentID: d.inst, MeasuredAt: at(8, 40), Values: vals})
			if err != nil {
				return err
			}
			bg[u.id] = r["value"].(float64)
		}
		d.stats["instrument checks"]++
		t = at(9, 0)
		return nil
	}
	endDay := func() error {
		at := time.Date(day.Year(), day.Month(), day.Day(), 17, 10, 0, 0, d.a.Loc)
		_, err := d.L.SubmitCheck(d.ctx, det, ldar.CheckInput{InstrumentID: d.inst, EnterpriseID: d.ent, Kind: "drift", CheckedAt: at, GasID: d.gases["甲烷/空气 2000"],
			Drift: &ldar.SpanCheck{Standard: 2000, Reading: 2000 * (1 + (d.rng.Float64()-0.5)*0.1)}, LDC: 2000})
		day = day.AddDate(0, 0, 1)
		return err
	}
	if err := startDay(); err != nil {
		return err
	}
	type leak struct {
		repair string
		at     time.Time
	}
	var leaks, repeats []leak
	for _, x := range pts {
		if !x.accessible {
			continue
		}
		if t.Hour() == 12 {
			t = t.Add(90 * time.Minute)
		}
		if t.Hour() >= 17 {
			if err := endDay(); err != nil {
				return err
			}
			if err := startDay(); err != nil {
				return err
			}
		}
		dwell := time.Duration(12+d.rng.Intn(25)) * time.Second
		b := bg[x.unit]
		reading := b + math.Round(math.Exp(d.rng.NormFloat64()*1.1+1.2)*10)/10
		p := map[string]float64{"pump": 0.07, "valve": 0.025, "open_ended": 0.03, "relief": 0.03, "flange": 0.008, "connector": 0.01}[x.comp]
		if d.rng.Float64() < p {
			reading = 2500 + d.rng.Float64()*25000
			if d.rng.Float64() < 0.08 {
				reading = 52000 + d.rng.Float64()*20000
			}
		}
		// Some of the points repaired in an earlier round leak again.
		repeat := reading < 2500 && d.fixed[x.point] && d.again.Float64() < 0.12
		if repeat {
			reading = 2500 + d.again.Float64()*9000
		}
		reading = math.Round(reading*10) / 10
		in := ldar.DetectionInput{ID: uuid.Must(uuid.NewV7()).String(), PointID: x.point, TaskID: x.task, Kind: "periodic", Method: "instrument",
			StartedAt: t, EndedAt: t.Add(dwell), InstrumentID: d.inst, Reading: &reading, Background: &b, Dilution: 1, SourceLevel: "manual",
			DeviceID: "demo-device", Note: demoNote}
		res := d.L.SubmitDetections(d.ctx, det, []ldar.DetectionInput{in})
		if res[0].Status != "created" {
			return fmt.Errorf("detection %s: %s %s", x.code, res[0].Status, res[0].Error)
		}
		d.stats["detections"]++
		if res[0].IsLeak && res[0].RepairID != "" {
			d.stats["leaks"]++
			if repeat {
				repeats = append(repeats, leak{res[0].RepairID, t.Add(dwell)})
			} else {
				leaks = append(leaks, leak{res[0].RepairID, t.Add(dwell)})
			}
		}
		t = t.Add(dwell + time.Duration(15+d.rng.Intn(40))*time.Second)
	}
	if err := endDay(); err != nil {
		return err
	}
	for i, l := range leaks {
		if err := d.repair(l.repair, l.at, i, last && i == len(leaks)-1); err != nil {
			return err
		}
	}
	d.rng, d.again = d.again, d.rng
	defer func() { d.rng, d.again = d.again, d.rng }()
	for _, l := range repeats {
		if err := d.repair(l.repair, l.at, -1, false); err != nil {
			return err
		}
	}
	return nil
}

// repair works a leak: most are repaired and re-tested within the deadline; one is delayed
// until a shutdown; the newest leak of the latest round is left open.
func (d *demoSeeder) repair(id string, found time.Time, i int, leaveOpen bool) error {
	if leaveOpen {
		d.stats["repairs left open"]++
		return nil
	}
	rp, det := d.users["repairer"], d.users["detector"]
	first := d.workHours(found.Add(time.Duration(20+d.rng.Intn(40)) * time.Hour))
	if err := d.L.AddRepairAction(d.ctx, rp, id, ldar.RepairAction{At: first, Method: "紧固压盖螺栓", Substantive: false, DoneBy: "维修员一（演示）", Note: demoNote}); err != nil {
		return err
	}
	if i == 1 {
		until := found.AddDate(0, 4, 0)
		if err := d.L.RequestDelay(d.ctx, rp, id, "需停车更换阀门，带压堵漏存在安全风险（演示）", &until); err != nil {
			return err
		}
		if err := d.L.ReviewDelay(d.ctx, d.users["manager"], id, true, "同意，列入停工检修计划（演示）"); err != nil {
			return err
		}
		d.stats["repairs delayed"]++
		return nil
	}
	var point, comp string
	if err := d.a.DB.QueryRow(d.ctx, `SELECT p.id::text, p.component FROM repair r JOIN point p ON p.id = r.point_id WHERE r.id = $1`, id).Scan(&point, &comp); err != nil {
		return err
	}
	method := map[string]string{"pump": "更换机械密封", "flange": "更换垫片", "connector": "重新缠绕密封带并紧固", "open_ended": "加装丝堵", "relief": "研磨密封面"}[comp]
	if method == "" {
		method = "更换填料"
	}
	fix := d.workHours(first.Add(time.Duration(24+d.rng.Intn(72)) * time.Hour))
	if err := d.L.AddRepairAction(d.ctx, rp, id, ldar.RepairAction{At: fix, Method: method, Substantive: true, DoneBy: "维修员一（演示）", Note: demoNote}); err != nil {
		return err
	}
	at := fix.Add(2 * time.Hour)
	zero := 0.6
	if _, err := d.L.SubmitCheck(d.ctx, det, ldar.CheckInput{InstrumentID: d.inst, EnterpriseID: d.ent, Kind: "zero_span", CheckedAt: at.Add(-30 * time.Minute),
		GasID: d.gases["甲烷/空气 2000"], Zero: &zero, Spans: []ldar.SpanCheck{{Standard: 2000, Reading: 2000 * (1 + (d.rng.Float64()-0.5)*0.06)}}}); err != nil {
		return err
	}
	bg := 2.0
	reading := math.Round((bg+5+d.rng.Float64()*40)*10) / 10
	res := d.L.SubmitDetections(d.ctx, det, []ldar.DetectionInput{{ID: uuid.Must(uuid.NewV7()).String(), PointID: point, RepairID: id, Kind: "retest", Method: "instrument",
		StartedAt: at, EndedAt: at.Add(20 * time.Second), InstrumentID: d.inst, Reading: &reading, Background: &bg, Dilution: 1, SourceLevel: "manual", DeviceID: "demo-device", Note: demoNote}})
	if res[0].Status != "created" {
		return fmt.Errorf("retest: %s %s", res[0].Status, res[0].Error)
	}
	d.fixed[point] = true
	d.stats["repairs closed"]++
	return nil
}

// workHours moves t into 09:00–15:00 of a weekday.
func (d *demoSeeder) workHours(t time.Time) time.Time {
	t = t.In(d.a.Loc)
	if t.Hour() < 9 || t.Hour() >= 15 {
		if t.Hour() >= 15 {
			t = t.AddDate(0, 0, 1)
		}
		t = time.Date(t.Year(), t.Month(), t.Day(), 9+d.rng.Intn(5), d.rng.Intn(60), 0, 0, d.a.Loc)
	}
	for t.Weekday() == time.Saturday || t.Weekday() == time.Sunday {
		t = t.AddDate(0, 0, 1)
	}
	return t
}

func (d *demoSeeder) emission() error {
	out, err := d.L.RunEmission(d.ctx, d.users["manager"], ldar.RunInput{EnterpriseID: d.ent, Year: d.year(), Kind: "provisional", Note: demoNote})
	if err != nil {
		return err
	}
	if t, ok := out["totals"]; ok {
		b, _ := json.Marshal(t)
		fmt.Fprintln(demoOut, "demo: emission totals", string(b))
	}
	return nil
}
