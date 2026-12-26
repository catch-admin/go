package system_test

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"plugins/internal/plugintest"
	"plugins/internal/settings"
	"plugins/system/commands"
)

func TestLoginLogFiltersRespectAccountVisibility(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	member.GetJSON("/admin/login-logs").AssertForbidden()
	list := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.login-logs.index"))
	plugintest.GrantMemberPermissions(t, manager, list)

	const logs = "/admin/login-logs"
	manager.GetJSON(logs+"?account=mem&status=1").AssertOK().AssertJSONPath("total", 1).AssertJSONPath("data.0.account", "member").
		AssertJSONPath("data.0.status", 1).AssertJSONMissingPath("data.0.admin")
	member.GetJSON(logs+"?account=manager").AssertOK().AssertJSONPath("total", 0)
	member.GetJSON(logs+"?current=2&size=1").AssertOK().AssertJSONPath("total", 1).AssertJSONCount("data", 0)
}

func TestOperationLogMasksContactFields(t *testing.T) {
	client, manager := plugintest.Manager(t)
	input := plugintest.EditorAccount()
	input["contact"] = map[string]string{"Email": "nested@example.test"}
	manager.PostJSON("/admin/admins", input).AssertOK()
	client.AssertDatabaseHas("admin", db.Values{"username": "editor", "email": input["email"], "mobile": input["mobile"]})
	manager.GetJSON("/admin/operation-logs").AssertOK().AssertJSONPath("data.0.params", map[string]any{
		"username": "editor", "email": "***", "mobile": "***", "contact.Email": "***", "status": 1,
	})
}

func TestOperationLogFilters(t *testing.T) {
	client, manager := plugintest.Manager(t)
	ctx := client.Context()
	const endpoint = "/admin/settings/operation_log"
	manager.GetJSON("/admin/settings").AssertOK().AssertJSONPathWhere("data.log_actions", func(actions []string) bool {
		return slices.Contains(actions, "permission.admins.index") && !slices.Contains(actions, "permission.settings.update")
	})
	options := settings.OperationLog{
		Enabled: true, RecordParams: true, MaxBytes: 5000, ExcludeFields: []string{}, Methods: []string{"GET"},
		ExcludeActions: []string{"permission.roles.index"}, SlowMS: 100,
	}
	manager.PutJSON(endpoint, options).AssertOK().AssertJSONPath("data.slow_ms", 100)
	manager.GetJSON("/admin/roles").AssertOK()
	client.AssertDatabaseMissing("admin_operation_logs", db.Values{"action": "permission.roles.index"})
	manager.GetJSON("/admin/admins").AssertOK()
	if _, err := db.Table("admin_operation_logs").WhereEq("action", "permission.admins.index").Update(ctx, db.Values{"duration": 100}); err != nil {
		t.Fatal(err)
	}
	manager.GetJSON("/admin/operation-logs?action=permission.admins.index").AssertOK().AssertJSONPath("data.0.slow", true)
	manager.GetJSON("/admin/operation-logs?action=permission.admin_.index").AssertOK().AssertJSONPath("total", 0)
	options.Methods, options.ExcludeActions = []string{"POST"}, []string{}
	manager.PutJSON(endpoint, options).AssertOK()
	manager.GetJSON("/admin/roles").AssertOK()
	client.AssertDatabaseMissing("admin_operation_logs", db.Values{"action": "permission.roles.index"})
	client.AssertDatabaseHas("admin_operation_logs", db.Values{"action": "permission.settings.update", "params": nil})
	options.ExcludeActions = []string{"permission.settings.update"}
	manager.PutJSON(endpoint, options).AssertUnprocessable()
	options.ExcludeActions = []string{"removed.reports.index"}
	if err := settings.Set(ctx, "operation_log", options); err != nil {
		t.Fatal(err)
	}
	manager.PutJSON(endpoint, options).AssertUnprocessable().AssertJSONCount("data.exclude_actions", 1)
	options.ExcludeActions, options.Methods = []string{}, []string{"DELETE", "BAD"}
	manager.PutJSON(endpoint, options).AssertUnprocessable()
	options.Methods, options.LoginRetentionDays = []string{"GET"}, -1
	manager.PutJSON(endpoint, options).AssertUnprocessable()
}

