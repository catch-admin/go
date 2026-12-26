package models

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

func HasChildren[T Role | Permission | Department](ctx context.Context, id int64) (bool, error) {
	return model.Query[T]().WhereEq("parent_id", id).Exists(db.Writer(ctx))
}

// SubtreeIDs returns the root ID first, followed by all its descendants.
func SubtreeIDs[T Role | Department | Permission](ctx context.Context, id int64) ([]int64, error) {
	type link struct{ ID, ParentID int64 }
	rows, err := model.Query[T]().Select("id", "parent_id").Get[link](db.Writer(ctx))
	if err != nil {
		return nil, err
	}
	children := make(map[int64][]int64)
	for _, row := range rows {
		children[row.ParentID] = append(children[row.ParentID], row.ID)
	}
	ids := []int64{id}
	for i := 0; i < len(ids); i++ {
		ids = append(ids, children[ids[i]]...)
		delete(children, ids[i])
	}
	return ids, nil
}
