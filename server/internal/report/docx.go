package report

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"fmt"
	"strings"
)

// Doc builds a small WordprocessingML (.docx) document: title, headings, paragraphs and tables.
// Every number in a report comes from the data through these calls; nothing is typed by a model.
type Doc struct {
	body      strings.Builder
	Landscape bool
	Title     string
	Footer    string
}

func esc(s string) string {
	var b bytes.Buffer
	_ = xml.EscapeText(&b, []byte(s))
	return b.String()
}

func run(text string, bold bool, size int, color string) string {
	var rpr strings.Builder
	if bold {
		rpr.WriteString(`<w:b/>`)
	}
	if color != "" {
		rpr.WriteString(`<w:color w:val="` + color + `"/>`)
	}
	if size > 0 {
		fmt.Fprintf(&rpr, `<w:sz w:val="%d"/><w:szCs w:val="%d"/>`, size, size)
	}
	parts := strings.Split(text, "\n")
	var b strings.Builder
	for i, p := range parts {
		if i > 0 {
			b.WriteString(`<w:r><w:br/></w:r>`)
		}
		b.WriteString(`<w:r>`)
		if rpr.Len() > 0 {
			b.WriteString(`<w:rPr>` + rpr.String() + `</w:rPr>`)
		}
		b.WriteString(`<w:t xml:space="preserve">` + esc(p) + `</w:t></w:r>`)
	}
	return b.String()
}

// Heading adds a heading of level 1 to 3.
func (d *Doc) Heading(level int, text string) {
	fmt.Fprintf(&d.body, `<w:p><w:pPr><w:pStyle w:val="Heading%d"/></w:pPr>%s</w:p>`, level, run(text, false, 0, ""))
}

// TitleBlock adds the centred document title and a subtitle line.
func (d *Doc) TitleBlock(title, subtitle string) {
	fmt.Fprintf(&d.body, `<w:p><w:pPr><w:pStyle w:val="Title"/></w:pPr>%s</w:p>`, run(title, false, 0, ""))
	if subtitle != "" {
		fmt.Fprintf(&d.body, `<w:p><w:pPr><w:jc w:val="center"/></w:pPr>%s</w:p>`, run(subtitle, false, 21, "595959"))
	}
}

// Para adds a body paragraph.
func (d *Doc) Para(text string) {
	fmt.Fprintf(&d.body, `<w:p>%s</w:p>`, run(text, false, 0, ""))
}

// Note adds a small grey paragraph (sources, assumptions, disclaimers).
func (d *Doc) Note(text string) {
	fmt.Fprintf(&d.body, `<w:p><w:pPr><w:spacing w:before="40" w:after="40"/></w:pPr>%s</w:p>`, run(text, false, 18, "595959"))
}

// Bullets adds a list of short items.
func (d *Doc) Bullets(items []string) {
	for _, it := range items {
		fmt.Fprintf(&d.body, `<w:p><w:pPr><w:ind w:left="360" w:hanging="240"/></w:pPr>%s</w:p>`, run("· "+it, false, 0, ""))
	}
}

// KeyValues adds a two-column table of labels and values.
func (d *Doc) KeyValues(rows [][2]string) {
	t := make([][]string, len(rows))
	for i, r := range rows {
		t[i] = []string{r[0], r[1]}
	}
	d.table(nil, t, []int{2600, 6400}, true)
}

// Table adds a table with a header row. Numeric-looking cells are right-aligned.
func (d *Doc) Table(header []string, rows [][]string, widths []int) {
	d.table(header, rows, widths, false)
}

