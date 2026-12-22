//go:build !pro

package report

import (
	"context"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
)

// ExportFormats lists no formats: regulator exports are in the commercial edition.
func (s *Service) ExportFormats(ctx context.Context, p *auth.Principal, ent string) ([]ExportFormat, error) {
	return []ExportFormat{}, nil
}

// RegExport is not available in the open edition.
func (s *Service) RegExport(ctx context.Context, p *auth.Principal, req ExportRequest) (*ExportFile, error) {
	return nil, app.ErrCommercial
}
