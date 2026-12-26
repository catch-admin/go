// Package clock provides Monitor's business time in the host's time zone.
package clock

import (
	"context"
	"time"

	"go.catchadmin.com/catchadmin"
	"go.laravel.com/date"
)

func Location(ctx context.Context) *time.Location {
	return catchadmin.Location(ctx)
}

func Now(ctx context.Context) time.Time {
	return date.Now(ctx).In(Location(ctx))
}

func StartOfDay(ctx context.Context, t time.Time) time.Time {
	return date.StartOfDay(t.In(Location(ctx)))
}
