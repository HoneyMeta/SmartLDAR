package meta

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/HoneyMeta/SmartLDAR/server/internal/audit"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
)

// Errors of the generic API.
var (
	ErrNotFound  = errors.New("记录不存在")
	ErrForbidden = errors.New("没有权限")
)

// ValidationError is a field error.
type ValidationError struct {
	Field string `json:"field"`
	Msg   string `json:"message"`
}

func (e *ValidationError) Error() string { return e.Field + ": " + e.Msg }

// ListParams are the generic list options.
type ListParams struct {
	Q       string
	Filters map[string]string
	Page    int
	Size    int
	Sort    string
	Desc    bool
	All     bool // include archived
}

// ListResult is a page of rows.
type ListResult struct {
	Rows  []json.RawMessage `json:"items"`
	Total int64             `json:"total"`
	Page  int               `json:"page"`
	Size  int               `json:"size"`
}

// Store runs generic queries.
//
// SQL text is built only from compile-time names (tables, built-in columns, Display and Order of
// the static entities). Names that come from extensions (extension fields, runtime entities) only
// ever reach the database as bound parameters.
type Store struct {
	DB *pgxpool.Pool

	tx      pgx.Tx // when set, everything runs inside this transaction (trial runs)
	noAudit bool
}

// WithTx returns a store that runs inside tx and writes no audit entries: for trial runs that are
// rolled back, which must not take the global audit lock.
func (s *Store) WithTx(tx pgx.Tx) *Store { return &Store{DB: s.DB, tx: tx, noAudit: true} }

// InTx returns a store that runs inside tx, with audit entries: several changes that must
// succeed or fail together (a unit and its areas from a unit template).
func (s *Store) InTx(tx pgx.Tx) *Store { return &Store{DB: s.DB, tx: tx} }

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

func (s *Store) q() querier {
	if s.tx != nil {
		return s.tx
	}
	return s.DB
}

// begin runs fn in a transaction (a savepoint inside the store's own transaction).
func (s *Store) begin(ctx context.Context, fn func(pgx.Tx) error) error {
	if s.tx != nil {
		return pgx.BeginFunc(ctx, s.tx, fn)
	}
	return pgx.BeginFunc(ctx, s.DB, fn)
}

func (s *Store) audit(ctx context.Context, tx pgx.Tx, e audit.Entry) error {
	if s.noAudit {
		return nil
	}
	return audit.Write(ctx, tx, e)
}

func cast(f Field) string {
	switch f.Type {
	case Int:
		return "::int"
	case Num:
		return "::numeric"
	case Bool:
		return "::boolean"
	case Date:
		return "::date"
	case DateTime:
		return "::timestamptz"
	case Ref:
		return "::uuid"
	case JSON:
		return "::jsonb"
	case UUIDs:
		return "::uuid[]"
	case Tags:
		return "::text[]"
	default:
		return "::text"
	}
}

// param appends v to args and returns its placeholder.
func param(args *[]any, v any) string {
	*args = append(*args, v)
	return fmt.Sprintf("$%d", len(*args))
}

// runtimeColumns are the fields of a runtime entity that are columns of ext_record.
var runtimeColumns = map[string]bool{"enterprise_id": true, "created_at": true, "created_by": true}

// inData reports whether a field's value lives in a jsonb column: custom for extension fields,
// data for the fields of a runtime entity (except the columns of ext_record).
func inData(e *Entity, f Field) bool {
	return f.Ext || (e.Runtime && !runtimeColumns[f.Name])
}

// col returns the SQL expression of a field over the row alias a, cast to the field's type.
func col(e *Entity, f Field, a string, args *[]any) string {
	switch {
	case e.Runtime && inData(e, f):
		return fmt.Sprintf("(%s.data->>%s::text)%s", a, param(args, f.Name), cast(f))
	case f.Ext:
		return fmt.Sprintf("(%s.custom->>%s::text)%s", a, param(args, f.Name), cast(f))
	}
	return a + "." + f.Name
}

