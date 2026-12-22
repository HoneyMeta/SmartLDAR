// Package api is the HTTP API. JSON in, JSON out. State-changing requests authenticated by
// cookie must carry the X-SmartLDAR header (CSRF protection); Bearer-token clients need not.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/agent"
	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/ext"
	"github.com/HoneyMeta/SmartLDAR/server/internal/ldar"
	"github.com/HoneyMeta/SmartLDAR/server/internal/meta"
	"github.com/HoneyMeta/SmartLDAR/server/internal/report"
)

const cookieName = "smartldar_session"

type ctxKey int

const principalKey ctxKey = 1

// Server holds the handlers.
type Server struct {
	A     *app.App
	Store *meta.Store
	L     *ldar.Service
	R     *report.Service
	G     *agent.Agent // assistant, skills and knowledge base (nil: routes not registered)
	X     *ext.Service // runtime extensions (created by Router when nil)

	origin string // scheme://host of SMARTLDAR_PUBLIC_URL, "" when not set
}

// publicOrigin is the scheme://host[:port] of a public URL.
func publicOrigin(u string) string {
	pu, err := url.Parse(strings.TrimSpace(u))
	if err != nil || pu.Scheme == "" || pu.Host == "" {
		return ""
	}
	return strings.ToLower(pu.Scheme + "://" + pu.Host)
}

// principal returns the caller.
func principal(r *http.Request) *auth.Principal {
	p, _ := r.Context().Value(principalKey).(*auth.Principal)
	return p
}

// Router builds the HTTP handler. webFS serves the web client (may be nil).
func (s *Server) Router(webFS fs.FS) http.Handler {
	if s.X == nil {
		s.X = ext.New(s.A, s.Store)
	}
	if s.G != nil && s.G.X == nil {
		s.G.X = s.X
	}
	s.origin = publicOrigin(s.A.Cfg.PublicURL)
	r := chi.NewRouter()
	r.Use(s.headers, s.recoverer, s.logger, s.authenticate)

	r.Get("/api/health", s.health)
	r.Post("/api/auth/login", s.login)
	r.Group(func(r chi.Router) {
		r.Use(s.requireAuth)
		r.Post("/api/auth/logout", s.logout)
		r.Get("/api/auth/me", s.me)
		r.Post("/api/auth/password", s.changePassword)
		r.Get("/api/meta", s.metaAll)
		r.Get("/api/e/{entity}", s.list)
		r.Post("/api/e/{entity}", s.create)
		r.Get("/api/e/{entity}/{id}", s.get)
		r.Patch("/api/e/{entity}/{id}", s.update)
		r.Delete("/api/e/{entity}/{id}", s.delete)
		s.routes(r)
	})
	if webFS != nil {
		r.Handle("/*", spa(webFS))
	}
	return r
}

// csp fits the built web UI: scripts, styles and requests go to the server itself (Element Plus
// sets inline styles), images also come from data: and blob: URLs (previews, exports).
const csp = "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; " +
	"font-src 'self' data:; connect-src 'self'; object-src 'none'; base-uri 'self'; form-action 'self'; frame-ancestors 'none'"

// headers sets the security headers of every response. HSTS only when the server is configured for
// HTTPS (secure cookies), so a plain-HTTP intranet install does not lock browsers out.
func (s *Server) headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Referrer-Policy", "same-origin")
		h.Set("Content-Security-Policy", csp)
		if s.A.Cfg.SecureCookie {
			h.Set("Strict-Transport-Security", "max-age=31536000")
		}
		// With SMARTLDAR_PUBLIC_URL set, a browser request that changes something must come from
		// that origin (a second CSRF guard besides X-SmartLDAR). Native clients send no Origin.
		if o := r.Header.Get("Origin"); o != "" && s.origin != "" && r.Method != http.MethodGet && r.Method != http.MethodHead && r.Method != http.MethodOptions &&
			!strings.EqualFold(strings.TrimRight(o, "/"), s.origin) {
			writeErr(w, http.StatusForbidden, "origin", "请求来源与服务器地址不符")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// routes registers the domain endpoints (see the other files of this package).
func (s *Server) routes(r chi.Router) {
	for _, reg := range registrars {
		reg(s, r)
	}
}

var registrars []func(*Server, chi.Router)

func register(f func(*Server, chi.Router)) { registrars = append(registrars, f) }

func (s *Server) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if v := recover(); v != nil {
				s.A.Log.Error("panic", "err", v, "path", r.URL.Path, "stack", string(debug.Stack()))
				writeErr(w, http.StatusInternalServerError, "internal", "服务器内部错误")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func (s *Server) logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, "/api/") {
			next.ServeHTTP(w, r)
			return
		}
		start := time.Now()
		sw := &statusWriter{ResponseWriter: w, status: 200}
		next.ServeHTTP(sw, r)
		lvl := slog.LevelDebug
		if sw.status >= 500 {
			lvl = slog.LevelError
		}
		s.A.Log.Log(r.Context(), lvl, "http", "method", r.Method, "path", r.URL.Path, "status", sw.status, "ms", time.Since(start).Milliseconds())
	})
}

