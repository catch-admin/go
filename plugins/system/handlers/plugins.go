package handlers

import (
	"encoding/json/v2"
	"errors"
	"maps"
	"os"
	"path/filepath"
	"regexp"

	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/api"
	"go.catchadmin.com/catchadmin/plugin"
	"go.laravel.com/config"
	"go.laravel.com/web"

	"plugins/system/systemerr"
)

type Plugin struct{}

type PluginDependencyDetails struct {
	Plugins  map[string]string `json:"plugins,omitempty"`
	Backend  map[string]string `json:"backend,omitempty"`
	Frontend map[string]string `json:"frontend,omitempty"`
}

type PluginView struct {
	ID                string                  `json:"id"`
	Title             string                  `json:"title"`
	Description       string                  `json:"description"`
	Version           string                  `json:"version"`
	Core              string                  `json:"core"`
	Enabled           bool                    `json:"enabled"`
	Restriction       *plugin.ConflictError   `json:"restriction,omitempty"`
	Permanent         bool                    `json:"permanent"`
	Dependencies      []string                `json:"dependencies"`
	DependencyDetails PluginDependencyDetails `json:"dependency_details,omitempty"`
	Setup             bool                    `json:"setup"`
	Menus             []plugin.Menu           `json:"menus"`
	Permissions       []string                `json:"permissions"`
}

// Do not expose local paths or repository URLs (which may contain credentials).
var npmVersion = regexp.MustCompile(`^(?:workspace:)?[a-zA-Z0-9~^*<=>][0-9a-zA-Z.*<>=~^+| -]*$`)

func dependencyDetails(root string, m plugin.Manifest) PluginDependencyDetails {
	details := PluginDependencyDetails{Plugins: m.Requires}
	// Deployments with a prebuilt UI may omit the npm manifests.
	data, err := os.ReadFile(filepath.Join(root, "plugins", m.ID, "web", "package.json"))
	var pkg struct {
		Dependencies map[string]string `json:"dependencies"`
	}
	if err == nil && json.Unmarshal(data, &pkg) == nil {
		maps.DeleteFunc(pkg.Dependencies, func(_ string, version string) bool { return !npmVersion.MatchString(version) })
		details.Frontend = pkg.Dependencies
	}
	return details
}

func pluginViews(root string, catalog *plugin.Catalog, states []catchadmin.Status) []PluginView {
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
			Dependencies:      catalog.Dependencies(m.ID),
			DependencyDetails: dependencyDetails(root, m),
			Menus:             m.Menus, Permissions: m.Permissions,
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
	return api.OK(pluginViews(config.From(r).App.BasePath, runtime.Catalog(), states))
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
