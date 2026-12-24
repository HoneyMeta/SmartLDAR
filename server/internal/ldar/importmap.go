package ldar

import (
	"bytes"
	"fmt"
	"slices"
	"strings"

	"github.com/xuri/excelize/v2"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
)

// Converting a customer's own ledger sheet into the 表 B.1 layout. Which column is which comes
// from a reviewed mapping (suggested by the AI import assistant or picked by hand); the
// conversion itself is mechanical: cell values are copied, only category values (type, state,
// yes/no) are translated through the mapping. The result goes through the normal import
// preview, so every row is still validated before anything is written.

// ImportField is a target column of the ledger import.
type ImportField struct {
	Field    string `json:"field"`
	Name     string `json:"name"`
	Required bool   `json:"required"`
	Kind     string `json:"kind"` // text, component, medium, bool
}

// ImportFields lists the target columns in 表 B.1 order.
func ImportFields() []ImportField {
	req := map[string]bool{"unit": true, "group": true, "ext": true, "component": true, "medium": true}
	kind := map[string]string{"component": "component", "medium": "medium", "insulated": "bool", "inaccessible": "bool", "removed": "bool"}
	out := make([]ImportField, 0, len(importColumns))
	for _, c := range importColumns {
		k := kind[c.field]
		if k == "" {
			k = "text"
		}
		out = append(out, ImportField{Field: c.field, Name: c.headers[0], Required: req[c.field], Kind: k})
	}
	return out
}

// SheetSample is what the mapping assistant sees of a workbook.
type SheetSample struct {
	Sheet     string           `json:"sheet"`
	HeaderRow int              `json:"header_row"` // 0-based
	Headers   []string         `json:"headers"`
	Samples   [][]string       `json:"samples"`
	Values    map[int][]string `json:"values"` // distinct values of columns with few of them
	Rows      int              `json:"rows"`
	Exact     map[string]int   `json:"exact"` // columns whose header already matches
}

// SampleSheet picks the sheet and header row that look like a ledger and samples them.
func SampleSheet(data []byte) (*SheetSample, error) {
	f, err := openSheet(data)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var best *SheetSample
	bestScore := 0
	var bestRows [][]string
	var readErr error
	for _, sh := range f.GetSheetList() {
		rows, err := sheetRows(f, sh, maxSheetRows)
		if err != nil && readErr == nil {
			readErr = sheetError(sh, err)
		}
		if err != nil || len(rows) < 2 {
			continue
		}
		for i := 0; i < len(rows) && i < 15; i++ {
			n := 0
			for _, c := range rows[i] {
				if c = strings.TrimSpace(c); c != "" && !isNumber(c) {
					n++
				}
			}
			score := n*10 + min(len(rows)-i, 1000)/50
			if n >= 3 && score > bestScore {
				bestScore, bestRows = score, rows
				best = &SheetSample{Sheet: sh, HeaderRow: i, Headers: rows[i], Rows: len(rows) - i - 1}
			}
		}
	}
	if best == nil && readErr != nil {
		return nil, readErr
	}
	if best == nil {
		return nil, app.Fail("header", "没有找到像表头的行（前 15 行里至少要有 3 个文字列）")
	}
	rows := bestRows
	for j := range best.Headers {
		best.Headers[j] = strings.TrimSpace(strings.ReplaceAll(best.Headers[j], "\n", ""))
	}
	distinct := map[int]map[string]bool{}
	for _, r := range rows[best.HeaderRow+1:] {
		if isEmptyRow(r) {
			continue
		}
		if len(best.Samples) < 3 {
			best.Samples = append(best.Samples, r)
		}
		for j, c := range r {
			c = strings.TrimSpace(c)
			if c == "" || j >= len(best.Headers) {
				continue
			}
			if distinct[j] == nil {
				distinct[j] = map[string]bool{}
			}
			if len(distinct[j]) <= 30 {
				distinct[j][c] = true
			}
		}
	}
	best.Values = map[int][]string{}
	for j, set := range distinct {
		if len(set) <= 30 {
			for v := range set {
				best.Values[j] = append(best.Values[j], v)
			}
		}
	}
	best.Exact = mapColumns(best.Headers)
	return best, nil
}

