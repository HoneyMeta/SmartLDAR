package docxtpl

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"fmt"
	"hash/crc32"
	"html"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const ns = `xmlns:wpc="http://schemas.microsoft.com/office/word/2010/wordprocessingCanvas" xmlns:mc="http://schemas.openxmlformats.org/markup-compatibility/2006" ` +
	`xmlns:o="urn:schemas-microsoft-com:office:office" xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships" ` +
	`xmlns:v="urn:schemas-microsoft-com:vml" xmlns:wp="http://schemas.openxmlformats.org/drawingml/2006/wordprocessingDrawing" ` +
	`xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main" xmlns:w14="http://schemas.microsoft.com/office/word/2010/wordml" ` +
	`xmlns:wps="http://schemas.microsoft.com/office/word/2010/wordprocessingShape" xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main" ` +
	`xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture" mc:Ignorable="w14"`

const xmlHead = `<?xml version="1.0" encoding="UTF-8" standalone="yes"?>` + "\r\n"

// Word: the placeholder split by spelling marks into three runs.
const pWord = `<w:p w:rsidR="00A15C2B" w:rsidRDefault="00A15C2B"><w:pPr><w:jc w:val="center"/></w:pPr>` +
	`<w:r><w:rPr><w:b/></w:rPr><w:t>检测报告：</w:t></w:r><w:r w:rsidR="00C1"><w:rPr><w:b/></w:rPr><w:t>{{</w:t></w:r>` +
	`<w:proofErr w:type="spellStart"/><w:r><w:rPr><w:b/></w:rPr><w:t>enterprise</w:t></w:r><w:proofErr w:type="spellEnd"/>` +
	`<w:r><w:rPr><w:b/></w:rPr><w:t>.name}}</w:t></w:r></w:p>`

// WPS: split with font hints; a tab between two placeholders.
const pWPS = `<w:p><w:r><w:rPr><w:rFonts w:hint="eastAsia"/></w:rPr><w:t>期间：{{period.</w:t></w:r>` +
	`<w:r><w:rPr><w:rFonts w:hint="eastAsia"/><w:lang w:val="en-US" w:eastAsia="zh-CN"/></w:rPr><w:t>from}}</w:t></w:r>` +
	`<w:r><w:tab/></w:r><w:r><w:t xml:space="preserve"> 至 {{ period.to }}</w:t></w:r></w:p>`

const pRemark = `<w:p><w:r><w:t>备注：{{remark}}</w:t></w:r></w:p>`

const table = `<w:tbl><w:tblPr><w:tblW w:w="0" w:type="auto"/></w:tblPr><w:tblGrid><w:gridCol w:w="1000"/><w:gridCol w:w="4000"/></w:tblGrid>` +
	`<w:tr><w:tc><w:p><w:r><w:t>序号</w:t></w:r></w:p></w:tc><w:tc><w:p><w:r><w:t>编号与检测值</w:t></w:r></w:p></w:tc></w:tr>` +
	`<w:tr><w:tc><w:p><w:bookmarkStart w:id="0" w:name="row"/><w:r><w:t>{{#leaks}}{{n}}</w:t></w:r><w:bookmarkEnd w:id="0"/></w:p></w:tc>` +
	`<w:tc><w:p><w:r><w:t>{{code}}</w:t></w:r><w:r><w:drawing><wp:inline distT="0" distB="0" distL="0" distR="0"><wp:extent cx="91440" cy="91440"/>` +
	`<wp:docPr id="5" name="icon"/><a:graphic><a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture"><pic:pic><pic:nvPicPr><pic:cNvPr id="0" name="i.png"/><pic:cNvPicPr/></pic:nvPicPr>` +
	`<pic:blipFill><a:blip r:embed="rId9"/><a:stretch><a:fillRect/></a:stretch></pic:blipFill><pic:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="91440" cy="91440"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></pic:spPr></pic:pic></a:graphicData></a:graphic></wp:inline></w:drawing></w:r>` +
	`<w:r><w:t xml:space="preserve"> {{sv}} {{enterprise.name}}{{/leaks}}</w:t></w:r></w:p></w:tc></w:tr></w:tbl>`

