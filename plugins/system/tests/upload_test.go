package system_test

import (
	"bytes"
	"context"
	"errors"
	"net/url"
	"path"
	"strings"
	"testing"

	"go.catchadmin.com/catchadmin/plugin"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/eventtest"
	"go.laravel.com/webtest"

	"plugins/internal/plugintest"
	"plugins/internal/settings"
	"plugins/system/events"
	"plugins/system/files"
)

const (
	uploadFile  = "/admin/upload/file"
	uploadImage = "/admin/upload/image"
)

type uploadResult struct {
	Data struct {
		ID           int64  `json:"id"`
		Disk         string `json:"disk"`
		Path         string `json:"path"`
		OriginalName string `json:"original_name"`
		MimeType     string `json:"mime_type"`
		Size         int64  `json:"size"`
	} `json:"data"`
}

func TestUploadDispatchesStoredFile(t *testing.T) {
	var received []events.FileUploaded
	listener := plugin.Entry{
		Manifest: plugin.Manifest{ID: "library", Version: "1.0.0", Requires: map[string]string{"admin": "*"}},
		Plugin: plugin.Definition{Listeners: []plugin.Listener{
			plugin.Listen(func(_ context.Context, e events.FileUploaded) error {
				received = append(received, e)
				return nil
			}),
		}},
	}
	client, manager := plugintest.Manager(t, listener)
	client.Command("catch:plugin:enable library").AssertSuccessful()
	day := plugintest.FreezeStorageDay(client)
	photo := webtest.FakeImage("file", "photo.png", 32, 32)
	sheet := webtest.File{Field: "file", Name: "positions.xlsx", Content: []byte(manager.Get(positionTemplate).AssertOK().Body)}
	creator := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "manager"))
	for i, tc := range []struct {
		endpoint, prefix, mime string
		file                   webtest.File
	}{
		{uploadFile, "files/", "text/plain", webtest.File{Field: "file", Name: "notes.txt", Content: []byte("sample text")}},
		{uploadFile, "files/", "image/png", photo},
		{uploadFile, "files/", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet", sheet},
		{uploadImage, "images/", "image/png", photo},
	} {
		fields := url.Values{"disk": {"public"}, "path": {"override"}, "creator_id": {"999"}}
		result := manager.Upload(tc.endpoint, fields, tc.file).AssertOK().AssertJSONPath("code", 200).
			AssertJSONMissingPath("data.creator_id").AssertJSONMissingPath("data.folder_id").JSON[uploadResult]().Data
		if result.ID == 0 || result.Disk != "local" || path.Dir(result.Path) != tc.prefix+day || strings.HasSuffix(result.Path, tc.file.Name) ||
			result.OriginalName != tc.file.Name || result.MimeType != tc.mime || result.Size != int64(len(tc.file.Content)) {
			t.Fatalf("unexpected upload metadata: %+v", result)
		}
		if len(received) != i+1 || received[i].File.ID != result.ID || received[i].File.CreatorID != creator {
			t.Fatalf("expected one matching event per upload, got %+v", received)
		}
		client.Disk("local").AssertContents(result.Disk+"/"+result.Path, string(tc.file.Content))
		client.Disk("public").AssertMissing(result.Disk + "/" + result.Path)
	}

	ctx := client.Context()
	if _, err := db.Table("admin_file_storages").WhereEq("code", "local").Update(ctx, db.Values{"default_slot": nil}); err != nil {
		t.Fatal(err)
	}
	manager.Upload(uploadImage, nil, webtest.FakeImage("file", "photo.png", 1, 1)).AssertStatus(503)
	if len(received) != 4 {
		t.Fatal("failed upload dispatched an event")
	}
	first := received[0]
	data, err := files.Get(ctx, first.File)
	if err != nil || string(data) != "sample text" {
		t.Fatalf("cannot read original upload from event: %v", err)
	}
	manager.PostJSON(fileDeletions, map[string]any{"ids": []int64{first.File.ID}}).AssertOK()
	if err := event.Dispatch(ctx, first); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseMissing("admin_files", db.Values{"object_key": first.File.ObjectKey})
}

