package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/ext"
)

// Runtime extensions and AI customization (docs/design-ai-customization.md). Change sets need
// admin.settings; reports need the read permissions of the entities they touch.

func init() { register(extRoutes) }

func extRoutes(s *Server, r chi.Router) {
	r.Get("/api/ext", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.X.GetState(r.Context(), principal(r))
		reply(s, w, out, err)
	})
	r.Post("/api/ext/enabled", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Enabled bool `json:"enabled"`
		}
		if err := readJSON(r, &in); err != nil {
			s.fail(w, err)
			return
		}
		out, err := s.X.SetEnabled(r.Context(), principal(r), in.Enabled)
		reply(s, w, out, err)
	})
	r.Get("/api/ext/changesets", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.X.List(r.Context(), principal(r))
		reply(s, w, map[string]any{"items": out}, err)
	})
	r.Post("/api/ext/changesets", func(w http.ResponseWriter, r *http.Request) {
		var in ext.Draft
		if err := readJSON(r, &in); err != nil {
			s.fail(w, err)
			return
		}
		out, err := s.X.Create(r.Context(), principal(r), in, "human")
		reply(s, w, out, err)
	})
	r.Post("/api/ext/validate", func(w http.ResponseWriter, r *http.Request) {
		var in ext.Content
		if err := readJSON(r, &in); err != nil {
			s.fail(w, err)
			return
		}
		out, err := s.X.Validate(r.Context(), principal(r), in)
		reply(s, w, map[string]any{"problems": out}, err)
	})
	r.Post("/api/ext/generate", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Request string `json:"request"`
		}
		if err := readJSON(r, &in); err != nil {
			s.fail(w, err)
			return
		}
		out, err := s.X.Generate(r.Context(), principal(r), in.Request)
		reply(s, w, out, err)
	})
	r.Get("/api/ext/changesets/{id}", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.X.Get(r.Context(), principal(r), chi.URLParam(r, "id"))
		reply(s, w, out, err)
	})
	r.Put("/api/ext/changesets/{id}", func(w http.ResponseWriter, r *http.Request) {
		var in ext.Draft
		if err := readJSON(r, &in); err != nil {
			s.fail(w, err)
			return
		}
		out, err := s.X.Update(r.Context(), principal(r), chi.URLParam(r, "id"), in)
		reply(s, w, out, err)
	})
	r.Post("/api/ext/changesets/{id}/trial", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.X.Trial(r.Context(), principal(r), chi.URLParam(r, "id"))
		reply(s, w, out, err)
	})
	r.Post("/api/ext/changesets/{id}/approve", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Ticks []int `json:"ticks"`
		}
		if err := readJSON(r, &in); err != nil {
			s.fail(w, err)
			return
		}
		out, err := s.X.Approve(r.Context(), principal(r), chi.URLParam(r, "id"), in.Ticks)
		reply(s, w, out, err)
	})
	r.Post("/api/ext/changesets/{id}/publish", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.X.Publish(r.Context(), principal(r), chi.URLParam(r, "id"))
		reply(s, w, out, err)
	})
	r.Post("/api/ext/changesets/{id}/rollback", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.X.Rollback(r.Context(), principal(r), chi.URLParam(r, "id"))
		reply(s, w, out, err)
	})
	r.Post("/api/ext/changesets/{id}/discard", func(w http.ResponseWriter, r *http.Request) {
		err := s.X.Discard(r.Context(), principal(r), chi.URLParam(r, "id"))
		reply(s, w, map[string]any{"ok": true}, err)
	})
	r.Get("/api/ext/reports", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.X.Reports(r.Context(), principal(r))
		reply(s, w, map[string]any{"items": out, "note": ext.ReportNote}, err)
	})
	r.Get("/api/ext/reports/{name}", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.X.RunReport(r.Context(), principal(r), chi.URLParam(r, "name"), r.URL.Query().Get("enterprise_id"))
		reply(s, w, out, err)
	})
}
