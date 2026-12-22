package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/agent"
	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/kb"
)

func init() { register(agentRoutes) }

func agentRoutes(s *Server, r chi.Router) {
	if s.G == nil {
		return
	}
	r.Post("/api/assistant", func(w http.ResponseWriter, r *http.Request) {
		var in agent.AskInput
		if err := readJSON(r, &in); err != nil {
			s.fail(w, err)
			return
		}
		out, err := s.G.Ask(r.Context(), principal(r), in)
		reply(s, w, out, err)
	})
	r.Post("/api/assistant/{id}/feedback", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Value int `json:"value"`
		}
		if err := readJSON(r, &in); err != nil {
			s.fail(w, err)
			return
		}
		err := s.G.Feedback(r.Context(), principal(r), chi.URLParam(r, "id"), in.Value)
		reply(s, w, map[string]bool{"ok": true}, err)
	})
	r.Get("/api/search", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.G.Search(r.Context(), principal(r), r.URL.Query().Get("enterprise_id"), r.URL.Query().Get("q"))
		reply(s, w, map[string]any{"items": out}, err)
	})
	r.Get("/api/ai/skills", func(w http.ResponseWriter, r *http.Request) {
		p := principal(r)
		type skill struct {
			Name        string         `json:"name"`
			Title       string         `json:"title"`
			Description string         `json:"description"`
			Worker      string         `json:"worker"`
			Level       string         `json:"level"`
			Params      map[string]any `json:"params"`
		}
		out := []skill{}
		for _, t := range s.G.Tools(r.Context(), p) {
			out = append(out, skill{t.Name, t.Title, t.Description, t.Worker, t.Level, t.Params})
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": out, "ai": s.A.AI.Enabled()})
	})
	r.Post("/api/ai/skills/{name}/run", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Enterprise string          `json:"enterprise_id"`
			Args       json.RawMessage `json:"args"`
		}
		if err := readJSON(r, &in); err != nil {
			s.fail(w, err)
			return
		}
		out, err := s.G.Run(r.Context(), principal(r), agent.Context{Enterprise: in.Enterprise}, chi.URLParam(r, "name"), in.Args)
		if err != nil {
			s.fail(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"data": out.Data, "links": out.Links})
	})

	// Digital employees: drafts queue and their record.
	r.Get("/api/ai/drafts", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		limit, _ := strconv.Atoi(q.Get("limit"))
		items, total, err := s.G.Drafts(r.Context(), principal(r), agent.DraftFilter{Enterprise: q.Get("enterprise_id"), Status: q.Get("status"),
			Worker: q.Get("worker"), Feature: q.Get("feature"), Limit: limit})
		reply(s, w, map[string]any{"items": items, "total": total}, err)
	})
	r.Get("/api/ai/drafts/{id}", func(w http.ResponseWriter, r *http.Request) {
		d, err := s.G.Draft(r.Context(), principal(r), chi.URLParam(r, "id"))
		reply(s, w, d, err)
	})
	r.Post("/api/ai/drafts/{id}/review", func(w http.ResponseWriter, r *http.Request) {
		var in agent.ReviewInput
		if err := readJSON(r, &in); err != nil {
			s.fail(w, err)
			return
		}
		d, err := s.G.Review(r.Context(), principal(r), chi.URLParam(r, "id"), in)
		reply(s, w, d, err)
	})
	r.Get("/api/ai/workers", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.G.Stats(r.Context(), principal(r), r.URL.Query().Get("enterprise_id"))
		reply(s, w, out, err)
	})

	r.Post("/api/import/ledger/ai-map", func(w http.ResponseWriter, r *http.Request) {
		data, ok := s.ledgerUpload(w, r)
		if !ok {
			return
		}
		out, err := s.G.ImportMapping(r.Context(), principal(r), r.FormValue("enterprise_id"), data)
		reply(s, w, out, err)
	})

	// Regulation knowledge base.
	r.Get("/api/kb/search", func(w http.ResponseWriter, r *http.Request) {
		k, _ := strconv.Atoi(r.URL.Query().Get("k"))
		if k <= 0 || k > 20 {
			k = 8
		}
		hits, err := s.G.KB.Search(r.Context(), principal(r).OrgID, r.URL.Query().Get("q"), k)
		if hits == nil {
			hits = []kb.Hit{}
		}
		reply(s, w, map[string]any{"items": hits, "builtin": len(s.G.KB.Builtin())}, err)
	})
	r.Get("/api/kb/docs", func(w http.ResponseWriter, r *http.Request) {
		rows, err := s.A.DB.Query(r.Context(), `SELECT id::text, title, source, url, chunks, to_char(created_at, 'YYYY-MM-DD HH24:MI') FROM kb_doc WHERE org_id = $1 ORDER BY created_at DESC`, principal(r).OrgID)
		if err != nil {
			s.fail(w, err)
			return
		}
		defer rows.Close()
		out := []kb.Doc{}
		for rows.Next() {
			var d kb.Doc
			if err := rows.Scan(&d.ID, &d.Title, &d.Source, &d.URL, &d.Chunks, &d.CreatedAt); err != nil {
				s.fail(w, err)
				return
			}
			out = append(out, d)
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": out})
	})
	r.Post("/api/kb/docs", func(w http.ResponseWriter, r *http.Request) {
		p := principal(r)
		if !p.Can(auth.PermAdminSettings) {
			writeErr(w, http.StatusForbidden, "forbidden", "没有权限")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 20<<20)
		f, hdr, err := r.FormFile("file")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "file", "缺少文件或文件过大（上限 20 MB）")
			return
		}
		defer f.Close()
		data, err := io.ReadAll(f)
		if err != nil {
			s.fail(w, err)
			return
		}
		text, err := kb.TextOf(hdr.Filename, data)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "file", err.Error())
			return
		}
		title := strings.TrimSpace(r.FormValue("title"))
		if title == "" {
			title = strings.TrimSuffix(hdr.Filename, "."+lastExt(hdr.Filename))
		}
		info, err := s.A.Files.PutBytes(r.Context(), hdr.Filename, data, p.UserID, p.OrgID)
		if err != nil {
			s.fail(w, err)
			return
		}
		id := app.NewID()
		var n int
		err = s.A.Tx(r.Context(), func(tx pgx.Tx) error {
			var err error
			n, err = kb.AddDoc(r.Context(), tx, id, p.OrgID, p.UserID, title, strings.TrimSpace(r.FormValue("source")), strings.TrimSpace(r.FormValue("url")), info.SHA256, text, app.NewID)
			if err != nil {
				return err
			}
			return s.A.Audit(r.Context(), tx, p, "create", "kb_doc", id, "", map[string]any{"title": title, "chunks": n, "sha256": info.SHA256})
		})
		if errors.Is(err, kb.ErrEmpty) {
			writeErr(w, http.StatusBadRequest, "file", err.Error())
			return
		}
		if err != nil {
			s.fail(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"id": id, "chunks": n})
	})
	r.Delete("/api/kb/docs/{id}", func(w http.ResponseWriter, r *http.Request) {
		p := principal(r)
		if !p.Can(auth.PermAdminSettings) {
			writeErr(w, http.StatusForbidden, "forbidden", "没有权限")
			return
		}
		id := chi.URLParam(r, "id")
		err := s.A.Tx(r.Context(), func(tx pgx.Tx) error {
			var title string
			if err := tx.QueryRow(r.Context(), `DELETE FROM kb_doc WHERE id::text = $1 AND org_id = $2 RETURNING title`, id, p.OrgID).Scan(&title); err != nil {
				if errors.Is(err, pgx.ErrNoRows) {
					return app.ErrNotFound
				}
				return err
			}
			return s.A.Audit(r.Context(), tx, p, "delete", "kb_doc", id, "", map[string]any{"title": title})
		})
		reply(s, w, map[string]bool{"ok": true}, err)
	})
}

func lastExt(name string) string {
	if i := strings.LastIndex(name, "."); i >= 0 {
		return name[i+1:]
	}
	return ""
}
