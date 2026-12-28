// Package params is the legal parameter library: leak definitions, detection frequencies,
// repair deadlines and quality-control limits from the national standards, each with its
// standard and clause. Values are data (data/*.yaml), not code, and are covered by boundary
// tests. Provincial standards and permit requirements are layered on top as overrides; the
// strictest value applies.
package params

import (
	"embed"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"gopkg.in/yaml.v3"
)

//go:embed data/*.yaml packs
var dataFS embed.FS

// LeakValue is one row of a leak-definition table.
type LeakValue struct {
	MediumClass string   `yaml:"medium_class" json:"medium_class"`
	Components  []string `yaml:"components" json:"components,omitempty"` // empty: all components
	When        string   `yaml:"when" json:"when,omitempty"`             // only for points with this flag (see Flags)
	Clause      string   `yaml:"clause" json:"clause,omitempty"`         // when the row has its own clause
	General     *float64 `yaml:"general" json:"general,omitempty"`
	KeyRegion   *float64 `yaml:"key_region" json:"key_region,omitempty"`
}

// LeakDef is the leak definition of a standard.
type LeakDef struct {
	Comparator string      `yaml:"comparator" json:"comparator"` // gt or ge
	Clause     string      `yaml:"clause" json:"clause"`
	Values     []LeakValue `yaml:"values" json:"values"`
	Text       string      `yaml:"text" json:"text,omitempty"`
}

// Frequency is a detection interval rule.
type Frequency struct {
	Components []string `yaml:"components" json:"components"`
	Media      []string `yaml:"media" json:"media,omitempty"`
	Months     int      `yaml:"months" json:"months"`
	Clause     string   `yaml:"clause" json:"clause"`
	Text       string   `yaml:"text" json:"text"`
	Assumption bool     `yaml:"assumption" json:"assumption,omitempty"`
}

// Repair is the repair deadline rule.
type Repair struct {
	FirstDays       int      `yaml:"first_days" json:"first_days"`
	CompleteDays    int      `yaml:"complete_days" json:"complete_days"`
	Urgent          *Urgent  `yaml:"urgent" json:"urgent,omitempty"`
	Clause          string   `yaml:"clause" json:"clause"`
	DelayClause     string   `yaml:"delay_clause" json:"delay_clause"`
	DelayText       string   `yaml:"delay_text" json:"delay_text"`
	DelayConditions []string `yaml:"delay_conditions" json:"delay_conditions"`
}

// Urgent is a shorter first-attempt deadline for severe leaks (e.g. ≥10 000 μmol/mol: 48 h).
type Urgent struct {
	SV     float64 `yaml:"sv" json:"sv"`         // leak detection value from which it applies
	Hours  int     `yaml:"hours" json:"hours"`   // first attempt within this many hours of finding the leak
	Visual bool    `yaml:"visual" json:"visual"` // also for visible leaks (渗液、滴液)
	Clause string  `yaml:"clause" json:"clause"`
	Text   string  `yaml:"text" json:"text,omitempty"`
	Code   string  `yaml:"-" json:"code,omitempty"` // the standard it comes from (set when resolved)
}

// Skip excludes points with a flag from a layer's leak definition, optionally only on units
// under some national standards (e.g. breather valves in GB 3157x industries).
type Skip struct {
	Flag  string   `yaml:"flag" json:"flag"`
	Bases []string `yaml:"bases" json:"bases,omitempty"`
	Note  string   `yaml:"note" json:"note,omitempty"`
}

func skipped(skips []Skip, base string, flags []string) bool {
	for _, k := range skips {
		if contains(flags, k.Flag) && (len(k.Bases) == 0 || contains(k.Bases, base)) {
			return true
		}
	}
	return false
}

// Point flags select leak-definition rows (LeakValue.When) and layers (Standard.Skip):
//
//	low_hap            the material is shown to contain < 5 % OHAPs/HRVOCs (material.low_hap)
//	special:<type>     the point's special type (point.special), e.g. special:exhaust_duct
var Flags = []string{"low_hap", "special:vent_line", "special:breather_valve", "special:emergency_relief", "special:exhaust_duct"}

// PointFlags builds the flags of a point.
func PointFlags(special string, lowHAP bool) []string {
	var f []string
	if lowHAP {
		f = append(f, "low_hap")
	}
	if special != "" {
		f = append(f, "special:"+special)
	}
	return f
}

// Exemption is a case in which a standard lets a point go without leak detection. Whether a
// point meets it is a person's judgement, recorded with the point together with the evidence.
type Exemption struct {
	Reason     string   `yaml:"reason" json:"reason"`                   // one of ExemptReasons
	Components []string `yaml:"components" json:"components,omitempty"` // empty: all components
	Media      []string `yaml:"media" json:"media,omitempty"`
	Clause     string   `yaml:"clause" json:"clause"`
	Text       string   `yaml:"text" json:"text"`
}

