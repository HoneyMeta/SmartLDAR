// Package ldar holds the LDAR domain services: ledger and numbering, marking, detection,
// repair, quality control, compliance self-check, emission accounting and tax estimate.
package ldar

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
)

// Letters of the default numbering rule (HJ 1230 5.6 type codes; material state G/L/H).
var componentLetter = map[string]string{
	"pump": "P", "compressor": "Y", "agitator": "A", "valve": "V", "relief": "R",
	"sampling": "S", "open_ended": "O", "flange": "F", "connector": "C", "other": "Q",
}

var mediumLetter = map[string]string{"gas": "G", "light_liquid": "L", "heavy_liquid": "H"}

// ComponentFromLetter maps a type letter back to a component.
func ComponentFromLetter(l string) string {
	for k, v := range componentLetter {
		if v == strings.ToUpper(l) {
			return k
		}
	}
	return ""
}

// Service is the domain service.
type Service struct {
	A *app.App
}

// GroupInput creates a point group.
type GroupInput struct {
	EnterpriseID    string   `json:"enterprise_id"`
	UnitID          string   `json:"unit_id"`
	AreaID          string   `json:"area_id"`
	FloorID         string   `json:"floor_id"`
	TagNo           string   `json:"tag_no"`
	LocateEquipment string   `json:"locate_equipment"`
	Direction       string   `json:"direction"`
	DistanceM       *float64 `json:"distance_m"`
	ProcessDesc     string   `json:"process_desc"`
	MaterialID      string   `json:"material_id"`
	PipelineID      string   `json:"pipeline_id"`
}

func nullable(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// groupPrefix builds 装置代码-区域-平台 for the group code (HJ 1230 5.9.2).
func groupPrefix(ctx context.Context, tx pgx.Tx, unitID, areaID, floorID string) (string, error) {
	var unitCode string
	if err := tx.QueryRow(ctx, `SELECT code FROM unit WHERE id = $1`, unitID).Scan(&unitCode); err != nil {
		return "", app.Fail("unit", "装置不存在")
	}
	area, floor := "00", "00"
	if areaID != "" {
		if err := tx.QueryRow(ctx, `SELECT code FROM area WHERE id = $1 AND unit_id = $2`, areaID, unitID).Scan(&area); err != nil {
			return "", app.Fail("area", "区域不属于该装置")
		}
	}
	if floorID != "" {
		if err := tx.QueryRow(ctx, `SELECT code FROM floor WHERE id = $1 AND unit_id = $2`, floorID, unitID).Scan(&floor); err != nil {
			return "", app.Fail("floor", "楼层不属于该装置")
		}
	}
	return fmt.Sprintf("%s-%s-%s", unitCode, pad(area, 2), pad(floor, 2)), nil
}

func pad(s string, n int) string {
	for len(s) < n {
		s = "0" + s
	}
	return s
}

// CreateGroup creates a group with the next group number of its unit/area/floor.
func (s *Service) CreateGroup(ctx context.Context, p *auth.Principal, in GroupInput) (string, string, error) {
	if !p.Can(auth.PermLedgerWrite) {
		return "", "", app.ErrForbidden
	}
	ent, err := s.A.EnterpriseOf(ctx, s.A.DB, p, "unit", in.UnitID)
	if err != nil {
		return "", "", err
	}
	id := app.NewID()
	var code string
	err = s.A.Tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, "group:"+in.UnitID); err != nil {
			return err
		}
		prefix, err := groupPrefix(ctx, tx, in.UnitID, in.AreaID, in.FloorID)
		if err != nil {
			return err
		}
		var max int
		_ = tx.QueryRow(ctx, `SELECT coalesce(max(substring(code from '([0-9]{4})$')::int), 0) FROM point_group WHERE unit_id = $1 AND code LIKE $2`,
			in.UnitID, prefix+"-%").Scan(&max)
		code = fmt.Sprintf("%s-%04d", prefix, max+1)
		for _, ref := range []struct{ table, id string }{{"material", in.MaterialID}, {"pipeline", in.PipelineID}} {
			if ref.id == "" {
				continue
			}
			var e string
			if err := tx.QueryRow(ctx, `SELECT enterprise_id::text FROM `+ref.table+` WHERE id = $1`, ref.id).Scan(&e); err != nil || e != ent {
				return app.Fail(ref.table, "引用的记录不属于该企业")
			}
		}
		_, err = tx.Exec(ctx, `INSERT INTO point_group(id, enterprise_id, unit_id, area_id, floor_id, code, tag_no, locate_equipment, direction, distance_m, process_desc, material_id, pipeline_id)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13)`,
			id, ent, in.UnitID, nullable(in.AreaID), nullable(in.FloorID), code, in.TagNo, in.LocateEquipment, in.Direction, in.DistanceM, in.ProcessDesc, nullable(in.MaterialID), nullable(in.PipelineID))
		if err != nil {
			return err
		}
		return s.A.Audit(ctx, tx, p, "create", "point_group", id, ent, in)
	})
	return id, code, err
}

