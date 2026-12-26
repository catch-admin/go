package files

import (
	"context"
	"net/http"
	"time"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"plugins/admin/auth"
	"plugins/internal/settings"
	"plugins/system/models"
	"plugins/system/systemerr"
)

// Visible restricts file queries to active rows in the authorized action's data scope.
func Visible(scope auth.AdminScope) *model.Builder[models.File] {
	q := model.Query[models.File]().WhereNull("deleted_at")
	return scope.Apply(q, "creator_id")
}

// Find loads an attachment after the route's Permission middleware has run.
func Find(ctx context.Context, scope auth.AdminScope, id int64) (models.File, error) {
	return Visible(scope).Find(db.Writer(ctx), id)
}

// Open streams an already authorized file from its original disk. The caller closes the stream.
func Open(ctx context.Context, file models.File) (*storage.File, error) {
	disk, err := ByCode(ctx, file.Disk)
	if err != nil {
		return nil, err
	}
	return disk.ReadStream(ctx, file.ObjectKey)
}

// Get reads an authorized file up to Laravel's in-memory limit. Use Open for larger files.
func Get(ctx context.Context, file models.File) ([]byte, error) {
	disk, err := ByCode(ctx, file.Disk)
	if err != nil {
		return nil, err
	}
	return disk.Get(ctx, file.ObjectKey)
}

func Download(r *web.Request, file models.File) *web.Response {
	return serve(r, file, false)
}

// Preview falls back to attachment delivery for unsupported content types.
func Preview(r *web.Request, file models.File) *web.Response {
	inline := file.Kind == models.FileKindImage && settings.IsRasterImage(file.MimeType)
	return serve(r, file, inline)
}

type ShareQuery struct {
	Minutes string `json:"share_minutes" description:"分享链接有效分钟数"`
}

func serve(r *web.Request, file models.File, inline bool) *web.Response {
	disk, err := ByCode(r, file.Disk)
	if err != nil {
		r.Report(err)
		return api.Fail(lang.Get(r, "system.file.storage_unavailable"), http.StatusServiceUnavailable)
	}
	if query := r.URL.Query(); query.Has("share_minutes") {
		if disk.parent == nil || disk.IsPublic {
			return api.Fail(systemerr.FilePrivateOnly)
		}
		// Preserve the raw duration, including an explicitly empty value.
		share := ShareQuery{Minutes: query.Get("share_minutes")}
		ttl, err := time.ParseDuration(share.Minutes + "m")
		if err != nil || ttl <= 0 {
			return api.Fail(systemerr.FileInvalidExpiry)
		}
		link, err := disk.parent.TemporaryURL(r, disk.Code+"/"+file.ObjectKey, ttl)
		if err != nil {
			return api.Fail(err)
		}
		return api.OK(link).WithHeader("Cache-Control", "no-store")
	}
	var response *web.Response
	if inline {
		response = web.DiskFile(disk.Disk, file.ObjectKey)
	} else {
		response = web.DiskDownload(disk.Disk, file.ObjectKey, file.DisplayName)
	}
	return response.WithHeader("Content-Type", file.MimeType).WithHeader("Cache-Control", "private, no-store")
}
