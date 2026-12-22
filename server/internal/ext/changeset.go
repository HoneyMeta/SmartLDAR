package ext

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/meta"
)

// ChangeSet is a proposal of extension changes and its life cycle.
type ChangeSet struct {
	ID             string          `json:"id"`
	Title          string          `json:"title"`
	Request        string          `json:"request"`
	Source         string          `json:"source"` // human or ai
	Ops            []Op            `json:"ops"`
	Tests          []Test          `json:"tests"`
	ContentHash    string          `json:"content_hash"`
	BaseGeneration int64           `json:"base_generation"`
	Status         string          `json:"status"`
	Trial          json.RawMessage `json:"trial"`
	TrialValid     bool            `json:"trial_valid"` // the trial ran on this content, generation and program version
	TrialAt        *time.Time      `json:"trial_at"`
	Ticks          []int           `json:"ticks"`
	CreatedBy      string          `json:"created_by"`
	CreatedAt      time.Time       `json:"created_at"`
	ApprovedBy     string          `json:"approved_by,omitempty"`
	ApprovedAt     *time.Time      `json:"approved_at,omitempty"`
	PublishedBy    string          `json:"published_by,omitempty"`
	PublishedAt    *time.Time      `json:"published_at,omitempty"`
	RolledBackBy   string          `json:"rolled_back_by,omitempty"`
	RolledBackAt   *time.Time      `json:"rolled_back_at,omitempty"`

	// Computed on read.
	Problems  []Problem `json:"problems"`
	NeedTicks []int     `json:"need_ticks"` // operations the approver must tick one by one
	Notes     []string  `json:"notes"`

	trialHash    string
	trialGen     *int64
	trialVersion string
}

// Draft is the editable content of a change set.
type Draft struct {
	Title   string `json:"title"`
	Request string `json:"request"`
	Ops     []Op   `json:"ops"`
	Tests   []Test `json:"tests"`
}

func requireAdmin(p *auth.Principal) error {
	if !p.Can(auth.PermAdminSettings) {
		return app.ErrForbidden
	}
	return nil
}

const csCols = `c.id::text, c.title, c.request, c.source, c.ops, c.tests, c.content_hash, c.base_generation, c.status,
	c.trial, c.trial_hash, c.trial_generation, c.trial_version, c.trial_at, c.ticks, c.created_at,
	coalesce(u1.display_name, ''), c.approved_at, coalesce(u2.display_name, ''), c.published_at, coalesce(u3.display_name, ''),
	c.rolled_back_at, coalesce(u4.display_name, '')`

const csFrom = ` FROM ext_changeset c LEFT JOIN app_user u1 ON u1.id = c.created_by LEFT JOIN app_user u2 ON u2.id = c.approved_by
	LEFT JOIN app_user u3 ON u3.id = c.published_by LEFT JOIN app_user u4 ON u4.id = c.rolled_back_by`

func scanCS(row pgx.Row) (*ChangeSet, error) {
	c := &ChangeSet{}
	var ops, tests, ticks []byte
	var th, tv *string
	err := row.Scan(&c.ID, &c.Title, &c.Request, &c.Source, &ops, &tests, &c.ContentHash, &c.BaseGeneration, &c.Status,
		&c.Trial, &th, &c.trialGen, &tv, &c.TrialAt, &ticks, &c.CreatedAt, &c.CreatedBy, &c.ApprovedAt, &c.ApprovedBy,
		&c.PublishedAt, &c.PublishedBy, &c.RolledBackAt, &c.RolledBackBy)
	if err != nil {
		return nil, err
	}
	if th != nil {
		c.trialHash = *th
	}
	if tv != nil {
		c.trialVersion = *tv
	}
	_ = json.Unmarshal(ops, &c.Ops)
	_ = json.Unmarshal(tests, &c.Tests)
	_ = json.Unmarshal(ticks, &c.Ticks)
	if c.Ops == nil {
		c.Ops = []Op{}
	}
	if c.Tests == nil {
		c.Tests = []Test{}
	}
	if c.Ticks == nil {
		c.Ticks = []int{}
	}
	return c, nil
}

func (c *ChangeSet) content() Content { return Content{Ops: c.Ops, Tests: c.Tests} }

// trialValidAt reports whether the trial still applies at generation gen.
func (c *ChangeSet) trialValidAt(gen int64) bool {
	return c.trialHash != "" && c.trialHash == c.ContentHash && c.trialGen != nil && *c.trialGen == gen && c.trialVersion == app.Version
}

