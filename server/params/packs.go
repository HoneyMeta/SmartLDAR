package params

import (
	"crypto/ed25519"
	"encoding/base64"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

// Pack is a bundle of standards layered on top of the national library: provincial (local)
// standards or industry requirements. Built-in packs are embedded from packs/<key>/pack.yaml;
// packs placed in <data dir>/packs/<key>/pack.yaml are loaded at start. An external pack is
// marked signed when pack.yaml.sig is a valid Ed25519 signature of pack.yaml by a key in
// TrustedKeys.
//
// An enterprise selects the local standards that apply to it (enterprise.local_standards).
// Every rule then resolves to the strictest of the unit's national standard and those local
// standards (see Leak, Frequency, RepairRule). Values that have not been checked against the
// original text go in Pending: they are shown, never applied.
type Pack struct {
	Key       string      `yaml:"key" json:"key"`
	Name      string      `yaml:"name" json:"name"`
	NameEN    string      `yaml:"name_en" json:"name_en"`
	Kind      string      `yaml:"kind" json:"kind"` // province, industry or template
	Region    string      `yaml:"region" json:"region,omitempty"`
	Version   string      `yaml:"version" json:"version"`
	Publisher string      `yaml:"publisher" json:"publisher"`
	Summary   string      `yaml:"summary" json:"summary"`
	Checked   string      `yaml:"checked" json:"checked"` // date the values were checked against the original texts
	Standards []*Standard `yaml:"standards" json:"standards"`
	Pending   []Pending   `yaml:"pending" json:"pending,omitempty"`
	Notes     string      `yaml:"notes" json:"notes,omitempty"` // knowledge-base entries, "## title / source: / text"
	// Template packs (templates.go).
	EquipmentKinds []*EquipmentKind `yaml:"equipment_kinds" json:"equipment_kinds,omitempty"`
	UnitTypes      []*UnitType      `yaml:"unit_types" json:"unit_types,omitempty"`
	Reports        []*PackReport    `yaml:"reports" json:"reports,omitempty"`
	Files          []PackFile       `yaml:"files" json:"-"`
	Builtin        bool             `yaml:"-" json:"builtin"`
	Signed         bool             `yaml:"-" json:"signed"`
	Source         string           `yaml:"-" json:"-"`
}

// Pending is a requirement that is known to exist but whose values have not been checked
// against the original text yet.
type Pending struct {
	Code  string `yaml:"code" json:"code"`
	Title string `yaml:"title" json:"title"`
	URL   string `yaml:"url" json:"url,omitempty"`
	Text  string `yaml:"text" json:"text"`
}

// Components are the component types of the ledger (HJ 1230 table B.1).
var Components = []string{"pump", "compressor", "agitator", "valve", "open_ended", "relief", "sampling", "flange", "connector", "other"}

// TrustedKeys are the base64 Ed25519 public keys whose signatures mark an external pack as
// published by HoneyMeta (蜂元科技). The private key is never in the repository.
var TrustedKeys = []string{
	"NAK5O0yYxagwZp4S6IC2GuQWRVNB/BosTZsCTyAIbH8=", // HoneyMeta pack signing key 2026-12
}

var mediumClasses = []string{"gas", "volatile_liquid", "other_liquid"}

// ParsePack reads a pack file.
func ParsePack(b []byte) (*Pack, error) {
	var p Pack
	dec := yaml.NewDecoder(strings.NewReader(string(b)))
	dec.KnownFields(true)
	if err := dec.Decode(&p); err != nil {
		return nil, fmt.Errorf("pack: %w", err)
	}
	return &p, nil
}

// AddPack validates a pack and adds its standards to the library.
func (l *Library) AddPack(p *Pack) error {
	return l.update(func(st *state) error { return addTo(st, p) })
}

// ReplacePack installs p, replacing a loaded pack with the same key (an upgrade) in one step.
func (l *Library) ReplacePack(p *Pack) error {
	return l.update(func(st *state) error {
		if old := findPack(st, p.Key); old != nil {
			if old.Builtin {
				return fmt.Errorf("pack %s is built in", p.Key)
			}
			removeFrom(st, old)
		}
		return addTo(st, p)
	})
}

// RemovePack unloads an external pack. Built-in packs cannot be removed.
func (l *Library) RemovePack(key string) error {
	return l.update(func(st *state) error {
		p := findPack(st, key)
		if p == nil {
			return fmt.Errorf("pack %s is not loaded", key)
		}
		if p.Builtin {
			return fmt.Errorf("pack %s is built in", key)
		}
		removeFrom(st, p)
		for _, s := range st.standards {
			if s.Inherit != "" && st.byKey[s.Inherit] == nil {
				return fmt.Errorf("standard %s inherits from pack %s", s.Key, key)
			}
		}
		return nil
	})
}

func findPack(st *state, key string) *Pack {
	for _, q := range st.packs {
		if q.Key == key {
			return q
		}
	}
	return nil
}

func removeFrom(st *state, p *Pack) {
	in := map[*Standard]bool{}
	for _, s := range p.Standards {
		in[s] = true
		delete(st.byKey, s.Key)
	}
	ss := st.standards[:0:0]
	for _, s := range st.standards {
		if !in[s] {
			ss = append(ss, s)
		}
	}
	st.standards = ss
	ps := st.packs[:0:0]
	for _, q := range st.packs {
		if q != p {
			ps = append(ps, q)
		}
	}
	st.packs = ps
}

func addTo(st *state, p *Pack) error {
	if p.Key == "" || p.Name == "" || strings.ContainsAny(p.Key, `/\. `) {
		return errors.New("pack: key and name are required; the key is a folder name")
	}
	if p.Kind != "province" && p.Kind != "industry" && p.Kind != "template" {
		return fmt.Errorf("pack %s: kind must be province, industry or template", p.Key)
	}
	if err := checkTemplates(p); err != nil {
		return fmt.Errorf("pack %s: %w", p.Key, err)
	}
	if findPack(st, p.Key) != nil {
		return fmt.Errorf("pack %s: already loaded", p.Key)
	}
	seen := map[string]bool{}
	for _, s := range p.Standards {
		if s.Key == "" || strings.Contains(s.Key, "+") {
			return fmt.Errorf("pack %s: invalid standard key %q", p.Key, s.Key)
		}
		if _, dup := st.byKey[s.Key]; dup || seen[s.Key] {
			return fmt.Errorf("pack %s: standard %s already defined", p.Key, s.Key)
		}
		seen[s.Key] = true
	}
	for _, s := range p.Standards {
		if err := checkStandard(st.byKey, s, seen); err != nil {
			return fmt.Errorf("pack %s: %s: %w", p.Key, s.Key, err)
		}
	}
	for _, s := range p.Standards {
		s.Pack = p.Key
		if s.Layer == "" {
			s.Layer = "local"
			if p.Kind == "industry" {
				s.Layer = "industry"
			}
		}
		if s.Region == "" {
			s.Region = p.Region
		}
		if s.Status == "" {
			s.Status = "verified"
			if s.Leak == nil && len(s.Frequency) == 0 && s.Repair == nil && s.Initial == nil && s.RecordYears == nil && len(s.Exemptions) == 0 {
				s.Status = "reference"
			}
		}
		st.standards = append(st.standards, s)
		st.byKey[s.Key] = s
	}
	st.packs = append(st.packs, p)
	return nil
}

func checkStandard(byKey map[string]*Standard, s *Standard, inPack map[string]bool) error {
	if s.Code == "" || s.Title == "" {
		return errors.New("code and title are required")
	}
	if s.Layer == "national" {
		return errors.New("a pack cannot add a national standard")
	}
	if s.Status != "" && s.Status != "verified" && s.Status != "reference" {
		return errors.New("status must be verified or reference")
	}
	for _, k := range s.AppliesTo {
		if st, ok := byKey[k]; !ok || st.Layer != "national" {
			return fmt.Errorf("applies_to: %s is not a national standard", k)
		}
	}
	if s.Inherit != "" {
		if _, ok := byKey[s.Inherit]; !ok && !inPack[s.Inherit] {
			return fmt.Errorf("inherits unknown %s", s.Inherit)
		}
	}
	for _, k := range s.Skip {
		if !contains(Flags, k.Flag) {
			return fmt.Errorf("skip: unknown flag %q", k.Flag)
		}
		for _, b := range k.Bases {
			if st, ok := byKey[b]; !ok || st.Layer != "national" {
				return fmt.Errorf("skip: %s is not a national standard", b)
			}
		}
	}
	if lk := s.Leak; lk != nil {
		if lk.Comparator != "gt" && lk.Comparator != "ge" {
			return errors.New("leak.comparator must be gt or ge")
		}
		if lk.Clause == "" || len(lk.Values) == 0 {
			return errors.New("leak needs clause and values")
		}
		for _, v := range lk.Values {
			if !contains(mediumClasses, v.MediumClass) {
				return fmt.Errorf("leak: unknown medium_class %q", v.MediumClass)
			}
			if v.General == nil && v.KeyRegion == nil {
				return errors.New("leak: a row needs general or key_region")
			}
			for _, x := range []*float64{v.General, v.KeyRegion} {
				if x != nil && *x <= 0 {
					return errors.New("leak: values must be positive")
				}
			}
			for _, c := range v.Components {
				if !contains(Components, c) {
					return fmt.Errorf("leak: unknown component %q", c)
				}
			}
			if v.When != "" && !contains(Flags, v.When) {
				return fmt.Errorf("leak: unknown flag %q", v.When)
			}
		}
	}
	for _, f := range s.Frequency {
		if f.Months <= 0 || f.Clause == "" || len(f.Components) == 0 {
			return errors.New("frequency needs components, months and clause")
		}
		for _, c := range f.Components {
			if !contains(Components, c) {
				return fmt.Errorf("frequency: unknown component %q", c)
			}
		}
	}
	if x := s.Extension; x != nil {
		if x.AfterPeriods <= 0 || x.MaxFactor < 1 || x.MaxFactor > 2 || x.Clause == "" || x.Text == "" {
			return errors.New("extension needs after_periods, max_factor (1 to 2), clause and text")
		}
		for _, m := range x.Media {
			if !contains([]string{"gas", "light_liquid", "heavy_liquid"}, m) {
				return fmt.Errorf("extension: unknown medium %q", m)
			}
		}
	}
	if r := s.Repair; r != nil && (r.FirstDays <= 0 || r.CompleteDays < r.FirstDays || r.Clause == "") {
		return errors.New("repair needs first_days ≤ complete_days and clause")
	}
	if r := s.Repair; r != nil && r.Urgent != nil && (r.Urgent.Hours <= 0 || r.Urgent.SV <= 0 || r.Urgent.Clause == "") {
		return errors.New("repair.urgent needs sv, hours and clause")
	}
	for _, x := range s.Exemptions {
		if !contains(ExemptReasons, x.Reason) {
			return fmt.Errorf("exemptions: unknown reason %q", x.Reason)
		}
		if x.Clause == "" || x.Text == "" {
			return errors.New("exemptions need clause and text")
		}
		for _, c := range x.Components {
			if !contains(Components, c) {
				return fmt.Errorf("exemptions: unknown component %q", c)
			}
		}
	}
	if s.ExemptAs != nil {
		return errors.New("exempt_as is only for the national standards")
	}
	if i := s.Initial; i != nil && (i.Days <= 0 || i.Clause == "") {
		return errors.New("initial needs days and clause")
	}
	return nil
}

// embeddedPacks are more built-in pack trees (<dir>/<key>/pack.yaml), added by the commercial
// edition (pro_packs.go).
var embeddedPacks []struct {
	fs  fs.FS
	dir string
}

// loadEmbeddedPacks adds the built-in packs in dir.
func (l *Library) loadEmbeddedPacks(fsys fs.FS, dir string) error {
	files, err := fs.Glob(fsys, dir+"/*/pack.yaml")
	if err != nil {
		return err
	}
	sort.Strings(files)
	for _, f := range files {
		b, err := fs.ReadFile(fsys, f)
		if err != nil {
			return err
		}
		p, err := ParsePack(b)
		if err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
		if want := path.Base(path.Dir(f)); p.Key != want {
			return fmt.Errorf("%s: key %q must match the folder name", f, p.Key)
		}
		p.Builtin, p.Signed, p.Source = true, true, f
		if err := l.AddPack(p); err != nil {
			return err
		}
	}
	return nil
}

// LoadDir adds the packs found in dir/<key>/pack.yaml. A pack that does not load is skipped
// and reported; the server still starts. Packs already loaded from the same file are skipped.
func (l *Library) LoadDir(dir string) (loaded []string, problems []error) {
	cleanDir(dir)
	files, _ := filepath.Glob(filepath.Join(dir, "*", "pack.yaml"))
	sort.Strings(files)
outer:
	for _, f := range files {
		for _, q := range l.Packs() {
			if q.Source == f {
				continue outer
			}
		}
		b, err := os.ReadFile(f)
		if err != nil {
			problems = append(problems, err)
			continue
		}
		p, err := ParsePack(b)
		if err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", f, err))
			continue
		}
		p.Source = f
		if sig, err := os.ReadFile(f + ".sig"); err == nil {
			p.Signed = VerifyPack(b, sig)
		}
		if err := l.AddPack(p); err != nil {
			problems = append(problems, fmt.Errorf("%s: %w", f, err))
			continue
		}
		// A report template whose file is missing or altered stays listed but unusable.
		problems = append(problems, p.checkFiles()...)
		loaded = append(loaded, p.Key)
	}
	return loaded, problems
}

