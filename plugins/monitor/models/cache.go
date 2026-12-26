package models

import (
	"context"
	"time"

	"go.catchadmin.com/catchadmin/resource"
	"go.laravel.com/db"
)

func CacheCount(ctx context.Context, table, prefix string, now time.Time) (int, error) {
	q := db.Table(table).Where("expiration", ">", now)
	if prefix != "" {
		q = q.WhereLike("key", resource.Prefix.LikePattern(prefix), true)
	}
	return q.Count(ctx)
}

func CacheAvailable(ctx context.Context, table string) error {
	_, err := db.Table(table).Exists(ctx)
	return err
}
