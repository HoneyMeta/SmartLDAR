package ldar

import (
	"context"
	"crypto/ed25519"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/params"
)

// Mobile terminals: device keys, signed uploads and offline task bundles (docs/mobile-api.md).

// RegisterDevice binds a terminal's Ed25519 public key to the current user. Registering the same
// id with the same key again is a no-op; a different key or another user's device is refused.
func (s *Service) RegisterDevice(ctx context.Context, p *auth.Principal, id, name, publicKey string) error {
	id = strings.TrimSpace(id)
	if id == "" || len(id) > 64 {
		return app.Fail("id", "设备 ID 无效")
	}
	pk, err := base64.StdEncoding.DecodeString(publicKey)
	if err != nil || len(pk) != ed25519.PublicKeySize {
		return app.Fail("public_key", "公钥应为 32 字节 Ed25519 公钥的 base64")
	}
	var user, key string
	var revoked bool
	err = s.A.DB.QueryRow(ctx, `SELECT user_id::text, public_key, revoked FROM device WHERE id = $1`, id).Scan(&user, &key, &revoked)
	switch {
	case err == nil:
		if user != p.UserID || key != publicKey {
			return app.Fail("device_conflict", "该设备 ID 已登记为其他用户或其他密钥")
		}
		if revoked {
			return app.Fail("device_revoked", "该设备已被吊销")
		}
		_, err = s.A.DB.Exec(ctx, `UPDATE device SET last_seen_at = now(), name = $2 WHERE id = $1`, id, name)
		return err
	case !errors.Is(err, pgx.ErrNoRows):
		return err
	}
	return s.A.Tx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `INSERT INTO device(id, org_id, user_id, name, public_key, last_seen_at) VALUES ($1, $2, $3, $4, $5, now())`,
			id, p.OrgID, p.UserID, name, publicKey); err != nil {
			return err
		}
		return s.A.Audit(ctx, tx, p, "register", "device", id, "", map[string]any{"name": name, "public_key": publicKey})
	})
}

// RevokeDevice stops accepting signed records from a terminal.
func (s *Service) RevokeDevice(ctx context.Context, p *auth.Principal, id, reason string) error {
	if !p.Can(auth.PermAdminUsers) {
		return app.ErrForbidden
	}
	if strings.TrimSpace(reason) == "" {
		return app.Fail("reason", "须写明吊销原因")
	}
	return s.A.Tx(ctx, func(tx pgx.Tx) error {
		tag, err := tx.Exec(ctx, `UPDATE device SET revoked = true WHERE id = $1 AND org_id = $2 AND NOT revoked`, id, p.OrgID)
		if err != nil {
			return err
		}
		if tag.RowsAffected() == 0 {
			return app.ErrNotFound
		}
		return s.A.Audit(ctx, tx, p, "revoke", "device", id, "", map[string]any{"reason": reason})
	})
}

// Devices lists the organization's terminals.
func (s *Service) Devices(ctx context.Context, p *auth.Principal) ([]json.RawMessage, error) {
	if !p.Can(auth.PermAdminUsers) {
		return nil, app.ErrForbidden
	}
	return jsonRows(ctx, s.A.DB, `SELECT jsonb_build_object('id', d.id, 'name', d.name, 'user', u.display_name, 'username', u.username,
			'registered_at', d.registered_at, 'last_seen_at', d.last_seen_at, 'revoked', d.revoked,
			'records', (SELECT count(*) FROM detection t WHERE t.device_id = d.id AND t.device_verified))
		FROM device d JOIN app_user u ON u.id = d.user_id WHERE d.org_id = $1 ORDER BY d.registered_at DESC`, p.OrgID)
}

type signedEnvelope struct {
	Signed    *string `json:"signed"`
	DeviceID  string  `json:"device_id"`
	DeviceSig string  `json:"device_sig"`
}

