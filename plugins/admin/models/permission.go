package models

import (
	"context"
	"time"

	"go.catchadmin.com/catchadmin/plugin"
	"go.catchadmin.com/catchadmin/tree"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"plugins/admin/adminerr"
	"plugins/admin/enums"
)

type Permission struct {
	model.Model

	ID            int64                    `json:"id"`
	ParentID      int64                    `json:"parent_id"`
	Type          enums.PermissionType     `json:"type"`
	Title         string                   `json:"title"`
	PluginID      string                   `json:"plugin_id"`
	Name          string                   `json:"name"`
	Path          string                   `json:"path"`
	Component     string                   `json:"component"`
	PermissionKey string                   `json:"permission_key"`
	Icon          string                   `json:"icon"`
	Sort          int32                    `json:"sort"`
	Hidden        bool                     `json:"hidden"`
	Status        enums.Status             `json:"status" db:",default"`
	Meta          db.JSON[plugin.MenuMeta] `json:"meta" db:",default"`
	CreatedAt     time.Time                `json:"created_at"`
	UpdatedAt     time.Time                `json:"updated_at"`
	Roles         []Role                   `json:"-" model:"belongs_to_many,table=admin_role_has_permissions"`
}

func (*Permission) TableName() string { return "admin_permissions" }

func (node *Permission) Deleting(ctx context.Context) error {
	_, err := model.Sync(ctx, node, "roles", []int64{})
	return err
}

func PermissionTree(ctx context.Context) ([]*tree.Node[Permission], error) {
	rows, err := model.Query[Permission]().OrderBy("sort").OrderBy("id").Get(db.Writer(ctx))
	if err != nil {
		return nil, err
	}
	return tree.Build(rows, int64(0), func(n Permission) int64 { return n.ID }, func(n Permission) int64 { return n.ParentID })
}

func (node *Permission) CheckParent(ctx context.Context) error {
	ctx = db.Writer(ctx)
	parent, err := model.Find[Permission](ctx, node.ParentID)
	if db.IsNotFound(err) {
		return adminerr.ParentNotFound
	}
	if err != nil {
		return err
	}
	parentType := enums.PermissionDirectory
	if node.Type == enums.PermissionAction {
		parentType = enums.PermissionPage
	}
	if parent.Type != parentType {
		return adminerr.InvalidParentType
	}
	if node.Type != enums.PermissionDirectory || node.ID == 0 {
		return nil
	}
	if parent.ID == node.ID {
		return adminerr.ParentCycle
	}
	return tree.CheckAncestors[Permission](ctx, node.ID, parent.ParentID, adminerr.ParentNotFound, adminerr.ParentCycle)
}