func bearer(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if strings.HasPrefix(h, "Bearer ") {
		return strings.TrimSpace(h[7:])
	}
	return ""
}

func (s *Server) authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		tok := bearer(r)
		viaCookie := false
		if tok == "" {
			if c, err := r.Cookie(cookieName); err == nil {
				tok = c.Value
				viaCookie = true
			}
		}
		if tok != "" {
			p, err := auth.Resolve(r.Context(), s.A.DB, tok)
			if err != nil {
				writeErr(w, http.StatusInternalServerError, "internal", "认证服务不可用")
				return
			}
			if p != nil {
				if viaCookie && r.Method != http.MethodGet && r.Method != http.MethodHead && r.Header.Get("X-SmartLDAR") == "" {
					writeErr(w, http.StatusForbidden, "csrf", "缺少请求头 X-SmartLDAR")
					return
				}
				r = r.WithContext(context.WithValue(r.Context(), principalKey, p))
			}
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if principal(r) == nil {
			writeErr(w, http.StatusUnauthorized, "unauthorized", "请先登录")
			return
		}
		next.ServeHTTP(w, r)
	})
}

// need returns false and writes 403 when the caller lacks the permission.
func need(w http.ResponseWriter, r *http.Request, perm string) bool {
	if !principal(r).Can(perm) {
		writeErr(w, http.StatusForbidden, "forbidden", "没有权限")
		return false
	}
	return true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeErr(w http.ResponseWriter, status int, code, msg string) {
	writeJSON(w, status, map[string]any{"error": map[string]string{"code": code, "message": msg}})
}

// fail maps service errors to responses.
func (s *Server) fail(w http.ResponseWriter, err error) {
	var ve *meta.ValidationError
	var ue *app.UserError
	switch {
	case errors.As(err, &ve):
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": map[string]string{"code": "invalid", "field": ve.Field, "message": ve.Msg}})
	case errors.As(err, &ue) && ue.Code == "busy":
		writeJSON(w, http.StatusTooManyRequests, map[string]any{"error": map[string]string{"code": ue.Code, "message": ue.Msg}})
	case errors.As(err, &ue):
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": map[string]string{"code": ue.Code, "message": ue.Msg}})
	case errors.Is(err, meta.ErrNotFound), errors.Is(err, app.ErrNotFound):
		writeErr(w, http.StatusNotFound, "not_found", "记录不存在")
	case errors.Is(err, meta.ErrForbidden), errors.Is(err, app.ErrForbidden):
		writeErr(w, http.StatusForbidden, "forbidden", "没有权限")
	case errors.Is(err, app.ErrCommercial):
		writeErr(w, http.StatusNotFound, "commercial", "此功能属于商业版")
	default:
		s.A.Log.Error("request failed", "err", err)
		writeErr(w, http.StatusInternalServerError, "internal", "服务器内部错误")
	}
}

func readJSON(r *http.Request, v any) error {
	dec := json.NewDecoder(http.MaxBytesReader(nil, r.Body, 32<<20))
	if err := dec.Decode(v); err != nil {
		return &app.UserError{Code: "bad_json", Msg: "请求格式错误"}
	}
	return nil
}

func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()
	dbOK := s.A.DB.Ping(ctx) == nil
	status := http.StatusOK
	if !dbOK {
		status = http.StatusServiceUnavailable // container and load-balancer checks see the database outage
	}
	writeJSON(w, status, map[string]any{"ok": dbOK, "version": app.Version, "edition": app.Edition, "ai": s.A.AI.Enabled(), "demo": s.A.Cfg.Demo})
}

func (s *Server) login(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Kind     string `json:"kind"`
		DeviceID string `json:"device_id"`
	}
	if err := readJSON(r, &in); err != nil {
		s.fail(w, err)
		return
	}
	kind := in.Kind
	if kind != "mobile" && kind != "api" {
		kind = "web"
	}
	tok, p, err := auth.Login(r.Context(), s.A.DB, strings.TrimSpace(in.Username), in.Password, kind, in.DeviceID)
	if err != nil {
		if errors.Is(err, auth.ErrBadCredentials) || errors.Is(err, auth.ErrLocked) || errors.Is(err, auth.ErrInactive) {
			writeErr(w, http.StatusUnauthorized, "login_failed", err.Error())
			return
		}
		s.fail(w, err)
		return
	}
	out := map[string]any{"user": p}
	if kind == "web" {
		http.SetCookie(w, &http.Cookie{Name: cookieName, Value: tok, Path: "/", HttpOnly: true, Secure: s.A.Cfg.SecureCookie, SameSite: http.SameSiteLaxMode, MaxAge: 12 * 3600})
	} else {
		out["token"] = tok
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) logout(w http.ResponseWriter, r *http.Request) {
	_ = auth.Logout(r.Context(), s.A.DB, principal(r).Session)
	http.SetCookie(w, &http.Cookie{Name: cookieName, Value: "", Path: "/", MaxAge: -1, HttpOnly: true})
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) me(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"user": principal(r)})
}

