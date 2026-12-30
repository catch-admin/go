package monitor_test

import (
	"net/url"
	"os"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"

	"plugins/monitor/enums"
	"plugins/monitor/internal/cache"
	"plugins/monitor/internal/options"
)

func TestRedisSnapshot(t *testing.T) {
	server := os.Getenv("LARAVEL_TEST_REDIS_URL")
	if server == "" {
		t.Skip("LARAVEL_TEST_REDIS_URL isn't set")
	}
	u, err := url.Parse(server)
	if err != nil {
		t.Fatal("invalid test Redis URL")
	}
	query := u.Query()
	query.Set("db", "3")
	u.RawQuery = query.Encode()
	cfg := laraveltest.Config()
	cfg.Cache.Store = "redis"
	cfg.Redis.Connections["cache"] = config.RedisConnection{URL: u.String(), DB: 1}
	ctx := laraveltest.New(t, laravel.Options{Config: cfg}).Context()
	s, err := cache.Read(ctx, options.Defaults())
	if err != nil {
		t.Fatal(err)
	}
	if s.Status != enums.CacheConnected || s.KeyScope != enums.CacheKeyDB || s.DB == nil || *s.DB != 3 || s.KeyCount == nil ||
		s.OpsPerSecond == nil || s.UsedMemoryBytes == nil || s.ConnectedClients == nil {
		t.Fatalf("unexpected Redis snapshot: %+v", s)
	}
}
