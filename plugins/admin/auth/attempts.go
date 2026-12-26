package auth

import (
	"context"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/cache"

	"plugins/admin/adminerr"
	"plugins/admin/models"
	"plugins/internal/settings"
)

type loginAttempts struct {
	key     string
	limit   int
	lockFor time.Duration
}

// All identifiers for the same account share the failure counter.
func attemptsFor(id int64, identifier string, policy settings.Security) loginAttempts {
	key := "admin:fail:" + strconv.FormatInt(id, 10)
	if id == 0 {
		key = "admin:fail:unknown:" + models.TokenHash(strings.ToLower(identifier))
	}
	return loginAttempts{key: key, limit: policy.LockAttempts, lockFor: time.Duration(policy.LockMinutes) * time.Minute}
}

func (a loginAttempts) checkLocked(ctx context.Context) error {
	if a.limit == 0 {
		return nil
	}
	locked, _, err := cache.Get[bool](ctx, a.key+":locked")
	if err != nil {
		return err
	}
	if locked {
		return adminerr.LoginThrottled
	}
	return nil
}

func (a loginAttempts) recordFailure(ctx context.Context) error {
	if a.limit == 0 {
		return nil
	}
	count, err := cache.IncrementOrAdd(ctx, a.key, 1, 24*time.Hour)
	if err != nil || count < int64(a.limit) {
		return err
	}
	if err := cache.Put(ctx, a.key+":locked", true, a.lockFor); err != nil {
		return err
	}
	return a.clear(ctx)
}

func (a loginAttempts) clear(ctx context.Context) error {
	if a.limit == 0 {
		return nil
	}
	return cache.Forget(ctx, a.key)
}
