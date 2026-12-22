package report

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
)

// ErrNoConverter means LibreOffice is not configured (SMARTLDAR_SOFFICE) or not found.
var ErrNoConverter = app.Fail("no_converter", "未配置 LibreOffice（SMARTLDAR_SOFFICE），无法生成 PDF；可先下载 Word 版")

// soffice finds the LibreOffice executable.
func (s *Service) soffice() string {
	if p := s.A.Cfg.SofficePath; p != "" {
		return p
	}
	for _, name := range []string{"soffice", "libreoffice"} {
		if p, err := exec.LookPath(name); err == nil {
			return p
		}
	}
	for _, p := range []string{`C:\Program Files\LibreOffice\program\soffice.exe`, "/usr/bin/soffice", "/Applications/LibreOffice.app/Contents/MacOS/soffice"} {
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	return ""
}

// pdfSlot lets one conversion run at a time (docs/design-templates.md 3.5).
var pdfSlot = make(chan struct{}, 1)

// ToPDF converts a .docx to PDF with LibreOffice in a separate process (MPL-2.0, not linked).
// The limit is generous: on some Windows servers every LibreOffice start waits about 50 seconds
// when run from a service or SSH session (docs/design-templates.md 3.5).
func (s *Service) ToPDF(ctx context.Context, docx []byte) ([]byte, error) {
	return s.toPDF(ctx, docx, 3*time.Minute)
}

// toPDF converts with a time limit, one conversion at a time, in a temporary directory with its
// own LibreOffice profile, removed afterwards.
func (s *Service) toPDF(ctx context.Context, docx []byte, limit time.Duration) ([]byte, error) {
	select {
	case pdfSlot <- struct{}{}:
		defer func() { <-pdfSlot }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	bin := s.soffice()
	if bin == "" {
		return nil, ErrNoConverter
	}
	dir, err := os.MkdirTemp("", "smartldar-pdf-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	in := filepath.Join(dir, "report.docx")
	if err := os.WriteFile(in, docx, 0o600); err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, limit)
	defer cancel()
	// A private profile directory lets several conversions run side by side.
	profile := "file:///" + strings.TrimPrefix(filepath.ToSlash(filepath.Join(dir, "profile")), "/")
	cmd := exec.CommandContext(ctx, bin, "-env:UserInstallation="+profile, "--headless", "--norestore", "--convert-to", "pdf", "--outdir", dir, in)
	out, err := cmd.CombinedOutput()
	if err != nil {
		s.A.Log.Error("pdf conversion failed", "err", err, "output", string(out))
		return nil, errors.New("PDF 转换失败")
	}
	return os.ReadFile(filepath.Join(dir, "report.pdf"))
}