// ExemptReasons are the reasons a point can carry (point.exempt_reason).
var ExemptReasons = []string{"negative_pressure", "sealless", "seal_monitoring", "unmeasurable", "vapor_collection", "other_measure",
	"low_voc_liquid", "short_contact"}

// Valued is a number with its clause.
type Valued struct {
	Value  float64 `yaml:"value" json:"value"`
	Clause string  `yaml:"clause" json:"clause"`
	Note   string  `yaml:"note" json:"note,omitempty"`
}

// Standard is one emission standard's LDAR provisions.
type Standard struct {
	Key            string            `yaml:"key" json:"key"`
	Layer          string            `yaml:"layer" json:"layer"` // national, local (provincial) or industry
	Region         string            `yaml:"region" json:"region,omitempty"`
	Pack           string            `yaml:"-" json:"pack,omitempty"`
	AppliesTo      []string          `yaml:"applies_to" json:"applies_to,omitempty"` // national standards it adds to; empty: all
	Skip           []Skip            `yaml:"skip" json:"skip,omitempty"`             // as a layer, its leak definition does not apply to these points
	Status         string            `yaml:"status" json:"status,omitempty"`         // verified or reference (listed, no values applied)
	Code           string            `yaml:"code" json:"code"`
	Title          string            `yaml:"title" json:"title"`
	Text           string            `yaml:"text" json:"text"`
	URL            string            `yaml:"url" json:"url"`
	Effective      map[string]string `yaml:"effective" json:"effective"`
	Inherit        string            `yaml:"inherit" json:"inherit,omitempty"`
	InheritClause  string            `yaml:"inherit_clause" json:"inherit_clause,omitempty"`
	Note           string            `yaml:"note" json:"note,omitempty"`
	PointThreshold *Valued           `yaml:"point_threshold" json:"point_threshold,omitempty"`
	Leak           *LeakDef          `yaml:"leak" json:"leak,omitempty"`
	Frequency      []Frequency       `yaml:"frequency" json:"frequency,omitempty"`
	Visual         *struct {
		Days   int    `yaml:"days" json:"days"`
		Clause string `yaml:"clause" json:"clause"`
		Scope  string `yaml:"scope" json:"scope"`
	} `yaml:"visual" json:"visual,omitempty"`
	Initial *struct {
		Days   int    `yaml:"days" json:"days"`
		Clause string `yaml:"clause" json:"clause"`
		Text   string `yaml:"text" json:"text"`
	} `yaml:"initial" json:"initial,omitempty"`
	Extension *struct {
		AfterPeriods int      `yaml:"after_periods" json:"after_periods"`
		MaxFactor    float64  `yaml:"max_factor" json:"max_factor"`
		Media        []string `yaml:"media" json:"media,omitempty"` // empty: all media (national standards only, see Longer)
		Clause       string   `yaml:"clause" json:"clause"`
		Text         string   `yaml:"text" json:"text"`
	} `yaml:"extension" json:"extension,omitempty"`
	Repair      *Repair `yaml:"repair" json:"repair,omitempty"`
	RecordYears *Valued `yaml:"record_years" json:"record_years,omitempty"`
	// Exemptions are the cases exempt from detection. ExemptAs also takes over those of another
	// standard, as GB 31570 5.3.3 f) refers to GB 37822.
	Exemptions []Exemption `yaml:"exemptions" json:"exemptions,omitempty"`
	ExemptAs   *struct {
		Standard string `yaml:"standard" json:"standard"`
		Clause   string `yaml:"clause" json:"clause"`
	} `yaml:"exempt_as" json:"exempt_as,omitempty"`
}

// Library is the loaded parameter library.
type Library struct {
	Version  string         `yaml:"version" json:"version"`
	National []*Standard    `yaml:"standards" json:"-"` // as read from national.yaml
	HJ1230   map[string]any `yaml:"hj1230" json:"hj1230"`
	SVChain  map[string]any `yaml:"sv_chain" json:"sv_chain"`
	// Exemptions of HJ 1230 5.3 that the emission standards do not list themselves.
	HJExemptions []Exemption `yaml:"hj1230_exemptions" json:"hj1230_exemptions"`

	// The standards and packs in force. Packs can be installed and removed while the server
	// runs: writers build a new state under mu and swap it in; readers never lock.
	mu  sync.Mutex
	cur atomic.Pointer[state]
}

type state struct {
	standards []*Standard
	byKey     map[string]*Standard
	packs     []*Pack
	gen       uint64
}

