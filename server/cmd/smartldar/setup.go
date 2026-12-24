package main

import (
	"archive/zip"
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/db"
)

// createOrgAdmin creates an organisation, (for enterprises) its own enterprise record, and an
// administrator.
func createOrgAdmin(ctx context.Context, a *app.App, orgName, kind, user, name, pw string, mustChange bool) (string, error) {
	if err := auth.CheckPasswordPolicy(pw); err != nil {
		return "", err
	}
	hash, err := auth.HashPassword(pw)
	if err != nil {
		return "", err
	}
	orgID := app.NewID()
	err = a.Tx(ctx, func(tx pgx.Tx) error {
		var n int
		if err := tx.QueryRow(ctx, `SELECT count(*) FROM app_user WHERE username = $1`, user).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return fmt.Errorf("user %s already exists", user)
		}
		if _, err := tx.Exec(ctx, `INSERT INTO org(id, kind, name) VALUES ($1, $2, $3)`, orgID, kind, orgName); err != nil {
			return err
		}
		if kind == "enterprise" {
			if _, err := tx.Exec(ctx, `INSERT INTO enterprise(id, org_id, name) VALUES ($1, $2, $3)`, app.NewID(), orgID, orgName); err != nil {
				return err
			}
		}
		uid := app.NewID()
		if _, err := tx.Exec(ctx, `INSERT INTO app_user(id, org_id, username, display_name, password_hash, roles, must_change_pw)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`, uid, orgID, user, name, hash, []string{"admin"}, mustChange); err != nil {
			return err
		}
		return a.Audit(ctx, tx, nil, "setup", "org", orgID, "", map[string]any{"name": orgName, "kind": kind, "admin": user})
	})
	return orgID, err
}

// Backup tables in dependency order. Restore loads them in this order.
var backupTables = []string{
	"org", "enterprise", "app_user", "stored_file", "setting", "site", "unit", "area", "floor", "material",
	"equipment", "pipeline", "point_group", "group_photo", "point", "no_medium_period", "point_change",
	"instrument", "calibration_gas", "instrument_check", "background_record", "weather_record", "response_factor",
	"detect_plan", "detect_task", "task_point", "detection_import", "detection", "repair", "repair_action", "emission_run",
	"emission_point", "check_override", "param_override", "ai_usage", "ai_draft", "audit_log",
}

// extraTables lists tables added by later migrations; they are appended at backup time.
var extraTables = []string{"file_org", "device", "org_setting", "kb_doc", "kb_chunk", "ai_turn", "report_note",
	"ext_changeset", "ext_item", "ext_active", "ext_record", "report_template", "report_template_choice", "org_seal"}

// notBackedUp are tables a backup leaves out on purpose.
var notBackedUp = map[string]string{"app_session": "登录会话和 API 令牌：恢复后重新登录、重新签发"}

func allBackupTables() []string { return append(append([]string{}, backupTables...), extraTables...) }

