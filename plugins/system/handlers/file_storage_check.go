package handlers

import (
	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/web"

	"plugins/system/handlers/requests"
	"plugins/system/internal/storageconfig"
)

type FileStorageCheck struct{}

func (FileStorageCheck) Store(r *web.Request) *web.Response {
	form, err := r.Validate[requests.StorageCheck]()
	if err != nil {
		return api.Fail(err)
	}
	return checkResponse(storageconfig.Check(r, storageconfig.CheckInput(form)))
}

func (FileStorageCheck) Complete(r *web.Request) *web.Response {
	input, err := r.Bind[requests.CompleteStorageCheck]()
	if err != nil {
		return api.Fail(err)
	}
	return checkResponse(storageconfig.Complete(r, r.PathValue("check"), input.Uploaded))
}

func checkResponse(result storageconfig.CheckResult, err error) *web.Response {
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(result).WithHeader("Cache-Control", "no-store")
}
