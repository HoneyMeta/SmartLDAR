package ext

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/HoneyMeta/SmartLDAR/server/internal/meta"
)

// A report is compiled into one parameterized SQL statement:
//
//	SELECT <groups>, <measures> FROM <table> a0 LEFT JOIN … WHERE <scope a0> AND <fixed> AND <filters>
//	GROUP BY 1…n ORDER BY … LIMIT $n
//
// Table and column names come from the whitelists in policy.go; names of extensions (fields,
// runtime entities) are bound parameters; values are bound parameters; output aliases are
// generated. Every alias carries the organization and enterprise scope, joined ones in ON.

// runEnv is what a run depends on besides the report.
type runEnv struct {
	org   string
	ents  []string // nil: every enterprise of the organization
	sel   string   // enterprise chosen in the header, or ""
	now   time.Time
	loc   *time.Location
	limit int
}

// Column describes an output column.
type Column struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	Kind  string `json:"kind"` // group or measure
	Type  string `json:"type"` // group: meta type (ref: an entity); measure: number or text
}

// compiledReport is the SQL of a report for one run.
type compiledReport struct {
	sql   string
	args  []any
	cols  []Column
	pos   []int       // select position (0-based) of each column
	ids   map[int]int // column index -> select position of the id of a grouped entity
	perms []string
}

// node is an entity in the join tree of a report.
type node struct {
	alias  string
	path   string
	src    *source    // built-in entity
	rt     *EntityDef // runtime entity
	fields []FieldDef // extension fields (built-in) or fields (runtime)
	kids   map[string]*node
	join   string // the LEFT JOIN clause (empty for the root)
}

func (n *node) name() string {
	if n.rt != nil {
		return n.rt.Name
	}
	return n.src.name
}

func (n *node) perm() string {
	if n.rt != nil {
		return n.rt.ReadPerm
	}
	return n.src.perm
}

// colInfo is a resolved column.
type colInfo struct {
	n     *node
	sql   string // expression over the alias, with parameters already bound
	typ   string
	enum  []string
	label string
	ref   string // ref columns: the referenced entity
}

type rbuilder struct {
	st    *state
	rep   *ReportDef
	env   runEnv
	args  []any
	root  *node
	nodes []*node
	where string // for error messages
}

func (b *rbuilder) param(v any) string {
	b.args = append(b.args, v)
	return fmt.Sprintf("$%d", len(b.args))
}

// fail is a compile error of the report. The codes are specific (report_path, report_ref_column,
// …) because only code, position and field are fed back to the model, never the message.
func (b *rbuilder) fail(code, field, format string, a ...any) error {
	return Problem{"report_" + code, "report " + b.rep.Name, field, fmt.Sprintf(format, a...)}
}

var aliasT = regexp.MustCompile(`\bt\.`)

// scope returns the tenant and data-scope condition of an alias.
func (b *rbuilder) scope(n *node) string {
	a := n.alias
	org := b.param(b.env.org) + "::uuid"
	entCol := a + ".enterprise_id"
	var parts []string
	switch {
	case n.rt != nil:
		parts = append(parts, a+".org_id = "+org, a+".entity = "+b.param(n.rt.Name)+"::text")
	case n.src.scope == "org":
		return a + ".org_id = " + org
	case n.src.scope == "self":
		parts = append(parts, a+".org_id = "+org)
		entCol = a + ".id"
	default:
		parts = append(parts, entCol+" IN (SELECT id FROM enterprise WHERE org_id = "+org+")")
	}
	if b.env.ents != nil {
		parts = append(parts, entCol+" = ANY("+b.param(b.env.ents)+"::uuid[])")
	}
	if b.env.sel != "" {
		parts = append(parts, entCol+" = "+b.param(b.env.sel)+"::uuid")
	}
	return strings.Join(parts, " AND ")
}

func (b *rbuilder) newNode(path string, src *source, rt *EntityDef) *node {
	n := &node{alias: fmt.Sprintf("a%d", len(b.nodes)), path: path, src: src, rt: rt, kids: map[string]*node{}}
	if rt != nil {
		n.fields = b.st.fields[rt.Name]
	} else if src.ext {
		n.fields = b.st.fields[src.name]
	}
	b.nodes = append(b.nodes, n)
	return n
}