// extValue checks the stricter formats of values stored in jsonb.
func extValue(f Field, v any) error {
	switch x := v.(type) {
	case float64:
		if f.Type == Int && x != float64(int64(x)) {
			return &ValidationError{f.Name, "应为整数"}
		}
	case string:
		if f.Type == Date {
			if _, err := time.Parse("2006-01-02", x); err != nil {
				return &ValidationError{f.Name, "日期格式应为 YYYY-MM-DD"}
			}
		}
		if len(x) > 4000 {
			return &ValidationError{f.Name, "内容过长"}
		}
	}
	return nil
}

// scopeWhere adds the tenant and data-scope conditions.
func scopeWhere(e *Entity, p *auth.Principal, args *[]any) []string {
	var w []string
	if e.Runtime {
		w = append(w, "t.org_id = "+param(args, p.OrgID)+"::uuid", "t.entity = "+param(args, e.Name)+"::text")
	}
	switch e.Scope {
	case "enterprise":
		w = append(w, fmt.Sprintf("t.enterprise_id IN (SELECT id FROM enterprise WHERE org_id = %s::uuid)", param(args, p.OrgID)))
		if !p.AllEnterprises() {
			w = append(w, fmt.Sprintf("t.enterprise_id = ANY(%s::uuid[])", param(args, p.Enterprises)))
		}
	case "org":
		w = append(w, fmt.Sprintf("t.org_id = %s::uuid", param(args, p.OrgID)))
		if e.Name == "enterprise" && !p.AllEnterprises() {
			w = append(w, fmt.Sprintf("t.id = ANY(%s::uuid[])", param(args, p.Enterprises)))
		}
	}
	return w
}

// selectExpr returns the JSON of a row r: its columns without the custom and data columns,
// the active extension fields, and the labels of references.
func (s *Store) selectExpr(e *Entity, args *[]any) string {
	base := "(to_jsonb(r) - 'custom')"
	if e.Runtime {
		base = "jsonb_build_object('id', r.id, 'enterprise_id', r.enterprise_id, 'created_by', r.created_by, 'created_at', r.created_at, 'archived', r.archived)"
	}
	var parts []string
	for _, f := range e.Fields {
		switch {
		case e.Runtime && f.Name == "enterprise_id":
			parts = append(parts, "'enterprise_id__label', (SELECT name FROM enterprise t WHERE t.id = r.enterprise_id)")
		case e.Runtime && f.Name == "created_by":
			parts = append(parts, "'created_by__label', (SELECT display_name FROM app_user t WHERE t.id = r.created_by)")
		case e.Runtime && inData(e, f):
			k := param(args, f.Name)
			parts = append(parts, fmt.Sprintf("%s::text, r.data->%s::text", k, k))
			if f.Type == Ref {
				if re, ok := Get(f.Ref); ok && re.Display != "" {
					// A reference of a runtime entity only resolves within the row's enterprise.
					parts = append(parts, fmt.Sprintf("%s::text || '__label', (SELECT %s FROM %s t WHERE t.id = (r.data->>%s::text)::uuid AND t.enterprise_id = r.enterprise_id)",
						k, re.Display, re.Table, k))
				}
			}
		case f.Ext:
			k := param(args, f.Name)
			parts = append(parts, fmt.Sprintf("%s::text, r.custom->%s::text", k, k))
		case f.Type == Ref && f.Ref != "":
			if re, ok := Get(f.Ref); ok && re.Display != "" {
				parts = append(parts, fmt.Sprintf("'%s__label', (SELECT %s FROM %s t WHERE t.id = r.%s)", f.Name, re.Display, re.Table, f.Name))
			}
		}
	}
	if e.Display != "" && !e.Runtime {
		parts = append(parts, fmt.Sprintf("'__display', (SELECT %s FROM %s t WHERE t.id = r.id)", e.Display, e.Table))
	}
	if len(parts) == 0 {
		return base
	}
	return base + " || jsonb_build_object(" + strings.Join(parts, ", ") + ")"
}

