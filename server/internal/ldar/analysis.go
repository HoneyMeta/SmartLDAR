package ldar

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
)

// LeakCount are instrument detections (periodic, initial and non-routine: the kinds of HJ 1230
// 表 D.3) and the leaks among them.
type LeakCount struct {
	Detected int `json:"detected"`
	Leaks    int `json:"leaks"`
	Severe   int `json:"severe"` // ≥ 10000 μmol/mol
}

func (c *LeakCount) add(o LeakCount) {
	c.Detected += o.Detected
	c.Leaks += o.Leaks
	c.Severe += o.Severe
}

// LeakGroup is one bar of the analysis: a quarter, a component type or a unit.
type LeakGroup struct {
	Key        string `json:"key"`
	Name       string `json:"name,omitempty"`
	Enterprise string `json:"enterprise,omitempty"`
	LeakCount
	Repeat int `json:"repeat"` // points that leaked again after a repair
}

// RepairStats says how the leaks found in the period were dealt with. Every leak is counted in
// exactly one of InTime, Late, LateDelayed, Open, Overdue and Delayed.
type RepairStats struct {
	Total       int      `json:"total"`
	InTime      int      `json:"in_time"`      // closed, repaired within the time limit
	Late        int      `json:"late"`         // closed, repaired after the time limit
	LateDelayed int      `json:"late_delayed"` // closed after the time limit under an approved delay
	Open        int      `json:"open"`         // waiting, still within the time limit
	Overdue     int      `json:"overdue"`      // waiting, past the time limit
	Delayed     int      `json:"delayed"`      // waiting under an approved delay
	MedianDays  *float64 `json:"median_days"`  // from the detection to the repair, closed ones
}

// RepairMethod is a way of repairing and whether it held.
type RepairMethod struct {
	Method  string `json:"method"`
	Closed  int    `json:"closed"`
	Checked int    `json:"checked"` // looked at again since: detected, or found leaking by eye
	Again   int    `json:"again"`   // leaked again since
}

// LeakAnalysis is the answer of AnalyseLeaks.
type LeakAnalysis struct {
	From       time.Time         `json:"from"`
	To         time.Time         `json:"to"`
	Total      LeakCount         `json:"total"`
	Quarters   []LeakGroup       `json:"quarters"`
	Components []LeakGroup       `json:"components"`
	Units      []LeakGroup       `json:"units"`
	Repairs    RepairStats       `json:"repairs"`
	Methods    []RepairMethod    `json:"methods"`
	Repeats    []json.RawMessage `json:"repeats"` // the points that leaked most often, at most 50
	RepeatN    int               `json:"repeat_total"`
}

