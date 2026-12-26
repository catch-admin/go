package requests

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"plugins/system/internal/storageconfig"
	"plugins/system/systemerr"
)

type StorageCheck storageconfig.CheckInput

func (f *StorageCheck) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Action, rule.Required, rule.In("create", "edit", "check", "enable")),
		rule.Field(&f.ID, rule.Min(0)), rule.Field(&f.Version, rule.Min(0)),
		rule.Field(&f.Name, rule.Max(64)), rule.Field(&f.Provider, rule.Max(16)),
		rule.Field(&f.Region, rule.Max(64)), rule.Field(&f.Bucket, rule.Max(63)),
		rule.Field(&f.AccessKey, rule.Max(256)), rule.Field(&f.Secret, rule.Max(512)))
}

type CompleteStorageCheck struct {
	Uploaded bool `json:"uploaded,omitzero" description:"测试文件是否上传成功"`
}

type StoreStorage struct {
	CheckID string `json:"check_id" description:"创建连接的检测凭证"`
	Version int64  `json:"version,omitzero" description:"存储版本号"`
}

type UpdateStorage struct {
	CheckID string `json:"check_id" description:"编辑连接的检测凭证"`
	Version int64  `json:"version" description:"当前存储版本号"`
}

type StorageStatus struct {
	CheckID string `json:"check_id,omitempty" description:"启用时的检测凭证"`
	Version int64  `json:"version" description:"当前存储版本号"`
	Enabled bool   `json:"enabled" description:"是否启用"`
}

func (f *UpdateStorage) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.CheckID, rule.Max(48)), rule.Field(&f.Version, rule.Min(0)))
}

func (f *StorageStatus) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CheckID, rule.Max(48)),
		rule.Field(&f.Version, rule.Min(0)),
		rule.Field(&f.Enabled, rule.Required.Message("system.storage.status_required")),
	)
}

type DefaultStorage storageconfig.DefaultChange

func (f *DefaultStorage) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Version, rule.Min(0)),
		rule.Field(&f.DefaultID, rule.Min(0)), rule.Field(&f.DefaultVersion, rule.Min(0)))
}

func ValidateStoreStorage(r *web.Request) (StoreStorage, error) {
	f, err := r.Validate[UpdateStorage]()
	if err != nil {
		return StoreStorage{}, err
	}
	if f.Version != 0 {
		return StoreStorage{}, systemerr.StorageConflict
	}
	return StoreStorage(f), nil
}
