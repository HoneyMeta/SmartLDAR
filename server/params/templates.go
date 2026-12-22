package params

// Template packs (kind: template) carry report templates (reports/*.docx, listed with their
// sha256 in pack.yaml) and unit templates: equipment kinds and unit types
// (docs/design-templates.md 5, 6). The signature covers pack.yaml only; the files are covered
// through their hashes, checked when the pack loads and on every read.

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// ReportKinds are the report kinds a template can be for (report.Kinds).
var ReportKinds = []string{"detection", "repair_order", "qc_records"}

// EquipmentKind is an entry of the equipment kind library: candidates for the equipment
// “kind” field and component types to suggest when marking points on it.
type EquipmentKind struct {
	Key        string   `yaml:"key" json:"key"`
	Name       string   `yaml:"name" json:"name"`
	NameEN     string   `yaml:"name_en" json:"name_en"`
	Components []string `yaml:"components" json:"components"`
	Pack       string   `yaml:"-" json:"pack"`
}

// AreaTemplate is an area a unit template creates.
type AreaTemplate struct {
	Code string `yaml:"code" json:"code"`
	Name string `yaml:"name" json:"name"`
}

// UnitType is a unit template: the usual areas and equipment kinds. It never sets the emission
// standard or the accounting industry, and no quantities.
type UnitType struct {
	Key            string         `yaml:"key" json:"key"`
	Name           string         `yaml:"name" json:"name"`
	NameEN         string         `yaml:"name_en" json:"name_en"`
	UnitType       string         `yaml:"unit_type" json:"unit_type,omitempty"` // 附录 B.1 装置类型; empty: chosen by the user
	Areas          []AreaTemplate `yaml:"areas" json:"areas"`
	EquipmentKinds []string       `yaml:"equipment_kinds" json:"equipment_kinds"`
	Source         string         `yaml:"source" json:"source"`
	Pack           string         `yaml:"-" json:"pack"`
}

// PackReport is a report template of a pack.
type PackReport struct {
	Key     string `yaml:"key" json:"key"`
	Kind    string `yaml:"kind" json:"kind"`
	Name    string `yaml:"name" json:"name"`
	File    string `yaml:"file" json:"file"`
	Source  string `yaml:"source" json:"source"`
	License string `yaml:"license" json:"license"`
	SHA256  string `yaml:"-" json:"sha256"`
	Broken  string `yaml:"-" json:"broken,omitempty"` // why the file cannot be used
}

// PackFile lists a file of the pack besides pack.yaml.
type PackFile struct {
	Path   string `yaml:"path" json:"path"`
	SHA256 string `yaml:"sha256" json:"sha256"`
}

var (
	tplKeyRe  = regexp.MustCompile(`^[a-z][a-z0-9_]{0,39}$`)
	reportRe  = regexp.MustCompile(`^reports/[^/\\:*?"<>|]+\.docx$`)
	sha256Re  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	unitTypes = []string{"", "petrochemical", "other"}
)