const textbox = `<w:p><w:r><mc:AlternateContent><mc:Choice Requires="wps"><w:drawing><wp:anchor distT="0" distB="0" distL="0" distR="0" simplePos="0" relativeHeight="1" behindDoc="0" locked="0" layoutInCell="1" allowOverlap="1">` +
	`<wp:simplePos x="0" y="0"/><wp:positionH relativeFrom="column"><wp:posOffset>0</wp:posOffset></wp:positionH><wp:positionV relativeFrom="paragraph"><wp:posOffset>0</wp:posOffset></wp:positionV>` +
	`<wp:extent cx="914400" cy="457200"/><wp:wrapNone/><wp:docPr id="7" name="tb"/><a:graphic><a:graphicData uri="http://schemas.microsoft.com/office/word/2010/wordprocessingShape">` +
	`<wps:wsp><wps:cNvSpPr txBox="1"/><wps:spPr><a:xfrm><a:off x="0" y="0"/><a:ext cx="914400" cy="457200"/></a:xfrm><a:prstGeom prst="rect"><a:avLst/></a:prstGeom></wps:spPr><wps:txbx><w:txbxContent><w:p><w:r><w:t>机构：{{org.name}}</w:t></w:r></w:p></w:txbxContent></wps:txbx><wps:bodyPr/></wps:wsp></a:graphicData></a:graphic></wp:anchor></w:drawing></mc:Choice>` +
	`<mc:Fallback><w:pict><v:shape style="width:72pt;height:36pt"><v:textbox><w:txbxContent><w:p><w:r><w:t>机构：{{org.name}}</w:t></w:r></w:p></w:txbxContent></v:textbox></v:shape></w:pict></mc:Fallback></mc:AlternateContent></w:r></w:p>`

const pSeal = `<w:p><w:pPr><w:jc w:val="right"/></w:pPr><w:r><w:t>{{%seal}}</w:t></w:r></w:p>`

const sectPr = `<w:sectPr><w:headerReference w:type="default" r:id="rId3"/><w:footerReference w:type="default" r:id="rId4"/><w:pgSz w:w="11906" w:h="16838"/></w:sectPr>`

func document(body string) string {
	return xmlHead + `<w:document ` + ns + `><w:body>` + body + sectPr + `</w:body></w:document>`
}

const header = xmlHead + `<w:hdr xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:p><w:r><w:t>{{org.name}} 检测报告</w:t></w:r></w:p></w:hdr>`

// A PAGE field with the instruction split over two runs, and a NUMPAGES simple field.
const footer = xmlHead + `<w:ftr xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:p>` +
	`<w:r><w:fldChar w:fldCharType="begin"/></w:r><w:r><w:instrText xml:space="preserve"> PA</w:instrText></w:r><w:r><w:instrText>GE \* MERGEFORMAT </w:instrText></w:r>` +
	`<w:r><w:fldChar w:fldCharType="separate"/></w:r><w:r><w:t>1</w:t></w:r><w:r><w:fldChar w:fldCharType="end"/></w:r>` +
	`<w:r><w:t xml:space="preserve"> / </w:t></w:r><w:fldSimple w:instr=" NUMPAGES "><w:r><w:t>1</w:t></w:r></w:fldSimple></w:p></w:ftr>`

const contentTypesXML = xmlHead + `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">` +
	`<Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/>` +
	`<Default Extension="png" ContentType="image/png"/><Default Extension="jpeg" ContentType="image/jpeg"/>` +
	`<Override PartName="/word/document.xml" ContentType="` + ctMain + `"/>` +
	`<Override PartName="/word/styles.xml" ContentType="` + ctStyles + `"/><Override PartName="/word/settings.xml" ContentType="` + ctSettings + `"/>` +
	`<Override PartName="/word/fontTable.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.fonttable+xml"/>` +
	`<Override PartName="/word/webSettings.xml" ContentType="` + ctWebSet + `"/>` +
	`<Override PartName="/word/header1.xml" ContentType="` + ctHeader + `"/><Override PartName="/word/footer1.xml" ContentType="` + ctFooter + `"/>` +
	`<Override PartName="/docProps/core.xml" ContentType="` + ctCore + `"/><Override PartName="/docProps/app.xml" ContentType="` + ctApp + `"/>` +
	`<Override PartName="/docProps/custom.xml" ContentType="application/vnd.openxmlformats-officedocument.custom-properties+xml"/>` +
	`<Override PartName="/customXml/itemProps1.xml" ContentType="application/vnd.openxmlformats-officedocument.customXmlProperties+xml"/></Types>`

const rootRelsXML = xmlHead + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
	`<Relationship Id="rId3" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/extended-properties" Target="docProps/app.xml"/>` +
	`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties" Target="docProps/core.xml"/>` +
	`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/>` +
	`<Relationship Id="rId4" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/custom-properties" Target="docProps/custom.xml"/>` +
	`<Relationship Id="rId5" Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/thumbnail" Target="docProps/thumbnail.jpeg"/></Relationships>`

func docRels(extra string) string {
	return xmlHead + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
		`<Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/styles" Target="styles.xml"/>` +
		`<Relationship Id="rId2" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/settings" Target="settings.xml"/>` +
		`<Relationship Id="rId3" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/header" Target="header1.xml"/>` +
		`<Relationship Id="rId4" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/footer" Target="footer1.xml"/>` +
		`<Relationship Id="rId5" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/fontTable" Target="fontTable.xml"/>` +
		`<Relationship Id="rId6" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/webSettings" Target="webSettings.xml"/>` +
		`<Relationship Id="rId9" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/image" Target="media/image1.png"/>` +
		`<Relationship Id="rId10" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/customXml" Target="../customXml/item1.xml"/>` +
		`<Relationship Id="rId11" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/hyperlink" Target="https://example.com/a?b=1&amp;c=2" TargetMode="External"/>` +
		extra + `</Relationships>`
}