func (l *Library) st() *state { return l.cur.Load() }

func (l *Library) get(key string) (*Standard, bool) {
	s, ok := l.st().byKey[key]
	return s, ok
}

// Standards lists all standards in force: national first, then those of the packs.
func (l *Library) Standards() []*Standard { return l.st().standards }

// Packs lists the loaded packs.
func (l *Library) Packs() []*Pack { return l.st().packs }

// Generation changes whenever a pack is added or removed (caches key on it).
func (l *Library) Generation() uint64 { return l.st().gen }

// update applies f to a copy of the state and swaps it in if f succeeds.
func (l *Library) update(f func(*state) error) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := l.st().clone()
	if err := f(n); err != nil {
		return err
	}
	l.cur.Store(n)
	return nil
}

func (o *state) clone() *state {
	n := &state{standards: append([]*Standard{}, o.standards...), byKey: make(map[string]*Standard, len(o.byKey)),
		packs: append([]*Pack{}, o.packs...), gen: o.gen + 1}
	for k, v := range o.byKey {
		n.byKey[k] = v
	}
	return n
}

var (
	once    sync.Once
	lib     *Library
	loadErr error
)

// Load returns the embedded library: the national standards and the built-in packs. External
// packs are added with LoadDir.
func Load() (*Library, error) {
	once.Do(func() { lib, loadErr = parse() })
	return lib, loadErr
}

// parse reads the embedded files into a new library.
func parse() (*Library, error) {
	b, err := dataFS.ReadFile("data/national.yaml")
	if err != nil {
		return nil, err
	}
	var l Library
	if err := yaml.Unmarshal(b, &l); err != nil {
		return nil, fmt.Errorf("params: %w", err)
	}
	st := &state{byKey: map[string]*Standard{}}
	for _, s := range l.National {
		if s.Layer == "" {
			s.Layer = "national"
		}
		s.Status = "verified"
		st.byKey[s.Key] = s
	}
	st.standards = append(st.standards, l.National...)
	l.cur.Store(st)
	for _, s := range l.National {
		if s.Inherit != "" {
			if _, ok := st.byKey[s.Inherit]; !ok {
				return nil, fmt.Errorf("params: %s inherits unknown %s", s.Key, s.Inherit)
			}
		}
	}
	if err := l.loadEmbeddedPacks(dataFS, "packs"); err != nil {
		return nil, fmt.Errorf("params: %w", err)
	}
	for _, e := range embeddedPacks {
		if err := l.loadEmbeddedPacks(e.fs, e.dir); err != nil {
			return nil, fmt.Errorf("params: %w", err)
		}
	}
	return &l, nil
}

// MustLoad panics if the embedded library is broken (it is covered by tests).
func MustLoad() *Library {
	l, err := Load()
	if err != nil {
		panic(err)
	}
	return l
}

// Standard returns a standard by key.
func (l *Library) Standard(key string) (*Standard, bool) {
	return l.get(key)
}

// Keys lists the standard keys in file order.
func (l *Library) Keys() []string {
	all := l.Standards()
	out := make([]string, 0, len(all))
	for _, s := range all {
		out = append(out, s.Key)
	}
	return out
}

// DefaultStandard maps an enterprise industry to the standard that applies by default.
func DefaultStandard(industry string) string {
	switch industry {
	case "refining":
		return "GB31570"
	case "petrochemical":
		return "GB31571"
	case "resin":
		return "GB31572"
	default:
		return "GB37822"
	}
}

// MediumClass maps a seal point's material state to the leak-definition class (HJ 1230 6.3.1).
func MediumClass(medium string) string {
	switch medium {
	case "gas":
		return "gas"
	case "light_liquid":
		return "volatile_liquid"
	default:
		return "other_liquid"
	}
}

// Ref is a reference to where a value comes from.
type Ref struct {
	Standard string `json:"standard"`
	Code     string `json:"code"`
	Clause   string `json:"clause"`
	Note     string `json:"note,omitempty"`
}

func (r Ref) String() string {
	s := strings.TrimSpace(r.Code + " " + r.Clause)
	if r.Note != "" {
		s += "（" + r.Note + "）"
	}
	return s
}

// resolve follows inheritance for one aspect.
func (l *Library) resolve(key string, has func(*Standard) bool) (*Standard, error) {
	seen := map[string]bool{}
	for key != "" {
		if seen[key] {
			return nil, fmt.Errorf("params: inheritance loop at %s", key)
		}
		seen[key] = true
		s, ok := l.get(key)
		if !ok {
			return nil, fmt.Errorf("params: unknown standard %q", key)
		}
		if has(s) {
			return s, nil
		}
		key = s.Inherit
	}
	return nil, fmt.Errorf("params: not defined")
}

