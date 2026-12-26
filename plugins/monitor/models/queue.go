package models

import (
	"cmp"
	"context"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/lang"
	"go.laravel.com/pagination"
	"go.laravel.com/queue"

	"plugins/monitor/monitorerr"
)

type FailedJob struct {
	ID         string    `json:"id"`
	JobID      string    `json:"job_id"`
	Name       string    `json:"name"`
	Connection string    `json:"connection"`
	Queue      string    `json:"queue"`
	FailedAt   time.Time `json:"failed_at"`
	Reason     string    `json:"reason"`
}

type failureRow struct {
	ID         int64
	JobID      string
	Connection string
	Queue      string
	FailedAt   time.Time
	Error      string
	Payload    string
}

func FailedJobs(ctx context.Context, page pagination.Page) (*pagination.Paginator[FailedJob], error) {
	if queue.From(ctx).Failed() == nil {
		return nil, monitorerr.JobStorageDisabled
	}
	cfg := config.From(ctx).Queue.Failed
	if cfg.Connection != "" {
		ctx = db.Connection(ctx, cfg.Connection)
	}
	rows, err := db.Table(cfg.Table).On(db.From(ctx).Writer()).
		Select("id", "job_id", "connection", "queue", "failed_at", "error", "payload").
		OrderByDesc("failed_at").OrderByDesc("id").Paginate[failureRow](ctx, page)
	if err != nil {
		return nil, err
	}
	return rows.Map(func(row failureRow) FailedJob {
		job := queue.FailedJob{Payload: []byte(row.Payload)}
		return FailedJob{
			ID: strconv.FormatInt(row.ID, 10), JobID: row.JobID, Name: cmp.Or(job.Name(), lang.Get(ctx, "monitor.queue.unknown")),
			Connection: row.Connection, Queue: row.Queue, FailedAt: row.FailedAt.UTC(),
			Reason: failureReason(ctx, row.Error),
		}
	}), nil
}

func failureReason(ctx context.Context, message string) string {
	msg := strings.ToLower(message)
	switch {
	case strings.Contains(msg, "timeout"), strings.Contains(msg, "timed out"), strings.Contains(msg, "deadline exceeded"):
		return lang.Get(ctx, "monitor.queue.timeout")
	case strings.Contains(msg, "connection refused"):
		return lang.Get(ctx, "monitor.queue.refused")
	case strings.Contains(msg, "permission denied"):
		return lang.Get(ctx, "monitor.queue.denied")
	case strings.Contains(msg, "panic:"):
		return lang.Get(ctx, "monitor.queue.exception")
	default:
		return lang.Get(ctx, "monitor.queue.failed")
	}
}