func table(e *Entity) string {
	if e.Runtime {
		return "ext_record"
	}
	return e.Table
}

// List returns a page of rows.
func (s *Store) List(ctx context.Context, e *Entity, p *auth.Principal, lp ListParams) (*ListResult, error) {
	if !p.Can(e.ReadPerm) {
		return nil, ErrForbidden
	}
	var args []any
	where := scopeWhere(e, p, &args)
	if e.Archive && !lp.All {
		where = append(where, "NOT t.archived")
	}
	for k, v := range lp.Filters {
		f, ok := e.Field(k)
		if !ok || v == "" {
			continue
		}
		c := col(e, f, "t", &args)
		if v == "null" {
			where = append(where, c+" IS NULL")
			continue
		}
		if f.Type == UUIDs || f.Type == Tags {
			where = append(where, fmt.Sprintf("%s%s = ANY(%s)", param(&args, v), strings.TrimSuffix(cast(f), "[]"), c))
			continue
		}
		where = append(where, fmt.Sprintf("%s = %s%s", c, param(&args, v), cast(f)))
	}
	if q := strings.TrimSpace(lp.Q); q != "" {
		var ors []string
		for _, f := range e.Fields {
			if f.Search {
				ors = append(ors, fmt.Sprintf("%s::text ILIKE %s", col(e, f, "t", &args), param(&args, "%"+q+"%")))
			}
		}
		if len(ors) > 0 {
			where = append(where, "("+strings.Join(ors, " OR ")+")")
		}
	}
	w := ""
	if len(where) > 0 {
		w = " WHERE " + strings.Join(where, " AND ")
	}
	order := e.Order
	if lp.Sort != "" {
		if f, ok := e.Field(lp.Sort); ok {
			order = col(e, f, "t", &args)
			if lp.Desc {
				order += " DESC"
			}
		}
	}
	if order == "" {
		order = "t.created_at DESC, t.id"
		if !e.Runtime {
			order = "t.id"
		}
	}
	if lp.Size <= 0 || lp.Size > 500 {
		lp.Size = 50
	}
	if lp.Page <= 0 {
		lp.Page = 1
	}
	var total int64
	if err := s.q().QueryRow(ctx, "SELECT count(*) FROM "+table(e)+" t"+w, args...).Scan(&total); err != nil {
		return nil, err
	}
	sel := s.selectExpr(e, &args)
	args = append(args, lp.Size, (lp.Page-1)*lp.Size)
	sql := fmt.Sprintf("SELECT %s FROM (SELECT t.* FROM %s t%s ORDER BY %s LIMIT $%d OFFSET $%d) r",
		sel, table(e), w, order, len(args)-1, len(args))
	rows, err := s.q().Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	res := &ListResult{Rows: []json.RawMessage{}, Total: total, Page: lp.Page, Size: lp.Size}
	for rows.Next() {
		var b json.RawMessage
		if err := rows.Scan(&b); err != nil {
			return nil, err
		}
		res.Rows = append(res.Rows, b)
	}
	return res, rows.Err()
}

// Get returns one row.
func (s *Store) Get(ctx context.Context, e *Entity, p *auth.Principal, id string) (json.RawMessage, error) {
	if !p.Can(e.ReadPerm) {
		return nil, ErrForbidden
	}
	if _, err := uuid.Parse(id); err != nil {
		return nil, ErrNotFound
	}
	args := []any{id}
	where := append([]string{"t.id = $1"}, scopeWhere(e, p, &args)...)
	sel := s.selectExpr(e, &args)
	sql := fmt.Sprintf("SELECT %s FROM (SELECT t.* FROM %s t WHERE %s) r", sel, table(e), strings.Join(where, " AND "))
	var b json.RawMessage
	err := s.q().QueryRow(ctx, sql, args...).Scan(&b)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	return b, err
}

