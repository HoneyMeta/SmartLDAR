package report

// Template storage, choice, the qualification seal and rendering (docs/design-templates.md 4).
// A template is referred to as builtin:<kind>, pack:<pack>/<template> or upload:<id>.

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // seal uploads may be JPEG
	"image/png"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/docxtpl"
	"github.com/HoneyMeta/SmartLDAR/server/params"
)

func sha256hex(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// TemplateInfo describes a template that can be chosen.
type TemplateInfo struct {
	Ref          string                `json:"ref"`
	Kind         string                `json:"kind"`
	Name         string                `json:"name"`
	Source       string                `json:"source"` // builtin, pack, upload
	Pack         string                `json:"pack,omitempty"`
	PackName     string                `json:"pack_name,omitempty"`
	Signed       bool                  `json:"signed,omitempty"`
	Origin       string                `json:"origin,omitempty"` // where the layout comes from (pack templates)
	License      string                `json:"license,omitempty"`
	SHA256       string                `json:"sha256"`
	Placeholders []docxtpl.Placeholder `json:"placeholders"`
	Default      bool                  `json:"default"`
	Archived     bool                  `json:"archived,omitempty"`
	Broken       string                `json:"broken,omitempty"`
	CreatedAt    *time.Time            `json:"created_at,omitempty"`
	CreatedBy    string                `json:"created_by,omitempty"`
}

// Parsed templates by content hash: parsing is the expensive part of a fill.
var (
	tplCacheMu sync.Mutex
	tplCache   = map[string]*docxtpl.Template{}
)

func parseCached(kind string, data []byte) (*docxtpl.Template, string, error) {
	sum := sha256hex(data)
	key := kind + ":" + sum
	tplCacheMu.Lock()
	t := tplCache[key]
	tplCacheMu.Unlock()
	if t != nil {
		return t, sum, nil
	}
	t, err := docxtpl.Parse(data, KindOf(kind).Schema())
	if err != nil {
		return nil, sum, err
	}
	tplCacheMu.Lock()
	if len(tplCache) > 64 {
		tplCache = map[string]*docxtpl.Template{}
	}
	tplCache[key] = t
	tplCacheMu.Unlock()
	return t, sum, nil
}

// CheckPackReport vets a report template of a template pack (pack installation and loading).
func CheckPackReport(r *params.PackReport, data []byte) error {
	if KindOf(r.Kind) == nil {
		return errors.New("报告种类无效")
	}
	_, _, err := parseCached(r.Kind, data)
	return err
}

func canSeeTemplates(p *auth.Principal) bool {
	return p.Can(auth.PermAdminSettings) || CanTemplate(p, "detection") || CanTemplate(p, "repair_order") || CanTemplate(p, "qc_records")
}

func (s *Service) choices(ctx context.Context, org string) (map[string]string, error) {
	out := map[string]string{}
	rows, err := s.A.DB.Query(ctx, `SELECT kind, ref FROM report_template_choice WHERE org_id = $1`, org)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var k, r string
		if err := rows.Scan(&k, &r); err != nil {
			return nil, err
		}
		out[k] = r
	}
	return out, rows.Err()
}

func defaultRef(choice map[string]string, kind string) string {
	if r := choice[kind]; r != "" {
		return r
	}
	return "builtin:" + kind
}