// checkTemplates checks the template parts of a pack. Only template packs may have them, and
// template packs have no standards.
func checkTemplates(p *Pack) error {
	if p.Kind != "template" {
		if len(p.EquipmentKinds)+len(p.UnitTypes)+len(p.Reports)+len(p.Files) > 0 {
			return errors.New("only a template pack can have equipment kinds, unit types, reports or files")
		}
		return nil
	}
	if len(p.Standards) > 0 || len(p.Pending) > 0 {
		return errors.New("a template pack cannot have standards")
	}
	kinds := map[string]bool{}
	for _, k := range p.EquipmentKinds {
		if !tplKeyRe.MatchString(k.Key) || k.Name == "" || kinds[k.Key] {
			return fmt.Errorf("equipment kind %q: key (lower case) and name are required, keys are unique", k.Key)
		}
		kinds[k.Key] = true
		for _, c := range k.Components {
			if !contains(Components, c) {
				return fmt.Errorf("equipment kind %s: unknown component %q", k.Key, c)
			}
		}
	}
	types := map[string]bool{}
	for _, u := range p.UnitTypes {
		if !tplKeyRe.MatchString(u.Key) || u.Name == "" || types[u.Key] {
			return fmt.Errorf("unit type %q: key (lower case) and name are required, keys are unique", u.Key)
		}
		types[u.Key] = true
		if !contains(unitTypes, u.UnitType) {
			return fmt.Errorf("unit type %s: unit_type must be petrochemical, other or empty", u.Key)
		}
		if strings.TrimSpace(u.Source) == "" {
			return fmt.Errorf("unit type %s: source is required", u.Key)
		}
		codes := map[string]bool{}
		for _, a := range u.Areas {
			if a.Code == "" || len(a.Code) > 8 || a.Name == "" || codes[a.Code] {
				return fmt.Errorf("unit type %s: area %q needs a unique code (up to 8 characters) and a name", u.Key, a.Code)
			}
			codes[a.Code] = true
		}
		for _, k := range u.EquipmentKinds {
			if !kinds[k] && !baseKind(k) {
				return fmt.Errorf("unit type %s: unknown equipment kind %q", u.Key, k)
			}
		}
	}
	files := map[string]string{}
	for _, f := range p.Files {
		if !reportRe.MatchString(f.Path) || strings.Contains(f.Path, "..") || !sha256Re.MatchString(f.SHA256) {
			return fmt.Errorf("file %q: only reports/<name>.docx with a sha256 (64 hex digits)", f.Path)
		}
		if _, dup := files[strings.ToLower(f.Path)]; dup {
			return fmt.Errorf("file %s listed twice", f.Path)
		}
		files[strings.ToLower(f.Path)] = f.SHA256
	}
	reports := map[string]bool{}
	for _, r := range p.Reports {
		if !tplKeyRe.MatchString(r.Key) || r.Name == "" || reports[r.Key] {
			return fmt.Errorf("report %q: key (lower case) and name are required, keys are unique", r.Key)
		}
		reports[r.Key] = true
		if !contains(ReportKinds, r.Kind) {
			return fmt.Errorf("report %s: kind must be one of %s", r.Key, strings.Join(ReportKinds, ", "))
		}
		h, ok := files[strings.ToLower(r.File)]
		if !ok {
			return fmt.Errorf("report %s: file %q is not listed in files", r.Key, r.File)
		}
		if strings.TrimSpace(r.Source) == "" {
			return fmt.Errorf("report %s: source is required", r.Key)
		}
		r.SHA256 = h
	}
	return nil
}

func sha(b []byte) string {
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}

// checkFiles marks the reports whose file is missing or does not match its hash.
func (p *Pack) checkFiles() []error {
	var errs []error
	for _, r := range p.Reports {
		r.Broken = ""
		if _, err := p.readFile(r); err != nil {
			r.Broken = err.Error()
			errs = append(errs, fmt.Errorf("pack %s: report %s: %w", p.Key, r.Key, err))
		}
	}
	return errs
}

func (p *Pack) readFile(r *PackReport) ([]byte, error) {
	if p.Source == "" || p.Builtin {
		return nil, errors.New("文件不存在")
	}
	b, err := os.ReadFile(filepath.Join(filepath.Dir(p.Source), filepath.FromSlash(r.File)))
	if err != nil {
		return nil, errors.New("文件不存在")
	}
	if sha(b) != r.SHA256 {
		return nil, errors.New("文件与 pack.yaml 记录的 sha256 不符")
	}
	return b, nil
}

// ReportFile reads a report template of a loaded pack, checking its hash.
func (l *Library) ReportFile(packKey, reportKey string) ([]byte, *PackReport, error) {
	p, ok := l.Pack(packKey)
	if !ok {
		return nil, nil, fmt.Errorf("模板包 %s 未加载", packKey)
	}
	for _, r := range p.Reports {
		if r.Key == reportKey {
			b, err := p.readFile(r)
			return b, r, err
		}
	}
	return nil, nil, fmt.Errorf("模板包 %s 里没有模板 %s", packKey, reportKey)
}

