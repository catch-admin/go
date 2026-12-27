package files

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/model"

	"plugins/internal/uploads"
	systemfiles "plugins/system/files"
	"plugins/system/models"
)

// DiskCache reuses successfully opened disks within one cleanup run.
type DiskCache map[string]*systemfiles.Disk

func (disks DiskCache) ByCode(ctx context.Context, code string) (*systemfiles.Disk, error) {
	if disk := disks[code]; disk != nil {
		return disk, nil
	}
	disk, err := systemfiles.ByCode(ctx, code)
	if err == nil {
		disks[code] = disk
	}
	return disk, err
}

var purgeSlots = make(chan struct{}, 4)

// BackgroundPurge limits immediate cleanup. The scheduled task retries skipped rows.
func BackgroundPurge(rows []models.File) func(context.Context) error {
	return func(ctx context.Context) error {
		select {
		case purgeSlots <- struct{}{}:
			defer func() { <-purgeSlots }()
		default:
			return nil
		}
		ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()
		return Purge(ctx, rows)
	}
}

// Purge runs after logical deletion. Keep failed rows for the scheduled retry.
func Purge(ctx context.Context, rows []models.File) error {
	disks := DiskCache{}
	var removed []int64
	var failures error
	for _, row := range rows {
		if row.Disk == "" || !(strings.HasPrefix(row.ObjectKey, uploads.Files) || strings.HasPrefix(row.ObjectKey, uploads.Images)) {
			failures = errors.Join(failures, fmt.Errorf("file %d: invalid storage location", row.ID))
			continue
		}
		disk, err := disks.ByCode(ctx, row.Disk)
		if err == nil {
			err = disk.Delete(ctx, row.ObjectKey)
		}
		if err != nil {
			failures = errors.Join(failures, fmt.Errorf("delete file %d from %s: %w", row.ID, row.Disk, err))
			continue
		}
		removed = append(removed, row.ID)
	}
	if len(removed) > 0 {
		_, err := model.Query[models.File]().WhereNotNull("deleted_at").WhereIn("id", removed).Delete(ctx)
		failures = errors.Join(failures, err)
	}
	return failures
}