func castOf(typ string) string {
	switch typ {
	case meta.Int, meta.Num:
		return "::numeric"
	case meta.Bool:
		return "::boolean"
	case meta.Date:
		return "::date"
	case meta.DateTime:
		return "::timestamptz"
	case meta.Ref:
		return "::uuid"
	}
	return "::text"
}

// column resolves a column name of a node.
func (b *rbuilder) column(n *node, name string) (*colInfo, bool) {
	if n.rt != nil {
		switch name {
		case "created_at":
			return &colInfo{n: n, sql: n.alias + ".created_at", typ: meta.DateTime, label: "录入时间"}, true
		case "enterprise_id":
			return &colInfo{n: n, sql: n.alias + ".enterprise_id", typ: meta.Ref, ref: "enterprise", label: "企业"}, true
		}
	} else if t, ok := n.src.cols[name]; ok {
		c := &colInfo{n: n, sql: n.alias + "." + name, typ: t}
		if e, ok := meta.Get(n.src.entity); ok {
			if f, ok := e.Field(name); ok {
				c.label, c.enum, c.ref = f.Label, f.Enum, f.Ref
			}
		}
		return c, true
	}
	i := fieldIndex(n.fields, name)
	if i < 0 {
		return nil, false
	}
	f := n.fields[i]
	store := "custom"
	if n.rt != nil {
		store = "data"
	}
	return &colInfo{n: n, sql: fmt.Sprintf("(%s.%s->>%s::text)%s", n.alias, store, b.param(f.Name), castOf(f.Type)),
		typ: f.Type, enum: f.Enum, label: f.Label, ref: f.Ref}, true
}

// relation follows a reference from a node.
func (b *rbuilder) relation(n *node, name string) (*node, error) {
	if k, ok := n.kids[name]; ok {
		return k, nil
	}
	var target, on string
	if n.rt != nil {
		if name == "enterprise" {
			target, on = "enterprise", n.alias+".enterprise_id"
		} else if i := fieldIndex(n.fields, name); i >= 0 && n.fields[i].Type == meta.Ref {
			target = n.fields[i].Ref
			on = fmt.Sprintf("(%s.data->>%s::text)::uuid", n.alias, b.param(name))
		}
	} else if r, ok := n.src.rels[name]; ok {
		target, on = r.target, n.alias+"."+r.col
	}
	src := sources[target]
	if target == "" || src == nil {
		return nil, fmt.Errorf("unknown relation")
	}
	path := name
	if n.path != "" {
		path = n.path + "." + name
	}
	k := b.newNode(path, src, nil)
	cond := k.alias + ".id = " + on
	if n.rt != nil && src.scope == "enterprise" {
		// References in jsonb have no foreign key: they only resolve within the row's enterprise.
		cond += " AND " + k.alias + ".enterprise_id = " + n.alias + ".enterprise_id"
	}
	k.join = fmt.Sprintf("LEFT JOIN %s %s ON %s AND %s", src.table, k.alias, cond, b.scope(k))
	n.kids[name] = k
	return k, nil
}

// resolve resolves a path to a column, or (entityOK) to an entity.
func (b *rbuilder) resolve(path, field string, entityOK bool) (*colInfo, *node, error) {
	segs := strings.Split(path, ".")
	if path == "" || len(segs) > maxHops+1 {
		return nil, nil, b.fail("path", field, "路径为空或超过 %d 跳：%s", maxHops, path)
	}
	n := b.root
	for i, s := range segs {
		last := i == len(segs)-1
		if last {
			if c, ok := b.column(n, s); ok {
				return c, nil, nil
			}
		}
		k, err := b.relation(n, s)
		if err != nil {
			return nil, nil, b.fail("path", field, "字段或关联不存在或不可读：%s", path)
		}
		if last {
			if !entityOK {
				return nil, nil, b.fail("path", field, "这里需要字段，不是实体：%s", path)
			}
			return nil, k, nil
		}
		n = k
	}
	return nil, nil, b.fail("path", field, "无法解析：%s", path)
}