// LeakThreshold is the applicable leak definition concentration.
type LeakThreshold struct {
	Value      float64 `json:"value"`
	Comparator string  `json:"comparator"`
	Ref        Ref     `json:"ref"`
}

// IsLeak applies the comparator.
func (t LeakThreshold) IsLeak(sv float64) bool {
	if t.Comparator == "ge" {
		return sv >= t.Value
	}
	return sv > t.Value
}

// Leak returns the leak definition for a standard, region and material state. stdKey may be
// composite ("GB31571+DB37_xxx", see SplitKey): the strictest definition applies.
func (l *Library) Leak(stdKey string, keyRegion bool, medium string) (LeakThreshold, error) {
	return l.LeakFor(stdKey, keyRegion, medium, "")
}

// LeakFor is Leak for one point: some standards set leak definitions per component type, per
// material (OHAPs/HRVOCs content) or for special points; flags come from PointFlags.
func (l *Library) LeakFor(stdKey string, keyRegion bool, medium, component string, flags ...string) (LeakThreshold, error) {
	base, locals := SplitKey(stdKey)
	th, err := l.leakOne(base, keyRegion, medium, component, flags)
	if err != nil {
		return th, err
	}
	ls, err := l.layers(base, locals)
	if err != nil {
		return LeakThreshold{}, err
	}
	national := th
	for _, s := range ls {
		if skipped(s.Skip, base, flags) {
			continue
		}
		t, err := l.leakOne(s.Key, keyRegion, medium, component, flags)
		if err == nil && stricterLeak(t, th) {
			t.Ref.Note = joinNote(t.Ref.Note, fmt.Sprintf("就严执行，国家标准为 %s", strconv.FormatFloat(national.Value, 'f', -1, 64)))
			th = t
		}
	}
	return th, nil
}

func (l *Library) leakOne(stdKey string, keyRegion bool, medium, component string, flags []string) (LeakThreshold, error) {
	s, err := l.resolve(stdKey, func(s *Standard) bool { return s.Leak != nil })
	if err != nil {
		return LeakThreshold{}, fmt.Errorf("leak definition for %s: %w", stdKey, err)
	}
	cls := MediumClass(medium)
	for _, v := range s.Leak.Values {
		if v.MediumClass != cls || (len(v.Components) > 0 && !contains(v.Components, component)) || (v.When != "" && !contains(flags, v.When)) {
			continue
		}
		val := v.General
		if keyRegion && v.KeyRegion != nil {
			val = v.KeyRegion
		}
		if val == nil {
			return LeakThreshold{}, fmt.Errorf("%s 未规定%s的泄漏认定浓度（非重点地区）", s.Code, cls)
		}
		clause := s.Leak.Clause
		if v.Clause != "" {
			clause = v.Clause
		}
		return LeakThreshold{Value: *val, Comparator: s.Leak.Comparator, Ref: Ref{Standard: s.Key, Code: s.Code, Clause: clause}}, nil
	}
	return LeakThreshold{}, fmt.Errorf("%s 没有物料类别 %s", s.Code, cls)
}

// MaxFrequencyMonths is the longest detection interval of any loaded standard.
func (l *Library) MaxFrequencyMonths() int {
	m := 12
	for _, s := range l.Standards() {
		for _, f := range s.Frequency {
			if f.Months > m {
				m = f.Months
			}
		}
	}
	return m
}

// FrequencyRule is the applicable detection interval.
type FrequencyRule struct {
	Months     int  `json:"months"`
	Ref        Ref  `json:"ref"`
	Assumption bool `json:"assumption"`
}

// Frequency returns the detection interval for a component and medium. For a composite key
// the shortest interval applies; at equal intervals an explicit rule replaces an assumption.
func (l *Library) Frequency(stdKey, component, medium string) (FrequencyRule, error) {
	base, locals := SplitKey(stdKey)
	best, err := l.frequencyOne(base, component, medium)
	ls, lerr := l.layers(base, locals)
	if lerr != nil {
		return FrequencyRule{}, lerr
	}
	national, hasNational := best, err == nil
	for _, s := range ls {
		f, e := l.frequencyOne(s.Key, component, medium)
		if e != nil {
			continue
		}
		if err != nil || f.Months < best.Months || (f.Months == best.Months && best.Assumption && !f.Assumption) {
			if hasNational && f.Months < national.Months {
				f.Ref.Note = joinNote(f.Ref.Note, fmt.Sprintf("就严执行，国家标准为每 %d 个月", national.Months))
			}
			best, err = f, nil
		}
	}
	return best, err
}

