package handlers

import (
	"errors"
	"net/http"

	"go.catchadmin.com/catchadmin/api"
	"go.laravel.com/web"

	"plugins/system/files"
	"plugins/system/handlers/requests"
)

type FileUpload struct{}
type ImageUpload struct{}

type UploadResponse struct {
	ID           int64  `json:"id"`
	Disk         string `json:"disk"`
	Path         string `json:"path"`
	OriginalName string `json:"original_name"`
	MimeType     string `json:"mime_type"`
	Size         int64  `json:"size"`

	IsPublic bool    `json:"is_public"`
	URL      *string `json:"url"`
}

func (FileUpload) Store(r *web.Request) *web.Response {
	return storeUpload(r, false)
}

func (ImageUpload) Store(r *web.Request) *web.Response {
	return storeUpload(r, true)
}

func storeUpload(r *web.Request, imageOnly bool) *web.Response {
	form, err := r.Bind[requests.Upload]()
	if err != nil {
		return api.Fail(err)
	}
	store := files.Upload
	if imageOnly {
		store = files.UploadImage
	}
	file, err := store(r, form.File, files.Options{FolderID: form.FolderID})
	if err != nil {
		if failure, ok := errors.AsType[*web.Error](err); ok && failure.Status == http.StatusServiceUnavailable {
			r.Report(failure.Err)
			return api.Fail(failure.Message, failure.Status)
		}
		return api.Fail(err)
	}
	return api.OK(UploadResponse{
		ID: file.ID, Disk: file.Disk, Path: file.ObjectKey,
		IsPublic: file.IsPublic, URL: file.URL,
		OriginalName: file.OriginalName, MimeType: file.MimeType, Size: file.SizeBytes,
	})
}
