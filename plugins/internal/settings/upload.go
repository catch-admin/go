package settings

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"image"
	"image/png"
	"mime"
	"slices"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type Upload struct {
	FileKB             int      `json:"file_kb" description:"文件大小上限，KB"`
	Extensions         []string `json:"extensions" description:"允许的文件扩展名"`
	ExcelRetentionDays int      `json:"excel_retention_days" description:"Excel 任务保留天数"`
	ImageKB            int      `json:"image_kb" description:"图片大小上限，KB"`
	ImageExtensions    []string `json:"image_extensions" description:"允许的图片扩展名"`
	JPEGQuality        int      `json:"jpeg_quality" description:"JPEG 图片质量"`
	Watermark          string   `json:"watermark" request:"optional,nullable" description:"图片水印"`
	AvatarKB           int      `json:"avatar_kb" description:"头像大小上限，KB"`
}

var UploadOptions = laravel.Once(func(ctx context.Context) (Upload, error) {
	images := []string{"jpg", "png", "gif", "bmp", "webp"}
	return Read(ctx, "upload", Upload{
		AvatarKB: 2048, ImageKB: 5120, FileKB: 10240,
		ExcelRetentionDays: 7,
		ImageExtensions:    images,
		Extensions:         append(images, "pdf", "txt", "csv", "xls", "xlsx", "doc", "docx", "zip"),
	})
})

// FileExtensions excludes images disabled by the global image policy.
func (f Upload) FileExtensions() []string {
	return slices.DeleteFunc(slices.Clone(f.Extensions), func(ext string) bool {
		return strings.HasPrefix(mime.TypeByExtension("."+ext), "image/") && !slices.Contains(f.ImageExtensions, ext)
	})
}

func (f *Upload) Rules() validation.Rules {
	images := slices.DeleteFunc(slices.Clone(f.Extensions), func(ext string) bool {
		return !IsRasterImage(mime.TypeByExtension("." + ext))
	})
	return validation.For(f,
		rule.Field(&f.FileKB, rule.Required, rule.Min(1), rule.Max(15360)),
		rule.Field(&f.ExcelRetentionDays, rule.Required, rule.Min(0), rule.Max(3650)),
		rule.Field(&f.ImageKB, rule.Required, rule.Min(1), rule.LTE(&f.FileKB).Message("system.settings.image_limit")),
		rule.Field(&f.AvatarKB, rule.Required, rule.Min(1), rule.LTE(&f.ImageKB).Message("system.settings.avatar_limit")),
		rule.Field(&f.Extensions, rule.Bail, rule.Required, rule.Max(64), rule.Each(rule.Required, rule.Regex(`^[a-z0-9]{1,12}$`), rule.Distinct)),
		rule.Field(&f.ImageExtensions, rule.Bail, rule.Required, rule.Max(64), rule.Each(rule.Required, rule.In(images...).Message("system.settings.image_format"), rule.Distinct)),
		rule.Field(&f.JPEGQuality, rule.Required, rule.Min(0), rule.Max(100)),
		rule.Field(&f.Watermark, rule.Func(func(ctx context.Context, field validation.Field) error {
			_, err := f.WatermarkImage()
			if err != nil {
				return field.Fail("system.settings.watermark")
			}
			return nil
		})),
	)
}

func (f Upload) WatermarkImage() (image.Image, error) {
	if f.Watermark == "" {
		return nil, nil
	}
	data, ok := strings.CutPrefix(f.Watermark, "data:image/png;base64,")
	if !ok || len(data) > base64.StdEncoding.EncodedLen(32<<10) {
		return nil, errors.New("invalid watermark data")
	}
	raw, err := base64.StdEncoding.DecodeString(data)
	if err != nil || len(raw) > 32<<10 {
		return nil, errors.New("invalid watermark size")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(raw))
	if err != nil || cfg.Width > 256 || cfg.Height > 256 {
		return nil, errors.New("invalid watermark dimensions")
	}
	return png.Decode(bytes.NewReader(raw))
}

func IsRasterImage(contentType string) bool {
	return slices.Contains([]string{"image/jpeg", "image/png", "image/gif", "image/webp", "image/bmp"}, contentType)
}