// period returns the bounds of a period value.
func (b *rbuilder) period(v string) (time.Time, time.Time, bool) {
	now := b.env.now.In(b.env.loc)
	y, m, d := now.Date()
	loc := b.env.loc
	switch v {
	case "@today":
		s := time.Date(y, m, d, 0, 0, 0, 0, loc)
		return s, s.AddDate(0, 0, 1), true
	case "@this_month":
		s := time.Date(y, m, 1, 0, 0, 0, 0, loc)
		return s, s.AddDate(0, 1, 0), true
	case "@last_month":
		s := time.Date(y, m, 1, 0, 0, 0, 0, loc).AddDate(0, -1, 0)
		return s, s.AddDate(0, 1, 0), true
	case "@this_year":
		s := time.Date(y, 1, 1, 0, 0, 0, 0, loc)
		return s, s.AddDate(1, 0, 0), true
	case "@last_year":
		s := time.Date(y-1, 1, 1, 0, 0, 0, 0, loc)
		return s, s.AddDate(1, 0, 0), true
	}
	if t, err := time.ParseInLocation("2006", v, loc); err == nil {
		return t, t.AddDate(1, 0, 0), true
	}
	if t, err := time.ParseInLocation("2006-01", v, loc); err == nil {
		return t, t.AddDate(0, 1, 0), true
	}
	if t, err := time.ParseInLocation("2006-01-02", v, loc); err == nil {
		return t, t.AddDate(0, 0, 1), true
	}
	return time.Time{}, time.Time{}, false
}

// timeParam binds a point in time for a date or datetime column.
func (b *rbuilder) timeParam(c *colInfo, t time.Time) string {
	if c.typ == meta.Date {
		return b.param(t.In(b.env.loc).Format("2006-01-02")) + "::date"
	}
	return b.param(t) + "::timestamptz"
}

// scalar binds one comparison value for a column.
func (b *rbuilder) scalar(c *colInfo, v any, field string) (string, error) {
	switch c.typ {
	case meta.Int, meta.Num:
		if x, ok := v.(float64); ok {
			return b.param(x) + "::numeric", nil
		}
		return "", b.fail("value", field, "应为数字")
	case meta.Bool:
		if x, ok := v.(bool); ok {
			return b.param(x) + "::boolean", nil
		}
		return "", b.fail("value", field, "应为 true 或 false")
	case meta.Date, meta.DateTime:
		s, _ := v.(string)
		switch s {
		case "@now":
			return b.timeParam(c, b.env.now), nil
		case "@today", "@this_month", "@last_month", "@this_year", "@last_year":
			start, _, _ := b.period(s)
			return b.timeParam(c, start), nil
		}
		for _, layout := range []string{"2006-01-02", "2006-01-02 15:04"} {
			if t, err := time.ParseInLocation(layout, s, b.env.loc); err == nil {
				return b.timeParam(c, t), nil
			}
		}
		return "", b.fail("value", field, "日期应为 YYYY-MM-DD、YYYY-MM-DD HH:MM 或 @now、@today、@this_month、@this_year")
	case meta.Text, meta.LongText, meta.Enum:
		s, ok := v.(string)
		if !ok || len(s) > 200 {
			return "", b.fail("value", field, "应为不超过 200 字节的文字")
		}
		if len(c.enum) > 0 && !slices.Contains(c.enum, s) {
			return "", b.fail("value", field, "取值不在枚举中：%s", s)
		}
		return b.param(s) + "::text", nil
	}
	return "", b.fail("filter", field, "这一列只能用 is_empty 筛选")
}

var cmpOps = map[string]string{"eq": "=", "ne": "IS DISTINCT FROM", "lt": "<", "le": "<=", "gt": ">", "ge": ">="}

