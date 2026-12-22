// Package docxtpl checks, cleans and fills Word (.docx) report templates.
//
// A template is uploaded by a user or shipped in a template pack. It is later opened by
// LibreOffice on the server and by Word at the customer, so it is checked against a whitelist
// (docs/design-templates.md 3.2, 3.3): only a .docx with known parts, relationships and page
// number fields passes; harmless metadata parts are dropped, anything else is refused with the
// list of problems. Filling splices the original bytes (fill.go) and checks the result again.
package docxtpl

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // registers the JPEG decoder
	_ "image/png"  // registers the PNG decoder
	"io"
	"net/url"
	"path"
	"sort"
	"strings"
	"unicode/utf8"
)

// Limits of a template package (3.2).
const (
	MaxFileSize  = 10 << 20
	MaxUnpacked  = 50 << 20
	MaxEntries   = 300
	MaxImageSide = 4000
)

// Problem is one reason a template is refused. Code is stable (the web page translates it);
// Part names the package part, Detail what was found.
type Problem struct {
	Part   string `json:"part,omitempty"`
	Code   string `json:"code"`
	Detail string `json:"detail,omitempty"`
}

func (p Problem) String() string {
	s := p.Code
	if m := messages[p.Code]; m != "" {
		s = m
	}
	if p.Part != "" {
		s = p.Part + "：" + s
	}
	if p.Detail != "" {
		s += "（" + p.Detail + "）"
	}
	return s
}

// Error lists every problem found.
type Error struct{ Problems []Problem }

func (e *Error) Error() string {
	parts := make([]string, 0, len(e.Problems))
	for i, p := range e.Problems {
		if i == 10 {
			parts = append(parts, fmt.Sprintf("等 %d 个问题", len(e.Problems)))
			break
		}
		parts = append(parts, p.String())
	}
	return "模板未通过校验：" + strings.Join(parts, "；")
}

// AsProblems returns the problems of a template error, or nil.
func AsProblems(err error) []Problem {
	var e *Error
	if errors.As(err, &e) {
		return e.Problems
	}
	return nil
}

// Message is the Chinese text of a problem code ("" for an unknown code).
func Message(code string) string { return messages[code] }

var messages = map[string]string{
	"too_large":          "文件超过 10 MB",
	"bad_zip":            "不是有效的 .docx 压缩包",
	"too_many_entries":   "压缩包条目超过 300 个",
	"entry_name":         "条目路径不合法",
	"duplicate_entry":    "条目重名（含只差大小写）",
	"encrypted":          "条目已加密",
	"compression":        "不支持的压缩方法",
	"zip_bomb":           "解压后超过 50 MB",
	"corrupt":            "条目内容损坏",
	"not_utf8":           "部件不是 UTF-8 编码",
	"xml":                "XML 格式错误",
	"doctype":            "含 DOCTYPE 声明",
	"proc_inst":          "含处理指令",
	"strict":             "Strict OOXML 格式不支持，请在 Word 中另存为“Word 文档(*.docx)”",
	"no_content_types":   "缺少 [Content_Types].xml",
	"no_main":            "找不到主文档",
	"main_type":          "不是 Word 文档（.docx）：启用宏的文档、模板文件等不接受",
	"part_type":          "不允许的部件类型",
	"rels_not_allowed":   "这个部件不允许带关系",
	"rel_type":           "不允许的关系类型",
	"external_link":      "不允许的外部链接",
	"rel_target":         "关系指向的部件不存在或路径不合法",
	"rel_id":             "关系编号重复",
	"image":              "图片无法解码（只接受 PNG、JPEG）",
	"image_size":         "图片超过 4000×4000 像素",
	"revision":           "含修订标记，请先接受或拒绝全部修订",
	"comment":            "含批注，请先删除批注",
	"alt_chunk":          "含嵌入的外部内容（altChunk）",
	"embedded_object":    "含嵌入对象或控件（OLE、ActiveX）",
	"form_field":         "含窗体域",
	"field":              "含不允许的域（只允许页码 PAGE、NUMPAGES、SECTIONPAGES），可选中后按 Ctrl+Shift+F9 转为文字",
	"settings_link":      "附加了外部模板或邮件合并数据源",
	"frameset":           "含框架集",
	"placeholder_syntax": "占位符写法不对，应为 {{键}}、{{#列表}}、{{/列表}} 或 {{%seal}}",
	"unknown_key":        "占位符不在这种报告的数据字典里",
	"unknown_list":       "列表不在这种报告的数据字典里",
	"loop_outside_table": "列表循环只能写在表格行里",
	"loop_in_textbox":    "文本框里不支持列表循环",
	"loop_nested":        "列表循环不能嵌套",
	"loop_unclosed":      "列表循环没有结束标记",
	"loop_mismatch":      "列表循环的结束标记不匹配，或不在同一个表格里",
	"loop_twice":         "同一个列表只能循环一次",
	"seal_not_alone":     "{{%seal}} 必须独占一个段落",
	"seal_in_loop":       "{{%seal}} 不能放在列表循环里",
	"seal_twice":         "{{%seal}} 只能出现一次",
	"seal_missing":       "选择了加盖资质章，但模板里没有 {{%seal}}",
	"too_many_rows":      "列表超过 5000 行，请缩小期间",
}

