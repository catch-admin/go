package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createMonitorAuditRules(ctx context.Context) error {
	if err := schema.Create(ctx, "monitor_audit_rules", func(t *schema.Blueprint) {
		t.ID()
		t.String("rule_key").Length(40).Unique()
		t.String("name").Length(80)
		t.String("type").Length(40)
		t.String("plugin_id").Length(64)
		t.String("action").Length(191)
		t.String("result").Length(16)
		t.String("group_by").Length(16)
		t.Integer("window_minutes")
		t.Integer("history_days")
		t.Integer("threshold")
		t.String("level").Length(12)
		t.Boolean("enabled")
	}); err != nil {
		return err
	}

	builtin := func(key, name, level string, minutes, days, threshold int) db.Values {
		return db.Values{
			"rule_key": key, "name": name, "type": key, "plugin_id": "", "action": "",
			"result": "", "group_by": "", "window_minutes": minutes, "history_days": days,
			"threshold": threshold, "level": level, "enabled": true,
		}
	}
	return db.Table("monitor_audit_rules").Insert(ctx,
		builtin("brute_force", "频繁登录失败", "high", 5, 0, 5),
		builtin("new_ip", "新 IP 登录", "medium", 0, 30, 1),
		builtin("access_denied", "频繁访问被拒绝", "medium", 5, 0, 5),
	)
}