func (d *Doc) table(header []string, rows [][]string, widths []int, keyCol bool) {
	b := &d.body
	b.WriteString(`<w:tbl><w:tblPr><w:tblStyle w:val="Grid"/><w:tblW w:w="5000" w:type="pct"/><w:tblLayout w:type="fixed"/></w:tblPr><w:tblGrid>`)
	cols := len(header)
	if cols == 0 && len(rows) > 0 {
		cols = len(rows[0])
	}
	for i := 0; i < cols; i++ {
		w := 1200
		if i < len(widths) {
			w = widths[i]
		}
		fmt.Fprintf(b, `<w:gridCol w:w="%d"/>`, w)
	}
	b.WriteString(`</w:tblGrid>`)
	cell := func(text string, head, label bool, w int) {
		shade := ""
		if head || label {
			shade = `<w:shd w:val="clear" w:color="auto" w:fill="F2F2F2"/>`
		}
		jc := ""
		if !head && !label && numeric(text) {
			jc = `<w:jc w:val="right"/>`
		}
		if head {
			jc = `<w:jc w:val="center"/>`
		}
		fmt.Fprintf(b, `<w:tc><w:tcPr><w:tcW w:w="%d" w:type="dxa"/>%s<w:vAlign w:val="center"/></w:tcPr><w:p><w:pPr><w:spacing w:before="20" w:after="20"/>%s</w:pPr>%s</w:p></w:tc>`,
			w, shade, jc, run(text, head, 18, ""))
	}
	width := func(i int) int {
		if i < len(widths) {
			return widths[i]
		}
		return 1200
	}
	if len(header) > 0 {
		b.WriteString(`<w:tr><w:trPr><w:tblHeader/></w:trPr>`)
		for i, h := range header {
			cell(h, true, false, width(i))
		}
		b.WriteString(`</w:tr>`)
	}
	for _, r := range rows {
		b.WriteString(`<w:tr><w:trPr><w:cantSplit/></w:trPr>`)
		for i := 0; i < cols; i++ {
			v := ""
			if i < len(r) {
				v = r[i]
			}
			cell(v, false, keyCol && i == 0, width(i))
		}
		b.WriteString(`</w:tr>`)
	}
	b.WriteString(`</w:tbl><w:p/>`)
}

func numeric(s string) bool {
	s = strings.TrimSuffix(strings.TrimSpace(s), "%")
	if s == "" || s == "—" {
		return false
	}
	for _, c := range s {
		if !(c >= '0' && c <= '9' || c == '.' || c == ',' || c == '-') {
			return false
		}
	}
	return true
}

// PageBreak starts a new page.
func (d *Doc) PageBreak() { d.body.WriteString(`<w:p><w:r><w:br w:type="page"/></w:r></w:p>`) }

const contentTypes = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">
<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
<Default Extension="xml" ContentType="application/xml"/>
<Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
<Override PartName="/word/styles.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>
<Override PartName="/word/footer1.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.footer+xml"/>
<Override PartName="/docProps/core.xml" ContentType="application/vnd.openxmlformats-package.core-properties+xml"/>
</Types>`

const rootRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>
<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/>
</Relationships>`

