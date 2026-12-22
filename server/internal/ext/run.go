package ext

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/meta"
)

// ReportNote marks every custom report.
const ReportNote = "自定义报表，非法定口径"

// ReportInfo is a published report the user can run.
type ReportInfo struct {
	Name    string   `json:"name"`
	Title   string   `json:"title"`
	TitleEN string   `json:"title_en,omitempty"`
	From    string   `json:"from"`
	Columns []Column `json:"columns"`
	Skill   string   `json:"skill,omitempty"`
}

// ReportResult is a run of a report.
type ReportResult struct {
	Name      string           `json:"name"`
	Title     string           `json:"title"`
	TitleEN   string           `json:"title_en,omitempty"`
	Columns   []Column         `json:"columns"`
	Rows      []map[string]any `json:"rows"`
	Truncated bool             `json:"truncated"`
	Note      string           `json:"note"`
	MS        int              `json:"ms"`
}

func (x *Service) env(p *auth.Principal, ent string, limit int) runEnv {
	e := runEnv{org: p.OrgID, sel: ent, now: x.A.Now(), loc: x.A.Loc, limit: limit}
	if !p.AllEnterprises() {
		e.ents = p.Enterprises
	}
	return e
}

func can(p *auth.Principal, perms []string) bool {
	for _, q := range perms {
		if !p.Can(q) {
			return false
		}
	}
	return true
}

// Reports lists the published reports the user may run.
func (x *Service) Reports(ctx context.Context, p *auth.Principal) ([]ReportInfo, error) {
	s, err := x.snapshot(ctx, p)
	if err != nil {
		return nil, err
	}
	out := []ReportInfo{}
	for _, r := range s.st.reports {
		c, err := s.st.buildReport(r, x.env(p, "", webRows))
		if err != nil || !can(p, c.perms) {
			continue
		}
		info := ReportInfo{Name: r.Name, Title: r.Title, TitleEN: r.TitleEN, From: r.From, Columns: c.cols}
		for _, k := range s.st.skills {
			if k.Report == r.Name {
				info.Skill = k.Name
			}
		}
		out = append(out, info)
	}
	return out, nil
}

// RunReport runs a published report in the user's data scope, narrowed to the enterprise
// chosen in the header.
func (x *Service) RunReport(ctx context.Context, p *auth.Principal, name, ent string) (*ReportResult, error) {
	s, err := x.snapshot(ctx, p)
	if err != nil {
		return nil, err
	}
	r := s.st.report(name)
	if r == nil {
		return nil, app.ErrNotFound
	}
	return x.run(ctx, p, s.st, r, ent, webRows)
}

func (x *Service) run(ctx context.Context, p *auth.Principal, st *state, r *ReportDef, ent string, limit int) (*ReportResult, error) {
	if ent != "" {
		if err := x.A.CheckEnterprise(ctx, p, ent); err != nil {
			return nil, err
		}
	}
	c, err := st.buildReport(r, x.env(p, ent, limit))
	if err != nil {
		return nil, app.Fail("report_compile", err.Error())
	}
	if !can(p, c.perms) {
		return nil, app.ErrForbidden
	}
	release, err := x.acquireRun(p.OrgID)
	if err != nil {
		return nil, err
	}
	defer release()
	start := time.Now()
	rows, truncated, err := x.query(ctx, c, limit)
	if err != nil {
		return nil, err
	}
	return &ReportResult{Name: r.Name, Title: r.Title, TitleEN: r.TitleEN, Columns: c.cols, Rows: rows, Truncated: truncated,
		Note: ReportNote, MS: int(time.Since(start).Milliseconds())}, nil
}

// readOnly runs fn in a read-only transaction with statement and lock timeouts set for this
// transaction only (never for the pooled connection).
func (x *Service) readOnly(ctx context.Context, fn func(pgx.Tx) error) error {
	return pgx.BeginTxFunc(ctx, x.A.DB, pgx.TxOptions{AccessMode: pgx.ReadOnly}, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SET LOCAL statement_timeout = '5s'`); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SET LOCAL lock_timeout = '1s'`); err != nil {
			return err
		}
		return fn(tx)
	})
}