func pngBytes(t testing.TB, w, h int) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		img.Set(x, 0, color.NRGBA{200, 0, 0, 255})
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

type entry struct{ name, body string }

// base is a Word-like package; override replaces or adds entries (empty body removes one).
func base(t testing.TB, body string, override ...entry) []entry {
	es := []entry{
		{"[Content_Types].xml", contentTypesXML},
		{"_rels/.rels", rootRelsXML},
		{"word/document.xml", document(body)},
		{"word/_rels/document.xml.rels", docRels("")},
		{"word/styles.xml", xmlHead + `<w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:style w:type="paragraph" w:default="1" w:styleId="Normal"><w:name w:val="Normal"/></w:style></w:styles>`},
		{"word/settings.xml", xmlHead + `<w:settings xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:zoom w:percent="100"/></w:settings>`},
		{"word/fontTable.xml", xmlHead + `<w:fonts xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:font w:name="SimSun"/></w:fonts>`},
		{"word/webSettings.xml", xmlHead + `<w:webSettings xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"/>`},
		{"word/header1.xml", header},
		{"word/footer1.xml", footer},
		{"word/media/image1.png", string(pngBytes(t, 4, 4))},
		{"docProps/core.xml", xmlHead + `<cp:coreProperties xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties" xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>t</dc:title></cp:coreProperties>`},
		{"docProps/app.xml", xmlHead + `<Properties xmlns="http://schemas.openxmlformats.org/officeDocument/2006/extended-properties"><Application>Microsoft Office Word</Application></Properties>`},
		{"docProps/custom.xml", xmlHead + `<Properties xmlns="http://schemas.openxmlformats.org/officeDocument/2006/custom-properties"><property name="KSOProductBuildVer"/></Properties>`},
		{"docProps/thumbnail.jpeg", "not checked: dropped"},
		{"customXml/item1.xml", `<b:Sources xmlns:b="http://schemas.openxmlformats.org/officeDocument/2006/bibliography"/>`},
		{"customXml/_rels/item1.xml.rels", xmlHead + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/customXmlProps" Target="itemProps1.xml"/></Relationships>`},
		{"customXml/itemProps1.xml", xmlHead + `<ds:datastoreItem xmlns:ds="http://schemas.openxmlformats.org/officeDocument/2006/customXml" ds:itemID="{1}"/>`},
	}
	for _, o := range override {
		found := false
		for i := range es {
			if es[i].name == o.name {
				es[i].body, found = o.body, true
			}
		}
		if !found {
			es = append(es, o)
		}
	}
	return es
}

func zipOf(t testing.TB, es []entry) []byte {
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	for _, e := range es {
		if e.body == "" {
			continue
		}
		w, err := zw.Create(e.name)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(e.body))
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func partOf(t testing.TB, docx []byte, name string) string {
	zr, err := zip.NewReader(bytes.NewReader(docx), int64(len(docx)))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		if f.Name == name {
			rc, _ := f.Open()
			b, _ := io.ReadAll(rc)
			rc.Close()
			return string(b)
		}
	}
	return ""
}

func names(t testing.TB, docx []byte) []string {
	zr, err := zip.NewReader(bytes.NewReader(docx), int64(len(docx)))
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, f := range zr.File {
		out = append(out, f.Name)
	}
	return out
}

var schema = &Schema{
	Values: map[string]bool{"enterprise.name": true, "period.from": true, "period.to": true, "remark": true, "org.name": true},
	Lists:  map[string]map[string]bool{"leaks": {"code": true, "sv": true}},
}

func fullBody() string { return pWord + pWPS + pRemark + table + textbox + pSeal }

func fillData(items int) Data {
	d := Data{Values: map[string]string{
		"enterprise.name": "甲&乙 <化工>", "period.from": "2026-01-01", "period.to": "2026-06-30", "org.name": "检测公司",
		"remark": "第一行\n第二行 {{%seal}} {{remark}}",
	}, Lists: map[string][]map[string]string{"leaks": {}}}
	for i := 0; i < items; i++ {
		d.Lists["leaks"] = append(d.Lists["leaks"], map[string]string{"code": "P-" + string(rune('A'+i)), "sv": "1234.50"})
	}
	return d
}

// text returns the visible text of a part: w:t contents joined, <w:br/> as newline.
func text(xmlPart string) string {
	re := regexp.MustCompile(`<w:t(?: [^>]*)?>([^<]*)</w:t>|<w:br/>|<w:tab/>|</w:p>`)
	var b strings.Builder
	for _, m := range re.FindAllStringSubmatch(xmlPart, -1) {
		switch {
		case m[0] == "<w:br/>":
			b.WriteString("\n")
		case m[0] == "<w:tab/>":
			b.WriteString("\t")
		case m[0] == "</w:p>":
			b.WriteString("¶")
		default:
			b.WriteString(html.UnescapeString(m[1]))
		}
	}
	return b.String()
}

func TestFill(t *testing.T) {
	tpl, err := Parse(zipOf(t, base(t, fullBody())), schema)
	if err != nil {
		t.Fatal(err)
	}
	if !tpl.Seal {
		t.Fatal("seal placeholder not found")
	}
	keys := map[string]bool{}
	for _, p := range tpl.Placeholders {
		keys[p.Kind+":"+p.List+":"+p.Key] = true
	}
	for _, k := range []string{"value::enterprise.name", "value::period.to", "list::leaks", "item:leaks:n", "item:leaks:code", "item:leaks:sv", "value::enterprise.name", "seal::seal", "value::org.name"} {
		if !keys[k] {
			t.Errorf("placeholder %s missing in %v", k, tpl.Placeholders)
		}
	}

	out, err := tpl.Fill(fillData(3), Options{Seal: &Image{PNG: pngBytes(t, 200, 100), Width: 200, Height: 100}, Provenance: "本报告由蜂元智能LDAR 生成；模板 abc"})
	if err != nil {
		t.Fatal(err)
	}
	doc := partOf(t, out, "word/document.xml")
	txt := text(doc)
	for _, want := range []string{
		"检测报告：甲&乙 <化工>¶",                    // split runs, escaped
		"期间：2026-01-01\t 至 2026-06-30¶",     // WPS split, tab kept
		"备注：第一行\n第二行 {{%seal}} {{remark}}¶", // single pass: inserted text is not scanned again
		"1¶P-A 1234.50 甲&乙 <化工>¶2¶P-B 1234.50 甲&乙 <化工>¶3¶P-C",
		"机构：检测公司¶机构：检测公司¶", // text box: Choice and Fallback
		"本报告由蜂元智能LDAR 生成；模板 abc¶",
	} {
		if !strings.Contains(txt, want) {
			t.Errorf("document text lacks %q:\n%s", want, txt)
		}
	}
	if strings.Contains(doc, "{{#") || strings.Contains(doc, "{{/") || strings.Contains(doc, "{{code") {
		t.Error("loop markers left")
	}
	if !strings.Contains(doc, "甲&amp;乙 &lt;化工&gt;") {
		t.Error("value not escaped")
	}
	// Run formatting of the split placeholder stays: the value sits in a bold run.
	if !strings.Contains(doc, `<w:r w:rsidR="00C1"><w:rPr><w:b/></w:rPr><w:t xml:space="preserve">甲&amp;乙 &lt;化工&gt;</w:t></w:r>`) {
		t.Error("value not in the run where the placeholder started")
	}
	// Loop copies: unique drawing ids, no bookmarks.
	ids := regexp.MustCompile(`<wp:docPr id="(\d+)"`).FindAllStringSubmatch(doc, -1)
	seen := map[string]bool{}
	for _, m := range ids {
		if seen[m[1]] {
			t.Errorf("drawing id %s repeated", m[1])
		}
		seen[m[1]] = true
	}
	if len(ids) != 5 { // 3 rows + text box + seal
		t.Errorf("drawings = %d", len(ids))
	}
	if strings.Contains(doc, "bookmarkStart") {
		t.Error("bookmark copied")
	}
	// Seal: picture paragraph keeps its alignment; relationship and media added.
	if !regexp.MustCompile(`<w:p><w:pPr><w:jc w:val="right"/></w:pPr><w:r><w:drawing><wp:inline [^>]*><wp:extent cx="1440000" cy="720000"/>`).MatchString(doc) {
		t.Error("seal picture paragraph")
	}
	rels := partOf(t, out, "word/_rels/document.xml.rels")
	if !strings.Contains(rels, `Id="rIdSeal1"`) || !strings.Contains(rels, `Target="media/smartldar_seal1.png"`) || partOf(t, out, "word/media/smartldar_seal1.png") == "" {
		t.Errorf("seal relationship or media missing: %s", rels)
	}
	if !strings.Contains(rels, `Target="https://example.com/a?b=1&amp;c=2" TargetMode="External"`) {
		t.Error("hyperlink relationship lost")
	}
	// Provenance before the section properties.
	if strings.Index(doc, "本报告由蜂元智能LDAR") > strings.Index(doc, "<w:sectPr>") {
		t.Error("provenance after sectPr")
	}
	// Header filled; footer fields kept.
	if got := text(partOf(t, out, "word/header1.xml")); got != "检测公司 检测报告¶" {
		t.Errorf("header = %q", got)
	}
	if !strings.Contains(partOf(t, out, "word/footer1.xml"), "NUMPAGES") {
		t.Error("footer field lost")
	}
	// Dropped metadata parts.
	for _, n := range names(t, out) {
		if strings.HasPrefix(n, "customXml/") || n == "docProps/custom.xml" || n == "docProps/thumbnail.jpeg" {
			t.Errorf("part %s not dropped", n)
		}
	}
	if strings.Contains(rels, "customXml") || strings.Contains(partOf(t, out, "_rels/.rels"), "custom-properties") {
		t.Error("dropped relationship kept")
	}

	// Same input, same bytes.
	again, _ := tpl.Fill(fillData(3), Options{Seal: &Image{PNG: pngBytes(t, 200, 100), Width: 200, Height: 100}, Provenance: "本报告由蜂元智能LDAR 生成；模板 abc"})
	if !bytes.Equal(out, again) {
		t.Error("fill is not deterministic")
	}
	b1, _ := tpl.Bytes()
	b2, _ := tpl.Bytes()
	if !bytes.Equal(b1, b2) {
		t.Error("template bytes are not deterministic")
	}
}

func TestFillListsAndSealOff(t *testing.T) {
	tpl, err := Parse(zipOf(t, base(t, fullBody())), schema)
	if err != nil {
		t.Fatal(err)
	}
	// Empty list: one row, “无” in the first cell.
	out, err := tpl.Fill(fillData(0), Options{})
	if err != nil {
		t.Fatal(err)
	}
	doc := partOf(t, out, "word/document.xml")
	if txt := text(doc); !strings.Contains(txt, "编号与检测值¶无¶¶") || strings.Count(doc, "<w:tr>") != 2 {
		t.Errorf("empty list:\n%s", txt)
	}
	// No seal requested: the paragraph is emptied, no media added.
	if !strings.Contains(doc, `<w:p><w:pPr><w:jc w:val="right"/></w:pPr></w:p>`) || strings.Contains(doc, `name="seal"`) || partOf(t, out, "word/media/smartldar_seal1.png") != "" {
		t.Error("seal paragraph not emptied")
	}
	// One item.
	out, _ = tpl.Fill(fillData(1), Options{})
	if c := strings.Count(partOf(t, out, "word/document.xml"), "<w:tr>"); c != 2 {
		t.Errorf("rows with one item = %d", c)
	}
	// Too many rows.
	d := fillData(0)
	d.Lists["leaks"] = make([]map[string]string, MaxRows+1)
	if _, err := tpl.Fill(d, Options{}); !hasCode(err, "too_many_rows") {
		t.Errorf("too many rows: %v", err)
	}
	// A seal requested from a template without {{%seal}}.
	plain, err := Parse(zipOf(t, base(t, pWord)), schema)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := plain.Fill(fillData(0), Options{Seal: &Image{PNG: pngBytes(t, 2, 2), Width: 2, Height: 2}}); !hasCode(err, "seal_missing") {
		t.Errorf("seal missing: %v", err)
	}
	// Without a schema any key is accepted; unknown values are left empty.
	loose, err := Parse(zipOf(t, base(t, `<w:p><w:r><w:t>[{{x.y}}]</w:t></w:r></w:p>`)), nil)
	if err != nil {
		t.Fatal(err)
	}
	out, _ = loose.Fill(Data{}, Options{})
	if !strings.Contains(text(partOf(t, out, "word/document.xml")), "[]¶") {
		t.Error("unknown key not emptied")
	}
}

func hasCode(err error, code string) bool {
	for _, p := range AsProblems(err) {
		if p.Code == code {
			return true
		}
	}
	return false
}

func TestTemplateProblems(t *testing.T) {
	cases := []struct {
		name, body, code string
	}{
		{"unknown key", `<w:p><w:r><w:t>{{enterprise.code}}</w:t></w:r></w:p>`, "unknown_key"},
		{"chinese key", `<w:p><w:r><w:t>{{企业名称}}</w:t></w:r></w:p>`, "placeholder_syntax"},
		{"broken braces", `<w:p><w:r><w:t>{{remark}</w:t></w:r></w:p>`, "placeholder_syntax"},
		{"unknown list", `<w:tbl><w:tr><w:tc><w:p><w:r><w:t>{{#units}}{{/units}}</w:t></w:r></w:p></w:tc></w:tr></w:tbl>`, "unknown_list"},
		{"loop outside table", `<w:p><w:r><w:t>{{#leaks}}</w:t></w:r></w:p><w:p><w:r><w:t>{{/leaks}}</w:t></w:r></w:p>`, "loop_outside_table"},
		{"unclosed loop", `<w:tbl><w:tr><w:tc><w:p><w:r><w:t>{{#leaks}}{{code}}</w:t></w:r></w:p></w:tc></w:tr></w:tbl>`, "loop_unclosed"},
		{"loop twice", `<w:tbl><w:tr><w:tc><w:p><w:r><w:t>{{#leaks}}{{/leaks}}</w:t></w:r></w:p></w:tc></w:tr><w:tr><w:tc><w:p><w:r><w:t>{{#leaks}}{{/leaks}}</w:t></w:r></w:p></w:tc></w:tr></w:tbl>`, "loop_twice"},
		{"nested loop", `<w:tbl><w:tr><w:tc><w:p><w:r><w:t>{{#leaks}}{{#leaks}}</w:t></w:r></w:p></w:tc></w:tr></w:tbl>`, "loop_nested"},
		{"item key outside loop", `<w:p><w:r><w:t>{{code}}</w:t></w:r></w:p>`, "unknown_key"},
		{"seal not alone", `<w:p><w:r><w:t>盖章：{{%seal}}</w:t></w:r></w:p>`, "seal_not_alone"},
		{"seal twice", pSeal + pSeal, "seal_twice"},
		{"seal in loop", `<w:tbl><w:tr><w:tc><w:p><w:r><w:t>{{#leaks}}</w:t></w:r></w:p><w:p><w:r><w:t>{{%seal}}</w:t></w:r></w:p><w:p><w:r><w:t>{{/leaks}}</w:t></w:r></w:p></w:tc></w:tr></w:tbl>`, "seal_in_loop"},
		{"loop in text box", `<w:p><w:r><w:pict><v:shape><v:textbox><w:txbxContent><w:tbl><w:tr><w:tc><w:p><w:r><w:t>{{#leaks}}{{/leaks}}</w:t></w:r></w:p></w:tc></w:tr></w:tbl></w:txbxContent></v:textbox></v:shape></w:pict></w:r></w:p>`, "loop_in_textbox"},
	}
	for _, c := range cases {
		_, err := Parse(zipOf(t, base(t, c.body)), schema)
		if !hasCode(err, c.code) {
			t.Errorf("%s: want %s, got %v", c.name, c.code, err)
		}
	}
}

// rawZip writes stored entries with full control over the headers.
func rawZip(t testing.TB, es []entry, mod func(*zip.FileHeader)) []byte {
	var b bytes.Buffer
	zw := zip.NewWriter(&b)
	for _, e := range es {
		if e.body == "" {
			continue
		}
		n := uint64(len(e.body))
		fh := &zip.FileHeader{Name: e.name, Method: zip.Store, CRC32: crc32.ChecksumIEEE([]byte(e.body)), CompressedSize64: n, UncompressedSize64: n}
		if mod != nil {
			mod(fh)
		}
		w, err := zw.CreateRaw(fh)
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(e.body))
	}
	_ = zw.Close()
	return b.Bytes()
}

