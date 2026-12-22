// Package audit writes the hash-chained audit log. Every row's hash covers the previous row's
// hash and the row content, so changing or removing a past row breaks the chain from there on.
// The chain head can be exported and anchored externally (for example with a trusted
// timestamp); a self-hosted operator who recomputes the whole chain is then still detectable.
package audit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
)

// Genesis is the prev_hash of the first row.
const Genesis = "0000000000000000000000000000000000000000000000000000000000000000"

// Entry is one audit event.
type Entry struct {
	UserID       *string
	Actor        string
	Action       string
	Entity       string
	EntityID     string
	EnterpriseID *string
	Detail       any
}

// Write appends an entry inside tx. It takes a transaction-level advisory lock so the chain is
// strictly sequential.
func Write(ctx context.Context, tx pgx.Tx, e Entry) error {
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(727002)`); err != nil {
		return err
	}
	var prev string
	err := tx.QueryRow(ctx, `SELECT hash FROM audit_log ORDER BY seq DESC LIMIT 1`).Scan(&prev)
	if err == pgx.ErrNoRows {
		prev = Genesis
	} else if err != nil {
		return err
	}
	detail, err := json.Marshal(e.Detail)
	if err != nil {
		return err
	}
	if e.Detail == nil {
		detail = []byte("{}")
	}
	// Normalise through jsonb so the hash is computed over the stored representation.
	var norm string
	if err := tx.QueryRow(ctx, `SELECT $1::jsonb::text`, string(detail)).Scan(&norm); err != nil {
		return err
	}
	at := time.Now().UTC().Truncate(time.Microsecond)
	h := Hash(prev, at, deref(e.UserID), e.Actor, e.Action, e.Entity, e.EntityID, deref(e.EnterpriseID), norm)
	_, err = tx.Exec(ctx, `INSERT INTO audit_log(at, user_id, actor, action, entity, entity_id, enterprise_id, detail, prev_hash, hash)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8::jsonb, $9, $10)`,
		at, e.UserID, e.Actor, e.Action, e.Entity, e.EntityID, e.EnterpriseID, norm, prev, h)
	return err
}

func deref(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// Hash computes a row hash.
func Hash(prev string, at time.Time, userID, actor, action, entity, entityID, enterpriseID, detail string) string {
	s := sha256.New()
	fmt.Fprintf(s, "%s\n%s\n%s\n%s\n%s\n%s\n%s\n%s\n%s", prev, at.UTC().Format(time.RFC3339Nano), userID, actor, action, entity, entityID, enterpriseID, detail)
	return hex.EncodeToString(s.Sum(nil))
}

// VerifyResult reports the outcome of a chain check.
type VerifyResult struct {
	Rows     int64  `json:"rows"`
	OK       bool   `json:"ok"`
	BrokenAt int64  `json:"broken_at,omitempty"`
	Head     string `json:"head"`
}

// Verify recomputes the whole chain.
func Verify(ctx context.Context, conn interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}) (VerifyResult, error) {
	rows, err := conn.Query(ctx, `SELECT seq, at, coalesce(user_id::text, ''), actor, action, entity, entity_id,
		coalesce(enterprise_id::text, ''), detail::text, prev_hash, hash FROM audit_log ORDER BY seq`)
	if err != nil {
		return VerifyResult{}, err
	}
	defer rows.Close()
	res := VerifyResult{OK: true, Head: Genesis}
	prev := Genesis
	for rows.Next() {
		var seq int64
		var at time.Time
		var uid, actor, action, entity, eid, ent, detail, p, h string
		if err := rows.Scan(&seq, &at, &uid, &actor, &action, &entity, &eid, &ent, &detail, &p, &h); err != nil {
			return res, err
		}
		res.Rows++
		if p != prev || Hash(prev, at, uid, actor, action, entity, eid, ent, detail) != h {
			if res.OK {
				res.OK = false
				res.BrokenAt = seq
			}
		}
		prev = h
		res.Head = h
	}
	return res, rows.Err()
}