// EquipmentKinds lists the equipment kinds of all loaded packs.
func (l *Library) EquipmentKinds() []*EquipmentKind {
	var out []*EquipmentKind
	for _, p := range l.Packs() {
		for _, k := range p.EquipmentKinds {
			k.Pack = p.Key
			out = append(out, k)
		}
	}
	return out
}

// UnitTypes lists the unit templates of all loaded packs.
func (l *Library) UnitTypes() []*UnitType {
	var out []*UnitType
	for _, p := range l.Packs() {
		for _, u := range p.UnitTypes {
			u.Pack = p.Key
			out = append(out, u)
		}
	}
	return out
}

// UnitType returns a unit template by pack and key.
func (l *Library) UnitType(packKey, key string) (*UnitType, bool) {
	p, ok := l.Pack(packKey)
	if !ok {
		return nil, false
	}
	for _, u := range p.UnitTypes {
		if u.Key == key {
			u.Pack = p.Key
			return u, true
		}
	}
	return nil, false
}

// Limits of a pack archive.
const (
	maxPackZip     = 50 << 20
	maxPackEntries = 100
	maxPackFile    = 10 << 20
)

func zipName(name string) bool {
	if name == "" || strings.ContainsAny(name, "\\:\x00") || strings.HasPrefix(name, "/") {
		return false
	}
	for _, seg := range strings.Split(name, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return false
		}
	}
	return true
}

// readPackZip reads a pack archive: pack.yaml, an optional pack.yaml.sig and reports/*.docx.
func readPackZip(data []byte) (map[string][]byte, error) {
	if len(data) > maxPackZip {
		return nil, errors.New("压缩包超过 50 MB")
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) {
		return nil, errors.New("不是有效的 zip 压缩包")
	}
	if len(zr.File) > maxPackEntries {
		return nil, errors.New("压缩包条目超过 100 个")
	}
	out := map[string][]byte{}
	seen := map[string]bool{}
	var total int64
	for _, f := range zr.File {
		name := strings.TrimPrefix(f.Name, "./")
		if strings.HasSuffix(name, "/") {
			if name != "reports/" {
				return nil, fmt.Errorf("不允许的目录 %s", name)
			}
			continue
		}
		if !zipName(name) || !(name == "pack.yaml" || name == "pack.yaml.sig" || reportRe.MatchString(name)) {
			return nil, fmt.Errorf("不允许的文件 %s：只能有 pack.yaml、pack.yaml.sig 和 reports/*.docx", f.Name)
		}
		if seen[strings.ToLower(name)] {
			return nil, fmt.Errorf("文件重名 %s", name)
		}
		seen[strings.ToLower(name)] = true
		if f.Flags&0x1 != 0 || (f.Method != zip.Store && f.Method != zip.Deflate) {
			return nil, fmt.Errorf("%s：加密或不支持的压缩方法", name)
		}
		rc, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("%s：%w", name, err)
		}
		b, err := io.ReadAll(io.LimitReader(rc, maxPackFile+1))
		rc.Close()
		if err != nil {
			return nil, fmt.Errorf("%s：内容损坏", name)
		}
		if len(b) > maxPackFile {
			return nil, fmt.Errorf("%s 超过 10 MB", name)
		}
		if total += int64(len(b)); total > maxPackZip {
			return nil, errors.New("解压后超过 50 MB")
		}
		out[name] = b
	}
	if out["pack.yaml"] == nil {
		return nil, errors.New("压缩包里没有 pack.yaml")
	}
	return out, nil
}

// IsPackZip reports whether an upload is a pack archive rather than a pack.yaml.
func IsPackZip(data []byte) bool { return bytes.HasPrefix(data, []byte("PK\x03\x04")) }

// PeekPack parses the pack.yaml of an upload (a pack.yaml or a pack archive) without checking
// the rest: the caller looks at what an upgrade would drop before installing it.
func PeekPack(data []byte) (*Pack, error) {
	if !IsPackZip(data) {
		return ParsePack(data)
	}
	files, err := readPackZip(data)
	if err != nil {
		return nil, err
	}
	return ParsePack(files["pack.yaml"])
}

