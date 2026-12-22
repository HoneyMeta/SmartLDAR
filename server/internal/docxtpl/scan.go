package docxtpl

import (
	"bytes"
	"encoding/xml"
	"io"
	"regexp"
	"strconv"
	"strings"
)

const nsWP = "http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing"

type span struct{ start, end int }

// textNode is one <w:t>…</w:t> element and its decoded text.
type textNode struct {
	start, end int
	prefix     string
	text       string
}

// para is one paragraph. Its texts are only its own (a text box nested in it has its own para).
type para struct {
	start, end  int // the whole element
	open, close int // end of the start tag, start of the end tag
	prefix      string
	pPr         *span
	texts       []*textNode
	row         int // innermost enclosing table row, -1
	textbox     bool
	children    int // paragraphs nested in it (text boxes)
	text        string
}

type row struct {
	start, end int
	table      int
	textbox    bool
}

// partInfo records the byte positions of one story part (3.4 step 1).
type partInfo struct {
	src       []byte
	paras     []*para // in document order
	rows      []*row  // in document order
	docPr     []span  // start tags of wp:docPr
	bookmarks []span
	maxDocPr  int
	wPrefix   string
	sectPr    int // body-level sectPr, -1
	bodyEnd   int // start of </w:body>, -1
}

// scan tokenizes without expanding namespaces (RawToken), so every position refers to the
// original bytes; prefixes are resolved with a scope stack of the declarations.
func scan(src []byte) (*partInfo, error) {
	info := &partInfo{src: src, sectPr: -1, bodyEnd: -1, wPrefix: "w"}
	d := xml.NewDecoder(bytes.NewReader(src))
	type open struct {
		prefix, local, uri string
		start              int
		ns                 map[string]string
		para               *para
		row                *row
		text               *textNode
		pPr                *span
	}
	var stack []*open
	var paras []*para
	var rows []int
	var tables []int
	ntables, textbox := 0, 0
	sawW := false
	lookup := func(prefix string) string {
		for i := len(stack) - 1; i >= 0; i-- {
			if u, ok := stack[i].ns[prefix]; ok {
				return u
			}
		}
		return ""
	}
	for {
		start := int(d.InputOffset())
		tok, err := d.RawToken()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		end := int(d.InputOffset())
		switch t := tok.(type) {
		case xml.StartElement:
			o := &open{prefix: t.Name.Space, local: t.Name.Local, start: start}
			for _, a := range t.Attr {
				if a.Name.Space == "xmlns" || (a.Name.Space == "" && a.Name.Local == "xmlns") {
					if o.ns == nil {
						o.ns = map[string]string{}
					}
					key := a.Name.Local
					if a.Name.Space == "" {
						key = ""
					}
					o.ns[key] = a.Value
				}
			}
			var parent *open
			if len(stack) > 0 {
				parent = stack[len(stack)-1]
			}
			stack = append(stack, o)
			o.uri = lookup(o.prefix)
			switch o.uri {
			case nsW:
				if !sawW {
					sawW, info.wPrefix = true, o.prefix
				}
				switch o.local {
				case "p":
					p := &para{start: start, open: end, prefix: o.prefix, row: -1, textbox: textbox > 0}
					if len(rows) > 0 {
						p.row = rows[len(rows)-1]
					}
					if len(paras) > 0 {
						paras[len(paras)-1].children++
					}
					paras = append(paras, p)
					info.paras = append(info.paras, p)
					o.para = p
				case "tr":
					table := -1
					if len(tables) > 0 {
						table = tables[len(tables)-1]
					}
					r := &row{start: start, table: table, textbox: textbox > 0}
					info.rows = append(info.rows, r)
					rows = append(rows, len(info.rows)-1)
					o.row = r
				case "tbl":
					ntables++
					tables = append(tables, ntables)
				case "t":
					if len(paras) > 0 {
						o.text = &textNode{start: start, prefix: o.prefix}
					}
				case "txbxContent":
					textbox++
				case "pPr":
					if parent != nil && parent.para != nil {
						o.pPr = &span{start: start}
						parent.para.pPr = o.pPr
					}
				case "sectPr":
					if parent != nil && parent.uri == nsW && parent.local == "body" {
						info.sectPr = start
					}
				}
			case nsWP:
				if o.local == "docPr" {
					info.docPr = append(info.docPr, span{start, end})
					for _, a := range t.Attr {
						if a.Name.Space == "" && a.Name.Local == "id" {
							if n, err := strconv.Atoi(a.Value); err == nil && n > info.maxDocPr {
								info.maxDocPr = n
							}
						}
					}
				}
			}
		case xml.EndElement:
			if len(stack) == 0 {
				continue
			}
			o := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			switch {
			case o.para != nil:
				o.para.close, o.para.end = start, end
				paras = paras[:len(paras)-1]
			case o.row != nil:
				o.row.end = end
				rows = rows[:len(rows)-1]
			case o.text != nil:
				o.text.end = end
				p := paras[len(paras)-1]
				p.texts = append(p.texts, o.text)
			case o.pPr != nil:
				o.pPr.end = end
			case o.uri == nsW && o.local == "tbl":
				tables = tables[:len(tables)-1]
			case o.uri == nsW && o.local == "txbxContent":
				textbox--
			case o.uri == nsW && o.local == "body":
				info.bodyEnd = start
			case o.uri == nsW && (o.local == "bookmarkStart" || o.local == "bookmarkEnd"):
				info.bookmarks = append(info.bookmarks, span{o.start, end})
			}
		case xml.CharData:
			if len(stack) > 0 && stack[len(stack)-1].text != nil {
				stack[len(stack)-1].text.text += string(t)
			}
		}
	}
	for _, p := range info.paras {
		var b strings.Builder
		for _, t := range p.texts {
			b.WriteString(t.text)
		}
		p.text = b.String()
	}
	return info, nil
}