func TestPruneLogs(t *testing.T) {
	for name, tc := range map[string]struct{ login, operation, loginLeft, operationLeft int }{
		"disabled": {0, 0, 1, 1}, "login": {30, 60, 0, 1}, "operation": {0, 30, 1, 0},
	} {
		t.Run(name, func(t *testing.T) {
			client, manager := plugintest.Manager(t)
			ctx := client.Context()
			manager.GetJSON("/admin/roles").AssertOK()
			if err := settings.Set(ctx, "operation_log", map[string]any{
				"login_retention_days": tc.login, "operation_retention_days": tc.operation,
			}); err != nil {
				t.Fatal(err)
			}
			if name == "login" {
				rows := make([]db.Values, 1000)
				for i := range rows {
					rows[i] = db.Values{"account": "expired", "ip": "127.0.0.1", "status": 1, "login_at": time.Now().UTC()}
				}
				if err := db.Table("admin_login_logs").Insert(ctx, rows...); err != nil {
					t.Fatal(err)
				}
			}
			client.Travel(31 * 24 * time.Hour)
			if err := commands.PruneLogs(ctx); err != nil {
				t.Fatal(err)
			}
			client.AssertDatabaseCount("admin_login_logs", tc.loginLeft)
			client.AssertDatabaseCount("admin_operation_logs", tc.operationLeft)
		})
	}
}

