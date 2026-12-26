package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"plugins/monitor/monitorerr"
)

// AuditWindow is the UTC alignment interval and the overlap for the next scan.
const AuditWindow = 5 * time.Minute

const (
	auditStream        = "logs"
	pendingAuditStream = "logs:pending"
)

type AuditCursor struct {
	model.Model

	ID             string    `json:"stream" db:"stream"`
	ProcessedUntil time.Time `json:"processed_until"`
	UpdatedAt      time.Time `json:"updated_at"`
}

func (AuditCursor) TableName() string { return "monitor_audit_cursors" }

func CurrentAuditCursor(ctx context.Context) (AuditCursor, error) {
	return model.Find[AuditCursor](db.Writer(ctx), auditStream)
}

// Keep the initial start separate from the progress shown to users.
func InitialAuditCursor(ctx context.Context, start, now time.Time) (AuditCursor, error) {
	row, _, err := model.FirstOrCreate[AuditCursor](ctx, db.Values{"stream": pendingAuditStream},
		db.Values{"processed_until": start, "updated_at": now})
	return row, err
}

func (c AuditCursor) NextBatch(boundary time.Time, span time.Duration) (time.Time, time.Time) {
	start := c.ProcessedUntil
	if c.ID == auditStream && !start.After(boundary) {
		start = start.Add(-AuditWindow)
	}
	return start, earliest(c.ProcessedUntil.Add(span), boundary)
}

func (c *AuditCursor) Advance(ctx context.Context, until time.Time) error {
	now := date.Now(ctx).UTC()
	affected, err := model.Query[AuditCursor]().
		WhereEq("stream", c.ID).
		WhereEq("processed_until", c.ProcessedUntil).
		Update(ctx, db.Values{"stream": auditStream, "processed_until": until, "updated_at": now})
	if err != nil {
		return err
	}
	if affected == 0 && until.After(c.ProcessedUntil) {
		return monitorerr.CursorChanged
	}
	c.ID, c.ProcessedUntil, c.UpdatedAt = auditStream, until, now
	return nil
}