// AnalyseLeaks looks back over a number of years (1 to 5) that end with the current quarter:
// where the leaks are, which points leak again after a repair, and how well repairs go. It only
// reads. ent may be empty for every enterprise the caller sees.
func (s *Service) AnalyseLeaks(ctx context.Context, p *auth.Principal, ent string, years int) (*LeakAnalysis, error) {
	if !p.Can(auth.PermDetectRead) {
		return nil, app.ErrForbidden
	}
	if years < 1 || years > 5 {
		return nil, app.Fail("years", "统计期应在 1～5 年之间")
	}
	args := []any{}
	cond := scopeSQL(p, "t", &args)
	if ent != "" {
		if err := s.A.CheckEnterprise(ctx, p, ent); err != nil {
			return nil, err
		}
		args = append(args, ent)
		cond += fmt.Sprintf(" AND t.enterprise_id = $%d", len(args))
	}
	var ids []string
	if err := s.A.DB.QueryRow(ctx, `SELECT coalesce(array_agg(t.id::text), '{}') FROM enterprise t WHERE `+strings.ReplaceAll(cond, "t.enterprise_id", "t.id"), args...).Scan(&ids); err != nil {
		return nil, err
	}

	now := s.A.Now().In(s.A.Loc)
	first := time.Date(now.Year(), (now.Month()-1)/3*3+1, 1, 0, 0, 0, 0, s.A.Loc).AddDate(0, 3-12*years, 0)
	out := &LeakAnalysis{From: first, To: now, Quarters: []LeakGroup{}, Components: []LeakGroup{}, Units: []LeakGroup{}, Methods: []RepairMethod{}}
	var starts []time.Time
	for q := first; q.Before(now); q = q.AddDate(0, 3, 0) {
		starts = append(starts, q)
		out.Quarters = append(out.Quarters, LeakGroup{Key: fmt.Sprintf("%dQ%d", q.Year(), (int(q.Month())+2)/3)})
	}

	const (
		leaks = `r.enterprise_id = ANY($1::uuid[]) AND r.status <> 'cancelled' AND r.found_at >= $2 AND r.found_at <= $3`
		found = `t.method = 'instrument' AND t.kind IN ('periodic', 'initial', 'nonroutine') AND NOT t.voided`
	)
	comps, units, repeatUnits := map[string]*LeakCount{}, map[string]*LeakCount{}, map[string]int{}
	repeatComps := map[string]int{}
	names := map[string][2]string{}
	// One pass over the detections of the period, by quarter, unit and component: read from the
	// index detection_stats, a year at a time and the years side by side.
	var mu sync.Mutex
	at := func(m map[string]*LeakCount, k string) *LeakCount {
		if m[k] == nil {
			m[k] = &LeakCount{}
		}
		return m[k]
	}
	count := func(from, to time.Time) func() error {
		return func() error {
			rows, err := s.A.DB.Query(ctx, `SELECT width_bucket(t.started_at, $4::timestamptz[]), p.unit_id::text, p.component,
					count(*), count(*) FILTER (WHERE t.is_leak), count(*) FILTER (WHERE t.is_leak AND t.sv >= 10000)
				FROM detection t JOIN point p ON p.id = t.point_id
				WHERE t.enterprise_id = ANY($1::uuid[]) AND t.started_at >= $2 AND t.started_at < $3 AND `+found+` GROUP BY 1, p.unit_id, p.component`, ids, from, to, starts)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var q int
				var u, c string
				var n LeakCount
				if err := rows.Scan(&q, &u, &c, &n.Detected, &n.Leaks, &n.Severe); err != nil {
					return err
				}
				mu.Lock()
				out.Total.add(n)
				out.Quarters[q-1].add(n)
				at(units, u).add(n)
				at(comps, c).add(n)
				mu.Unlock()
			}
			return rows.Err()
		}
	}
	var work []func() error
	for y := 0; y < years; y++ {
		to := first.AddDate(y+1, 0, 0)
		if to.After(now) {
			to = now
		}
		work = append(work, count(first.AddDate(y, 0, 0), to))
	}
	work = append(work,
		func() error {
			rows, err := s.A.DB.Query(ctx, `SELECT u.id::text, u.code || ' ' || u.name, e.name FROM unit u JOIN enterprise e ON e.id = u.enterprise_id WHERE u.enterprise_id = ANY($1::uuid[])`, ids)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var id, name, e string
				if err := rows.Scan(&id, &name, &e); err != nil {
					return err
				}
				names[id] = [2]string{name, e}
			}
			return rows.Err()
		},
		func() error {
			r := &out.Repairs
			return s.A.DB.QueryRow(ctx, `SELECT count(*),
					count(*) FILTER (WHERE r.status = 'closed' AND r.repaired_at <= r.repair_due),
					count(*) FILTER (WHERE r.status = 'closed' AND r.repaired_at > r.repair_due AND NOT r.delayed),
					count(*) FILTER (WHERE r.status = 'closed' AND r.repaired_at > r.repair_due AND r.delayed),
					count(*) FILTER (WHERE r.status <> 'closed' AND NOT r.delayed AND r.repair_due >= $3),
					count(*) FILTER (WHERE r.status <> 'closed' AND NOT r.delayed AND r.repair_due < $3),
					count(*) FILTER (WHERE r.status <> 'closed' AND r.delayed),
					percentile_cont(0.5) WITHIN GROUP (ORDER BY extract(epoch FROM r.repaired_at - r.found_at) / 86400.0) FILTER (WHERE r.status = 'closed')
				FROM repair r WHERE `+leaks, ids, first, now).Scan(&r.Total, &r.InTime, &r.Late, &r.LateDelayed, &r.Open, &r.Overdue, &r.Delayed, &r.MedianDays)
		},
		// Points still in service with more than one leak of their own: while a repair is open,
		// further leak readings belong to it, so each repair is a new leak after a passed re-test.
		func() error {
			rows, err := s.A.DB.Query(ctx, `SELECT p.unit_id::text, p.component, count(*) FROM
					(SELECT r.point_id FROM repair r WHERE `+leaks+` GROUP BY 1 HAVING count(*) > 1) x JOIN point p ON p.id = x.point_id
				WHERE NOT p.removed GROUP BY 1, 2`, ids, first, now)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var u, c string
				var n int
				if err := rows.Scan(&u, &c, &n); err != nil {
					return err
				}
				repeatUnits[u] += n
				repeatComps[c] += n
				out.RepeatN += n
			}
			return rows.Err()
		},
		func() (err error) {
			out.Repeats, err = jsonRows(ctx, s.A.DB, `WITH x AS (
					SELECT r.point_id, count(*) AS n, min(r.found_at) AS first_at, max(r.found_at) AS last_at, max(d.sv) AS max_sv,
						bool_or(r.status <> 'closed') AS open
					FROM repair r JOIN detection d ON d.id = r.detection_id JOIN point p ON p.id = r.point_id
					WHERE `+leaks+` AND NOT p.removed GROUP BY 1 HAVING count(*) > 1 ORDER BY n DESC, last_at DESC, r.point_id LIMIT 50),
				a AS (SELECT DISTINCT ON (r.point_id) r.point_id, a.method FROM x JOIN repair r ON r.point_id = x.point_id JOIN repair_action a ON a.repair_id = r.id
					WHERE r.status <> 'cancelled' ORDER BY r.point_id, a.substantive DESC, a.at DESC)
				SELECT jsonb_build_object('point_id', p.id, 'code', p.code, 'group_id', p.group_id, 'unit', u.code || ' ' || u.name, 'enterprise', e.name,
					'component', p.component, 'medium', p.medium, 'leaks', x.n, 'first_at', x.first_at, 'last_at', x.last_at, 'max_sv', x.max_sv,
					'open', x.open, 'last_method', coalesce(a.method, ''))
				FROM x JOIN point p ON p.id = x.point_id JOIN unit u ON u.id = p.unit_id JOIN enterprise e ON e.id = p.enterprise_id LEFT JOIN a ON a.point_id = x.point_id
				ORDER BY x.n DESC, x.last_at DESC, x.point_id`, ids, first, now)
			return err
		},
		// Does the repair hold? Only points detected again since say anything about that.
		func() error {
			rows, err := s.A.DB.Query(ctx, `SELECT btrim(a.method), count(*),
					count(*) FILTER (WHERE x.again OR EXISTS (SELECT 1 FROM detection t WHERE t.point_id = r.point_id AND t.started_at > r.closed_at AND `+found+`)),
					count(*) FILTER (WHERE x.again)
				FROM repair r JOIN (SELECT DISTINCT ON (repair_id) repair_id, method FROM repair_action WHERE substantive ORDER BY repair_id, at DESC) a ON a.repair_id = r.id
				CROSS JOIN LATERAL (SELECT EXISTS (SELECT 1 FROM repair n WHERE n.point_id = r.point_id AND n.found_at > r.closed_at AND n.status <> 'cancelled') AS again) x
				WHERE `+leaks+` AND r.status = 'closed' AND r.closed_at IS NOT NULL GROUP BY 1 ORDER BY 2 DESC, 1 LIMIT 12`, ids, first, now)
			if err != nil {
				return err
			}
			defer rows.Close()
			for rows.Next() {
				var m RepairMethod
				if err := rows.Scan(&m.Method, &m.Closed, &m.Checked, &m.Again); err != nil {
					return err
				}
				out.Methods = append(out.Methods, m)
			}
			return rows.Err()
		},
	)
	if err := app.Parallel(5, work...); err != nil {
		return nil, err
	}
	for _, c := range Components {
		if n := comps[c]; n != nil || repeatComps[c] > 0 {
			g := LeakGroup{Key: c, Repeat: repeatComps[c]}
			if n != nil {
				g.LeakCount = *n
			}
			out.Components = append(out.Components, g)
		}
	}
	for id, nm := range names {
		if n := units[id]; n != nil || repeatUnits[id] > 0 {
			g := LeakGroup{Key: id, Name: nm[0], Enterprise: nm[1], Repeat: repeatUnits[id]}
			if n != nil {
				g.LeakCount = *n
			}
			out.Units = append(out.Units, g)
		}
	}
	sort.Slice(out.Units, func(i, j int) bool {
		a, b := out.Units[i], out.Units[j]
		if a.Leaks != b.Leaks {
			return a.Leaks > b.Leaks
		}
		return a.Enterprise+a.Name+a.Key < b.Enterprise+b.Name+b.Key
	})
	return out, nil
}
