package audit

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"plugins/monitor/models"
	"plugins/monitor/monitorerr"
)

func ApplyAction(ctx context.Context, no string, version int, entry models.AuditAction) (models.AuditEvent, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.AuditEvent, error) {
		e, err := model.Query[models.AuditEvent]().WhereEq("event_no", no).First(ctx)
		if err != nil {
			return e, err
		}
		next, ok := e.Status.Transition(entry.Action)
		if e.Version != version || !ok {
			return e, monitorerr.EventChanged
		}

		entry.EventID = e.ID
		entry.FromStatus = e.Status
		entry.ToStatus = next

		var openKey *string
		if next.IsOpen() {
			openKey = &e.GroupKey
		}
		n, err := model.Query[models.AuditEvent]().WhereEq("id", e.ID).WhereEq("version", version).
			Update(ctx, db.Values{"status": next, "open_key": openKey, "version": version + 1})
		if err != nil {
			if db.IsUniqueViolation(err) {
				return e, monitorerr.OpenEventExists
			}
			return e, fmt.Errorf("update status of audit event %d: %w", e.ID, err)
		}
		if n == 0 {
			return e, monitorerr.EventChanged
		}
		if err := model.Create(ctx, &entry); err != nil {
			return e, fmt.Errorf("record %s for audit event %d: %w", entry.Action, e.ID, err)
		}
		e.Status, e.OpenKey, e.Version = next, openKey, version+1
		return e, nil
	})
}
