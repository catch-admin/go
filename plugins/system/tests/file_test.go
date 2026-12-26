package system_test

import (
	"fmt"
	"net/url"
	"strconv"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"plugins/admin/enums"
	"plugins/internal/plugintest"
	"plugins/system/commands"
	"plugins/system/models"
)

const (
	fileList      = "/admin/files"
	fileSummary   = "/admin/files/summary"
	fileFolders   = "/admin/file-folders"
	fileMoves     = "/admin/file-moves"
	fileDeletions = "/admin/file-deletions"
)

func TestFileSummaryUsesItsOwnGrantAndScope(t *testing.T) {
	client, manager := plugintest.Manager(t)
	manager.Upload(uploadFile, nil, webtest.File{Field: "file", Name: "manager.txt", Content: []byte("ok")}).AssertOK()
	member := plugintest.Member(t, client)
	summary := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.files.summary"))
	index := plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission.files.index"))
	role := plugintest.GrantMemberPermissions(t, manager, summary)
	const path = fileSummary + "?scope=all"
	member.GetJSON(path).AssertOK().AssertJSONPath("data.total", 1)
	member.GetJSON(fileList).AssertForbidden()
	url := fmt.Sprintf("/admin/roles/%d", role)
	manager.PutJSON(url+"/data-range", map[string]any{"data_range": enums.DataRangeSelf}).AssertOK()
	member.GetJSON(path).AssertOK().AssertJSONPath("data.total", 0)
	manager.PutJSON(url, map[string]any{"name": "Reader", "code": "reader", "permission_ids": []int64{index}}).AssertOK()
	member.GetJSON(fileList).AssertOK()
	member.GetJSON(path).AssertForbidden()
}

