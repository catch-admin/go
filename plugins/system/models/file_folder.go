package models

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"plugins/admin/adminerr"
	admin "plugins/admin/models"
)

type FileFolder struct {
	model.Model

	ID        int64      `json:"id"`
	ParentID  int64      `json:"parent_id" db:",default"`
	Name      string     `json:"name"`
	CreatorID int64      `json:"creator_id"`
	CreatedAt *time.Time `json:"created_at"`
	UpdatedAt *time.Time `json:"updated_at"`

	Creator  *admin.Admin `json:"-" model:"belongs_to"`
	Parent   *FileFolder  `json:"-" model:"belongs_to"`
	Children []FileFolder `json:"-" model:"has_many,foreign_key=parent_id"`
	Files    []File       `json:"-" model:"has_many,foreign_key=folder_id"`
}

func (*FileFolder) TableName() string { return "admin_file_folders" }

func (f *FileFolder) CheckParent(ctx context.Context, parentID int64) error {
	if f.ParentID == parentID {
		return nil
	}
	seen := map[int64]bool{f.ID: true}
	for parentID != 0 {
		if seen[parentID] {
			return adminerr.ParentCycle
		}
		seen[parentID] = true
		next, err := model.Query[FileFolder]().WhereEq("id", parentID).Value[int64](ctx, "parent_id")
		if db.IsNotFound(err) {
			return adminerr.ParentNotFound
		}
		if err != nil || f.ID == 0 {
			return err
		}
		parentID = next
	}
	return nil
}
