package models

import (
	"context"
	"slices"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"plugins/internal/settings"
	"plugins/monitor/enums"
	"plugins/monitor/internal/options"
)

func earliest(times ...time.Time) time.Time {
	return slices.MinFunc(times, time.Time.Compare)
}

// Include the overlap of the next scan, the longest rule bucket and the manual replay range.
func replayStart(ctx context.Context, now time.Time, cfg options.Settings) (time.Time, error) {
	end := now.Truncate(AuditWindow)
	cursor, err := model.Query[AuditCursor]().
		WhereIn("stream", []string{auditStream, pendingAuditStream}).
		OrderBy("processed_until").First(db.Writer(ctx))
	start := cursor.ProcessedUntil.Add(-AuditWindow)
	if db.IsNotFound(err) {
		start = end.Add(-time.Duration(cfg.InitialHours) * time.Hour)
	} else if err != nil {
		return time.Time{}, err
	}
	manual := end.Add(-time.Duration(cfg.AnalysisHours) * time.Hour)
	return earliest(start, manual).UTC().Truncate(time.Hour), nil
}

func ProtectAuditLogs(ctx context.Context, limits *settings.PruningLogs) error {
	cfg, err := options.Current(ctx)
	if err != nil {
		return err
	}
	now := date.Now(ctx).UTC()
	start, err := replayStart(ctx, now, cfg)
	if err != nil {
		return err
	}
	limits.OperationBefore = earliest(limits.OperationBefore, start, now.Add(-cfg.ActiveWindow()))
	if limits.LoginBefore.IsZero() {
		return nil
	}
	rules, err := EnabledAuditRules(ctx)
	if err != nil {
		return err
	}
	days := 0
	for _, rule := range rules {
		if rule.Type == enums.AuditNewIP {
			days = max(days, rule.HistoryDays)
		}
	}
	limits.LoginBefore = earliest(limits.LoginBefore, start.AddDate(0, 0, -days), loginTrendStart(ctx, now).UTC())
	return nil
}

// Closed events stay intact while a delayed scan can still encounter their source logs.
func PruneClosedAudits(ctx context.Context, cfg options.Settings) error {
	if cfg.EventDays <= 0 && cfg.EvidenceDays <= 0 {
		return nil
	}
	now := date.Now(ctx).UTC()
	start, err := replayStart(ctx, now, cfg)
	if err != nil {
		return err
	}
	if cfg.EventDays >= options.MinEventRetentionDays {
		if err := pruneAuditBatches(ctx, now.AddDate(0, 0, -cfg.EventDays), start, true); err != nil {
			return err
		}
	}
	if cfg.EvidenceDays > 0 {
		return pruneAuditBatches(ctx, now.AddDate(0, 0, -cfg.EvidenceDays), start, false)
	}
	return nil
}

func pruneAuditBatches(ctx context.Context, cutoff, start time.Time, removeEvent bool) error {
	cutoff = earliest(cutoff, start)
	expired := model.Query[AuditEvent]().
		WhereIn("status", []enums.AuditStatus{enums.AuditResolved, enums.AuditIgnored}).
		WhereLt("updated_at", cutoff).WhereLt("last_at", cutoff)
	if !removeEvent {
		withDetails := model.Query[AuditEvidence]().WhereNotNull("payload").OrWhereNe("ip", nil).Select("event_id")
		expired = expired.WhereIn("id", withDetails)
	}
	const batchSize = 100
	var after int64
	for {
		ids, err := db.TransactionValue(ctx, func(tx context.Context) ([]int64, error) {
			ids, err := expired.WhereGt("id", after).OrderBy("id").Limit(batchSize).LockForUpdate().Pluck[int64](tx, "id")
			if err != nil || len(ids) == 0 {
				return nil, err
			}
			evidence := model.Query[AuditEvidence]().WhereIn("event_id", ids)
			if !removeEvent {
				// Retain the source/rule keys so replay cannot recreate already processed evidence.
				_, err = evidence.Update(tx, db.Values{"ip": nil, "payload": nil})
				return ids, err
			}
			if _, err = evidence.Delete(tx); err != nil {
				return nil, err
			}
			if _, err = model.Query[AuditAction]().WhereIn("event_id", ids).Delete(tx); err != nil {
				return nil, err
			}
			_, err = expired.WhereIn("id", ids).Delete(tx)
			return ids, err
		})
		if err != nil || len(ids) < batchSize {
			return err
		}
		after = ids[len(ids)-1]
	}
}
