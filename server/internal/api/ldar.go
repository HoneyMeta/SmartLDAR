package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/files"
	"github.com/HoneyMeta/SmartLDAR/server/internal/ldar"
)

func init() { register(ldarRoutes) }

func ldarRoutes(s *Server, r chi.Router) {
	r.Post("/api/files", s.uploadFile)
	r.Get("/api/files/{sha}", s.getFile)
	r.Get("/api/files/{sha}/thumb", s.getThumb)

	r.Post("/api/groups", s.createGroup)
	r.Get("/api/groups/{id}", s.groupDetail)
	r.Post("/api/groups/{id}/photos", s.addPhoto)
	r.Post("/api/groups/{id}/marking", s.saveMarking)
	r.Get("/api/photos/{id}/marked.jpg", s.markedPhoto)
	r.Get("/api/photos/{id}/layout", s.labelLayout)
	r.Get("/api/units/{id}/stats", s.unitStats)

	r.Post("/api/plans", s.createPlan)
	r.Post("/api/plans/preview", s.previewPlan)
	r.Get("/api/my/tasks", s.myTasks)
	r.Post("/api/photos/{id}/ai-marking", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.L.SuggestMarking(r.Context(), principal(r), chi.URLParam(r, "id"))
		reply(s, w, out, err)
	})
	r.Get("/api/my/tasks/{id}/bundle", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.L.TaskBundle(r.Context(), principal(r), chi.URLParam(r, "id"))
		reply(s, w, out, err)
	})
	r.Post("/api/devices", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID        string `json:"id"`
			Name      string `json:"name"`
			PublicKey string `json:"public_key"`
		}
		if err := readJSON(r, &in); err != nil {
			s.fail(w, err)
			return
		}
		err := s.L.RegisterDevice(r.Context(), principal(r), in.ID, in.Name, in.PublicKey)
		reply(s, w, map[string]any{"id": in.ID}, err)
	})
	r.Get("/api/tasks/{id}/points", s.taskPoints)
	r.Post("/api/detections", s.submitDetections)
	r.Post("/api/detections/{id}/void", s.voidDetection)

	r.Get("/api/repairs/{id}", s.repairDetail)
	r.Post("/api/repairs/{id}/actions", s.repairAction)
	r.Post("/api/repairs/{id}/delay", s.requestDelay)
	r.Post("/api/repairs/{id}/delay/review", s.reviewDelay)

	r.Post("/api/qc/checks", s.submitCheck)
	r.Post("/api/qc/background", s.submitBackground)

	r.Get("/api/selfcheck", s.selfCheck)
	r.Post("/api/selfcheck/overrides", s.addOverride)
	r.Post("/api/emission/runs", s.runEmission)
	r.Get("/api/emission/runs/{id}", s.runDetail)
	r.Get("/api/emission/runs/{id}/tax", s.taxEstimate)
	r.Post("/api/emission/estimate", func(w http.ResponseWriter, r *http.Request) {
		var in ldar.EstimateInput
		if err := readJSON(r, &in); err != nil {
			s.fail(w, err)
			return
		}
		out, err := s.L.EstimateEmission(principal(r), in)
		reply(s, w, out, err)
	})
	r.Get("/api/emission/estimate/ledger", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.L.LedgerCounts(r.Context(), principal(r), r.URL.Query().Get("enterprise_id"))
		reply(s, w, out, err)
	})
	r.Get("/api/analysis/leaks", func(w http.ResponseWriter, r *http.Request) {
		years := 1
		if v := r.URL.Query().Get("years"); v != "" {
			years, _ = strconv.Atoi(v)
		}
		out, err := s.L.AnalyseLeaks(r.Context(), principal(r), r.URL.Query().Get("enterprise_id"), years)
		reply(s, w, out, err)
	})

	r.Get("/api/dashboard", s.dashboard)
	r.Get("/api/pulse", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.L.Pulse(r.Context(), principal(r), r.URL.Query().Get("enterprise_id"))
		reply(s, w, out, err)
	})
	r.Get("/api/params", s.paramsInfo)
}

func (s *Server) uploadFile(w http.ResponseWriter, r *http.Request) {
	p := principal(r)
	if !p.Can(auth.PermLedgerWrite) && !p.Can(auth.PermDetectWrite) && !p.Can(auth.PermQCWrite) && !p.Can(auth.PermRepairWrite) {
		writeErr(w, http.StatusForbidden, "forbidden", "没有权限")
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, files.MaxSize+1<<20)
	f, hdr, err := r.FormFile("file")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "file", "缺少文件或文件过大（上限 40 MB）")
		return
	}
	defer f.Close()
	info, err := s.A.Files.Put(r.Context(), hdr.Filename, f, p.UserID, p.OrgID)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, info)
}

func (s *Server) readableFile(w http.ResponseWriter, r *http.Request) (string, bool) {
	sha := chi.URLParam(r, "sha")
	if !s.A.Files.Readable(r.Context(), sha, principal(r).OrgID) {
		writeErr(w, http.StatusNotFound, "not_found", "文件不存在")
		return "", false
	}
	return sha, true
}