func isNumber(s string) bool {
	for _, r := range s {
		if (r < '0' || r > '9') && r != '.' && r != '-' {
			return false
		}
	}
	return s != ""
}

func isEmptyRow(r []string) bool {
	for _, c := range r {
		if strings.TrimSpace(c) != "" {
			return false
		}
	}
	return true
}

// ColumnMapping says which source column feeds which target field, and how category values
// translate.
type ColumnMapping struct {
	Sheet     string                       `json:"sheet"`
	HeaderRow int                          `json:"header_row"`
	Columns   map[string]int               `json:"columns"`
	Values    map[string]map[string]string `json:"values"` // field -> source value -> code (component/medium) or 是/否
}

// Validate checks a mapping against a sample.
func (m *ColumnMapping) Validate(s *SheetSample) []string {
	missing := []string{}
	if m.Columns == nil {
		m.Columns = map[string]int{}
	}
	if m.Values == nil {
		m.Values = map[string]map[string]string{}
	}
	used := map[int]string{}
	fields := map[string]ImportField{}
	for _, f := range ImportFields() {
		fields[f.Field] = f
	}
	for k := range m.Columns {
		if _, ok := fields[k]; !ok {
			delete(m.Columns, k)
		}
	}
	for _, f := range ImportFields() { // in 表 B.1 order, so the earlier field keeps a shared column
		j, ok := m.Columns[f.Field]
		if !ok {
			continue
		}
		if _, dup := used[j]; dup || j < 0 || j >= len(s.Headers) {
			delete(m.Columns, f.Field)
			continue
		}
		used[j] = f.Field
	}
	for _, f := range ImportFields() {
		if _, ok := m.Columns[f.Field]; f.Required && !ok {
			missing = append(missing, f.Name)
		}
	}
	for field, vals := range m.Values {
		for v, code := range vals {
			switch fields[field].Kind {
			case "component":
				if code != "" && ParseComponent(code) == "" {
					vals[v] = ""
				}
			case "medium":
				if code != "" && ParseMedium(code) == "" {
					vals[v] = ""
				}
			case "bool":
				if _, ok := ParseBool(code); !ok {
					vals[v] = ""
				}
			default:
				delete(m.Values, field)
			}
		}
	}
	return missing
}

// ConvertLedger writes the mapped rows into a workbook with the 表 B.1 headers.
func ConvertLedger(data []byte, m ColumnMapping) ([]byte, int, error) {
	f, err := openSheet(data)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()
	rows, err := sheetRows(f, m.Sheet, maxSheetRows)
	if err != nil && slices.Contains(f.GetSheetList(), m.Sheet) {
		return nil, 0, sheetError(m.Sheet, err)
	}
	if err != nil || m.HeaderRow < 0 || m.HeaderRow >= len(rows) {
		return nil, 0, app.Fail("mapping", "工作表或表头行不存在")
	}
	out := excelize.NewFile()
	defer out.Close()
	const sh = "表B.1"
	_ = out.SetSheetName("Sheet1", sh)
	fields := ImportFields()
	for i, fd := range fields {
		cell, _ := excelize.CoordinatesToCellName(i+1, 1)
		_ = out.SetCellValue(sh, cell, fd.Name)
	}
	n := 0
	for _, r := range rows[m.HeaderRow+1:] {
		if isEmptyRow(r) {
			continue
		}
		n++
		for i, fd := range fields {
			j, ok := m.Columns[fd.Field]
			if !ok || j >= len(r) {
				continue
			}
			v := strings.TrimSpace(r[j])
			if code, ok := m.Values[fd.Field][v]; ok && code != "" {
				switch fd.Kind {
				case "component":
					v = ComponentName(ParseComponent(code))
				case "medium":
					v = MediumName(ParseMedium(code))
				case "bool":
					b, _ := ParseBool(code)
					v = map[bool]string{true: "是", false: "否"}[b]
				}
			}
			cell, _ := excelize.CoordinatesToCellName(i+1, n+1)
			_ = out.SetCellValue(sh, cell, v)
		}
	}
	if n == 0 {
		return nil, 0, app.Fail("mapping", "表头下面没有数据行")
	}
	var buf bytes.Buffer
	if err := out.Write(&buf); err != nil {
		return nil, 0, fmt.Errorf("write workbook: %w", err)
	}
	return buf.Bytes(), n, nil
}