// value converts a JSON value to a query parameter for a field.
func value(f Field, v any) (any, error) {
	if v == nil {
		return nil, nil
	}
	switch f.Type {
	case Bool:
		b, ok := v.(bool)
		if !ok {
			return nil, &ValidationError{f.Name, "应为是/否"}
		}
		return b, nil
	case Int, Num:
		var n float64
		switch x := v.(type) {
		case float64:
			n = x
		case string:
			if strings.TrimSpace(x) == "" {
				return nil, nil
			}
			var err error
			if n, err = strconv.ParseFloat(strings.TrimSpace(x), 64); err != nil {
				return nil, &ValidationError{f.Name, "应为数字"}
			}
		default:
			return nil, &ValidationError{f.Name, "应为数字"}
		}
		return n, nil
	case JSON:
		b, err := json.Marshal(v)
		if err != nil {
			return nil, &ValidationError{f.Name, "JSON 无效"}
		}
		return string(b), nil
	case UUIDs:
		arr, ok := v.([]any)
		if !ok {
			return nil, &ValidationError{f.Name, "应为列表"}
		}
		out := make([]string, 0, len(arr))
		for _, a := range arr {
			s, _ := a.(string)
			if _, err := uuid.Parse(s); err != nil {
				return nil, &ValidationError{f.Name, "ID 无效"}
			}
			out = append(out, s)
		}
		return out, nil
	case Tags:
		arr, ok := v.([]any)
		if !ok {
			return nil, &ValidationError{f.Name, "应为列表"}
		}
		out := make([]string, 0, len(arr))
		seen := map[string]bool{}
		for _, a := range arr {
			s, _ := a.(string)
			if check := Options[f.Options]; s == "" || (check != nil && !check(s)) {
				return nil, &ValidationError{f.Name, "取值无效：" + s}
			}
			if !seen[s] {
				seen[s] = true
				out = append(out, s)
			}
		}
		return out, nil
	case Ref:
		s, _ := v.(string)
		if s == "" {
			return nil, nil
		}
		if _, err := uuid.Parse(s); err != nil {
			return nil, &ValidationError{f.Name, "ID 无效"}
		}
		return s, nil
	case Enum:
		s, _ := v.(string)
		for _, x := range f.Enum {
			if x == s {
				return s, nil
			}
		}
		return nil, &ValidationError{f.Name, "取值无效"}
	default:
		s, ok := v.(string)
		if !ok {
			return fmt.Sprint(v), nil
		}
		if (f.Type == Date || f.Type == DateTime) && strings.TrimSpace(s) == "" {
			return nil, nil
		}
		return s, nil
	}
}

// checkRefs verifies that referenced rows are visible and belong to the same enterprise.
func (s *Store) checkRefs(ctx context.Context, tx pgx.Tx, e *Entity, p *auth.Principal, enterpriseID string, vals map[string]any) error {
	for name, v := range vals {
		f, _ := e.Field(name)
		if f.Type != Ref || v == nil {
			continue
		}
		re, ok := Get(f.Ref)
		if !ok {
			return &ValidationError{name, "引用的实体不存在"}
		}
		switch re.Scope {
		case "enterprise":
			var ent string
			err := tx.QueryRow(ctx, "SELECT enterprise_id::text FROM "+re.Table+" WHERE id = $1", v).Scan(&ent)
			if err != nil || (enterpriseID != "" && ent != enterpriseID) || !p.SeesEnterprise(ent) {
				return &ValidationError{name, "引用的记录不存在或不属于该企业"}
			}
			if re.Archive && e.Runtime {
				var archived bool
				if tx.QueryRow(ctx, "SELECT archived FROM "+re.Table+" WHERE id = $1", v).Scan(&archived) == nil && archived {
					return &ValidationError{name, "引用的记录已归档"}
				}
			}
		case "org":
			var org string
			err := tx.QueryRow(ctx, "SELECT org_id::text FROM "+re.Table+" WHERE id = $1", v).Scan(&org)
			if re.Name == "enterprise" {
				err = tx.QueryRow(ctx, "SELECT org_id::text FROM enterprise WHERE id = $1", v).Scan(&org)
				if err == nil && !p.SeesEnterprise(v.(string)) {
					return &ValidationError{name, "没有该企业的权限"}
				}
			}
			if err != nil || org != p.OrgID {
				return &ValidationError{name, "引用的记录不存在"}
			}
		default:
			return &ValidationError{name, "引用的实体不支持"}
		}
	}
	return nil
}

