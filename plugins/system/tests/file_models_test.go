package system_test

import (
	"slices"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/schema"

	adminmodels "plugins/admin/models"
	"plugins/internal/plugintest"
	"plugins/system/models"
)

func TestAdminFileIndexes(t *testing.T) {
	ctx := plugintest.New(t).Context()
	indexes, err := schema.Indexes(ctx, "admin_files")
	if err != nil {
		t.Fatal(err)
	}
	for _, columns := range [][]string{
		{"creator_id", "deleted_at", "id"},
		{"folder_id", "deleted_at", "id"},
		{"deleted_at", "id"},
	} {
		if !slices.ContainsFunc(indexes, func(idx db.IndexInfo) bool {
			return !idx.Unique && slices.Equal(idx.Columns, columns)
		}) {
			t.Errorf("admin_files missing index %v", columns)
		}
	}
}

func TestAdminFileRelations(t *testing.T) {
	client := plugintest.New(t)
	ctx := client.Context()
	admin := adminmodels.Admin{Username: "uploader"}
	if err := model.Create(ctx, &admin); err != nil {
		t.Fatal(err)
	}
	parent := models.FileFolder{Name: "Images", CreatorID: admin.ID}
	if err := model.Create(ctx, &parent); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("admin_file_folders", db.Values{"id": parent.ID, "parent_id": 0})
	child := models.FileFolder{Name: "Images", CreatorID: admin.ID}
	if err := model.CreateRelated(ctx, &parent, &child, "children"); err != nil {
		t.Fatal(err)
	}
	file := models.File{
		CreatorID: admin.ID, OriginalName: "photo.png", DisplayName: "Cover.png",
		Disk: "local", ObjectKey: "images/2026/12/abc.png",
		Kind: models.FileKindImage, MimeType: "image/png", SizeBytes: 512,
	}
	if err := model.CreateRelated(ctx, &child, &file, "files"); err != nil {
		t.Fatal(err)
	}
	if err := model.Load(ctx, &file, "creator", "folder.parent", "folder.creator", "storage"); err != nil {
		t.Fatal(err)
	}
	if file.Creator == nil || file.Creator.ID != admin.ID || file.Storage == nil || file.Storage.Code != file.Disk {
		t.Fatal("unexpected file creator or storage")
	}
	if folder := file.Folder; folder == nil || folder.ID != child.ID || folder.Parent == nil ||
		folder.Parent.ID != parent.ID || folder.Creator == nil || folder.Creator.ID != admin.ID {
		t.Fatal("unexpected folder hierarchy or creator")
	}
	if err := model.Load(ctx, &parent, "children.files"); err != nil {
		t.Fatal(err)
	}
	if len(parent.Children) != 1 || len(parent.Children[0].Files) != 1 || parent.Children[0].Files[0].ID != file.ID {
		t.Fatal("expected the uploaded file in the child folder")
	}
	duplicate := models.FileFolder{ParentID: parent.ID, Name: child.Name, CreatorID: admin.ID}
	if err := model.Create(ctx, &duplicate); !db.IsUniqueViolation(err) {
		t.Fatalf("duplicate sibling folder: %v", err)
	}
}

func TestAdminFileObjectIdentity(t *testing.T) {
	client := plugintest.New(t)
	ctx := client.Context()
	admin := adminmodels.Admin{Username: "uploader"}
	if err := model.Create(ctx, &admin); err != nil {
		t.Fatal(err)
	}
	create := func(disk, key string) error {
		return model.Create(ctx, &models.File{
			CreatorID: admin.ID, OriginalName: "notes.txt", DisplayName: "notes.txt",
			Disk: disk, ObjectKey: key, Kind: models.FileKindDocument, MimeType: "text/plain", SizeBytes: 42,
		})
	}
	const key = "files/2026/12/abc.txt"
	if err := create("local", key); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseHas("admin_files", db.Values{
		"folder_id": 0, "disk": "local", "object_key": key, "deleted_at": nil,
	})
	if err := create("oss_backup", key); err != nil {
		t.Fatal(err)
	}
	if err := create("local", "files/2026/12/ABC.txt"); err != nil {
		t.Fatal(err)
	}
	if err := create("local", key); !db.IsUniqueViolation(err) {
		t.Fatalf("duplicate object on the same disk: %v", err)
	}
}
