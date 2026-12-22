package api

import (
	"context"
	"time"

	"github.com/HoneyMeta/SmartLDAR/server/internal/app"
)

// RunJobs runs periodic housekeeping until ctx is done.
func RunJobs(ctx context.Context, a *app.App) {
	t := time.NewTicker(10 * time.Minute)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			_, _ = a.DB.Exec(ctx, `DELETE FROM app_session WHERE expires_at < now()`)
		}
	}
}
