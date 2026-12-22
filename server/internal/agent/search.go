package agent

import (
	"context"
	"fmt"
	"strings"

	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/ldar"
)

// SearchItem is a command-bar result.
type SearchItem struct {
	Kind  string `json:"kind"` // group, point, task, repair
	Title string `json:"title"`
	Sub   string `json:"sub"`
	Path  string `json:"path"`
}

// Search finds groups, points, tasks and repairs by code or name for the command bar. It is
// plain SQL, so the command bar works without a model.
func (g *Agent) Search(ctx context.Context, p *auth.Principal, enterprise, q string) ([]SearchItem, error) {
	q = strings.TrimSpace(q)
	out := []SearchItem{}
	if len([]rune(q)) < 2 {
		return out, nil
	}
	c := Context{Enterprise: enterprise}
	if enterprise != "" {
		if err := g.A.CheckEnterprise(ctx, p, enterprise); err != nil {
			return nil, err
		}
	}
	like := "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(q) + "%"
	type spec struct {
		perm, alias, sql string
		kind             string
		row              func(m map[string]any) SearchItem
	}
	specs := []spec{
		{auth.PermLedgerRead, "g", `SELECT jsonb_build_object('id', g.id, 'code', g.code, 'tag', g.tag_no, 'unit', u.name) FROM point_group g JOIN unit u ON u.id = g.unit_id
			WHERE %s AND NOT g.archived AND (g.code ILIKE %s OR g.tag_no ILIKE %s OR g.locate_equipment ILIKE %s) ORDER BY g.code LIMIT 6`, "group",
			func(m map[string]any) SearchItem {
				return SearchItem{"group", fmt.Sprint(m["code"]), strings.TrimSpace(fmt.Sprint(m["unit"]) + " " + fmt.Sprint(m["tag"])), "/groups/" + fmt.Sprint(m["id"])}
			}},
		{auth.PermLedgerRead, "p", `SELECT jsonb_build_object('group_id', p.group_id, 'code', p.code, 'component', p.component) FROM point p
			WHERE %s AND NOT p.removed AND p.code ILIKE %s ORDER BY p.code LIMIT 6`, "point",
			func(m map[string]any) SearchItem {
				return SearchItem{"point", fmt.Sprint(m["code"]), fmt.Sprint(m["component"]), "/groups/" + fmt.Sprint(m["group_id"])}
			}},
		{auth.PermDetectRead, "t", `SELECT jsonb_build_object('id', t.id, 'name', t.name, 'due', t.due_on) FROM detect_task t
			WHERE %s AND t.name ILIKE %s ORDER BY t.due_on DESC LIMIT 4`, "task",
			func(m map[string]any) SearchItem {
				return SearchItem{"task", fmt.Sprint(m["name"]), fmt.Sprint(m["due"]), "/tasks/" + fmt.Sprint(m["id"])}
			}},
		{auth.PermDetectRead, "r", `SELECT jsonb_build_object('id', r.id, 'code', pt.code, 'status', r.status) FROM repair r JOIN point pt ON pt.id = r.point_id
			WHERE %s AND pt.code ILIKE %s ORDER BY r.found_at DESC LIMIT 4`, "repair",
			func(m map[string]any) SearchItem {
				return SearchItem{"repair", fmt.Sprint(m["code"]), fmt.Sprint(m["status"]), "/repairs/" + fmt.Sprint(m["id"])}
			}},
	}
	for _, sp := range specs {
		if !p.Can(sp.perm) {
			continue
		}
		args := []any{}
		cond := ldar.ScopeSQL(p, sp.alias, &args)
		if c.Enterprise != "" {
			cond += " AND " + sp.alias + ".enterprise_id = " + ph(&args, c.Enterprise)
		}
		x := ph(&args, like)
		sql := fmt.Sprintf(sp.sql, cond, x)
		if sp.kind == "group" {
			sql = fmt.Sprintf(sp.sql, cond, x, x, x)
		}
		rows, err := g.rows(ctx, sql, args...)
		if err != nil {
			return nil, err
		}
		for _, m := range rows {
			out = append(out, sp.row(m))
		}
	}
	return out, nil
}
