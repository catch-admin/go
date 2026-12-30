package cache_test

import (
	"testing"
	"time"

	"go.catchadmin.com/catchadmin/tests/testapp"
	laravel "go.laravel.com"
	laravelcache "go.laravel.com/cache"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"plugins/monitor/enums"
	"plugins/monitor/internal/cache"
	"plugins/monitor/internal/options"
)

func TestDatabaseSnapshotCountsUnexpiredKeysAcrossPrefixes(t *testing.T) {
	c := testapp.New(t, laravel.Options{Migrations: []db.Migration{
		{Name: "create_cache", Run: laravelcache.CreateTables},
	}}, laraveltest.Env(map[string]string{
		"CACHE_STORE": "database", "CACHE_PREFIX": "app_", "DB_CACHE_TABLE": "monitor_test_cache",
	})).FreezeSecond()
	ctx := c.Context()
	now := c.Now().UTC()
	if err := db.Table("monitor_test_cache").Insert(ctx,
		db.Values{"key": "app_one", "value": "1", "expiration": now.Add(time.Hour)},
		db.Values{"key": "other_two", "value": "2", "expiration": now.Add(time.Hour)},
		db.Values{"key": "app_expired", "value": "3", "expiration": now},
		db.Values{"key": "other_expired", "value": "4", "expiration": now.Add(-time.Hour)},
	); err != nil {
		t.Fatal(err)
	}
	s, err := cache.Read(ctx, options.Defaults())
	if err != nil {
		t.Fatal(err)
	}
	if s.Status != enums.CacheConnected || s.Prefix != "app_" || s.KeyScope != enums.CacheKeyTable ||
		s.KeyCount == nil || *s.KeyCount != 2 {
		t.Fatalf("unexpected database snapshot: %+v", s)
	}
}
