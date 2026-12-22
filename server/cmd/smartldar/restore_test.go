package main

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/db"
)

// freshDB creates an empty database and points SMARTLDAR_DB_URL and SMARTLDAR_DATA at it.
func freshDB(t *testing.T, name string) {
	t.Helper()
	adminURL, devURL := os.Getenv("SMARTLDAR_TEST_ADMIN_DB_URL"), os.Getenv("SMARTLDAR_DB_URL")
	if adminURL == "" || devURL == "" {
		t.Skip("SMARTLDAR_TEST_ADMIN_DB_URL not set")
	}
	m := regexp.MustCompile(`//([^:@/]+)[:@]`).FindStringSubmatch(devURL)
	ctx := context.Background()
	conn, err := pgx.Connect(ctx, adminURL)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close(ctx)
	for _, q := range []string{`DROP DATABASE IF EXISTS ` + name + ` WITH (FORCE)`, `CREATE DATABASE ` + name + ` OWNER "` + m[1] + `"`} {
		if _, err := conn.Exec(ctx, q); err != nil {
			t.Fatal(q, err)
		}
	}
	t.Setenv("SMARTLDAR_DB_URL", regexp.MustCompile(`/smartldar[a-z0-9_]*(\?|$)`).ReplaceAllString(devURL, "/"+name+"$1"))
	t.Setenv("SMARTLDAR_DATA", t.TempDir())
}

func onApp(t *testing.T, f func(a *app.App)) {
	t.Helper()
	if err := withApp(func(a *app.App) error { f(a); return nil }); err != nil {
		t.Fatal(err)
	}
}

func count(t *testing.T, a *app.App, q string, args ...any) int {
	t.Helper()
	var n int
	if err := a.DB.QueryRow(context.Background(), q, args...).Scan(&n); err != nil {
		t.Fatal(q, err)
	}
	return n
}

