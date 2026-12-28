package api

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/audit"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/ldar"
)

func init() { register(adminRoutes) }

func adminRoutes(s *Server, r chi.Router) {
	r.Get("/api/admin/users", s.listUsers)
	r.Post("/api/admin/users", s.createUser)
	r.Patch("/api/admin/users/{id}", s.updateUser)
	r.Post("/api/admin/users/{id}/reset-password", s.resetPassword)
	r.Get("/api/admin/audit", s.listAudit)
	r.Post("/api/admin/audit/verify", s.verifyAudit)
	r.Get("/api/admin/settings", s.getSettings)
	r.Put("/api/admin/settings/{key}", s.putSetting)
	r.Get("/api/admin/ai", s.aiInfo)
	r.Get("/api/users/lookup", s.lookupUsers)
	r.Get("/api/admin/devices", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.L.Devices(r.Context(), principal(r))
		reply(s, w, map[string]any{"items": out}, err)
	})
	r.Post("/api/admin/devices/{id}/revoke", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Reason string `json:"reason"`
		}
		if err := readJSON(r, &in); err != nil {
			s.fail(w, err)
			return
		}
		reply(s, w, map[string]any{"ok": true}, s.L.RevokeDevice(r.Context(), principal(r), chi.URLParam(r, "id"), in.Reason))
	})
}

// lookupUsers lists active colleagues (names and roles only) for assignment pickers.
func (s *Server) lookupUsers(w http.ResponseWriter, r *http.Request) {
	p := principal(r)
	if !p.Can(auth.PermPlanWrite) && !p.Can(auth.PermAdminUsers) && !p.Can(auth.PermRepairApprove) {
		writeErr(w, http.StatusForbidden, "forbidden", "没有权限")
		return
	}
	rows, err := s.A.DB.Query(r.Context(), `SELECT jsonb_build_object('id', id, 'display_name', display_name, 'roles', roles)
		FROM app_user WHERE org_id = $1 AND active ORDER BY display_name`, p.OrgID)
	if err != nil {
		s.fail(w, err)
		return
	}
	defer rows.Close()
	items := []json.RawMessage{}
	for rows.Next() {
		var b json.RawMessage
		if err := rows.Scan(&b); err != nil {
			s.fail(w, err)
			return
		}
		items = append(items, b)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

type userInput struct {
	Username    *string   `json:"username"`
	DisplayName *string   `json:"display_name"`
	Roles       *[]string `json:"roles"`
	Enterprises *[]string `json:"enterprise_ids"`
	Phone       *string   `json:"phone"`
	CertNo      *string   `json:"cert_no"`
	Active      *bool     `json:"active"`
	Password    string    `json:"password"`
}

func (s *Server) validateUser(ctx context.Context, p *auth.Principal, in *userInput) error {
	if in.Roles != nil {
		if len(*in.Roles) == 0 {
			return app.Fail("roles", "至少选择一个角色")
		}
		for _, r := range *in.Roles {
			if _, ok := auth.Roles[r]; !ok {
				return app.Fail("roles", "未知角色："+r)
			}
		}
	}
	if in.Enterprises != nil {
		for _, e := range *in.Enterprises {
			if err := s.A.CheckEnterprise(ctx, p, e); err != nil {
				return app.Fail("enterprise_ids", "企业不存在")
			}
		}
	}
	if in.Roles != nil && in.Enterprises != nil {
		for _, r := range *in.Roles {
			if r == "client" && len(*in.Enterprises) == 0 {
				return app.Fail("enterprise_ids", "企业门户账号必须绑定企业")
			}
		}
	}
	return nil
}

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	if !need(w, r, auth.PermAdminUsers) {
		return
	}
	rows, err := s.A.DB.Query(r.Context(), `SELECT jsonb_build_object('id', id, 'username', username, 'display_name', display_name, 'roles', roles,
			'enterprise_ids', enterprise_ids, 'phone', phone, 'cert_no', cert_no, 'active', active, 'locked_until', locked_until,
			'must_change_password', must_change_pw, 'created_at', created_at)
		FROM app_user WHERE org_id = $1 ORDER BY username`, principal(r).OrgID)
	if err != nil {
		s.fail(w, err)
		return
	}
	defer rows.Close()
	items := []json.RawMessage{}
	for rows.Next() {
		var b json.RawMessage
		if err := rows.Scan(&b); err != nil {
			s.fail(w, err)
			return
		}
		items = append(items, b)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "roles": auth.RoleNames()})
}

