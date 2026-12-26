package audit

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"slices"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"plugins/monitor/enums"
	monitormodels "plugins/monitor/models"
)

const batchSize = 500

type candidate struct {
	by                                 enums.AuditGroup
	kind                               enums.AuditType
	source                             enums.AuditSource
	sourceID                           int64
	rule, title, group                 string
	score                              int
	adminID                            *int64
	username, ip, module, method, path *string
	at                                 time.Time
	payload                            map[string]any
}

func key(s string) string { sum := sha256.Sum256([]byte(s)); return hex.EncodeToString(sum[:]) }

// 重叠扫描和补算中，大部分证据可能已经存在。每批只查询一次。
type evidenceBatch []candidate

func (b *evidenceBatch) add(ctx context.Context, c candidate) error {
	if len(*b) == batchSize || len(*b) != 0 && (*b)[0].source != c.source {
		if err := b.flush(ctx); err != nil {
			return err
		}
	}
	*b = append(*b, c)
	return nil
}

func (b *evidenceBatch) flush(ctx context.Context) error {
	batch := *b
	if len(batch) == 0 {
		return nil
	}
	ids := make([]int64, len(batch))
	for i, c := range batch {
		ids[i] = c.sourceID
	}
	type evidenceKey struct {
		SourceID int64
		Rule     string
	}
	known, err := model.Query[monitormodels.AuditEvidence]().WhereEq("source", batch[0].source).
		WhereIn("source_id", slices.Compact(ids)).Select("source_id", "rule").Get[evidenceKey](db.Writer(ctx))
	if err != nil {
		return fmt.Errorf("load existing %s evidence: %w", batch[0].source, err)
	}
	seen := make(map[evidenceKey]bool, len(known))
	for _, k := range known {
		seen[k] = true
	}
	for _, c := range batch {
		if seen[evidenceKey{c.sourceID, c.rule}] {
			continue
		}
		if err := record(ctx, c); err != nil {
			return fmt.Errorf("record %s log %d for rule %q: %w", c.source, c.sourceID, c.rule, err)
		}
	}
	*b = batch[:0]
	return nil
}

func record(ctx context.Context, c candidate) error {
	group := key(c.rule + ":" + c.group)
	var err error
	for attempt := range 3 {
		err = db.Transaction(ctx, func(tx context.Context) error {
			if attempt > 0 {
				exists, err := model.Query[monitormodels.AuditEvidence]().WhereEq("source", c.source).
					WhereEq("source_id", c.sourceID).WhereEq("rule", c.rule).Exists(db.Writer(tx))
				if err != nil || exists {
					return err
				}
			}
			e, err := model.Query[monitormodels.AuditEvent]().WhereEq("open_key", group).LockForUpdate().First(tx)
			newEvent := db.IsNotFound(err)
			if newEvent {
				e = monitormodels.AuditEvent{
					EventNo: "SE" + str.UUID(), Type: c.kind, Title: c.title,
					Level: enums.AuditLevelFromScore(c.score), Score: c.score, Status: enums.AuditPending,
					AdminID: c.adminID, Username: c.username, IP: c.ip,
					Module: c.module, Method: c.method, Path: c.path,
					OpenKey: &group, GroupKey: group,
					FirstAt: c.at, LastAt: c.at, TriggerCount: 1, Version: 1,
				}
				// 按单个维度聚合时，另一维度可能包含多个不同值。
				switch c.by {
				case enums.GroupAdmin:
					e.IP = nil
				case enums.GroupIP:
					e.AdminID, e.Username = nil, nil
				}
				if err = model.Create(tx, &e); err != nil {
					return fmt.Errorf("create audit event: %w", err)
				}
			} else if err != nil {
				return fmt.Errorf("lock open audit event: %w", err)
			}
			ev := monitormodels.AuditEvidence{EventID: e.ID, Source: c.source, SourceID: c.sourceID, Rule: c.rule, Score: c.score, IP: c.ip, OccurredAt: c.at}
			if c.payload != nil {
				ev.Payload = new(db.NewJSON(c.payload))
			}
			if err = model.Create(tx, &ev); err != nil {
				return fmt.Errorf("save evidence for event %d: %w", e.ID, err)
			}
			if newEvent {
				return nil
			}
			values := db.Values{"trigger_count": e.TriggerCount + 1, "version": e.Version + 1}
			if c.at.Before(e.FirstAt) {
				values["first_at"] = c.at
			}
			if c.at.After(e.LastAt) {
				values["last_at"] = c.at
			}
			if c.score > e.Score {
				values["score"] = c.score
				values["level"] = enums.AuditLevelFromScore(c.score)
				if e.Status.ShouldReopenOnEscalation(e.Score, c.score) {
					values["status"] = enums.AuditPending
					a := monitormodels.AuditAction{
						EventID:      e.ID,
						FromStatus:   e.Status,
						ToStatus:     enums.AuditPending,
						Action:       enums.AuditReopen,
						OperatorName: "system",
					}
					if err = model.Create(tx, &a); err != nil {
						return fmt.Errorf("record escalation for event %d: %w", e.ID, err)
					}
				}
			}
			if err := model.Update(tx, &e, values); err != nil {
				return fmt.Errorf("update audit event %d: %w", e.ID, err)
			}
			return nil
		})
		if !db.IsUniqueViolation(err) {
			return err
		}
	}
	return fmt.Errorf("audit conflict: %w", err)
}