// needTicks returns the operations that need an individual tick: new required fields, block
// rules and skills.
func needTicks(ops []Op) []int {
	out := []int{}
	for i, op := range ops {
		switch {
		case op.Op == "add_field" && op.Field != nil && op.Field.Required,
			op.Op == "add_rule" && op.Rule != nil && op.Rule.Level == "block",
			op.Op == "add_skill":
			out = append(out, i)
		}
	}
	return out
}

// notes are what the approver should know.
func notes(ops []Op) []string {
	out := []string{}
	for _, op := range ops {
		switch op.Op {
		case "add_entity":
			if op.Ent != nil {
				out = append(out, fmt.Sprintf("新实体 %s 的读权限是 %s：委托企业的门户用户（client 角色）也有这个权限，能看到本企业的这类记录。", op.Ent.Name, op.Ent.ReadPerm))
			}
		case "add_skill":
			if op.Skill != nil {
				out = append(out, fmt.Sprintf("技能 %s 会出现在本单位所有有权限用户的 AI 助手和 MCP 客户端里。", op.Skill.Name))
			}
		case "add_field":
			if op.Field != nil && op.Field.Required {
				out = append(out, fmt.Sprintf("必填字段 %s.%s：之后新建%s都要填它；已有记录在修改到该字段时才校验。", op.Entity, op.Field.Name, op.Entity))
			}
		}
	}
	return out
}

// checkTests checks the tests against a composed catalog.
func checkTests(cat *meta.Catalog, st *state, tests []Test) []Problem {
	var ps []Problem
	if len(tests) > maxTests {
		return []Problem{{"too_many", "tests", "", fmt.Sprintf("一个变更集最多 %d 个测试", maxTests)}}
	}
	for i, t := range tests {
		w := testAt(i)
		e, ok := cat.Get(t.Create)
		if !ok || (!e.Runtime && !extensible[e.Name]) {
			ps = append(ps, Problem{"bad_test", w, "create", "测试只能新建可扩展的实体或运行时实体"})
			continue
		}
		for k := range t.Values {
			if f, ok := e.Field(k); !ok || f.ReadOnly {
				ps = append(ps, Problem{"bad_test", w, "values", "字段不存在或只读：" + k})
			}
		}
		for _, r := range []string{t.Expect.Warning, t.Expect.Blocked} {
			if r != "" && ruleIndex(st.rules[e.Name], r) < 0 {
				ps = append(ps, Problem{"bad_test", w, "expect", "期望的规则不存在：" + r})
			}
		}
		if t.Expect.Warning != "" && t.Expect.Blocked != "" {
			ps = append(ps, Problem{"bad_test", w, "expect", "warning 和 blocked 只能写一个"})
		}
	}
	return ps
}

// validate applies content to the published state and checks it. It returns the resulting state
// (nil when the operations do not apply).
func validate(base *state, tomb map[itemKey]json.RawMessage, c Content) (*state, []Problem) {
	next := base.clone()
	ps := next.apply(c.Ops, tomb)
	if len(ps) > 0 {
		return nil, ps
	}
	ps = next.check()
	ps = append(ps, checkTests(next.catalog(false), next, c.Tests)...)
	return next, ps
}

// Validate checks content without storing it.
func (x *Service) Validate(ctx context.Context, p *auth.Principal, c Content) ([]Problem, error) {
	if err := requireAdmin(p); err != nil {
		return nil, err
	}
	_, items, tomb, err := x.base(ctx, p.OrgID)
	if err != nil {
		return nil, err
	}
	base, err := fromItems(items)
	if err != nil {
		return nil, err
	}
	_, ps := validate(base, tomb, c)
	if ps == nil {
		ps = []Problem{}
	}
	return ps, nil
}