// PointSpec is one seal point to create or update from the marking editor or an import.
type PointSpec struct {
	ID         string   `json:"id"`
	Component  string   `json:"component"`
	Medium     string   `json:"medium"`
	MaterialID string   `json:"material_id"`
	SizeMM     *float64 `json:"size_mm"`
	Insulated  bool     `json:"insulated"`
	Accessible *bool    `json:"accessible"`
	Reason     string   `json:"inaccessible_reason"`
	X          *float64 `json:"x"`
	Y          *float64 `json:"y"`
	LabelX     *float64 `json:"label_x"`
	LabelY     *float64 `json:"label_y"`
	Origin     string   `json:"origin"`
	ExtNo      string   `json:"ext_no"` // only for imports that carry their own numbers
	AIRef      string   `json:"ai_ref"` // id of the AI suggestion this point was confirmed from

	labelsGiven bool // label_x or label_y present in the request (null means "automatic")
}

// UnmarshalJSON records whether the label position was sent: a client that only moves points
// (the mobile app) leaves label positions as they are.
func (sp *PointSpec) UnmarshalJSON(b []byte) error {
	type plain PointSpec
	if err := json.Unmarshal(b, (*plain)(sp)); err != nil {
		return err
	}
	var keys map[string]json.RawMessage
	if err := json.Unmarshal(b, &keys); err != nil {
		return err
	}
	_, lx := keys["label_x"]
	_, ly := keys["label_y"]
	sp.labelsGiven = lx || ly
	return nil
}

func validCoord(v *float64) bool { return v == nil || (*v >= 0 && *v <= 1) }

// PointCode builds the full point code of the default rule: 群组编号-扩展号 + 物料状态字母 + 类型字母.
func PointCode(groupCode, ext, medium, component string) string {
	return groupCode + "-" + ext + mediumLetter[medium] + componentLetter[component]
}

// SaveMarking creates, moves and removes points of a group from the marking editor in one
// transaction. Removed points are never deleted: they are marked removed with a reason.
type SaveMarking struct {
	PhotoID string      `json:"photo_id"`
	Points  []PointSpec `json:"points"`
	Removed []string    `json:"removed"`
	Reason  string      `json:"reason"`
}

// MarkingResult lists the codes assigned.
type MarkingResult struct {
	Created []map[string]string `json:"created"`
	Updated int                 `json:"updated"`
	Removed int                 `json:"removed"`
}

