package uploads

import (
	"context"
	"io"
	"mime"
	"path"
	"strings"
	"unicode/utf8"

	"go.laravel.com/lang"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"plugins/admin/adminerr"
	"plugins/internal/settings"
)

func Validate(ctx context.Context, file *web.Upload, imageOnly bool, extra ...validation.Rule) error {
	options, err := settings.UploadOptions(ctx)
	if err != nil {
		return err
	}
	var input struct {
		File validation.File `json:"file"`
	}
	var format string
	if file != nil {
		if utf8.RuneCountInString(file.Name) > 255 {
			return adminerr.InvalidField("file", lang.Get(ctx, "admin.upload.filename"))
		}
		input.File = uploadFile{file}
		format = path.Ext(file.Name)
		imageOnly = imageOnly || strings.HasPrefix(file.ContentType(), "image/")
		if imageOnly {
			format = mime.TypeByExtension(format)
		}
	}
	rules := []validation.Rule{
		rule.Bail, rule.Required,
		rule.Min(1.0 / 1024).Message("admin.upload.empty"), rule.Max(options.FileKB),
		rule.Extensions(options.FileExtensions()...), rule.Mimes(format).Message("admin.upload.mismatch"),
		rule.When(imageOnly, rule.Image, rule.Max(options.ImageKB), rule.Extensions(options.ImageExtensions...)),
	}
	invalid, err := validation.Validate(ctx, &input, rule.Field(&input.File, append(rules, extra...)...))
	if err != nil {
		return err
	}
	if len(invalid) > 0 {
		return &web.InputError{Fields: invalid}
	}
	return nil
}

// Direct struct validation needs the same file metadata as multipart request validation.
type uploadFile struct{ *web.Upload }

func (f uploadFile) Name() string                 { return f.Upload.Name }
func (f uploadFile) Size() int64                  { return f.Upload.Size }
func (f uploadFile) Open() (io.ReadCloser, error) { return f.Upload.Open() }