// query runs a compiled report and returns at most limit rows.
func (x *Service) query(ctx context.Context, c *compiledReport, limit int) ([]map[string]any, bool, error) {
	out := []map[string]any{}
	truncated := false
	err := x.readOnly(ctx, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, c.sql, c.args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			if len(out) >= limit {
				truncated = true
				break
			}
			vals, err := rows.Values()
			if err != nil {
				return err
			}
			m := map[string]any{}
			for i, col := range c.cols {
				m[col.Key] = vals[c.pos[i]]
				if j, ok := c.ids[i]; ok {
					m[col.Key+"_id"] = vals[j]
				}
			}
			out = append(out, m)
		}
		return rows.Err()
	})
	if err != nil {
		if strings.Contains(err.Error(), "statement timeout") || strings.Contains(err.Error(), "canceling statement") {
			return nil, false, app.Fail("report_timeout", "报表运行超时（5 秒），请缩小范围或减少分组")
		}
		return nil, false, err
	}
	return out, truncated, nil
}

// explain logs the plan of a report for the operators (never shown to tenants: row estimates
// come from statistics of all organizations).
func (x *Service) explain(ctx context.Context, name string, c *compiledReport) {
	_ = x.readOnly(ctx, func(tx pgx.Tx) error {
		var plan string
		if err := tx.QueryRow(ctx, "EXPLAIN "+c.sql, c.args...).Scan(&plan); err == nil {
			x.A.Log.Debug("ext report plan", "report", name, "plan", plan)
		}
		return nil
	})
}

// Skill is a published report opened to the assistant and MCP clients.
type Skill struct {
	Name        string
	Title       string
	Description string
	Perms       []string
	Run         func(ctx context.Context, p *auth.Principal, ent string) (any, error)
}

// Skills lists the skills of the user's organization that the user may call. Descriptions are
// generated from the report's structure (names that match the name pattern and built-in labels),
// never from free text: they reach every user's assistant and external MCP clients.
func (x *Service) Skills(ctx context.Context, p *auth.Principal) ([]Skill, error) {
	s, err := x.snapshot(ctx, p)
	if err != nil {
		return nil, err
	}
	var out []Skill
	for _, k := range s.st.skills {
		r := s.st.report(k.Report)
		if r == nil {
			continue
		}
		c, err := s.st.buildReport(r, x.env(p, "", skillRows))
		if err != nil || !can(p, c.perms) {
			continue
		}
		st, rep := s.st, r
		out = append(out, Skill{Name: k.Name, Title: "自定义报表 " + r.Name, Description: skillDescription(st, r), Perms: c.perms,
			Run: func(ctx context.Context, p *auth.Principal, ent string) (any, error) {
				if !x.allowSkillCall(p.UserID) {
					return nil, app.Fail("skill_rate", "自定义技能调用太频繁（每分钟最多 30 次）")
				}
				res, err := x.run(ctx, p, st, rep, ent, skillRows)
				if err != nil {
					return nil, err
				}
				return map[string]any{"report": res.Name, "note": res.Note, "columns": res.Columns, "rows": res.Rows, "truncated": res.Truncated}, nil
			}})
	}
	return out, nil
}

// SkillByName finds a skill of the user's organization.
func (x *Service) SkillByName(ctx context.Context, p *auth.Principal, name string) (*Skill, error) {
	if !namePattern.MatchString(name) {
		return nil, nil
	}
	ks, err := x.Skills(ctx, p)
	if err != nil {
		return nil, err
	}
	for i := range ks {
		if ks[i].Name == name {
			return &ks[i], nil
		}
	}
	return nil, nil
}

func skillDescription(st *state, r *ReportDef) string {
	from := r.From
	if src := sources[r.From]; src != nil {
		if e, ok := meta.Get(src.entity); ok {
			from = e.Label
		}
	}
	var groups, measures []string
	for _, g := range r.GroupBy {
		groups = append(groups, g.Path)
	}
	for _, m := range r.Measures {
		switch m.Agg {
		case "count":
			measures = append(measures, "count")
		case "avg_days":
			measures = append(measures, fmt.Sprintf("avg_days(%s→%s)", m.From, m.To))
		default:
			measures = append(measures, fmt.Sprintf("%s(%s)", m.Agg, m.Field))
		}
	}
	g := "不分组"
	if len(groups) > 0 {
		g = "按 " + strings.Join(groups, "、") + " 分组"
	}
	return fmt.Sprintf("自定义报表 %s（%s，只读）：数据来自%s，%s，统计 %s。按页眉选定的企业或 enterprise 参数取数，最多返回 %d 行；结果列的含义见 columns。",
		r.Name, ReportNote, from, g, strings.Join(measures, "、"), skillRows)
}
