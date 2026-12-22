package api

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
)

// API tokens (for scripts and MCP clients) belong to the signed-in user; creating one asks
// for the password again, and the token is shown only once.
func init() { register(tokenRoutes) }

func tokenRoutes(s *Server, r chi.Router) {
	r.Get("/api/auth/tokens", func(w http.ResponseWriter, r *http.Request) {
		out, err := auth.APITokens(r.Context(), s.A.DB, principal(r).UserID)
		reply(s, w, map[string]any{"items": out}, err)
	})
	r.Post("/api/auth/tokens", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Name     string `json:"name"`
			Password string `json:"password"`
			Days     int    `json:"days"`
		}
		if err := readJSON(r, &in); err != nil {
			s.fail(w, err)
			return
		}
		in.Name = strings.TrimSpace(in.Name)
		if in.Name == "" || len([]rune(in.Name)) > 60 {
			writeErr(w, http.StatusBadRequest, "name", "请填写令牌名称（最多 60 字），例如“MCP 客户端”")
			return
		}
		p := principal(r)
		tok, t, err := auth.CreateAPIToken(r.Context(), s.A.DB, p.UserID, in.Password, in.Name, in.Days)
		if errors.Is(err, auth.ErrBadCredentials) {
			writeErr(w, http.StatusBadRequest, "password", "密码不正确")
			return
		}
		if err != nil {
			s.fail(w, err)
			return
		}
		_ = s.A.Tx(r.Context(), func(tx pgx.Tx) error {
			return s.A.Audit(r.Context(), tx, p, "create", "api_token", t.ID, "", map[string]any{"name": t.Name, "expires_at": t.ExpiresAt})
		})
		writeJSON(w, http.StatusCreated, map[string]any{"token": tok, "item": t})
	})
	r.Delete("/api/auth/tokens/{id}", func(w http.ResponseWriter, r *http.Request) {
		p := principal(r)
		found, err := auth.RevokeAPIToken(r.Context(), s.A.DB, p.UserID, chi.URLParam(r, "id"))
		if err == nil && !found {
			writeErr(w, http.StatusNotFound, "not_found", "记录不存在")
			return
		}
		if err == nil {
			_ = s.A.Tx(r.Context(), func(tx pgx.Tx) error {
				return s.A.Audit(r.Context(), tx, p, "delete", "api_token", chi.URLParam(r, "id"), "", nil)
			})
		}
		reply(s, w, map[string]bool{"ok": true}, err)
	})
}
