package auth

import (
	"context"
	"slices"

	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/plugin"
	"go.catchadmin.com/catchadmin/tree"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"plugins/admin/enums"
	"plugins/admin/models"
)

type Navigation struct {
	Roles   []string `json:"role_codes"`
	Actions []string `json:"actions"`
	Menus   []Menu   `json:"menus"`
}

type Menu struct {
	ID        int64                `json:"id"`
	Type      enums.PermissionType `json:"type"`
	Name      string               `json:"name"`
	Path      string               `json:"path"`
	Component string               `json:"component,omitempty"`
	Meta      MenuMeta             `json:"meta"`
	Children  []Menu               `json:"children,omitempty"`
}

type MenuMeta struct {
	plugin.MenuMeta
	Title  string `json:"title"`
	Icon   string `json:"icon,omitempty"`
	Hidden bool   `json:"isHide,omitzero"`
}

func NavigationFor(ctx context.Context, adminUser models.Admin) (Navigation, error) {
	writer := db.Writer(ctx)
	roles, err := model.Related[models.Role](&adminUser, "roles").
		OrderBy("code").Pluck[string](writer, "code")
	if err != nil {
		return Navigation{}, err
	}

	runtime := catchadmin.From(ctx)
	if adminUser.IsSuperAdmin {
		active, err := runtime.Active(ctx)
		if err != nil {
			return Navigation{}, err
		}
		nodes, err := models.PermissionTree(ctx)
		if err != nil {
			return Navigation{}, err
		}
		enabled := make(map[string]bool, len(active))
		var actions []string
		for _, m := range active {
			enabled[m.ID] = true
			actions = append(actions, m.Permissions...)
		}
		slices.Sort(actions)
		menus := renderMenus(nodes, func(n *models.Permission) bool {
			return n.PluginID == "" || enabled[n.PluginID]
		}, nil)
		return Navigation{Roles: roles, Actions: actions, Menus: menus}, nil
	}

	empty := Navigation{Roles: roles, Actions: []string{}, Menus: []Menu{}}
	if len(roles) == 0 {
		return empty, nil
	}
	ids, err := model.Query[models.Permission]().
		WhereRelationEq("roles.admins", "id", adminUser.ID).
		Pluck[int64](writer, "id")
	if err != nil {
		return Navigation{}, err
	}
	if len(ids) == 0 {
		return empty, nil
	}
	granted := make(map[int64]bool, len(ids))
	for _, id := range ids {
		granted[id] = true
	}

	active, err := runtime.ActiveIDs(ctx)
	if err != nil {
		return Navigation{}, err
	}
	nodes, err := models.PermissionTree(ctx)
	if err != nil {
		return Navigation{}, err
	}
	enabled := make(map[string]bool, len(active))
	for _, id := range active {
		enabled[id] = true
	}
	catalog := runtime.Catalog()
	actions := make([]string, 0, len(ids))
	menus := renderMenus(nodes, func(n *models.Permission) bool {
		return granted[n.ID] && (n.PluginID == "" || enabled[n.PluginID])
	}, func(key string) {
		if enabled[catalog.PermissionOwner(key)] {
			actions = append(actions, key)
		}
	})
	slices.Sort(actions)
	return Navigation{Roles: roles, Actions: slices.Compact(actions), Menus: menus}, nil
}

func renderMenus(nodes []*tree.Node[models.Permission], allowed func(*models.Permission) bool, onAction func(string)) []Menu {
	menus := []Menu{}
	for _, item := range nodes {
		n := &item.Value
		var children []Menu
		if len(item.Children) > 0 {
			children = renderMenus(item.Children, allowed, onAction)
		}
		if n.Status != enums.StatusEnabled {
			continue
		}
		if n.Type == enums.PermissionAction {
			if onAction != nil && allowed(n) {
				onAction(n.PermissionKey)
			}
			continue
		}
		if !allowed(n) {
			menus = append(menus, children...)
			continue
		}
		if n.Type == enums.PermissionDirectory && len(children) == 0 {
			continue
		}
		if cap(menus) == 0 {
			menus = make([]Menu, 0, len(nodes))
		}
		menus = append(menus, makeMenu(n, children))
	}
	return menus
}

func makeMenu(n *models.Permission, children []Menu) Menu {
	return Menu{
		ID:        n.ID,
		Type:      n.Type,
		Name:      n.Name,
		Path:      n.Path,
		Component: n.Component,
		Meta: MenuMeta{
			MenuMeta: n.Meta.V,
			Title:    n.Title,
			Icon:     n.Icon,
			Hidden:   n.Hidden,
		},
		Children: children,
	}
}