func TestFileRegistrationAndFilters(t *testing.T) {
	client, manager := plugintest.Manager(t)
	parent := plugintest.SavedID(t, manager.PostJSON(fileFolders, map[string]any{"name": "素材"}))
	child := plugintest.SavedID(t, manager.PostJSON(fileFolders, map[string]any{"name": "合同", "parent_id": parent}))
	text := webtest.File{Field: "file", Name: "合同_100%.txt", Content: []byte("hello")}
	for _, id := range []string{"-1", "wrong", "999999"} {
		manager.Upload(uploadFile, url.Values{"folder_id": {id}}, text).AssertUnprocessable()
	}
	folder := strconv.FormatInt(child, 10)
	stored := manager.Upload(uploadFile, url.Values{"folder_id": {folder}}, text).AssertOK().
		AssertJSONMissingPath("data.folder_id").JSON[uploadResult]().Data
	ctx := client.Context()
	id := stored.ID
	detail := fmt.Sprintf("%s/%d", fileList, id)
	manager.GetJSON(detail).AssertOK().AssertJSONPath("data.object_key", stored.Path).
		AssertJSONPath("data.disk", "local").AssertJSONPath("data.display_name", text.Name).
		AssertJSONPath("data.folder_name", "合同").AssertJSONPath("data.creator_name", "manager").
		AssertJSONPath("data.mime_type", "text/plain").AssertJSONPath("data.size_bytes", 5).
		AssertJSONMissingPath("data.storage").AssertJSONMissingPath("data.creator")
	for _, name := range []string{"", ".txt", "../路径.txt", "目录\\路径.txt", "新文件.exe", "无后缀"} {
		manager.PutJSON(detail, map[string]string{"display_name": name}).AssertUnprocessable()
	}
	manager.PutJSON(detail, map[string]string{"display_name": "归档.txt", "disk": "other", "object_key": "override"}).AssertOK()
	manager.GetJSON(detail).AssertOK().AssertJSONPath("data.original_name", text.Name).
		AssertJSONPath("data.display_name", "归档.txt").AssertJSONPath("data.object_key", stored.Path).AssertJSONPath("data.disk", "local")
	image := webtest.FakeImage("file", "合同A100.png", 3, 3)
	manager.Upload(uploadFile, url.Values{"folder_id": {"0"}}, image).AssertOK()
	manager.GetJSON(fileList+"?size=1").AssertOK().AssertJSONPath("total", 2).AssertJSONCount("data", 1).
		AssertJSONPath("data.0.kind", "image").AssertJSONPath("data.0.folder_id", 0).AssertJSONMissingPath("data.0.disk").AssertJSONMissingPath("data.0.object_key")
	manager.GetJSON(fileList+"?current=2&size=1").AssertOK().AssertJSONPath("data.0.display_name", "归档.txt")
	for _, query := range []string{"folder_id=" + folder, "provider=local&kind=document", "keyword=" + url.QueryEscape("_100%"), "keyword=" + url.QueryEscape("归档")} {
		manager.GetJSON(fileList+"?"+query).AssertOK().AssertJSONPath("total", 1).
			AssertJSONPath("data.0.id", id).AssertJSONPath("data.0.provider", "local").AssertJSONPath("data.0.storage_name", "本地磁盘")
	}
	manager.GetJSON(fileList+"?folder_id=0").AssertOK().AssertJSONPath("total", 1)
	manager.GetJSON(fileList+"?provider=oss").AssertOK().AssertJSONPath("total", 0)
	manager.GetJSON(fileList + "?folder_id=bad").AssertUnprocessable()
	manager.GetJSON(fileSummary+"?folder_id="+folder).AssertOK().AssertJSONPath("data.total", 2).
		AssertJSONPath("data.total_bytes", 5+len(image.Content)).AssertJSONPath("data.root_count", 1).
		AssertJSONPath("data.folders.0.count", 0).AssertJSONPath("data.folders.0.children.0.count", 1).
		AssertJSONPath("data.providers.0.value", "local").AssertJSONPath("data.providers.0.label", "本地存储").
		AssertJSONMissingPath("data.upload").AssertJSONPath("data.write_provider", "local")
	manager.GetJSON(fileSummary+"?kind=document&provider=local").AssertOK().
		AssertJSONPath("data.total_bytes", 5).AssertJSONPath("data.root_count", 0)
	manager.Get(detail + "/content?disposition=inline").AssertOK().AssertDownload("归档.txt").AssertSee("hello")
	if _, err := db.Table("admin_files").WhereEq("id", id).Update(ctx, db.Values{"deleted_at": time.Now()}); err != nil {
		t.Fatal(err)
	}
	manager.GetJSON(detail).AssertNotFound()
	manager.Get(detail + "/content").AssertNotFound()
	manager.GetJSON(detail + "/content?share_minutes=60").AssertNotFound()
	manager.GetJSON(fileList).AssertOK().AssertJSONPath("total", 1)
	manager.GetJSON(fileSummary).AssertOK().AssertJSONPath("data.total", 1)
}

func TestFilesWithMissingRelations(t *testing.T) {
	c, manager := plugintest.Manager(t)
	file := models.File{OriginalName: "old.txt", DisplayName: "old.txt", Disk: "missing", ObjectKey: "files/old.txt", Kind: models.FileKindDocument, MimeType: "text/plain"}
	if err := model.Create(c.Context(), &file); err != nil {
		t.Fatal(err)
	}
	manager.GetJSON(fileList+"?scope=all").AssertOK().AssertJSONPath("data.0.folder_name", "根目录").
		AssertJSONPath("data.0.creator_name", "").AssertJSONPath("data.0.provider", "").
		AssertJSONPath("data.0.storage_name", "").AssertJSONPath("data.0.is_public", false).
		AssertJSONMissingPath("data.0.object_key").AssertJSONMissingPath("data.0.disk")
	manager.GetJSON(fmt.Sprintf("%s/%d", fileList, file.ID)).AssertOK().
		AssertJSONPath("data.folder_name", "根目录").AssertJSONPath("data.disk", file.Disk).AssertJSONPath("data.object_key", file.ObjectKey)
}