func actor(p *auth.Principal) (*string, string) {
	id := p.UserID
	return &id, p.Username
}

// ruleRow is the row as rules see it: every field present, empty ones as the zero value of their
// type (empty text, 0, false), so a rule never fails on a missing value.
func ruleRow(e *Entity, vals map[string]any) map[string]any {
	row := map[string]any{}
	for _, f := range e.Fields {
		v := vals[f.Name]
		switch f.Type {
		case Int, Num:
			n, _ := v.(float64)
			row[f.Name] = n
		case Bool:
			b, _ := v.(bool)
			row[f.Name] = b
		default:
			s, _ := v.(string)
			row[f.Name] = s
		}
	}
	return row
}

// checkRules evaluates the entity's rules on a row. A block rule that fires refuses the write;
// a rule that cannot be evaluated only warns.
func checkRules(e *Entity, vals map[string]any) ([]Warning, error) {
	if len(e.Rules) == 0 {
		return nil, nil
	}
	row := ruleRow(e, vals)
	var out []Warning
	for _, r := range e.Rules {
		fired, err := r.Eval(row)
		if err != nil {
			out = append(out, Warning{Rule: r.Name, Message: "规则未能判断：" + r.Message})
			continue
		}
		if !fired {
			continue
		}
		if r.Level == "block" {
			return nil, &ValidationError{"rule:" + r.Name, r.Message}
		}
		out = append(out, Warning{Rule: r.Name, Message: r.Message})
	}
	return out, nil
}

// withWarnings adds the warnings of a write to the returned row.
func withWarnings(b json.RawMessage, ws []Warning) json.RawMessage {
	if len(ws) == 0 {
		return b
	}
	var m map[string]any
	if json.Unmarshal(b, &m) != nil {
		return b
	}
	m["__warnings"] = ws
	out, err := json.Marshal(m)
	if err != nil {
		return b
	}
	return out
}

func jsonParam(m map[string]any) (string, error) {
	b, err := json.Marshal(m)
	return string(b), err
}