// List lists the organization's change sets, newest first.
func (x *Service) List(ctx context.Context, p *auth.Principal) ([]*ChangeSet, error) {
	if err := requireAdmin(p); err != nil {
		return nil, err
	}
	rows, err := x.A.DB.Query(ctx, `SELECT `+csCols+csFrom+` WHERE c.org_id = $1 ORDER BY c.created_at DESC LIMIT 200`, p.OrgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*ChangeSet{}
	for rows.Next() {
		c, err := scanCS(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, rows.Err()
}

func (x *Service) load(ctx context.Context, q querier, p *auth.Principal, id string) (*ChangeSet, error) {
	if _, err := uuid.Parse(id); err != nil {
		return nil, app.ErrNotFound
	}
	c, err := scanCS(q.QueryRow(ctx, `SELECT `+csCols+csFrom+` WHERE c.id = $1 AND c.org_id = $2`, id, p.OrgID))
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, app.ErrNotFound
	}
	return c, err
}

// Get returns a change set with its current problems.
func (x *Service) Get(ctx context.Context, p *auth.Principal, id string) (*ChangeSet, error) {
	if err := requireAdmin(p); err != nil {
		return nil, err
	}
	c, err := x.load(ctx, x.A.DB, p, id)
	if err != nil {
		return nil, err
	}
	gen, items, tomb, err := x.base(ctx, p.OrgID)
	if err != nil {
		return nil, err
	}
	c.TrialValid = c.trialValidAt(gen)
	c.NeedTicks, c.Notes, c.Problems = needTicks(c.Ops), notes(c.Ops), []Problem{}
	if c.Status == "draft" || c.Status == "trial_passed" || c.Status == "approved" {
		base, err := fromItems(items)
		if err != nil {
			return nil, err
		}
		if _, ps := validate(base, tomb, c.content()); len(ps) > 0 {
			c.Problems = ps
		}
	}
	return c, nil
}

func checkDraft(d *Draft) error {
	d.Title = strings.TrimSpace(d.Title)
	if d.Title == "" || utf8.RuneCountInString(d.Title) > 60 {
		return app.Fail("title", "标题不能为空，最多 60 字")
	}
	if utf8.RuneCountInString(d.Request) > 1000 {
		return app.Fail("request", "需求原话最多 1000 字")
	}
	if len(d.Ops) > maxOps || len(d.Tests) > maxTests {
		return app.Fail("too_many", fmt.Sprintf("最多 %d 个操作、%d 个测试", maxOps, maxTests))
	}
	if d.Ops == nil {
		d.Ops = []Op{}
	}
	if d.Tests == nil {
		d.Tests = []Test{}
	}
	return nil
}

// Create stores a draft change set.
func (x *Service) Create(ctx context.Context, p *auth.Principal, d Draft, source string) (*ChangeSet, error) {
	if err := requireAdmin(p); err != nil {
		return nil, err
	}
	if err := checkDraft(&d); err != nil {
		return nil, err
	}
	if source != "ai" {
		source = "human"
	}
	c := Content{Ops: d.Ops, Tests: d.Tests}
	ops, _ := json.Marshal(d.Ops)
	tests, _ := json.Marshal(d.Tests)
	id := app.NewID()
	err := x.A.Tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO ext_changeset (id, org_id, title, request, source, ops, tests, content_hash, base_generation, created_by)
			SELECT $1::uuid, $2::uuid, $3::text, $4::text, $5::text, $6::jsonb, $7::jsonb, $8::text, o.ext_generation, $9::uuid FROM org o WHERE o.id = $2::uuid`,
			id, p.OrgID, d.Title, d.Request, source, ops, tests, c.Hash(), p.UserID); err != nil {
			return err
		}
		return x.A.Audit(ctx, tx, p, "ext.create", "ext_changeset", id, "", map[string]any{"title": d.Title, "source": source, "ops": len(d.Ops)})
	})
	if err != nil {
		return nil, err
	}
	return x.Get(ctx, p, id)
}

// Update replaces the content of a change set that is not published yet. The trial and the
// approval are cleared.
func (x *Service) Update(ctx context.Context, p *auth.Principal, id string, d Draft) (*ChangeSet, error) {
	if err := requireAdmin(p); err != nil {
		return nil, err
	}
	if err := checkDraft(&d); err != nil {
		return nil, err
	}
	c := Content{Ops: d.Ops, Tests: d.Tests}
	ops, _ := json.Marshal(d.Ops)
	tests, _ := json.Marshal(d.Tests)
	err := x.A.Tx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE ext_changeset SET title = $3, request = $4, ops = $5, tests = $6, content_hash = $7,
			status = 'draft', trial = NULL, trial_hash = NULL, trial_generation = NULL, trial_version = NULL, trial_at = NULL,
			ticks = '[]', approved_by = NULL, approved_at = NULL
			WHERE id = $1 AND org_id = $2 AND status IN ('draft', 'trial_passed', 'approved')`,
			id, p.OrgID, d.Title, d.Request, ops, tests, c.Hash())
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return app.Fail("status", "只有未发布的变更集能修改")
		}
		return x.A.Audit(ctx, tx, p, "ext.update", "ext_changeset", id, "", map[string]any{"title": d.Title, "ops": len(d.Ops)})
	})
	if err != nil {
		return nil, err
	}
	return x.Get(ctx, p, id)
}