func TestPrivateLocalShareLink(t *testing.T) {
	client, manager := plugintest.Manager(t)
	client.FreezeSecond()
	storages := db.Table("admin_file_storages").WhereEq("default_slot", 1)
	if _, err := storages.Update(client.Context(), db.Values{"code": "archive"}); err != nil {
		t.Fatal(err)
	}
	file := webtest.File{Field: "file", Name: "notes.txt", Content: []byte("sample")}
	saved := manager.Upload(uploadFile, nil, file).AssertOK().JSON[uploadResult]().Data
	detail := fmt.Sprintf("%s/%d", fileList, saved.ID)
	endpoint := "https://files.example.test" + detail + "/content?share_minutes="
	manager.GetJSON(detail).AssertOK().AssertJSONMissingPath("data.url")
	manager.GetJSON(fileList).AssertOK().AssertJSONPath("data.0.is_public", false)
	manager.Get(detail + "/content").AssertOK().AssertDownload(file.Name)
	for _, minutes := range []string{"", "-1", "0", "abc", "999999999999999999999"} {
		manager.GetJSON(endpoint + minutes).AssertUnprocessable()
	}
	manager.GetJSON(endpoint + "43200").AssertOK()
	manager.GetJSON(endpoint+"1.5&disposition=inline").AssertOK().AssertHeader("Cache-Control", "no-store")
	result := manager.GetJSON(endpoint+"1").AssertOK().AssertHeader("Cache-Control", "no-store").JSON[struct {
		Data string `json:"data"`
	}]()
	link, err := url.Parse(result.Data)
	if err != nil || link.Scheme != "https" || link.Host != "files.example.test" || link.Path != "/storage/private/local/archive/"+saved.Path {
		t.Fatal("unexpected private link")
	}
	client.Get(result.Data).AssertOK().AssertSee("sample")
	client.Travel(59 * time.Second).Get(result.Data).AssertOK()
	client.Travel(2 * time.Second).Get(result.Data).AssertNotFound()
	if _, err := storages.Update(client.Context(), db.Values{"is_public": true}); err != nil {
		t.Fatal(err)
	}
	manager.GetJSON(fileList).AssertOK().AssertJSONPath("data.0.is_public", true)
	manager.GetJSON(endpoint + "60").AssertUnprocessable()
}

func TestFileFolders(t *testing.T) {
	_, manager := plugintest.Manager(t)
	form := func(name string, parent int64) map[string]any {
		return map[string]any{"name": name, "parent_id": parent}
	}
	for _, name := range []string{"", "..", "a/b", "a\\b"} {
		manager.PostJSON(fileFolders, form(name, 0)).AssertUnprocessable()
	}
	manager.PostJSON(fileFolders, form("missing", 999999)).AssertUnprocessable()
	root := plugintest.SavedID(t, manager.PostJSON(fileFolders, form("a", 0)))
	child := plugintest.SavedID(t, manager.PostJSON(fileFolders, form("a", root)))
	rootURL, childURL := fmt.Sprintf("%s/%d", fileFolders, root), fmt.Sprintf("%s/%d", fileFolders, child)
	manager.PostJSON(fileFolders, form("a", root)).AssertUnprocessable()
	manager.PutJSON(rootURL, form("loop", child)).AssertUnprocessable()
	manager.PutJSON(rootURL, form("loop", root)).AssertUnprocessable()
	manager.PutJSON(childURL, form("a", 0)).AssertUnprocessable()
	manager.DeleteJSON(rootURL).AssertStatus(409)
	manager.PutJSON(childURL, form("b", 0)).AssertOK().AssertJSONPath("data.parent_id", 0)
	manager.PutJSON(rootURL, form("c", child)).AssertOK().AssertJSONPath("data.name", "c")
	manager.GetJSON(fileSummary).AssertOK().AssertJSONPath("data.folders.0.children.0.name", "c")
	manager.DeleteJSON(rootURL).AssertOK()
	manager.DeleteJSON(childURL).AssertOK()
	manager.GetJSON(fileSummary).AssertOK().AssertJSONCount("data.folders", 0)
}