// Create inserts a row and returns it.
func (s *Store) Create(ctx context.Context, e *Entity, p *auth.Principal, in map[string]any) (json.RawMessage, error) {
	if e.NoCreate || !p.Can(e.WritePerm) {
		return nil, ErrForbidden
	}
	vals := map[string]any{}  // built-in columns
	extra := map[string]any{} // extension fields (custom) or all fields of a runtime entity (data)
	all := map[string]any{}
	for _, f := range e.Fields {
		if f.ReadOnly || f.Name == "created_at" || f.Name == "archived" {
			continue
		}
		raw, present := in[f.Name]
		if !present {
			if f.Required {
				return nil, &ValidationError{f.Name, "必填"}
			}
			continue
		}
		v, err := value(f, raw)
		if err != nil {
			return nil, err
		}
		if f.Required && (v == nil || v == "") {
			return nil, &ValidationError{f.Name, "必填"}
		}
		all[f.Name] = v
		if inData(e, f) {
			if err := extValue(f, v); err != nil {
				return nil, err
			}
			extra[f.Name] = v
		} else {
			vals[f.Name] = v
		}
	}
	warnings, err := checkRules(e, all)
	if err != nil {
		return nil, err
	}
	id := uuid.Must(uuid.NewV7()).String()
	var entID string
	if e.HasEnterprise() {
		entID, _ = vals["enterprise_id"].(string)
		if _, err := uuid.Parse(entID); err != nil || !p.SeesEnterprise(entID) {
			return nil, &ValidationError{"enterprise_id", "没有该企业的权限"}
		}
	}
	var sql string
	var args []any
	if e.Runtime {
		data, err := jsonParam(extra)
		if err != nil {
			return nil, err
		}
		// The organization comes from the enterprise row, never from the caller.
		args = []any{id, entID, e.Name, data, p.UserID, p.OrgID}
		sql = `INSERT INTO ext_record (id, org_id, enterprise_id, entity, data, created_by)
			SELECT $1::uuid, en.org_id, en.id, $3::text, $4::jsonb, $5::uuid FROM enterprise en WHERE en.id = $2::uuid AND en.org_id = $6::uuid`
	} else {
		cols := []string{"id"}
		ph := []string{"$1::uuid"}
		args = []any{id}
		if e.Scope == "org" {
			cols = append(cols, "org_id")
			ph = append(ph, param(&args, p.OrgID)+"::uuid")
		}
		for _, f := range e.Fields {
			v, ok := vals[f.Name]
			if !ok {
				continue
			}
			cols = append(cols, f.Name)
			ph = append(ph, param(&args, v)+cast(f))
		}
		if len(extra) > 0 {
			data, err := jsonParam(extra)
			if err != nil {
				return nil, err
			}
			cols = append(cols, "custom")
			ph = append(ph, param(&args, data)+"::jsonb")
		}
		sql = fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", e.Table, strings.Join(cols, ", "), strings.Join(ph, ", "))
	}
	err = s.begin(ctx, func(tx pgx.Tx) error {
		if err := s.checkRefs(ctx, tx, e, p, entID, all); err != nil {
			return err
		}
		tag, err := tx.Exec(ctx, sql, args...)
		if err != nil {
			return dbErr(err)
		}
		if tag.RowsAffected() != 1 {
			return &ValidationError{"enterprise_id", "没有该企业的权限"}
		}
		uid, name := actor(p)
		var ep *string
		if entID != "" {
			ep = &entID
		}
		return s.audit(ctx, tx, audit.Entry{UserID: uid, Actor: name, Action: "create", Entity: e.Name, EntityID: id, EnterpriseID: ep, Detail: all})
	})
	if err != nil {
		return nil, err
	}
	b, err := s.Get(ctx, e, p, id)
	return withWarnings(b, warnings), err
}

