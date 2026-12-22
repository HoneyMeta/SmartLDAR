package ldar

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
)

// scopeSQL returns a condition limiting rows of alias t to the enterprises the principal sees.
// ScopeSQL is the data-scope condition (organisation and, for restricted users, enterprises)
// on alias.enterprise_id, for packages that write their own queries.
func ScopeSQL(p *auth.Principal, alias string, args *[]any) string { return scopeSQL(p, alias, args) }

func scopeSQL(p *auth.Principal, alias string, args *[]any) string {
	*args = append(*args, p.OrgID)
	cond := alias + ".enterprise_id IN (SELECT id FROM enterprise WHERE org_id = $" + strconv.Itoa(len(*args)) + ")"
	if !p.AllEnterprises() {
		*args = append(*args, p.Enterprises)
		cond += " AND " + alias + ".enterprise_id = ANY($" + strconv.Itoa(len(*args)) + "::uuid[])"
	}
	return cond
}

// MyTasks lists the open tasks assigned to the caller (or unassigned) with progress, for the
// mobile app.
func (s *Service) MyTasks(ctx context.Context, p *auth.Principal) ([]json.RawMessage, error) {
	if !p.Can(auth.PermDetectRead) {
		return nil, app.ErrForbidden
	}
	args := []any{}
	cond := scopeSQL(p, "t", &args)
	args = append(args, p.UserID)
	return jsonRows(ctx, s.A.DB, `SELECT to_jsonb(t) || jsonb_build_object(
			'enterprise', e.name, 'unit', u.code || ' ' || u.name, 'plan', pl.name,
			'points', (SELECT count(*) FROM task_point tp WHERE tp.task_id = t.id),
			'done', (SELECT count(DISTINCT d.point_id) FROM detection d WHERE d.task_id = t.id AND NOT d.voided))
		FROM detect_task t JOIN enterprise e ON e.id = t.enterprise_id JOIN detect_plan pl ON pl.id = t.plan_id LEFT JOIN unit u ON u.id = t.unit_id
		WHERE `+cond+` AND t.status IN ('open', 'in_progress') AND (cardinality(t.assignees) = 0 OR $`+strconv.Itoa(len(args))+`::uuid = ANY(t.assignees))
		ORDER BY t.due_on, t.name`, args...)
}

// RepairDetail returns a repair with its leak record, actions and re-tests.
func (s *Service) RepairDetail(ctx context.Context, p *auth.Principal, id string) (map[string]any, error) {
	if !p.Can(auth.PermDetectRead) {
		return nil, app.ErrForbidden
	}
	if _, err := s.A.EnterpriseOf(ctx, s.A.DB, p, "repair", id); err != nil {
		return nil, err
	}
	var r json.RawMessage
	if err := s.A.DB.QueryRow(ctx, `SELECT to_jsonb(r) || jsonb_build_object('point_code', pt.code, 'component', pt.component, 'medium', pt.medium,
			'group_id', pt.group_id, 'unit', u.code || ' ' || u.name,
			'leak', (SELECT jsonb_build_object('id', d.id, 'sv', d.sv, 'threshold', d.leak_threshold, 'started_at', d.started_at, 'detector', d.detector_name, 'rule_ref', d.rule_ref)
				FROM detection d WHERE d.id = r.detection_id))
		FROM repair r JOIN point pt ON pt.id = r.point_id JOIN unit u ON u.id = pt.unit_id WHERE r.id = $1`, id).Scan(&r); err != nil {
		return nil, err
	}
	actions, err := jsonRows(ctx, s.A.DB, `SELECT to_jsonb(a) FROM repair_action a WHERE a.repair_id = $1 ORDER BY a.at`, id)
	if err != nil {
		return nil, err
	}
	retests, err := jsonRows(ctx, s.A.DB, `SELECT jsonb_build_object('id', d.id, 'sv', d.sv, 'is_leak', d.is_leak, 'started_at', d.started_at, 'detector', d.detector_name, 'voided', d.voided)
		FROM detection d WHERE d.repair_id = $1 AND d.kind = 'retest' ORDER BY d.started_at`, id)
	if err != nil {
		return nil, err
	}
	return map[string]any{"repair": r, "actions": actions, "retests": retests}, nil
}

// OverrideInput accepts or rejects a self-check finding for a point after review.
type OverrideInput struct {
	PointID  string `json:"point_id"`
	Year     int    `json:"year"`
	Rule     string `json:"rule"`
	Decision string `json:"decision"`
	Reason   string `json:"reason"`
}