// InstallPack checks a pack file and its optional signature, writes them to dir/<key>/ and
// loads the pack, replacing an earlier version of the same external pack. A signature that
// does not verify is refused rather than ignored.
func (l *Library) InstallPack(dir string, data, sig []byte) (*Pack, error) {
	p, err := ParsePack(data)
	if err != nil {
		return nil, err
	}
	if len(p.Files) > 0 {
		return nil, errors.New("pack: 带报告模板文件的包请上传 zip 压缩包")
	}
	if len(sig) > 0 {
		if !VerifyPack(data, sig) {
			return nil, errors.New("pack: 签名无效（文件被改动过，或不是蜂元签发的包）")
		}
		p.Signed = true
	}
	if old, ok := l.Pack(p.Key); ok && old.Builtin {
		return nil, fmt.Errorf("pack %s is built in", p.Key)
	}
	// Dry run: the pack must load against the current library before anything is written.
	trial := l.st().clone()
	if old := findPack(trial, p.Key); old != nil {
		removeFrom(trial, old)
	}
	probe, _ := ParsePack(data)
	if err := addTo(trial, probe); err != nil {
		return nil, err
	}
	target := filepath.Join(dir, p.Key)
	if err := os.MkdirAll(target, 0o755); err != nil {
		return nil, err
	}
	p.Source = filepath.Join(target, "pack.yaml")
	if err := writeAtomic(p.Source, data); err != nil {
		return nil, err
	}
	if len(sig) > 0 {
		err = writeAtomic(p.Source+".sig", sig)
	} else {
		err = os.Remove(p.Source + ".sig")
		if errors.Is(err, os.ErrNotExist) {
			err = nil
		}
	}
	if err != nil {
		return nil, err
	}
	return p, l.ReplacePack(p)
}