// Update changes fields of a row.
func (s *Store) Update(ctx context.Context, e *Entity, p *auth.Principal, id string, in map[string]any) (json.RawMessage, error) {
	if e.NoUpdate || !p.Can(e.WritePerm) {
		return nil, ErrForbidden
	}
	before, err := s.Get(ctx, e, p, id)
	if err != nil {
		return nil, err
	}
	var old map[string]any
	_ = json.Unmarshal(before, &old)
	entID, _ := old["enterprise_id"].(string)
	vals := map[string]any{}
	extra := map[string]any{}
	changed := map[string]any{}
	for _, f := range e.Fields {
		if f.ReadOnly || f.Name == "created_at" || f.Name == "enterprise_id" {
			continue
		}
		raw, present := in[f.Name]
		if !present {
			continue
		}
		v, err := value(f, raw)
		if err != nil {
			return nil, err
		}
		if f.Required && (v == nil || v == "") {
			return nil, &ValidationError{f.Name, "必填"}
		}
		changed[f.Name] = v
		if inData(e, f) {
			if err := extValue(f, v); err != nil {
				return nil, err
			}
			extra[f.Name] = v
		} else {
			vals[f.Name] = v
		}
	}
	if len(changed) == 0 {
		return before, nil
	}
	merged := map[string]any{}
	for _, f := range e.Fields {
		if v, ok := changed[f.Name]; ok {
			merged[f.Name] = v
		} else {
			merged[f.Name] = old[f.Name]
		}
	}
	if e.Name == "point" {
		reason, _ := merged["exempt_reason"].(string)
		evidence, _ := merged["exempt_evidence"].(string)
		if reason != "" && strings.TrimSpace(evidence) == "" {
			return nil, &ValidationError{"exempt_evidence", "免予检测的密封点须写明豁免依据"}
		}
	}
	warnings, err := checkRules(e, merged)
	if err != nil {
		return nil, err
	}
	var sets []string
	args := []any{id}
	changes := map[string]any{}
	for _, f := range e.Fields {
		if v, ok := changed[f.Name]; ok {
			changes[f.Name] = map[string]any{"from": old[f.Name], "to": v}
		}
		v, ok := vals[f.Name]
		if !ok {
			continue
		}
		sets = append(sets, fmt.Sprintf("%s = %s%s", f.Name, param(&args, v), cast(f)))
	}
	if len(extra) > 0 {
		data, err := jsonParam(extra)
		if err != nil {
			return nil, err
		}
		// Merge: keys that are not part of this write (including inactive ones) stay as they are.
		if e.Runtime {
			sets = append(sets, "data = data || "+param(&args, data)+"::jsonb")
		} else {
			sets = append(sets, "custom = custom || "+param(&args, data)+"::jsonb")
		}
	}
	if e.Name == "point" {
		sets = append(sets, "version = version + 1")
	}
	where := "id = $1"
	if e.Runtime {
		where += " AND org_id = " + param(&args, p.OrgID) + "::uuid AND entity = " + param(&args, e.Name) + "::text"
	}
	err = s.begin(ctx, func(tx pgx.Tx) error {
		if err := s.checkRefs(ctx, tx, e, p, entID, changed); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, fmt.Sprintf("UPDATE %s SET %s WHERE %s", table(e), strings.Join(sets, ", "), where), args...); err != nil {
			return dbErr(err)
		}
		uid, name := actor(p)
		var ep *string
		if entID != "" {
			ep = &entID
		}
		return s.audit(ctx, tx, audit.Entry{UserID: uid, Actor: name, Action: "update", Entity: e.Name, EntityID: id, EnterpriseID: ep, Detail: changes})
	})
	if err != nil {
		return nil, err
	}
	b, err := s.Get(ctx, e, p, id)
	return withWarnings(b, warnings), err
}

// Delete archives (or deletes) a row.
func (s *Store) Delete(ctx context.Context, e *Entity, p *auth.Principal, id string) error {
	if e.NoDelete || !p.Can(e.WritePerm) {
		return ErrForbidden
	}
	before, err := s.Get(ctx, e, p, id)
	if err != nil {
		return err
	}
	var old map[string]any
	_ = json.Unmarshal(before, &old)
	entID, _ := old["enterprise_id"].(string)
	return s.begin(ctx, func(tx pgx.Tx) error {
		var err error
		action := "delete"
		switch {
		case e.Runtime:
			action = "archive"
			_, err = tx.Exec(ctx, "UPDATE ext_record SET archived = true WHERE id = $1 AND org_id = $2 AND entity = $3", id, p.OrgID, e.Name)
		case e.Archive:
			action = "archive"
			_, err = tx.Exec(ctx, "UPDATE "+e.Table+" SET archived = true WHERE id = $1", id)
		default:
			_, err = tx.Exec(ctx, "DELETE FROM "+e.Table+" WHERE id = $1", id)
		}
		if err != nil {
			return dbErr(err)
		}
		uid, name := actor(p)
		var ep *string
		if entID != "" {
			ep = &entID
		}
		return s.audit(ctx, tx, audit.Entry{UserID: uid, Actor: name, Action: action, Entity: e.Name, EntityID: id, EnterpriseID: ep, Detail: old})
	})
}

func dbErr(err error) error {
	msg := err.Error()
	switch {
	case strings.Contains(msg, "duplicate key"):
		return &ValidationError{"", "编号或名称重复"}
	case strings.Contains(msg, "violates foreign key"):
		return &ValidationError{"", "记录仍被引用，不能删除；可以归档"}
	case strings.Contains(msg, "violates check constraint"):
		return &ValidationError{"", "取值不符合约束"}
	}
	return err
}