// filter compiles one condition.
func (b *rbuilder) filter(f Filter, field string) (string, error) {
	c, _, err := b.resolve(f.Field, field+".field", false)
	if err != nil {
		return "", err
	}
	switch f.Op {
	case "eq", "ne", "lt", "le", "gt", "ge":
		if (f.Op != "eq" && f.Op != "ne") && !slices.Contains([]string{meta.Int, meta.Num, meta.Date, meta.DateTime}, c.typ) {
			return "", b.fail("filter", field+".op", "大小比较只能用于数字和日期")
		}
		v, err := b.scalar(c, f.Value, field+".value")
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("%s %s %s", c.sql, cmpOps[f.Op], v), nil
	case "in":
		list, ok := f.Value.([]any)
		if !ok || len(list) == 0 || len(list) > maxInList {
			return "", b.fail("value", field+".value", "in 需要 1～%d 个取值的列表", maxInList)
		}
		var vs []string
		for _, v := range list {
			s, err := b.scalar(c, v, field+".value")
			if err != nil {
				return "", err
			}
			vs = append(vs, s)
		}
		return fmt.Sprintf("%s IN (%s)", c.sql, strings.Join(vs, ", ")), nil
	case "in_period":
		if c.typ != meta.Date && c.typ != meta.DateTime {
			return "", b.fail("filter", field+".op", "in_period 只能用于日期")
		}
		s, _ := f.Value.(string)
		start, end, ok := b.period(s)
		if !ok {
			return "", b.fail("value", field+".value", "期间应为 @today、@this_month、@last_month、@this_year、@last_year、YYYY、YYYY-MM 或 YYYY-MM-DD")
		}
		return fmt.Sprintf("(%s >= %s AND %s < %s)", c.sql, b.timeParam(c, start), c.sql, b.timeParam(c, end)), nil
	case "is_empty":
		want := true
		if f.Value != nil {
			x, ok := f.Value.(bool)
			if !ok {
				return "", b.fail("value", field+".value", "is_empty 的取值应为 true 或 false")
			}
			want = x
		}
		cond := c.sql + " IS NULL"
		if c.typ == meta.Text || c.typ == meta.LongText || c.typ == meta.Enum {
			cond = "(" + c.sql + " IS NULL OR " + c.sql + " = '')"
		}
		if !want {
			cond = "NOT " + cond
		}
		return cond, nil
	}
	return "", b.fail("filter", field+".op", "筛选运算只能是 eq、ne、lt、le、gt、ge、in、in_period、is_empty")
}

func (b *rbuilder) filters(fs []Filter, field string) (string, error) {
	var out []string
	for i, f := range fs {
		s, err := b.filter(f, fmt.Sprintf("%s[%d]", field, i))
		if err != nil {
			return "", err
		}
		out = append(out, s)
	}
	return strings.Join(out, " AND "), nil
}

func (b *rbuilder) tz() string { return b.param(b.env.loc.String()) + "::text" }