// Discard abandons a change set that is not published.
func (x *Service) Discard(ctx context.Context, p *auth.Principal, id string) error {
	if err := requireAdmin(p); err != nil {
		return err
	}
	return x.A.Tx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE ext_changeset SET status = 'discarded' WHERE id = $1 AND org_id = $2
			AND status IN ('draft', 'trial_passed', 'approved')`, id, p.OrgID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return app.Fail("status", "只有未发布的变更集能放弃")
		}
		return x.A.Audit(ctx, tx, p, "ext.discard", "ext_changeset", id, "", nil)
	})
}

func orgGen(ctx context.Context, q querier, org string, lock bool) (int64, error) {
	sql := `SELECT ext_generation FROM org WHERE id = $1`
	if lock {
		sql += ` FOR UPDATE`
	}
	var gen int64
	err := q.QueryRow(ctx, sql, org).Scan(&gen)
	return gen, err
}

// Approve approves a change set whose trial passed and still applies. ticks are the operations
// the approver ticked one by one; they must be exactly the ones that need it.
func (x *Service) Approve(ctx context.Context, p *auth.Principal, id string, ticks []int) (*ChangeSet, error) {
	if err := requireAdmin(p); err != nil {
		return nil, err
	}
	err := x.A.Tx(ctx, func(tx pgx.Tx) error {
		gen, err := orgGen(ctx, tx, p.OrgID, true)
		if err != nil {
			return err
		}
		c, err := x.load(ctx, tx, p, id)
		if err != nil {
			return err
		}
		if c.Status != "trial_passed" {
			return app.Fail("status", "只有试运行通过的变更集能批准")
		}
		if !c.trialValidAt(gen) {
			return app.Fail("stale_trial", "内容、已发布的扩展或程序版本在试运行后有变化，请重新试运行")
		}
		need := needTicks(c.Ops)
		got := slices.Clone(ticks)
		slices.Sort(got)
		got = slices.Compact(got)
		if !slices.Equal(got, need) {
			return app.Fail("ticks", "请逐项勾选：新建必填字段、拦截规则和开放技能")
		}
		b, _ := json.Marshal(got)
		if _, err := tx.Exec(ctx, `UPDATE ext_changeset SET status = 'approved', ticks = $3, approved_by = $4, approved_at = now()
			WHERE id = $1 AND org_id = $2`, id, p.OrgID, b, p.UserID); err != nil {
			return err
		}
		return x.A.Audit(ctx, tx, p, "ext.approve", "ext_changeset", id, "", map[string]any{"ticks": got, "content_hash": c.ContentHash})
	})
	if err != nil {
		return nil, err
	}
	return x.Get(ctx, p, id)
}

// prevEntry records what one publication changed, for rollback.
type prevEntry struct {
	Kind   string `json:"kind"`
	Entity string `json:"entity"`
	Name   string `json:"name"`
	Before string `json:"before"` // item id active before ("" none)
	After  string `json:"after"`  // item id active after ("" none)
}

func activeIDs(ctx context.Context, tx pgx.Tx, org string) (map[itemKey]string, error) {
	rows, err := tx.Query(ctx, `SELECT kind, entity, name, item_id::text FROM ext_active WHERE org_id = $1`, org)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[itemKey]string{}
	for rows.Next() {
		var k itemKey
		var id string
		if err := rows.Scan(&k.Kind, &k.Entity, &k.Name, &id); err != nil {
			return nil, err
		}
		out[k] = id
	}
	return out, rows.Err()
}

// Publish publishes an approved change set: in one transaction it checks again, writes new
// item versions, switches the active versions, adds one to the generation and audits.
func (x *Service) Publish(ctx context.Context, p *auth.Principal, id string) (*ChangeSet, error) {
	if err := requireAdmin(p); err != nil {
		return nil, err
	}
	err := x.A.Tx(ctx, func(tx pgx.Tx) error {
		gen, err := orgGen(ctx, tx, p.OrgID, true)
		if err != nil {
			return err
		}
		c, err := x.load(ctx, tx, p, id)
		if err != nil {
			return err
		}
		if c.Status != "approved" {
			return app.Fail("status", "只有已批准的变更集能发布")
		}
		if !c.trialValidAt(gen) {
			return app.Fail("stale_trial", "其他变更集已先发布，或内容、程序版本有变化，请重新试运行并批准")
		}
		items, err := loadActive(ctx, tx, p.OrgID)
		if err != nil {
			return err
		}
		tomb, err := loadTombstones(ctx, tx, p.OrgID)
		if err != nil {
			return err
		}
		base, err := fromItems(items)
		if err != nil {
			return err
		}
		next, ps := validate(base, tomb, c.content())
		if len(ps) > 0 {
			return app.Fail("invalid", "变更集没有通过校验："+ps[0].Error())
		}
		active, err := activeIDs(ctx, tx, p.OrgID)
		if err != nil {
			return err
		}
		oldKeys, oldDefs := base.items()
		newKeys, newDefs := next.items()
		var prev []prevEntry
		for _, k := range newKeys {
			if od, ok := oldDefs[k]; ok && bytes.Equal(od, newDefs[k]) {
				continue
			}
			itemID := app.NewID()
			if _, err := tx.Exec(ctx, `INSERT INTO ext_item (id, org_id, kind, entity, name, version, def, changeset_id)
				SELECT $1::uuid, $2::uuid, $3::text, $4::text, $5::text, coalesce(max(version), 0) + 1, $6::jsonb, $7::uuid FROM ext_item
				WHERE org_id = $2::uuid AND kind = $3::text AND entity = $4::text AND name = $5::text`,
				itemID, p.OrgID, k.Kind, k.Entity, k.Name, []byte(newDefs[k]), id); err != nil {
				return err
			}
			if _, err := tx.Exec(ctx, `INSERT INTO ext_active (org_id, kind, entity, name, item_id) VALUES ($1, $2, $3, $4, $5)
				ON CONFLICT (org_id, kind, entity, name) DO UPDATE SET item_id = EXCLUDED.item_id`,
				p.OrgID, k.Kind, k.Entity, k.Name, itemID); err != nil {
				return err
			}
			prev = append(prev, prevEntry{k.Kind, k.Entity, k.Name, active[k], itemID})
		}
		for _, k := range oldKeys {
			if _, ok := newDefs[k]; ok {
				continue
			}
			if _, err := tx.Exec(ctx, `DELETE FROM ext_active WHERE org_id = $1 AND kind = $2 AND entity = $3 AND name = $4`,
				p.OrgID, k.Kind, k.Entity, k.Name); err != nil {
				return err
			}
			prev = append(prev, prevEntry{k.Kind, k.Entity, k.Name, active[k], ""})
		}
		tag, err := tx.Exec(ctx, `UPDATE org SET ext_generation = ext_generation + 1 WHERE id = $1 AND ext_generation = $2`, p.OrgID, gen)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return app.Fail("stale_trial", "其他变更集已先发布，请重新试运行")
		}
		pb, _ := json.Marshal(prev)
		if _, err := tx.Exec(ctx, `UPDATE ext_changeset SET status = 'published', prev = $3, published_by = $4, published_at = now()
			WHERE id = $1 AND org_id = $2`, id, p.OrgID, pb, p.UserID); err != nil {
			return err
		}
		var keys []string
		for _, e := range prev {
			keys = append(keys, itemKey{e.Kind, e.Entity, e.Name}.String())
		}
		return x.A.Audit(ctx, tx, p, "ext.publish", "ext_changeset", id, "",
			map[string]any{"title": c.Title, "generation": gen + 1, "items": keys, "content_hash": c.ContentHash})
	})
	if err != nil {
		return nil, err
	}
	return x.Get(ctx, p, id)
}

// Rollback switches the items of the latest publication back to their previous versions (or
// deactivates them). Data stays: extension values in custom, runtime rows in ext_record.
func (x *Service) Rollback(ctx context.Context, p *auth.Principal, id string) (*ChangeSet, error) {
	if err := requireAdmin(p); err != nil {
		return nil, err
	}
	err := x.A.Tx(ctx, func(tx pgx.Tx) error {
		gen, err := orgGen(ctx, tx, p.OrgID, true)
		if err != nil {
			return err
		}
		c, err := x.load(ctx, tx, p, id)
		if err != nil {
			return err
		}
		if c.Status != "published" {
			return app.Fail("status", "只有已发布的变更集能回滚")
		}
		var latest string
		if err := tx.QueryRow(ctx, `SELECT id::text FROM ext_changeset WHERE org_id = $1 AND status = 'published'
			ORDER BY published_at DESC, id DESC LIMIT 1`, p.OrgID).Scan(&latest); err != nil {
			return err
		}
		if latest != id {
			return app.Fail("not_latest", "只能回滚最近一次发布；之后的变更集要先回滚")
		}
		var raw []byte
		if err := tx.QueryRow(ctx, `SELECT prev FROM ext_changeset WHERE id = $1`, id).Scan(&raw); err != nil {
			return err
		}
		var prev []prevEntry
		if err := json.Unmarshal(raw, &prev); err != nil {
			return err
		}
		active, err := activeIDs(ctx, tx, p.OrgID)
		if err != nil {
			return err
		}
		for _, e := range prev {
			if active[itemKey{e.Kind, e.Entity, e.Name}] != e.After {
				return app.Fail("dependency", "扩展项 "+itemKey{e.Kind, e.Entity, e.Name}.String()+" 在发布后又有变化，不能回滚")
			}
		}
		for i := len(prev) - 1; i >= 0; i-- {
			e := prev[i]
			if e.Before == "" {
				_, err = tx.Exec(ctx, `DELETE FROM ext_active WHERE org_id = $1 AND kind = $2 AND entity = $3 AND name = $4`,
					p.OrgID, e.Kind, e.Entity, e.Name)
			} else {
				_, err = tx.Exec(ctx, `INSERT INTO ext_active (org_id, kind, entity, name, item_id) VALUES ($1, $2, $3, $4, $5)
					ON CONFLICT (org_id, kind, entity, name) DO UPDATE SET item_id = EXCLUDED.item_id`,
					p.OrgID, e.Kind, e.Entity, e.Name, e.Before)
			}
			if err != nil {
				return err
			}
		}
		items, err := loadActive(ctx, tx, p.OrgID)
		if err != nil {
			return err
		}
		st, err := fromItems(items)
		if err != nil {
			return err
		}
		if ps := st.check(); len(ps) > 0 {
			return app.Fail("dependency", "回滚后扩展不一致，不能回滚："+ps[0].Error())
		}
		if _, err := tx.Exec(ctx, `UPDATE org SET ext_generation = ext_generation + 1 WHERE id = $1 AND ext_generation = $2`, p.OrgID, gen); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `UPDATE ext_changeset SET status = 'rolled_back', rolled_back_by = $3, rolled_back_at = now()
			WHERE id = $1 AND org_id = $2`, id, p.OrgID, p.UserID); err != nil {
			return err
		}
		return x.A.Audit(ctx, tx, p, "ext.rollback", "ext_changeset", id, "", map[string]any{"title": c.Title, "generation": gen + 1})
	})
	if err != nil {
		return nil, err
	}
	return x.Get(ctx, p, id)
}

// State is the organization's extension setting and its published items.
type State struct {
	Enabled    bool   `json:"enabled"`
	Generation int64  `json:"generation"`
	Items      []Item `json:"items"`
}

// GetState returns the setting and the active items.
func (x *Service) GetState(ctx context.Context, p *auth.Principal) (*State, error) {
	if err := requireAdmin(p); err != nil {
		return nil, err
	}
	s := &State{Items: []Item{}}
	if err := x.A.DB.QueryRow(ctx, `SELECT ext_enabled, ext_generation FROM org WHERE id = $1`, p.OrgID).Scan(&s.Enabled, &s.Generation); err != nil {
		return nil, err
	}
	items, err := loadActive(ctx, x.A.DB, p.OrgID)
	if err != nil {
		return nil, err
	}
	if items != nil {
		s.Items = items
	}
	return s, nil
}

// SetEnabled turns the organization's extensions on or off.
func (x *Service) SetEnabled(ctx context.Context, p *auth.Principal, on bool) (*State, error) {
	if err := requireAdmin(p); err != nil {
		return nil, err
	}
	err := x.A.Tx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE org SET ext_enabled = $2, ext_generation = ext_generation + 1 WHERE id = $1 AND ext_enabled <> $2`, p.OrgID, on)
		if err != nil || tag.RowsAffected() == 0 {
			return err
		}
		action := "ext.disable"
		if on {
			action = "ext.enable"
		}
		return x.A.Audit(ctx, tx, p, action, "org", p.OrgID, "", nil)
	})
	if err != nil {
		return nil, err
	}
	return x.GetState(ctx, p)
}