func TestUploadUsesCurrentRules(t *testing.T) {
	client, manager := plugintest.Manager(t)
	dispatched := eventtest.New(client, eventtest.Only(events.FileUploaded{}))
	options := settings.Upload{
		FileKB: 2, ImageKB: 1, AvatarKB: 1,
		Extensions: []string{"txt", "pdf", "png", "jpg"}, ImageExtensions: []string{"jpg"},
	}
	manager.PutJSON("/admin/settings/upload", options).AssertOK().AssertJSONPath("code", 200)
	image := webtest.FakeImage("file", "photo.png", 1, 1)
	text := webtest.File{Field: "file", Name: "notes.txt", Content: []byte("sample text")}
	for _, endpoint := range []string{uploadFile, uploadImage} {
		manager.PostJSON(endpoint, nil).AssertUnprocessable()
		manager.Upload(endpoint, nil, image).AssertUnprocessable()
		manager.Upload(endpoint, nil, text, image).AssertStatus(413)
	}
	manager.Upload(uploadImage, nil, text).AssertUnprocessable()
	manager.Upload(uploadFile, nil, webtest.File{Field: "file", Name: "empty.txt"}).AssertUnprocessable()
	manager.Upload(uploadFile, nil, webtest.File{Field: "file", Name: "fake.pdf", Content: text.Content}).AssertUnprocessable()
	manager.Upload(uploadFile, nil, webtest.File{Field: "file", Name: "file.txt", Content: bytes.Repeat([]byte("x"), 2049)}).AssertUnprocessable()
	options.ImageExtensions = []string{"png"}
	manager.PutJSON("/admin/settings/upload", options).AssertOK().AssertJSONPath("code", 200)
	large := image
	large.Content = append(large.Content, make([]byte, 1024)...)
	for _, endpoint := range []string{uploadFile, uploadImage} {
		manager.Upload(endpoint, nil, large).AssertUnprocessable()
	}
	dispatched.AssertNotDispatched[events.FileUploaded]()
	manager.Upload(uploadImage, nil, image).AssertOK()
	manager.Upload(uploadFile, nil, image).AssertOK()
	dispatched.AssertDispatchedTimes[events.FileUploaded](2)
}

func TestUploadRequiresLoginWithoutFileManagement(t *testing.T) {
	client, _ := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	image := webtest.FakeImage("file", "photo.png", 1, 1)
	for endpoint, action := range map[string]string{uploadFile: "permission.upload.file", uploadImage: "permission.upload.image"} {
		client.Upload(endpoint, nil, image).AssertUnauthorized()
		member.Upload(endpoint, nil, image).AssertOK().AssertJSONPath("data.disk", "local")
		client.AssertDatabaseHas("admin_operation_logs", db.Values{"action": action, "plugin_id": "system", "http_code": 200})
	}
	member.GetJSON(fileList).AssertForbidden()
	member.PostJSON(fileMoves, nil).AssertForbidden()
	member.PostJSON(fileDeletions, nil).AssertForbidden()
	client.AssertDatabaseCount("admin_files", 2)
}

func TestUploadReportsListenerFailure(t *testing.T) {
	failure := errors.New("notification failed")
	client, manager := plugintest.Manager(t, plugin.Entry{
		Manifest: plugin.Manifest{ID: "library", Version: "1.0.0", Requires: map[string]string{"admin": "*"}},
		Plugin: plugin.Definition{Listeners: []plugin.Listener{
			plugin.Listen(func(context.Context, events.FileUploaded) error { return failure }),
		}},
	})
	client.Command("catch:plugin:enable library").AssertSuccessful()
	manager.Upload(uploadImage, nil, webtest.FakeImage("file", "photo.png", 1, 1)).AssertOK().AssertJSONPath("code", 200)
	client.AssertReported(failure)
	client.AssertDatabaseCount("admin_files", 1)
}