// ListTemplates lists the templates the organization can use: built-in, from template packs, and
// its own uploads (archived ones too, marked).
func (s *Service) ListTemplates(ctx context.Context, p *auth.Principal) ([]TemplateInfo, error) {
	if !canSeeTemplates(p) {
		return nil, app.ErrForbidden
	}
	choice, err := s.choices(ctx, p.OrgID)
	if err != nil {
		return nil, err
	}
	out := []TemplateInfo{}
	for _, k := range Kinds {
		b, err := builtinTemplate(k.Key)
		if err != nil {
			return nil, err
		}
		ref := "builtin:" + k.Key
		out = append(out, TemplateInfo{Ref: ref, Kind: k.Key, Name: "通用" + k.Name, Source: "builtin", Pack: "generic", SHA256: b.sha,
			Placeholders: b.tpl.Placeholders, Default: defaultRef(choice, k.Key) == ref})
	}
	for _, pk := range s.A.Params.Packs() {
		for _, r := range pk.Reports {
			ref := "pack:" + pk.Key + "/" + r.Key
			ti := TemplateInfo{Ref: ref, Kind: r.Kind, Name: r.Name, Source: "pack", Pack: pk.Key, PackName: pk.Name, Signed: pk.Signed,
				Origin: r.Source, License: r.License, SHA256: r.SHA256, Broken: r.Broken, Default: defaultRef(choice, r.Kind) == ref, Placeholders: []docxtpl.Placeholder{}}
			if ti.Broken == "" {
				if data, _, err := s.A.Params.ReportFile(pk.Key, r.Key); err != nil {
					ti.Broken = err.Error()
				} else if t, _, err := parseCached(r.Kind, data); err != nil {
					ti.Broken = err.Error()
				} else {
					ti.Placeholders = t.Placeholders
				}
			}
			out = append(out, ti)
		}
	}
	rows, err := s.A.DB.Query(ctx, `SELECT t.id::text, t.kind, t.name, t.file_sha256, t.placeholders, t.archived, t.created_at, coalesce(u.display_name, '')
		FROM report_template t LEFT JOIN app_user u ON u.id = t.created_by WHERE t.org_id = $1 ORDER BY t.kind, t.created_at`, p.OrgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var ti TemplateInfo
		var id string
		var ph []byte
		var at time.Time
		if err := rows.Scan(&id, &ti.Kind, &ti.Name, &ti.SHA256, &ph, &ti.Archived, &at, &ti.CreatedBy); err != nil {
			return nil, err
		}
		_ = json.Unmarshal(ph, &ti.Placeholders)
		ti.Ref, ti.Source, ti.CreatedAt = "upload:"+id, "upload", &at
		ti.Default = defaultRef(choice, ti.Kind) == ti.Ref
		out = append(out, ti)
	}
	return out, rows.Err()
}

var refRe = regexp.MustCompile(`^(builtin:[a-z_]+|pack:[A-Za-z0-9_-]+/[a-z][a-z0-9_]*|upload:[0-9a-f-]{36})$`)

// resolve loads a template for a kind. An empty ref is the organization's default. A template
// that is missing, archived, altered or of another kind is an error: never a silent fallback.
func (s *Service) resolve(ctx context.Context, org, kind, ref string) (*docxtpl.Template, string, []byte, error) {
	if ref == "" {
		choice, err := s.choices(ctx, org)
		if err != nil {
			return nil, "", nil, err
		}
		ref = defaultRef(choice, kind)
	}
	if !refRe.MatchString(ref) {
		return nil, "", nil, app.Fail("template", "模板引用无效")
	}
	src, rest, _ := strings.Cut(ref, ":")
	switch src {
	case "builtin":
		if rest != kind {
			return nil, "", nil, app.Fail("template", "模板与报告种类不符")
		}
		b, err := builtinTemplate(kind)
		if err != nil {
			return nil, "", nil, err
		}
		return b.tpl, b.sha, b.data, nil
	case "pack":
		pk, key, _ := strings.Cut(rest, "/")
		data, r, err := s.A.Params.ReportFile(pk, key)
		if err != nil {
			s.A.Log.Warn("pack template unavailable", "ref", ref, "err", err)
			return nil, "", nil, app.Fail("template", "模板不可用："+err.Error())
		}
		if r.Kind != kind {
			return nil, "", nil, app.Fail("template", "模板与报告种类不符")
		}
		t, sum, err := parseCached(kind, data)
		if err != nil {
			return nil, "", nil, app.Fail("template", "模板不可用："+err.Error())
		}
		return t, sum, data, nil
	default:
		var k, sum string
		var data []byte
		var archived bool
		err := s.A.DB.QueryRow(ctx, `SELECT kind, data, file_sha256, archived FROM report_template WHERE id = $1 AND org_id = $2`, rest, org).Scan(&k, &data, &sum, &archived)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, "", nil, app.Fail("template", "模板不存在")
		} else if err != nil {
			return nil, "", nil, err
		}
		switch {
		case k != kind:
			return nil, "", nil, app.Fail("template", "模板与报告种类不符")
		case archived:
			return nil, "", nil, app.Fail("template", "模板已停用")
		case sha256hex(data) != sum:
			s.A.Log.Error("uploaded template altered", "ref", ref)
			return nil, "", nil, app.Fail("template", "模板文件与记录的 sha256 不符")
		}
		t, _, err := parseCached(kind, data)
		if err != nil {
			return nil, "", nil, app.Fail("template", "模板不可用："+err.Error())
		}
		return t, sum, data, nil
	}
}