// Placeholders: {{key}}, {{#list}}, {{/list}}, {{%seal}}.
var (
	placeholderRe = regexp.MustCompile(`\{\{\s*([#/%]?)\s*([^{}\s]*)\s*\}\}`)
	keyRe         = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*(\.[A-Za-z][A-Za-z0-9_]*)*$`)
)

type match struct {
	a, b int // byte range in para.text
	op   string
	name string
}

type loop struct {
	name        string
	first, last int // row indices
	start, end  int // the rows' bytes
}

type analysis struct {
	matches map[*para][]match
	loops   []*loop
	seal    *para
}

// Schema lists the keys of a report kind: values, and lists with their item keys. Item scopes
// also see the values and the automatic row number "n".
type Schema struct {
	Values map[string]bool
	Lists  map[string]map[string]bool
}

// Placeholder is one distinct placeholder of a template.
type Placeholder struct {
	Key  string `json:"key"`
	List string `json:"list,omitempty"`
	Kind string `json:"kind"` // value, list, item, seal
}

func snippet(s string) string {
	r := []rune(s)
	if len(r) > 30 {
		return string(r[:30]) + "…"
	}
	return s
}

// analyze finds placeholders and loops in one part and checks them against the schema (nil
// schema: any key). lists counts loops over all parts; seals counts {{%seal}}.
func analyze(name string, info *partInfo, schema *Schema, c *checker, lists map[string]bool, seals *int, out *[]Placeholder, seen map[string]bool) *analysis {
	an := &analysis{matches: map[*para][]match{}}
	addPH := func(ph Placeholder) {
		k := ph.Kind + "|" + ph.List + "|" + ph.Key
		if !seen[k] {
			seen[k] = true
			*out = append(*out, ph)
		}
	}
	for _, p := range info.paras {
		if !strings.Contains(p.text, "{{") && !strings.Contains(p.text, "}}") {
			continue
		}
		idx := placeholderRe.FindAllStringSubmatchIndex(p.text, -1)
		rest := p.text
		var ms []match
		for i := len(idx) - 1; i >= 0; i-- {
			m := idx[i]
			rest = rest[:m[0]] + rest[m[1]:]
		}
		for _, m := range idx {
			mt := match{a: m[0], b: m[1], op: p.text[m[2]:m[3]], name: p.text[m[4]:m[5]]}
			if !keyRe.MatchString(mt.name) {
				c.add(name, "placeholder_syntax", snippet(p.text[m[0]:m[1]]))
				continue
			}
			ms = append(ms, mt)
		}
		if strings.Contains(rest, "{{") || strings.Contains(rest, "}}") {
			c.add(name, "placeholder_syntax", snippet(strings.TrimSpace(p.text)))
		}
		if len(ms) > 0 {
			an.matches[p] = ms
		}
	}

	// Pass 1: loops.
	var cur *loop
	for _, p := range info.paras {
		for _, m := range an.matches[p] {
			switch m.op {
			case "#":
				switch {
				case cur != nil:
					c.add(name, "loop_nested", m.name)
					continue
				case p.textbox:
					c.add(name, "loop_in_textbox", m.name)
					continue
				case p.row < 0:
					c.add(name, "loop_outside_table", m.name)
					continue
				}
				if schema != nil && schema.Lists[m.name] == nil {
					c.add(name, "unknown_list", m.name)
				}
				if lists[m.name] {
					c.add(name, "loop_twice", m.name)
				}
				lists[m.name] = true
				cur = &loop{name: m.name, first: p.row}
				addPH(Placeholder{Key: m.name, Kind: "list"})
			case "/":
				if cur == nil || cur.name != m.name || p.row < 0 || info.rows[p.row].table != info.rows[cur.first].table || p.row < cur.first {
					c.add(name, "loop_mismatch", m.name)
					cur = nil
					continue
				}
				cur.last = p.row
				cur.start, cur.end = info.rows[cur.first].start, info.rows[cur.last].end
				an.loops = append(an.loops, cur)
				cur = nil
			}
		}
	}
	if cur != nil {
		c.add(name, "loop_unclosed", cur.name)
	}

	// Pass 2: keys and the seal.
	loopOf := func(p *para) *loop {
		for _, l := range an.loops {
			if p.start >= l.start && p.end <= l.end {
				return l
			}
		}
		return nil
	}
	for _, p := range info.paras {
		l := loopOf(p)
		for _, m := range an.matches[p] {
			switch m.op {
			case "":
				if l != nil {
					item := schema == nil || m.name == "n" || schema.Lists[l.name][m.name]
					if item {
						addPH(Placeholder{Key: m.name, List: l.name, Kind: "item"})
						continue
					}
				}
				if schema != nil && !schema.Values[m.name] {
					c.add(name, "unknown_key", m.name)
					continue
				}
				addPH(Placeholder{Key: m.name, Kind: "value"})
			case "%":
				if m.name != "seal" {
					c.add(name, "placeholder_syntax", "{{%"+m.name+"}}")
					continue
				}
				*seals++
				switch {
				case *seals > 1:
					c.add(name, "seal_twice", "")
				case l != nil:
					c.add(name, "seal_in_loop", "")
				case len(an.matches[p]) != 1 || strings.TrimSpace(p.text[:m.a]+p.text[m.b:]) != "" || p.children > 0:
					c.add(name, "seal_not_alone", "")
				default:
					an.seal = p
					addPH(Placeholder{Key: "seal", Kind: "seal"})
				}
			}
		}
	}
	return an
}
