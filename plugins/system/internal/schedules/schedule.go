package schedules

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/plugin"
	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"plugins/admin/enums"
	"plugins/system/files"
	"plugins/system/models"
	"plugins/system/systemerr"
)

func CheckStorage(ctx context.Context, _ json.RawMessage) error {
	_, err := files.Default(ctx)
	if err != nil {
		return fmt.Errorf("%w: %w", errStorage, err)
	}
	return nil
}

var errStorage = errors.New("failed to load default storage settings")

func Load(ctx context.Context) ([]plugin.ScheduledTask, error) {
	rows, err := model.Query[models.Schedule]().WhereEq("status", enums.StatusEnabled).OrderBy("id").Get(db.Writer(ctx))
	if err != nil {
		return nil, err
	}
	tasks := make([]plugin.ScheduledTask, 0, len(rows))
	for _, row := range rows {
		tasks = append(tasks, task(row))
	}
	return tasks, nil
}

func task(row models.Schedule) plugin.ScheduledTask {
	return plugin.ScheduledTask{
		ID:      row.ID,
		Name:    row.Name,
		Handler: row.Handler,
		Cron:    row.Cron,
		Params:  json.RawMessage(row.Params),
		Options: row.Options.V,
	}
}

func Run(ctx context.Context, row models.Schedule, adminID int64) (*models.ScheduleRun, error) {
	run, err := Start(ctx, row, &adminID)
	if err != nil {
		return nil, err
	}
	cause := invoke(ctx, task(row))
	if err := Finish(ctx, run, cause); err != nil {
		return nil, err
	}
	if errors.Is(cause, catchadmin.ErrScheduledTaskBusy) {
		return nil, systemerr.ScheduleBusy
	}
	if cause != nil {
		laravel.Report(ctx, cause)
	}
	return run, nil
}

// Manual runs do not pass through Laravel's scheduled callback recovery.
func invoke(ctx context.Context, scheduled plugin.ScheduledTask) (err error) {
	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("schedule %d panicked: %v", scheduled.ID, p)
		}
	}()
	return catchadmin.From(ctx).RunScheduledTask(ctx, "system", scheduled)
}

func Start(ctx context.Context, row models.Schedule, adminID *int64) (*models.ScheduleRun, error) {
	run := &models.ScheduleRun{
		ScheduleID: row.ID, Name: row.Name, Handler: row.Handler, AdminID: adminID,
		Trigger: "auto", Status: "running", StartedAt: date.Now(ctx).UTC(),
	}
	if adminID != nil {
		run.Trigger = "manual"
	}
	return run, model.Create(ctx, run)
}

func Finish(ctx context.Context, run *models.ScheduleRun, cause error) error {
	// The request or scheduler can be cancelled before the result is persisted.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	now := date.Now(ctx).UTC()
	values := db.Values{
		"finished_at": now, "duration": max(0, now.Sub(run.StartedAt).Milliseconds()), "status": "success",
	}
	if cause != nil {
		values["status"], values["error"] = "failed", failureMessage(ctx, cause)
	}
	return model.Update(ctx, run, values)
}

func failureMessage(ctx context.Context, err error) string {
	switch {
	case errors.Is(err, catchadmin.ErrScheduledTaskBusy):
		return lang.Get(ctx, "system.schedule.busy")
	case errors.Is(err, context.DeadlineExceeded):
		return lang.Get(ctx, "system.schedule.timeout")
	case errors.Is(err, context.Canceled):
		return lang.Get(ctx, "system.schedule.canceled")
	case errors.Is(err, errStorage):
		return lang.Get(ctx, "system.schedule.storage_failed")
	}
	if e, ok := errors.AsType[*web.Error](err); ok && e.Status >= 400 && e.Status < 500 && e.Message != "" {
		return str.Take(e.Message, 1024)
	}
	return lang.Get(ctx, "system.schedule.failed")
}
