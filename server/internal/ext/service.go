package ext

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"golang.org/x/sync/singleflight"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/meta"
)

// Service is the extensions of all organizations.
type Service struct {
	A     *app.App
	Store *meta.Store

	mu     sync.Mutex
	snaps  map[string]*snapshot // organization -> latest snapshot
	sf     singleflight.Group
	static *snapshot

	trials map[string]bool // organizations with a trial running
	runs   map[string]int  // organization -> reports running
	calls  map[string][]time.Time
}

// New returns the service.
func New(a *app.App, st *meta.Store) *Service {
	return &Service{A: a, Store: st, snaps: map[string]*snapshot{}, trials: map[string]bool{}, runs: map[string]int{},
		calls: map[string][]time.Time{}, static: &snapshot{st: newState(), cat: meta.Static()}}
}

// snapshot is the immutable extension state of an organization at one generation.
type snapshot struct {
	gen     int64
	version string
	st      *state
	cat     *meta.Catalog
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// loadActive returns the active items of an organization, in order of first publication.
func loadActive(ctx context.Context, q querier, org string) ([]Item, error) {
	rows, err := q.Query(ctx, `SELECT i.id::text, i.kind, i.entity, i.name, i.version, i.def
		FROM ext_active a JOIN ext_item i ON i.id = a.item_id
		WHERE a.org_id = $1
		ORDER BY (SELECT j.id FROM ext_item j WHERE j.org_id = i.org_id AND j.kind = i.kind AND j.entity = i.entity AND j.name = i.name
			ORDER BY j.version LIMIT 1)`, org)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Item
	for rows.Next() {
		var it Item
		if err := rows.Scan(&it.ID, &it.Kind, &it.Entity, &it.Name, &it.Version, &it.Def); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// loadTombstones returns the latest definition of every item the organization ever published.
func loadTombstones(ctx context.Context, q querier, org string) (map[itemKey]json.RawMessage, error) {
	rows, err := q.Query(ctx, `SELECT DISTINCT ON (kind, entity, name) kind, entity, name, def FROM ext_item
		WHERE org_id = $1 ORDER BY kind, entity, name, version DESC`, org)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[itemKey]json.RawMessage{}
	for rows.Next() {
		var k itemKey
		var def json.RawMessage
		if err := rows.Scan(&k.Kind, &k.Entity, &k.Name, &def); err != nil {
			return nil, err
		}
		out[k] = def
	}
	return out, rows.Err()
}

// base reads, in one snapshot, an organization's generation, active items and tombstones.
func (x *Service) base(ctx context.Context, org string) (int64, []Item, map[itemKey]json.RawMessage, error) {
	var gen int64
	var items []Item
	var tomb map[itemKey]json.RawMessage
	err := pgx.BeginTxFunc(ctx, x.A.DB, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT ext_generation FROM org WHERE id = $1`, org).Scan(&gen); err != nil {
			return err
		}
		var err error
		if items, err = loadActive(ctx, tx, org); err != nil {
			return err
		}
		tomb, err = loadTombstones(ctx, tx, org)
		return err
	})
	return gen, items, tomb, err
}

// snapshot returns the extension state the principal works with: the static one when the
// organization has extensions turned off.
func (x *Service) snapshot(ctx context.Context, p *auth.Principal) (*snapshot, error) {
	if p == nil || !p.ExtOn {
		return x.static, nil
	}
	x.mu.Lock()
	s := x.snaps[p.OrgID]
	x.mu.Unlock()
	if s != nil && s.gen == p.ExtGen && s.version == app.Version {
		return s, nil
	}
	v, err, _ := x.sf.Do(fmt.Sprintf("%s:%d", p.OrgID, p.ExtGen), func() (any, error) {
		gen, items, _, err := x.base(ctx, p.OrgID)
		if err != nil {
			return nil, err
		}
		st, err := fromItems(items)
		if err != nil {
			return nil, err
		}
		if ps := st.check(); len(ps) > 0 {
			x.A.Log.Warn("published extensions no longer check", "org", p.OrgID, "problems", len(ps), "first", ps[0].Error())
		}
		s := &snapshot{gen: gen, version: app.Version, st: st, cat: st.catalog(true)}
		x.mu.Lock()
		if old := x.snaps[p.OrgID]; old == nil || old.gen <= gen {
			x.snaps[p.OrgID] = s
		}
		x.mu.Unlock()
		return s, nil
	})
	if err != nil {
		return nil, err
	}
	return v.(*snapshot), nil
}

// Catalog returns the entities the principal's organization sees.
func (x *Service) Catalog(ctx context.Context, p *auth.Principal) (*meta.Catalog, error) {
	s, err := x.snapshot(ctx, p)
	if err != nil {
		return nil, err
	}
	return s.cat, nil
}

// acquireTrial allows one trial per organization and two in all.
func (x *Service) acquireTrial(org string) (func(), error) {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.trials[org] {
		return nil, app.Fail("trial_busy", "本单位已有一个试运行在进行，请稍后再试")
	}
	if len(x.trials) >= 2 {
		return nil, app.Fail("trial_busy", "试运行繁忙，请稍后再试")
	}
	x.trials[org] = true
	return func() {
		x.mu.Lock()
		delete(x.trials, org)
		x.mu.Unlock()
	}, nil
}

// acquireRun allows two report runs per organization at a time.
func (x *Service) acquireRun(org string) (func(), error) {
	x.mu.Lock()
	defer x.mu.Unlock()
	if x.runs[org] >= 2 {
		return nil, app.Fail("report_busy", "本单位同时运行的报表已达上限，请稍后再试")
	}
	x.runs[org]++
	return func() {
		x.mu.Lock()
		x.runs[org]--
		if x.runs[org] <= 0 {
			delete(x.runs, org)
		}
		x.mu.Unlock()
	}, nil
}

// allowSkillCall allows 30 skill calls per user per minute.
func (x *Service) allowSkillCall(user string) bool {
	x.mu.Lock()
	defer x.mu.Unlock()
	now := time.Now()
	var keep []time.Time
	for _, t := range x.calls[user] {
		if now.Sub(t) < time.Minute {
			keep = append(keep, t)
		}
	}
	if len(keep) >= 30 {
		x.calls[user] = keep
		return false
	}
	x.calls[user] = append(keep, now)
	return true
}