// TestBackupRestore restores a backup into a new database with files and packs, a backup made at
// an older schema (upgraded after loading), and refuses what it cannot restore safely.
func TestBackupRestore(t *testing.T) {
	ctx := context.Background()
	dev := os.Getenv("SMARTLDAR_DB_URL")
	backups := t.TempDir()

	// A backup made at schema 9 (before migration 0010), with a file and a pack.
	freshDB(t, "smartldar_test_b1")
	onApp(t, func(a *app.App) {
		if err := db.UpgradeTo(ctx, a.DB, 9, nil); err != nil {
			t.Fatal(err)
		}
		org, err := createOrgAdmin(ctx, a, "备份测试", "agency", "admin-b", "管理员", testPW, false)
		if err != nil {
			t.Fatal(err)
		}
		ent, unit := uuid.NewString(), uuid.NewString()
		if _, err := a.DB.Exec(ctx, `INSERT INTO enterprise(id, org_id, name) VALUES ($1, $2, '备份企业')`, ent, org); err != nil {
			t.Fatal(err)
		}
		if _, err := a.DB.Exec(ctx, `INSERT INTO unit(id, enterprise_id, code, name) VALUES ($1, $2, '601001', '备份装置')`, unit, ent); err != nil {
			t.Fatal(err)
		}
		for _, f := range []string{"files/ab/abcdef", "packs/test/readme.txt"} {
			p := filepath.Join(a.Cfg.DataDir, filepath.FromSlash(f))
			_ = os.MkdirAll(filepath.Dir(p), 0o755)
			if err := os.WriteFile(p, []byte("content of "+f), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	})
	if err := backupCmd([]string{backups}); err != nil {
		t.Fatal(err)
	}
	zips, _ := filepath.Glob(filepath.Join(backups, "*.zip"))
	if len(zips) != 1 {
		t.Fatal("backup file", zips)
	}
	old := zips[0]
	man := readManifest(t, old)
	if man["schema"] != 9.0 {
		t.Fatal("manifest schema", man)
	}

	// Restore with this program: schema 9, the data, then 0010; files and packs back in place.
	t.Setenv("SMARTLDAR_DB_URL", dev)
	freshDB(t, "smartldar_test_b2")
	if err := restoreCmd([]string{old}); err != nil {
		t.Fatal("restore:", err)
	}
	onApp(t, func(a *app.App) {
		if n := count(t, a, `SELECT count(*) FROM unit WHERE name = '备份装置' AND main_products = ''`); n != 1 {
			t.Fatal("restored unit after the upgrade", n)
		}
		if n := count(t, a, `SELECT count(*) FROM schema_migration`); n < 10 {
			t.Fatal("not upgraded", n)
		}
		if n := count(t, a, `SELECT count(*) FROM app_user WHERE username = 'admin-b'`); n != 1 {
			t.Fatal("restored user", n)
		}
		for _, f := range []string{"files/ab/abcdef", "packs/test/readme.txt"} {
			b, err := os.ReadFile(filepath.Join(a.Cfg.DataDir, filepath.FromSlash(f)))
			if err != nil || string(b) != "content of "+f {
				t.Fatal("restored", f, err)
			}
		}
	})

	// Refused: a database that already has a newer schema than the backup; a backup from a newer program.
	t.Setenv("SMARTLDAR_DB_URL", dev)
	freshDB(t, "smartldar_test_b3")
	onApp(t, func(a *app.App) {
		if err := db.Upgrade(ctx, a.DB, nil); err != nil {
			t.Fatal(err)
		}
	})
	if err := restoreCmd([]string{old}); err == nil || !strings.Contains(err.Error(), "newer schema") {
		t.Fatal("restore over a newer schema:", err)
	}
	newer := filepath.Join(backups, "newer.zip")
	rewriteManifest(t, old, newer, map[string]any{"schema": 999, "version": "9.9.9"})
	t.Setenv("SMARTLDAR_DB_URL", dev)
	freshDB(t, "smartldar_test_b4")
	if err := restoreCmd([]string{newer}); err == nil || !strings.Contains(err.Error(), "newer program") {
		t.Fatal("restore of a newer backup:", err)
	}
	t.Setenv("SMARTLDAR_DB_URL", dev)
	conn, err := pgx.Connect(ctx, os.Getenv("SMARTLDAR_TEST_ADMIN_DB_URL"))
	if err == nil {
		for _, n := range []string{"smartldar_test_b1", "smartldar_test_b2", "smartldar_test_b3", "smartldar_test_b4"} {
			_, _ = conn.Exec(ctx, `DROP DATABASE IF EXISTS `+n+` WITH (FORCE)`)
		}
		conn.Close(ctx)
	}
}

func readManifest(t *testing.T, path string) map[string]any {
	t.Helper()
	zr, err := zip.OpenReader(path)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	for _, f := range zr.File {
		if f.Name == "manifest.json" {
			rc, _ := f.Open()
			var m map[string]any
			_ = json.NewDecoder(rc).Decode(&m)
			rc.Close()
			return m
		}
	}
	t.Fatal("no manifest")
	return nil
}

// rewriteManifest copies a backup, changing fields of its manifest.
func rewriteManifest(t *testing.T, src, dst string, set map[string]any) {
	t.Helper()
	zr, err := zip.OpenReader(src)
	if err != nil {
		t.Fatal(err)
	}
	defer zr.Close()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range zr.File {
		rc, _ := f.Open()
		b, _ := io.ReadAll(rc)
		rc.Close()
		if f.Name == "manifest.json" {
			var m map[string]any
			_ = json.Unmarshal(b, &m)
			for k, v := range set {
				m[k] = v
			}
			b, _ = json.Marshal(m)
		}
		w, _ := zw.Create(f.Name)
		_, _ = w.Write(b)
	}
	_ = zw.Close()
	if err := os.WriteFile(dst, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}