// LongerInterval is the detection interval a point may go to after clean detection cycles.
type LongerInterval struct {
	Months int    `json:"months"`
	After  int    `json:"after"` // consecutive cycles without a leak it takes
	Ref    string `json:"ref"`
}

// Longer returns the longer detection interval of a component and medium, if the standards in
// force provide for one. Every standard of a composite key keeps its own interval, longer or
// not, and the shortest applies: a national standard cannot relax a local one. A local
// standard's provision counts only if the pack says for which media it is.
func (l *Library) Longer(stdKey, component, medium string) (LongerInterval, bool) {
	base, locals := SplitKey(stdKey)
	regular, err := l.Frequency(stdKey, component, medium)
	if err != nil {
		return LongerInterval{}, false
	}
	ls, err := l.layers(base, locals)
	if err != nil {
		return LongerInterval{}, false
	}
	keys := []string{base}
	for _, s := range ls {
		keys = append(keys, s.Key)
	}
	var out LongerInterval
	var refs []string
	for _, k := range keys {
		f, err := l.frequencyOne(k, component, medium)
		if err != nil {
			continue
		}
		months := f.Months
		s, _ := l.get(f.Ref.Standard)
		if x := s.Extension; x != nil && (contains(x.Media, medium) || (len(x.Media) == 0 && s.Layer == "national")) {
			months = int(float64(f.Months) * x.MaxFactor)
			refs = append(refs, strings.TrimSpace(s.Code+" "+x.Clause))
			out.After = max(out.After, x.AfterPeriods)
		}
		if out.Months == 0 || months < out.Months {
			out.Months = months
		}
	}
	out.Ref = strings.Join(refs, "；")
	return out, out.Months > regular.Months && out.After > 0
}

func (l *Library) frequencyOne(stdKey, component, medium string) (FrequencyRule, error) {
	s, err := l.resolve(stdKey, func(s *Standard) bool { return len(s.Frequency) > 0 })
	if err != nil {
		return FrequencyRule{}, fmt.Errorf("frequency for %s: %w", stdKey, err)
	}
	for _, f := range s.Frequency {
		if !contains(f.Components, component) {
			continue
		}
		if len(f.Media) > 0 && !contains(f.Media, medium) {
			continue
		}
		note := ""
		if f.Assumption {
			note = f.Text
		}
		return FrequencyRule{Months: f.Months, Assumption: f.Assumption, Ref: Ref{Standard: s.Key, Code: s.Code, Clause: f.Clause, Note: note}}, nil
	}
	return FrequencyRule{}, fmt.Errorf("%s 未规定 %s 的检测频次", s.Code, component)
}

// NotExempt reports that a standard in force does not provide for an exemption.
type NotExempt struct{ Code string }

func (e *NotExempt) Error() string { return e.Code + " 没有这种免检情形" }

// ExemptText lists the exemptions of a standard with their clauses; empty when it lists none.
func (l *Library) ExemptText(s *Standard) string {
	var parts []string
	if s.ExemptAs != nil {
		parts = append(parts, l.Codes([]string{s.ExemptAs.Standard})+" 规定的免检情形（"+s.ExemptAs.Clause+"）")
	}
	for _, x := range s.Exemptions {
		parts = append(parts, x.Text+"（"+x.Clause+"）")
	}
	if len(parts) == 0 {
		return ""
	}
	return strings.Join(parts, "；") + "。"
}

func findExemption(list []Exemption, reason, component, medium string) *Exemption {
	for i, x := range list {
		if x.Reason == reason && (len(x.Components) == 0 || contains(x.Components, component)) && (len(x.Media) == 0 || contains(x.Media, medium)) {
			return &list[i]
		}
	}
	return nil
}

// Exemption returns the clause under which a point with this reason needs no leak detection.
// The unit's national standard (or HJ 1230 5.3) has to provide for the case, and so does every
// local standard in force that lists its own exemptions: the strictest applies. A local
// standard without a list does not restrict it. The error is a *NotExempt when one does not.
func (l *Library) Exemption(stdKey, reason, component, medium string) (Ref, error) {
	base, locals := SplitKey(stdKey)
	s, err := l.resolve(base, func(s *Standard) bool { return len(s.Exemptions) > 0 || s.ExemptAs != nil })
	if err != nil {
		return Ref{}, fmt.Errorf("exemptions for %s: %w", base, err)
	}
	var ref Ref
	if x := findExemption(s.Exemptions, reason, component, medium); x != nil {
		ref = Ref{Standard: s.Key, Code: s.Code, Clause: x.Clause}
	} else if s.ExemptAs != nil {
		if o, ok := l.get(s.ExemptAs.Standard); ok {
			if x := findExemption(o.Exemptions, reason, component, medium); x != nil {
				ref = Ref{Standard: s.Key, Code: s.Code, Clause: s.ExemptAs.Clause, Note: o.Code + " " + x.Clause}
			}
		}
	}
	if ref.Code == "" {
		x := findExemption(l.HJExemptions, reason, component, medium)
		if x == nil {
			return Ref{}, &NotExempt{Code: s.Code}
		}
		code, _ := l.HJ1230["code"].(string)
		ref = Ref{Standard: "HJ1230", Code: code, Clause: x.Clause}
	}
	ls, err := l.layers(base, locals)
	if err != nil {
		return Ref{}, err
	}
	for _, a := range ls {
		t, err := l.resolve(a.Key, func(s *Standard) bool { return len(s.Exemptions) > 0 })
		if err != nil {
			continue // it says nothing about exemptions
		}
		x := findExemption(t.Exemptions, reason, component, medium)
		if x == nil {
			return Ref{}, &NotExempt{Code: t.Code}
		}
		ref.Note = joinNote(ref.Note, t.Code+" "+x.Clause)
	}
	return ref, nil
}

