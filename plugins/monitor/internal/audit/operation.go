package audit

import (
	"context"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strconv"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"plugins/admin/models"
	"plugins/monitor/enums"
)

// A rule can cover every action of a plugin or a single named action.
type operationIndex struct {
	plugins map[string][]check
	actions map[string][]check
	denied  []check
}

func operationResult(l models.OperationLog) enums.AuditResult {
	switch {
	case l.HTTPCode == http.StatusForbidden:
		return enums.ResultDenied
	case l.HTTPCode >= http.StatusOK && l.HTTPCode < http.StatusMultipleChoices && l.Code != nil && *l.Code == 200:
		return enums.ResultSuccess
	case l.HTTPCode >= http.StatusBadRequest || (l.Code != nil && *l.Code != 200):
		return enums.ResultFailure
	}
	return ""
}

func (idx operationIndex) matches(l models.OperationLog) func(func(check, string) bool) {
	return func(yield func(check, string) bool) {
		result := operationResult(l)
		for _, list := range [][]check{idx.denied, idx.plugins[l.PluginID], idx.actions[l.Action]} {
			for _, r := range list {
				if l.CreatedAt.Before(r.start) || (r.PluginID != "" && r.PluginID != l.PluginID) {
					continue
				}
				if r.Result != enums.ResultAll && r.Result != result {
					continue
				}
				var group string
				if r.WindowMinutes == 0 {
					group = strconv.FormatInt(l.ID, 10)
				} else {
					if l.IP == "" && r.GroupBy != enums.GroupAdmin {
						continue
					}
					actor := strconv.FormatInt(l.AdminID, 10)
					switch r.GroupBy {
					case enums.GroupIP:
						actor = l.IP
					case enums.GroupAdminIP:
						actor += ":" + l.IP
					}
					group = fmt.Sprintf("%d:%s:%d", r.ID, actor, r.bucket(l.CreatedAt).Unix())
				}
				if !yield(r, group) {
					return
				}
			}
		}
	}
}

func (a *analysis) operations(ctx context.Context, rules []check) error {
	if len(rules) == 0 {
		return nil
	}
	idx := operationIndex{plugins: make(map[string][]check), actions: make(map[string][]check)}
	start := a.from
	countNeeded := false
	for _, r := range rules {
		if r.start.Before(start) {
			start = r.start
		}
		countNeeded = countNeeded || r.Threshold > 1
		if r.Type == enums.AuditAccessDenied {
			r.Result, r.GroupBy = enums.ResultDenied, enums.GroupAdminIP
			idx.denied = append(idx.denied, r)
			continue
		}
		if r.Action == "" {
			idx.plugins[r.PluginID] = append(idx.plugins[r.PluginID], r)
		} else {
			idx.actions[r.Action] = append(idx.actions[r.Action], r)
		}
	}

	q := models.OperationLogsInRange(start, a.to)
	q = q.WhereGroup(func(b *model.Builder[models.OperationLog]) *model.Builder[models.OperationLog] {
		if len(idx.actions) > 0 {
			b = b.WhereIn("action", slices.Collect(maps.Keys(idx.actions)))
		}
		for id := range idx.plugins {
			b = b.OrWhereEq("plugin_id", id)
		}
		if len(idx.denied) > 0 {
			b = b.OrWhereEq("http_code", http.StatusForbidden)
		}
		return b
	})

	counts := make(map[string]int)
	if countNeeded {
		last, err := q.Max[*int64](db.Writer(ctx), "id")
		if err != nil || last == nil {
			return err
		}
		q = q.WhereLe("id", *last)
		rows := q.Select("id", "admin_id", "plugin_id", "action", "ip", "http_code", "code", "created_at")
		for l, err := range rows.Cursor[models.OperationLog](db.Writer(ctx)) {
			if err != nil {
				return fmt.Errorf("count matching operations: %w", err)
			}
			l.IP = normalizedIP(l.IP)
			for r, group := range idx.matches(l) {
				if r.Threshold > 1 {
					counts[group]++
				}
			}
		}
	}
	rows := q.Select("id", "admin_id", "username", "plugin_id", "action", "path", "method", "ip", "http_code", "code", "created_at")
	for l, err := range rows.LazyByID[models.OperationLog](db.Writer(ctx), batchSize, "id") {
		if err != nil {
			return err
		}
		a.scanned++
		l.IP = normalizedIP(l.IP)
		for r, group := range idx.matches(l) {
			a.matched++
			if r.Threshold > 1 && counts[group] < r.Threshold {
				continue
			}
			c := candidate{
				rule: r.RuleKey, kind: r.Type, title: r.Name, group: group, by: r.GroupBy, score: r.score,
				source: enums.SourceOperation, sourceID: l.ID, at: l.CreatedAt,
				adminID: &l.AdminID, username: &l.Username, ip: &l.IP,
			}
			if !a.preview {
				c.payload = map[string]any{"action": l.Action, "meaning": r.Name}
			}
			if r.Type == enums.AuditOperation {
				c.module = &l.PluginID
				if r.WindowMinutes > 0 {
					c.group = fmt.Sprintf("%s:%q:%q:%s:%s:%d", group, r.PluginID, r.Action, r.Result, r.GroupBy, r.WindowMinutes)
				}
			}
			if r.WindowMinutes == 0 {
				c.method, c.path = &l.Method, &l.Path
			}
			if err := a.emit(ctx, c); err != nil {
				return err
			}
		}
	}
	return nil
}
