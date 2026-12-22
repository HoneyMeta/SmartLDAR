// Package auth handles passwords, sessions and permissions. Sessions are random tokens; only
// their SHA-256 is stored. Web clients use an HttpOnly cookie, the mobile app and API clients
// a Bearer token.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

// Errors returned by Login.
var (
	ErrBadCredentials = errors.New("用户名或密码错误")
	ErrLocked         = errors.New("账号已临时锁定，请稍后再试")
	ErrInactive       = errors.New("账号已停用")
)

const (
	maxFailures   = 5
	lockFor       = 15 * time.Minute
	webSessionTTL = 12 * time.Hour
	mobileTTL     = 30 * 24 * time.Hour
)

var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("not-a-user"), bcrypt.DefaultCost)

// HashPassword returns a bcrypt hash.
func HashPassword(pw string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(pw), bcrypt.DefaultCost)
	return string(b), err
}

// CheckPasswordPolicy enforces a minimal policy.
func CheckPasswordPolicy(pw string) error {
	if len([]rune(pw)) < 8 {
		return errors.New("密码至少 8 位")
	}
	return nil
}

func newToken() (string, string) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	tok := base64.RawURLEncoding.EncodeToString(b)
	return tok, TokenHash(tok)
}

// TokenHash is the stored form of a session token.
func TokenHash(tok string) string {
	s := sha256.Sum256([]byte(tok))
	return hex.EncodeToString(s[:])
}

// Login checks credentials and creates a session. kind is web, mobile or api.
func Login(ctx context.Context, db *pgxpool.Pool, username, password, kind, deviceID string) (token string, p *Principal, err error) {
	var id, hash string
	var active bool
	var failed int
	var locked *time.Time
	err = db.QueryRow(ctx, `SELECT id, password_hash, active, failed_logins, locked_until FROM app_user WHERE username = $1`, username).
		Scan(&id, &hash, &active, &failed, &locked)
	if errors.Is(err, pgx.ErrNoRows) {
		// Spend comparable time to avoid user enumeration by timing.
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return "", nil, ErrBadCredentials
	}
	if err != nil {
		return "", nil, err
	}
	if !active {
		return "", nil, ErrInactive
	}
	if locked != nil && locked.After(time.Now()) {
		return "", nil, ErrLocked
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		failed++
		var until *time.Time
		if failed >= maxFailures {
			t := time.Now().Add(lockFor)
			until = &t
			failed = 0
		}
		_, _ = db.Exec(ctx, `UPDATE app_user SET failed_logins = $2, locked_until = $3 WHERE id = $1`, id, failed, until)
		return "", nil, ErrBadCredentials
	}
	_, _ = db.Exec(ctx, `UPDATE app_user SET failed_logins = 0, locked_until = NULL WHERE id = $1`, id)
	ttl := webSessionTTL
	if kind == "mobile" || kind == "api" {
		ttl = mobileTTL
	}
	tok, th := newToken()
	if _, err := db.Exec(ctx, `INSERT INTO app_session(token_hash, user_id, kind, device_id, expires_at) VALUES ($1, $2, $3, $4, $5)`,
		th, id, kind, deviceID, time.Now().Add(ttl)); err != nil {
		return "", nil, err
	}
	p, err = loadPrincipal(ctx, db, id)
	if err != nil {
		return "", nil, err
	}
	p.Session = th
	return tok, p, nil
}

// Resolve returns the principal of a session token, or nil.
func Resolve(ctx context.Context, db *pgxpool.Pool, token string) (*Principal, error) {
	if token == "" {
		return nil, nil
	}
	th := TokenHash(token)
	var uid string
	var exp time.Time
	err := db.QueryRow(ctx, `SELECT user_id, expires_at FROM app_session WHERE token_hash = $1`, th).Scan(&uid, &exp)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if exp.Before(time.Now()) {
		_, _ = db.Exec(ctx, `DELETE FROM app_session WHERE token_hash = $1`, th)
		return nil, nil
	}
	_, _ = db.Exec(ctx, `UPDATE app_session SET last_seen = now() WHERE token_hash = $1 AND last_seen < now() - interval '5 minutes'`, th)
	p, err := loadPrincipal(ctx, db, uid)
	if err != nil || p == nil {
		return nil, err
	}
	p.Session = th
	return p, nil
}

// Logout deletes a session.
func Logout(ctx context.Context, db *pgxpool.Pool, sessionHash string) error {
	_, err := db.Exec(ctx, `DELETE FROM app_session WHERE token_hash = $1`, sessionHash)
	return err
}

