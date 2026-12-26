package listeners

import (
	"context"
	"time"

	"go.catchadmin.com/catchadmin/events"
	laravel "go.laravel.com"

	"plugins/system/models"
)

func HandleNotify(ctx context.Context, n events.Notify) error {
	if len(n.To) > 0 {
		laravel.Background(ctx, func(ctx context.Context) error {
			ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
			defer cancel()
			return models.RecordNotifications(ctx, n)
		})
	}
	return nil
}