func (s *Server) getFile(w http.ResponseWriter, r *http.Request) {
	sha, ok := s.readableFile(w, r)
	if !ok {
		return
	}
	info, err := s.A.Files.Lookup(r.Context(), sha)
	if err != nil {
		writeErr(w, http.StatusNotFound, "not_found", "文件不存在")
		return
	}
	f, err := s.A.Files.Open(sha)
	if err != nil {
		writeErr(w, http.StatusNotFound, "not_found", "文件不存在")
		return
	}
	defer f.Close()
	w.Header().Set("Content-Type", info.Mime)
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if !strings.HasPrefix(info.Mime, "image/") {
		w.Header().Set("Content-Disposition", "attachment")
	}
	http.ServeContent(w, r, "", time.Time{}, f)
}

func (s *Server) getThumb(w http.ResponseWriter, r *http.Request) {
	sha, ok := s.readableFile(w, r)
	if !ok {
		return
	}
	max, _ := strconv.Atoi(r.URL.Query().Get("max"))
	switch {
	case max <= 0:
		max = 480
	case max > 1600:
		max = 1600
	}
	b, err := s.A.Files.Thumbnail(sha, max)
	if err != nil {
		writeErr(w, http.StatusNotFound, "not_found", "无法生成缩略图")
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
	_, _ = w.Write(b)
}

func (s *Server) createGroup(w http.ResponseWriter, r *http.Request) {
	var in ldar.GroupInput
	if err := readJSON(r, &in); err != nil {
		s.fail(w, err)
		return
	}
	id, code, err := s.L.CreateGroup(r.Context(), principal(r), in)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": id, "code": code})
}

func (s *Server) groupDetail(w http.ResponseWriter, r *http.Request) {
	out, err := s.L.GroupDetail(r.Context(), principal(r), chi.URLParam(r, "id"))
	reply(s, w, out, err)
}

func (s *Server) addPhoto(w http.ResponseWriter, r *http.Request) {
	var in struct {
		ID        string     `json:"id"`
		SHA256    string     `json:"sha256"`
		Kind      string     `json:"kind"`
		TakenAt   *time.Time `json:"taken_at"`
		DeviceID  string     `json:"device_id"`
		ScopeNote string     `json:"scope_note"`
	}
	if err := readJSON(r, &in); err != nil {
		s.fail(w, err)
		return
	}
	id, version, dup, err := s.L.AddPhoto(r.Context(), principal(r), chi.URLParam(r, "id"), in.ID, in.SHA256, in.Kind, in.TakenAt, in.DeviceID, in.ScopeNote)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"id": id, "version": version, "duplicate": dup})
}

func (s *Server) saveMarking(w http.ResponseWriter, r *http.Request) {
	var in ldar.SaveMarking
	if err := readJSON(r, &in); err != nil {
		s.fail(w, err)
		return
	}
	out, err := s.L.SavePoints(r.Context(), principal(r), chi.URLParam(r, "id"), in)
	reply(s, w, out, err)
}

func (s *Server) markedPhoto(w http.ResponseWriter, r *http.Request) {
	max, _ := strconv.Atoi(r.URL.Query().Get("max"))
	b, err := s.L.RenderMarked(r.Context(), principal(r), chi.URLParam(r, "id"), max)
	if err != nil {
		s.fail(w, err)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(b)
}

func (s *Server) labelLayout(w http.ResponseWriter, r *http.Request) {
	out, err := s.L.LabelLayout(r.Context(), principal(r), chi.URLParam(r, "id"))
	reply(s, w, map[string]any{"points": out}, err)
}

func (s *Server) unitStats(w http.ResponseWriter, r *http.Request) {
	out, err := s.L.UnitStats(r.Context(), principal(r), chi.URLParam(r, "id"))
	reply(s, w, out, err)
}

func (s *Server) createPlan(w http.ResponseWriter, r *http.Request) {
	var in ldar.PlanInput
	if err := readJSON(r, &in); err != nil {
		s.fail(w, err)
		return
	}
	res, err := s.L.CreatePlan(r.Context(), principal(r), in)
	if err != nil {
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, res)
}

func (s *Server) previewPlan(w http.ResponseWriter, r *http.Request) {
	var in ldar.PlanInput
	if err := readJSON(r, &in); err != nil {
		s.fail(w, err)
		return
	}
	res, err := s.L.PreviewPlan(r.Context(), principal(r), in)
	reply(s, w, res, err)
}

func (s *Server) myTasks(w http.ResponseWriter, r *http.Request) {
	out, err := s.L.MyTasks(r.Context(), principal(r))
	reply(s, w, map[string]any{"items": out}, err)
}

func (s *Server) taskPoints(w http.ResponseWriter, r *http.Request) {
	out, err := s.L.TaskPoints(r.Context(), principal(r), chi.URLParam(r, "id"))
	reply(s, w, map[string]any{"items": out}, err)
}

func (s *Server) submitDetections(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Items []json.RawMessage `json:"items"`
	}
	if err := readJSON(r, &in); err != nil {
		s.fail(w, err)
		return
	}
	if len(in.Items) > 2000 {
		writeErr(w, http.StatusBadRequest, "too_many", "一次最多提交 2000 条")
		return
	}
	p := principal(r)
	if !p.Can(auth.PermDetectWrite) {
		writeErr(w, http.StatusForbidden, "forbidden", "没有权限")
		return
	}
	items := s.L.DecodeDetections(r.Context(), p, in.Items)
	writeJSON(w, http.StatusOK, map[string]any{"results": s.L.SubmitDetections(r.Context(), p, items)})
}