func TestRefused(t *testing.T) {
	body := pWord
	rel := func(id, typ, target, mode string) string {
		s := `<Relationship Id="` + id + `" Type="` + typ + `" Target="` + target + `"`
		if mode != "" {
			s += ` TargetMode="` + mode + `"`
		}
		return s + `/>`
	}
	ctWith := func(extra string) string {
		return strings.Replace(contentTypesXML, "</Types>", extra+"</Types>", 1)
	}
	// A deflated entry whose header claims a smaller size than it has.
	var lying bytes.Buffer
	{
		zw := zip.NewWriter(&lying)
		for _, e := range base(t, body) {
			if e.body == "" {
				continue
			}
			if e.name != "word/styles.xml" {
				w, _ := zw.Create(e.name)
				_, _ = w.Write([]byte(e.body))
				continue
			}
			var comp bytes.Buffer
			fw, _ := flate.NewWriter(&comp, flate.DefaultCompression)
			_, _ = fw.Write([]byte(e.body))
			_ = fw.Close()
			w, _ := zw.CreateRaw(&zip.FileHeader{Name: e.name, Method: zip.Deflate, CompressedSize64: uint64(comp.Len()), UncompressedSize64: 10, CRC32: 0})
			_, _ = w.Write(comp.Bytes())
		}
		_ = zw.Close()
	}
	bomb := base(t, body, entry{"word/big.bin", strings.Repeat("\x00", MaxUnpacked+1)})

	cases := []struct {
		name string
		data []byte
		code string
	}{
		{"not a zip", []byte("hello"), "bad_zip"},
		{"too large", bytes.Repeat([]byte{1}, MaxFileSize+1), "too_large"},
		{"macro document", zipOf(t, base(t, body, entry{"[Content_Types].xml", strings.Replace(contentTypesXML, ctMain, "application/vnd.ms-word.document.macroEnabled.main+xml", 1)})), "main_type"},
		{"template file", zipOf(t, base(t, body, entry{"[Content_Types].xml", strings.Replace(contentTypesXML, ctMain, "application/vnd.openxmlformats-officedocument.wordprocessingml.template.main+xml", 1)})), "main_type"},
		{"vba project", zipOf(t, base(t, body, entry{"word/vbaProject.bin", "x"}, entry{"word/_rels/document.xml.rels", docRels(rel("rId20", "http://schemas.microsoft.com/office/2006/relationships/vbaProject", "vbaProject.bin", ""))})), "rel_type"},
		{"ole object", zipOf(t, base(t, `<w:p><w:r><w:object><o:OLEObject Type="Embed" ProgID="Excel.Sheet.12"/></w:object></w:r></w:p>`)), "embedded_object"},
		{"alt chunk", zipOf(t, base(t, `<w:altChunk r:id="rId9"/>`)), "alt_chunk"},
		{"external image", zipOf(t, base(t, body, entry{"word/_rels/document.xml.rels", docRels(rel("rId20", relImage, "file:///C:/x.png", "External"))})), "external_link"},
		{"unc image", zipOf(t, base(t, body, entry{"word/_rels/document.xml.rels", docRels(rel("rId20", relImage, `\\server\share\x.png`, "External"))})), "external_link"},
		{"javascript link", zipOf(t, base(t, body, entry{"word/_rels/document.xml.rels", docRels(rel("rId20", relLink, "javascript:alert(1)", "External"))})), "external_link"},
		{"file link", zipOf(t, base(t, body, entry{"word/_rels/document.xml.rels", docRels(rel("rId20", relLink, "file:///etc/passwd", "External"))})), "external_link"},
		{"attached template", zipOf(t, base(t, body,
			entry{"word/_rels/settings.xml.rels", xmlHead + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` + rel("rId1", relNS+"attachedTemplate", "http://evil/t.dotm", "External") + `</Relationships>`})), "rels_not_allowed"},
		{"attached template element", zipOf(t, base(t, body, entry{"word/settings.xml", xmlHead + `<w:settings xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:attachedTemplate/></w:settings>`})), "settings_link"},
		{"split INCLUDETEXT", zipOf(t, base(t, `<w:p><w:r><w:fldChar w:fldCharType="begin"/></w:r><w:r><w:instrText>INCL</w:instrText></w:r><w:r><w:instrText>UDETEXT "c:\\x.docx"</w:instrText></w:r><w:r><w:fldChar w:fldCharType="end"/></w:r></w:p>`)), "field"},
		{"DDE simple field", zipOf(t, base(t, `<w:p><w:fldSimple w:instr=" DDEAUTO c:\\windows\\system32\\cmd.exe "><w:r><w:t>x</w:t></w:r></w:fldSimple></w:p>`)), "field"},
		{"formula field", zipOf(t, base(t, `<w:p><w:r><w:fldChar w:fldCharType="begin"/></w:r><w:r><w:instrText>= 1+1</w:instrText></w:r><w:r><w:fldChar w:fldCharType="separate"/></w:r><w:r><w:t>2</w:t></w:r><w:r><w:fldChar w:fldCharType="end"/></w:r></w:p>`)), "field"},
		{"nested field in PAGE result", zipOf(t, base(t, `<w:p><w:r><w:fldChar w:fldCharType="begin"/></w:r><w:r><w:instrText>PAGE</w:instrText></w:r><w:r><w:fldChar w:fldCharType="separate"/></w:r><w:r><w:fldChar w:fldCharType="begin"/></w:r><w:r><w:instrText>HYPERLINK "x"</w:instrText></w:r><w:r><w:fldChar w:fldCharType="end"/></w:r><w:r><w:fldChar w:fldCharType="end"/></w:r></w:p>`)), "field"},
		{"doctype", zipOf(t, base(t, body, entry{"word/styles.xml", xmlHead + `<!DOCTYPE x [<!ENTITY e SYSTEM "file:///etc/passwd">]><w:styles xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"/>`})), "doctype"},
		{"revision", zipOf(t, base(t, `<w:p><w:ins w:id="1" w:author="a"><w:r><w:t>x</w:t></w:r></w:ins></w:p>`)), "revision"},
		{"comment", zipOf(t, base(t, `<w:p><w:r><w:commentReference w:id="0"/></w:r></w:p>`)), "comment"},
		{"strict", zipOf(t, base(t, body, entry{"word/styles.xml", xmlHead + `<w:styles xmlns:w="http://purl.oclc.org/ooxml/wordprocessingml/main"/>`})), "strict"},
		{"not utf-8", zipOf(t, base(t, body, entry{"word/styles.xml", "<?xml version=\"1.0\" encoding=\"GBK\"?><w:styles xmlns:w=\"http://schemas.openxmlformats.org/wordprocessingml/2006/main\">\xd6\xd0</w:styles>"})), "not_utf8"},
		{"path traversal", zipOf(t, base(t, body, entry{"../evil.xml", "<x/>"})), "entry_name"},
		{"absolute path", zipOf(t, base(t, body, entry{"/etc/x.xml", "<x/>"})), "entry_name"},
		{"backslash", zipOf(t, base(t, body, entry{`word\x.xml`, "<x/>"})), "entry_name"},
		{"case duplicate", zipOf(t, base(t, body, entry{"Word/Document.xml", "<x/>"})), "duplicate_entry"},
		{"encrypted", rawZip(t, base(t, body), func(fh *zip.FileHeader) { fh.Flags |= 0x1 }), "encrypted"},
		{"compression method", rawZip(t, base(t, body), func(fh *zip.FileHeader) { fh.Method = 12 }), "compression"},
		{"declared size lies", lying.Bytes(), "corrupt"},
		{"zip bomb", zipOf(t, bomb), "zip_bomb"},
		{"too many entries", func() []byte {
			es := base(t, body)
			for i := 0; i < MaxEntries; i++ {
				es = append(es, entry{fmt.Sprintf("extra/%d.bin", i), "x"})
			}
			return zipOf(t, es)
		}(), "too_many_entries"},
		{"image too large", zipOf(t, base(t, body, entry{"word/media/image1.png", string(pngBytes(t, MaxImageSide+1, 1))})), "image_size"},
		{"fake image", zipOf(t, base(t, body, entry{"word/media/image1.png", "GIF89a"})), "image"},
		{"emf image", zipOf(t, base(t, body,
			entry{"[Content_Types].xml", ctWith(`<Default Extension="emf" ContentType="image/x-emf"/>`)},
			entry{"word/media/image2.emf", "x"},
			entry{"word/_rels/document.xml.rels", docRels(rel("rId20", relImage, "media/image2.emf", ""))})), "part_type"},
		{"chart", zipOf(t, base(t, body,
			entry{"[Content_Types].xml", ctWith(`<Override PartName="/word/charts/chart1.xml" ContentType="application/vnd.openxmlformats-officedocument.drawingml.chart+xml"/>`)},
			entry{"word/charts/chart1.xml", "<c/>"},
			entry{"word/_rels/document.xml.rels", docRels(rel("rId20", relNS+"chart", "charts/chart1.xml", ""))})), "rel_type"},
		{"missing target", zipOf(t, base(t, body, entry{"word/_rels/document.xml.rels", docRels(rel("rId20", relImage, "media/none.png", ""))})), "rel_target"},
		{"target outside", zipOf(t, base(t, body, entry{"word/_rels/document.xml.rels", docRels(rel("rId20", relImage, "../../x.png", ""))})), "rel_target"},
		{"image in theme rels", zipOf(t, base(t, body,
			entry{"word/_rels/styles.xml.rels", xmlHead + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` + rel("rId1", relImage, "media/image1.png", "") + `</Relationships>`})), "rels_not_allowed"},
		{"no content types", zipOf(t, base(t, body, entry{"[Content_Types].xml", ""})), "no_content_types"},
		{"no main document", zipOf(t, base(t, body, entry{"_rels/.rels", xmlHead + `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"/>`})), "no_main"},
	}
	for _, c := range cases {
		_, err := Parse(c.data, nil)
		if !hasCode(err, c.code) {
			t.Errorf("%s: want %s, got %v", c.name, c.code, err)
		}
	}
}

// A filled document passes the check again, and the cleaned template opens as a template.
func TestRoundTrip(t *testing.T) {
	tpl, err := Parse(zipOf(t, base(t, fullBody())), schema)
	if err != nil {
		t.Fatal(err)
	}
	b, _ := tpl.Bytes()
	tpl2, err := Parse(b, schema)
	if err != nil {
		t.Fatalf("cleaned template refused: %v", err)
	}
	out, err := tpl2.Fill(fillData(2), Options{Seal: &Image{PNG: pngBytes(t, 10, 10), Width: 10, Height: 10}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Open(out); err != nil {
		t.Fatal(err)
	}
	if ct := partOf(t, out, "[Content_Types].xml"); !strings.Contains(ct, `PartName="/word/media/smartldar_seal1.png" ContentType="image/png"`) ||
		!strings.Contains(ct, `ContentType="`+ctFontTable+`"`) {
		t.Errorf("content type of the seal: %s", ct)
	}
}

// TestWriteSamples writes filled documents for opening in Word and LibreOffice
// (DOCXTPL_SAMPLES=<dir>); see docs/design-templates.md 8.
func TestWriteSamples(t *testing.T) {
	dir := os.Getenv("DOCXTPL_SAMPLES")
	if dir == "" {
		t.Skip("DOCXTPL_SAMPLES not set")
	}
	write := func(name string, src []byte, d Data, opt Options) {
		tpl, err := Parse(src, nil)
		if err != nil {
			t.Fatal(name, err)
		}
		out, err := tpl.Fill(d, opt)
		if err != nil {
			t.Fatal(name, err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), out, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	seal := &Image{PNG: pngBytes(t, 200, 200), Width: 200, Height: 200}
	write("synthetic_filled.docx", zipOf(t, base(t, fullBody())), fillData(3), Options{Seal: seal, Provenance: "本报告由蜂元智能LDAR 生成；模板 0123456789ab"})
	write("synthetic_empty.docx", zipOf(t, base(t, fullBody())), fillData(0), Options{Provenance: "出处"})
	// Templates saved by LibreOffice and Word (made by tests/word-check.ps1) are filled too.
	files, _ := filepath.Glob(filepath.Join(dir, "tpl_*.docx"))
	for _, f := range files {
		src, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		write("filled_"+filepath.Base(f), src, fillData(3), Options{Seal: seal, Provenance: "本报告由蜂元智能LDAR 生成"})
	}
}