// SavePoints applies a marking save to a group.
func (s *Service) SavePoints(ctx context.Context, p *auth.Principal, groupID string, in SaveMarking) (*MarkingResult, error) {
	if !p.Can(auth.PermLedgerWrite) {
		return nil, app.ErrForbidden
	}
	ent, err := s.A.EnterpriseOf(ctx, s.A.DB, p, "point_group", groupID)
	if err != nil {
		return nil, err
	}
	res := &MarkingResult{Created: []map[string]string{}}
	err = s.A.Tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, "points:"+groupID); err != nil {
			return err
		}
		var unitID, gcode string
		var gmat *string
		if err := tx.QueryRow(ctx, `SELECT unit_id::text, code, material_id::text FROM point_group WHERE id = $1`, groupID).Scan(&unitID, &gcode, &gmat); err != nil {
			return err
		}
		if in.PhotoID != "" {
			var g string
			if err := tx.QueryRow(ctx, `SELECT group_id::text FROM group_photo WHERE id = $1`, in.PhotoID).Scan(&g); err != nil || g != groupID {
				return app.Fail("photo", "照片不属于该群组")
			}
		}
		var maxExt int
		_ = tx.QueryRow(ctx, `SELECT coalesce(max(substring(ext_no from '^([0-9]+)')::int), 0) FROM point WHERE group_id = $1`, groupID).Scan(&maxExt)
		for _, sp := range in.Points {
			if !validCoord(sp.X) || !validCoord(sp.Y) || !validCoord(sp.LabelX) || !validCoord(sp.LabelY) {
				return app.Fail("coord", "坐标须在 0～1 之间（相对原图）")
			}
			if sp.ID != "" {
				var g string
				var removed bool
				if err := tx.QueryRow(ctx, `SELECT group_id::text, removed FROM point WHERE id = $1`, sp.ID).Scan(&g, &removed); err != nil || g != groupID {
					return app.Fail("point", "密封点不属于该群组")
				}
				if removed {
					continue
				}
				// Position only; attribute changes go through the generic edit with audit.
				_, err := tx.Exec(ctx, `UPDATE point SET x = $2, y = $3, label_x = CASE WHEN $7 THEN $4 ELSE label_x END, label_y = CASE WHEN $7 THEN $5 ELSE label_y END,
					photo_id = coalesce($6::uuid, photo_id), version = version + 1 WHERE id = $1`,
					sp.ID, sp.X, sp.Y, sp.LabelX, sp.LabelY, nullable(in.PhotoID), sp.labelsGiven)
				if err != nil {
					return err
				}
				res.Updated++
				continue
			}
			if componentLetter[sp.Component] == "" || mediumLetter[sp.Medium] == "" {
				return app.Fail("component", "密封点类型或物料状态无效")
			}
			ext := sp.ExtNo
			if ext == "" {
				maxExt++
				ext = fmt.Sprintf("%03d", maxExt)
			} else if n, err := strconv.Atoi(ext); err == nil && n > maxExt {
				maxExt = n
			}
			id := app.NewID()
			code := PointCode(gcode, ext, sp.Medium, sp.Component)
			mat := nullable(sp.MaterialID)
			if mat == nil && gmat != nil {
				mat = *gmat
			}
			accessible := true
			if sp.Accessible != nil {
				accessible = *sp.Accessible
			}
			if !accessible && strings.TrimSpace(sp.Reason) == "" {
				return app.Fail("inaccessible_reason", "不可达密封点须写明原因（HJ 1230 5.7）")
			}
			origin := sp.Origin
			if origin != "ai" && origin != "import" {
				origin = "manual"
			}
			_, err := tx.Exec(ctx, `INSERT INTO point(id, enterprise_id, unit_id, group_id, ext_no, code, component, medium, material_id, size_mm, insulated, accessible, inaccessible_reason, photo_id, x, y, label_x, label_y, origin)
				VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19)`,
				id, ent, unitID, groupID, ext, code, sp.Component, sp.Medium, mat, sp.SizeMM, sp.Insulated, accessible, sp.Reason, nullable(in.PhotoID), sp.X, sp.Y, sp.LabelX, sp.LabelY, origin)
			if err != nil {
				if strings.Contains(err.Error(), "duplicate key") {
					return app.Fail("ext_no", "扩展号重复："+ext)
				}
				return err
			}
			res.Created = append(res.Created, map[string]string{"id": id, "code": code, "ai_ref": sp.AIRef})
		}
		for _, id := range in.Removed {
			if strings.TrimSpace(in.Reason) == "" {
				return app.Fail("reason", "移除密封点须填写原因")
			}
			tag, err := tx.Exec(ctx, `UPDATE point SET removed = true, removed_on = $3, removed_reason = $4, version = version + 1 WHERE id = $1 AND group_id = $2 AND NOT removed`,
				id, groupID, s.A.Now().In(s.A.Loc).Format("2006-01-02"), in.Reason)
			if err != nil {
				return err
			}
			res.Removed += int(tag.RowsAffected())
		}
		return s.A.Audit(ctx, tx, p, "marking", "point_group", groupID, ent, map[string]any{"photo": in.PhotoID, "created": res.Created, "updated": res.Updated, "removed": in.Removed, "reason": in.Reason})
	})
	if err == nil {
		s.settleMarkingDrafts(ctx, p, ent, in.PhotoID, in.Points)
	}
	return res, err
}