// AddOverride records a reviewer's decision on a self-check finding. The finding stays in the
// report together with the decision, the reviewer and the reason.
func (s *Service) AddOverride(ctx context.Context, p *auth.Principal, in OverrideInput) (string, error) {
	if !p.Can(auth.PermQCReview) {
		return "", app.ErrForbidden
	}
	if in.Decision != "accept" && in.Decision != "reject" {
		return "", app.Fail("decision", "决定只能是 accept 或 reject")
	}
	if strings.TrimSpace(in.Reason) == "" {
		return "", app.Fail("reason", "须说明理由")
	}
	if !strings.HasPrefix(in.Rule, "C") || len(in.Rule) > 4 {
		return "", app.Fail("rule", "规则编号无效")
	}
	ent, err := s.A.EnterpriseOf(ctx, s.A.DB, p, "point", in.PointID)
	if err != nil {
		return "", err
	}
	id := app.NewID()
	err = s.A.Tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO check_override(id, enterprise_id, point_id, year, rule, decision, reason, by_user) VALUES ($1,$2,$3,$4,$5,$6,$7,$8)`,
			id, ent, in.PointID, in.Year, in.Rule, in.Decision, in.Reason, p.UserID); err != nil {
			return err
		}
		return s.A.Audit(ctx, tx, p, "override", "point", in.PointID, ent, in)
	})
	return id, err
}

// Dashboard returns the headline figures for the enterprises the caller sees, or one enterprise.
func (s *Service) Dashboard(ctx context.Context, p *auth.Principal, ent string) (map[string]any, error) {
	if !p.Can(auth.PermLedgerRead) {
		return nil, app.ErrForbidden
	}
	if ent != "" {
		if err := s.A.CheckEnterprise(ctx, p, ent); err != nil {
			return nil, err
		}
	}
	// The enterprises in scope, resolved once: the statistics then filter with = ANY on an array
	// instead of a sub-select evaluated for every detection.
	sargs := []any{}
	scond := scopeSQL(p, "t", &sargs)
	if ent != "" {
		sargs = append(sargs, ent)
		scond += " AND t.enterprise_id = $" + strconv.Itoa(len(sargs))
	}
	var ids []string
	if err := s.A.DB.QueryRow(ctx, `SELECT coalesce(array_agg(t.id::text), '{}') FROM enterprise t WHERE `+strings.ReplaceAll(scond, "t.enterprise_id", "t.id"), sargs...).Scan(&ids); err != nil {
		return nil, err
	}
	args := []any{ids}
	cond := "t.enterprise_id = ANY($1::uuid[])"
	now := s.A.Now().In(s.A.Loc)
	y0 := time.Date(now.Year(), 1, 1, 0, 0, 0, 0, s.A.Loc)
	m0 := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, s.A.Loc)
	out := map[string]any{"as_of": now, "year": now.Year()}
	k := len(args)
	q := []struct {
		key, sql string
		extra    []any
	}{
		{"units", `SELECT count(*) FROM unit t WHERE ` + cond + ` AND NOT t.archived`, nil},
		{"groups", `SELECT count(*) FROM point_group t WHERE ` + cond + ` AND NOT t.archived`, nil},
		{"points", `SELECT count(*) FROM point t WHERE ` + cond + ` AND NOT t.removed AND t.controlled`, nil},
		{"inaccessible", `SELECT count(*) FROM point t WHERE ` + cond + ` AND NOT t.removed AND t.controlled AND NOT t.accessible`, nil},
		{"repairs_open", `SELECT count(*) FROM repair t WHERE ` + cond + ` AND t.status IN ('open', 'attempted', 'delayed')`, nil},
		{"repairs_overdue", `SELECT count(*) FROM repair t WHERE ` + cond + ` AND t.status IN ('open', 'attempted') AND t.repair_due < $` + strconv.Itoa(k+1), []any{now}},
		{"delays_pending", `SELECT count(*) FROM repair t WHERE ` + cond + ` AND t.delay_status = 'requested'`, nil},
		{"tasks_open", `SELECT count(*) FROM detect_task t WHERE ` + cond + ` AND t.status IN ('open', 'in_progress')`, nil},
		{"tasks_overdue", `SELECT count(*) FROM detect_task t WHERE ` + cond + ` AND t.status IN ('open', 'in_progress') AND t.due_on < $` + strconv.Itoa(k+1), []any{now.Format("2006-01-02")}},
		{"ai_drafts", `SELECT count(*) FROM ai_draft t WHERE ` + cond + ` AND t.status = 'pending'`, nil},
	}
	out["enterprises"] = int64(len(ids))
	// The queries are independent: run them side by side (at most 4 connections).
	var mu sync.Mutex
	var fns []func() error
	run := func(f func() error) { fns = append(fns, f) }
	set := func(key string, v any) {
		mu.Lock()
		out[key] = v
		mu.Unlock()
	}
	for _, x := range q {
		run(func() error {
			var n int64
			if err := s.A.DB.QueryRow(ctx, x.sql, append(append([]any{}, args...), x.extra...)...).Scan(&n); err != nil {
				return err
			}
			set(x.key, n)
			return nil
		})
	}
	// Detections by month over two years, one index range per month (index-only on
	// detection_stats; the last month also takes later records); the year's and the month's
	// counts are sums of it.
	run(func() error {
		rows, err := s.A.DB.Query(ctx, `SELECT to_char(m, 'YYYY-MM'), c.n, c.l
			FROM generate_series($2::timestamp, $3::timestamp, interval '1 month') m,
			LATERAL (SELECT count(*) AS n, count(*) FILTER (WHERE t.is_leak AND t.kind <> 'retest') AS l FROM detection t
				WHERE `+cond+` AND NOT t.voided AND t.started_at >= (m AT TIME ZONE $4)
					AND t.started_at < (CASE WHEN m = $3::timestamp THEN 'infinity' ELSE (m + interval '1 month') AT TIME ZONE $4 END)) c
			WHERE c.n > 0 ORDER BY m`, ids, y0.AddDate(-1, 0, 0).Format("2006-01-02"), m0.Format("2006-01-02"), s.A.Loc.String())
		if err != nil {
			return err
		}
		defer rows.Close()
		monthly := []map[string]any{}
		var year, month, leaks int64
		yk, mk := y0.Format("2006-01"), m0.Format("2006-01")
		for rows.Next() {
			var m string
			var n, l int64
			if err := rows.Scan(&m, &n, &l); err != nil {
				return err
			}
			monthly = append(monthly, map[string]any{"month": m, "detections": n, "leaks": l})
			if m >= yk {
				year += n
				leaks += l
			}
			if m >= mk {
				month += n
			}
		}
		if err := rows.Err(); err != nil {
			return err
		}
		set("monthly", monthly)
		set("detections_year", year)
		set("detections_month", month)
		set("leaks_year", leaks)
		if year > 0 {
			set("leak_rate_year", float64(leaks)/float64(year))
		}
		return nil
	})
	// This year's emissions: the latest run of each enterprise (provisional or annual).
	run(func() error {
		var kg float64
		var n int64
		var asOf *time.Time
		err := s.A.DB.QueryRow(ctx, `SELECT coalesce(sum((r.totals->>'total_kg')::float8), 0), count(*), max(r.as_of)
			FROM (SELECT DISTINCT ON (t.enterprise_id) t.totals, t.as_of FROM emission_run t WHERE `+cond+` AND t.year = $2
				ORDER BY t.enterprise_id, t.as_of DESC, t.created_at DESC) r`, ids, now.Year()).Scan(&kg, &n, &asOf)
		if err != nil {
			return err
		}
		if n > 0 {
			set("emission_year", map[string]any{"kg": kg, "enterprises": n, "as_of": asOf})
		}
		return nil
	})
	run(func() error {
		byComp, err := jsonRows(ctx, s.A.DB, `SELECT jsonb_build_object('component', t.component, 'count', count(*))
			FROM point t WHERE `+cond+` AND NOT t.removed AND t.controlled GROUP BY t.component ORDER BY count(*) DESC`, args...)
		if err == nil {
			set("by_component", byComp)
		}
		return err
	})
	run(func() error {
		due, err := jsonRows(ctx, s.A.DB, `SELECT jsonb_build_object('id', t.id, 'point_code', pt.code, 'status', t.status, 'repair_due', t.repair_due, 'found_at', t.found_at)
			FROM repair t JOIN point pt ON pt.id = t.point_id WHERE `+cond+` AND t.status IN ('open', 'attempted') ORDER BY t.repair_due LIMIT 10`, args...)
		if err == nil {
			set("repairs_due", due)
		}
		return err
	})
	if err := app.Parallel(4, fns...); err != nil {
		return nil, err
	}
	return out, nil
}

// RunDetail returns an emission run with its parameter snapshot and the points that emit most.
func (s *Service) RunDetail(ctx context.Context, p *auth.Principal, runID string) (map[string]any, error) {
	if !p.Can(auth.PermDetectRead) {
		return nil, app.ErrForbidden
	}
	if _, err := s.A.EnterpriseOf(ctx, s.A.DB, p, "emission_run", runID); err != nil {
		return nil, err
	}
	var run json.RawMessage
	if err := s.A.DB.QueryRow(ctx, `SELECT to_jsonb(r) || jsonb_build_object('enterprise', e.name, 'created_by_name', (SELECT display_name FROM app_user WHERE id = r.created_by))
		FROM emission_run r JOIN enterprise e ON e.id = r.enterprise_id WHERE r.id = $1`, runID).Scan(&run); err != nil {
		return nil, err
	}
	top, err := jsonRows(ctx, s.A.DB, `SELECT jsonb_build_object('point_id', ep.point_id, 'code', pt.code, 'component', pt.component, 'medium', pt.medium,
			'category', ep.category, 'kg', ep.kg, 'hours', ep.hours, 'notes', ep.notes, 'group_id', pt.group_id)
		FROM emission_point ep JOIN point pt ON pt.id = ep.point_id WHERE ep.run_id = $1 ORDER BY ep.kg DESC LIMIT 50`, runID)
	if err != nil {
		return nil, err
	}
	byComp, err := jsonRows(ctx, s.A.DB, `SELECT jsonb_build_object('component', component, 'kg', kg, 'points', n) FROM (
			SELECT pt.component, sum(ep.kg) AS kg, count(*) AS n FROM emission_point ep JOIN point pt ON pt.id = ep.point_id
			WHERE ep.run_id = $1 GROUP BY pt.component) x ORDER BY kg DESC`, runID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"run": run, "top": top, "by_component": byComp}, nil
}
