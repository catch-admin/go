package audit

import (
	"context"
	"fmt"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/console"

	"plugins/monitor/internal/options"
	"plugins/monitor/models"
	"plugins/monitor/monitorerr"
)

type Replay struct{}

func (Replay) Name() string        { return "monitor:audit:replay" }
func (Replay) Description() string { return "Replay persisted security log events" }
func (Replay) Arguments() []laravel.Argument {
	return []laravel.Argument{{Name: "from", Required: true, Description: "UTC RFC3339 start"}, {Name: "to", Required: true, Description: "UTC RFC3339 end"}}
}
func (Replay) Run(ctx context.Context, cli *console.Console) error {
	from, err := time.Parse(time.RFC3339, cli.Args[0])
	if err != nil {
		return fmt.Errorf("parse audit replay start: %w", err)
	}
	to, err := time.Parse(time.RFC3339, cli.Args[1])
	if err != nil {
		return fmt.Errorf("parse audit replay end: %w", err)
	}
	if err := ReplayRange(ctx, from, to); err != nil {
		return err
	}
	cli.Success("Audit replay completed.")
	return nil
}

func ReplayRange(ctx context.Context, from, to time.Time) error {
	if !to.After(from) || to.Sub(from) > options.MaxAnalysisHours*time.Hour {
		return monitorerr.InvalidReplayInterval
	}
	from = from.UTC().Truncate(models.AuditWindow)
	to = to.UTC().Add(models.AuditWindow - time.Nanosecond).Truncate(models.AuditWindow)
	rules, err := models.EnabledAuditRules(ctx)
	if err != nil {
		return fmt.Errorf("load enabled audit rules: %w", err)
	}
	var batch evidenceBatch
	a := analysis{from: from, to: to, emit: batch.add}
	if err = a.evaluate(ctx, rules); err == nil {
		err = batch.flush(ctx)
	}
	if err != nil {
		return fmt.Errorf("replay audit logs [%s, %s): %w", from.Format(time.RFC3339), to.Format(time.RFC3339), err)
	}
	return nil
}