// TemplateFile returns the (cleaned) file of a template for download; archived uploads too.
func (s *Service) TemplateFile(ctx context.Context, p *auth.Principal, ref string) ([]byte, string, error) {
	if !canSeeTemplates(p) {
		return nil, "", app.ErrForbidden
	}
	kind := s.refKind(ctx, p.OrgID, ref)
	if kind == "" {
		return nil, "", app.Fail("template", "模板不存在")
	}
	_, _, data, err := s.resolveAny(ctx, p.OrgID, kind, ref)
	if err != nil {
		return nil, "", err
	}
	return data, KindOf(kind).Name + "模板.docx", nil
}

// resolveAny is resolve that also returns archived uploads (for download).
func (s *Service) resolveAny(ctx context.Context, org, kind, ref string) (*docxtpl.Template, string, []byte, error) {
	if strings.HasPrefix(ref, "upload:") {
		var data []byte
		var sum string
		err := s.A.DB.QueryRow(ctx, `SELECT data, file_sha256 FROM report_template WHERE id = $1 AND org_id = $2`, strings.TrimPrefix(ref, "upload:"), org).Scan(&data, &sum)
		if err != nil {
			return nil, "", nil, app.Fail("template", "模板不存在")
		}
		return nil, sum, data, nil
	}
	return s.resolve(ctx, org, kind, ref)
}

// refKind is the report kind of a pack or uploaded template, or "".
func (s *Service) refKind(ctx context.Context, org, ref string) string {
	if !refRe.MatchString(ref) {
		return ""
	}
	src, rest, _ := strings.Cut(ref, ":")
	switch src {
	case "builtin":
		if KindOf(rest) != nil {
			return rest
		}
	case "pack":
		pk, key, _ := strings.Cut(rest, "/")
		if p, ok := s.A.Params.Pack(pk); ok {
			for _, r := range p.Reports {
				if r.Key == key {
					return r.Kind
				}
			}
		}
	case "upload":
		var k string
		_ = s.A.DB.QueryRow(ctx, `SELECT kind FROM report_template WHERE id = $1 AND org_id = $2`, rest, org).Scan(&k)
		return k
	}
	return ""
}

// UploadTemplate checks a template against the whitelist and the kind's dictionary and stores
// the cleaned file. A refused file returns *docxtpl.Error with every problem.
func (s *Service) UploadTemplate(ctx context.Context, p *auth.Principal, kind, name string, data []byte) (*TemplateInfo, error) {
	if !p.Can(auth.PermAdminSettings) {
		return nil, app.ErrForbidden
	}
	k := KindOf(kind)
	if k == nil {
		return nil, app.Fail("kind", "报告种类无效")
	}
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 100 {
		return nil, app.Fail("name", "请填写模板名称（100 字以内）")
	}
	t, err := docxtpl.Parse(data, k.Schema())
	if err != nil {
		return nil, err
	}
	clean, err := t.Bytes()
	if err != nil {
		return nil, err
	}
	sum := sha256hex(clean)
	ph, _ := json.Marshal(t.Placeholders)
	id := uuid.Must(uuid.NewV7()).String()
	err = s.A.Tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO report_template (id, org_id, kind, name, data, file_sha256, placeholders, created_by) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
			id, p.OrgID, kind, name, clean, sum, string(ph), p.UserID); err != nil {
			return err
		}
		return s.A.Audit(ctx, tx, p, "upload", "report_template", id, "", map[string]any{"kind": kind, "name": name, "sha256": sum, "seal": t.Seal})
	})
	if err != nil {
		return nil, err
	}
	now := s.A.Now()
	return &TemplateInfo{Ref: "upload:" + id, Kind: kind, Name: name, Source: "upload", SHA256: sum, Placeholders: t.Placeholders, CreatedAt: &now, CreatedBy: p.Name}, nil
}