func randomPassword() string {
	b := make([]byte, 9)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}

func (s *Server) createUser(w http.ResponseWriter, r *http.Request) {
	if !need(w, r, auth.PermAdminUsers) {
		return
	}
	p := principal(r)
	var in userInput
	if err := readJSON(r, &in); err != nil {
		s.fail(w, err)
		return
	}
	if in.Username == nil || strings.TrimSpace(*in.Username) == "" || in.DisplayName == nil || strings.TrimSpace(*in.DisplayName) == "" || in.Roles == nil {
		writeErr(w, http.StatusBadRequest, "invalid", "用户名、姓名和角色必填")
		return
	}
	if in.Enterprises == nil {
		in.Enterprises = &[]string{}
	}
	if err := s.validateUser(r.Context(), p, &in); err != nil {
		s.fail(w, err)
		return
	}
	pw, generated := in.Password, false
	if pw == "" {
		pw, generated = randomPassword(), true
	}
	if err := auth.CheckPasswordPolicy(pw); err != nil {
		writeErr(w, http.StatusBadRequest, "password", err.Error())
		return
	}
	hash, err := auth.HashPassword(pw)
	if err != nil {
		s.fail(w, err)
		return
	}
	id := app.NewID()
	str := func(v *string) string {
		if v == nil {
			return ""
		}
		return strings.TrimSpace(*v)
	}
	err = s.A.Tx(r.Context(), func(tx pgx.Tx) error {
		_, err := tx.Exec(r.Context(), `INSERT INTO app_user(id, org_id, username, display_name, password_hash, roles, enterprise_ids, phone, cert_no, must_change_pw)
			VALUES ($1,$2,$3,$4,$5,$6,$7::uuid[],$8,$9,true)`, id, p.OrgID, str(in.Username), str(in.DisplayName), hash, *in.Roles, *in.Enterprises, str(in.Phone), str(in.CertNo))
		if err != nil {
			if strings.Contains(err.Error(), "app_user_username_key") {
				return app.Fail("username", "用户名已存在")
			}
			return err
		}
		return s.A.Audit(r.Context(), tx, p, "create", "app_user", id, "", map[string]any{"username": str(in.Username), "roles": *in.Roles, "enterprise_ids": *in.Enterprises})
	})
	if err != nil {
		s.fail(w, err)
		return
	}
	out := map[string]any{"id": id}
	if generated {
		out["initial_password"] = pw // shown once; the user must change it at first login
	}
	writeJSON(w, http.StatusCreated, out)
}