// RepairRule returns the repair deadlines. For a composite key the shortest first-attempt and
// completion deadlines apply (they may come from different standards); the delay provisions
// follow the standard that sets the completion deadline.
func (l *Library) RepairRule(stdKey string) (Repair, Ref, error) {
	base, locals := SplitKey(stdKey)
	r, ref, err := l.repairOne(base)
	if err != nil {
		return r, ref, err
	}
	ls, err := l.layers(base, locals)
	if err != nil {
		return Repair{}, Ref{}, err
	}
	firstRef, completeRef := ref, ref
	for _, s := range ls {
		lr, lref, e := l.repairOne(s.Key)
		if e != nil {
			continue
		}
		urgent := r.Urgent
		if lr.CompleteDays < r.CompleteDays {
			first := r.FirstDays
			r, completeRef = lr, lref
			r.FirstDays = first
		}
		if lr.FirstDays < r.FirstDays {
			r.FirstDays, firstRef = lr.FirstDays, lref
		}
		r.Urgent = stricterUrgent(urgent, lr.Urgent)
	}
	return r, mergeRefs(firstRef, completeRef, "首次维修", "完成修复"), nil
}

func (l *Library) repairOne(stdKey string) (Repair, Ref, error) {
	s, err := l.resolve(stdKey, func(s *Standard) bool { return s.Repair != nil })
	if err != nil {
		return Repair{}, Ref{}, fmt.Errorf("repair rule for %s: %w", stdKey, err)
	}
	r := *s.Repair
	if r.Urgent != nil {
		u := *r.Urgent
		u.Code = s.Code
		r.Urgent = &u
	}
	return r, Ref{Standard: s.Key, Code: s.Code, Clause: s.Repair.Clause}, nil
}

// InitialDays returns the deadline for the first detection of new components; for a
// composite key the shortest.
func (l *Library) InitialDays(stdKey string) (int, Ref, error) {
	base, locals := SplitKey(stdKey)
	ls, err := l.layers(base, locals)
	if err != nil {
		return 0, Ref{}, err
	}
	days, ref, found := 0, Ref{}, false
	for _, k := range append([]string{base}, keysOf(ls)...) {
		s, err := l.resolve(k, func(s *Standard) bool { return s.Initial != nil })
		if err != nil {
			continue
		}
		if !found || s.Initial.Days < days {
			days, ref, found = s.Initial.Days, Ref{Standard: s.Key, Code: s.Code, Clause: s.Initial.Clause}, true
		}
	}
	if !found {
		return 0, Ref{}, fmt.Errorf("params: %s 未规定首次检测时限", stdKey)
	}
	return days, ref, nil
}

// RecordYears returns the retention period: the longest of the standards, HJ 1230 and the
// draft amendment (5 years), since the strictest applies.
func (l *Library) RecordYears(stdKey string) int {
	years := 5
	base, locals := SplitKey(stdKey)
	ls, _ := l.layers(base, locals)
	for _, k := range append([]string{base}, keysOf(ls)...) {
		if s, err := l.resolve(k, func(s *Standard) bool { return s.RecordYears != nil }); err == nil {
			if int(s.RecordYears.Value) > years {
				years = int(s.RecordYears.Value)
			}
		}
	}
	return years
}

// stricterUrgent merges two severe-leak rules: the shorter time and the lower value apply.
func stricterUrgent(a, b *Urgent) *Urgent {
	if a == nil {
		return b
	}
	if b == nil {
		return a
	}
	u := *a
	if b.Hours < u.Hours || (b.Hours == u.Hours && b.SV < u.SV) {
		u = *b
	}
	u.SV = math.Min(a.SV, b.SV)
	u.Visual = a.Visual || b.Visual
	return &u
}

