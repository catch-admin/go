package system_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"testing"

	"go.catchadmin.com/catchadmin/plugin"
	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"plugins/internal/plugintest"
	"plugins/system/commands"
	"plugins/system/events"
	"plugins/system/files"
	"plugins/system/models"
)

func TestFileStorageProviders(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	const path = "/admin/file-storage-providers"
	client.GetJSON(path).AssertUnauthorized()
	member.GetJSON(path).AssertForbidden()
	plugintest.GrantMemberPermissions(t, manager, plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.file-storages.index")))
	member.GetJSON(path).AssertOK().AssertJSONCount("data", 4).
		AssertJSONPath("data.0.code", "local").AssertJSONCount("data.0.regions", 0).
		AssertJSONPath("data.1.code", "oss").AssertJSONPath("data.1.regions.0.code", "cn-hangzhou").
		AssertJSONPath("data.1.regions.0.endpoint", "https://s3.oss-cn-hangzhou.aliyuncs.com").
		AssertJSONPath("data.2.regions.2.endpoint", "https://cos.ap-beijing.myqcloud.com").
		AssertJSONPath("data.3.regions.0.endpoint", "https://s3.cn-east-1.qiniucs.com").
		AssertJSONMissingPath("data.1.credentials")
}

func TestFilesReadRegisteredUploadFromOriginalDisk(t *testing.T) {
	client, manager := plugintest.Manager(t)
	ctx := client.Context()
	dispatched := eventtest.New(client, eventtest.Only(events.FileUploaded{}))
	input := webtest.File{Field: "file", Name: strings.Repeat("文", 251) + ".txt", Content: []byte("original")}
	result := manager.Upload(uploadFile, nil, input).AssertOK().AssertJSONMissingPath("data.creator_id").
		AssertJSONPath("data.original_name", input.Name).JSON[uploadResult]().Data
	if result.ID == 0 || result.Disk != "local" || !strings.HasPrefix(result.Path, "files/") {
		t.Fatalf("upload: %+v", result)
	}
	dispatched.AssertDispatchedTimes[events.FileUploaded](1)
	dispatched.AssertDispatched(func(e events.FileUploaded) bool {
		return e.File.ID == result.ID && e.File.ObjectKey == result.Path && e.File.CreatorID > 0
	})
	row, err := model.Find[models.File](ctx, result.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := files.ByCode(ctx, ""); err == nil {
		t.Fatal("an empty historical code resolved to the default disk")
	}
	if _, err := db.Table("admin_file_storages").WhereEq("code", "local").Update(ctx, db.Values{"default_slot": nil}); err != nil {
		t.Fatal(err)
	}
	if _, err := files.Default(ctx); err == nil {
		t.Fatal("unexpected write target")
	}
	data, err := files.Get(ctx, row)
	if err != nil || string(data) != "original" {
		t.Fatalf("get: %s %v", data, err)
	}
	stream, err := files.Open(ctx, row)
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	data, err = io.ReadAll(stream)
	if err != nil || string(data) != "original" {
		t.Fatalf("open: %s %v", data, err)
	}
	manager.Get(fmt.Sprintf("%s/%d/content?disposition=inline", fileList, row.ID)).
		AssertOK().AssertDownload(input.Name).AssertSee("original")
}

func TestFileNameLengthCheckedBeforeWrite(t *testing.T) {
	client, manager := plugintest.Manager(t)
	file := webtest.File{Field: "file", Name: strings.Repeat("a", 252) + ".txt", Content: []byte("sample")}
	image := webtest.FakeImage("file", strings.Repeat("图", 252)+".png", 1, 1)
	manager.Upload(uploadFile, nil, file).AssertUnprocessable().AssertJSONPath("data.file.0", "文件名不能超过 255 个字符")
	manager.Upload(uploadImage, nil, image).AssertUnprocessable()
	client.AssertDatabaseCount("admin_files", 0)
	for key, err := range storage.Use("local").AllFiles(client.Context(), "") {
		t.Fatalf("unexpected stored object: %s %v", key, err)
	}
}

func TestFileRegistrationFailureDiscardsUpload(t *testing.T) {
	var key string
	var blockDelete bool
	client, manager := plugintest.Manager(t, plugin.Entry{
		Manifest: plugin.Manifest{ID: "library", Version: "1.0.0", Requires: map[string]string{"admin": "*"}},
		Plugin: plugin.Definition{Listeners: []plugin.Listener{
			plugin.ListenAtDispatch(func(ctx context.Context, e model.Created[models.File]) error {
				key = e.Model.ObjectKey
				if blockDelete {
					// A directory at the object path makes the fake disk reject Delete.
					disk := storage.Use("local")
					if err := disk.Delete(ctx, e.Model.Disk+"/"+key); err != nil {
						return err
					}
					if err := disk.MakeDirectory(ctx, e.Model.Disk+"/"+key); err != nil {
						return err
					}
				}
				return errors.New("registration rejected")
			}),
		}},
	})
	client.Command("catch:plugin:enable library").AssertSuccessful()
	dispatched := eventtest.New(client, eventtest.Only(events.FileUploaded{}))
	upload := func(endpoint string) {
		t.Helper()
		key = ""
		manager.Upload(endpoint, nil, webtest.FakeImage("file", "sample.png", 2, 2)).
			AssertStatus(503).AssertJSONPath("msg", "文件登记失败")
		if key == "" {
			t.Fatal("missing upload key")
		}
		dispatched.AssertNotDispatched[events.FileUploaded]()
	}
	upload(uploadFile)
	client.Disk("local").AssertMissing("local/" + key)
	client.AssertDatabaseCount("admin_files", 0)

	blockDelete = true
	upload(uploadImage)
	client.AssertDatabaseHas("admin_files", db.Values{"disk": "local", "object_key": key})
	manager.GetJSON(fileList).AssertOK().AssertJSONPath("total", 0)
	ctx := client.Context()
	if err := storage.Use("local").DeleteDirectory(ctx, "local/"+key); err != nil {
		t.Fatal(err)
	}
	if err := commands.PruneFilesTask().Run(ctx); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("admin_files", 0)
}
