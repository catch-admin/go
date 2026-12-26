package system_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"plugins/admin/enums"
	"plugins/internal/plugintest"
	"plugins/system/models"
	"plugins/system/systemerr"
)

func TestConcurrentDictWrites(t *testing.T) {
	ctx := plugintest.CommittedContext(t)
	dict := models.Dict{Name: "测试", Code: "duplicate", CreatorID: 1, Status: enums.StatusEnabled}
	if err := model.Create(ctx, &dict); err != nil {
		t.Fatal(err)
	}
	items := db.Table("admin_dict_items").WhereEq("dict_id", dict.ID)
	t.Cleanup(func() {
		cleanup := context.WithoutCancel(ctx)
		if _, err := items.Delete(cleanup); err != nil {
			t.Error(err)
		}
		if err := model.Delete(cleanup, &dict); err != nil {
			t.Error(err)
		}
	})

	create := func() error {
		return models.CreateDictItem(ctx, &models.DictItem{
			DictID: dict.ID, Label: "黄金", Value: "01", CreatorID: 1, Status: enums.StatusEnabled,
		})
	}
	start := make(chan struct{})
	var writes sync.WaitGroup
	var insertErr, otherErr error
	writes.Go(func() { <-start; insertErr = create() })
	writes.Go(func() { <-start; otherErr = create() })
	close(start)
	writes.Wait()
	if (insertErr == nil) == (otherErr == nil) {
		t.Fatalf("expected one success, got %v and %v", insertErr, otherErr)
	}
	if !db.IsUniqueViolation(insertErr) && !db.IsUniqueViolation(otherErr) {
		t.Fatalf("expected unique violation, got %v, %v", insertErr, otherErr)
	}
	if count, err := items.Count(ctx); err != nil || count != 1 {
		t.Fatalf("item count=%d, err=%v", count, err)
	}
}

func TestConcurrentDictDeleteAndItemCreate(t *testing.T) {
	ctx := plugintest.CommittedContext(t)
	dict := models.Dict{Name: "测试", Code: "delete_race", CreatorID: 1, Status: enums.StatusEnabled}
	if err := model.Create(ctx, &dict); err != nil {
		t.Fatal(err)
	}
	items := db.Table("admin_dict_items").WhereEq("dict_id", dict.ID)
	parent := db.Table("admin_dicts").WhereEq("id", dict.ID)
	t.Cleanup(func() {
		for _, q := range []*db.Query{items, parent} {
			if _, err := q.Delete(context.WithoutCancel(ctx)); err != nil {
				t.Error(err)
			}
		}
	})
	start := make(chan struct{})
	var writes sync.WaitGroup
	var createErr, deleteErr error
	writes.Go(func() {
		<-start
		createErr = models.CreateDictItem(ctx, &models.DictItem{
			DictID: dict.ID, Label: "黄金", Value: "01", CreatorID: 1, Status: enums.StatusEnabled,
		})
	})
	writes.Go(func() { <-start; deleteErr = models.DeleteEmptyDict(ctx, dict.ID) })
	close(start)
	writes.Wait()
	switch {
	case createErr == nil && errors.Is(deleteErr, systemerr.DictNotEmpty):
	case deleteErr == nil && db.IsNotFound(createErr):
	default:
		t.Fatalf("create=%v, delete=%v", createErr, deleteErr)
	}
	for name, q := range map[string]*db.Query{"items": items, "parent": parent} {
		if exists, err := q.Exists(ctx); err != nil || exists != (createErr == nil) {
			t.Fatalf("%s exists=%v, create=%v, err=%v", name, exists, createErr, err)
		}
	}
}
