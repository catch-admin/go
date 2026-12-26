package system_test

import (
	"strings"
	"testing"

	"go.catchadmin.com/catchadmin/tests/testapp"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/webtest"

	"plugins/internal/plugintest"
	"plugins/system/internal/disks"
	"plugins/system/models"
)

func TestUnsupportedProviderUpload(t *testing.T) {
	client, manager := plugintest.Manager(t)
	_, err := db.Table("admin_file_storages").WhereEq("default_slot", 1).Update(client.Context(), db.Values{"provider": "custom"})
	if err != nil {
		t.Fatal(err)
	}
	manager.Upload(uploadFile, nil, webtest.File{Field: "file", Name: "notes.txt", Content: []byte("sample text")}).AssertStatus(503)
}

func TestDiskConfigCollision(t *testing.T) {
	opts := plugintest.Options()
	root := t.TempDir()
	opts.Configure = func(cfg *config.Config, _ *config.Env) {
		cfg.Filesystems.Disks["assets"] = config.LocalDisk{Root: root, Mount: "/images", Public: true}
	}
	client := testapp.New(t, opts)
	ctx := client.Context()
	row := models.FileStorage{Code: "assets", Provider: "custom", IsPublic: true}
	if _, err := disks.Open(ctx, row); err == nil {
		t.Fatal("unsupported provider opened a configured disk")
	}
	row.Provider = "oss"
	if _, err := disks.Open(ctx, row); err == nil {
		t.Fatal("incomplete cloud record opened a configured disk")
	}
	row.Bucket, row.Region = new("fixture-bucket"), new("cn-shanghai")
	row.AccessKey, row.SecretKey = new("fixture-key"), new("fixture-secret")
	disk, err := disks.Open(ctx, row)
	if err != nil {
		t.Fatal(err)
	}
	if link, err := disk.URL(ctx, "photo.png"); err != nil || !strings.HasSuffix(link, "fixture-bucket.s3.oss-cn-shanghai.aliyuncs.com/photo.png") {
		t.Fatalf("cloud disk: %q %v", link, err)
	}
	row.Provider = "unknown"
	if _, err := disks.Open(ctx, row); err == nil {
		t.Fatal("unknown cloud provider opened a configured disk")
	}
}
