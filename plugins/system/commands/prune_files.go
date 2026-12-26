package commands

import (
	"context"
	"time"

	"go.catchadmin.com/catchadmin/plugin"
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schedule"

	"plugins/system/internal/files"
	"plugins/system/models"
)

func PruneFilesTask() plugin.ScheduledCall {
	return plugin.ScheduledCall{
		Name: "files.prune",
		Configure: func(t *schedule.Task) {
			t.EveryFiveMinutes().OnOneRunner().WithoutOverlappingFor(10 * time.Minute)
		},
		Run: func(ctx context.Context) error {
			ctx, cancel := context.WithTimeout(ctx, 4*time.Minute)
			defer cancel()
			for rows, err := range model.Query[models.File]().WhereNotNull("deleted_at").ChunkByID(db.Writer(ctx), 100) {
				if err != nil {
					return err
				}
				if err := files.Purge(ctx, rows); err != nil {
					laravel.Report(ctx, err)
				}
			}
			return nil
		},
	}
}
