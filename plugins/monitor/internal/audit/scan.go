package audit

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"

	"plugins/monitor/internal/options"
	"plugins/monitor/models"
)

const (
	scanBatch      = 15 * time.Minute
	maxScanBatches = 100
	scanBudget     = 30 * time.Second
)

func Scan(ctx context.Context) error {
	started := date.Now(ctx)
	cfg, err := options.Current(ctx)
	if err != nil || !cfg.AutoAudit {
		return err
	}
	boundary := started.UTC().Truncate(models.AuditWindow)
	cursor, err := models.CurrentAuditCursor(ctx)
	if db.IsNotFound(err) {
		from := boundary.Add(-time.Duration(cfg.InitialHours) * time.Hour)
		cursor, err = models.InitialAuditCursor(ctx, from, started.UTC())
	}
	if err != nil {
		return fmt.Errorf("load audit cursor: %w", err)
	}

	for range maxScanBatches {
		if ctx.Err() != nil || date.Now(ctx).Sub(started) >= scanBudget {
			break
		}
		start, until := cursor.NextBatch(boundary, scanBatch)
		if !start.Before(until) {
			break
		}
		if err := ReplayRange(ctx, start, until); err != nil {
			return err
		}
		if err := cursor.Advance(ctx, until); err != nil {
			return fmt.Errorf("advance audit cursor to %s: %w", until.Format(time.RFC3339), err)
		}
		if until.Equal(boundary) {
			break
		}
	}
	return ctx.Err()
}