const docRels = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>
<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/footer" Target="footer1.xml"/>
</Relationships>`

// Fonts: 宋体 for body text, 黑体 for headings, Times New Roman for Latin text and numbers.
const styles = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
<w:docDefaults><w:rPrDefault><w:rPr><w:rFonts w:ascii="Times New Roman" w:hAnsi="Times New Roman" w:eastAsia="宋体" w:cs="Times New Roman"/><w:sz w:val="21"/><w:szCs w:val="21"/><w:lang w:val="en-US" w:eastAsia="zh-CN"/></w:rPr></w:rPrDefault>
<w:pPrDefault><w:pPr><w:spacing w:before="0" w:after="80" w:line="320" w:lineRule="auto"/></w:pPr></w:pPrDefault></w:docDefaults>
<w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/></w:style>
<w:style w:type="paragraph" w:styleId="Title"><w:name w:val="Title"/><w:basedOn w:val="Normal"/><w:pPr><w:jc w:val="center"/><w:spacing w:before="240" w:after="120"/></w:pPr><w:rPr><w:rFonts w:eastAsia="黑体"/><w:b/><w:sz w:val="36"/><w:szCs w:val="36"/></w:rPr></w:style>
<w:style w:type="paragraph" w:styleId="Heading1"><w:name w:val="heading 1"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:pPr><w:keepNext/><w:spacing w:before="320" w:after="120"/><w:outlineLvl w:val="0"/></w:pPr><w:rPr><w:rFonts w:eastAsia="黑体"/><w:b/><w:sz w:val="30"/><w:szCs w:val="30"/></w:rPr></w:style>
<w:style w:type="paragraph" w:styleId="Heading2"><w:name w:val="heading 2"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:pPr><w:keepNext/><w:spacing w:before="240" w:after="80"/><w:outlineLvl w:val="1"/></w:pPr><w:rPr><w:rFonts w:eastAsia="黑体"/><w:b/><w:sz w:val="26"/><w:szCs w:val="26"/></w:rPr></w:style>
<w:style w:type="paragraph" w:styleId="Heading3"><w:name w:val="heading 3"/><w:basedOn w:val="Normal"/><w:next w:val="Normal"/><w:pPr><w:keepNext/><w:spacing w:before="160" w:after="60"/><w:outlineLvl w:val="2"/></w:pPr><w:rPr><w:rFonts w:eastAsia="黑体"/><w:b/><w:sz w:val="22"/><w:szCs w:val="22"/></w:rPr></w:style>
<w:style w:type="table" w:styleId="Grid"><w:name w:val="Table Grid"/><w:tblPr><w:tblBorders><w:top w:val="single" w:sz="4" w:color="808080"/><w:left w:val="single" w:sz="4" w:color="808080"/><w:bottom w:val="single" w:sz="4" w:color="808080"/><w:right w:val="single" w:sz="4" w:color="808080"/><w:insideH w:val="single" w:sz="4" w:color="808080"/><w:insideV w:val="single" w:sz="4" w:color="808080"/></w:tblBorders><w:tblCellMar><w:left w:w="80" w:type="dxa"/><w:right w:w="80" w:type="dxa"/></w:tblCellMar></w:tblPr></w:style>
</w:styles>`

// Bytes renders the .docx package.
func (d *Doc) Bytes() ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	pg := `<w:pgSz w:w="11906" w:h="16838"/><w:pgMar w:top="1440" w:right="1200" w:bottom="1300" w:left="1200" w:header="720" w:footer="600" w:gutter="0"/>`
	if d.Landscape {
		pg = `<w:pgSz w:w="16838" w:h="11906" w:orient="landscape"/><w:pgMar w:top="1100" w:right="1000" w:bottom="1100" w:left="1000" w:header="600" w:footer="500" w:gutter="0"/>`
	}
	doc := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><w:body>` +
		d.body.String() + `<w:sectPr><w:footerReference w:type="default" r:id="rId2"/>` + pg + `</w:sectPr></w:body></w:document>`
	footer := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:ftr xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:p><w:pPr><w:jc w:val="center"/></w:pPr>` +
		run(d.Footer+"  第 ", false, 16, "808080") +
		`<w:r><w:rPr><w:sz w:val="16"/><w:color w:val="808080"/></w:rPr><w:fldChar w:fldCharType="begin"/></w:r><w:r><w:rPr><w:sz w:val="16"/><w:color w:val="808080"/></w:rPr><w:instrText xml:space="preserve"> PAGE </w:instrText></w:r><w:r><w:rPr><w:sz w:val="16"/><w:color w:val="808080"/></w:rPr><w:fldChar w:fldCharType="end"/></w:r>` +
		run(" 页", false, 16, "808080") + `</w:p></w:ftr>`
	core := `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>` + esc(d.Title) + `</dc:title><dc:creator>SmartLDAR</dc:creator></cp:coreProperties>`
	for _, f := range []struct{ name, body string }{
		{"[Content_Types].xml", contentTypes}, {"_rels/.rels", rootRels}, {"word/_rels/document.xml.rels", docRels},
		{"word/document.xml", doc}, {"word/styles.xml", styles}, {"word/footer1.xml", footer}, {"docProps/core.xml", core},
	} {
		w, err := zw.Create(f.name)
		if err != nil {
			return nil, err
		}
		if _, err := w.Write([]byte(f.body)); err != nil {
			return nil, err
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
