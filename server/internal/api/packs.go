package api

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"path/filepath"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/meta"
	"github.com/HoneyMeta/SmartLDAR/server/internal/report"
	"github.com/HoneyMeta/SmartLDAR/server/params"
)

// Standard packs: provincial and industry standards layered on the national library. An
// enterprise selects the local standards that apply to it (enterprise.local_standards); the
// rules then resolve to the strictest value (params.Library).
func init() {
	register(packRoutes)
	meta.Options["local_standards"] = func(k string) bool { return params.MustLoad().IsLocal(k) }
}

func packRoutes(s *Server, r chi.Router) {
	r.Get("/api/params/packs", func(w http.ResponseWriter, r *http.Request) {
		p := principal(r)
		used := map[string]int{}
		rows, err := s.A.DB.Query(r.Context(), `SELECT k, count(*) FROM enterprise e, unnest(e.local_standards) k
			WHERE e.org_id = $1 AND NOT e.archived GROUP BY k`, p.OrgID)
		if err != nil {
			s.fail(w, err)
			return
		}
		for rows.Next() {
			var k string
			var n int
			if rows.Scan(&k, &n) == nil {
				used[k] = n
			}
		}
		rows.Close()
		type std struct {
			*params.Standard
			Rules   string   `json:"rules"`
			Used    int      `json:"used_by"`
			OnCodes []string `json:"applies_to_codes"`
		}
		type pack struct {
			*params.Pack
			Standards []std `json:"standards"`
		}
		out := []pack{}
		for _, pk := range s.A.Params.Packs() {
			x := pack{Pack: pk, Standards: []std{}}
			for _, st := range pk.Standards {
				codes := []string{}
				for _, k := range st.AppliesTo {
					c := k
					if b, ok := s.A.Params.Standard(k); ok {
						c = b.Code
					}
					codes = append(codes, c)
				}
				x.Standards = append(x.Standards, std{Standard: st, Rules: s.A.Params.Describe(st.Key), Used: used[st.Key], OnCodes: codes})
			}
			out = append(out, x)
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": out, "version": s.A.Params.Version, "can_install": s.packAdmin(r.Context(), p)})
	})
	// Install or upgrade an external pack: multipart "file", either a pack.yaml (with an optional
	// "sig") or a pack archive (zip: pack.yaml, pack.yaml.sig, reports/*.docx).
	r.Post("/api/params/packs", func(w http.ResponseWriter, r *http.Request) {
		p := principal(r)
		if !s.packAdmin(r.Context(), p) {
			writeErr(w, http.StatusForbidden, "forbidden", "标准包对本服务器上的所有单位生效，只有首个单位（服务器所有者）的管理员可以安装或卸载")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 52<<20)
		data, err := formBytes(r, "file")
		if err != nil || len(data) == 0 {
			writeErr(w, http.StatusBadRequest, "file", "请选择 pack.yaml（上限 4 MB）或包压缩包 .zip（上限 50 MB）")
			return
		}
		zipped := params.IsPackZip(data)
		if !zipped && len(data) > 4<<20 {
			writeErr(w, http.StatusBadRequest, "file", "pack.yaml 超过 4 MB")
			return
		}
		sig, _ := formBytes(r, "sig")
		np, err := params.PeekPack(data)
		if err != nil {
			writeErr(w, http.StatusBadRequest, "file", err.Error())
			return
		}
		if old, ok := s.A.Params.Pack(np.Key); ok {
			keep := map[string]bool{}
			for _, st := range np.Standards {
				keep[st.Key] = true
			}
			var dropped []string
			for _, st := range old.Standards {
				if !keep[st.Key] {
					dropped = append(dropped, st.Key)
				}
			}
			if n, err := s.packUsers(r.Context(), dropped); err != nil || n > 0 {
				if err == nil {
					err = fmt.Errorf("新版本去掉了 %d 家企业在用的地方标准，先在企业信息里取消选用", n)
				}
				writeErr(w, http.StatusConflict, "file", err.Error())
				return
			}
			reports := map[string]bool{}
			for _, rp := range np.Reports {
				reports[rp.Key] = true
			}
			if n, err := s.R.PackTemplatesInUse(r.Context(), np.Key, reports); err != nil || n > 0 {
				if err == nil {
					err = fmt.Errorf("新版本去掉了 %d 处设为默认的报告模板，先在系统设置 → 报告模板里改用其他模板", n)
				}
				writeErr(w, http.StatusConflict, "file", err.Error())
				return
			}
		}
		var pk *params.Pack
		if zipped {
			pk, err = s.A.Params.InstallPackZip(s.packDir(), data, report.CheckPackReport)
		} else {
			pk, err = s.A.Params.InstallPack(s.packDir(), data, sig)
		}
		if err != nil {
			writeErr(w, http.StatusBadRequest, "file", err.Error())
			return
		}
		err = s.A.Tx(r.Context(), func(tx pgx.Tx) error {
			return s.A.Audit(r.Context(), tx, p, "install", "pack", pk.Key, "", map[string]any{"version": pk.Version, "signed": pk.Signed,
				"standards": len(pk.Standards), "reports": len(pk.Reports), "unit_types": len(pk.UnitTypes), "equipment_kinds": len(pk.EquipmentKinds)})
		})
		reply(s, w, map[string]any{"key": pk.Key, "version": pk.Version, "signed": pk.Signed}, err)
	})
	r.Delete("/api/params/packs/{key}", func(w http.ResponseWriter, r *http.Request) {
		p := principal(r)
		if !s.packAdmin(r.Context(), p) {
			writeErr(w, http.StatusForbidden, "forbidden", "标准包对本服务器上的所有单位生效，只有首个单位（服务器所有者）的管理员可以安装或卸载")
			return
		}
		key := chi.URLParam(r, "key")
		pk, ok := s.A.Params.Pack(key)
		if !ok {
			writeErr(w, http.StatusNotFound, "not_found", "没有这个标准包")
			return
		}
		if pk.Builtin {
			writeErr(w, http.StatusBadRequest, "key", "内置标准包不能卸载")
			return
		}
		var keys []string
		for _, st := range pk.Standards {
			keys = append(keys, st.Key)
		}
		if n, err := s.packUsers(r.Context(), keys); err != nil || n > 0 {
			if err == nil {
				err = fmt.Errorf("%d 家企业选用了这个包里的地方标准，先在企业信息里取消选用", n)
			}
			writeErr(w, http.StatusConflict, "key", err.Error())
			return
		}
		if n, err := s.R.PackTemplatesInUse(r.Context(), key, nil); err != nil || n > 0 {
			if err == nil {
				err = fmt.Errorf("这个包里的报告模板有 %d 处设为默认，先在系统设置 → 报告模板里改用其他模板", n)
			}
			writeErr(w, http.StatusConflict, "key", err.Error())
			return
		}
		if err := s.A.Params.UninstallPack(s.packDir(), key); err != nil {
			writeErr(w, http.StatusBadRequest, "key", err.Error())
			return
		}
		err := s.A.Tx(r.Context(), func(tx pgx.Tx) error {
			return s.A.Audit(r.Context(), tx, p, "uninstall", "pack", key, "", map[string]any{"version": pk.Version})
		})
		reply(s, w, map[string]any{"key": key}, err)
	})
	r.Get("/api/params/local", func(w http.ResponseWriter, r *http.Request) {
		out := []map[string]any{}
		for _, st := range s.A.Params.LocalStandards() {
			out = append(out, map[string]any{"key": st.Key, "code": st.Code, "title": st.Title, "region": st.Region,
				"pack": st.Pack, "layer": st.Layer, "status": st.Status, "applies_to": st.AppliesTo})
		}
		writeJSON(w, http.StatusOK, map[string]any{"items": out})
	})
}

func (s *Server) packDir() string { return filepath.Join(s.A.Cfg.DataDir, "packs") }

// packAdmin: packs apply to every organisation on the server, so only administrators of the
// first organisation (the one created with "smartldar admin create") manage them.
func (s *Server) packAdmin(ctx context.Context, p *auth.Principal) bool {
	if p == nil || !p.Can(auth.PermAdminSettings) {
		return false
	}
	var first string
	err := s.A.DB.QueryRow(ctx, `SELECT id::text FROM org ORDER BY created_at, id LIMIT 1`).Scan(&first)
	return err == nil && first == p.OrgID
}

// packUsers counts the enterprises, in any organisation, that use one of keys.
func (s *Server) packUsers(ctx context.Context, keys []string) (int, error) {
	if len(keys) == 0 {
		return 0, nil
	}
	var n int
	err := s.A.DB.QueryRow(ctx, `SELECT count(*) FROM enterprise WHERE local_standards && $1::text[]`, keys).Scan(&n)
	return n, err
}

func formBytes(r *http.Request, name string) ([]byte, error) {
	f, _, err := r.FormFile(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}
