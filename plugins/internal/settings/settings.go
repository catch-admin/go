// Package settings stores global admin settings by group and key.
package settings

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

const prefix = "admin:settings:"

type record struct {
	model.Model

	ID        int64
	Group     string
	Key       string
	Value     db.JSON[json.RawMessage]
	CreatedAt *time.Time
	UpdatedAt *time.Time
}

func (*record) TableName() string { return "admin_settings" }

func Group(ctx context.Context, group string) (map[string]json.RawMessage, error) {
	return Read(ctx, group, map[string]json.RawMessage{})
}

// Read overlays a stored group on its typed defaults.
func Read[T any](ctx context.Context, group string, defaults T) (T, error) {
	data, err := cache.Remember(ctx, prefix+group, 5*time.Minute, func(ctx context.Context) (json.RawMessage, error) {
		rows, err := model.Query[record]().WhereEq("group", group).Get(db.Writer(ctx))
		if err != nil {
			return nil, err
		}
		values := make(map[string]json.RawMessage, len(rows))
		for _, row := range rows {
			values[row.Key] = row.Value.V
		}
		return json.Marshal(values)
	})
	if err != nil {
		return defaults, err
	}
	err = json.Unmarshal(data, &defaults)
	return defaults, err
}

func Get[T any](ctx context.Context, path string, fallback ...T) (T, error) {
	var value T
	if len(fallback) > 0 {
		value = fallback[0]
	}
	group, key, ok := strings.Cut(path, ".")
	if !ok || group == "" || key == "" {
		return value, fmt.Errorf("invalid setting path %q", path)
	}
	values, err := Group(ctx, group)
	if err != nil || values[key] == nil {
		return value, err
	}
	err = json.Unmarshal(values[key], &value)
	return value, err
}

// Set writes the supplied fields together and leaves other keys intact.
func Set(ctx context.Context, group string, values any) error {
	data, err := json.Marshal(values)
	if err != nil {
		return err
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	rows := make([]record, 0, len(fields))
	for key, value := range fields {
		rows = append(rows, record{Group: group, Key: key, Value: db.NewJSON(value)})
	}
	if _, err := model.Upsert(ctx, rows, []string{"group", "key"}, "value"); err != nil {
		return err
	}
	return cache.Forget(ctx, prefix+group)
}