func (s *Server) voidDetection(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Reason     string `json:"reason"`
		ReplacedBy string `json:"replaced_by"`
	}
	if err := readJSON(r, &in); err != nil {
		s.fail(w, err)
		return
	}
	err := s.L.VoidDetection(r.Context(), principal(r), chi.URLParam(r, "id"), in.Reason, in.ReplacedBy)
	reply(s, w, map[string]bool{"ok": true}, err)
}

func (s *Server) repairDetail(w http.ResponseWriter, r *http.Request) {
	out, err := s.L.RepairDetail(r.Context(), principal(r), chi.URLParam(r, "id"))
	reply(s, w, out, err)
}

func (s *Server) repairAction(w http.ResponseWriter, r *http.Request) {
	var in ldar.RepairAction
	if err := readJSON(r, &in); err != nil {
		s.fail(w, err)
		return
	}
	err := s.L.AddRepairAction(r.Context(), principal(r), chi.URLParam(r, "id"), in)
	reply(s, w, map[string]bool{"ok": true}, err)
}

func (s *Server) requestDelay(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Reason string     `json:"reason"`
		Until  *time.Time `json:"until"`
	}
	if err := readJSON(r, &in); err != nil {
		s.fail(w, err)
		return
	}
	err := s.L.RequestDelay(r.Context(), principal(r), chi.URLParam(r, "id"), in.Reason, in.Until)
	reply(s, w, map[string]bool{"ok": true}, err)
}

func (s *Server) reviewDelay(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Approve bool   `json:"approve"`
		Note    string `json:"note"`
	}
	if err := readJSON(r, &in); err != nil {
		s.fail(w, err)
		return
	}
	err := s.L.ReviewDelay(r.Context(), principal(r), chi.URLParam(r, "id"), in.Approve, in.Note)
	reply(s, w, map[string]bool{"ok": true}, err)
}

func (s *Server) submitCheck(w http.ResponseWriter, r *http.Request) {
	var in ldar.CheckInput
	if err := readJSON(r, &in); err != nil {
		s.fail(w, err)
		return
	}
	out, err := s.L.SubmitCheck(r.Context(), principal(r), in)
	reply(s, w, out, err)
}

func (s *Server) submitBackground(w http.ResponseWriter, r *http.Request) {
	var in ldar.BackgroundInput
	if err := readJSON(r, &in); err != nil {
		s.fail(w, err)
		return
	}
	out, err := s.L.SubmitBackground(r.Context(), principal(r), in)
	reply(s, w, out, err)
}

func yearParam(r *http.Request, loc *time.Location) int {
	y, _ := strconv.Atoi(r.URL.Query().Get("year"))
	if y < 2000 || y > 2100 {
		y = time.Now().In(loc).Year()
	}
	return y
}

func (s *Server) addOverride(w http.ResponseWriter, r *http.Request) {
	var in ldar.OverrideInput
	if err := readJSON(r, &in); err != nil {
		s.fail(w, err)
		return
	}
	id, err := s.L.AddOverride(r.Context(), principal(r), in)
	reply(s, w, map[string]string{"id": id}, err)
}

func (s *Server) runEmission(w http.ResponseWriter, r *http.Request) {
	var in ldar.RunInput
	if err := readJSON(r, &in); err != nil {
		s.fail(w, err)
		return
	}
	out, err := s.L.RunEmission(r.Context(), principal(r), in)
	reply(s, w, out, err)
}

func (s *Server) runDetail(w http.ResponseWriter, r *http.Request) {
	out, err := s.L.RunDetail(r.Context(), principal(r), chi.URLParam(r, "id"))
	reply(s, w, out, err)
}

func (s *Server) taxEstimate(w http.ResponseWriter, r *http.Request) {
	out, err := s.L.TaxEstimate(r.Context(), principal(r), chi.URLParam(r, "id"))
	reply(s, w, out, err)
}

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	out, err := s.L.Dashboard(r.Context(), principal(r), r.URL.Query().Get("enterprise_id"))
	reply(s, w, out, err)
}

func (s *Server) paramsInfo(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, s.A.Params.Summary())
}

// reply writes out or maps err.
func reply(s *Server, w http.ResponseWriter, out any, err error) {
	if err != nil {
		if errors.Is(err, os.ErrNotExist) || errors.Is(err, io.EOF) || ldar.ErrNoRows(err) {
			writeErr(w, http.StatusNotFound, "not_found", "记录不存在")
			return
		}
		s.fail(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}
