package commands

import (
	"context"
	"fmt"
	"time"

	"go.catchadmin.com/catchadmin/plugin"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/schedule"

	admin "plugins/admin/models"
	"plugins/internal/settings"
)

func PruneLogsTask() plugin.ScheduledCall {
	return plugin.ScheduledCall{
		Name: "logs.prune",
		Run:  PruneLogs,
		Configure: func(t *schedule.Task) {
			t.DailyAt("19:30").OnOneRunner().WithoutOverlappingFor(10 * time.Minute)
		},
	}
}

func PruneLogs(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()
	logs, err := settings.LogOptions(ctx)
	if err != nil {
		return err
	}
	now := date.Now(ctx).UTC()
	var limits settings.PruningLogs
	if logs.LoginRetentionDays > 0 {
		limits.LoginBefore = now.AddDate(0, 0, -logs.LoginRetentionDays)
	}
	if logs.OperationRetentionDays > 0 {
		limits.OperationBefore = now.AddDate(0, 0, -logs.OperationRetentionDays)
	}
	if limits == (settings.PruningLogs{}) {
		return nil
	}
	requested := limits
	if err := event.Dispatch(ctx, &limits); err != nil {
		return fmt.Errorf("check log retention: %w", err)
	}
	if limits.LoginBefore.After(requested.LoginBefore) || limits.OperationBefore.After(requested.OperationBefore) {
		return fmt.Errorf("a log retention listener attempted to shorten a configured retention period")
	}
	if err := pruneLog[admin.LoginLog](ctx, "login_at", limits.LoginBefore); err != nil {
		return err
	}
	return pruneLog[admin.OperationLog](ctx, "created_at", limits.OperationBefore)
}

func pruneLog[T admin.LoginLog | admin.OperationLog](ctx context.Context, column string, before time.Time) error {
	if before.IsZero() {
		return nil
	}
	var row T
	expired := model.Query[T]().WhereLt(column, before)
	for ids, err := range expired.Select("id").ChunkByID[int64](db.Writer(ctx), 500, "id") {
		if err != nil {
			return fmt.Errorf("list expired %T: %w", row, err)
		}
		if _, err := expired.WhereIn("id", ids).Delete(ctx); err != nil {
			return fmt.Errorf("prune %T: %w", row, err)
		}
	}
	return nil
}