// Content types.
const (
	ctMain       = "application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"
	ctHeader     = "application/vnd.openxmlformats-officedocument.wordprocessingml.header+xml"
	ctFooter     = "application/vnd.openxmlformats-officedocument.wordprocessingml.footer+xml"
	ctFootnotes  = "application/vnd.openxmlformats-officedocument.wordprocessingml.footnotes+xml"
	ctEndnotes   = "application/vnd.openxmlformats-officedocument.wordprocessingml.endnotes+xml"
	ctStyles     = "application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"
	ctNumbering  = "application/vnd.openxmlformats-officedocument.wordprocessingml.numbering+xml"
	ctSettings   = "application/vnd.openxmlformats-officedocument.wordprocessingml.settings+xml"
	ctWebSet     = "application/vnd.openxmlformats-officedocument.wordprocessingml.webSettings+xml"
	ctFontTable  = "application/vnd.openxmlformats-officedocument.wordprocessingml.fontTable+xml"
	ctTheme      = "application/vnd.openxmlformats-officedocument.theme+xml"
	ctCore       = "application/vnd.openxmlformats-package.core-properties+xml"
	ctApp        = "application/vnd.openxmlformats-officedocument.extended-properties+xml"
	ctRels       = "application/vnd.openxmlformats-package.relationships+xml"
	ctPNG        = "image/png"
	ctJPEG       = "image/jpeg"
	strictPrefix = "http://purl.oclc.org/ooxml/"
)

// Part kinds by content type. Story parts (main, header, footer, footnotes, endnotes) hold
// text and may carry placeholders and relationships.
var kinds = map[string]string{
	ctMain: "main", ctHeader: "header", ctFooter: "footer", ctFootnotes: "footnotes", ctEndnotes: "endnotes",
	ctStyles: "styles", ctNumbering: "numbering", ctSettings: "settings", ctWebSet: "webSettings", ctFontTable: "fontTable",
	ctTheme: "theme", ctCore: "core", ctApp: "app", ctPNG: "image", ctJPEG: "image",
}

// canonical maps a lower-case content type to its spelling above (types compare case-insensitively).
var canonical = func() map[string]string {
	m := map[string]string{}
	for ct := range kinds {
		m[strings.ToLower(ct)] = ct
	}
	return m
}()

func story(kind string) bool {
	switch kind {
	case "main", "header", "footer", "footnotes", "endnotes":
		return true
	}
	return false
}

// Relationship types.
const (
	relNS     = "http://schemas.openxmlformats.org/officeDocument/2006/relationships/"
	pkgRelNS  = "http://schemas.openxmlformats.org/package/2006/relationships/"
	relOffice = relNS + "officeDocument"
	relImage  = relNS + "image"
	relLink   = relNS + "hyperlink"
	relHeader = relNS + "header"
	relFooter = relNS + "footer"
)

// keepRels maps an allowed relationship type to the kind of part it must point at ("" for a
// hyperlink). Allowed sources: the package root and the story parts (3.3).
var keepRels = map[string]string{
	relOffice:                             "main",
	pkgRelNS + "metadata/core-properties": "core",
	relNS + "extended-properties":         "app",
	relNS + "styles":                      "styles",
	relNS + "numbering":                   "numbering",
	relNS + "settings":                    "settings",
	relNS + "webSettings":                 "webSettings",
	relNS + "fontTable":                   "fontTable",
	relNS + "theme":                       "theme",
	relHeader:                             "header",
	relFooter:                             "footer",
	relNS + "footnotes":                   "footnotes",
	relNS + "endnotes":                    "endnotes",
	relImage:                              "image",
	relLink:                               "",
}