// UninstallPack unloads an external pack and deletes its folder under dir.
func (l *Library) UninstallPack(dir, key string) error {
	p, ok := l.Pack(key)
	if !ok {
		return fmt.Errorf("pack %s is not loaded", key)
	}
	if err := l.RemovePack(key); err != nil {
		return err
	}
	if p.Source != "" && filepath.Dir(filepath.Dir(p.Source)) == filepath.Clean(dir) {
		return os.RemoveAll(filepath.Dir(p.Source))
	}
	return nil
}

func writeAtomic(f string, b []byte) error {
	tmp := f + ".tmp"
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, f)
}

// SignPack returns the signature file content for a pack file.
func SignPack(seed []byte, pack []byte) ([]byte, error) {
	if len(seed) != ed25519.SeedSize {
		return nil, errors.New("pack: invalid signing key")
	}
	sig := ed25519.Sign(ed25519.NewKeyFromSeed(seed), pack)
	return []byte(base64.StdEncoding.EncodeToString(sig) + "\n"), nil
}

// VerifyPack reports whether sig is a trusted signature of pack.
func VerifyPack(pack, sig []byte) bool {
	s, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sig)))
	if err != nil || len(s) != ed25519.SignatureSize {
		return false
	}
	for _, k := range TrustedKeys {
		pub, err := base64.StdEncoding.DecodeString(k)
		if err == nil && len(pub) == ed25519.PublicKeySize && ed25519.Verify(pub, pack, s) {
			return true
		}
	}
	return false
}

