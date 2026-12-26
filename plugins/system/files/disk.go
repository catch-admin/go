// Package files manages file center uploads and resolves their original storage locations.
package files

import (
	"context"
	"errors"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"plugins/admin/enums"
	"plugins/system/internal/disks"
	"plugins/system/models"
)

type Disk struct {
	*storage.Disk
	Code     string
	IsPublic bool
	parent   *storage.Disk
}

func (d *Disk) PublicURL(ctx context.Context, path string) *string {
	if !d.IsPublic || path == "" {
		return nil
	}
	disk := d.Disk
	if d.parent != nil {
		disk, path = d.parent, d.Code+"/"+path
	}
	link, err := disk.URL(ctx, path)
	if err != nil {
		laravel.Report(ctx, err)
		return nil
	}
	return &link
}

// Default selects the current write target. Persist its Code alongside the object path.
func Default(ctx context.Context) (*Disk, error) {
	return resolve(ctx, model.Query[models.FileStorage]().
		WhereEq("default_slot", 1).WhereEq("status", enums.StatusEnabled))
}

// ByCode opens a saved disk, including a disk disabled for new uploads.
func ByCode(ctx context.Context, code string) (*Disk, error) {
	if code == "" {
		return nil, errors.New("files: missing disk code")
	}
	return resolve(ctx, model.Query[models.FileStorage]().WhereEq("code", code))
}

func resolve(ctx context.Context, query *model.Builder[models.FileStorage]) (*Disk, error) {
	row, err := query.First(db.Writer(ctx))
	if err != nil {
		return nil, err
	}
	disk, err := disks.Open(ctx, row)
	if err != nil {
		return nil, err
	}
	out := &Disk{Disk: disk, Code: row.Code, IsPublic: row.IsPublic}
	if row.Provider == disks.Local {
		root, err := disks.Directory(ctx, disk, row.Code)
		if err != nil {
			return nil, err
		}
		out.parent = disk
		out.Disk, err = storage.Build(ctx, config.LocalDisk{Root: root})
		if err != nil {
			return nil, err
		}
	}
	return out, nil
}