// AddPhoto registers an uploaded photo as a new version of a group's photo archive.
// A client may send its own photo id (UUID) so that a retried upload does not create another
// version: the same id on the same group returns the existing photo with duplicate = true.
func (s *Service) AddPhoto(ctx context.Context, p *auth.Principal, groupID, photoID, sha, kind string, takenAt *time.Time, deviceID, scopeNote string) (string, int, bool, error) {
	if !p.Can(auth.PermLedgerWrite) {
		return "", 0, false, app.ErrForbidden
	}
	ent, err := s.A.EnterpriseOf(ctx, s.A.DB, p, "point_group", groupID)
	if err != nil {
		return "", 0, false, err
	}
	if kind != "detail" {
		kind = "overview"
	}
	if !s.A.Files.Readable(ctx, sha, p.OrgID) {
		return "", 0, false, app.Fail("file", "照片文件不存在，请先上传")
	}
	id, err := clientID(photoID)
	if err != nil {
		return "", 0, false, err
	}
	var version int
	if photoID != "" {
		var g string
		err := s.A.DB.QueryRow(ctx, `SELECT group_id::text, version FROM group_photo WHERE id = $1`, id).Scan(&g, &version)
		if err == nil {
			if g != groupID {
				return "", 0, false, app.Fail("id", "记录 ID 已被其他群组的照片使用")
			}
			return id, version, true, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return "", 0, false, err
		}
	}
	err = s.A.Tx(ctx, func(tx pgx.Tx) error {
		if err := tx.QueryRow(ctx, `SELECT coalesce(max(version), 0) + 1 FROM group_photo WHERE group_id = $1`, groupID).Scan(&version); err != nil {
			return err
		}
		if kind == "overview" {
			if _, err := tx.Exec(ctx, `UPDATE group_photo SET status = 'retired' WHERE group_id = $1 AND kind = 'overview' AND status = 'active'`, groupID); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `INSERT INTO group_photo(id, enterprise_id, group_id, file_sha256, version, kind, taken_at, taken_by, device_id, scope_note)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`, id, ent, groupID, sha, version, kind, takenAt, p.UserID, deviceID, scopeNote)
		if err != nil {
			return err
		}
		return s.A.Audit(ctx, tx, p, "photo", "point_group", groupID, ent, map[string]any{"photo": id, "sha256": sha, "version": version, "kind": kind})
	})
	return id, version, false, err
}