// ArchiveTemplate stops an uploaded template (or brings it back). The default of a kind cannot
// be archived.
func (s *Service) ArchiveTemplate(ctx context.Context, p *auth.Principal, id string, archived bool) error {
	if !p.Can(auth.PermAdminSettings) {
		return app.ErrForbidden
	}
	if _, err := uuid.Parse(id); err != nil {
		return app.ErrNotFound
	}
	return s.A.Tx(ctx, func(tx pgx.Tx) error {
		if archived {
			var n int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM report_template_choice WHERE org_id = $1 AND ref = $2`, p.OrgID, "upload:"+id).Scan(&n); err != nil {
				return err
			}
			if n > 0 {
				return app.Fail("template", "这个模板是默认模板，先把默认改为其他模板再停用")
			}
		}
		tag, err := tx.Exec(ctx, `UPDATE report_template SET archived = $3 WHERE id = $1 AND org_id = $2`, id, p.OrgID, archived)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return app.ErrNotFound
		}
		action := "archive"
		if !archived {
			action = "restore"
		}
		return s.A.Audit(ctx, tx, p, action, "report_template", id, "", nil)
	})
}

// ChooseTemplate sets the default template of a kind. The template must exist, be usable and be
// of that kind.
func (s *Service) ChooseTemplate(ctx context.Context, p *auth.Principal, kind, ref string) error {
	if !p.Can(auth.PermAdminSettings) {
		return app.ErrForbidden
	}
	if KindOf(kind) == nil {
		return app.Fail("kind", "报告种类无效")
	}
	if s.refKind(ctx, p.OrgID, ref) != kind {
		return app.Fail("template", "模板不存在或与报告种类不符")
	}
	if _, _, _, err := s.resolve(ctx, p.OrgID, kind, ref); err != nil {
		return err
	}
	return s.A.Tx(ctx, func(tx pgx.Tx) error {
		var err error
		if ref == "builtin:"+kind {
			_, err = tx.Exec(ctx, `DELETE FROM report_template_choice WHERE org_id = $1 AND kind = $2`, p.OrgID, kind)
		} else {
			_, err = tx.Exec(ctx, `INSERT INTO report_template_choice (org_id, kind, ref, set_by) VALUES ($1, $2, $3, $4)
				ON CONFLICT (org_id, kind) DO UPDATE SET ref = excluded.ref, set_by = excluded.set_by, set_at = now()`, p.OrgID, kind, ref, p.UserID)
		}
		if err != nil {
			return err
		}
		return s.A.Audit(ctx, tx, p, "choose", "report_template", ref, "", map[string]any{"kind": kind})
	})
}

// PackTemplatesInUse counts, over every organization on the server, the defaults that refer to
// templates of a pack that keep would no longer provide (nil keep: none of them).
func (s *Service) PackTemplatesInUse(ctx context.Context, pack string, keep map[string]bool) (int, error) {
	rows, err := s.A.DB.Query(ctx, `SELECT ref FROM report_template_choice WHERE ref LIKE $1`, "pack:"+pack+"/%")
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	n := 0
	for rows.Next() {
		var ref string
		if err := rows.Scan(&ref); err != nil {
			return 0, err
		}
		if !keep[strings.TrimPrefix(ref, "pack:"+pack+"/")] {
			n++
		}
	}
	return n, rows.Err()
}

// Seal limits (4.1).
const maxSealSide = 2000

// SealInfo describes the organization's seal, or nil.
type SealInfo struct {
	Width     int       `json:"width"`
	Height    int       `json:"height"`
	SHA256    string    `json:"sha256"`
	UpdatedAt time.Time `json:"updated_at"`
	UpdatedBy string    `json:"updated_by"`
}

// Seal returns the organization's seal (admin.settings only).
func (s *Service) Seal(ctx context.Context, p *auth.Principal) (*SealInfo, []byte, error) {
	if !p.Can(auth.PermAdminSettings) {
		return nil, nil, app.ErrForbidden
	}
	var si SealInfo
	var png []byte
	err := s.A.DB.QueryRow(ctx, `SELECT s.png, s.width, s.height, s.sha256, s.updated_at, coalesce(u.display_name, '') FROM org_seal s
		LEFT JOIN app_user u ON u.id = s.updated_by WHERE s.org_id = $1`, p.OrgID).Scan(&png, &si.Width, &si.Height, &si.SHA256, &si.UpdatedAt, &si.UpdatedBy)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	return &si, png, nil
}

// UploadSeal stores the seal: PNG or JPEG, decoded, at most 2000×2000, re-encoded as PNG.
func (s *Service) UploadSeal(ctx context.Context, p *auth.Principal, data []byte) (*SealInfo, error) {
	if !p.Can(auth.PermAdminSettings) {
		return nil, app.ErrForbidden
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "png" && format != "jpeg") {
		return nil, app.Fail("seal", "只接受 PNG 或 JPEG 图片")
	}
	if cfg.Width > maxSealSide || cfg.Height > maxSealSide || cfg.Width < 16 || cfg.Height < 16 {
		return nil, app.Fail("seal", fmt.Sprintf("图片尺寸应在 16～%d 像素之间", maxSealSide))
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, app.Fail("seal", "图片无法解码")
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		return nil, err
	}
	sum := sha256hex(b.Bytes())
	err = s.A.Tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO org_seal (org_id, png, width, height, sha256, updated_by) VALUES ($1, $2, $3, $4, $5, $6)
			ON CONFLICT (org_id) DO UPDATE SET png = excluded.png, width = excluded.width, height = excluded.height, sha256 = excluded.sha256,
				updated_by = excluded.updated_by, updated_at = now()`, p.OrgID, b.Bytes(), cfg.Width, cfg.Height, sum, p.UserID); err != nil {
			return err
		}
		return s.A.Audit(ctx, tx, p, "upload", "org_seal", p.OrgID, "", map[string]any{"sha256": sum, "width": cfg.Width, "height": cfg.Height})
	})
	if err != nil {
		return nil, err
	}
	return &SealInfo{Width: cfg.Width, Height: cfg.Height, SHA256: sum, UpdatedAt: s.A.Now(), UpdatedBy: p.Name}, nil
}

