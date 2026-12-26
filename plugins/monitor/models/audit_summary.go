package models

import (
	"context"
	"fmt"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"plugins/monitor/enums"
	"plugins/monitor/internal/clock"
	"plugins/monitor/internal/options"
	"plugins/monitor/monitorerr"
)

type AuditOverview struct {
	Open         int               `json:"open"`
	CriticalOpen int               `json:"critical_open"`
	HighestLevel *enums.AuditLevel `json:"highest_level"`
	Scan         AuditScan         `json:"scan"`
}

type AuditSummary struct {
	AuditOverview
	AsOf         time.Time                `json:"as_of"`
	Distribution map[enums.AuditLevel]int `json:"distribution"`
	NewToday     int                      `json:"new_today"`
	HandledToday int                      `json:"handled_today"`
	TopIPs       []AuditIPStat            `json:"top_ips"`
	Recent       []AuditEvent             `json:"recent"`
}

type AuditScan struct {
	InitialHours   int              `json:"initial_hours"`
	AnalysisHours  int              `json:"analysis_hours"`
	Status         enums.ScanStatus `json:"status"`
	ProcessedUntil *time.Time       `json:"processed_until"`
	UpdatedAt      *time.Time       `json:"updated_at"`
	LagSeconds     *int64           `json:"lag_seconds"`
	Backlog        bool             `json:"backlog"`
}

func GetAuditSummary(ctx context.Context, now time.Time) (*AuditSummary, error) {
	overview, distribution, err := AuditRisk(ctx, now)
	if err != nil {
		return nil, err
	}
	today := clock.StartOfDay(ctx, now)
	start, end := today.UTC(), today.AddDate(0, 0, 1).UTC()
	newToday, err := model.Query[AuditEvent]().
		WhereGe("first_at", start).WhereLt("first_at", end).
		Count(db.Writer(ctx))
	if err != nil {
		return nil, err
	}
	handled, err := auditHandledCount(ctx, start, end)
	if err != nil {
		return nil, err
	}
	recent, err := model.Query[AuditEvent]().
		WhereIn("level", []enums.AuditLevel{enums.AuditHigh, enums.AuditCritical}).
		OrderByDesc("last_at").
		OrderByDesc("id").
		Limit(8).
		Get(db.Writer(ctx))
	if err != nil {
		return nil, err
	}
	ips, err := topAuditIPs(ctx, now.Add(-24*time.Hour))
	if err != nil {
		return nil, err
	}
	return &AuditSummary{
		AuditOverview: *overview,
		AsOf:          now,
		Distribution:  distribution,
		NewToday:      newToday,
		HandledToday:  handled,
		Recent:        recent,
		TopIPs:        ips,
	}, nil
}

func AuditRisk(ctx context.Context, now time.Time) (*AuditOverview, map[enums.AuditLevel]int, error) {
	type levelCount struct {
		Level    enums.AuditLevel
		Total    int
		MaxScore int
	}
	rows, err := model.Query[AuditEvent]().
		WhereIn("status", enums.OpenAuditStatuses()).
		Select("level").
		Select("count(*) as total", "max(score) as max_score").
		GroupBy("level").
		OrderByDesc("max_score").
		Get[levelCount](db.Writer(ctx))
	if err != nil {
		return nil, nil, err
	}

	overview := &AuditOverview{}
	counts := make(map[enums.AuditLevel]int)
	for _, level := range enums.AuditLevels() {
		counts[level] = 0
	}
	for _, row := range rows {
		if !row.Level.Valid() {
			return nil, nil, monitorerr.InvalidAuditLevel
		}
		counts[row.Level] = row.Total
		overview.Open += row.Total
	}
	if len(rows) > 0 {
		overview.HighestLevel = &rows[0].Level
	}
	overview.CriticalOpen = counts[enums.AuditCritical]
	overview.Scan = auditScan(ctx, now)
	return overview, counts, nil
}

func auditScan(ctx context.Context, now time.Time) AuditScan {
	cfg, err := options.Current(ctx)
	if err != nil {
		laravel.Report(ctx, err)
		return AuditScan{Status: enums.ScanUnavailable}
	}
	scan := AuditScan{InitialHours: cfg.InitialHours, AnalysisHours: cfg.AnalysisHours, Status: enums.ScanPending}
	if !cfg.AutoAudit {
		scan.Status = enums.ScanPaused
	}
	cursor, err := CurrentAuditCursor(ctx)
	if db.IsNotFound(err) {
		return scan
	}
	if err != nil {
		laravel.Report(ctx, fmt.Errorf("load audit scan progress: %w", err))
		scan.Status = enums.ScanUnavailable
		return scan
	}
	lag := max(int64(now.Sub(cursor.ProcessedUntil).Seconds()), 0)
	if cfg.AutoAudit {
		scan.Status = enums.ScanOK
		scan.Backlog = lag > int64(cfg.BacklogMinutes)*60
	}
	scan.ProcessedUntil = &cursor.ProcessedUntil
	scan.UpdatedAt = &cursor.UpdatedAt
	scan.LagSeconds = &lag
	return scan
}

func auditHandledCount(ctx context.Context, start, end time.Time) (int, error) {
	return model.Query[AuditAction]().
		WhereGe("created_at", start).
		WhereLt("created_at", end).
		WhereIn("action", []enums.AuditAction{
			enums.AuditAcknowledge, enums.AuditResolve, enums.AuditIgnore,
		}).
		CountDistinct(db.Writer(ctx), "event_id")
}

type AuditIPStat struct {
	IP       string    `json:"ip"`
	MaxScore int       `json:"max_score"`
	Events   int       `json:"events"`
	LastAt   time.Time `json:"last_at"`
}

func topAuditIPs(ctx context.Context, since time.Time) ([]AuditIPStat, error) {
	return model.Query[AuditEvidence]().
		WhereGe("occurred_at", since).
		WhereGe("score", enums.MinHighScore).
		WhereNotNull("ip").
		Select("ip").
		Select("count(distinct event_id) as events", "max(score) as max_score", "max(occurred_at) as last_at").
		GroupBy("ip").
		OrderByDesc("events").
		OrderByDesc("max_score").
		OrderByDesc("last_at").
		OrderBy("ip").
		Limit(5).
		Get[AuditIPStat](db.Writer(ctx))
}
