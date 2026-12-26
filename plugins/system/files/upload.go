package files

import (
	"context"
	"errors"
	"net/http"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/lang"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"plugins/admin/auth"
	"plugins/internal/uploads"
	"plugins/system/events"
	"plugins/system/models"
)

type Options struct {
	FolderID int64 `json:"folder_id"`
}

func (o Options) validate(ctx context.Context) error {
	if o.FolderID == 0 {
		return nil
	}
	invalid, err := validation.Validate(db.Writer(ctx), &o,
		rule.Field(&o.FolderID, rule.Bail, rule.Min(0), model.Exists[models.FileFolder]().Message("system.file.missing_folder")),
	)
	if err != nil {
		return err
	}
	if len(invalid) > 0 {
		return &web.InputError{Fields: invalid}
	}
	return nil
}

// Upload stores a file for the current admin. The caller authorizes the business action.
func Upload(ctx context.Context, upload *web.Upload, options Options) (models.File, error) {
	return store(ctx, upload, options, uploads.Files)
}

// UploadImage also requires the content to pass the configured image rules.
func UploadImage(ctx context.Context, upload *web.Upload, options Options) (models.File, error) {
	return store(ctx, upload, options, uploads.Images)
}

func store(ctx context.Context, upload *web.Upload, options Options, directory string) (models.File, error) {
	admin, err := auth.Current(ctx)
	if err != nil {
		return models.File{}, err
	}
	if err := options.validate(ctx); err != nil {
		return models.File{}, err
	}
	if err := uploads.Validate(ctx, upload, directory == uploads.Images); err != nil {
		return models.File{}, err
	}
	disk, err := Default(ctx)
	if err != nil {
		return models.File{}, &web.Error{Status: http.StatusServiceUnavailable, Message: lang.Get(ctx, "system.file.disk_unavailable"), Err: err}
	}
	key, size, err := uploads.Store(ctx, upload, disk.Disk, directory, "file")
	if err != nil {
		if _, ok := errors.AsType[*web.InputError](err); ok {
			return models.File{}, err
		}
		return models.File{}, &web.Error{Status: http.StatusServiceUnavailable, Message: lang.Get(ctx, "system.file.upload_failed"), Err: err}
	}
	input := models.File{
		CreatorID: admin.ID, FolderID: options.FolderID, Disk: disk.Code, ObjectKey: key,
		OriginalName: upload.Name, MimeType: upload.ContentType(), SizeBytes: size,
	}
	file, err := register(ctx, input)
	if err != nil {
		cause := errors.Join(err, discard(ctx, input, disk.Disk))
		return models.File{}, &web.Error{Status: http.StatusServiceUnavailable, Message: lang.Get(ctx, "system.file.registration_failed"), Err: cause}
	}
	if err := event.Dispatch(ctx, events.FileUploaded{File: file}); err != nil {
		laravel.Report(ctx, err)
	}
	file.IsPublic = disk.IsPublic
	file.URL = disk.PublicURL(ctx, file.ObjectKey)
	return file, nil
}
