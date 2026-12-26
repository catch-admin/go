package handlers

import (
	"cmp"
	"net/http"
	"slices"

	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/api"
	"go.catchadmin.com/catchadmin/plugin"
	"go.laravel.com/web"

	"plugins/admin/middleware"
	"plugins/internal/settings"
	"plugins/system/handlers/requests"
)

type Setting struct{}

type SettingsDetail struct {
	Tabs         []plugin.Setting      `json:"tabs"`
	LogActions   []string              `json:"log_actions"`
	Basic        settings.Basic        `json:"basic"`
	Login        settings.Login        `json:"login"`
	Security     settings.Security     `json:"security"`
	OperationLog settings.OperationLog `json:"operation_log"`
	Upload       settings.Upload       `json:"upload"`
}

func (Setting) Index(r *web.Request) *web.Response {
	active, err := catchadmin.From(r).Active(r)
	if err != nil {
		return api.Fail(err)
	}
	var tabs []plugin.Setting
	for _, m := range active {
		tabs = append(tabs, m.Settings...)
	}
	slices.SortStableFunc(tabs, func(a, b plugin.Setting) int { return cmp.Compare(a.Sort, b.Sort) })
	basic, err := settings.Branding(r)
	if err != nil {
		return api.Fail(err)
	}
	login, err := settings.LoginOptions(r)
	if err != nil {
		return api.Fail(err)
	}
	security, err := settings.SecurityOptions(r)
	if err != nil {
		return api.Fail(err)
	}
	logs, err := settings.LogOptions(r)
	if err != nil {
		return api.Fail(err)
	}
	upload, err := settings.UploadOptions(r)
	if err != nil {
		return api.Fail(err)
	}
	actions, err := middleware.LogActions(r)
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(SettingsDetail{
		Tabs: tabs, LogActions: actions, Basic: basic, Login: login,
		Security: security, OperationLog: logs, Upload: upload,
	}).WithHeader("Cache-Control", "no-store")
}

func (Setting) Update(r *web.Request) *web.Response {
	group := r.PathValue("group")
	var values any
	var err error
	switch group {
	case "basic":
		values, err = r.Validate[settings.Basic]()
	case "login":
		values, err = requests.ValidateLoginSettings(r)
	case "security":
		values, err = requests.ValidateSecuritySettings(r)
	case "operation_log":
		values, err = requests.ValidateLogSettings(r)
	case "upload":
		values, err = r.Validate[settings.Upload]()
	default:
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return api.Fail(err)
	}
	if err := settings.Set(r, group, values); err != nil {
		return api.Fail(err)
	}
	return api.OK(values).WithHeader("Cache-Control", "no-store")
}
