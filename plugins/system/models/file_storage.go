package models

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"plugins/admin/enums"
	"plugins/system/systemerr"
)

type FileStorage struct {
	model.Model

	ID            int64        `json:"id"`
	CreatorID     int64        `json:"-"`
	Code          string       `json:"code"`
	Name          string       `json:"name"`
	Provider      string       `json:"provider"`
	Region        *string      `json:"region"`
	Bucket        *string      `json:"bucket"`
	AccessKey     *string      `json:"-"`
	SecretKey     *string      `json:"-"`
	Status        enums.Status `json:"status"`
	DefaultSlot   *int         `json:"-"`
	IsPublic      bool         `json:"is_public"`
	DirectEnabled bool         `json:"direct"`
	CheckedAt     *time.Time   `json:"checked_at"`
	CheckResult   *string      `json:"check_result"`
	Version       int64        `json:"version"`
	CreatedAt     *time.Time   `json:"-"`
	UpdatedAt     *time.Time   `json:"-"`
}

func (*FileStorage) TableName() string { return "admin_file_storages" }

func (s FileStorage) Passed() bool { return s.CheckResult != nil && *s.CheckResult == "passed" }

func FileStorageMetadata() *db.Query {
	return model.Query[FileStorage]().Select(
		"id", "code", "name", "provider", "region", "bucket", "status", "default_slot",
		"is_public", "direct_enabled", "checked_at", "check_result", "version",
	)
}

func StorageList() *db.Query {
	configured := model.Query[FileStorage]().WhereNe("access_key", "").WhereNe("secret_key", "").Select("id")
	return FileStorageMetadata().
		LeftJoinSub(configured, "configured", "configured.id", "=", "admin_file_storages.id").
		Select("configured.id as configured_id").OrderBy("admin_file_storages.id")
}

// A probe records its result without changing the configuration timestamp.
type storageCheck struct {
	model.Model
	ID          int64
	Version     int64
	CheckedAt   *time.Time
	CheckResult *string
}

func (storageCheck) TableName() string { return (&FileStorage{}).TableName() }

func RecordStorageCheck(ctx context.Context, row FileStorage, at time.Time, result string) (int64, error) {
	return model.Query[storageCheck]().WhereEq("id", row.ID).WhereEq("version", row.Version).
		WhereGroup(func(q *model.Builder[storageCheck]) *model.Builder[storageCheck] {
			return q.WhereNull("checked_at").OrWhereLe("checked_at", at)
		}).Update(ctx, db.Values{"checked_at": at, "check_result": result})
}

func FileStorageVersion(ctx context.Context, id, version int64) (FileStorage, error) {
	row, err := FileStorageMetadata().WhereEq("id", id).First[FileStorage](db.Writer(ctx))
	if err == nil && row.Version != version {
		return FileStorage{}, systemerr.StorageConflict
	}
	return row, err
}

func ChangeStorage(ctx context.Context, id, version int64, change func(context.Context, FileStorage, db.Values) error) error {
	return db.Transaction(ctx, func(tx context.Context) error {
		row, err := FileStorageMetadata().WhereEq("id", id).LockForUpdate().First[FileStorage](tx)
		if err != nil {
			return err
		}
		if row.Version != version {
			return systemerr.StorageConflict
		}
		changes := db.Values{}
		if err := change(tx, row, changes); err != nil {
			return err
		}
		if len(changes) == 0 {
			return nil
		}
		changes["version"] = row.Version + 1
		return model.Update(tx, &row, changes)
	})
}
