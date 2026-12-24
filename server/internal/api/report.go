package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/ldar"
	"github.com/HoneyMeta/SmartLDAR/server/internal/report"
)

func init() { register(reportRoutes) }

func reportRoutes(s *Server, r chi.Router) {
	r.Get("/api/reports/ledger.xlsx", func(w http.ResponseWriter, r *http.Request) {
		ent, year := r.URL.Query().Get("enterprise_id"), queryYear(r)
		b, name, err := s.R.LedgerWorkbook(r.Context(), principal(r), ent, year)
		if err != nil {
			s.fail(w, err)
			return
		}
		download(w, b, name, "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	})
	r.Get("/api/reports/exports", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.R.ExportFormats(r.Context(), principal(r), r.URL.Query().Get("enterprise_id"))
		reply(s, w, map[string]any{"items": out}, err)
	})
	r.Get("/api/reports/export.xlsx", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		out, err := s.R.RegExport(r.Context(), principal(r), report.ExportRequest{Format: q.Get("format"), Enterprise: q.Get("enterprise_id"),
			From: q.Get("from"), To: q.Get("to"), Units: q["unit_id"]})
		if err != nil {
			s.fail(w, err)
			return
		}
		defer os.Remove(out.Path)
		fh, err := os.Open(out.Path)
		if err != nil {
			s.fail(w, err)
			return
		}
		defer fh.Close()
		w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
		w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(out.Name))
		w.Header().Set("Content-Length", strconv.FormatInt(out.Size, 10))
		w.Header().Set("Cache-Control", "no-store")
		_, _ = io.Copy(w, fh)
	})
	r.Get("/api/reports/annual", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.R.AnnualData(r.Context(), principal(r), r.URL.Query().Get("enterprise_id"), queryYear(r))
		reply(s, w, out, err)
	})
	annual := func(pdf bool) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			b, name, err := s.R.AnnualReport(r.Context(), principal(r), r.URL.Query().Get("enterprise_id"), queryYear(r))
			if err != nil {
				s.fail(w, err)
				return
			}
			if !pdf {
				download(w, b, name, "application/vnd.openxmlformats-officedocument.wordprocessingml.document")
				return
			}
			out, err := s.R.ToPDF(r.Context(), b)
			if err != nil {
				s.fail(w, err)
				return
			}
			download(w, out, name[:len(name)-len(".docx")]+".pdf", "application/pdf")
		}
	}
	r.Get("/api/reports/annual.docx", annual(false))
	r.Get("/api/reports/annual.pdf", annual(true))
	r.Post("/api/import/ledger", func(w http.ResponseWriter, r *http.Request) {
		p := principal(r)
		if !p.Can(auth.PermLedgerWrite) {
			writeErr(w, http.StatusForbidden, "forbidden", "没有权限")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 30<<20)
		f, _, err := r.FormFile("file")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "file", "缺少文件或文件过大（上限 30 MB）")
			return
		}
		defer f.Close()
		data, err := io.ReadAll(f)
		if err != nil {
			s.fail(w, err)
			return
		}
		out, err := s.L.ImportLedger(r.Context(), p, r.FormValue("enterprise_id"), data, r.FormValue("commit") == "1")
		reply(s, w, out, err)
	})

	// Non-standard sheets: sample the sheet, then convert it with a reviewed column mapping into
	// the 表 B.1 layout, which then goes through the normal preview. (The AI suggestion of the
	// mapping is /api/import/ledger/ai-map.)
	// Past detection records in the layout of 表 B.2: preview (or commit=1), list of batches, voiding a batch.
	r.Post("/api/import/detections", func(w http.ResponseWriter, r *http.Request) {
		p := principal(r)
		if !p.Can(auth.PermLedgerWrite) || !p.Can(auth.PermQCReview) {
			writeErr(w, http.StatusForbidden, "forbidden", "没有权限")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 30<<20)
		f, fh, err := r.FormFile("file")
		if err != nil {
			writeErr(w, http.StatusBadRequest, "file", "缺少文件或文件过大（上限 30 MB）")
			return
		}
		defer f.Close()
		data, err := io.ReadAll(f)
		if err != nil {
			s.fail(w, err)
			return
		}
		out, err := s.L.ImportHistory(r.Context(), p, ldar.HistoryInput{EnterpriseID: r.FormValue("enterprise_id"), FileName: fh.Filename, Provider: r.FormValue("provider"), Note: r.FormValue("note"),
			ChecksConfirmed: r.FormValue("checks_confirmed") == "1", SubstantiveConfirmed: r.FormValue("substantive_confirmed") == "1", Commit: r.FormValue("commit") == "1"}, data)
		reply(s, w, out, err)
	})
	r.Get("/api/import/detections", func(w http.ResponseWriter, r *http.Request) {
		out, err := s.L.HistoryImports(r.Context(), principal(r), r.URL.Query().Get("enterprise_id"))
		reply(s, w, map[string]any{"items": out}, err)
	})
	r.Get("/api/import/detections/template.xlsx", func(w http.ResponseWriter, r *http.Request) {
		b, err := report.HistoryTemplate()
		if err != nil {
			s.fail(w, err)
			return
		}
		download(w, b, "历史检测记录导入表.xlsx", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	})
	r.Post("/api/import/detections/{id}/void", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Reason string `json:"reason"`
		}
		if err := readJSON(r, &in); err != nil {
			s.fail(w, err)
			return
		}
		err := s.L.VoidHistory(r.Context(), principal(r), chi.URLParam(r, "id"), in.Reason)
		reply(s, w, map[string]any{"ok": true}, err)
	})
	r.Post("/api/import/ledger/sample", func(w http.ResponseWriter, r *http.Request) {
		data, ok := s.ledgerUpload(w, r)
		if !ok {
			return
		}
		sm, err := ldar.SampleSheet(data)
		if err != nil {
			s.fail(w, err)
			return
		}
		m := ldar.ColumnMapping{Sheet: sm.Sheet, HeaderRow: sm.HeaderRow, Columns: sm.Exact, Values: map[string]map[string]string{}}
		missing := m.Validate(sm)
		writeJSON(w, http.StatusOK, map[string]any{"sample": sm, "fields": ldar.ImportFields(), "mapping": m, "missing": missing})
	})
	r.Post("/api/import/ledger/convert", func(w http.ResponseWriter, r *http.Request) {
		data, ok := s.ledgerUpload(w, r)
		if !ok {
			return
		}
		var m ldar.ColumnMapping
		if err := json.Unmarshal([]byte(r.FormValue("mapping")), &m); err != nil {
			writeErr(w, http.StatusBadRequest, "mapping", "列对应关系格式不对")
			return
		}
		sm, err := ldar.SampleSheet(data)
		if err != nil {
			s.fail(w, err)
			return
		}
		if m.Sheet != sm.Sheet || m.HeaderRow != sm.HeaderRow {
			sm.Sheet, sm.HeaderRow = m.Sheet, m.HeaderRow
		}
		if missing := m.Validate(sm); len(missing) > 0 {
			writeErr(w, http.StatusBadRequest, "mapping", "还缺这些必填列："+strings.Join(missing, "、"))
			return
		}
		out, n, err := ldar.ConvertLedger(data, m)
		if err != nil {
			s.fail(w, err)
			return
		}
		w.Header().Set("X-Rows", strconv.Itoa(n))
		download(w, out, "台账（已按表B.1转换）.xlsx", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	})
}