// buildReport compiles a report of the state for one run.
func (s *state) buildReport(r *ReportDef, env runEnv) (*compiledReport, error) {
	b := &rbuilder{st: s, rep: r, env: env}
	if src := sources[r.From]; src != nil {
		b.root = b.newNode("", src, nil)
	} else if rt := s.entity(r.From); rt != nil {
		b.root = b.newNode("", nil, rt)
	} else {
		return nil, b.fail("from", "from", "不能出报表的实体：%s", r.From)
	}
	if len(r.GroupBy) > maxGroupBy {
		return nil, b.fail("limit", "group_by", "分组最多 %d 个", maxGroupBy)
	}
	if len(r.Measures) == 0 || len(r.Measures) > maxMeasures {
		return nil, b.fail("limit", "measures", "统计项须有 1～%d 个", maxMeasures)
	}
	var sel []string
	var cols []Column
	var pos []int
	ids := map[int]int{}
	var labels []int        // select positions (1-based) of group labels, for the default order
	ord := map[string]int{} // group path or measure name -> select position (1-based)
	ngroup := 0
	for i, g := range r.GroupBy {
		field := fmt.Sprintf("group_by[%d]", i)
		c, k, err := b.resolve(g.Path, field+".path", true)
		if err != nil {
			return nil, err
		}
		key := fmt.Sprintf("g%d", i+1)
		col := Column{Key: key, Label: g.Label, Kind: "group"}
		switch {
		case k != nil:
			if k.src == nil {
				return nil, b.fail("group", field+".path", "不能按运行时实体分组")
			}
			e, _ := meta.Get(k.src.entity)
			if e.Display == "" {
				return nil, b.fail("group", field+".path", "这个实体不能用来分组")
			}
			sel = append(sel, k.alias+".id::text AS "+key+"_id", aliasT.ReplaceAllString(e.Display, k.alias+".")+" AS "+key)
			ids[len(cols)] = ngroup
			ngroup += 2
			col.Type = meta.Ref
			if col.Label == "" {
				col.Label = e.Label
			}
		case c.typ == meta.Date || c.typ == meta.DateTime:
			format := map[string]string{"year": "YYYY", "month": "YYYY-MM", "day": "YYYY-MM-DD", "": "YYYY-MM-DD"}[g.By]
			if format == "" {
				return nil, b.fail("group", field+".by", "日期分组只能按 year、month 或 day")
			}
			expr := c.sql
			if c.typ == meta.DateTime {
				expr = "(" + c.sql + " AT TIME ZONE " + b.tz() + ")"
			}
			sel = append(sel, "to_char("+expr+", '"+format+"') AS "+key)
			ngroup++
			col.Type = meta.Text
		case c.typ == meta.Ref:
			return nil, b.fail("ref_column", field+".path", "按引用分组请写关联名（例如 point.group.area），不要写 _id 列")
		default:
			if g.By != "" {
				return nil, b.fail("group", field+".by", "只有日期能指定 by")
			}
			sel = append(sel, c.sql+"::text AS "+key)
			ngroup++
			col.Type = c.typ
		}
		if col.Label == "" && c != nil {
			col.Label = c.label
		}
		ord[g.Path] = ngroup
		labels = append(labels, ngroup)
		pos = append(pos, ngroup-1)
		cols = append(cols, col)
	}
	names := map[string]bool{}
	for i, m := range r.Measures {
		field := fmt.Sprintf("measures[%d]", i)
		if !namePattern.MatchString("x_"+m.Name) || names[m.Name] {
			return nil, b.fail("measure", field+".name", "统计项名字须为小写字母、数字和下划线，且不重复")
		}
		names[m.Name] = true
		var agg, typ string
		numeric := func(c *colInfo) bool { return c.typ == meta.Int || c.typ == meta.Num }
		switch m.Agg {
		case "count":
			agg, typ = "count(*)", "number"
			if m.Field != "" {
				return nil, b.fail("measure", field+".field", "count 不需要字段；数不同的值用 count_distinct")
			}
		case "count_distinct":
			c, _, err := b.resolve(m.Field, field+".field", false)
			if err != nil {
				return nil, err
			}
			agg, typ = "count(DISTINCT "+c.sql+")", "number"
		case "sum", "avg", "min", "max":
			c, _, err := b.resolve(m.Field, field+".field", false)
			if err != nil {
				return nil, err
			}
			switch {
			case numeric(c):
				agg, typ = m.Agg+"("+c.sql+")", "number"
				if m.Agg == "avg" {
					agg = "round(" + agg + ", 2)"
				}
			case (m.Agg == "min" || m.Agg == "max") && c.typ == meta.Date:
				agg, typ = "to_char("+m.Agg+"("+c.sql+"), 'YYYY-MM-DD')", "text"
			case (m.Agg == "min" || m.Agg == "max") && c.typ == meta.DateTime:
				agg, typ = "to_char("+m.Agg+"("+c.sql+") AT TIME ZONE "+b.tz()+", 'YYYY-MM-DD HH24:MI')", "text"
			default:
				return nil, b.fail("measure", field+".field", "%s 只能用于数字（min、max 也可用于日期）", m.Agg)
			}
		case "avg_days":
			from, _, err := b.resolve(m.From, field+".from", false)
			if err != nil {
				return nil, err
			}
			to, _, err := b.resolve(m.To, field+".to", false)
			if err != nil {
				return nil, err
			}
			switch {
			case from.typ == meta.DateTime && to.typ == meta.DateTime:
				agg = "round((avg(EXTRACT(EPOCH FROM (" + to.sql + " - " + from.sql + "))) / 86400)::numeric, 2)"
			case from.typ == meta.Date && to.typ == meta.Date:
				agg = "round(avg(" + to.sql + " - " + from.sql + ")::numeric, 2)"
			default:
				return nil, b.fail("measure", field+".from", "avg_days 的起止须同为日期或同为日期时间")
			}
			typ = "number"
		default:
			return nil, b.fail("measure", field+".agg", "统计函数只能是 count、count_distinct、sum、avg、min、max、avg_days")
		}
		if len(m.Where) > 0 {
			cond, err := b.filters(m.Where, field+".where")
			if err != nil {
				return nil, err
			}
			// FILTER goes right after the aggregate call; wrapped forms put it inside.
			agg = withFilter(agg, cond)
		}
		if typ == "number" {
			agg = "(" + agg + ")::float8"
		}
		key := fmt.Sprintf("c%d", i+1)
		sel = append(sel, agg+" AS "+key)
		ord[m.Name] = ngroup + i + 1
		pos = append(pos, ngroup+i)
		cols = append(cols, Column{Key: key, Label: m.Label, Kind: "measure", Type: typ})
	}
	where := []string{b.scope(b.root)}
	if b.root.rt != nil {
		where = append(where, "NOT a0.archived")
	} else if b.root.src.fixed != "" {
		where = append(where, fmt.Sprintf(b.root.src.fixed, "a0"))
	}
	if len(r.Where) > 0 {
		cond, err := b.filters(r.Where, "where")
		if err != nil {
			return nil, err
		}
		where = append(where, cond)
	}
	var order []string
	for i, o := range r.OrderBy {
		k := o.Measure
		if k == "" {
			k = o.Group
		}
		pos, ok := ord[k]
		if !ok || (o.Measure != "" && o.Group != "") {
			return nil, b.fail("order", fmt.Sprintf("order_by[%d]", i), "排序须指定一个统计项名或分组路径")
		}
		dir := " ASC NULLS LAST"
		if o.Desc {
			dir = " DESC NULLS LAST"
		}
		order = append(order, fmt.Sprint(pos)+dir)
	}
	for _, i := range labels {
		order = append(order, fmt.Sprint(i)+" ASC NULLS LAST")
	}
	table := "ext_record"
	if b.root.src != nil {
		table = b.root.src.table
	}
	var sb strings.Builder
	sb.WriteString("SELECT " + strings.Join(sel, ", ") + " FROM " + table + " a0")
	for _, n := range b.nodes[1:] {
		sb.WriteString(" " + n.join)
	}
	sb.WriteString(" WHERE " + strings.Join(where, " AND "))
	if ngroup > 0 {
		var gs []string
		for i := 1; i <= ngroup; i++ {
			gs = append(gs, fmt.Sprint(i))
		}
		sb.WriteString(" GROUP BY " + strings.Join(gs, ", "))
	}
	if len(order) > 0 {
		sb.WriteString(" ORDER BY " + strings.Join(order, ", "))
	}
	limit := env.limit
	if limit <= 0 {
		limit = webRows
	}
	sb.WriteString(" LIMIT " + b.param(limit+1))
	var perms []string
	for _, n := range b.nodes {
		if p := n.perm(); !slices.Contains(perms, p) {
			perms = append(perms, p)
		}
	}
	return &compiledReport{sql: sb.String(), args: b.args, cols: cols, pos: pos, ids: ids, perms: perms}, nil
}

// withFilter adds FILTER (WHERE cond) to the innermost aggregate call of expr.
func withFilter(expr, cond string) string {
	for _, fn := range []string{"count(DISTINCT ", "count(*", "sum(", "avg(", "min(", "max("} {
		i := strings.Index(expr, fn)
		if i < 0 {
			continue
		}
		// find the closing parenthesis of this call
		depth := 0
		for j := i + strings.IndexByte(expr[i:], '('); j < len(expr); j++ {
			switch expr[j] {
			case '(':
				depth++
			case ')':
				depth--
				if depth == 0 {
					return expr[:j+1] + " FILTER (WHERE " + cond + ")" + expr[j+1:]
				}
			}
		}
	}
	return expr
}

// compileReport checks that a report compiles, with a placeholder run environment.
func (s *state) compileReport(r *ReportDef) (*compiledReport, error) {
	return s.buildReport(r, runEnv{org: "00000000-0000-0000-0000-000000000000", now: time.Now(), loc: time.UTC, limit: webRows})
}