// dropRels are metadata relationships Word and WPS add on their own. They are removed with the
// parts they point at; nothing in the document text refers to them.
var dropRels = map[string]bool{
	relNS + "custom-properties":     true,
	pkgRelNS + "metadata/thumbnail": true,
	relNS + "customXml":             true,
	relNS + "glossaryDocument":      true,
	relNS + "comments":              true, // references in the text are refused
	"http://schemas.microsoft.com/office/2011/relationships/commentsExtended":        true,
	"http://schemas.microsoft.com/office/2016/09/relationships/commentsIds":          true,
	"http://schemas.microsoft.com/office/2018/08/relationships/commentsExtensible":   true,
	"http://schemas.microsoft.com/office/2011/relationships/people":                  true,
	"http://schemas.microsoft.com/office/2007/relationships/stylesWithEffects":       true,
	"http://schemas.microsoft.com/office/2020/02/relationships/classificationlabels": true,
}

type rel struct {
	ID     string `xml:"Id,attr"`
	Type   string `xml:"Type,attr"`
	Target string `xml:"Target,attr"`
	Mode   string `xml:"TargetMode,attr"`
}

type part struct {
	name  string // zip entry name, no leading slash
	ctype string
	kind  string
	data  []byte
	rels  []rel // kept outgoing relationships (story parts only)
}

// Package is a checked .docx: only whitelisted parts and relationships remain.
type Package struct {
	parts    map[string]*part // by lower-case name
	rootRels []rel
	main     *part
}

type checker struct {
	problems []Problem
}

func (c *checker) add(part, code, detail string) {
	for _, p := range c.problems {
		if p.Part == part && p.Code == code && p.Detail == detail {
			return
		}
	}
	c.problems = append(c.problems, Problem{Part: part, Code: code, Detail: detail})
}

// Open checks a .docx and returns the cleaned package. A refused file returns *Error.
func Open(data []byte) (*Package, error) {
	c := &checker{}
	files := c.unzip(data)
	if len(c.problems) > 0 {
		return nil, &Error{c.problems}
	}
	p := c.build(files)
	if len(c.problems) > 0 {
		return nil, &Error{c.problems}
	}
	return p, nil
}

func validName(name string) bool {
	if name == "" || strings.ContainsAny(name, "\\:\x00") || strings.HasPrefix(name, "/") {
		return false
	}
	for _, seg := range strings.Split(strings.TrimSuffix(name, "/"), "/") {
		if seg == "" || seg == "." || seg == ".." {
			return false
		}
	}
	return utf8.ValidString(name)
}

