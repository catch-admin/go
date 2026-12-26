package uploads

import (
	"bytes"
	"cmp"
	"context"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"path"
	"time"

	"github.com/disintegration/imaging"
	"go.catchadmin.com/catchadmin"
	"go.laravel.com/date"
	"go.laravel.com/lang"
	"go.laravel.com/storage"
	"go.laravel.com/str"
	"go.laravel.com/web"

	"plugins/admin/adminerr"
	"plugins/internal/settings"
)

const (
	Files  = "files/"
	Images = "images/"
	Excel  = "excel/"
)

func Directory(ctx context.Context, prefix string, at time.Time) string {
	return prefix + at.In(catchadmin.Location(ctx)).Format("2006/01/02/")
}

// Store keeps the original upload unless image processing produces a replacement.
func Store(ctx context.Context, upload *web.Upload, disk *storage.Disk, prefix, field string) (string, int64, error) {
	directory := Directory(ctx, prefix, date.Now(ctx))
	data, err := processImage(ctx, upload, field)
	if err != nil {
		return "", 0, err
	}
	if data == nil {
		key, err := upload.Store(ctx, disk, directory)
		return key, upload.Size, err
	}
	key := path.Join(directory, str.Random(40)+"."+upload.Extension())
	return key, int64(len(data)), disk.Put(ctx, key, data)
}

func processImage(ctx context.Context, upload *web.Upload, field string) ([]byte, error) {
	options, err := settings.UploadOptions(ctx)
	if err != nil || (options.JPEGQuality == 0 && options.Watermark == "") {
		return nil, err
	}
	mime := upload.ContentType()
	isJPEG := mime == "image/jpeg"
	compress := isJPEG && options.JPEGQuality > 0
	addWatermark := options.Watermark != "" && (isJPEG || mime == "image/png")
	if !compress && !addWatermark {
		return nil, nil
	}
	file, err := upload.Open()
	if err != nil {
		return nil, err
	}
	defer file.Close()
	config, format, err := image.DecodeConfig(file)
	if err != nil || (format != "jpeg" && format != "png") || config.Width > 4096 || config.Height > 4096 {
		return nil, adminerr.InvalidField(field, lang.Get(ctx, "admin.upload.format"))
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, err
	}
	src, err := imaging.Decode(file, imaging.AutoOrientation(isJPEG))
	if err != nil {
		return nil, adminerr.InvalidField(field, lang.Get(ctx, "admin.upload.decode"))
	}
	if addWatermark {
		mark, err := options.WatermarkImage()
		if err != nil {
			return nil, err
		}
		src = watermark(src, mark)
	}
	var buf bytes.Buffer
	if isJPEG {
		err = jpeg.Encode(&buf, src, &jpeg.Options{Quality: cmp.Or(options.JPEGQuality, 90)})
	} else {
		err = png.Encode(&buf, src)
	}
	if err != nil {
		return nil, err
	}
	if !addWatermark && int64(buf.Len()) >= upload.Size {
		return nil, nil
	}
	if buf.Len() > min(options.ImageKB, options.FileKB)*1024 {
		return nil, adminerr.InvalidField(field, lang.Get(ctx, "admin.upload.size"))
	}
	return buf.Bytes(), nil
}

func watermark(src, mark image.Image) image.Image {
	bounds := src.Bounds()
	dst := image.NewRGBA(bounds)
	draw.Draw(dst, bounds, src, bounds.Min, draw.Src)
	size := mark.Bounds().Size()
	limit := max(1, min(bounds.Dx(), bounds.Dy())/4)
	if side := max(size.X, size.Y); side > limit {
		w, h := max(1, size.X*limit/side), max(1, size.Y*limit/side)
		small := image.NewRGBA(image.Rect(0, 0, w, h))
		for y := range h {
			for x := range w {
				small.Set(x, y, mark.At(x*size.X/w, y*size.Y/h))
			}
		}
		mark = small
	}
	margin := limit / 8
	end := bounds.Max.Sub(image.Pt(margin, margin))
	draw.Draw(dst, image.Rectangle{Min: end.Sub(mark.Bounds().Size()), Max: end}, mark, mark.Bounds().Min, draw.Over)
	return dst
}