func (s *Server) userInOrg(ctx context.Context, p *auth.Principal, id string) bool {
	if _, err := uuid.Parse(id); err != nil {
		return false
	}
	var ok bool
	_ = s.A.DB.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM app_user WHERE id = $1 AND org_id = $2)`, id, p.OrgID).Scan(&ok)
	return ok
}

func (s *Server) updateUser(w http.ResponseWriter, r *http.Request) {
	if !need(w, r, auth.PermAdminUsers) {
		return
	}
	p := principal(r)
	id := chi.URLParam(r, "id")
	if !s.userInOrg(r.Context(), p, id) {
		writeErr(w, http.StatusNotFound, "not_found", "用户不存在")
		return
	}
	var in userInput
	if err := readJSON(r, &in); err != nil {
		s.fail(w, err)
		return
	}
	if in.Roles != nil && in.Enterprises == nil {
		var cur []string
		_ = s.A.DB.QueryRow(r.Context(), `SELECT enterprise_ids::text[] FROM app_user WHERE id = $1`, id).Scan(&cur)
		in.Enterprises = &cur
	}
	if err := s.validateUser(r.Context(), p, &in); err != nil {
		s.fail(w, err)
		return
	}
	if id == p.UserID {
		if in.Active != nil && !*in.Active {
			writeErr(w, http.StatusBadRequest, "self", "不能停用自己的账号")
			return
		}
		if in.Roles != nil && !contains(*in.Roles, "admin") && contains(p.Roles, "admin") {
			writeErr(w, http.StatusBadRequest, "self", "不能取消自己的管理员角色")
			return
		}
	}
	sets, args := []string{}, []any{id}
	add := func(col string, v any) {
		args = append(args, v)
		sets = append(sets, col+" = $"+strconv.Itoa(len(args)))
	}
	if in.DisplayName != nil {
		add("display_name", strings.TrimSpace(*in.DisplayName))
	}
	if in.Roles != nil {
		add("roles", *in.Roles)
	}
	if in.Enterprises != nil {
		args = append(args, *in.Enterprises)
		sets = append(sets, "enterprise_ids = $"+strconv.Itoa(len(args))+"::uuid[]")
	}
	if in.Phone != nil {
		add("phone", strings.TrimSpace(*in.Phone))
	}
	if in.CertNo != nil {
		add("cert_no", strings.TrimSpace(*in.CertNo))
	}
	if in.Active != nil {
		add("active", *in.Active)
	}
	if len(sets) == 0 {
		writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
		return
	}
	err := s.A.Tx(r.Context(), func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `UPDATE app_user SET `+strings.Join(sets, ", ")+` WHERE id = $1`, args...); err != nil {
			return err
		}
		if in.Active != nil && !*in.Active || in.Roles != nil || in.Enterprises != nil {
			// Permissions changed: end the user's sessions so they take effect at once.
			if _, err := tx.Exec(r.Context(), `DELETE FROM app_session WHERE user_id = $1`, id); err != nil {
				return err
			}
		}
		in.Password = ""
		return s.A.Audit(r.Context(), tx, p, "update", "app_user", id, "", in)
	})
	reply(s, w, map[string]bool{"ok": true}, err)
}

func contains(list []string, v string) bool {
	for _, x := range list {
		if x == v {
			return true
		}
	}
	return false
}

func (s *Server) resetPassword(w http.ResponseWriter, r *http.Request) {
	if !need(w, r, auth.PermAdminUsers) {
		return
	}
	p := principal(r)
	id := chi.URLParam(r, "id")
	if !s.userInOrg(r.Context(), p, id) {
		writeErr(w, http.StatusNotFound, "not_found", "用户不存在")
		return
	}
	pw := randomPassword()
	hash, err := auth.HashPassword(pw)
	if err != nil {
		s.fail(w, err)
		return
	}
	err = s.A.Tx(r.Context(), func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `UPDATE app_user SET password_hash = $2, must_change_pw = true, failed_logins = 0, locked_until = NULL WHERE id = $1`, id, hash); err != nil {
			return err
		}
		if _, err := tx.Exec(r.Context(), `DELETE FROM app_session WHERE user_id = $1`, id); err != nil {
			return err
		}
		return s.A.Audit(r.Context(), tx, p, "reset_password", "app_user", id, "", nil)
	})
	reply(s, w, map[string]string{"initial_password": pw}, err)
}

func (s *Server) listAudit(w http.ResponseWriter, r *http.Request) {
	if !need(w, r, auth.PermAdminAudit) {
		return
	}
	p := principal(r)
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	args := []any{p.OrgID}
	where := []string{"(a.user_id IN (SELECT id FROM app_user WHERE org_id = $1) OR a.enterprise_id IN (SELECT id FROM enterprise WHERE org_id = $1))"}
	if v := q.Get("entity"); v != "" {
		args = append(args, v)
		where = append(where, "a.entity = $"+strconv.Itoa(len(args)))
	}
	if v := q.Get("entity_id"); v != "" {
		args = append(args, v)
		where = append(where, "a.entity_id = $"+strconv.Itoa(len(args)))
	}
	if v, err := strconv.ParseInt(q.Get("before"), 10, 64); err == nil {
		args = append(args, v)
		where = append(where, "a.seq < $"+strconv.Itoa(len(args)))
	}
	if !p.AllEnterprises() {
		args = append(args, p.Enterprises)
		where = append(where, "a.enterprise_id = ANY($"+strconv.Itoa(len(args))+"::uuid[])")
	}
	args = append(args, limit)
	rows, err := s.A.DB.Query(r.Context(), `SELECT to_jsonb(a) - 'hash' - 'prev_hash' || jsonb_build_object('user', (SELECT display_name FROM app_user u WHERE u.id = a.user_id))
		FROM audit_log a WHERE `+strings.Join(where, " AND ")+` ORDER BY a.seq DESC LIMIT $`+strconv.Itoa(len(args)), args...)
	if err != nil {
		s.fail(w, err)
		return
	}
	defer rows.Close()
	items := []json.RawMessage{}
	for rows.Next() {
		var b json.RawMessage
		if err := rows.Scan(&b); err != nil {
			s.fail(w, err)
			return
		}
		items = append(items, b)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items})
}

func (s *Server) verifyAudit(w http.ResponseWriter, r *http.Request) {
	if !need(w, r, auth.PermAdminAudit) {
		return
	}
	res, err := audit.Verify(r.Context(), s.A.DB)
	reply(s, w, res, err)
}

// settingKeys lists the settings an administrator may change, with their checks.
var settingKeys = map[string]func(json.RawMessage) bool{
	"qc.min_dwell_seconds":   isNumber,
	"qc.min_gap_seconds":     isNumber,
	"qc.frequency_basis":     isOneOf(ldar.FrequencyBases),
	"qc.frequency_extension": isOneOf(ldar.FrequencyExtensions),
	"report.org_name":        isString,
	"report.cma_no":          isString,
	"numbering.rule":         isString,
}

func isNumber(b json.RawMessage) bool { var v float64; return json.Unmarshal(b, &v) == nil && v >= 0 }
func isOneOf(list []string) func(json.RawMessage) bool {
	return func(b json.RawMessage) bool {
		var v string
		return json.Unmarshal(b, &v) == nil && slices.Contains(list, v)
	}
}
func isString(b json.RawMessage) bool {
	var v string
	return json.Unmarshal(b, &v) == nil && len(v) < 500
}
func isBool(b json.RawMessage) bool { var v bool; return json.Unmarshal(b, &v) == nil }

func (s *Server) getSettings(w http.ResponseWriter, r *http.Request) {
	if !need(w, r, auth.PermAdminSettings) {
		return
	}
	rows, err := s.A.DB.Query(r.Context(), `SELECT key, value FROM org_setting WHERE org_id = $1 ORDER BY key`, principal(r).OrgID)
	if err != nil {
		s.fail(w, err)
		return
	}
	defer rows.Close()
	out := map[string]json.RawMessage{}
	for rows.Next() {
		var k string
		var v json.RawMessage
		if err := rows.Scan(&k, &v); err != nil {
			s.fail(w, err)
			return
		}
		out[k] = v
	}
	keys := make([]string, 0, len(settingKeys))
	for k := range settingKeys {
		keys = append(keys, k)
	}
	writeJSON(w, http.StatusOK, map[string]any{"values": out, "keys": keys})
}

func (s *Server) putSetting(w http.ResponseWriter, r *http.Request) {
	if !need(w, r, auth.PermAdminSettings) {
		return
	}
	key := chi.URLParam(r, "key")
	check, ok := settingKeys[key]
	if !ok {
		writeErr(w, http.StatusBadRequest, "key", "不支持的设置项")
		return
	}
	var v json.RawMessage
	if err := readJSON(r, &v); err != nil || !check(v) {
		writeErr(w, http.StatusBadRequest, "value", "设置值无效")
		return
	}
	p := principal(r)
	err := s.A.Tx(r.Context(), func(tx pgx.Tx) error {
		if _, err := tx.Exec(r.Context(), `INSERT INTO org_setting(org_id, key, value) VALUES ($1, $2, $3)
			ON CONFLICT (org_id, key) DO UPDATE SET value = $3, updated_at = now()`, p.OrgID, key, string(v)); err != nil {
			return err
		}
		return s.A.Audit(r.Context(), tx, p, "setting", "setting", key, "", map[string]any{"value": v})
	})
	reply(s, w, map[string]bool{"ok": true}, err)
}

func (s *Server) aiInfo(w http.ResponseWriter, r *http.Request) {
	if !need(w, r, auth.PermAdminSettings) {
		return
	}
	used, _ := s.A.AI.UsedThisMonth(r.Context())
	writeJSON(w, http.StatusOK, map[string]any{"gateway": s.A.AI.Info(), "used_this_month": used})
}