// DecodeDetections turns the raw upload items into inputs. A signed item is verified against the
// registered device key and its payload becomes the record; a failure rejects only that item.
func (s *Service) DecodeDetections(ctx context.Context, p *auth.Principal, raws []json.RawMessage) []DetectionInput {
	out := make([]DetectionInput, 0, len(raws))
	for _, raw := range raws {
		var env signedEnvelope
		_ = json.Unmarshal(raw, &env)
		if env.Signed == nil {
			var in DetectionInput
			if err := json.Unmarshal(raw, &in); err != nil {
				in.preErr = app.Fail("bad_json", "记录格式错误")
			}
			in.DeviceSig = "" // a detached signature cannot be checked without the signed bytes
			out = append(out, in)
			continue
		}
		in, err := s.verifySigned(ctx, p, env)
		if err != nil {
			in.preErr = err
		}
		out = append(out, in)
	}
	return out
}

func (s *Service) verifySigned(ctx context.Context, p *auth.Principal, env signedEnvelope) (DetectionInput, error) {
	var in DetectionInput
	if err := json.Unmarshal([]byte(*env.Signed), &in); err != nil {
		return in, app.Fail("bad_json", "签名内容不是有效的记录")
	}
	var user, key string
	var revoked bool
	if err := s.A.DB.QueryRow(ctx, `SELECT user_id::text, public_key, revoked FROM device WHERE id = $1`, env.DeviceID).Scan(&user, &key, &revoked); err != nil {
		return in, app.Fail("device_unknown", "设备未登记")
	}
	if revoked {
		return in, app.Fail("device_revoked", "设备已被吊销，记录不予接收")
	}
	if user != p.UserID {
		return in, app.Fail("device_user", "设备不属于当前用户")
	}
	pk, _ := base64.StdEncoding.DecodeString(key)
	sig, err := base64.StdEncoding.DecodeString(env.DeviceSig)
	if err != nil || len(sig) != ed25519.SignatureSize || len(pk) != ed25519.PublicKeySize || !ed25519.Verify(pk, []byte(*env.Signed), sig) {
		return in, app.Fail("bad_signature", "设备签名校验失败")
	}
	in.DeviceID = env.DeviceID
	in.DeviceSig = env.DeviceSig
	in.verified = true
	_, _ = s.A.DB.Exec(ctx, `UPDATE device SET last_seen_at = now() WHERE id = $1`, env.DeviceID)
	return in, nil
}

