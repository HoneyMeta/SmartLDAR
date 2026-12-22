package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/docxtpl"
	"github.com/HoneyMeta/SmartLDAR/server/internal/meta"
	"github.com/HoneyMeta/SmartLDAR/server/internal/report"
	"github.com/HoneyMeta/SmartLDAR/server/params"
)

// Report templates, the qualification seal and unit templates (docs/design-templates.md).
func init() { register(templateRoutes) }

const docxMime = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"

// problemList is a refused template's problems for the client: the code (translated there) and
// the Chinese text.
func problemList(probs []docxtpl.Problem) []map[string]string {
	out := make([]map[string]string, 0, len(probs))
	for _, p := range probs {
		out = append(out, map[string]string{"part": p.Part, "code": p.Code, "detail": p.Detail, "text": docxtpl.Message(p.Code), "message": p.String()})
	}
	return out
}

func writeProblems(w http.ResponseWriter, probs []docxtpl.Problem) {
	writeJSON(w, http.StatusBadRequest, map[string]any{"error": map[string]any{
		"code": "template_problems", "message": (&docxtpl.Error{Problems: probs}).Error(), "problems": problemList(probs)}})
}

func templateRoutes(s *Server, r chi.Router) {
	r.Get("/api/report-templates", func(w http.ResponseWriter, r *http.Request) {
		p := principal(r)
		items, err := s.R.ListTemplates(r.Context(), p)
		if err != nil {
			s.fail(w, err)
			return
		}
		can := map[string]bool{"manage": p.Can(auth.PermAdminSettings), "seal": p.Can(auth.PermReportSeal)}
		for _, k := range report.Kinds {
			can[k.Key] = report.CanTemplate(p, k.Key)
		}
		out := map[string]any{"items": items, "kinds": report.Kinds, "can": can}
		if p.Can(auth.PermAdminSettings) {
			si, _, err := s.R.Seal(r.Context(), p)
			if err != nil {
				s.fail(w, err)
				return
			}
			out["seal"] = si
		}
		writeJSON(w, http.StatusOK, out)
	})
	r.Post("/api/report-templates", func(w http.ResponseWriter, r *http.Request) {
		p := principal(r)
		if !p.Can(auth.PermAdminSettings) {
			writeErr(w, http.StatusForbidden, "forbidden", "没有权限")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, docxtpl.MaxFileSize+1<<20)
		data, err := formBytes(r, "file")
		if err != nil || len(data) == 0 {
			writeErr(w, http.StatusBadRequest, "file", "请选择 Word 模板（.docx，上限 10 MB）")
			return
		}
		ti, err := s.R.UploadTemplate(r.Context(), p, r.FormValue("kind"), r.FormValue("name"), data)
		if probs := docxtpl.AsProblems(err); len(probs) > 0 {
			writeProblems(w, probs)
			return
		}
		reply(s, w, ti, err)
	})
	r.Get("/api/report-templates/file", func(w http.ResponseWriter, r *http.Request) {
		b, name, err := s.R.TemplateFile(r.Context(), principal(r), r.URL.Query().Get("ref"))
		if err != nil {
			s.fail(w, err)
			return
		}
		download(w, b, name, docxMime)
	})
	r.Put("/api/report-templates/default", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Kind, Ref string }
		if err := readJSON(r, &in); err != nil {
			s.fail(w, err)
			return
		}
		err := s.R.ChooseTemplate(r.Context(), principal(r), in.Kind, in.Ref)
		reply(s, w, map[string]any{"kind": in.Kind, "ref": in.Ref}, err)
	})
	r.Post("/api/report-templates/{id}/archive", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Archived bool }
		if err := readJSON(r, &in); err != nil {
			s.fail(w, err)
			return
		}
		id := chi.URLParam(r, "id")
		err := s.R.ArchiveTemplate(r.Context(), principal(r), id, in.Archived)
		reply(s, w, map[string]any{"id": id, "archived": in.Archived}, err)
	})

	r.Get("/api/report-templates/seal", func(w http.ResponseWriter, r *http.Request) {
		si, png, err := s.R.Seal(r.Context(), principal(r))
		if err != nil {
			s.fail(w, err)
			return
		}
		if si == nil {
			writeErr(w, http.StatusNotFound, "not_found", "还没有上传资质章")
			return
		}
		w.Header().Set("Content-Type", "image/png")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(png)
	})
	r.Put("/api/report-templates/seal", func(w http.ResponseWriter, r *http.Request) {
		p := principal(r)
		if !p.Can(auth.PermAdminSettings) {
			writeErr(w, http.StatusForbidden, "forbidden", "没有权限")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 6<<20)
		data, err := formBytes(r, "file")
		if err != nil || len(data) == 0 {
			writeErr(w, http.StatusBadRequest, "file", "请选择 PNG 或 JPEG 图片（上限 5 MB）")
			return
		}
		si, err := s.R.UploadSeal(r.Context(), p, data)
		reply(s, w, si, err)
	})
	r.Delete("/api/report-templates/seal", func(w http.ResponseWriter, r *http.Request) {
		err := s.R.DeleteSeal(r.Context(), principal(r))
		reply(s, w, map[string]any{"deleted": true}, err)
	})

	render := func(pdf bool) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			seal := q.Get("seal") == "1" || q.Get("seal") == "true"
			req := report.RenderRequest{TemplateScope: report.TemplateScope{Kind: q.Get("kind"), Enterprise: q.Get("enterprise_id"),
				From: q.Get("from"), To: q.Get("to"), Task: q.Get("task_id"), Repair: q.Get("repair_id")},
				Template: q.Get("template"), Seal: seal, PDF: pdf}
			b, name, err := s.R.RenderTemplate(r.Context(), principal(r), req)
			if err != nil {
				s.fail(w, err)
				return
			}
			mime := docxMime
			if pdf {
				mime = "application/pdf"
			}
			download(w, b, name, mime)
		}
	}
	r.Get("/api/reports/template.docx", render(false))
	r.Get("/api/reports/template.pdf", render(true))

	// Unit templates: equipment kinds (candidates for the equipment kind field) and unit types.
	r.Get("/api/unit-templates", func(w http.ResponseWriter, r *http.Request) {
		if !need(w, r, auth.PermLedgerRead) {
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"unit_types": s.A.Params.UnitTypes(), "equipment_kinds": s.A.Params.EquipmentKinds()})
	})
	// A unit and its areas from a unit template, in one transaction. The emission standard and the
	// accounting industry come from the user only: a template never sets them.
	r.Post("/api/units/from-template", func(w http.ResponseWriter, r *http.Request) {
		p := principal(r)
		var in struct {
			Pack     string                `json:"pack"`
			Template string                `json:"template"`
			Unit     map[string]any        `json:"unit"`
			Areas    []params.AreaTemplate `json:"areas"`
		}
		if err := readJSON(r, &in); err != nil {
			s.fail(w, err)
			return
		}
		ut, ok := s.A.Params.UnitType(in.Pack, in.Template)
		if !ok {
			writeErr(w, http.StatusBadRequest, "template", "没有这个装置模板")
			return
		}
		if in.Unit == nil {
			in.Unit = map[string]any{}
		}
		if v, _ := in.Unit["unit_type"].(string); v == "" && ut.UnitType != "" {
			in.Unit["unit_type"] = ut.UnitType
		}
		areas := in.Areas
		if areas == nil {
			areas = ut.Areas
		}
		seen := map[string]bool{}
		for _, a := range areas {
			a.Code, a.Name = strings.TrimSpace(a.Code), strings.TrimSpace(a.Name)
			if a.Code == "" || a.Name == "" || seen[a.Code] {
				writeErr(w, http.StatusBadRequest, "areas", "区域编号和名称必填，编号不能重复")
				return
			}
			seen[a.Code] = true
		}
		cat, err := s.X.Catalog(r.Context(), p)
		if err != nil {
			s.fail(w, err)
			return
		}
		ue, ok1 := cat.Get("unit")
		ae, ok2 := cat.Get("area")
		if !ok1 || !ok2 {
			s.fail(w, errors.New("unit or area entity missing"))
			return
		}
		var out json.RawMessage
		err = s.A.Tx(r.Context(), func(tx pgx.Tx) error {
			st := s.Store.InTx(tx)
			b, err := st.Create(r.Context(), ue, p, in.Unit)
			if err != nil {
				return err
			}
			var u struct {
				ID         string `json:"id"`
				Enterprise string `json:"enterprise_id"`
			}
			if err := json.Unmarshal(b, &u); err != nil || u.ID == "" {
				return errors.New("unit create returned no id")
			}
			for _, a := range areas {
				if _, err := st.Create(r.Context(), ae, p, map[string]any{"enterprise_id": u.Enterprise, "unit_id": u.ID,
					"code": strings.TrimSpace(a.Code), "name": strings.TrimSpace(a.Name)}); err != nil {
					return areaErr(a, err)
				}
			}
			out = b
			return nil
		})
		reply(s, w, out, err)
	})
}

// areaErr names the area in a validation error of one of a unit template's areas.
func areaErr(a params.AreaTemplate, err error) error {
	var ve *meta.ValidationError
	if errors.As(err, &ve) {
		return &meta.ValidationError{Field: "areas", Msg: "区域 " + a.Code + " " + a.Name + "：" + ve.Field + " " + ve.Msg}
	}
	return err
}
