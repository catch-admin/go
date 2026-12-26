package handlers

import (
	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"plugins/admin/enums"
	"plugins/system/handlers/requests"
	"plugins/system/internal/storageconfig"
	"plugins/system/models"
	"plugins/system/systemerr"
)

type FileStorage struct{}
type DefaultFileStorage struct{}
type FileStorageStatus struct{}

type StorageRow struct {
	models.FileStorage
	Default        bool `json:"default"`
	Enabled        bool `json:"enabled"`
	Passed         bool `json:"passed"`
	HasCredentials bool `json:"has_credentials"`
}

type StorageSaved struct {
	ID       int64  `json:"id"`
	Code     string `json:"code"`
	IsPublic bool   `json:"is_public"`
}

type StorageID struct {
	ID int64 `json:"id"`
}

func (FileStorage) Index(r *web.Request) *web.Response {
	rows, err := models.StorageList().Get[struct {
		models.FileStorage
		ConfiguredID *int64
	}](db.Writer(r))
	if err != nil {
		return api.Fail(err)
	}
	data := make([]StorageRow, len(rows))
	for i, row := range rows {
		data[i] = StorageRow{
			FileStorage:    row.FileStorage,
			HasCredentials: row.ConfiguredID != nil,
			Default:        row.DefaultSlot != nil,
			Enabled:        row.Status == enums.StatusEnabled,
			Passed:         row.Passed(),
		}
	}
	return api.OK(data).WithHeader("Cache-Control", "no-store")
}

func (FileStorage) Store(r *web.Request) *web.Response {
	f, err := requests.ValidateStoreStorage(r)
	if err != nil {
		return api.Fail(err)
	}
	return savedStorage(storageconfig.Create(r, f.CheckID))
}

func (FileStorage) Update(r *web.Request) *web.Response {
	id, f, err := storageChange[requests.UpdateStorage](r)
	if err != nil {
		return api.Fail(err)
	}
	return savedStorage(storageconfig.Update(r, id, f.Version, f.CheckID))
}

func (FileStorageStatus) Update(r *web.Request) *web.Response {
	id, f, err := storageChange[requests.StorageStatus](r)
	if err != nil {
		return api.Fail(err)
	}
	if f.Enabled {
		return savedStorage(storageconfig.Enable(r, id, f.Version, f.CheckID))
	}
	if err := storageconfig.Disable(r, id, f.Version); err != nil {
		return api.Fail(err)
	}
	return api.OK(nil)
}

func (DefaultFileStorage) Update(r *web.Request) *web.Response {
	id, f, err := storageChange[requests.DefaultStorage](r)
	if err != nil {
		return api.Fail(err)
	}
	f.ID = id
	if err := storageconfig.SetDefault(r, storageconfig.DefaultChange(f)); err != nil {
		return api.Fail(err)
	}
	return api.OK(StorageID{ID: id})
}

func storageChange[T any](r *web.Request) (int64, T, error) {
	var form T
	id, err := r.PathInt("id")
	if err != nil {
		return 0, form, err
	}
	err = r.ValidateInto(&form)
	return id, form, err
}

func savedStorage(row models.FileStorage, err error) *web.Response {
	if db.IsUniqueViolation(err) {
		return api.Fail(systemerr.StorageDuplicate)
	}
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(StorageSaved{ID: row.ID, Code: row.Code, IsPublic: row.IsPublic})
}
