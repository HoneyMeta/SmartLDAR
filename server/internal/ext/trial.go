package ext

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/meta"
)

// TrialItem is one check of a trial.
type TrialItem struct {
	Kind    string `json:"kind"` // test, entity, field, report
	Name    string `json:"name"`
	OK      bool   `json:"ok"`
	Code    string `json:"code,omitempty"`
	Rows    *int   `json:"rows,omitempty"`
	MS      int    `json:"ms"`
	Message string `json:"message,omitempty"` // in the response only, never stored
}

// TrialResult is the outcome of a trial.
type TrialResult struct {
	OK         bool                     `json:"ok"`
	Generation int64                    `json:"generation"`
	Version    string                   `json:"version"`
	Problems   []Problem                `json:"problems"`
	Items      []TrialItem              `json:"items"`
	Previews   map[string]*ReportResult `json:"previews,omitempty"` // first rows, in the response only
	ChangeSet  *ChangeSet               `json:"changeset,omitempty"`
}

// stored is what is kept of a trial: pass or fail, codes, row counts and durations.
func (r *TrialResult) stored() []byte {
	items := make([]TrialItem, len(r.Items))
	for i, it := range r.Items {
		it.Message = ""
		items[i] = it
	}
	b, _ := json.Marshal(map[string]any{"ok": r.OK, "generation": r.Generation, "version": r.Version, "problems": r.Problems, "items": items})
	return b
}

const trialBudget = 30 * time.Second

// Trial runs a change set in the sandbox and records the result.
func (x *Service) Trial(ctx context.Context, p *auth.Principal, id string) (*TrialResult, error) {
	if err := requireAdmin(p); err != nil {
		return nil, err
	}
	release, err := x.acquireTrial(p.OrgID)
	if err != nil {
		return nil, err
	}
	defer release()
	c, err := x.load(ctx, x.A.DB, p, id)
	if err != nil {
		return nil, err
	}
	if c.Status != "draft" && c.Status != "trial_passed" && c.Status != "approved" {
		return nil, app.Fail("status", "只有未发布的变更集能试运行")
	}
	res, err := x.trial(ctx, p, c.content())
	if err != nil {
		return nil, err
	}
	status := "draft"
	if res.OK {
		status = "trial_passed"
	}
	tag, err := x.A.DB.Exec(ctx, `UPDATE ext_changeset SET status = $3, trial = $4, trial_hash = $5, trial_generation = $6,
		trial_version = $7, trial_at = now(), ticks = '[]', approved_by = NULL, approved_at = NULL
		WHERE id = $1 AND org_id = $2 AND content_hash = $5 AND status IN ('draft', 'trial_passed', 'approved')`,
		id, p.OrgID, status, res.stored(), c.ContentHash, res.Generation, res.Version)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, app.Fail("changed", "变更集在试运行期间被修改，请重新试运行")
	}
	// The sandbox was rolled back; the trial's own audit entry is written afterwards.
	if err := x.A.Tx(ctx, func(tx pgx.Tx) error {
		return x.A.Audit(ctx, tx, p, "ext.trial", "ext_changeset", id, "", map[string]any{"ok": res.OK, "items": len(res.Items),
			"problems": len(res.Problems), "generation": res.Generation, "content_hash": c.ContentHash})
	}); err != nil {
		return nil, err
	}
	if res.ChangeSet, err = x.Get(ctx, p, id); err != nil {
		return nil, err
	}
	return res, nil
}

// trial checks content statically, then runs the writes (phase A) and the reports (phase B).
func (x *Service) trial(ctx context.Context, p *auth.Principal, c Content) (*TrialResult, error) {
	gen, items, tomb, err := x.base(ctx, p.OrgID)
	if err != nil {
		return nil, err
	}
	base, err := fromItems(items)
	if err != nil {
		return nil, err
	}
	res := &TrialResult{Generation: gen, Version: app.Version, Problems: []Problem{}, Items: []TrialItem{}, Previews: map[string]*ReportResult{}}
	next, ps := validate(base, tomb, c)
	if len(ps) > 0 {
		res.Problems = ps
		return res, nil
	}
	changed := changedKeys(base, next)
	actx, cancel := context.WithTimeout(ctx, trialBudget)
	x.writePhase(actx, p, next, c.Tests, changed, res)
	cancel()
	bctx, cancel := context.WithTimeout(ctx, trialBudget)
	x.readPhase(bctx, p, next, changed, res)
	cancel()
	res.OK = true
	for _, it := range res.Items {
		if !it.OK {
			res.OK = false
		}
	}
	return res, nil
}

