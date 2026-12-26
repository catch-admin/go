package listeners

import (
	"context"
	"strings"

	"go.catchadmin.com/catchadmin"
	laravel "go.laravel.com"
	"go.laravel.com/schedule"

	"plugins/system/internal/schedules"
	"plugins/system/models"
)

// Laravel gives each attempt a separate scope shared by its lifecycle events.
var automaticRun = laravel.OnceFor(func(ctx context.Context, info catchadmin.ScheduledTaskInfo) (*models.ScheduleRun, error) {
	row := models.Schedule{ID: info.ID, Name: info.Name, Handler: info.Handler}
	return schedules.Start(ctx, row, nil)
})

func ScheduleStarting(ctx context.Context, e schedule.TaskStarting) error {
	_, err := scheduleRun(ctx, e.Task)
	return err
}

func ScheduleFinished(ctx context.Context, e schedule.TaskFinished) error {
	if !e.Result.Succeeded() {
		return nil // TaskFailed also covers failures before TaskStarting.
	}
	return finishRun(ctx, e.Result)
}

func ScheduleFailed(ctx context.Context, e schedule.TaskFailed) error {
	return finishRun(ctx, e.Result)
}

func finishRun(ctx context.Context, result schedule.Result) error {
	run, err := scheduleRun(ctx, result.Task)
	if err != nil || run == nil {
		return err
	}
	return schedules.Finish(ctx, run, result.Err)
}

func scheduleRun(ctx context.Context, task schedule.TaskInfo) (*models.ScheduleRun, error) {
	if !strings.HasPrefix(task.Name, "system.schedule.") {
		return nil, nil
	}
	info, ok := catchadmin.ScheduledTaskSnapshot(ctx, task.Name)
	if !ok {
		return nil, nil
	}
	return automaticRun(ctx, info)
}