// unzip reads every entry, counting the bytes actually read (3.2).
func (c *checker) unzip(data []byte) map[string][]byte {
	if len(data) > MaxFileSize {
		c.add("", "too_large", "")
		return nil
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil && !errors.Is(err, zip.ErrInsecurePath) { // insecure names are reported per entry below
		c.add("", "bad_zip", "")
		return nil
	}
	if len(zr.File) > MaxEntries {
		c.add("", "too_many_entries", fmt.Sprint(len(zr.File)))
		return nil
	}
	files := map[string][]byte{}
	seen := map[string]bool{}
	var total int64
	for _, f := range zr.File {
		name := f.Name
		if !validName(name) {
			c.add(name, "entry_name", "")
			continue
		}
		if seen[strings.ToLower(name)] {
			c.add(name, "duplicate_entry", "")
			continue
		}
		seen[strings.ToLower(name)] = true
		if strings.HasSuffix(name, "/") {
			continue // directory entry
		}
		if f.Flags&0x1 != 0 {
			c.add(name, "encrypted", "")
			continue
		}
		if f.Method != zip.Store && f.Method != zip.Deflate {
			c.add(name, "compression", fmt.Sprint(f.Method))
			continue
		}
		rc, err := f.Open()
		if err != nil {
			c.add(name, "corrupt", "")
			continue
		}
		b, err := io.ReadAll(io.LimitReader(rc, MaxUnpacked-total+1))
		rc.Close()
		total += int64(len(b))
		if total > MaxUnpacked {
			c.add("", "zip_bomb", "")
			return nil
		}
		if err != nil {
			c.add(name, "corrupt", "")
			continue
		}
		files[name] = b
	}
	return files
}

type ctTypes struct {
	Defaults []struct {
		Ext string `xml:"Extension,attr"`
		CT  string `xml:"ContentType,attr"`
	} `xml:"Default"`
	Overrides []struct {
		Part string `xml:"PartName,attr"`
		CT   string `xml:"ContentType,attr"`
	} `xml:"Override"`
}

type relsDoc struct {
	Rels []rel `xml:"Relationship"`
}

// relsName is the relationship part of a part ("" = the package root).
func relsName(src string) string {
	if src == "" {
		return "_rels/.rels"
	}
	dir, file := path.Split(src)
	return dir + "_rels/" + file + ".rels"
}

// resolve turns a relationship target into a part name, or "" if it leaves the package.
func resolve(src, target string) string {
	t, err := url.PathUnescape(target)
	if err != nil || t == "" || strings.ContainsAny(t, "\\\x00") || strings.Contains(t, "://") {
		return ""
	}
	if i := strings.IndexByte(t, '#'); i >= 0 {
		t = t[:i]
	}
	var full string
	if strings.HasPrefix(t, "/") {
		full = path.Clean(t)
	} else {
		full = path.Clean("/" + path.Join(path.Dir(src), t))
	}
	full = strings.TrimPrefix(full, "/")
	if full == "" || full == "." || strings.HasPrefix(full, "..") || !validName(full) {
		return ""
	}
	return full
}

func (c *checker) build(files map[string][]byte) *Package {
	byLower := map[string]string{}
	for n := range files {
		byLower[strings.ToLower(n)] = n
	}
	get := func(name string) ([]byte, string, bool) {
		n, ok := byLower[strings.ToLower(name)]
		if !ok {
			return nil, "", false
		}
		return files[n], n, true
	}

	// Content types.
	ctData, _, ok := get("[Content_Types].xml")
	if !ok {
		c.add("", "no_content_types", "")
		return nil
	}
	if !c.checkXML("[Content_Types].xml", ctData, "", nil) {
		return nil
	}
	var ct ctTypes
	if err := xml.Unmarshal(ctData, &ct); err != nil {
		c.add("[Content_Types].xml", "xml", err.Error())
		return nil
	}
	defaults := map[string]string{}
	for _, d := range ct.Defaults {
		defaults[strings.ToLower(d.Ext)] = strings.ToLower(strings.TrimSpace(d.CT))
	}
	overrides := map[string]string{}
	for _, o := range ct.Overrides {
		overrides[strings.ToLower(strings.TrimPrefix(o.Part, "/"))] = strings.ToLower(strings.TrimSpace(o.CT))
	}
	ctypeOf := func(name string) string {
		if t, ok := overrides[strings.ToLower(name)]; ok {
			return t
		}
		return defaults[strings.ToLower(strings.TrimPrefix(path.Ext(name), "."))]
	}

	readRels := func(src string) ([]rel, bool) {
		rn := relsName(src)
		data, actual, ok := get(rn)
		if !ok {
			return nil, true
		}
		if !c.checkXML(actual, data, "", nil) {
			return nil, false
		}
		var rd relsDoc
		if err := xml.Unmarshal(data, &rd); err != nil {
			c.add(actual, "xml", err.Error())
			return nil, false
		}
		return rd.Rels, true
	}

	p := &Package{parts: map[string]*part{}}
	rootRels, _ := readRels("")
	// Walk the relationships from the package root; unreached parts are dropped.
	type item struct {
		src  string
		kind string
	}
	queue := []item{{"", "root"}}
	for len(queue) > 0 {
		it := queue[0]
		queue = queue[1:]
		var rels []rel
		if it.src == "" {
			rels = rootRels
		} else {
			if _, _, has := get(relsName(it.src)); has && !story(it.kind) {
				c.add(it.src, "rels_not_allowed", "")
				continue
			}
			var ok bool
			if rels, ok = readRels(it.src); !ok {
				continue
			}
		}
		ids := map[string]bool{}
		var kept []rel
		for _, r := range rels {
			if dropRels[r.Type] {
				continue
			}
			if strings.HasPrefix(r.Type, strictPrefix) {
				c.add(it.src, "strict", "")
				continue
			}
			want, allowed := keepRels[r.Type]
			if !allowed || (it.src == "" && r.Type != relOffice && want != "core" && want != "app") ||
				(it.src != "" && (want == "main" || want == "core" || want == "app")) ||
				(it.kind != "main" && it.kind != "root" && r.Type != relImage && r.Type != relLink) {
				c.add(it.src, "rel_type", r.Type)
				continue
			}
			if ids[r.ID] || r.ID == "" {
				c.add(it.src, "rel_id", r.ID)
				continue
			}
			ids[r.ID] = true
			if r.Type == relLink {
				u, err := url.Parse(strings.TrimSpace(r.Target))
				if !strings.EqualFold(r.Mode, "External") || err != nil || !(u.Scheme == "http" || u.Scheme == "https" || u.Scheme == "mailto") {
					c.add(it.src, "external_link", r.Target)
					continue
				}
				kept = append(kept, r)
				continue
			}
			if strings.EqualFold(r.Mode, "External") {
				c.add(it.src, "external_link", r.Target)
				continue
			}
			target := resolve(it.src, r.Target)
			data, actual, ok := get(target)
			if target == "" || !ok {
				c.add(it.src, "rel_target", r.Target)
				continue
			}
			ctype := ctypeOf(actual)
			if c, ok := canonical[ctype]; ok {
				ctype = c
			}
			kind := kinds[ctype]
			if kind == "" || kind != want {
				if r.Type == relOffice {
					c.add(actual, "main_type", ctype)
				} else {
					c.add(actual, "part_type", ctype)
				}
				continue
			}
			kept = append(kept, r)
			if _, done := p.parts[strings.ToLower(actual)]; done {
				continue
			}
			pt := &part{name: actual, ctype: ctype, kind: kind, data: data}
			p.parts[strings.ToLower(actual)] = pt
			if kind == "image" {
				c.checkImage(actual, data, ctype)
				continue
			}
			if !c.checkXML(actual, data, kind, nil) {
				continue
			}
			if kind == "main" {
				if p.main != nil {
					c.add(actual, "no_main", "")
				}
				p.main = pt
			}
			queue = append(queue, item{actual, kind})
		}
		if it.src == "" {
			p.rootRels = kept
		} else if pt := p.parts[strings.ToLower(it.src)]; pt != nil {
			pt.rels = kept
		}
	}
	if p.main == nil && len(c.problems) == 0 {
		c.add("", "no_main", "")
	}
	return p
}

// checkImage decodes an image and checks its size.
func (c *checker) checkImage(name string, data []byte, ctype string) {
	isPNG := bytes.HasPrefix(data, []byte("\x89PNG\r\n\x1a\n"))
	isJPEG := bytes.HasPrefix(data, []byte{0xFF, 0xD8})
	if (ctype == ctPNG && !isPNG) || (ctype == ctJPEG && !isJPEG) {
		c.add(name, "image", "")
		return
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		c.add(name, "image", "")
		return
	}
	if cfg.Width > MaxImageSide || cfg.Height > MaxImageSide || cfg.Width <= 0 || cfg.Height <= 0 {
		c.add(name, "image_size", fmt.Sprintf("%d×%d", cfg.Width, cfg.Height))
		return
	}
	if _, _, err := image.Decode(bytes.NewReader(data)); err != nil {
		c.add(name, "image", "")
	}
}

const (
	nsW   = "http://schemas.openxmlformats.org/wordprocessingml/2006/main"
	nsO   = "urn:schemas-microsoft-com:office:office"
	nsVML = "urn:schemas-microsoft-com:vml"
)

// Elements refused in story parts, by local name in the WordprocessingML namespace.
var refused = map[string]string{
	"ins": "revision", "del": "revision", "moveFrom": "revision", "moveTo": "revision",
	"moveFromRangeStart": "revision", "moveToRangeStart": "revision", "cellIns": "revision", "cellDel": "revision", "cellMerge": "revision",
	"rPrChange": "revision", "pPrChange": "revision", "sectPrChange": "revision", "tblPrChange": "revision", "trPrChange": "revision",
	"tcPrChange": "revision", "tblGridChange": "revision", "tblPrExChange": "revision", "numberingChange": "revision",
	"customXmlInsRangeStart": "revision", "customXmlDelRangeStart": "revision",
	"commentReference": "comment", "commentRangeStart": "comment", "commentRangeEnd": "comment",
	"altChunk": "alt_chunk", "object": "embedded_object", "control": "embedded_object", "subDoc": "embedded_object",
	"fldData": "form_field", "ffData": "form_field",
}

var allowedFields = map[string]bool{"PAGE": true, "NUMPAGES": true, "SECTIONPAGES": true}

// checkXML checks one XML part: UTF-8, no DOCTYPE or processing instructions, no Strict
// namespaces; in story parts the element and field whitelists; in settings and web settings no
// links to outside. visit, if set, sees every token.
func (c *checker) checkXML(name string, data []byte, kind string, visit func(xml.Token)) bool {
	n := len(c.problems)
	body := bytes.TrimPrefix(data, []byte("\xEF\xBB\xBF"))
	if !utf8.Valid(body) {
		c.add(name, "not_utf8", "")
		return false
	}
	d := xml.NewDecoder(bytes.NewReader(body))
	type field struct {
		instr strings.Builder
		done  bool // past the separator
	}
	var fields []*field
	judge := func(instr string) {
		word := strings.ToUpper(strings.TrimSpace(instr))
		if i := strings.IndexAny(word, " \t\r\n\\"); i >= 0 {
			word = word[:i]
		}
		if !allowedFields[word] {
			if word == "" {
				word = "（空）"
			}
			c.add(name, "field", word)
		}
	}
	inInstr := false
	for {
		tok, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			if strings.Contains(err.Error(), "encoding") {
				c.add(name, "not_utf8", "")
			} else {
				c.add(name, "xml", err.Error())
			}
			return false
		}
		switch t := tok.(type) {
		case xml.Directive:
			c.add(name, "doctype", "")
			return false
		case xml.ProcInst:
			if t.Target != "xml" {
				c.add(name, "proc_inst", t.Target)
				continue
			}
			inst := strings.ToLower(string(t.Inst))
			if i := strings.Index(inst, "encoding="); i >= 0 {
				v := strings.Trim(inst[i+len("encoding="):], `"' `)
				if j := strings.IndexAny(v, `"' `); j >= 0 {
					v = v[:j]
				}
				if v != "utf-8" && v != "utf8" {
					c.add(name, "not_utf8", v)
					return false
				}
			}
		case xml.StartElement:
			for _, a := range t.Attr {
				if (a.Name.Space == "xmlns" || (a.Name.Space == "" && a.Name.Local == "xmlns")) && strings.HasPrefix(a.Value, strictPrefix) {
					c.add(name, "strict", "")
					return false
				}
			}
			if strings.HasPrefix(t.Name.Space, strictPrefix) {
				c.add(name, "strict", "")
				return false
			}
			if t.Name.Space == nsO && t.Name.Local == "OLEObject" {
				c.add(name, "embedded_object", "")
			}
			if t.Name.Space != nsW {
				break
			}
			switch kind {
			case "settings":
				if t.Name.Local == "attachedTemplate" || t.Name.Local == "mailMerge" {
					c.add(name, "settings_link", t.Name.Local)
				}
			case "webSettings":
				if t.Name.Local == "frameset" {
					c.add(name, "frameset", "")
				}
			}
			if !story(kind) {
				break
			}
			if code := refused[t.Name.Local]; code != "" {
				c.add(name, code, "")
			}
			switch t.Name.Local {
			case "fldSimple":
				for _, a := range t.Attr {
					if a.Name.Local == "instr" {
						judge(a.Value)
					}
				}
			case "fldChar":
				typ := ""
				for _, a := range t.Attr {
					if a.Name.Local == "fldCharType" {
						typ = a.Value
					}
				}
				switch typ {
				case "begin":
					fields = append(fields, &field{})
				case "separate":
					if len(fields) > 0 && !fields[len(fields)-1].done {
						fields[len(fields)-1].done = true
						judge(fields[len(fields)-1].instr.String())
					}
				case "end":
					if len(fields) > 0 {
						f := fields[len(fields)-1]
						if !f.done {
							judge(f.instr.String())
						}
						fields = fields[:len(fields)-1]
					}
				}
			case "instrText":
				inInstr = true
			}
		case xml.EndElement:
			if t.Name.Space == nsW && t.Name.Local == "instrText" {
				inInstr = false
			}
		case xml.CharData:
			if inInstr {
				if len(fields) > 0 && !fields[len(fields)-1].done {
					fields[len(fields)-1].instr.Write(t)
				} else if len(fields) == 0 {
					judge(string(t)) // instruction text outside any field
				}
			}
		}
		if visit != nil {
			visit(tok)
		}
	}
	for _, f := range fields {
		if !f.done {
			judge(f.instr.String())
		}
	}
	return len(c.problems) == n
}

// partNames lists the kept parts, sorted.
func (p *Package) partNames() []string {
	names := make([]string, 0, len(p.parts))
	for _, pt := range p.parts {
		names = append(names, pt.name)
	}
	sort.Strings(names)
	return names
}

// stories lists the story parts: main first, then the others by name.
func (p *Package) stories() []*part {
	out := []*part{p.main}
	for _, n := range p.partNames() {
		pt := p.parts[strings.ToLower(n)]
		if pt != p.main && story(pt.kind) {
			out = append(out, pt)
		}
	}
	return out
}
