package handlers

import (
	"cmp"
	"maps"
	"slices"

	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/api"
	"go.catchadmin.com/catchadmin/plugin"
	"go.laravel.com/web"

	"plugins/admin/middleware"
	"plugins/internal/settings"
	"plugins/monitor/enums"
	"plugins/monitor/models"
)

type AuditRuleOptions struct{}

type ruleOption struct {
	Label    string       `json:"label"`
	Value    string       `json:"value"`
	Children []ruleOption `json:"children,omitempty"`
}

type RuleOptions struct {
	Plugins             []ruleOption `json:"plugins"`
	OperationLogEnabled bool         `json:"operation_log_enabled"`
	Template            RuleEditor   `json:"template"`
}

func (AuditRuleOptions) Index(r *web.Request) *web.Response {
	active, err := catchadmin.From(r).Active(r)
	if err != nil {
		return api.Fail(err)
	}
	logged, err := middleware.LogActionsByPlugin(r)
	if err != nil {
		return api.Fail(err)
	}
	options := make([]ruleOption, 0, len(active))
	for _, m := range active {
		id := m.ID
		actions := logged[id]
		if len(actions) == 0 {
			continue
		}
		item := ruleOption{Label: cmp.Or(m.Title, id), Value: id}
		var addMenus func([]plugin.Menu)
		addMenus = func(menus []plugin.Menu) {
			for _, menu := range menus {
				group := ruleOption{Label: menu.Title, Value: "@" + menu.Name}
				for _, a := range menu.Actions {
					if _, ok := actions[a.Permission]; ok {
						group.Children = append(group.Children, ruleOption{Label: a.Title, Value: a.Permission})
						delete(actions, a.Permission)
					}
				}
				if len(group.Children) > 0 {
					item.Children = append(item.Children, group)
				}
				addMenus(menu.Children)
			}
		}
		addMenus(m.Menus)
		for _, key := range m.Permissions {
			if _, ok := actions[key]; ok {
				item.Children = append(item.Children, ruleOption{Label: cmp.Or(m.PermissionTitles[key], key), Value: key})
				delete(actions, key)
			}
		}
		for _, key := range slices.Sorted(maps.Keys(actions)) {
			item.Children = append(item.Children, ruleOption{Label: actions[key], Value: key})
		}
		options = append(options, item)
	}
	logs, err := settings.LogOptions(r)
	if err != nil {
		return api.Fail(err)
	}
	template := models.AuditRule{
		Type: enums.AuditOperation, Level: enums.AuditMedium, Result: enums.ResultSuccess, Threshold: 1, Enabled: true,
	}
	return api.OK(RuleOptions{options, logs.Enabled, editRule(template)})
}