// changedKeys are the items that are new or different in next.
func changedKeys(base, next *state) map[itemKey]bool {
	_, old := base.items()
	keys, defs := next.items()
	out := map[itemKey]bool{}
	for _, k := range keys {
		if o, ok := old[k]; !ok || !bytes.Equal(o, defs[k]) {
			out[k] = true
		}
	}
	return out
}

// sandbox creates rows inside the trial transaction.
type sandbox struct {
	ctx   context.Context
	p     *auth.Principal
	cat   *meta.Catalog
	store *meta.Store
	ent   string            // enterprise the baseline rows belong to
	refs  map[string]string // baseline row per referenced entity
	today string
}

func token() string {
	b := make([]byte, 4)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// sample is a valid value of a field.
func (s *sandbox) sample(f meta.Field) (any, error) {
	switch f.Type {
	case meta.Int, meta.Num:
		return float64(1), nil
	case meta.Bool:
		return false, nil
	case meta.Date:
		return s.today, nil
	case meta.Enum:
		for _, v := range f.Enum {
			if v != "" {
				return v, nil
			}
		}
		return "", nil
	case meta.Ref:
		return s.ref(f.Ref)
	}
	return "试运行", nil
}

// ref returns a baseline row of an entity, creating it once.
func (s *sandbox) ref(entity string) (string, error) {
	if id, ok := s.refs[entity]; ok {
		return id, nil
	}
	b, err := s.create(entity, nil)
	if err != nil {
		return "", err
	}
	var row struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(b, &row)
	s.refs[entity] = row.ID
	return row.ID, nil
}

// create inserts a valid baseline row of an entity, overlaid with values.
func (s *sandbox) create(entity string, values map[string]any) (json.RawMessage, error) {
	e, ok := s.cat.Get(entity)
	if !ok {
		return nil, fmt.Errorf("unknown entity %s", entity)
	}
	t := token()
	vals := map[string]any{}
	var err error
	switch entity {
	case "enterprise":
		vals = map[string]any{"name": "试运行 " + t, "industry": "other"}
	case "unit":
		vals = map[string]any{"enterprise_id": s.ent, "code": "Z" + t, "name": "试运行", "unit_type": "other", "accounting_industry": "other", "standard": "GB37822"}
	case "area", "equipment", "pipeline":
		unit, err := s.ref("unit")
		if err != nil {
			return nil, err
		}
		vals = map[string]any{"enterprise_id": s.ent, "unit_id": unit, "code": t[:2], "name": "试运行", "tag": "Z-" + t, "line_no": "Z-" + t}
	case "material":
		vals = map[string]any{"enterprise_id": s.ent, "name": "试运行 " + t, "state": "gas"}
	case "instrument":
		vals = map[string]any{"model": "TRIAL", "serial": "Z-" + t, "detector_type": "FID"}
	default:
		if !e.Runtime {
			return nil, fmt.Errorf("entity %s cannot be created in a trial", entity)
		}
		vals = map[string]any{"enterprise_id": s.ent}
	}
	for k := range vals {
		if _, ok := e.Field(k); !ok {
			delete(vals, k)
		}
	}
	for _, f := range e.Fields {
		if f.Required && !f.ReadOnly && vals[f.Name] == nil && (f.Ext || e.Runtime) {
			if vals[f.Name], err = s.sample(f); err != nil {
				return nil, err
			}
		}
	}
	for k, v := range values {
		vals[k] = v
	}
	return s.store.Create(s.ctx, e, s.p, vals)
}

func warningsOf(b json.RawMessage) []string {
	var row struct {
		W []meta.Warning `json:"__warnings"`
	}
	_ = json.Unmarshal(b, &row)
	var out []string
	for _, w := range row.W {
		out = append(out, w.Rule)
	}
	return out
}

func errMessage(err error) string {
	var ve *meta.ValidationError
	if errors.As(err, &ve) {
		return ve.Error()
	}
	return "数据库或权限错误"
}

// writePhase runs tests, a create-read-update-delete pass over each changed runtime entity and a
// round trip of each changed extension field, all in one transaction that is rolled back.
// Audit is off (no global audit lock); statements have their own timeouts.
func (x *Service) writePhase(ctx context.Context, p *auth.Principal, st *state, tests []Test, changed map[itemKey]bool, res *TrialResult) {
	add := func(it TrialItem) { res.Items = append(res.Items, it) }
	tx, err := x.A.DB.Begin(ctx)
	if err != nil {
		add(TrialItem{Kind: "sandbox", Name: "begin", Code: "db", Message: "无法开始试运行事务"})
		return
	}
	defer func() { _ = tx.Rollback(context.WithoutCancel(ctx)) }()
	for _, q := range []string{`SET LOCAL statement_timeout = '5s'`, `SET LOCAL lock_timeout = '1s'`} {
		if _, err := tx.Exec(ctx, q); err != nil {
			add(TrialItem{Kind: "sandbox", Name: "begin", Code: "db", Message: "无法设置试运行时限"})
			return
		}
	}
	s := &sandbox{ctx: ctx, p: p, cat: st.catalog(true), store: x.Store.WithTx(tx), refs: map[string]string{},
		today: x.A.Now().In(x.A.Loc).Format("2006-01-02")}
	q := `SELECT id::text FROM enterprise WHERE org_id = $1 AND NOT archived`
	args := []any{p.OrgID}
	if !p.AllEnterprises() {
		q += ` AND id = ANY($2::uuid[])`
		args = append(args, p.Enterprises)
	}
	if err := tx.QueryRow(ctx, q+` ORDER BY name LIMIT 1`, args...).Scan(&s.ent); err != nil {
		add(TrialItem{Kind: "sandbox", Name: "enterprise", Code: "no_enterprise", Message: "数据范围内没有企业，无法准备基线数据"})
		return
	}
	for i, t := range tests {
		start := time.Now()
		b, err := s.create(t.Create, t.Values)
		it := TrialItem{Kind: "test", Name: testAt(i), OK: true}
		var ve *meta.ValidationError
		switch {
		case t.Expect.Blocked != "":
			if !errors.As(err, &ve) || ve.Field != "rule:"+t.Expect.Blocked {
				it.OK, it.Code, it.Message = false, "not_blocked", "期望被规则 "+t.Expect.Blocked+" 拦截"
			}
		case t.Expect.Invalid:
			if !errors.As(err, &ve) {
				it.OK, it.Code, it.Message = false, "not_invalid", "期望校验不通过"
			}
		case err != nil:
			it.OK, it.Code, it.Message = false, "write_failed", errMessage(err)
		case t.Expect.Warning != "":
			found := false
			for _, w := range warningsOf(b) {
				found = found || w == t.Expect.Warning
			}
			if !found {
				it.OK, it.Code, it.Message = false, "missing_warning", "期望规则 "+t.Expect.Warning+" 提醒"
			}
		default:
			if ws := warningsOf(b); len(ws) > 0 {
				it.OK, it.Code, it.Message = false, "unexpected_warning", "不期望提醒，但规则 "+ws[0]+" 提醒了"
			}
		}
		it.MS = int(time.Since(start).Milliseconds())
		add(it)
	}
	for _, d := range st.entities {
		if !changed[itemKey{"entity", d.Name, d.Name}] && !entityFieldsChanged(changed, d.Name) {
			continue
		}
		start := time.Now()
		it := TrialItem{Kind: "entity", Name: d.Name, OK: true}
		if code, err := s.crud(d.Name); err != nil {
			it.OK, it.Code, it.Message = false, code, errMessage(err)
		}
		it.MS = int(time.Since(start).Milliseconds())
		add(it)
	}
	for k := range changed {
		if k.Kind != "field" || !extensible[k.Entity] {
			continue
		}
		start := time.Now()
		it := TrialItem{Kind: "field", Name: k.Entity + "." + k.Name, OK: true}
		e, _ := s.cat.Get(k.Entity)
		f, _ := e.Field(k.Name)
		v, err := s.sample(f)
		var b json.RawMessage
		if err == nil {
			b, err = s.create(k.Entity, map[string]any{k.Name: v})
		}
		if err != nil {
			it.OK, it.Code, it.Message = false, "write_failed", errMessage(err)
		} else {
			var row map[string]any
			_ = json.Unmarshal(b, &row)
			if row[k.Name] == nil {
				it.OK, it.Code, it.Message = false, "not_stored", "写入后读不到这个字段"
			}
		}
		it.MS = int(time.Since(start).Milliseconds())
		add(it)
	}
}

func entityFieldsChanged(changed map[itemKey]bool, ent string) bool {
	for k := range changed {
		if (k.Kind == "field" || k.Kind == "rule") && k.Entity == ent {
			return true
		}
	}
	return false
}

// crud creates, reads, lists, updates and archives a row of a runtime entity.
func (s *sandbox) crud(name string) (string, error) {
	e, _ := s.cat.Get(name)
	b, err := s.create(name, nil)
	if err != nil {
		return "crud_create", err
	}
	var row struct {
		ID string `json:"id"`
	}
	_ = json.Unmarshal(b, &row)
	if _, err := s.store.Get(s.ctx, e, s.p, row.ID); err != nil {
		return "crud_get", err
	}
	if _, err := s.store.List(s.ctx, e, s.p, meta.ListParams{Size: 5}); err != nil {
		return "crud_list", err
	}
	for _, f := range e.Fields {
		if (f.Type == meta.Text || f.Type == meta.LongText) && !f.ReadOnly {
			if _, err := s.store.Update(s.ctx, e, s.p, row.ID, map[string]any{f.Name: "试运行（修改）"}); err != nil {
				return "crud_update", err
			}
			break
		}
	}
	if err := s.store.Delete(s.ctx, e, s.p, row.ID); err != nil {
		return "crud_delete", err
	}
	return "", nil
}

// readPhase runs each changed report (and the report of each changed skill) once on real data,
// read-only, in the operator's own data scope. The first rows are returned to the operator only.
func (x *Service) readPhase(ctx context.Context, p *auth.Principal, st *state, changed map[itemKey]bool, res *TrialResult) {
	want := map[string]bool{}
	for k := range changed {
		switch k.Kind {
		case "report":
			want[k.Name] = true
		case "skill":
			if sk := st.skill(k.Name); sk != nil {
				want[sk.Report] = true
			}
		}
	}
	for _, r := range st.reports {
		if !want[r.Name] {
			continue
		}
		it := TrialItem{Kind: "report", Name: r.Name, OK: true}
		start := time.Now()
		c, err := st.buildReport(r, x.env(p, "", webRows))
		switch {
		case err != nil:
			it.OK, it.Code, it.Message = false, "report_compile", err.Error()
		case !can(p, c.perms):
			it.OK, it.Code, it.Message = false, "forbidden", "操作者没有报表所涉实体的读权限"
		default:
			rows, truncated, err := x.query(ctx, c, webRows)
			if err != nil {
				it.OK, it.Code, it.Message = false, "report_failed", "报表运行失败或超时"
				break
			}
			n := len(rows)
			it.Rows = &n
			preview := rows
			if len(preview) > previewRows {
				preview = preview[:previewRows]
			}
			res.Previews[r.Name] = &ReportResult{Name: r.Name, Title: r.Title, TitleEN: r.TitleEN, Columns: c.cols, Rows: preview,
				Truncated: truncated || len(rows) > previewRows, Note: ReportNote}
			x.explain(ctx, r.Name, c)
		}
		it.MS = int(time.Since(start).Milliseconds())
		res.Items = append(res.Items, it)
	}
}
