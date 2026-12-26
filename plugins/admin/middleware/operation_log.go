package middleware

import (
	"context"
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.catchadmin.com/catchadmin"
	"go.catchadmin.com/catchadmin/plugin"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"plugins/admin/auth"
	"plugins/admin/models"
	"plugins/internal/settings"
)

type OperationLog struct{}

// RequiredOperationLog always records the action without request parameters.
type RequiredOperationLog struct{}

// LogOwner keeps signed-in System routes in the same log and audit group.
func LogOwner(catalog *plugin.Catalog, action string) string {
	if _, ok := settings.SystemLogActions[action]; ok {
		return "system"
	}
	return catalog.PermissionOwner(action)
}

// LogActions lists only actions that can be excluded from ordinary logging.
func LogActions(ctx context.Context) ([]string, error) {
	groups, err := activeLogActions(ctx, OperationLog{})
	if err != nil {
		return nil, err
	}
	actions := make([]string, 0)
	for _, group := range groups {
		for action := range group {
			actions = append(actions, action)
		}
	}
	slices.Sort(actions)
	return actions, nil
}

// LogActionsByPlugin groups ordinary and required actions by their log owner.
// Values supply labels for actions without a permission in the plugin manifest.
func LogActionsByPlugin(ctx context.Context) (map[string]map[string]string, error) {
	return activeLogActions(ctx, OperationLog{}, RequiredOperationLog{})
}

func activeLogActions(ctx context.Context, loggers ...web.Middleware) (map[string]map[string]string, error) {
	app := catchadmin.From(ctx)
	active, err := app.ActiveIDs(ctx)
	if err != nil {
		return nil, err
	}
	catalog := app.Catalog()
	groups := make(map[string]map[string]string, len(active))
	for _, id := range active {
		groups[id] = make(map[string]string)
	}
	for _, logger := range loggers {
		for name, provider := range catalog.RoutesWithMiddleware(logger) {
			owner := LogOwner(catalog, name)
			if groups[provider] != nil && groups[owner] != nil {
				groups[owner][name] = settings.SystemLogActions[name]
			}
		}
	}
	return groups, nil
}

func (OperationLog) Handle(r *web.Request, next web.Next) *web.Response {
	options, err := settings.LogOptions(r)
	if err != nil {
		r.Report(err)
		return recordOperation(r, next, settings.OperationLog{})
	}
	if !options.Enabled || !slices.Contains(options.Methods, r.Method) || slices.Contains(options.ExcludeActions, r.Route().Name) {
		return next(r)
	}
	return recordOperation(r, next, options)
}

func (RequiredOperationLog) Handle(r *web.Request, next web.Next) *web.Response {
	return recordOperation(r, next, settings.OperationLog{})
}

func recordOperation(r *web.Request, next web.Next, options settings.OperationLog) *web.Response {
	admin, err := auth.Current(r)
	if err != nil {
		r.Report(err)
		return next(r)
	}

	start := time.Now()
	res := next(r)
	action := r.Route().Name
	var result struct {
		Code *int `json:"code"`
	}
	if len(res.Body) > 0 {
		if err := json.Unmarshal(res.Body, &result); err != nil {
			result.Code = nil
			r.Report(err)
		}
	}
	err = model.Create(event.Muted(r), &models.OperationLog{
		AdminID: admin.ID, Username: admin.Username,
		PluginID: LogOwner(catchadmin.From(r).Catalog(), action), Action: action,
		Path: r.URL.Path, Method: r.Method, IP: r.IP(),
		HTTPCode: res.Status, Code: result.Code, Duration: int(time.Since(start).Milliseconds()),
		Params: operationParams(r, options), CreatedAt: date.Now(r).UTC(),
	})
	if err != nil {
		r.Report(err)
	}
	return res
}

var contactParam = regexp.MustCompile(`(?i)(^|\.)(email|mobile)(\.|$)`)
var sensitiveParam = regexp.MustCompile(`(?i)password|passwd|token|secret|authorization|cookie|api[_-]?key`)

func operationParams(r *web.Request, options settings.OperationLog) *db.JSON[map[string]any] {
	if !options.RecordParams {
		return nil
	}
	params := make(map[string]any)
	// Transform visits parsed form, JSON and query fields by their full dot paths.
	r.Transform(func(key string, value any) any {
		if sensitiveParam.MatchString(key) {
			return value
		}
		path := strings.ToLower(key)
		for _, field := range options.ExcludeFields {
			if strings.Contains(path, strings.ToLower(field)) {
				return value
			}
		}
		if contactParam.MatchString(key) {
			params[key] = "***"
		} else {
			params[key] = value
		}
		return value
	})
	if len(params) == 0 {
		return nil
	}
	value := db.NewJSON(params)
	data, err := value.MarshalJSON()
	if err != nil {
		return nil
	}
	if len(data) > options.MaxBytes {
		value = db.NewJSON(map[string]any{
			"_truncated": true, "_original_bytes": len(data), "_field_count": len(params),
		})
	}
	return &value
}
