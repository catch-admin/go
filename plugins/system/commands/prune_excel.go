package commands

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.catchadmin.com/catchadmin/plugin"
	laravel "go.laravel.com"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schedule"

	"plugins/internal/settings"
	"plugins/internal/uploads"
	"plugins/system/enums"
	"plugins/system/internal/files"
	"plugins/system/models"
)

func PruneExcelTask() plugin.ScheduledCall {
	return plugin.ScheduledCall{
		Name: "excel.prune",
		Run:  pruneExcel,
		Configure: func(t *schedule.Task) {
			t.Daily().OnOneRunner().WithoutOverlappingFor(10 * time.Minute)
		},
	}
}

func pruneExcel(ctx context.Context) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	uploadSettings, err := settings.UploadOptions(ctx)
	if err != nil {
		return err
	}
	if uploadSettings.ExcelRetentionDays <= 0 {
		return nil
	}
	expired := model.Query[models.ExcelTask]().
		WhereIn("status", []enums.ExcelStatus{enums.ExcelCompleted, enums.ExcelFailed}).
		WhereLt("updated_at", date.Now(ctx).UTC().AddDate(0, 0, -uploadSettings.ExcelRetentionDays)).
		WhereGroup(func(q *model.Builder[models.ExcelTask]) *model.Builder[models.ExcelTask] {
			return q.WhereNe("source", "").OrWhereNe("output", "")
		})
	disks := files.DiskCache{}
	for rows, err := range expired.ChunkByID(db.Writer(ctx), 100) {
		if err != nil {
			return err
		}
		var cleared []int64
		for _, task := range rows {
			if err := deleteExcelFiles(ctx, disks, task); err != nil {
				laravel.Report(ctx, fmt.Errorf("prune excel task %d: %w", task.ID, err))
				continue
			}
			cleared = append(cleared, task.ID)
		}
		if len(cleared) > 0 {
			if err := models.ClearExcelTaskPaths(ctx, cleared); err != nil {
				return err
			}
		}
	}
	return nil
}

func deleteExcelFiles(ctx context.Context, disks files.DiskCache, task models.ExcelTask) error {
	disk, err := disks.ByCode(ctx, task.Disk)
	if err != nil {
		return err
	}
	for _, key := range []string{task.Source, task.Output} {
		if key == "" {
			continue
		}
		if !strings.HasPrefix(key, uploads.Excel) {
			return fmt.Errorf("invalid excel file path")
		}
		if err := disk.Delete(ctx, key); err != nil {
			return err
		}
	}
	return nil
}
