package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_13_000100_create_monitor_audit_events", Run: createMonitorAuditEvents},
	{Name: "2026_12_13_000101_create_monitor_audit_evidence", Run: createMonitorAuditEvidence},
	{Name: "2026_12_13_000102_create_monitor_audit_actions", Run: createMonitorAuditActions},
	{Name: "2026_12_13_000103_create_monitor_audit_cursors", Run: createMonitorAuditCursors},
	{Name: "2026_12_13_000104_create_monitor_server_samples", Run: createMonitorServerSamples},
	{Name: "2026_12_13_000105_create_monitor_cache_samples", Run: createMonitorCacheSamples},
	{Name: "2026_12_13_000106_create_monitor_online_samples", Run: createMonitorOnlineSamples},
	{Name: "2026_12_14_142315_create_monitor_audit_rules", Run: createMonitorAuditRules},
}
