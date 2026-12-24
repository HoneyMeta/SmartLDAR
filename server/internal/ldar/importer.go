package ldar

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/xuri/excelize/v2"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/params"
)

// Rule-based ledger import (表 B.1 layout or a customer's own sheet with the same column names).
// Columns are matched by header text; nothing is guessed by a model here (the AI import assistant
// is a separate, reviewed step). Material properties come only from the material table.

// ImportRow reports what happens to one sheet row.
type ImportRow struct {
	Row      int      `json:"row"`
	Action   string   `json:"action"` // create, update, unchanged, skip, error
	Code     string   `json:"code,omitempty"`
	Errors   []string `json:"errors,omitempty"`
	Warnings []string `json:"warnings,omitempty"`
}

// ImportResult is returned for both the preview and the commit.
type ImportResult struct {
	Sheet     string         `json:"sheet"`
	Columns   map[string]int `json:"columns"` // field -> column index (0-based)
	Rows      []ImportRow    `json:"rows"`
	Summary   map[string]int `json:"summary"`
	Committed bool           `json:"committed"`
	Message   string         `json:"message,omitempty"`
}

// columnDef names a field and the headers it goes by.
type columnDef struct {
	field   string
	headers []string
}

var importColumns = []columnDef{
	{"unit", []string{"装置单元名称", "装置名称", "装置单元", "装置"}},
	{"area", []string{"区域名称", "区域"}},
	{"floor", []string{"楼层", "楼层/平台", "平台"}},
	{"group", []string{"群组编号", "密封点群组编号", "群组号"}},
	{"ext", []string{"密封点扩展号", "扩展号"}},
	{"component", []string{"密封点类型", "组件类型", "类型"}},
	{"material", []string{"物料名称", "物料"}},
	{"medium", []string{"物料状态", "介质状态"}},
	{"insulated", []string{"是否保温", "保温"}},
	{"inaccessible", []string{"是否不可达", "不可达"}},
	{"reason", []string{"不可达原因"}},
	{"exempt", []string{"豁免原因", "豁免理由", "免检原因"}},
	{"evidence", []string{"豁免依据", "免检依据"}},
	{"process", []string{"工艺描述"}},
	{"locate", []string{"定位设备"}},
	{"direction", []string{"定位方位", "方位"}},
	{"distance", []string{"定位距离", "距离"}},
	{"size", []string{"公称直径", "管径"}},
	{"tag", []string{"标签号"}},
	{"removed", []string{"是否永久移除"}},
}

var parenRe = regexp.MustCompile(`[（(].*?[）)]`)

func normHeader(s string) string {
	s = parenRe.ReplaceAllString(s, "")
	s = strings.NewReplacer(" ", "", "\n", "", "\t", "", "　", "").Replace(s)
	return strings.TrimSpace(s)
}

const maxSheetRows = 100020 // 100,000 and the lines above and below the table

// sheetError passes on a message meant for the user and explains any other reading error.
func sheetError(sheet string, err error) error {
	var known *app.UserError
	if errors.As(err, &known) {
		return err
	}
	return app.Fail("file", fmt.Sprintf("工作表“%s”读不出来，文件可能已损坏", sheet))
}

// openSheet opens an uploaded workbook. A small crafted file can unpack to a huge one, so the
// unpacked size is limited; a sheet of 100,000 rows stays well below it.
func openSheet(data []byte) (*excelize.File, error) {
	f, err := excelize.OpenReader(bytes.NewReader(data), excelize.Options{UnzipSizeLimit: 300 << 20})
	if err != nil {
		return nil, app.Fail("file", "无法读取 Excel 文件（需要 .xlsx，解压后不超过 300 MB）")
	}
	return f, nil
}

// sheetRows reads a sheet row by row, at most limit rows and 200 columns, so that a crafted sheet
// cannot take up the memory. Blank rows keep their place.
func sheetRows(f *excelize.File, sheet string, limit int) ([][]string, error) {
	it, err := f.Rows(sheet)
	if err != nil {
		return nil, err
	}
	defer it.Close()
	var out [][]string
	filled := 0
	for it.Next() {
		r, err := it.Columns()
		if err != nil {
			return nil, err
		}
		if len(out) >= limit {
			return nil, app.Fail("size", "一次最多导入 10 万行")
		}
		out = append(out, r[:min(len(r), 200)])
		if len(r) > 0 {
			filled = len(out)
		}
	}
	return out[:filled], it.Error()
}

func mapColumns(header []string) map[string]int { return mapHeaders(importColumns, header) }

