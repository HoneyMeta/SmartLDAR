package docxtpl

import (
	"archive/zip"
	"bytes"
	"errors"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"
)

// MaxRows is the largest list a report may fill in (docs/design-templates.md 2).
const MaxRows = 5000

// Template is a checked template: the cleaned package and its placeholders.
type Template struct {
	pkg          *Package
	parts        []*storyInfo
	Placeholders []Placeholder `json:"placeholders"`
	Seal         bool          `json:"seal"`
}

type storyInfo struct {
	part *part
	info *partInfo
	an   *analysis
}

// Parse checks a .docx (3.2, 3.3) and its placeholders against the schema (nil: any key).
func Parse(data []byte, schema *Schema) (*Template, error) {
	pkg, err := Open(data)
	if err != nil {
		return nil, err
	}
	return pkg.template(schema)
}

func (p *Package) template(schema *Schema) (*Template, error) {
	c := &checker{}
	t := &Template{pkg: p}
	lists, seen := map[string]bool{}, map[string]bool{}
	seals := 0
	for _, pt := range p.stories() {
		info, err := scan(pt.data)
		if err != nil {
			c.add(pt.name, "xml", err.Error())
			continue
		}
		an := analyze(pt.name, info, schema, c, lists, &seals, &t.Placeholders, seen)
		if an.seal != nil {
			t.Seal = true
		}
		t.parts = append(t.parts, &storyInfo{part: pt, info: info, an: an})
	}
	if pt := p.main; len(c.problems) == 0 {
		info := t.parts[0].info
		if info.bodyEnd < 0 {
			c.add(pt.name, "no_main", "")
		}
	}
	if len(c.problems) > 0 {
		return nil, &Error{c.problems}
	}
	return t, nil
}

// Bytes is the cleaned template (what is stored after an upload).
func (t *Template) Bytes() ([]byte, error) { return t.pkg.bytes() }

// Data is what a report fills in: values by key and lists of items (each item a map of keys).
type Data struct {
	Values map[string]string
	Lists  map[string][]map[string]string
}

// Image is the picture {{%seal}} becomes: PNG bytes and size in pixels.
type Image struct {
	PNG           []byte
	Width, Height int
}

// Options of one fill.
type Options struct {
	Seal       *Image // nil: the seal paragraph is emptied
	Provenance string // appended as the last paragraph of the main document
}

type edit struct {
	start, end int
	data       []byte
}

func apply(src []byte, lo, hi int, edits []edit) ([]byte, error) {
	sort.SliceStable(edits, func(i, j int) bool { return edits[i].start < edits[j].start })
	var b bytes.Buffer
	b.Grow(hi - lo)
	pos := lo
	for _, e := range edits {
		if e.start < pos || e.end < e.start || e.end > hi {
			return nil, errors.New("docxtpl: overlapping edits")
		}
		b.Write(src[pos:e.start])
		b.Write(e.data)
		pos = e.end
	}
	b.Write(src[pos:hi])
	return b.Bytes(), nil
}

