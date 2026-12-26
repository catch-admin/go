package models

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"

	"plugins/monitor/internal/options"
)

func SampleOnline(ctx context.Context) error {
	now := date.Now(ctx).UTC()
	cfg, err := options.Current(ctx)
	if err != nil || !cfg.SampleOnline {
		return err
	}
	counts, err := CountSessions(ctx, now, cfg.ActiveWindow())
	if err != nil {
		return fmt.Errorf("count online sessions: %w", err)
	}
	row := OnlinePoint{SampledAt: now.Truncate(time.Minute), SessionCounts: counts}
	_, err = model.Upsert(ctx, []OnlinePoint{row}, []string{"sampled_at"})
	if err != nil {
		return fmt.Errorf("save online session sample: %w", err)
	}
	return nil
}