func (s *Server) changePassword(w http.ResponseWriter, r *http.Request) {
	var in struct{ Old, New string }
	if err := readJSON(r, &in); err != nil {
		s.fail(w, err)
		return
	}
	if err := auth.ChangePassword(r.Context(), s.A.DB, principal(r).UserID, in.Old, in.New); err != nil {
		writeErr(w, http.StatusBadRequest, "password", err.Error())
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

func (s *Server) metaAll(w http.ResponseWriter, r *http.Request) {
	p := principal(r)
	cat, err := s.X.Catalog(r.Context(), p)
	if err != nil {
		s.fail(w, err)
		return
	}
	var out []*meta.Entity
	for _, e := range cat.All() {
		if p.Can(e.ReadPerm) {
			out = append(out, e)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{"entities": out, "roles": auth.RoleNames()})
}

// entityOf returns the entity of the request from the caller's catalog (the static entities and
// the organization's published extensions).
func (s *Server) entityOf(w http.ResponseWriter, r *http.Request) *meta.Entity {
	cat, err := s.X.Catalog(r.Context(), principal(r))
	if err != nil {
		s.fail(w, err)
		return nil
	}
	e, ok := cat.Get(chi.URLParam(r, "entity"))
	if !ok {
		writeErr(w, http.StatusNotFound, "not_found", "未知实体")
		return nil
	}
	return e
}

func (s *Server) list(w http.ResponseWriter, r *http.Request) {
	e := s.entityOf(w, r)
	if e == nil {
		return
	}
	q := r.URL.Query()
	lp := meta.ListParams{Q: q.Get("q"), Sort: q.Get("sort"), Desc: q.Get("desc") == "1", All: q.Get("all") == "1", Filters: map[string]string{}}
	lp.Page, _ = strconv.Atoi(q.Get("page"))
	lp.Size, _ = strconv.Atoi(q.Get("size"))
	for k, v := range q {
		if strings.HasPrefix(k, "f.") && len(v) > 0 {
			lp.Filters[k[2:]] = v[0]
		}
	}
	res, err := s.Store.List(r.Context(), e, principal(r), lp)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, res)
}

func (s *Server) get(w http.ResponseWriter, r *http.Request) {
	e := s.entityOf(w, r)
	if e == nil {
		return
	}
	b, err := s.Store.Get(r.Context(), e, principal(r), chi.URLParam(r, "id"))
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) create(w http.ResponseWriter, r *http.Request) {
	e := s.entityOf(w, r)
	if e == nil {
		return
	}
	var in map[string]any
	if err := readJSON(r, &in); err != nil {
		s.fail(w, err)
		return
	}
	b, err := s.Store.Create(r.Context(), e, principal(r), in)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, b)
}

func (s *Server) update(w http.ResponseWriter, r *http.Request) {
	e := s.entityOf(w, r)
	if e == nil {
		return
	}
	var in map[string]any
	if err := readJSON(r, &in); err != nil {
		s.fail(w, err)
		return
	}
	b, err := s.Store.Update(r.Context(), e, principal(r), chi.URLParam(r, "id"), in)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, b)
}

func (s *Server) delete(w http.ResponseWriter, r *http.Request) {
	e := s.entityOf(w, r)
	if e == nil {
		return
	}
	if err := s.Store.Delete(r.Context(), e, principal(r), chi.URLParam(r, "id")); err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true})
}

// spa serves the built web client with index.html as the fallback route.
func spa(fsys fs.FS) http.Handler {
	_ = mime.AddExtensionType(".webmanifest", "application/manifest+json")
	files := http.FileServer(http.FS(fsys))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := strings.TrimPrefix(r.URL.Path, "/")
		if p == "" {
			p = "index.html"
		}
		if _, err := fs.Stat(fsys, p); err != nil {
			r2 := r.Clone(r.Context())
			r2.URL.Path = "/"
			w.Header().Set("Cache-Control", "no-cache")
			files.ServeHTTP(w, r2)
			return
		}
		if strings.HasPrefix(p, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}
		files.ServeHTTP(w, r)
	})
}
