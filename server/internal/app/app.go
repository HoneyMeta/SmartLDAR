// Package app wires the services together.
package app

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/HoneyMeta/SmartLDAR/server/internal/ai"
	"github.com/HoneyMeta/SmartLDAR/server/internal/audit"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
	"github.com/HoneyMeta/SmartLDAR/server/internal/config"
	"github.com/HoneyMeta/SmartLDAR/server/internal/files"
	"github.com/HoneyMeta/SmartLDAR/server/params"
)

// Version is set at build time with -ldflags "-X .../app.Version=…".
var Version = "0.1.0-dev"

// Errors shared by services.
var (
	ErrNotFound  = errors.New("not found")
	ErrForbidden = errors.New("forbidden")
	// ErrCommercial: the feature is in the commercial edition only (docs/editions.md).
	ErrCommercial = errors.New("commercial edition only")
)

// UserError is a business-rule violation shown to the user.
type UserError struct {
	Code string
	Msg  string
}

func (e *UserError) Error() string { return e.Msg }

// Fail returns a UserError.
func Fail(code, msg string) error { return &UserError{Code: code, Msg: msg} }

// App holds shared services.
type App struct {
	Cfg    *config.Config
	DB     *pgxpool.Pool
	Params *params.Library
	Loc    *time.Location
	Files  *files.Store
	AI     *ai.Gateway
	Log    *slog.Logger
	Now    func() time.Time
}

// NewID returns a UUID v7.
func NewID() string { return uuid.Must(uuid.NewV7()).String() }

// Tx runs f in a transaction.
func (a *App) Tx(ctx context.Context, f func(pgx.Tx) error) error {
	return pgx.BeginFunc(ctx, a.DB, f)
}

// Audit writes an audit entry for the principal inside tx.
func (a *App) Audit(ctx context.Context, tx pgx.Tx, p *auth.Principal, action, entity, id string, enterpriseID string, detail any) error {
	e := audit.Entry{Action: action, Entity: entity, EntityID: id, Detail: detail}
	if p != nil {
		uid := p.UserID
		e.UserID = &uid
		e.Actor = p.Username
	} else {
		e.Actor = "system"
	}
	if enterpriseID != "" {
		e.EnterpriseID = &enterpriseID
	}
	return audit.Write(ctx, tx, e)
}

// EnterpriseOf checks that the principal sees an enterprise-scoped row and returns its
// enterprise id.
func (a *App) EnterpriseOf(ctx context.Context, q interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}, p *auth.Principal, table, id string) (string, error) {
	if _, err := uuid.Parse(id); err != nil {
		return "", ErrNotFound
	}
	var ent, org string
	err := q.QueryRow(ctx, `SELECT t.enterprise_id::text, e.org_id::text FROM `+table+` t JOIN enterprise e ON e.id = t.enterprise_id WHERE t.id = $1`, id).Scan(&ent, &org)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	if err != nil {
		return "", err
	}
	if org != p.OrgID || !p.SeesEnterprise(ent) {
		return "", ErrNotFound
	}
	return ent, nil
}

// CheckEnterprise verifies the principal may act on an enterprise.
func (a *App) CheckEnterprise(ctx context.Context, p *auth.Principal, id string) error {
	if _, err := uuid.Parse(id); err != nil {
		return ErrNotFound
	}
	var org string
	err := a.DB.QueryRow(ctx, `SELECT org_id::text FROM enterprise WHERE id = $1`, id).Scan(&org)
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && (org != p.OrgID || !p.SeesEnterprise(id))) {
		return ErrNotFound
	}
	return err
}