// GroupDetail returns a group with its photos and points.
func (s *Service) GroupDetail(ctx context.Context, p *auth.Principal, groupID string) (map[string]any, error) {
	if !p.Can(auth.PermLedgerRead) {
		return nil, app.ErrForbidden
	}
	if _, err := s.A.EnterpriseOf(ctx, s.A.DB, p, "point_group", groupID); err != nil {
		return nil, err
	}
	var g json.RawMessage
	err := s.A.DB.QueryRow(ctx, `SELECT to_jsonb(g) || jsonb_build_object(
			'unit', (SELECT jsonb_build_object('id', u.id, 'code', u.code, 'name', u.name, 'standard', u.standard) FROM unit u WHERE u.id = g.unit_id),
			'area', (SELECT a.name FROM area a WHERE a.id = g.area_id),
			'floor', (SELECT f.name FROM floor f WHERE f.id = g.floor_id),
			'material', (SELECT m.name FROM material m WHERE m.id = g.material_id))
		FROM point_group g WHERE g.id = $1`, groupID).Scan(&g)
	if err != nil {
		return nil, err
	}
	photos, err := jsonRows(ctx, s.A.DB, `SELECT to_jsonb(ph) || jsonb_build_object('width', f.width, 'height', f.height)
		FROM group_photo ph JOIN stored_file f ON f.sha256 = ph.file_sha256 WHERE ph.group_id = $1 ORDER BY ph.version DESC`, groupID)
	if err != nil {
		return nil, err
	}
	points, err := jsonRows(ctx, s.A.DB, `SELECT to_jsonb(pt) || jsonb_build_object('material', (SELECT m.name FROM material m WHERE m.id = pt.material_id))
		FROM point pt WHERE pt.group_id = $1 ORDER BY pt.ext_no`, groupID)
	if err != nil {
		return nil, err
	}
	var openLeaks []string
	rows, err := s.A.DB.Query(ctx, `SELECT DISTINCT r.point_id::text FROM repair r JOIN point pt ON pt.id = r.point_id
		WHERE pt.group_id = $1 AND r.status IN ('open', 'attempted', 'delayed')`, groupID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			return nil, err
		}
		openLeaks = append(openLeaks, id)
	}
	rows.Close()
	if openLeaks == nil {
		openLeaks = []string{}
	}
	cycles, err := s.groupCycles(ctx, groupID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"group": g, "photos": photos, "points": points, "open_leaks": openLeaks, "cycles": cycles}, nil
}

// PointCycle is the detection interval of a point and when its next detection is due.
type PointCycle struct {
	Months   int    `json:"months"`             // regular interval
	Longer   int    `json:"longer,omitempty"`   // interval after enough clean cycles, if a standard has one
	After    int    `json:"after,omitempty"`    // clean cycles it takes
	Clean    int    `json:"clean"`              // consecutive clean cycles up to now
	Extended bool   `json:"extended,omitempty"` // the longer interval applies now
	Last     string `json:"last,omitempty"`     // day of the last periodic detection
	Due      string `json:"due,omitempty"`      // last day for the next one
	Overdue  bool   `json:"overdue,omitempty"`
	Ref      string `json:"ref"`
}