// mapHeaders finds the column of each field by its header text.
func mapHeaders(defs []columnDef, header []string) map[string]int {
	cols := map[string]int{}
	for _, c := range defs {
		for i, h := range header {
			n := normHeader(h)
			matched := false
			for _, want := range c.headers {
				if n == want {
					matched = true
					break
				}
			}
			if matched {
				if _, dup := cols[c.field]; !dup {
					cols[c.field] = i
				}
				break
			}
		}
	}
	return cols
}

// ImportLedger previews (commit=false) or applies (commit=true) a ledger sheet. Everything runs in one
// transaction that is rolled back for a preview or when any row has an error.
func (s *Service) ImportLedger(ctx context.Context, p *auth.Principal, ent string, data []byte, commit bool) (*ImportResult, error) {
	if !p.Can(auth.PermLedgerWrite) {
		return nil, app.ErrForbidden
	}
	if err := s.A.CheckEnterprise(ctx, p, ent); err != nil {
		return nil, err
	}
	f, err := openSheet(data)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	res := &ImportResult{Summary: map[string]int{}}
	var rows [][]string
	headerAt := -1
	for _, sh := range f.GetSheetList() {
		rs, err := sheetRows(f, sh, maxSheetRows)
		if err != nil {
			return nil, sheetError(sh, err)
		}
		for i := 0; i < len(rs) && i < 15; i++ {
			cols := mapColumns(rs[i])
			_, g := cols["group"]
			_, e := cols["ext"]
			_, u := cols["unit"]
			if g && e && u {
				res.Sheet, res.Columns, rows, headerAt = sh, cols, rs, i
				break
			}
		}
		if headerAt >= 0 {
			break
		}
	}
	if headerAt < 0 {
		return nil, app.Fail("header", "没有找到表头：需要“装置单元名称”“群组编号”“密封点扩展号”等列（参照 HJ 1230 修改单表 B.1）")
	}
	for _, need := range []string{"component", "medium"} {
		if _, ok := res.Columns[need]; !ok {
			return nil, app.Fail("header", "缺少“密封点类型”或“物料状态”列")
		}
	}
	if len(rows)-headerAt-1 > maxSheetRows-20 {
		return nil, app.Fail("size", "一次最多导入 10 万行")
	}
	sum := sha256.Sum256(data)
	errRollback := errors.New("rollback")
	err = s.A.Tx(ctx, func(tx pgx.Tx) error {
		units := map[string]string{} // name or code -> id
		ur, err := tx.Query(ctx, `SELECT id::text, code, name FROM unit WHERE enterprise_id = $1 AND NOT archived`, ent)
		if err != nil {
			return err
		}
		for ur.Next() {
			var id, code, name string
			if err := ur.Scan(&id, &code, &name); err != nil {
				ur.Close()
				return err
			}
			units[name], units[code], units[code+" "+name] = id, id, id
		}
		ur.Close()
		materials := map[string][2]string{} // name -> id, state
		mr, err := tx.Query(ctx, `SELECT id::text, name, state FROM material WHERE enterprise_id = $1`, ent)
		if err != nil {
			return err
		}
		for mr.Next() {
			var id, name, state string
			if err := mr.Scan(&id, &name, &state); err != nil {
				mr.Close()
				return err
			}
			materials[name] = [2]string{id, state}
		}
		mr.Close()
		areas, floors, groups := map[string]string{}, map[string]string{}, map[string][2]string{}
		cell := func(r []string, field string) string {
			i, ok := res.Columns[field]
			if !ok || i >= len(r) {
				return ""
			}
			return strings.TrimSpace(r[i])
		}
		for ri := headerAt + 1; ri < len(rows); ri++ {
			r := rows[ri]
			row := ImportRow{Row: ri + 1}
			fail := func(msg string) { row.Errors = append(row.Errors, msg) }
			unitName, groupCode, ext := cell(r, "unit"), cell(r, "group"), cell(r, "ext")
			if unitName == "" && groupCode == "" && ext == "" {
				continue // blank line
			}
			if rm, _ := ParseBool(cell(r, "removed")); rm {
				row.Action = "skip"
				row.Warnings = append(row.Warnings, "已永久移除的密封点不导入；移除请在系统内操作并写明原因")
				res.Rows = append(res.Rows, row)
				res.Summary["skip"]++
				continue
			}
			unitID := units[unitName]
			if unitID == "" {
				fail("装置“" + unitName + "”不存在，请先建装置")
			}
			if groupCode == "" {
				fail("缺少群组编号")
			}
			if n, err := strconv.Atoi(ext); err == nil && n >= 0 {
				ext = fmt.Sprintf("%03d", n)
			}
			if ext == "" {
				fail("缺少密封点扩展号")
			}
			comp := ParseComponent(cell(r, "component"))
			if comp == "" {
				fail("密封点类型无法识别：“" + cell(r, "component") + "”")
			}
			medium := ParseMedium(cell(r, "medium"))
			if medium == "" {
				fail("物料状态无法识别：“" + cell(r, "medium") + "”")
			}
			matID := ""
			if mn := cell(r, "material"); mn != "" {
				m, ok := materials[mn]
				switch {
				case !ok:
					fail("物料“" + mn + "”不在物料库中（TOC、甲烷质量分数只从物料库取值），请先建物料")
				case medium != "" && m[1] != medium:
					row.Warnings = append(row.Warnings, "物料库中“"+mn+"”的状态与本行物料状态不同，以本行为准")
					matID = m[0]
				default:
					matID = m[0]
				}
			}
			insulated, ok := ParseBool(cell(r, "insulated"))
			if !ok {
				fail("“是否保温”应填是或否")
			}
			inacc, ok := ParseBool(cell(r, "inaccessible"))
			if !ok {
				fail("“是否不可达”应填是或否")
			}
			reason := cell(r, "reason")
			if inacc && reason == "" {
				fail("不可达密封点须写明原因（HJ 1230 5.7）")
			}
			exempt, ok := params.ParseExemptReason(cell(r, "exempt"))
			evidence := cell(r, "evidence")
			if !ok {
				fail("豁免原因无法识别：“" + cell(r, "exempt") + "”")
			} else if exempt != "" && evidence == "" {
				fail("免予检测的密封点须写明豁免依据")
			}
			var size, dist *float64
			if v := cell(r, "size"); v != "" {
				x, err := strconv.ParseFloat(strings.TrimSuffix(strings.ToLower(v), "mm"), 64)
				if err != nil || x <= 0 {
					fail("公称直径应为正数（mm）")
				} else {
					size = &x
				}
			}
			if v := cell(r, "distance"); v != "" {
				x, err := strconv.ParseFloat(strings.TrimSuffix(strings.ToLower(v), "m"), 64)
				if err != nil || x < 0 {
					fail("定位距离应为数字（m）")
				} else {
					dist = &x
				}
			}
			if len(row.Errors) > 0 {
				row.Action = "error"
				res.Rows = append(res.Rows, row)
				res.Summary["error"]++
				continue
			}
			// Area and floor: matched by name inside the unit, created when missing.
			areaID, floorID := "", ""
			if an := cell(r, "area"); an != "" {
				key := unitID + "|" + an
				if areaID = areas[key]; areaID == "" {
					err := tx.QueryRow(ctx, `SELECT id::text FROM area WHERE unit_id = $1 AND (name = $2 OR code || ' ' || name = $2) AND NOT archived`, unitID, an).Scan(&areaID)
					if errors.Is(err, pgx.ErrNoRows) {
						areaID = app.NewID()
						if _, err := tx.Exec(ctx, `INSERT INTO area(id, enterprise_id, unit_id, code, name)
							VALUES ($1, $2, $3, lpad((SELECT coalesce(max(code::int), 0) + 1 FROM area WHERE unit_id = $3 AND code ~ '^[0-9]+$')::text, 2, '0'), $4)`,
							areaID, ent, unitID, an); err != nil {
							return err
						}
						res.Summary["area_created"]++
					} else if err != nil {
						return err
					}
					areas[key] = areaID
				}
			}
			if fn := cell(r, "floor"); fn != "" {
				key := unitID + "|" + areaID + "|" + fn
				if floorID = floors[key]; floorID == "" {
					err := tx.QueryRow(ctx, `SELECT id::text FROM floor WHERE unit_id = $1 AND coalesce(area_id::text, '') = $2 AND (name = $3 OR code || ' ' || name = $3) AND NOT archived`,
						unitID, areaID, fn).Scan(&floorID)
					if errors.Is(err, pgx.ErrNoRows) {
						floorID = app.NewID()
						if _, err := tx.Exec(ctx, `INSERT INTO floor(id, enterprise_id, unit_id, area_id, code, name)
							VALUES ($1, $2, $3, $4, lpad((SELECT coalesce(max(code::int), 0) + 1 FROM floor WHERE unit_id = $3 AND coalesce(area_id::text, '') = coalesce($4::text, '') AND code ~ '^[0-9]+$')::text, 2, '0'), $5)`,
							floorID, ent, unitID, nullable(areaID), fn); err != nil {
							return err
						}
						res.Summary["floor_created"]++
					} else if err != nil {
						return err
					}
					floors[key] = floorID
				}
			}
			gkey := unitID + "|" + groupCode
			g, known := groups[gkey]
			if !known {
				err := tx.QueryRow(ctx, `SELECT id::text, code FROM point_group WHERE unit_id = $1 AND code = $2`, unitID, groupCode).Scan(&g[0], &g[1])
				if errors.Is(err, pgx.ErrNoRows) {
					g = [2]string{app.NewID(), groupCode}
					if _, err := tx.Exec(ctx, `INSERT INTO point_group(id, enterprise_id, unit_id, area_id, floor_id, code, tag_no, locate_equipment, direction, distance_m, process_desc, material_id)
						VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12)`, g[0], ent, unitID, nullable(areaID), nullable(floorID), groupCode, cell(r, "tag"),
						cell(r, "locate"), cell(r, "direction"), dist, cell(r, "process"), nullable(matID)); err != nil {
						return err
					}
					res.Summary["group_created"]++
				} else if err != nil {
					return err
				}
				groups[gkey] = g
			}
			code := PointCode(g[1], ext, medium, comp)
			row.Code = code
			var pid, oldComp, oldMedium, oldMat, oldReason, oldExempt, oldEvidence string
			var oldSize *float64
			var oldIns, oldAcc bool
			err := tx.QueryRow(ctx, `SELECT id::text, component, medium, coalesce(material_id::text, ''), size_mm::float8, insulated, accessible, inaccessible_reason, exempt_reason, exempt_evidence
				FROM point WHERE group_id = $1 AND ext_no = $2`, g[0], ext).Scan(&pid, &oldComp, &oldMedium, &oldMat, &oldSize, &oldIns, &oldAcc, &oldReason, &oldExempt, &oldEvidence)
			if _, given := res.Columns["exempt"]; !given { // a sheet without the column leaves the exemption as it is
				exempt, evidence = oldExempt, oldEvidence
			}
			switch {
			case errors.Is(err, pgx.ErrNoRows):
				if _, err := tx.Exec(ctx, `INSERT INTO point(id, enterprise_id, unit_id, group_id, ext_no, code, component, medium, material_id, size_mm, insulated, accessible, inaccessible_reason, exempt_reason, exempt_evidence, origin)
					VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,'import')`, app.NewID(), ent, unitID, g[0], ext, code, comp, medium, nullable(matID), size, insulated, !inacc, reason, exempt, evidence); err != nil {
					return err
				}
				row.Action = "create"
			case err != nil:
				return err
			case oldComp != comp || oldMedium != medium:
				row.Action = "error"
				row.Errors = append(row.Errors, "类型或物料状态与系统台账不一致，编号会变化：请在系统内走密封点变更")
			default:
				same := oldIns == insulated && oldAcc == !inacc && oldReason == reason && oldExempt == exempt && oldEvidence == evidence && (matID == "" || oldMat == matID) &&
					(size == nil || (oldSize != nil && *oldSize == *size))
				if same {
					row.Action = "unchanged"
				} else {
					if _, err := tx.Exec(ctx, `UPDATE point SET insulated = $2, accessible = $3, inaccessible_reason = $4,
						material_id = coalesce($5::uuid, material_id), size_mm = coalesce($6, size_mm), exempt_reason = $7, exempt_evidence = $8, version = version + 1 WHERE id = $1`,
						pid, insulated, !inacc, reason, nullable(matID), size, exempt, evidence); err != nil {
						return err
					}
					row.Action = "update"
				}
			}
			res.Summary[row.Action]++
			res.Rows = append(res.Rows, row)
		}
		if res.Summary["error"] > 0 {
			res.Message = fmt.Sprintf("有 %d 行错误，改正后再导入；本次没有写入任何数据", res.Summary["error"])
			return errRollback
		}
		if !commit {
			res.Message = "预览：确认无误后再导入"
			return errRollback
		}
		return s.A.Audit(ctx, tx, p, "import", "ledger", ent, ent, map[string]any{"sha256": hex.EncodeToString(sum[:]), "sheet": res.Sheet, "summary": res.Summary})
	})
	if err != nil && !errors.Is(err, errRollback) {
		return nil, err
	}
	res.Committed = err == nil
	return res, nil
}
