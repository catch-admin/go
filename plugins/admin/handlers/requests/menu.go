package requests

import (
	"cmp"
	"context"
	"strings"

	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/plugin"
	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"plugins/admin/adminerr"
	"plugins/admin/enums"
	"plugins/admin/models"
)

type Menu struct {
	ParentID      validation.Sometimes[int64]        `json:"parent_id,omitzero" description:"上级菜单 ID，0 表示顶级"`
	Type          enums.PermissionType               `json:"type" description:"1 目录，2 页面，3 操作，4 内嵌页面，5 外链"`
	Title         string                             `json:"title" description:"菜单标题"`
	Name          validation.Sometimes[*string]      `json:"name,omitzero" description:"路由名称"`
	Path          validation.Sometimes[*string]      `json:"path,omitzero" description:"路由路径或链接"`
	Component     validation.Sometimes[*string]      `json:"component,omitzero" description:"页面组件路径"`
	PermissionKey validation.Sometimes[*string]      `json:"permission_key,omitzero" description:"操作权限标识"`
	Icon          validation.Sometimes[*string]      `json:"icon,omitzero" description:"菜单图标"`
	Sort          validation.Sometimes[int32]        `json:"sort,omitzero" description:"菜单排序值"`
	Hidden        validation.Sometimes[bool]         `json:"hidden,omitzero" description:"是否隐藏菜单"`
	Status        validation.Sometimes[enums.Status] `json:"status,omitzero" description:"1 启用，2 禁用"`
	Meta          *plugin.MenuMeta                   `json:"meta,omitempty" description:"页面展示配置"`
}

func (in *Menu) Rules() validation.Rules {
	return validation.For(in,
		rule.Field(&in.ParentID, rule.Min(0)),
		rule.Field(&in.Type, rule.Bail, rule.Required, rule.In(
			enums.PermissionDirectory, enums.PermissionPage, enums.PermissionAction,
			enums.PermissionIframe, enums.PermissionExternal,
		)),
		rule.Field(&in.Status, rule.In(enums.StatusEnabled, enums.StatusDisabled)),
		rule.Field(&in.Title, rule.Bail, rule.Required, rule.Max(128)),
		rule.Field(&in.Name, rule.Max(128)),
		rule.Field(&in.Path, rule.Max(255)),
		rule.Field(&in.Component, rule.Max(255)),
		rule.Field(&in.PermissionKey, rule.Max(191)),
		rule.Field(&in.Icon, rule.Max(128)),
	)
}

// Blank menu text is stored as an empty string, while an omitted field keeps its value.
func menuText(field validation.Sometimes[*string], current string) string {
	if !field.Present {
		return current
	}
	return *cmp.Or(field.Value, new(string))
}

func (in Menu) Permission(ctx context.Context, current models.Permission) (models.Permission, error) {
	node := current
	node.Type, node.Title = in.Type, in.Title
	if in.ParentID.Present {
		node.ParentID = in.ParentID.Value
	}
	node.Name = menuText(in.Name, current.Name)
	node.Path = menuText(in.Path, current.Path)
	node.Component = menuText(in.Component, current.Component)
	node.PermissionKey = menuText(in.PermissionKey, current.PermissionKey)
	node.Icon = menuText(in.Icon, current.Icon)
	if in.Meta != nil {
		node.Meta = db.NewJSON(*in.Meta)
	}
	if current.ID == 0 {
		node.Sort, node.Hidden, node.Status = in.Sort.Value, in.Hidden.Value, in.Status.Value
	} else {
		if node.Type != current.Type || node.PermissionKey != current.PermissionKey {
			return node, adminerr.NodeTypeOrKeyChanged
		}
		if current.PluginID != "" && (node.Name != current.Name || node.Type == enums.PermissionAction && node.ParentID != current.ParentID) {
			return node, adminerr.ImportedNodeIdentityChanged
		}
	}
	if err := validateMenu(node); err != nil {
		return node, err
	}
	catalog := catchadmin.From(ctx).Catalog()
	if node.PermissionKey != "" && catalog.PermissionOwner(node.PermissionKey) == "" {
		return node, adminerr.UndeclaredPermissionKey
	}
	if component, ok := strings.CutPrefix(node.Component, "/plugins/"); ok {
		owner, file, _ := strings.Cut(component, "/")
		if file == "" || !catalog.Has(owner) {
			return node, adminerr.UnknownPluginComponent
		}
		if current.PluginID != "" && current.PluginID != owner {
			return node, adminerr.ComponentPluginMismatch
		}
		node.PluginID = owner
	}
	if node.ParentID != 0 && node.ParentID != current.ParentID {
		return node, node.CheckParent(ctx)
	}
	return node, nil
}

func validateMenu(in models.Permission) error {
	meta := in.Meta.V
	if err := meta.Validate(); err != nil {
		return adminerr.InvalidMenuMeta(err)
	}
	for _, path := range []string{in.Path, in.Component} {
		if path != "" && !plugin.IsLocalMenuPath(path) {
			return adminerr.InvalidMenuPath
		}
	}

	needsLink := in.Type == enums.PermissionIframe || in.Type == enums.PermissionExternal
	hasLink := meta.Link != ""
	if needsLink != hasLink {
		return adminerr.InvalidMenuLink
	}
	if in.Component != "" && in.Type != enums.PermissionPage {
		return adminerr.UnexpectedComponent
	}
	if in.PermissionKey != "" && in.Type != enums.PermissionAction {
		return adminerr.UnexpectedPermissionKey
	}

	switch in.Type {
	case enums.PermissionPage:
		if in.Name == "" || in.Path == "" || in.Component == "" {
			return adminerr.IncompletePage
		}
	case enums.PermissionAction:
		if in.PermissionKey == "" || in.Name != "" || in.Path != "" || meta != (plugin.MenuMeta{}) {
			return adminerr.InvalidAction
		}
	case enums.PermissionIframe:
		if !plugin.IsIframePath(in.Path) {
			return adminerr.InvalidIframePath
		}
	case enums.PermissionExternal:
		if in.Path != "" {
			return adminerr.InvalidExternalPath
		}
	}
	return nil
}