func TestFileContentUsesOriginalDisk(t *testing.T) {
	client, manager := plugintest.Manager(t)
	image := webtest.FakeImage("file", "封面.png", 4, 4)
	stored := manager.Upload(uploadImage, nil, image).AssertOK().JSON[uploadResult]().Data
	id := stored.ID
	content := fmt.Sprintf("%s/%d/content", fileList, id)
	ctx := client.Context()
	storages := db.Table("admin_file_storages")
	if _, err := storages.WhereEq("code", "local").Update(ctx, db.Values{"default_slot": nil, "status": enums.StatusDisabled}); err != nil {
		t.Fatal(err)
	}
	manager.GetJSON(fileSummary).AssertOK().AssertJSONPath("data.write_provider", nil)
	if err := storages.Insert(ctx, db.Values{"creator_id": 0, "code": "cloud", "name": "云盘", "provider": "oss", "default_slot": 1, "created_at": time.Now(), "updated_at": time.Now()}); err != nil {
		t.Fatal(err)
	}
	manager.GetJSON(fileSummary).AssertOK().AssertJSONPath("data.write_provider", "oss").
		AssertJSONPath("data.write_name", "云盘").AssertJSONCount("data.providers", 2)
	manager.GetJSON(fileList+"?provider=local").AssertOK().AssertJSONPath("data.0.provider", "local")
	preview := manager.Get(content+"?disposition=inline").AssertOK().AssertHeader("Content-Type", "image/png").
		AssertHeaderContains("Content-Disposition", "inline").AssertHeader("Cache-Control", "private, no-store")
	manager.Get(content + "?disposition=%20inline%20").AssertOK().AssertDownload(image.Name)
	manager.Get(content+"?disposition=inline&disposition=attachment").AssertOK().AssertHeaderContains("Content-Disposition", "inline")
	download := manager.Get(content).AssertOK().AssertDownload(image.Name)
	if preview.Body != string(image.Content) || download.Body != preview.Body {
		t.Fatal("historical content changed")
	}
	manager.PostJSON(fileDeletions, map[string]any{"ids": []int64{id}}).AssertOK().AssertJSONPath("data.count", 1)
	manager.Get(content).AssertNotFound()
	client.Disk("local").AssertMissing(stored.Disk + "/" + stored.Path)
	client.AssertDatabaseMissing("admin_files", db.Values{"id": id})
}

