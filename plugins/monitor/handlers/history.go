package handlers

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/web"

	"plugins/monitor/internal/options"
)

const (
	overviewHistorySpan = time.Hour
	detailHistorySpan   = 24 * time.Hour
)

func readSnapshot[T any](ctx context.Context, read func(context.Context, options.Settings) (T, error)) (T, error) {
	cfg, err := options.Current(ctx)
	if err != nil {
		var zero T
		return zero, err
	}
	return read(ctx, cfg)
}

// A nil pointer means unavailable history (null). A successful empty query yields [].
func history[T any](r *web.Request, rows []T, err error) *[]T {
	if err != nil {
		r.Report(fmt.Errorf("load monitor history for %T: %w", rows, err))
		return nil
	}
	return &rows
}