// groupCycles gives the detection cycle of the points of a group that need detection.
func (s *Service) groupCycles(ctx context.Context, groupID string) (map[string]PointCycle, error) {
	out := map[string]PointCycle{}
	var std, ent, unit string
	if err := s.A.DB.QueryRow(ctx, `SELECT ldar_std(u.standard, e.local_standards), e.id::text, u.id::text
		FROM point_group g JOIN unit u ON u.id = g.unit_id JOIN enterprise e ON e.id = u.enterprise_id WHERE g.id = $1`, groupID).Scan(&std, &ent, &unit); err != nil {
		return nil, err
	}
	type pt struct {
		id, comp, medium string
		since            time.Time
	}
	var pts []pt
	var ids []string
	if err := s.each(ctx, `SELECT id::text, component, medium, coalesce(in_service_from::timestamptz, created_at), exempt_reason
		FROM point WHERE group_id = $1 AND NOT removed AND controlled AND accessible`, []any{groupID}, func(rows pgx.Rows) error {
		var x pt
		var exempt string
		if err := rows.Scan(&x.id, &x.comp, &x.medium, &x.since, &exempt); err != nil {
			return err
		}
		if exempt != "" {
			if _, err := s.A.Params.Exemption(std, exempt, x.comp, x.medium); err == nil {
				return nil
			}
		}
		pts, ids = append(pts, x), append(ids, x.id)
		return nil
	}); err != nil || len(pts) == 0 {
		return out, err
	}
	now := s.A.Now()
	evid, err := readEvidence(ctx, s.A.DB, s.A.Loc, ent, now)
	if err != nil {
		return nil, err
	}
	history, err := cycleHistory(ctx, s.A.DB, evid, ent, ids, now)
	if err != nil {
		return nil, err
	}
	windows, err := readIdleTimes(ctx, s.A.DB, ent, now)
	if err != nil {
		return nil, err
	}
	basis := s.frequencyBasis(ctx, s.A.DB, ent)
	allow, err := s.frequencyExtension(ctx, s.A.DB, ent)
	if err != nil {
		return nil, err
	}
	for _, x := range pts {
		rule, longer, err := s.ruleOf(std, x.comp, x.medium, basis, allow)
		if err != nil {
			continue // the standard has no interval for it
		}
		v := followCycles(history[uuid.MustParse(x.id)], rule, now, x.since, x.since, now, windows.of(x.id, groupID, unit), s.A.Loc)
		c := PointCycle{Months: rule.months, Longer: rule.longer, After: rule.after, Clean: v.cleanCycles, Extended: v.extended, Ref: longer.Ref}
		if !v.last.IsZero() {
			c.Last = v.last.In(s.A.Loc).Format("2006-01-02")
			c.Due = v.due.In(s.A.Loc).AddDate(0, 0, -1).Format("2006-01-02")
			c.Overdue = !now.Before(v.due)
		}
		out[x.id] = c
	}
	return out, nil
}

type querier interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

func jsonRows(ctx context.Context, q querier, sql string, args ...any) ([]json.RawMessage, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []json.RawMessage{}
	for rows.Next() {
		var b json.RawMessage
		if err := rows.Scan(&b); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// UnitStats returns point counts and the inaccessible ratio of a unit (HJ 1230 5.7.3).
func (s *Service) UnitStats(ctx context.Context, p *auth.Principal, unitID string) (map[string]any, error) {
	if _, err := s.A.EnterpriseOf(ctx, s.A.DB, p, "unit", unitID); err != nil {
		return nil, err
	}
	var total, inacc, exempt, groups int
	err := s.A.DB.QueryRow(ctx, `SELECT count(*) FILTER (WHERE NOT removed AND controlled), count(*) FILTER (WHERE NOT removed AND controlled AND NOT accessible),
		count(*) FILTER (WHERE NOT removed AND controlled AND exempt_reason <> ''),
		(SELECT count(*) FROM point_group WHERE unit_id = $1 AND NOT archived) FROM point WHERE unit_id = $1`, unitID).Scan(&total, &inacc, &exempt, &groups)
	if err != nil {
		return nil, err
	}
	ratio := 0.0
	if total > 0 {
		ratio = float64(inacc) / float64(total)
	}
	byType, err := jsonRows(ctx, s.A.DB, `SELECT jsonb_build_object('component', component, 'medium', medium, 'count', count(*))
		FROM point WHERE unit_id = $1 AND NOT removed AND controlled GROUP BY component, medium ORDER BY component, medium`, unitID)
	if err != nil {
		return nil, err
	}
	return map[string]any{"points": total, "inaccessible": inacc, "exempt": exempt, "inaccessible_ratio": ratio, "groups": groups, "by_type": byType,
		"ratio_limit": 0.03, "ratio_ref": "HJ 1230 5.7.3（新、改、扩建装置不宜超过 3%）"}, nil
}

// ErrNoRows reports pgx.ErrNoRows.
func ErrNoRows(err error) bool { return errors.Is(err, pgx.ErrNoRows) }