func TestFileActionPermissionsAndDataRange(t *testing.T) {
	client, manager := plugintest.Manager(t)
	member := plugintest.Member(t, client)
	folder := plugintest.SavedID(t, manager.PostJSON(fileFolders, map[string]any{"name": "共享分类"}))
	folderURL := fmt.Sprintf("%s/%d", fileFolders, folder)
	manager.Upload(uploadFile, url.Values{"folder_id": {strconv.FormatInt(folder, 10)}},
		webtest.File{Field: "file", Name: "private.txt", Content: []byte("protected")}).AssertOK()
	detail := fmt.Sprintf("%s/%d", fileList, plugintest.RowID(t, client, db.Table("admin_files")))
	for _, path := range []string{fileList, fileSummary, detail, detail + "/content"} {
		client.GetJSON(path).AssertUnauthorized()
		member.GetJSON(path).AssertForbidden()
	}
	share := detail + "/content?share_minutes=60"
	client.GetJSON(share).AssertUnauthorized()
	member.GetJSON(share).AssertForbidden()
	member.PutJSON(detail, nil).AssertForbidden()
	member.PostJSON(fileMoves, nil).AssertForbidden()
	member.PostJSON(fileDeletions, nil).AssertForbidden()
	member.PostJSON(fileFolders, nil).AssertForbidden()
	member.PutJSON(folderURL, nil).AssertForbidden()
	member.DeleteJSON(folderURL).AssertForbidden()
	var ids []int64
	for _, key := range []string{"files.index", "files.summary", "files.show", "files.download", "files.update", "files.move", "files.destroy", "file-folders.destroy"} {
		ids = append(ids, plugintest.RowID(t, client, db.Table("admin_permissions").WhereEq("permission_key", "permission."+key)))
	}
	role := plugintest.GrantMemberPermissions(t, manager, ids...)
	member.GetJSON(fileList).AssertOK().AssertJSONPath("total", 0)
	member.GetJSON(fileList+"?scope=all").AssertOK().AssertJSONPath("total", 1)
	member.GetJSON(detail).AssertOK()
	member.GetJSON(share).AssertOK()
	member.Get(detail + "/content").AssertOK().AssertSee("protected")
	manager.PutJSON(fmt.Sprintf("/admin/roles/%d/data-range", role), map[string]any{
		"data_range": enums.DataRangeSelf,
	}).AssertOK()
	member.Upload(uploadFile, nil, webtest.File{Field: "file", Name: "own.txt", Content: []byte("ok")}).AssertOK()
	member.GetJSON(fileList+"?scope=all").AssertOK().AssertJSONPath("total", 1).AssertJSONPath("data.0.creator_name", "member")
	member.GetJSON(fileList+"?scope=all&keyword=private").AssertOK().AssertJSONPath("total", 0)
	member.GetJSON(fileSummary+"?scope=all").AssertOK().AssertJSONPath("data.total_bytes", 2).AssertJSONPath("data.folders.0.count", 0)
	member.GetJSON(detail).AssertNotFound()
	member.GetJSON(share).AssertNotFound()
	member.Get(detail + "/content").AssertNotFound()
	member.PutJSON(detail, map[string]string{"display_name": "hijack.txt"}).AssertNotFound()
	own := plugintest.RowID(t, client, db.Table("admin_files").WhereEq("original_name", "own.txt"))
	other := plugintest.RowID(t, client, db.Table("admin_files").WhereEq("original_name", "private.txt"))
	mixed := map[string]any{"ids": []int64{own, other}, "folder_id": folder}
	member.PostJSON(fileMoves, mixed).AssertNotFound()
	member.PostJSON(fileDeletions, mixed).AssertNotFound()
	member.GetJSON(fileList).AssertOK().AssertJSONPath("total", 1).AssertJSONPath("data.0.folder_id", 0)
	manager.Get(detail + "/content").AssertOK().AssertDownload("private.txt").AssertSee("protected")
	member.DeleteJSON(folderURL).AssertStatus(409).AssertJSONPath("msg", "目录非空")
	member.PutJSON(fmt.Sprintf("%s/%d", fileList, own), map[string]string{"display_name": "mine.txt"}).AssertOK()
	member.PostJSON(fileMoves, map[string]any{"ids": []int64{own}, "folder_id": folder}).AssertOK()
	member.PostJSON(fileDeletions, map[string]any{"ids": []int64{own}}).AssertOK()
	member.GetJSON(fileList).AssertOK().AssertJSONPath("total", 0)
	manager.GetJSON(fileList+"?scope=all").AssertOK().AssertJSONPath("total", 1)
}

