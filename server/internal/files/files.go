// Package files stores uploaded files (photos, instrument data files, signatures) by their
// SHA-256 on the local disk. Identical content is stored once. Backups copy this directory
// together with the database.
package files

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png" // register decoder
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"

	"github.com/jackc/pgx/v5/pgxpool"
	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // register decoder
)

// MaxSize is the largest accepted upload.
const MaxSize = 40 << 20

var shaRe = regexp.MustCompile(`^[0-9a-f]{64}$`)

// Store is the file store.
type Store struct {
	Dir string
	DB  *pgxpool.Pool
}

// Info describes a stored file.
type Info struct {
	SHA256 string `json:"sha256"`
	Size   int64  `json:"size"`
	Mime   string `json:"mime"`
	Name   string `json:"name"`
	Width  int    `json:"width,omitempty"`
	Height int    `json:"height,omitempty"`
}

// Valid reports whether s looks like a stored file key.
func Valid(s string) bool { return shaRe.MatchString(s) }

func (s *Store) path(sha string) string {
	return filepath.Join(s.Dir, "files", sha[:2], sha[2:4], sha)
}

// Put stores content and registers it in the database.
func (s *Store) Put(ctx context.Context, name string, r io.Reader, userID, orgID string) (*Info, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxSize+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxSize {
		return nil, errors.New("文件过大")
	}
	return s.PutBytes(ctx, name, data, userID, orgID)
}

// PutBytes stores content held in memory and links it to the uploading organisation.
func (s *Store) PutBytes(ctx context.Context, name string, data []byte, userID, orgID string) (*Info, error) {
	sum := sha256.Sum256(data)
	sha := hex.EncodeToString(sum[:])
	info := &Info{SHA256: sha, Size: int64(len(data)), Mime: http.DetectContentType(data), Name: name}
	if cfg, _, err := image.DecodeConfig(bytes.NewReader(data)); err == nil {
		info.Width, info.Height = cfg.Width, cfg.Height
	}
	p := s.path(sha)
	if _, err := os.Stat(p); errors.Is(err, os.ErrNotExist) {
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			return nil, err
		}
		tmp := p + ".tmp"
		if err := os.WriteFile(tmp, data, 0o644); err != nil {
			return nil, err
		}
		if err := os.Rename(tmp, p); err != nil {
			return nil, err
		}
	}
	var uid any
	if userID != "" {
		uid = userID
	}
	_, err := s.DB.Exec(ctx, `INSERT INTO stored_file(sha256, size, mime, name, width, height, created_by)
		VALUES ($1, $2, $3, $4, NULLIF($5, 0), NULLIF($6, 0), $7) ON CONFLICT (sha256) DO NOTHING`,
		sha, info.Size, info.Mime, name, info.Width, info.Height, uid)
	if err != nil {
		return nil, err
	}
	if orgID != "" {
		if _, err := s.DB.Exec(ctx, `INSERT INTO file_org(sha256, org_id) VALUES ($1, $2) ON CONFLICT DO NOTHING`, sha, orgID); err != nil {
			return nil, err
		}
	}
	return info, nil
}

// Readable reports whether an organisation may read a file.
func (s *Store) Readable(ctx context.Context, sha, orgID string) bool {
	if !Valid(sha) {
		return false
	}
	var ok bool
	_ = s.DB.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM file_org WHERE sha256 = $1 AND org_id = $2)`, sha, orgID).Scan(&ok)
	return ok
}

// Open opens stored content.
func (s *Store) Open(sha string) (*os.File, error) {
	if !Valid(sha) {
		return nil, os.ErrNotExist
	}
	return os.Open(s.path(sha))
}

// Read returns stored content.
func (s *Store) Read(sha string) ([]byte, error) {
	if !Valid(sha) {
		return nil, os.ErrNotExist
	}
	return os.ReadFile(s.path(sha))
}

// Lookup returns the database record of a file.
func (s *Store) Lookup(ctx context.Context, sha string) (*Info, error) {
	if !Valid(sha) {
		return nil, os.ErrNotExist
	}
	info := &Info{SHA256: sha}
	var w, h *int
	err := s.DB.QueryRow(ctx, `SELECT size, mime, name, width, height FROM stored_file WHERE sha256 = $1`, sha).
		Scan(&info.Size, &info.Mime, &info.Name, &w, &h)
	if err != nil {
		return nil, err
	}
	if w != nil {
		info.Width = *w
	}
	if h != nil {
		info.Height = *h
	}
	return info, nil
}

// Thumbnail returns a JPEG no larger than max pixels on the long side, cached on disk.
func (s *Store) Thumbnail(sha string, max int) ([]byte, error) {
	if !Valid(sha) {
		return nil, os.ErrNotExist
	}
	cache := filepath.Join(s.Dir, "thumbs", fmt.Sprintf("%s_%d.jpg", sha, max))
	if b, err := os.ReadFile(cache); err == nil {
		return b, nil
	}
	f, err := s.Open(sha)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, err
	}
	out := Resize(img, max)
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, out, &jpeg.Options{Quality: 82}); err != nil {
		return nil, err
	}
	_ = os.MkdirAll(filepath.Dir(cache), 0o755)
	_ = os.WriteFile(cache, buf.Bytes(), 0o644)
	return buf.Bytes(), nil
}

// Resize scales an image so its long side is at most max.
func Resize(img image.Image, max int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w <= max && h <= max {
		return img
	}
	if w >= h {
		h = h * max / w
		w = max
	} else {
		w = w * max / h
		h = max
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), img, b, xdraw.Over, nil)
	return dst
}
