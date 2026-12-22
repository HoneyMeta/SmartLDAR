//go:build !pro

package ext

import (
	"context"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
	"github.com/HoneyMeta/SmartLDAR/server/internal/auth"
)

// CanGenerate tells whether this edition has the customization assistant.
const CanGenerate = false

// Generate is not available in the open edition: write the change set by hand.
func (x *Service) Generate(ctx context.Context, p *auth.Principal, request string) (*GenerateResult, error) {
	return nil, app.ErrCommercial
}
