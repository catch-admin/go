package system_test

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/crypt"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/webtest"

	"plugins/admin/enums"
	"plugins/internal/plugintest"
	"plugins/system/files"
	"plugins/system/internal/storageconfig"
	"plugins/system/models"
)

const (
	fileStorages  = "/admin/file-storages"
	storageChecks = "/admin/file-storage-checks"
)

func TestStorageLocalCheckPermissions(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	id := plugintest.RowID(t, client, db.Table("admin_file_storages").WhereEq("code", "local"))
	input := map[string]any{"action": "check", "id": id, "version": 1}

	client.PostJSON(storageChecks, input).AssertUnauthorized()
	member.PostJSON(storageChecks, input).AssertForbidden()
	plugintest.GrantMemberPermissions(t, manager, plugintest.RowID(t, client, db.Table("admin_permissions").
		WhereEq("permission_key", "permission.file-storage-checks.store")))
	member.PostJSON(storageChecks, input).AssertOK().AssertHeader("Cache-Control", "no-store").
		AssertJSONPath("data.result", "passed").AssertJSONPath("data.check_id", "").AssertJSONMissingPath("data.upload")
	manager.GetJSON(fileStorages).AssertOK().AssertHeader("Cache-Control", "no-store").
		AssertJSONPath("data.0.passed", true).AssertJSONPath("data.0.version", 1).
		AssertJSONPath("data.0.has_credentials", false).AssertJSONPath("data.0.is_public", false)
	for path, err := range storage.Use("local").AllFiles(client.Context(), "") {
		if err != nil {
			t.Fatal(err)
		}
		t.Fatalf("probe did not clean up %s", path)
	}
	member.GetJSON(fileStorages).AssertForbidden()
	member.PostJSON(storageChecks, map[string]any{"action": "create", "provider": "local", "name": "draft"}).AssertOK()
	member.PostJSON(storageChecks, map[string]any{"action": "edit", "id": id, "version": 1, "name": "renamed"}).AssertOK()
	manager.PostJSON(storageChecks, map[string]any{"action": "edit", "id": id, "version": 1}).AssertUnprocessable()
	manager.PostJSON(storageChecks, map[string]any{"action": "check", "id": id, "version": 2}).AssertStatus(409)
}

func TestStorageCheckKeepsConfigurationTimestamp(t *testing.T) {
	c := plugintest.New(t).FreezeSecond()
	ctx := c.Context()
	row, err := model.Query[models.FileStorage]().WhereEq("code", "local").First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	c.Travel(time.Hour)
	at := c.Now().UTC()
	if n, err := models.RecordStorageCheck(ctx, row, at, "passed"); err != nil || n != 1 {
		t.Fatalf("new check affected %d rows: %v", n, err)
	}
	if n, err := models.RecordStorageCheck(ctx, row, at.Add(-time.Minute), "failed"); err != nil || n != 0 {
		t.Fatalf("older check affected %d rows: %v", n, err)
	}
	c.AssertDatabaseHas("admin_file_storages", db.Values{
		"id": row.ID, "updated_at": *row.UpdatedAt, "checked_at": at, "check_result": "passed", "version": row.Version,
	})
}

func TestStorageCheckAndWriteUseIndependentPermissions(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	id := plugintest.RowID(t, client, db.Table("admin_file_storages").WhereEq("code", "local"))
	check := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.file-storage-checks.store"))
	edit := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.file-storages.update"))
	role := plugintest.GrantMemberPermissions(t, manager, check, edit)
	input := map[string]any{"action": "edit", "id": id, "version": 1, "name": "local-edited"}
	probe := member.PostJSON(storageChecks, input).AssertOK().AssertJSONPath("data.result", "passed").JSON[struct {
		Data struct {
			CheckID string `json:"check_id"`
		} `json:"data"`
	}]()
	path := fmt.Sprintf("%s/%d", fileStorages, id)
	payload := map[string]any{"check_id": probe.Data.CheckID, "version": 1}
	manager.PutJSON(fmt.Sprintf("/admin/roles/%d", role), map[string]any{
		"name": "Reader", "code": "reader", "permission_ids": []int64{edit},
	}).AssertOK()
	member.PutJSON(path, payload).AssertOK()
	client.AssertDatabaseHas("admin_file_storages", db.Values{"id": id, "name": "local-edited", "version": 2})
	member.PostJSON(storageChecks, input).AssertForbidden()
}

