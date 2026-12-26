package audit

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/netip"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/model"

	adminenums "plugins/admin/enums"
	"plugins/admin/models"
	"plugins/monitor/enums"
	"plugins/monitor/internal/clock"
	"plugins/monitor/internal/ipmask"
	"plugins/monitor/internal/options"
	monitor "plugins/monitor/models"
	"plugins/monitor/monitorerr"
)

type analysis struct {
	from, to         time.Time
	preview          bool
	emit             func(context.Context, candidate) error
	scanned, matched int
}

type check struct {
	monitor.AuditRule
	start time.Time
	score int
}

func (r check) bucket(at time.Time) time.Time {
	return at.UTC().Truncate(time.Duration(r.WindowMinutes) * time.Minute)
}

func (a *analysis) evaluate(ctx context.Context, rules []monitor.AuditRule) error {
	var failures, newIP *check
	var operations []check
	for _, row := range rules {
		score, ok := row.Level.Score()
		if !ok {
			return monitorerr.InvalidStoredRule(row.RuleKey, monitorerr.InvalidAuditLevel)
		}
		r := check{AuditRule: row, start: a.from, score: score}
		// 预览入口已校验草稿。扫描还需校验库中的规则，并补齐跨批次的统计窗口。
		if !a.preview {
			if err := row.ValidateConditions(ctx); err != nil {
				return monitorerr.InvalidStoredRule(row.RuleKey, err)
			}
			r.start = r.bucket(a.from)
		}
		switch r.Type {
		case enums.AuditBruteForce:
			failures = &r
		case enums.AuditNewIP:
			newIP = &r
		case enums.AuditAccessDenied, enums.AuditOperation:
			operations = append(operations, r)
		}
	}
	if failures != nil || newIP != nil {
		if err := a.logins(ctx, failures, newIP); err != nil {
			return fmt.Errorf("analyze login logs: %w", err)
		}
	}
	if err := a.operations(ctx, operations); err != nil {
		return fmt.Errorf("analyze operation logs: %w", err)
	}
	return nil
}

func (a *analysis) logins(ctx context.Context, failures, newIP *check) error {
	start := a.from
	if failures != nil {
		start = failures.start
	}
	logs := models.LoginLogsInRange(start, a.to).
		WhereEqIf(newIP == nil, "status", adminenums.LoginFailed).
		WhereEqIf(failures == nil, "status", adminenums.LoginSucceeded)
	lastID, err := logs.Max[*int64](db.Writer(ctx), "id")
	if err != nil || lastID == nil {
		return err
	}
	logs = logs.WhereLe("id", *lastID)

	counts, err := failureCounts(ctx, logs, failures)
	if err != nil {
		return fmt.Errorf("count failed logins: %w", err)
	}
	previous, err := newIPHistory(ctx, logs, newIP, a.from, a.to)
	if err != nil {
		return fmt.Errorf("load previous login addresses: %w", err)
	}
	if !a.preview {
		logs = logs.With("admin")
	}
	location := clock.Location(ctx)
	for l, err := range logs.LazyByID(db.Writer(ctx), batchSize) {
		if err != nil {
			return err
		}
		a.scanned++
		ip := normalizedIP(l.IP)
		if ip == "" {
			continue
		}
		c := candidate{source: enums.SourceLogin, sourceID: l.ID, adminID: l.AdminID, ip: &ip, at: l.LoginAt}
		if l.Admin != nil {
			c.username = &l.Admin.Username
		}
		var r *check
		switch l.Status {
		case adminenums.LoginFailed:
			r = failures
			a.matched++
			c.group = failureGroup(ctx, l, ip, r)
			count := counts[c.group]
			if count < r.Threshold {
				continue
			}
			c.score = r.score
			if count/options.BruteForceCriticalMultiplier >= r.Threshold {
				c.score = enums.CriticalScore
			}
		case adminenums.LoginSucceeded:
			prev, found := previous[l.ID]
			if !found || l.AdminID == nil {
				continue
			}
			r = newIP
			a.matched++
			c.score = r.score
			c.group = fmt.Sprintf("%d:%s:%s", *l.AdminID, ip, l.LoginAt.In(location).Format(time.DateOnly))
			if !a.preview {
				c.payload = map[string]any{"previous_at": prev.LoginAt, "previous_ip": ipmask.Audit(prev.IP)}
			}
		default:
			continue
		}
		c.kind, c.title, c.rule = r.Type, r.Name, r.RuleKey
		if err := a.emit(ctx, c); err != nil {
			return err
		}
	}
	return nil
}

func normalizedIP(ip string) string {
	if parsed, err := netip.ParseAddr(ip); err == nil {
		return parsed.Unmap().String()
	}
	return ip
}
func accountKey(ctx context.Context, log models.LoginLog) string {
	if log.AdminID != nil {
		return strconv.FormatInt(*log.AdminID, 10)
	}
	name := log.Account
	if strings.Contains(name, "@") {
		name = strings.ToLower(name)
	}
	mac := hmac.New(sha256.New, []byte(config.From(ctx).App.Key))
	mac.Write([]byte(name))
	return hex.EncodeToString(mac.Sum(nil))
}

func failureGroup(ctx context.Context, l models.LoginLog, ip string, r *check) string {
	start := r.bucket(l.LoginAt)
	return fmt.Sprintf("%s:%s:%d", ip, accountKey(ctx, l), start.UnixMicro())
}

func failureCounts(ctx context.Context, logs *model.Builder[models.LoginLog], r *check) (map[string]int, error) {
	if r == nil {
		return nil, nil
	}
	counts := make(map[string]int)
	q := logs.WhereEq("status", adminenums.LoginFailed).
		Select("admin_id", "account", "ip", "login_at")

	for l, err := range q.Cursor[models.LoginLog](db.Writer(ctx)) {
		if err != nil {
			return nil, err
		}
		ip := normalizedIP(l.IP)
		if ip == "" {
			continue
		}
		if l.AdminID == nil && config.From(ctx).App.Key == "" {
			return nil, monitorerr.AuditKeyRequired
		}
		counts[failureGroup(ctx, l, ip, r)]++
	}
	return counts, nil
}

func newIPHistory(ctx context.Context, logs *model.Builder[models.LoginLog], r *check, from, to time.Time) (map[int64]models.LoginLog, error) {
	if r == nil {
		return nil, nil
	}
	lookback := time.Duration(r.HistoryDays) * 24 * time.Hour

	admins := logs.WhereGe("login_at", from).WhereEq("status", adminenums.LoginSucceeded).
		WhereNotNull("admin_id").Select("admin_id")

	q := models.LoginLogsInRange(from.Add(-lookback), to).
		WhereIn("admin_id", admins).
		WhereEq("status", adminenums.LoginSucceeded).
		OrderBy("admin_id").
		OrderBy("login_at").
		OrderBy("id").
		Select("id", "admin_id", "ip", "login_at")

	previous := make(map[int64]models.LoginLog)
	lastSeen := make(map[string]time.Time)
	var prev models.LoginLog

	for l, err := range q.Cursor[models.LoginLog](db.Writer(ctx)) {
		if err != nil {
			return nil, err
		}
		ip := normalizedIP(l.IP)

		if prev.AdminID == nil || *prev.AdminID != *l.AdminID {
			clear(lastSeen)
		} else if !l.LoginAt.Before(from) && ip != "" {
			cutoff := l.LoginAt.Add(-lookback)
			if !prev.LoginAt.Before(cutoff) && lastSeen[ip].Before(cutoff) {
				previous[l.ID] = prev
			}
		}
		lastSeen[ip] = l.LoginAt
		prev = l
	}
	return previous, nil
}