// TaskBundle returns everything a terminal needs to work a task offline.
func (s *Service) TaskBundle(ctx context.Context, p *auth.Principal, taskID string) (map[string]any, error) {
	if !p.Can(auth.PermDetectRead) {
		return nil, app.ErrForbidden
	}
	ent, err := s.A.EnterpriseOf(ctx, s.A.DB, p, "detect_task", taskID)
	if err != nil {
		return nil, err
	}
	var task json.RawMessage
	if err := s.A.DB.QueryRow(ctx, `SELECT to_jsonb(t) || jsonb_build_object('enterprise', e.name, 'unit', coalesce(u.code || ' ' || u.name, ''), 'plan', pl.name)
		FROM detect_task t JOIN enterprise e ON e.id = t.enterprise_id JOIN detect_plan pl ON pl.id = t.plan_id LEFT JOIN unit u ON u.id = t.unit_id
		WHERE t.id = $1`, taskID).Scan(&task); err != nil {
		return nil, err
	}
	rows, err := s.TaskPoints(ctx, p, taskID)
	if err != nil {
		return nil, err
	}
	// Leak definition per point: a hint for the terminal; the server judges every upload again.
	var keyRegion bool
	if err := s.A.DB.QueryRow(ctx, `SELECT key_region FROM enterprise WHERE id = $1`, ent).Scan(&keyRegion); err != nil {
		return nil, err
	}
	stdOf := map[string]string{}
	flagsOf := map[string][]string{}
	srows, err := s.A.DB.Query(ctx, `SELECT tp.point_id::text, ldar_std(u.standard, e.local_standards), pt.special, coalesce(m.low_hap, false)
		FROM task_point tp JOIN point pt ON pt.id = tp.point_id JOIN unit u ON u.id = pt.unit_id JOIN enterprise e ON e.id = pt.enterprise_id
		LEFT JOIN material m ON m.id = pt.material_id WHERE tp.task_id = $1`, taskID)
	if err != nil {
		return nil, err
	}
	for srows.Next() {
		var id, std, special string
		var lowHAP bool
		if err := srows.Scan(&id, &std, &special, &lowHAP); err != nil {
			srows.Close()
			return nil, err
		}
		stdOf[id] = std
		flagsOf[id] = params.PointFlags(special, lowHAP)
	}
	srows.Close()
	points := make([]map[string]any, 0, len(rows))
	groups := map[string]bool{}
	for _, r := range rows {
		var m map[string]any
		if err := json.Unmarshal(r, &m); err != nil {
			return nil, err
		}
		id, _ := m["point_id"].(string)
		medium, _ := m["medium"].(string)
		component, _ := m["component"].(string)
		if th, err := s.A.Params.LeakFor(stdOf[id], keyRegion, medium, component, flagsOf[id]...); err == nil {
			th = s.applyOverride(ctx, ent, stdOf[id], medium, th)
			m["threshold"] = th.Value
			m["threshold_ref"] = th.Ref.String()
		}
		if g, ok := m["group_id"].(string); ok {
			groups[g] = true
		}
		points = append(points, m)
	}
	ids := make([]string, 0, len(groups))
	for g := range groups {
		ids = append(ids, g)
	}
	groupRows, err := jsonRows(ctx, s.A.DB, `SELECT jsonb_build_object('id', g.id, 'code', g.code, 'tag_no', g.tag_no,
			'location', trim(concat_ws(' ', g.locate_equipment, g.direction, CASE WHEN g.distance_m IS NOT NULL THEN g.distance_m::text || ' m' END)),
			'photo', (SELECT jsonb_build_object('id', ph.id, 'sha256', ph.file_sha256, 'version', ph.version, 'width', f.width, 'height', f.height)
				FROM group_photo ph JOIN stored_file f ON f.sha256 = ph.file_sha256
				WHERE ph.group_id = g.id AND ph.status = 'active' ORDER BY ph.kind = 'overview' DESC, ph.version DESC LIMIT 1))
		FROM point_group g WHERE g.id = ANY($1::uuid[]) ORDER BY g.code`, ids)
	if err != nil {
		return nil, err
	}
	instruments, err := jsonRows(ctx, s.A.DB, `SELECT jsonb_build_object('id', i.id, 'model', i.model, 'serial', i.serial, 'detector_type', i.detector_type,
			'driver', i.driver, 'calibration_due', i.calibration_due)
		FROM instrument i WHERE i.org_id = $1 AND i.status = 'in_service' ORDER BY i.model, i.serial`, p.OrgID)
	if err != nil {
		return nil, err
	}
	factors, err := jsonRows(ctx, s.A.DB, `SELECT jsonb_build_object('instrument_model', rf.model, 'material', rf.material_name, 'factor', rf.factor)
		FROM response_factor rf WHERE rf.model IN (SELECT model FROM instrument WHERE org_id = $1) ORDER BY rf.model, rf.material_name`, p.OrgID)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"server_time":      s.A.Now().In(s.A.Loc),
		"task":             task,
		"points":           points,
		"groups":           groupRows,
		"instruments":      instruments,
		"response_factors": factors,
		"qc": map[string]any{
			"min_dwell_seconds": s.settingFloat(ctx, ent, "qc.min_dwell_seconds", 10),
			"min_gap_seconds":   s.settingFloat(ctx, ent, "qc.min_gap_seconds", 5),
		},
	}, nil
}
