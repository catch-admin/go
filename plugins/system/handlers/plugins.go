package handlers

import (
	"errors"

	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/api"
	"go.catchadmin.com/catchadmin/plugin"
	"go.laravel.com/web"

	"plugins/system/systemerr"
)

type Plugin struct{}

type PluginView struct {
	ID           string                `json:"id"`
	Title        string                `json:"title"`
	Description  string                `json:"description"`
	Version      string                `json:"version"`
	Core         string                `json:"core"`
	Enabled      bool                  `json:"enabled"`
	Restriction  *plugin.ConflictError `json:"restriction,omitempty"`
	Permanent    bool                  `json:"permanent"`
	Dependencies []string              `json:"dependencies"`
	Setup        bool                  `json:"setup"`
	Menus        []plugin.Menu         `json:"menus"`
	Permissions  []string              `json:"permissions"`
}

func pluginViews(catalog *plugin.Catalog, states []catchadmin.Status) []PluginView {
	byID := make(map[string]catchadmin.Status, len(states))
	for _, state := range states {
		byID[state.ID] = state
	}
	entries := catalog.Entries()
	views := make([]PluginView, 0, len(entries))
	for _, entry := range entries {
		m := entry.Manifest
		views = append(views, PluginView{
			ID: m.ID, Title: m.Title, Description: m.Description,
			Version: m.Version, Core: m.Core, Enabled: byID[m.ID].Enabled,
			Restriction: byID[m.ID].Restriction,
			Permanent:   entry.Plugin.Permanent, Setup: entry.Plugin.BeforeEnable != nil,
			Dependencies: catalog.Dependencies(m.ID),
			Menus:        m.Menus, Permissions: m.Permissions,
		})
	}
	return views
}

func (Plugin) Index(r *web.Request) *web.Response {
	runtime := catchadmin.From(r)
	states, err := runtime.List(r)
	if err != nil {
		return api.Fail(err)
	}
	return api.OK(pluginViews(runtime.Catalog(), states))
}

func (Plugin) Enable(r *web.Request) *web.Response  { return changePlugin(r, true) }
func (Plugin) Disable(r *web.Request) *web.Response { return changePlugin(r, false) }

func changePlugin(r *web.Request, enable bool) *web.Response {
	var err error
	runtime := catchadmin.From(r)
	id := r.PathValue("id")
	if enable {
		err = runtime.Enable(r, id)
	} else {
		err = runtime.Disable(r, id)
	}
	if err == nil {
		return api.OK(nil)
	}
	if errors.Is(err, plugin.ErrUnknown) {
		return api.Fail(systemerr.UnknownPlugin)
	}
	if conflict, ok := errors.AsType[*plugin.ConflictError](err); ok {
		return api.Fail(systemerr.PluginConflict(conflict))
	}
	return api.Fail(err)
}
