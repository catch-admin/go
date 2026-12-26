package handlers

import (
	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/web"

	"plugins/system/internal/disks"
)

type FileStorageProvider struct{}

func (FileStorageProvider) Index(r *web.Request) *web.Response {
	return api.OK(disks.Providers())
}
