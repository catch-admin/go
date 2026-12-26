package storageconfig

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"plugins/admin/enums"
	admin "plugins/admin/models"
	"plugins/system/internal/disks"
	"plugins/system/models"
	"plugins/system/systemerr"
)

func Create(ctx context.Context, checkID string) (models.FileStorage, error) {
	row, err := verified(ctx, "create", 0, 0, checkID)
	if err != nil {
		return models.FileStorage{}, err
	}
	row.Code = row.Provider + "_" + str.Random(16)
	err = model.Create(ctx, &row)
	return row, err
}

func Update(ctx context.Context, id, version int64, checkID string) (models.FileStorage, error) {
	row, err := verified(ctx, "edit", id, version, checkID)
	if err != nil {
		return models.FileStorage{}, err
	}
	err = models.ChangeStorage(ctx, id, version, func(_ context.Context, current models.FileStorage, changes db.Values) error {
		sameConnection := row.AccessKey == nil && row.DirectEnabled == current.DirectEnabled
		if sameConnection && current.Name == row.Name && current.IsPublic == row.IsPublic {
			return nil
		}
		// A rename must not replace a more recent connection check.
		if !sameConnection || current.CheckedAt == nil || current.CheckedAt.Before(*row.CheckedAt) {
			changes["checked_at"] = *row.CheckedAt
			changes["check_result"] = "passed"
		}
		changes["name"] = row.Name
		if current.Provider != disks.Local {
			changes["is_public"] = row.IsPublic
			changes["direct_enabled"] = row.DirectEnabled
		}
		if row.AccessKey != nil {
			changes["access_key"], changes["secret_key"] = row.AccessKey, row.SecretKey
		}
		return nil
	})
	return row, err
}

func Enable(ctx context.Context, id, version int64, checkID string) (models.FileStorage, error) {
	row, err := verified(ctx, "enable", id, version, checkID)
	if err != nil {
		return models.FileStorage{}, err
	}
	err = models.ChangeStorage(ctx, id, version, func(_ context.Context, current models.FileStorage, changes db.Values) error {
		if current.CheckedAt == nil || current.CheckedAt.Before(*row.CheckedAt) {
			changes["checked_at"] = *row.CheckedAt
			changes["check_result"] = "passed"
		} else if !current.Passed() {
			return systemerr.StorageCheckFailed
		}
		changes["status"] = enums.StatusEnabled
		return nil
	})
	return row, err
}

func verified(ctx context.Context, action string, id, version int64, checkID string) (models.FileStorage, error) {
	c, err := takeCandidate(ctx, admin.CurrentAdmin(ctx).ID, "verified", checkID)
	if err != nil {
		return models.FileStorage{}, err
	}
	if c.CheckedAt.IsZero() || c.Input.Action != action || c.Input.ID != id || c.Input.Version != version {
		return models.FileStorage{}, systemerr.StorageConflict
	}
	row, err := c.configuration(ctx)
	if err != nil {
		return models.FileStorage{}, err
	}
	row.CheckedAt = &c.CheckedAt
	row.CheckResult = new("passed")
	return row, nil
}

func Disable(ctx context.Context, id, version int64) error {
	return models.ChangeStorage(ctx, id, version, func(_ context.Context, row models.FileStorage, changes db.Values) error {
		if row.DefaultSlot != nil {
			return systemerr.StorageDefaultRequired
		}
		if row.Status != enums.StatusDisabled {
			changes["status"] = enums.StatusDisabled
		}
		return nil
	})
}

type DefaultChange struct {
	ID             int64 `json:"-"`
	Version        int64 `json:"version" description:"目标存储版本号"`
	DefaultID      int64 `json:"default_id" description:"原默认存储 ID"`
	DefaultVersion int64 `json:"default_version" description:"原默认存储版本号"`
}

func SetDefault(ctx context.Context, f DefaultChange) error {
	return models.ChangeStorage(ctx, f.ID, f.Version, func(ctx context.Context, row models.FileStorage, changes db.Values) error {
		if row.Status != enums.StatusEnabled || !row.Passed() {
			return systemerr.StorageNotReady
		}
		if row.DefaultSlot != nil {
			return systemerr.StorageConflict
		}
		changed, err := model.Query[models.FileStorage]().WhereEq("id", f.DefaultID).
			WhereEq("default_slot", 1).WhereEq("version", f.DefaultVersion).
			Update(ctx, db.Values{"default_slot": nil, "version": f.DefaultVersion + 1})
		if err != nil {
			return err
		}
		if changed == 0 {
			return systemerr.StorageConflict
		}
		changes["default_slot"] = 1
		return nil
	})
}