func TestStorageCompletionReservesSlotBeforeConsumingToken(t *testing.T) {
	client, manager := plugintest.Manager(t)
	actor := plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "manager"))
	ctx := client.Context()
	id := plugintest.RowID(t, client, db.Table("admin_file_storages").WhereEq("code", "local"))
	probe := storageconfig.Probe{
		Actor: actor, Object: "storage-checks/retry", Sample: "sample",
		Input: storageconfig.CheckInput{Action: "check", ID: id, Version: 1},
	}
	if err := storage.Use("local").Put(ctx, probe.Object, []byte(probe.Sample)); err != nil {
		t.Fatal(err)
	}
	payload, err := crypt.Encrypt(ctx, probe)
	if err != nil {
		t.Fatal(err)
	}
	token := strings.Repeat("a", 40)
	if err := cache.Put(ctx, fmt.Sprintf("admin:storage:%d:pending:%s", actor, token), payload, time.Minute); err != nil {
		t.Fatal(err)
	}
	path := storageChecks + "/" + token + "/completion"
	input := map[string]bool{"uploaded": true}
	key := fmt.Sprintf("admin:storage:probe:%d:lock", actor)
	acquired, err := cache.Lock(key, time.Minute).Run(ctx, func(context.Context) error {
		manager.PutJSON(path, input).AssertStatus(429)
		return nil
	})
	if err != nil || !acquired {
		t.Fatalf("probe lock: acquired=%t err=%v", acquired, err)
	}
	manager.PutJSON(path, input).AssertOK().AssertJSONPath("data.result", "passed")
	manager.PutJSON(path, input).AssertStatus(409)
}

func TestStorageChecksRejectUnverifiedChanges(t *testing.T) {
	client, manager := plugintest.Manager(t)
	manager.PostJSON(storageChecks, map[string]any{
		"action": "create", "name": "Test", "provider": "oss", "region": "invalid",
		"bucket": "test-storage", "access_key": "fixture-access-key", "secret": "fixture-secret",
	}).AssertUnprocessable().AssertDontSee("fixture-access-key").AssertDontSee("fixture-secret")
	client.AssertDatabaseHas("admin_operation_logs", db.Values{
		"action": "permission.file-storage-checks.store", "params": nil,
	})
	manager.PostJSON(fileStorages, map[string]any{}).AssertUnprocessable()
	expired := strings.Repeat("a", 40)
	manager.PostJSON(fileStorages, map[string]any{"check_id": expired}).AssertStatus(409)
	completion := storageChecks + "/" + expired + "/completion"
	manager.PutJSON(completion, map[string]bool{}).AssertStatus(409)
	manager.PutJSON(completion, map[string]bool{"uploaded": true}).AssertStatus(409)
	client.AssertDatabaseHas("admin_operation_logs", db.Values{
		"action": "permission.file-storage-checks.complete", "path": completion, "params": nil,
	})
	client.AssertDatabaseCount("admin_file_storages", 1)
}

func TestStorageCheckIsBoundToActorAndUsedOnce(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	plugintest.GrantMemberPermissions(t, manager,
		plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.file-storages.status")),
		plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.file-storage-checks.store")),
	)
	// Simulate an inactive disk with the local fake so the entire check runs offline.
	disks := db.Table("admin_file_storages").WhereEq("code", "local")
	id := plugintest.RowID(t, client, disks)
	if _, err := disks.Update(client.Context(), db.Values{"status": enums.StatusDisabled, "default_slot": nil}); err != nil {
		t.Fatal(err)
	}
	status := fmt.Sprintf("%s/%d/status", fileStorages, id)
	check := manager.PostJSON(storageChecks, map[string]any{"action": "enable", "id": id, "version": 1}).
		AssertOK().AssertJSONPath("data.result", "passed").JSON[struct {
		Data struct {
			CheckID string `json:"check_id"`
		} `json:"data"`
	}]()
	input := map[string]any{"check_id": check.Data.CheckID, "version": 1, "enabled": true}
	for _, body := range []db.Values{{"version": 1}, {"version": 1, "enabled": nil}} {
		manager.PutJSON(status, body).AssertUnprocessable().AssertJSONPath("data.enabled.0", "请指定启用状态")
	}
	member.PutJSON(status, input).AssertStatus(409)
	manager.PutJSON(status, input).AssertOK().AssertJSONPath("data.code", "local").
		AssertJSONPath("data.id", id).AssertJSONPath("data.is_public", false)
	manager.PutJSON(status, input).AssertStatus(409).AssertJSONPath("msg", "检测已失效，请重新检测")
	client.AssertDatabaseHas("admin_file_storages", db.Values{
		"id": id, "status": enums.StatusEnabled, "version": 2, "check_result": "passed",
	})
}