func backupCmd(args []string) error {
	if len(args) != 1 {
		return errors.New("backup DIR")
	}
	dir := args[0]
	return withApp(func(a *app.App) error {
		ctx := context.Background()
		name := filepath.Join(dir, "smartldar-backup-"+time.Now().Format("20060102-150405")+".zip")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		f, err := os.Create(name)
		if err != nil {
			return err
		}
		defer f.Close()
		zw := zip.NewWriter(f)
		applied, _, err := db.Status(ctx, a.DB)
		if err != nil {
			return err
		}
		schema := 0
		for v := range applied {
			schema = max(schema, v)
		}
		manifest := map[string]any{"version": app.Version, "created": time.Now().Format(time.RFC3339), "migrations": len(applied), "schema": schema, "tables": allBackupTables()}
		mw, _ := zw.Create("manifest.json")
		_ = json.NewEncoder(mw).Encode(manifest)
		conn, err := a.DB.Acquire(ctx)
		if err != nil {
			return err
		}
		defer conn.Release()
		// One snapshot for all tables: records entered while the backup runs are either all in or all out.
		tx, err := conn.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
		if err != nil {
			return err
		}
		defer tx.Rollback(ctx) //nolint:errcheck
		for _, t := range allBackupTables() {
			// A backup before an upgrade is made with the new program on the old schema: tables of
			// later migrations are not there yet.
			var there bool
			if err := tx.QueryRow(ctx, `SELECT to_regclass('public.' || $1) IS NOT NULL`, t).Scan(&there); err != nil {
				return err
			}
			if !there {
				continue
			}
			w, err := zw.Create("db/" + t + ".copy")
			if err != nil {
				return err
			}
			if _, err := tx.Conn().PgConn().CopyTo(ctx, w, "COPY "+t+" TO STDOUT WITH (FORMAT binary)"); err != nil {
				return fmt.Errorf("%s: %w", t, err)
			}
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
		// Stored files are written before the rows that name them, so walking them after the
		// snapshot finds every file it needs. Installed packs go along so a restore runs the same rules.
		for _, sub := range backupDirs {
			err = filepath.WalkDir(filepath.Join(a.Cfg.DataDir, sub), func(p string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() || strings.HasSuffix(p, ".tmp") {
					return nil
				}
				rel, _ := filepath.Rel(a.Cfg.DataDir, p)
				w, err := zw.Create(filepath.ToSlash(rel))
				if err != nil {
					return err
				}
				src, err := os.Open(p)
				if err != nil {
					return err
				}
				defer src.Close()
				_, err = io.Copy(w, src)
				return err
			})
			if err != nil {
				return err
			}
		}
		if err := zw.Close(); err != nil {
			return err
		}
		fmt.Println("backup written:", name)
		return nil
	})
}

// backupDirs are the folders of the data directory a backup carries.
var backupDirs = []string{"files", "packs"}

func restoreCmd(args []string) error {
	if len(args) != 1 {
		return errors.New("restore FILE.zip (into an empty database)")
	}
	return withApp(func(a *app.App) error {
		ctx := context.Background()
		zr, err := zip.OpenReader(args[0])
		if err != nil {
			return err
		}
		defer zr.Close()
		// Rebuild the schema the backup was made with, load the data, then upgrade the rest: the
		// binary COPY format needs the same columns.
		var man struct {
			Version    string `json:"version"`
			Migrations int    `json:"migrations"`
			Schema     int    `json:"schema"`
		}
		for _, f := range zr.File {
			if f.Name == "manifest.json" {
				rc, err := f.Open()
				if err != nil {
					return err
				}
				err = json.NewDecoder(rc).Decode(&man)
				rc.Close()
				if err != nil {
					return fmt.Errorf("manifest.json: %w", err)
				}
			}
		}
		want := man.Schema
		if want == 0 {
			want = man.Migrations // versions are numbered from 1 without gaps
		}
		all, err := db.Migrations()
		if err != nil {
			return err
		}
		if latest := all[len(all)-1].Version; want > latest {
			return fmt.Errorf("the backup comes from a newer program (%s, schema %d); this program knows schema %d: restore with the same or a newer version", man.Version, want, latest)
		}
		applied, _, err := db.Status(ctx, a.DB)
		if err != nil {
			return err
		}
		for v := range applied {
			if want > 0 && v > want {
				return fmt.Errorf("the database already has a newer schema (%d) than the backup (%d): restore into a new empty database, without running serve first", v, want)
			}
		}
		if err := db.UpgradeTo(ctx, a.DB, want, nil); err != nil {
			return err
		}
		var n int
		if err := a.DB.QueryRow(ctx, `SELECT count(*) FROM org`).Scan(&n); err != nil {
			return err
		}
		if n > 0 {
			return errors.New("the database is not empty; restore needs an empty database")
		}
		conn, err := a.DB.Acquire(ctx)
		if err != nil {
			return err
		}
		defer conn.Release()
		byName := map[string]*zip.File{}
		for _, f := range zr.File {
			byName[f.Name] = f
		}
		tx, err := conn.Begin(ctx)
		if err != nil {
			return err
		}
		defer tx.Rollback(ctx) //nolint:errcheck
		for _, t := range allBackupTables() {
			f, ok := byName["db/"+t+".copy"]
			if !ok {
				continue
			}
			rc, err := f.Open()
			if err != nil {
				return err
			}
			_, err = tx.Conn().PgConn().CopyFrom(ctx, bufio.NewReader(rc), "COPY "+t+" FROM STDIN WITH (FORMAT binary)")
			rc.Close()
			if err != nil {
				return fmt.Errorf("%s: %w", t, err)
			}
		}
		if _, err := tx.Exec(ctx, `SELECT setval(pg_get_serial_sequence('audit_log', 'seq'), coalesce((SELECT max(seq) FROM audit_log), 1))`); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `SELECT setval(pg_get_serial_sequence('ai_usage', 'id'), coalesce((SELECT max(id) FROM ai_usage), 1))`); err != nil {
			return err
		}
		if err := tx.Commit(ctx); err != nil {
			return err
		}
		if err := db.Upgrade(ctx, a.DB, func(f string, v ...any) { fmt.Printf("upgraded: "+f+"\n", v...) }); err != nil {
			return err
		}
		for _, f := range zr.File {
			if !strings.HasPrefix(f.Name, "files/") && !strings.HasPrefix(f.Name, "packs/") {
				continue
			}
			dst := filepath.Join(a.Cfg.DataDir, filepath.FromSlash(f.Name))
			if !strings.HasPrefix(dst, filepath.Clean(a.Cfg.DataDir)+string(os.PathSeparator)) {
				return fmt.Errorf("bad path in backup: %s", f.Name)
			}
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return err
			}
			rc, err := f.Open()
			if err != nil {
				return err
			}
			out, err := os.Create(dst)
			if err != nil {
				rc.Close()
				return err
			}
			_, err = io.Copy(out, rc)
			rc.Close()
			out.Close()
			if err != nil {
				return err
			}
		}
		fmt.Println("restored", args[0])
		return nil
	})
}