// DeleteSeal removes the seal.
func (s *Service) DeleteSeal(ctx context.Context, p *auth.Principal) error {
	if !p.Can(auth.PermAdminSettings) {
		return app.ErrForbidden
	}
	return s.A.Tx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `DELETE FROM org_seal WHERE org_id = $1`, p.OrgID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return app.ErrNotFound
		}
		return s.A.Audit(ctx, tx, p, "delete", "org_seal", p.OrgID, "", nil)
	})
}

// RenderRequest is one template report.
type RenderRequest struct {
	TemplateScope
	Template string `json:"template"` // ref; empty: the default of the kind
	Seal     bool   `json:"seal"`
	PDF      bool   `json:"pdf"`
}

var unsafeName = regexp.MustCompile(`[\\/:*?"<>|\x00-\x1f]+`)

// RenderTemplate fills a template with the report data and returns Word or PDF. Sealing needs
// report.seal; every output is audited with the template and output hashes.
func (s *Service) RenderTemplate(ctx context.Context, p *auth.Principal, req RenderRequest) ([]byte, string, error) {
	if req.Seal && !p.Can(auth.PermReportSeal) {
		return nil, "", app.Fail("seal", "没有加盖资质章的权限")
	}
	data, sub, err := s.TemplateData(ctx, p, req.TemplateScope)
	if err != nil {
		return nil, "", err
	}
	tpl, tsum, _, err := s.resolve(ctx, p.OrgID, req.Kind, req.Template)
	if err != nil {
		return nil, "", err
	}
	opt := docxtpl.Options{Provenance: fmt.Sprintf("本报告由蜂元智能LDAR 生成；模板 %s；参数库版本 %s；生成时间 %s",
		tsum[:12], s.A.Params.Version, data.Values["report.generated_at"])}
	if req.Seal {
		var img []byte
		var w, h int
		err := s.A.DB.QueryRow(ctx, `SELECT png, width, height FROM org_seal WHERE org_id = $1`, p.OrgID).Scan(&img, &w, &h)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, "", app.Fail("seal", "还没有上传资质章（系统设置 → 报告模板）")
		} else if err != nil {
			return nil, "", err
		}
		opt.Seal = &docxtpl.Image{PNG: img, Width: w, Height: h}
	}
	out, err := tpl.Fill(data, opt)
	if probs := docxtpl.AsProblems(err); len(probs) > 0 {
		return nil, "", app.Fail(probs[0].Code, probs[0].String())
	} else if err != nil {
		return nil, "", err
	}
	ext := ".docx"
	if req.PDF {
		if out, err = s.ToPDF(ctx, out); err != nil {
			return nil, "", err
		}
		ext = ".pdf"
	}
	detail := map[string]any{"kind": req.Kind, "object": sub.Object, "template": req.Template, "template_sha256": tsum, "output_sha256": sha256hex(out),
		"seal": req.Seal, "format": strings.TrimPrefix(ext, ".")}
	action := "template_report"
	if req.Seal {
		action = "seal"
	}
	if err := s.audit(ctx, p, sub.Enterprise, action, detail); err != nil {
		return nil, "", err
	}
	name := strings.TrimSpace(unsafeName.ReplaceAllString(sub.Title, "_"))
	return out, name + ext, nil
}