func TestStorageDefaultChangeAndDisable(t *testing.T) {
	client, manager := plugintest.Manager(t)
	ctx := client.Context()
	localID := plugintest.RowID(t, client, db.Table("admin_file_storages").WhereEq("code", "local"))
	local := fmt.Sprintf("%s/%d", fileStorages, localID)
	row := models.FileStorage{
		CreatorID: plugintest.RowID(t, client, db.Table("admin").WhereEq("username", "manager")),
		Code:      "oss_fixture", Provider: "oss", Name: "测试存储", Region: new("cn-shanghai"), Bucket: new("fixture-bucket"),
		AccessKey: new("fixture-key"), SecretKey: new("fixture-secret"),
		Version: 1, Status: enums.StatusEnabled, CheckResult: new("passed"), IsPublic: true,
	}
	if err := model.Create(ctx, &row); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("admin_file_storages", db.Values{
		"id": row.ID, "access_key": "fixture-key", "secret_key": "fixture-secret",
	})
	cloud := fmt.Sprintf("%s/%d", fileStorages, row.ID)
	manager.GetJSON(fileStorages).AssertOK().AssertJSONPath("data.0.default", true).
		AssertJSONPath("data.1.has_credentials", true).AssertJSONPath("data.1.is_public", true).
		AssertJSONMissingPath("data.1.access_key").AssertJSONMissingPath("data.1.secret_key").
		AssertDontSee("fixture-key").AssertDontSee("fixture-secret")
	change := map[string]any{"version": 1, "default_id": localID, "default_version": 1}
	change["enabled"] = "unused"
	manager.PutJSON(cloud+"/default", change).AssertOK().AssertJSONPath("data.id", row.ID)
	manager.PutJSON(cloud+"/default", change).AssertStatus(409)
	manager.PutJSON(cloud+"/status", map[string]any{"version": 2, "enabled": false}).AssertStatus(409)
	manager.PutJSON(local+"/status", map[string]any{"version": 1, "enabled": false}).AssertStatus(409)
	if disk, err := files.Default(ctx); err != nil || disk.Code != row.Code {
		t.Fatalf("cloud default: %v %v", disk, err)
	}
	restore := map[string]any{"version": 2, "default_id": row.ID, "default_version": 2}
	manager.PutJSON(local+"/default", restore).AssertStatus(409)
	manager.PostJSON(storageChecks, map[string]any{"action": "check", "id": localID, "version": 2}).AssertOK()
	manager.PutJSON(local+"/default", map[string]any{"version": 2, "default_id": row.ID, "default_version": 1}).AssertStatus(409)
	manager.PutJSON(local+"/default", restore).AssertOK()
	manager.PutJSON(cloud+"/default", db.Values{"version": 3, "default_id": -1, "default_version": 3}).
		AssertUnprocessable().AssertJSONCount("data.default_id", 1)
	manager.PutJSON(cloud+"/status", db.Values{"version": -1, "enabled": false}).
		AssertUnprocessable().AssertJSONCount("data.version", 1)
	manager.PutJSON(cloud+"/status", db.Values{"version": 3, "enabled": false, "default_id": -1}).
		AssertOK().AssertJSONPath("data", nil)
	manager.PutJSON(cloud+"/status", map[string]any{"version": 4, "enabled": true}).AssertUnprocessable()
	manager.GetJSON(fileStorages).AssertOK().AssertJSONPath("data.0.default", true).
		AssertJSONPath("data.1.enabled", false).AssertJSONPath("data.1.version", 4)
	if disk, err := files.ByCode(ctx, row.Code); err != nil || disk.Code != row.Code {
		t.Fatalf("disabled historical disk: %v %v", disk, err)
	}
	if disk, err := files.Default(ctx); err != nil || disk.Code != "local" {
		t.Fatalf("restored default: %v %v", disk, err)
	}
}

func TestStoragePreviewMenuWithReadOnlyAccess(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	member.GetJSON("/admin/user/info").AssertOK().AssertDontSee("SystemSetting")
	plugintest.GrantMemberPermissions(t, manager,
		plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("name", "SystemSetting")),
		plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.file-storages.index")),
	)
	member.GetJSON("/admin/user/info").AssertOK().
		AssertJSONFragment(map[string]any{"name": "SystemSetting", "path": "/system/setting", "component": "/plugins/system/setting"}).
		AssertJSONPath("data.actions", []string{"permission.file-storages.index"})
}

func TestStorageMenuUsesGrantedPageID(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	page := plugintest.SavedID(t, manager.PostJSON("/admin/menus", map[string]any{
		"type": 2, "name": "CustomStorage", "title": "存储管理",
		"path": "/custom/storage", "component": "/plugins/system/setting",
	}))
	view := plugintest.SavedID(t, manager.PostJSON("/admin/menus", map[string]any{
		"parent_id": page, "type": 3, "title": "查看存储", "permission_key": "permission.file-storages.index",
	}))
	plugintest.GrantMemberPermissions(t, manager, page, view)
	member.GetJSON("/admin/user/info").AssertOK().
		AssertJSONCount("data.menus", 1).
		AssertJSONPath("data.menus.0.id", page).
		AssertJSONPath("data.menus.0.path", "/custom/storage").
		AssertJSONPath("data.actions", []string{"permission.file-storages.index"})
}