func TestUploadPolicy(t *testing.T) {
	client, manager := plugintest.Manager(t)
	ctx := client.Context()
	const endpoint = "/admin/settings/upload"
	const profile = "/admin/user/profile"
	options, err := settings.UploadOptions(ctx)
	if err != nil {
		t.Fatal(err)
	}
	manager.PutJSON(endpoint, options).AssertOK()
	options.Extensions = []string{"jpg", "png", "gif", "pdf"}
	options.ImageExtensions = []string{"pdf"}
	manager.PutJSON(endpoint, options).AssertUnprocessable().AssertSee("image_extensions.0")
	options.ImageExtensions = []string{"jpeg"}
	manager.PutJSON(endpoint, options).AssertUnprocessable()
	options.Extensions = append(options.Extensions, "jpeg")
	manager.PutJSON(endpoint, options).AssertOK()
	options.ImageExtensions = []string{"jpg"}
	options.AvatarKB = 1
	manager.PutJSON(endpoint, options).AssertOK()
	manager.GetJSON(profile).AssertOK().AssertJSONMissingPath("data.avatar_policy")
	manager.GetJSON("/admin/settings").AssertOK().AssertJSONPath("data.upload.extensions", options.Extensions)
	manager.GetJSON("/admin/config").AssertOK().AssertJSONPath("data.upload.avatar_kb", 1).
		AssertJSONPath("data.upload.extensions", []string{"jpg", "pdf"}).
		AssertJSONPath("data.upload.image_extensions", []string{"jpg"}).AssertJSONMissingPath("data.upload.watermark")
	fields := url.Values{"_method": {"PUT"}, "username": {"manager"}}
	file := webtest.FakeImage("avatar", "photo.png", 32, 32)
	manager.Upload(profile, fields, file).AssertUnprocessable()
	options.ImageExtensions = []string{"png", "gif"}
	options.Watermark = "data:image/png;base64,AAAA"
	manager.PutJSON(endpoint, options).AssertUnprocessable()
	mark := image.NewRGBA(image.Rect(0, 0, 1, 1))
	mark.Set(0, 0, color.RGBA{R: 255, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, mark); err != nil {
		t.Fatal(err)
	}
	options.Watermark = "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
	manager.PutJSON(endpoint, options).AssertOK()
	var previous string
	getAvatar := func(f webtest.File) []byte {
		t.Helper()
		result := manager.Upload(profile, fields, f).AssertOK().AssertJSONMissingPath("data.avatar_policy").JSON[struct {
			Data struct {
				Avatar string `json:"avatar"`
			} `json:"data"`
		}]()
		_, path, _ := strings.Cut(result.Data.Avatar, "/storage/")
		if previous != "" {
			client.Disk("public").AssertMissing(previous)
		}
		previous = path
		raw, err := storage.Use("public").Get(ctx, path)
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	marked := getAvatar(file)
	stored, err := png.Decode(bytes.NewReader(marked))
	if err != nil {
		t.Fatal(err)
	}
	if r, g, b, a := stored.At(30, 30).RGBA(); r != 65535 || g != 0 || b != 0 || a != 65535 {
		t.Fatal("missing watermark")
	}
	checkUpload := func(route string, f webtest.File, want []byte) {
		t.Helper()
		f.Field = "file"
		result := manager.Upload(route, nil, f).AssertOK().AssertJSONPath("data.size", len(want)).JSON[uploadResult]().Data
		client.Disk("local").AssertContents(result.Disk+"/"+result.Path, string(want))
		client.AssertDatabaseHas("admin_files", db.Values{"id": result.ID, "object_key": result.Path, "size_bytes": len(want)})
	}
	for _, route := range []string{uploadFile, uploadImage} {
		checkUpload(route, file, marked)
		manager.Upload(route, nil, webtest.FakeImage("file", "wide.png", 4097, 1)).AssertUnprocessable().AssertJSONCount("data.file", 1)
	}
	buf.Reset()
	if err := gif.Encode(&buf, mark, nil); err != nil {
		t.Fatal(err)
	}
	checkUpload(uploadImage, webtest.File{Name: "icon.gif", Content: buf.Bytes()}, buf.Bytes())

	options.ImageExtensions, options.Watermark, options.JPEGQuality = []string{"jpg"}, "", 40
	manager.PutJSON(endpoint, options).AssertOK()
	src := image.NewRGBA(image.Rect(0, 0, 96, 96))
	for y := range 96 {
		for x := range 96 {
			src.Set(x, y, color.RGBA{R: uint8(x * y), G: uint8(x * 10), B: uint8(y * 7), A: 255})
		}
	}
	buf.Reset()
	if err := jpeg.Encode(&buf, src, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	jpg := webtest.File{Field: "avatar", Name: "photo.jpg", Content: buf.Bytes()}
	compressed := getAvatar(jpg)
	if len(compressed) <= options.AvatarKB*1024 {
		t.Fatal("expected compressed JPEG larger than the frontend avatar limit")
	}
	checkUpload(uploadImage, jpg, compressed)
	manager.Upload(uploadFile, nil, webtest.File{Field: "file", Name: "disabled.jpeg", Content: buf.Bytes()}).AssertUnprocessable()
	if len(compressed) >= buf.Len() {
		t.Fatal("JPEG was not compressed")
	}
	options.ImageKB = 1
	manager.PutJSON(endpoint, options).AssertOK()
	manager.Upload(profile, fields, jpg).AssertUnprocessable().AssertJSONCount("data.avatar", 1)
	options.ImageKB, options.AvatarKB = 512, 512
	options.Extensions = append(options.Extensions, "jfif")
	options.ImageExtensions = []string{"jfif"}
	manager.PutJSON(endpoint, options).AssertOK()
	for _, route := range []string{uploadFile, uploadImage} {
		checkUpload(route, webtest.File{Name: "photo.jfif", Content: jpg.Content}, compressed)
		manager.Upload(route, nil, webtest.File{Field: "file", Name: "renamed.jfif", Content: file.Content}).AssertUnprocessable()
	}
	options.ImageKB = 1
	manager.PutJSON(endpoint, options).AssertUnprocessable()
	options.ImageKB, options.Extensions = 512, []string{"png"}
	manager.PutJSON(endpoint, options).AssertUnprocessable()
	manager.PutJSON(endpoint, map[string]any{"avatar_kb": nil}).AssertUnprocessable()
}