func loadPrincipal(ctx context.Context, db *pgxpool.Pool, id string) (*Principal, error) {
	p := &Principal{UserID: id}
	var active bool
	err := db.QueryRow(ctx, `SELECT u.org_id, o.kind, u.username, u.display_name, u.roles, u.enterprise_ids::text[], u.locale, u.must_change_pw, u.active,
		o.ext_enabled, o.ext_generation
		FROM app_user u JOIN org o ON o.id = u.org_id WHERE u.id = $1`, id).
		Scan(&p.OrgID, &p.OrgKind, &p.Username, &p.Name, &p.Roles, &p.Enterprises, &p.Locale, &p.MustChange, &active,
			&p.ExtOn, &p.ExtGen)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !active {
		return nil, nil
	}
	p.Perms = PermsOf(p.Roles)
	if p.Enterprises == nil {
		p.Enterprises = []string{}
	}
	// A client-portal user must always be bound to enterprises; never let an empty scope mean "all".
	for _, r := range p.Roles {
		if r == "client" && len(p.Enterprises) == 0 {
			p.Enterprises = []string{"00000000-0000-0000-0000-000000000000"}
		}
	}
	return p, nil
}

// ChangePassword verifies the old password and sets a new one.
func ChangePassword(ctx context.Context, db *pgxpool.Pool, userID, oldPW, newPW string) error {
	var hash string
	if err := db.QueryRow(ctx, `SELECT password_hash FROM app_user WHERE id = $1`, userID).Scan(&hash); err != nil {
		return err
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(oldPW)) != nil {
		return ErrBadCredentials
	}
	if err := CheckPasswordPolicy(newPW); err != nil {
		return err
	}
	nh, err := HashPassword(newPW)
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `UPDATE app_user SET password_hash = $2, must_change_pw = false WHERE id = $1`, userID, nh)
	return err
}

// LoadPrincipal returns the principal of an active user (nil if the user is inactive or missing),
// for command-line tools that act as a user.
func LoadPrincipal(ctx context.Context, db *pgxpool.Pool, userID string) (*Principal, error) {
	return loadPrincipal(ctx, db, userID)
}

// APIToken is a long-lived token for scripts and MCP clients (an api session).
type APIToken struct {
	ID        string    `json:"id"` // first 12 hex characters of the token hash
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	LastSeen  time.Time `json:"last_seen"`
}

// CreateAPIToken checks the user's password again and issues an api token valid for days.
func CreateAPIToken(ctx context.Context, db *pgxpool.Pool, userID, password, name string, days int) (string, *APIToken, error) {
	var hash string
	if err := db.QueryRow(ctx, `SELECT password_hash FROM app_user WHERE id = $1 AND active`, userID).Scan(&hash); err != nil {
		return "", nil, ErrBadCredentials
	}
	if bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) != nil {
		return "", nil, ErrBadCredentials
	}
	if days <= 0 {
		days = 90
	}
	if days > 365 {
		days = 365
	}
	tok, th := newToken()
	t := &APIToken{ID: th[:12], Name: name, CreatedAt: time.Now(), ExpiresAt: time.Now().Add(time.Duration(days) * 24 * time.Hour)}
	t.LastSeen = t.CreatedAt
	if _, err := db.Exec(ctx, `INSERT INTO app_session(token_hash, user_id, kind, device_id, expires_at) VALUES ($1, $2, 'api', $3, $4)`, th, userID, name, t.ExpiresAt); err != nil {
		return "", nil, err
	}
	return tok, t, nil
}

// APITokens lists the user's api tokens.
func APITokens(ctx context.Context, db *pgxpool.Pool, userID string) ([]APIToken, error) {
	rows, err := db.Query(ctx, `SELECT left(token_hash, 12), device_id, created_at, expires_at, last_seen FROM app_session
		WHERE user_id = $1 AND kind = 'api' AND expires_at > now() ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []APIToken{}
	for rows.Next() {
		var t APIToken
		if err := rows.Scan(&t.ID, &t.Name, &t.CreatedAt, &t.ExpiresAt, &t.LastSeen); err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// RevokeAPIToken deletes one of the user's api tokens; it reports whether one was found.
func RevokeAPIToken(ctx context.Context, db *pgxpool.Pool, userID, id string) (bool, error) {
	if len(id) != 12 {
		return false, nil
	}
	tag, err := db.Exec(ctx, `DELETE FROM app_session WHERE user_id = $1 AND kind = 'api' AND left(token_hash, 12) = $2`, userID, id)
	return tag.RowsAffected() > 0, err
}