// escape makes text safe for element content: XML specials escaped, characters XML 1.0 does not
// allow dropped.
func escape(s string) string {
	s = strings.ToValidUTF8(s, "")
	var b strings.Builder
	for _, r := range s {
		switch {
		case r == '&':
			b.WriteString("&amp;")
		case r == '<':
			b.WriteString("&lt;")
		case r == '>':
			b.WriteString("&gt;")
		case r == '"':
			b.WriteString("&quot;")
		case r < 0x20 && r != '\t' && r != '\n' && r != '\r', r == 0xFFFE, r == 0xFFFF, r >= 0xD800 && r <= 0xDFFF:
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

func qname(prefix, local string) string {
	if prefix == "" {
		return local
	}
	return prefix + ":" + local
}

// textElem renders text as <w:t> elements of a run; line breaks and tabs become <w:br/> and <w:tab/>.
func textElem(prefix, s string) []byte {
	var b bytes.Buffer
	t, br, tab := qname(prefix, "t"), qname(prefix, "br"), qname(prefix, "tab")
	lines := strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n")
	for i, line := range lines {
		if i > 0 {
			b.WriteString("<" + br + "/>")
		}
		for j, seg := range strings.Split(line, "\t") {
			if j > 0 {
				b.WriteString("<" + tab + "/>")
			}
			b.WriteString("<" + t + ` xml:space="preserve">` + escape(seg) + "</" + t + ">")
		}
	}
	return b.Bytes()
}

// textEdits replaces the placeholders of a paragraph. The value goes into the text node where
// the placeholder starts; only the placeholder's own characters are removed from the following
// nodes, so run formatting and non-text elements stay (3.4).
func textEdits(p *para, ms []match, value func(match) string) []edit {
	if len(ms) == 0 {
		return nil
	}
	var edits []edit
	lo := 0
	for _, t := range p.texts {
		hi := lo + len(t.text)
		var b strings.Builder
		pos, changed := lo, false
		for _, m := range ms {
			if m.b <= lo || m.a >= hi {
				continue
			}
			if m.a > pos {
				b.WriteString(p.text[pos:m.a])
			}
			if m.a >= lo {
				b.WriteString(value(m))
			}
			if e := min(m.b, hi); e > pos {
				pos = e
			}
			changed = true
		}
		if changed {
			if pos < hi {
				b.WriteString(p.text[pos:hi])
			}
			edits = append(edits, edit{t.start, t.end, textElem(t.prefix, b.String())})
		}
		lo = hi
	}
	return edits
}

var idAttrRe = regexp.MustCompile(`\sid\s*=\s*("[^"]*"|'[^']*')`)

type filler struct {
	data   Data
	opt    Options
	nextID int
}

func (f *filler) id() int {
	f.nextID++
	return f.nextID
}

func (f *filler) global(m match) string {
	if m.op != "" {
		return ""
	}
	return f.data.Values[m.name]
}

// block renders the rows of a loop once per item, or one row with “无” for an empty list.
func (f *filler) block(info *partInfo, an *analysis, l *loop) ([]byte, error) {
	items := f.data.Lists[l.name]
	if len(items) == 0 {
		return f.emptyRow(info, an, l)
	}
	var out bytes.Buffer
	for i, it := range items {
		value := func(m match) string {
			if m.op != "" {
				return ""
			}
			if v, ok := it[m.name]; ok {
				return v
			}
			if m.name == "n" {
				return strconv.Itoa(i + 1)
			}
			return f.data.Values[m.name]
		}
		var edits []edit
		for _, p := range info.paras {
			if p.start >= l.start && p.end <= l.end {
				edits = append(edits, textEdits(p, an.matches[p], value)...)
			}
		}
		// Copied rows would repeat drawing ids and bookmarks: renumber the one, drop the other.
		for _, s := range info.docPr {
			if s.start >= l.start && s.end <= l.end {
				tag := info.src[s.start:s.end]
				if loc := idAttrRe.FindIndex(tag); loc != nil {
					nt := append(append(append([]byte{}, tag[:loc[0]]...), fmt.Sprintf(` id="%d"`, f.id())...), tag[loc[1]:]...)
					edits = append(edits, edit{s.start, s.end, nt})
				}
			}
		}
		for _, s := range info.bookmarks {
			if s.start >= l.start && s.end <= l.end {
				edits = append(edits, edit{s.start, s.end, nil})
			}
		}
		b, err := apply(info.src, l.start, l.end, edits)
		if err != nil {
			return nil, err
		}
		out.Write(b)
	}
	return out.Bytes(), nil
}

func (f *filler) emptyRow(info *partInfo, an *analysis, l *loop) ([]byte, error) {
	r := info.rows[l.first]
	var edits []edit
	first := true
	for _, p := range info.paras {
		if p.start < r.start || p.end > r.end {
			continue
		}
		for i, t := range p.texts {
			text := ""
			if first && i == 0 {
				text = "无"
			}
			edits = append(edits, edit{t.start, t.end, textElem(t.prefix, text)})
		}
		if first && len(p.texts) == 0 && p.close > p.open {
			run := "<" + qname(p.prefix, "r") + ">" + string(textElem(p.prefix, "无")) + "</" + qname(p.prefix, "r") + ">"
			edits = append(edits, edit{p.close, p.close, []byte(run)})
		}
		first = false
	}
	return apply(info.src, r.start, r.end, edits)
}

const emuPerCM = 360000

// sealRun is an inline picture 4 cm wide; the fragment declares its own namespaces.
func sealRun(prefix, relID string, id, w, h int) string {
	cx := 4 * emuPerCM
	cy := cx * h / w
	return fmt.Sprintf(`<%[1]s><%[2]s><wp:inline xmlns:wp="%[3]s" distT="0" distB="0" distL="0" distR="0"><wp:extent cx="%[4]d" cy="%[5]d"/><wp:docPr id="%[6]d" name="seal"/>`+
		`<wp:cNvGraphicFramePr><a:graphicFrameLocks xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" noChangeAspect="1"/></wp:cNvGraphicFramePr>`+
		`<a:graphic xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main"><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture">`+
		`<pic:pic xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:nvPicPr><pic:cNvPr id="0" name="seal.png"/><pic:cNvPicPr/></pic:nvPicPr>`+
		`<pic:blipFill><a:blip xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" r:embed="%[7]s"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill>`+
		`<pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="%[4]d" cy="%[5]d"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr></pic:pic>`+
		`</a:graphicData></a:graphic></wp:inline></%[2]s></%[1]s>`,
		qname(prefix, "r"), qname(prefix, "drawing"), nsWP, cx, cy, id, relID)
}

func provenancePara(prefix, text string) []byte {
	q := func(l string) string { return qname(prefix, l) }
	return []byte(`<` + q("p") + `><` + q("pPr") + `><` + q("spacing") + ` ` + q("before") + `="120" ` + q("after") + `="0"/></` + q("pPr") + `><` + q("r") + `><` + q("rPr") + `><` +
		q("color") + ` ` + q("val") + `="808080"/><` + q("sz") + ` ` + q("val") + `="16"/><` + q("szCs") + ` ` + q("val") + `="16"/></` + q("rPr") + `>` +
		string(textElem(prefix, text)) + `</` + q("r") + `></` + q("p") + `>`)
}

// Fill fills the template and returns the .docx, checked again against the whitelist (3.4).
// Values are inserted once and never scanned again.
func (t *Template) Fill(d Data, opt Options) ([]byte, error) {
	for name, items := range d.Lists {
		if len(items) > MaxRows {
			return nil, &Error{[]Problem{{Code: "too_many_rows", Detail: fmt.Sprintf("%s：%d", name, len(items))}}}
		}
	}
	if opt.Seal != nil && !t.Seal {
		return nil, &Error{[]Problem{{Code: "seal_missing"}}}
	}
	if opt.Seal != nil && (opt.Seal.Width <= 0 || opt.Seal.Height <= 0) {
		return nil, errors.New("docxtpl: seal size missing")
	}
	f := &filler{data: d, opt: opt}
	for _, s := range t.parts {
		f.nextID = max(f.nextID, s.info.maxDocPr)
	}
	out := &Package{parts: map[string]*part{}, rootRels: t.pkg.rootRels}
	for k, pt := range t.pkg.parts {
		out.parts[k] = pt
	}
	for _, s := range t.parts {
		info, an := s.info, s.an
		var edits []edit
		inLoop := func(p *para) bool {
			for _, l := range an.loops {
				if p.start >= l.start && p.end <= l.end {
					return true
				}
			}
			return false
		}
		for _, l := range an.loops {
			b, err := f.block(info, an, l)
			if err != nil {
				return nil, err
			}
			edits = append(edits, edit{l.start, l.end, b})
		}
		np := &part{name: s.part.name, ctype: s.part.ctype, kind: s.part.kind, rels: s.part.rels}
		for _, p := range info.paras {
			if inLoop(p) {
				continue
			}
			if p == an.seal {
				var b bytes.Buffer
				if p.pPr != nil {
					b.Write(info.src[p.pPr.start:p.pPr.end])
				}
				if opt.Seal != nil {
					relID := out.addSeal(np, opt.Seal.PNG)
					b.WriteString(sealRun(p.prefix, relID, f.id(), opt.Seal.Width, opt.Seal.Height))
				}
				edits = append(edits, edit{p.open, p.close, b.Bytes()})
				continue
			}
			edits = append(edits, textEdits(p, an.matches[p], f.global)...)
		}
		if s.part == t.pkg.main && opt.Provenance != "" {
			at := info.sectPr
			if at < 0 {
				at = info.bodyEnd
			}
			edits = append(edits, edit{at, at, provenancePara(info.wPrefix, opt.Provenance)})
		}
		b, err := apply(info.src, 0, len(info.src), edits)
		if err != nil {
			return nil, err
		}
		np.data = b
		out.parts[strings.ToLower(np.name)] = np
		if s.part == t.pkg.main {
			out.main = np
		}
	}
	b, err := out.bytes()
	if err != nil {
		return nil, err
	}
	if _, err := Open(b); err != nil {
		return nil, fmt.Errorf("docxtpl: filled document failed the check: %w", err)
	}
	return b, nil
}

// addSeal adds the seal picture next to a part and a relationship from the part to it.
func (p *Package) addSeal(pt *part, png []byte) (relID string) {
	dir := path.Dir(pt.name)
	var media string
	for i := 1; ; i++ {
		name := fmt.Sprintf("smartldar_seal%d.png", i)
		full := path.Join(dir, "media", name)
		if _, used := p.parts[strings.ToLower(full)]; !used {
			media = full
			break
		}
	}
	ids := map[string]bool{}
	for _, r := range pt.rels {
		ids[r.ID] = true
	}
	for i := 1; ; i++ {
		relID = fmt.Sprintf("rIdSeal%d", i)
		if !ids[relID] {
			break
		}
	}
	p.parts[strings.ToLower(media)] = &part{name: media, ctype: ctPNG, kind: "image", data: png}
	rels := append([]rel{}, pt.rels...)
	pt.rels = append(rels, rel{ID: relID, Type: relImage, Target: strings.TrimPrefix(media, dir+"/")})
	return relID
}

// fixedTime keeps the zip bytes the same for the same content.
var fixedTime = time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)

func attr(s string) string { return escape(s) }

func relsXML(rels []rel) []byte {
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">`)
	for _, r := range rels {
		fmt.Fprintf(&b, `<Relationship Id="%s" Type="%s" Target="%s"`, attr(r.ID), attr(r.Type), attr(r.Target))
		if strings.EqualFold(r.Mode, "External") {
			b.WriteString(` TargetMode="External"`)
		}
		b.WriteString("/>")
	}
	b.WriteString(`</Relationships>`)
	return b.Bytes()
}

func (p *Package) contentTypes() []byte {
	var b bytes.Buffer
	b.WriteString(`<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\n" + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">`)
	b.WriteString(`<Default Extension="rels" ContentType="` + ctRels + `"/><Default Extension="xml" ContentType="application/xml"/>`)
	for _, n := range p.partNames() {
		fmt.Fprintf(&b, `<Override PartName="/%s" ContentType="%s"/>`, attr(n), attr(p.parts[strings.ToLower(n)].ctype))
	}
	b.WriteString(`</Types>`)
	return b.Bytes()
}

// bytes writes the package: content types, root relationships, then each part followed by its
// relationships, with fixed timestamps.
func (p *Package) bytes() ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	add := func(name string, data []byte) error {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Deflate, Modified: fixedTime})
		if err != nil {
			return err
		}
		_, err = w.Write(data)
		return err
	}
	if err := add("[Content_Types].xml", p.contentTypes()); err != nil {
		return nil, err
	}
	if err := add("_rels/.rels", relsXML(p.rootRels)); err != nil {
		return nil, err
	}
	for _, n := range p.partNames() {
		pt := p.parts[strings.ToLower(n)]
		if err := add(n, pt.data); err != nil {
			return nil, err
		}
		if len(pt.rels) > 0 {
			if err := add(relsName(n), relsXML(pt.rels)); err != nil {
				return nil, err
			}
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