// ledgerUpload reads the uploaded workbook of an import request (ledger.write, enterprise in scope).
func (s *Server) ledgerUpload(w http.ResponseWriter, r *http.Request) ([]byte, bool) {
	p := principal(r)
	if !p.Can(auth.PermLedgerWrite) {
		writeErr(w, http.StatusForbidden, "forbidden", "没有权限")
		return nil, false
	}
	r.Body = http.MaxBytesReader(w, r.Body, 30<<20)
	f, _, err := r.FormFile("file")
	if err != nil {
		writeErr(w, http.StatusBadRequest, "file", "缺少文件或文件过大（上限 30 MB）")
		return nil, false
	}
	defer f.Close()
	data, err := io.ReadAll(f)
	if err != nil {
		s.fail(w, err)
		return nil, false
	}
	if err := s.A.CheckEnterprise(r.Context(), p, r.FormValue("enterprise_id")); err != nil {
		s.fail(w, err)
		return nil, false
	}
	return data, true
}

func queryYear(r *http.Request) int {
	y, _ := strconv.Atoi(r.URL.Query().Get("year"))
	return y
}

func download(w http.ResponseWriter, b []byte, name, mime string) {
	w.Header().Set("Content-Type", mime)
	w.Header().Set("Content-Disposition", "attachment; filename*=UTF-8''"+url.PathEscape(name))
	w.Header().Set("Content-Length", strconv.Itoa(len(b)))
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(b)
}
