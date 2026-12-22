// Package db holds the PostgreSQL pool and the embedded schema migrations.
package db

import (
	"context"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"sort"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed migrations/*.sql
var migrationFS embed.FS

// Open connects to PostgreSQL.
func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("db: %w", err)
	}
	if cfg.MaxConns < 8 {
		cfg.MaxConns = 8
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("db: %w", err)
	}
	return pool, nil
}

// Migration is one embedded SQL file.
type Migration struct {
	Version  int
	Name     string
	SQL      string
	Checksum string
}

// Migrations lists the embedded migrations in order.
func Migrations() ([]Migration, error) {
	entries, err := fs.ReadDir(migrationFS, "migrations")
	if err != nil {
		return nil, err
	}
	var out []Migration
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".sql") {
			continue
		}
		num, _, ok := strings.Cut(name, "_")
		if !ok {
			return nil, fmt.Errorf("migration %s: name must be NNNN_name.sql", name)
		}
		v, err := strconv.Atoi(num)
		if err != nil {
			return nil, fmt.Errorf("migration %s: %w", name, err)
		}
		b, err := migrationFS.ReadFile("migrations/" + name)
		if err != nil {
			return nil, err
		}
		sum := sha256.Sum256(b)
		out = append(out, Migration{Version: v, Name: name, SQL: string(b), Checksum: hex.EncodeToString(sum[:])})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Version < out[j].Version })
	return out, nil
}

const migrationsTable = `CREATE TABLE IF NOT EXISTS schema_migration (
    version    int PRIMARY KEY,
    name       text NOT NULL,
    checksum   text NOT NULL,
    applied_at timestamptz NOT NULL DEFAULT now()
)`

// Status returns applied versions and pending migrations.
func Status(ctx context.Context, pool *pgxpool.Pool) (applied map[int]string, pending []Migration, err error) {
	if _, err = pool.Exec(ctx, migrationsTable); err != nil {
		return nil, nil, err
	}
	rows, err := pool.Query(ctx, `SELECT version, checksum FROM schema_migration`)
	if err != nil {
		return nil, nil, err
	}
	applied = map[int]string{}
	for rows.Next() {
		var v int
		var c string
		if err := rows.Scan(&v, &c); err != nil {
			return nil, nil, err
		}
		applied[v] = c
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	all, err := Migrations()
	if err != nil {
		return nil, nil, err
	}
	for _, m := range all {
		c, ok := applied[m.Version]
		if !ok {
			pending = append(pending, m)
			continue
		}
		if c != m.Checksum {
			return nil, nil, fmt.Errorf("migration %s was changed after it was applied (checksum mismatch)", m.Name)
		}
	}
	return applied, pending, nil
}

// Upgrade applies pending migrations, each in its own transaction, under an advisory lock.
func Upgrade(ctx context.Context, pool *pgxpool.Pool, logf func(string, ...any)) error {
	return UpgradeTo(ctx, pool, 0, logf)
}

// UpgradeTo applies the pending migrations up to version upTo (0: all). Restore uses it to rebuild
// the schema a backup was made with before loading the data, then upgrades the rest.
func UpgradeTo(ctx context.Context, pool *pgxpool.Pool, upTo int, logf func(string, ...any)) error {
	conn, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock(727001)`); err != nil {
		return err
	}
	defer conn.Exec(context.Background(), `SELECT pg_advisory_unlock(727001)`) //nolint:errcheck
	_, pending, err := Status(ctx, pool)
	if err != nil {
		return err
	}
	for _, m := range pending {
		if upTo > 0 && m.Version > upTo {
			break
		}
		err := pgx.BeginFunc(ctx, conn, func(tx pgx.Tx) error {
			if _, err := tx.Exec(ctx, m.SQL); err != nil {
				return fmt.Errorf("migration %s: %w", m.Name, err)
			}
			_, err := tx.Exec(ctx, `INSERT INTO schema_migration(version, name, checksum) VALUES ($1, $2, $3)`, m.Version, m.Name, m.Checksum)
			return err
		})
		if err != nil {
			return err
		}
		if logf != nil {
			logf("applied %s", m.Name)
		}
	}
	return nil
}
