package ldar

import (
	"context"
	"strconv"
	"sync"
	"time"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
)

// Pulse returns the few counts the web shell keeps in view (top bar and status strip), polled
// every minute or two: overdue and soon-due repairs, this period's detection progress,
// instruments and calibration gases near their due dates, and mobile terminals that have not
// synced for a day. Each part is present only when the caller may read it; ent narrows the
// enterprise-scoped counts like the dashboard does.
func (s *Service) Pulse(ctx context.Context, p *auth.Principal, ent string) (map[string]any, error) {
	if !p.Can(auth.PermLedgerRead) {
		return nil, app.ErrForbidden
	}
	if ent != "" {
		if err := s.A.CheckEnterprise(ctx, p, ent); err != nil {
			return nil, err
		}
	}
	args := []any{}
	cond := scopeSQL(p, "t", &args)
	if ent != "" {
		args = append(args, ent)
		cond += " AND t.enterprise_id = $" + strconv.Itoa(len(args))
	}
	now := s.A.Now().In(s.A.Loc)
	today := now.Format("2006-01-02")
	n := len(args)
	ph := func(i int) string { return "$" + strconv.Itoa(n+i) }

	out := map[string]any{"as_of": now}
	var mu sync.Mutex
	var fns []func() error
	count := func(key, sql string, extra ...any) {
		fns = append(fns, func() error {
			var v int64
			if err := s.A.DB.QueryRow(ctx, sql, append(append([]any{}, args...), extra...)...).Scan(&v); err != nil {
				return err
			}
			mu.Lock()
			out[key] = v
			mu.Unlock()
			return nil
		})
	}
	// org-wide counts (instruments, gases, devices) take only the organisation
	orgCount := func(key, sql string, extra ...any) {
		fns = append(fns, func() error {
			var v int64
			if err := s.A.DB.QueryRow(ctx, sql, append([]any{p.OrgID}, extra...)...).Scan(&v); err != nil {
				return err
			}
			mu.Lock()
			out[key] = v
			mu.Unlock()
			return nil
		})
	}

	if p.Can(auth.PermDetectRead) {
		count("repairs_overdue", `SELECT count(*) FROM repair t WHERE `+cond+` AND t.status IN ('open', 'attempted') AND t.repair_due < `+ph(1), now)
		count("repairs_due_soon", `SELECT count(*) FROM repair t WHERE `+cond+` AND t.status IN ('open', 'attempted')
			AND t.repair_due >= `+ph(1)+` AND t.repair_due < `+ph(2), now, now.Add(72*time.Hour))
		count("tasks_overdue", `SELECT count(*) FROM detect_task t WHERE `+cond+` AND t.status IN ('open', 'in_progress') AND t.due_on < `+ph(1)+`::date`, today)
		// Detection progress of the released plans whose period covers today.
		fns = append(fns, func() error {
			var total, done, plans int64
			err := s.A.DB.QueryRow(ctx, `SELECT count(tp.*), count(tp.*) FILTER (WHERE tp.done), count(DISTINCT t.plan_id)
				FROM detect_task t JOIN detect_plan pl ON pl.id = t.plan_id JOIN task_point tp ON tp.task_id = t.id
				WHERE `+cond+` AND pl.status = 'released' AND `+ph(1)+`::date BETWEEN pl.starts_on AND pl.due_on AND t.status <> 'cancelled'`,
				append(append([]any{}, args...), today)...).Scan(&total, &done, &plans)
			if err != nil {
				return err
			}
			mu.Lock()
			out["period"] = map[string]int64{"total": total, "done": done, "plans": plans}
			mu.Unlock()
			return nil
		})
		orgCount("calibration_expired", `SELECT count(*) FROM instrument WHERE org_id = $1 AND status = 'in_service' AND calibration_due < $2::date`, today)
		orgCount("calibration_due", `SELECT count(*) FROM instrument WHERE org_id = $1 AND status = 'in_service'
			AND calibration_due >= $2::date AND calibration_due <= $2::date + 30`, today)
		orgCount("gas_expiring", `SELECT count(*) FROM calibration_gas WHERE org_id = $1 AND expires_on IS NOT NULL AND expires_on <= $2::date + 30`, today)
		orgCount("devices", `SELECT count(*) FROM device WHERE org_id = $1 AND NOT revoked`)
		orgCount("devices_stale", `SELECT count(*) FROM device WHERE org_id = $1 AND NOT revoked AND (last_seen_at IS NULL OR last_seen_at < $2)`, now.Add(-24*time.Hour))
	}
	if p.Can(auth.PermAIUse) || p.Can(auth.PermAIApprove) {
		count("ai_drafts", `SELECT count(*) FROM ai_draft t WHERE `+cond+` AND t.status = 'pending'`)
	}
	if err := app.Parallel(4, fns...); err != nil {
		return nil, err
	}
	return out, nil
}