// Pack returns a loaded pack by key.
func (l *Library) Pack(key string) (*Pack, bool) {
	p := findPack(l.st(), key)
	return p, p != nil
}

// LocalStandards lists the standards an enterprise can select on top of the national ones.
func (l *Library) LocalStandards() []*Standard {
	var out []*Standard
	for _, s := range l.Standards() {
		if s.Layer != "national" {
			out = append(out, s)
		}
	}
	return out
}

// IsLocal reports whether key is a selectable local or industry standard.
func (l *Library) IsLocal(key string) bool {
	s, ok := l.get(key)
	return ok && s.Layer != "national"
}

// SplitKey splits a composite key "GB31571+DB37_xxx" into the unit's national standard and
// the enterprise's local standards (SQL: ldar_std).
func SplitKey(k string) (string, []string) {
	parts := strings.Split(k, "+")
	return parts[0], parts[1:]
}

// ComposeKey is the inverse of SplitKey.
func ComposeKey(base string, locals []string) string {
	if len(locals) == 0 {
		return base
	}
	return base + "+" + strings.Join(locals, "+")
}

// layers returns the local standards that apply on top of base. A key that is no longer in
// the library (its pack was removed) is an error: a stricter rule must not be dropped silently.
func (l *Library) layers(base string, locals []string) ([]*Standard, error) {
	var out []*Standard
	for _, k := range locals {
		if k == "" {
			continue
		}
		s, ok := l.get(k)
		if !ok {
			return nil, fmt.Errorf("企业选择的地方标准 %s 不在参数库中（标准包未加载？）", k)
		}
		if len(s.AppliesTo) > 0 && !contains(s.AppliesTo, base) {
			continue
		}
		out = append(out, s)
	}
	return out, nil
}

// stricterLeak reports whether a is stricter than b: a lower value, or the same value with
// “大于等于” against “超过”.
func stricterLeak(a, b LeakThreshold) bool {
	return a.Value < b.Value || (a.Value == b.Value && a.Comparator == "ge" && b.Comparator == "gt")
}

func joinNote(a, b string) string {
	if a == "" {
		return b
	}
	return a + "；" + b
}

func mergeRefs(a, b Ref, roleA, roleB string) Ref {
	if a.Standard == b.Standard && a.Clause == b.Clause {
		return a
	}
	return Ref{Standard: a.Standard + "+" + b.Standard, Code: a.String() + "（" + roleA + "）；" + b.String() + "（" + roleB + "）"}
}