// InstallPackZip installs a pack from an archive. Every file must be listed in pack.yaml with
// its hash, check vets each report template (the template whitelist); nothing is written until
// all of it passes. The new folder then replaces the old one: on Windows a folder cannot be
// replaced in one step, so the old one is renamed to <key>.old first and removed afterwards;
// LoadDir clears leftovers at start.
func (l *Library) InstallPackZip(dir string, data []byte, check func(r *PackReport, docx []byte) error) (*Pack, error) {
	files, err := readPackZip(data)
	if err != nil {
		return nil, err
	}
	yml, sig := files["pack.yaml"], files["pack.yaml.sig"]
	p, err := ParsePack(yml)
	if err != nil {
		return nil, err
	}
	if len(sig) > 0 {
		if !VerifyPack(yml, sig) {
			return nil, errors.New("pack: 签名无效（文件被改动过，或不是蜂元签发的包）")
		}
		p.Signed = true
	}
	if old, ok := l.Pack(p.Key); ok && old.Builtin {
		return nil, fmt.Errorf("pack %s is built in", p.Key)
	}
	trial := l.st().clone()
	if old := findPack(trial, p.Key); old != nil {
		removeFrom(trial, old)
	}
	probe, _ := ParsePack(yml)
	if err := addTo(trial, probe); err != nil {
		return nil, err
	}
	listed := map[string]bool{}
	for _, f := range p.Files {
		b, ok := files[f.Path]
		if !ok {
			return nil, fmt.Errorf("pack.yaml 列出的 %s 不在压缩包里", f.Path)
		}
		if sha(b) != f.SHA256 {
			return nil, fmt.Errorf("%s 与 pack.yaml 记录的 sha256 不符", f.Path)
		}
		listed[f.Path] = true
	}
	for name := range files {
		if name != "pack.yaml" && name != "pack.yaml.sig" && !listed[name] {
			return nil, fmt.Errorf("%s 没有在 pack.yaml 的 files 里列出", name)
		}
	}
	for _, r := range probe.Reports {
		if check != nil {
			if err := check(r, files[r.File]); err != nil {
				return nil, fmt.Errorf("模板 %s（%s）：%w", r.Key, r.File, err)
			}
		}
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	tmp := filepath.Join(dir, fmt.Sprintf(".tmp-%s-%d", p.Key, time.Now().UnixNano()))
	defer os.RemoveAll(tmp)
	for name, b := range files {
		f := filepath.Join(tmp, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(f, b, 0o644); err != nil {
			return nil, err
		}
	}
	target := filepath.Join(dir, p.Key)
	old := target + ".old"
	_ = os.RemoveAll(old)
	if _, err := os.Stat(target); err == nil {
		if err := os.Rename(target, old); err != nil {
			return nil, err
		}
	}
	if err := os.Rename(tmp, target); err != nil {
		_ = os.Rename(old, target)
		return nil, err
	}
	_ = os.RemoveAll(old)
	p.Source = filepath.Join(target, "pack.yaml")
	if err := checkTemplates(p); err != nil { // sets the reports' hashes
		return nil, err
	}
	if errs := p.checkFiles(); len(errs) > 0 {
		return nil, errs[0]
	}
	return p, l.ReplacePack(p)
}

// cleanDir removes what an interrupted installation left behind.
func cleanDir(dir string) {
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		n := e.Name()
		if e.IsDir() && (strings.HasPrefix(n, ".tmp-") || strings.HasSuffix(n, ".old")) {
			_ = os.RemoveAll(filepath.Join(dir, n))
		}
	}
}

// baseKinds are the equipment kinds of the built-in generic pack. Unit types in other template
// packs may use them without repeating them.
var baseKinds = sync.OnceValue(func() map[string]bool {
	out := map[string]bool{}
	b, err := dataFS.ReadFile("packs/generic/pack.yaml")
	if err != nil {
		return out
	}
	var p struct {
		EquipmentKinds []struct {
			Key string `yaml:"key"`
		} `yaml:"equipment_kinds"`
	}
	if yaml.Unmarshal(b, &p) == nil {
		for _, k := range p.EquipmentKinds {
			out[k.Key] = true
		}
	}
	return out
})

func baseKind(k string) bool { return baseKinds()[k] }
