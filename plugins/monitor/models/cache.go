package models

import (
	"context"
	"time"

	"go.laravel.com/db"
)

func CacheCount(ctx context.Context, table string, now time.Time) (int, error) {
	return db.Table(table).WhereGt("expiration", now).Count(ctx)
}

func CacheAvailable(ctx context.Context, table string) error {
	_, err := db.Table(table).Exists(ctx)
	return err
}
