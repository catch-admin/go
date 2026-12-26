package models

import (
	"context"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"plugins/admin/enums"
	admin "plugins/admin/models"
	"plugins/monitor/internal/clock"
)

const loginTrendDays = 7

func loginTrendStart(ctx context.Context, now time.Time) time.Time {
	return clock.StartOfDay(ctx, now).AddDate(0, 0, 1-loginTrendDays)
}

type LoginDay struct {
	Date    string `json:"date"`
	Success int    `json:"success"`
	Failed  int    `json:"failed"`
}

func LoginTrend(ctx context.Context, actor admin.Admin, now time.Time) ([]LoginDay, []admin.LoginLog, error) {
	ctx = db.Writer(ctx)
	start := loginTrendStart(ctx, now)
	logs := model.Query[admin.LoginLog]().WhereEqIf(!actor.IsSuperAdmin, "admin_id", actor.ID)

	// Explicit UTC boundaries keep MySQL and PostgreSQL independent of their session time zones.
	days := make([]LoginDay, loginTrendDays)
	var bucket strings.Builder
	bucket.WriteString("CASE")
	var args []any
	for i := range days {
		days[i].Date = start.AddDate(0, 0, i).Format(time.DateOnly)
		bucket.WriteString(" WHEN login_at < ? THEN " + strconv.Itoa(i))
		args = append(args, start.AddDate(0, 0, i+1).UTC())
	}
	rows, err := logs.WhereGe("login_at", start.UTC()).WhereLe("login_at", now.UTC()).
		Select("status").Select("count(*) as attempts").
		SelectRaw(bucket.String()+" END AS bucket", args...).
		GroupBy("bucket", "status").Get[struct {
		Bucket   int
		Status   enums.LoginStatus
		Attempts int
	}](ctx)
	if err != nil {
		return nil, nil, err
	}
	for _, row := range rows {
		switch row.Status {
		case enums.LoginSucceeded:
			days[row.Bucket].Success = row.Attempts
		case enums.LoginFailed:
			days[row.Bucket].Failed = row.Attempts
		}
	}
	recent, err := logs.OrderByDesc("login_at").OrderByDesc("id").Limit(8).Get(ctx)
	return days, recent, err
}