// FirstAttemptDue is the first-attempt deadline of a leak found at found with value sv: the
// day-based deadline, or the severe-leak deadline in hours when that is earlier. urgent reports
// whether the severe-leak rule set it.
func (r Repair) FirstAttemptDue(found time.Time, sv float64, visual bool, loc *time.Location) (due time.Time, urgent bool) {
	due = Deadline(found, r.FirstDays, loc)
	if u := r.Urgent; u != nil && (sv >= u.SV || (visual && u.Visual)) {
		if t := found.Add(time.Duration(u.Hours) * time.Hour); t.Before(due) {
			return t, true
		}
	}
	return due, false
}

func keysOf(ss []*Standard) []string {
	out := make([]string, len(ss))
	for i, s := range ss {
		out[i] = s.Key
	}
	return out
}

// Deadline computes "within N days from the day the leak was found". The day of discovery is
// not counted and the period ends at the end of the N-th following day (民法典第二百零一条);
// the result is the first instant after the deadline.
func Deadline(found time.Time, days int, loc *time.Location) time.Time {
	f := found.In(loc)
	day := time.Date(f.Year(), f.Month(), f.Day(), 0, 0, 0, 0, loc)
	return day.AddDate(0, 0, days+1)
}

// SVInput are the values from which the leak detection value is computed.
type SVInput struct {
	Reading        float64  // 仪器示值
	Background     float64  // 环境本底值
	ResponseFactor *float64 // RFm of the material for the instrument model
	Dilution       float64  // dilution ratio after flame-out (0 or 1: none)
}

// SVResult is the computed leak detection value with the steps applied.
type SVResult struct {
	SV        float64  `json:"sv"`
	Steps     []string `json:"steps"`
	Warnings  []string `json:"warnings,omitempty"`
	Inference bool     `json:"inference"`
}

// ComputeSV applies the calculation chain: net of background, dilution, response factor. The
// order is an inference from GB 37822 3.14, HJ 1230 3.15, 6.1.6 and 6.1.3.2 (no standard writes
// it as one formula), and is recorded as such.
func ComputeSV(in SVInput) SVResult {
	r := SVResult{Inference: true}
	net := in.Reading - in.Background
	if net < 0 {
		net = 0
	}
	r.Steps = append(r.Steps, fmt.Sprintf("净值 %.3f = 示值 %.3f − 本底 %.3f", net, in.Reading, in.Background))
	if in.Dilution > 1 {
		net *= in.Dilution
		r.Steps = append(r.Steps, fmt.Sprintf("稀释修正 ×%.2f（HJ 1230 式(4)）", in.Dilution))
	}
	if in.ResponseFactor != nil {
		rf := *in.ResponseFactor
		switch {
		case rf <= 3:
			r.Steps = append(r.Steps, fmt.Sprintf("RFm=%.3g≤3，不修正（HJ 1230 6.1.3.2）", rf))
		case rf <= 10:
			net *= rf
			r.Steps = append(r.Steps, fmt.Sprintf("RFm=%.3g，SVm = SV × RFm（HJ 1230 式(2)）", rf))
		default:
			r.Warnings = append(r.Warnings, fmt.Sprintf("RFm=%.3g＞10，应更换校准气体（HJ 1230 6.1.3.2 b)），本值未修正", rf))
		}
	}
	r.SV = math.Round(net*1000) / 1000
	return r
}

