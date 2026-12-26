package disks

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/storage"

	"plugins/system/models"
)

var directoryCode = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]{0,63}$`)

func Open(ctx context.Context, row models.FileStorage) (*storage.Disk, error) {
	if row.Provider == Local {
		if row.IsPublic {
			return storage.Use("public"), nil
		}
		return storage.Use("local"), nil
	}
	if row.Region == nil || row.Bucket == nil || row.AccessKey == nil || row.SecretKey == nil {
		return nil, errors.New("storage: incomplete cloud configuration")
	}
	endpoint := Endpoint(row.Provider, *row.Region, *row.Bucket)
	if endpoint == "" || *row.AccessKey == "" || *row.SecretKey == "" {
		return nil, errors.New("storage: invalid cloud configuration")
	}
	return storage.Build(ctx, config.S3Disk{
		Bucket: *row.Bucket, Region: *row.Region, Endpoint: endpoint,
		Timeout:     time.Minute,
		Credentials: config.AWSCredentials{AccessKeyID: *row.AccessKey, SecretAccessKey: *row.SecretKey},
	})
}

func Directory(ctx context.Context, root *storage.Disk, code string) (string, error) {
	if !directoryCode.MatchString(code) || strings.EqualFold(code, "images") || strings.EqualFold(code, "private") {
		return "", errors.New("storage: invalid disk directory")
	}
	return root.Path(ctx, code)
}