func TestFileBatchChanges(t *testing.T) {
	client, manager := plugintest.Manager(t)
	folder := plugintest.SavedID(t, manager.PostJSON(fileFolders, map[string]string{"name": "归档"}))
	var ids []int64
	var keys []string
	for _, name := range []string{"first.txt", "second.txt"} {
		stored := manager.Upload(uploadFile, nil, webtest.File{Field: "file", Name: name, Content: []byte(name)}).AssertOK().JSON[uploadResult]().Data
		ids = append(ids, stored.ID)
		keys = append(keys, stored.Path)
	}
	batch := map[string]any{"ids": ids, "folder_id": folder}
	tooMany := make([]int64, 101)
	for i := range tooMany {
		tooMany[i] = int64(i + 1)
	}
	for _, invalid := range [][]int64{nil, {}, {0}, {-1}, {ids[0], ids[0]}, tooMany} {
		for _, endpoint := range []string{fileMoves, fileDeletions} {
			manager.PostJSON(endpoint, map[string]any{"ids": invalid, "folder_id": 0}).AssertUnprocessable()
		}
	}
	manager.PostJSON(fileMoves, map[string]any{"ids": ids, "folder_id": "bad"}).AssertUnprocessable()
	manager.GetJSON(fileList).AssertOK().AssertJSONPath("total", 2)
	manager.PostJSON(fileMoves, map[string]any{"ids": ids}).AssertUnprocessable()
	manager.PostJSON(fileMoves, map[string]any{"ids": ids, "folder_id": nil}).AssertUnprocessable()
	manager.PostJSON(fileMoves, map[string]any{"ids": ids, "folder_id": -1}).AssertUnprocessable()
	manager.PostJSON(fileMoves, map[string]any{"ids": ids, "folder_id": folder + 999}).AssertNotFound()
	manager.PostJSON(fileMoves, batch).AssertOK().AssertJSONPath("data.count", 2)
	manager.GetJSON(fileSummary).AssertOK().AssertJSONPath("data.folders.0.count", 2)
	manager.PostJSON(fileMoves, batch).AssertOK().AssertJSONPath("data.count", 2)
	manager.PostJSON(fileMoves, map[string]any{"ids": ids[:1], "folder_id": 0}).AssertOK()
	manager.GetJSON(fileSummary).AssertOK().AssertJSONPath("data.folders.0.count", 1).AssertJSONPath("data.root_count", 1)
	for i, id := range ids {
		manager.GetJSON(fmt.Sprintf("%s/%d", fileList, id)).AssertOK().AssertJSONPath("data.object_key", keys[i])
	}
	manager.PostJSON(fileDeletions, map[string]any{"ids": []int64{ids[0], ids[1] + 999}}).AssertNotFound()
	manager.GetJSON(fileList).AssertOK().AssertJSONPath("total", 2)
	manager.PostJSON(fileDeletions, map[string]any{"ids": ids, "folder_id": "bad"}).AssertOK().AssertJSONPath("data.count", 2)
	manager.GetJSON(fileSummary).AssertOK().AssertJSONPath("data.total", 0)
	manager.DeleteJSON(fmt.Sprintf("%s/%d", fileFolders, folder)).AssertOK()
	for _, key := range keys {
		client.Disk("local").AssertMissing("local/" + key)
	}
}

func TestFileCleanupRetriesOriginalDisk(t *testing.T) {
	client, manager := plugintest.Manager(t)
	stored := manager.Upload(uploadFile, nil, webtest.File{Field: "file", Name: "saved.txt", Content: []byte("saved")}).AssertOK().JSON[uploadResult]().Data
	ctx := client.Context()
	id := stored.ID
	storage := db.Table("admin_file_storages").WhereEq("code", "local")
	if _, err := storage.Update(ctx, db.Values{"provider": "oss"}); err != nil {
		t.Fatal(err)
	}
	manager.PostJSON(fileDeletions, map[string]any{"ids": []int64{id}}).AssertOK()
	manager.GetJSON(fileList).AssertOK().AssertJSONPath("total", 0)
	manager.Get(fmt.Sprintf("%s/%d/content", fileList, id)).AssertNotFound()
	client.Disk("local").AssertContents(stored.Disk+"/"+stored.Path, "saved")
	client.AssertDatabaseHas("admin_files", db.Values{"id": id, "disk": "local", "object_key": stored.Path})
	if _, err := storage.Update(ctx, db.Values{"provider": "local"}); err != nil {
		t.Fatal(err)
	}
	if err := commands.PruneFilesTask().Run(ctx); err != nil {
		t.Fatal(err)
	}
	client.Disk("local").AssertMissing(stored.Disk + "/" + stored.Path)
	client.AssertDatabaseMissing("admin_files", db.Values{"id": id})
}