// DriftRetestBand returns the open interval of leak detection values that must be re-tested
// after a drift check with |Dr| > 10 % (HJ 1230 8.3.3). ok is false when no re-test is needed.
func DriftRetestBand(ldc, drPct float64) (lo, hi float64, ok bool) {
	if math.Abs(drPct) <= 10 {
		return 0, 0, false
	}
	dr := drPct / 100
	if dr < 0 {
		return ldc + dr*ldc, ldc, true
	}
	return ldc, ldc + dr*ldc, true
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

// Summary is a compact listing for the UI and the AI knowledge base.
func (l *Library) Summary() []map[string]any {
	var out []map[string]any
	keys := l.Keys()
	sort.Strings(keys)
	for _, k := range keys {
		s, _ := l.get(k)
		out = append(out, map[string]any{"key": s.Key, "code": s.Code, "title": s.Title, "inherit": s.Inherit, "url": s.URL,
			"layer": s.Layer, "region": s.Region, "pack": s.Pack, "status": s.Status, "applies_to": s.AppliesTo})
	}
	return out
}

// Describe returns a human-readable description of the rules of one standard (used by the
// knowledge base, on the packs page and in reports).
func (l *Library) Describe(stdKey string) string {
	s, ok := l.get(stdKey)
	if !ok {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "%s《%s》\n", s.Code, s.Title)
	if s.Layer != "national" {
		fmt.Fprintf(&b, "%s地方标准，与国家标准同时适用时就严执行。", s.Region)
		if len(s.AppliesTo) > 0 {
			fmt.Fprintf(&b, "只叠加于执行 %s 的装置。", l.Codes(s.AppliesTo))
		}
		if s.Status == "reference" && s.Inherit == "" {
			b.WriteString("没有收录判定数值，选用后不改变判定结果。")
		}
		b.WriteString("\n")
	}
	if s.Inherit != "" {
		fmt.Fprintf(&b, "按 %s 执行（%s）。\n", l.Codes([]string{s.Inherit}), s.InheritClause)
	}
	if t := s.PointThreshold; t != nil && t.Value > 0 {
		fmt.Fprintf(&b, "密封点数量门槛（%s）：%s 个。\n", t.Clause, strconv.FormatFloat(t.Value, 'f', -1, 64))
	}
	if lk, err := l.resolve(stdKey, func(s *Standard) bool { return s.Leak != nil }); err == nil {
		cmp := "超过"
		if lk.Leak.Comparator == "ge" {
			cmp = "大于等于"
		}
		fmt.Fprintf(&b, "泄漏认定（%s %s）：泄漏检测值%s下列浓度（μmol/mol）：", lk.Code, lk.Leak.Clause, cmp)
		var rows []string
		for _, v := range lk.Leak.Values {
			cls := Label(v.MediumClass)
			if len(v.Components) > 0 {
				cls += "（" + Labels(v.Components) + "）"
			}
			if v.When != "" {
				cls += "（" + Label(v.When) + "）"
			}
			var vals []string
			if v.General != nil {
				g := strconv.FormatFloat(*v.General, 'f', -1, 64)
				if v.KeyRegion != nil {
					g = "一般地区 " + g
				}
				vals = append(vals, g)
			}
			if v.KeyRegion != nil {
				vals = append(vals, "重点地区 "+strconv.FormatFloat(*v.KeyRegion, 'f', -1, 64))
			}
			rows = append(rows, cls+" "+strings.Join(vals, "／"))
		}
		b.WriteString(strings.Join(rows, "；") + "。")
		for _, k := range lk.Skip {
			b.WriteString(Label(k.Flag))
			if len(k.Bases) > 0 {
				fmt.Fprintf(&b, "（执行 %s 的装置）", l.Codes(k.Bases))
			}
			b.WriteString("不适用本条。")
		}
		b.WriteString("\n")
	}
	if fr, err := l.resolve(stdKey, func(s *Standard) bool { return len(s.Frequency) > 0 }); err == nil {
		for _, f := range fr.Frequency {
			c := Labels(f.Components)
			if len(f.Media) > 0 {
				c += "（" + Labels(f.Media) + "）"
			}
			fmt.Fprintf(&b, "检测频次（%s %s）：%s，每 %d 个月。\n", fr.Code, f.Clause, c, f.Months)
		}
		if x := fr.Extension; x != nil {
			fmt.Fprintf(&b, "检测周期延长（%s %s）：%s。\n", fr.Code, x.Clause, x.Text)
		}
	}
	if rp, ref, err := l.RepairRule(stdKey); err == nil {
		fmt.Fprintf(&b, "修复（%s）：发现泄漏后 %d 日内首次修复，%d 日内完成修复", ref, rp.FirstDays, rp.CompleteDays)
		if u := rp.Urgent; u != nil {
			fmt.Fprintf(&b, "；泄漏检测值 ≥%s 的 %d 小时内首次维修（%s %s）", strconv.FormatFloat(u.SV, 'f', -1, 64), u.Hours, u.Code, u.Clause)
		}
		if rp.DelayText != "" {
			b.WriteString("；延迟修复：" + rp.DelayText)
		}
		b.WriteString("。\n")
	}
	if fr, err := l.resolve(stdKey, func(s *Standard) bool { return len(s.Exemptions) > 0 || s.ExemptAs != nil }); err == nil {
		if t := l.ExemptText(fr); t != "" {
			b.WriteString("免予泄漏检测（" + fr.Code + "）：" + t + "\n")
		}
	}
	if fr, err := l.resolve(stdKey, func(s *Standard) bool { return s.RecordYears != nil }); err == nil {
		fmt.Fprintf(&b, "记录保存（%s %s）：至少 %s 年。\n", fr.Code, fr.RecordYears.Clause, strconv.FormatFloat(fr.RecordYears.Value, 'f', -1, 64))
	}
	if s.Note != "" {
		b.WriteString(s.Note + "。\n")
	}
	return b.String()
}