func TestLocalDiskVisibilityIsSetOnCreation(t *testing.T) {
	client, manager := plugintest.Manager(t)
	check := func(input db.Values) db.Values {
		t.Helper()
		result := manager.PostJSON(storageChecks, input).AssertOK().AssertJSONPath("data.result", "passed").JSON[struct {
			Data struct {
				ID string `json:"check_id"`
			} `json:"data"`
		}]()
		return db.Values{"check_id": result.Data.ID, "version": input["version"]}
	}
	seed := plugintest.RowID(t, client, db.Table("admin_file_storages").WhereEq("default_slot", 1))
	origin := fmt.Sprintf("%s/%d", fileStorages, seed)
	file := webtest.File{Field: "file", Name: "item.txt", Content: []byte("item")}
	first := manager.Upload(uploadFile, nil, file).AssertOK().AssertJSONPath("data.url", nil).JSON[uploadResult]().Data
	privateKey := first.Disk + "/" + first.Path
	manager.PostJSON(storageChecks, db.Values{"action": "edit", "id": seed, "version": 1, "name": "合同", "is_public": true}).AssertUnprocessable()
	rename := check(db.Values{"action": "edit", "id": seed, "version": 1, "name": "合同"})
	rename["default_id"] = -1
	manager.PutJSON(origin, rename).AssertOK().AssertJSONPath("data.is_public", false)
	manager.GetJSON(fileStorages).AssertJSONPath("data.0.name", "合同").AssertJSONPath("data.0.default", true)
	client.Get("/storage/" + privateKey).AssertNotFound()
	client.Disk("local").AssertContents(privateKey, "item")
	client.Disk("public").AssertMissing(privateKey)

	manager.PostJSON(storageChecks, db.Values{"action": "create", "provider": "local", "name": "商品", "direct": true}).AssertUnprocessable()
	create := check(db.Values{"action": "create", "version": 0, "provider": "local", "name": "商品", "is_public": true})
	delete(create, "version")
	create["enabled"] = "unused"
	fresh := manager.PostJSON(fileStorages, create).AssertOK().AssertJSONPath("data.is_public", true).JSON[struct {
		Data models.FileStorage `json:"data"`
	}]().Data
	if fresh.Code == "" || fresh.Code == first.Disk {
		t.Fatalf("invalid generated code %q", fresh.Code)
	}
	endpoint := fmt.Sprintf("%s/%d", fileStorages, fresh.ID)
	manager.PutJSON(endpoint+"/default", db.Values{"version": 1, "default_id": seed, "default_version": 2}).AssertOK()
	manager.PutJSON(origin+"/status", db.Values{"version": 3, "enabled": false}).AssertOK()
	manager.PutJSON(endpoint+"/status", db.Values{"version": 2, "enabled": false}).AssertStatus(409)

	res := manager.Upload(uploadImage, nil, webtest.FakeImage("file", "one.png", 2, 2)).AssertOK().AssertJSONPath("data.disk", fresh.Code)
	image := res.JSON[uploadResult]().Data
	key := fresh.Code + "/" + image.Path
	link := "/storage/" + key
	res.AssertJSONPath("data.url", "http://example.com"+link)
	client.Get(link).AssertOK()
	manager.PostJSON(storageChecks, db.Values{"action": "edit", "id": fresh.ID, "version": 2, "name": "素材", "is_public": false}).AssertUnprocessable()
	edit := check(db.Values{"action": "edit", "id": fresh.ID, "version": 2, "name": "素材"})
	manager.PutJSON(endpoint, edit).AssertOK().AssertJSONPath("data.is_public", true).AssertJSONPath("data.code", fresh.Code)
	client.Get(link).AssertOK()
	client.Disk("public").AssertExists(key)
	client.Disk("local").AssertMissing(key)
	manager.GetJSON(fmt.Sprintf("%s/%d", fileList, image.ID)).AssertOK().AssertJSONPath("data.object_key", image.Path)
	manager.Get(fmt.Sprintf("%s/%d/content", fileList, first.ID)).AssertOK().AssertSee("item")
	manager.PostJSON(fileDeletions, db.Values{"ids": []int64{first.ID, image.ID}}).AssertOK()
	client.Get(link).AssertNotFound()
	client.Disk("local").AssertMissing(privateKey)
}
