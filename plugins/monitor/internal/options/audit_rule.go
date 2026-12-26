package options

import (
	"math"

	"plugins/monitor/enums"
)

const (
	MaxRuleNameLength            = 80
	BruteForceCriticalMultiplier = 2
	MaxHistoryDays               = 365
	defaultPreviewHours          = 24
	defaultWindowMinutes         = 5
	defaultThreshold             = 5
)

func RuleWindows() []int  { return []int{defaultWindowMinutes, 10, 15, 30, 60} }
func PreviewHours() []int { return []int{1, defaultPreviewHours, 168} }

type RulePolicy struct {
	WindowMinutes       []int                            `json:"window_minutes"`
	PreviewHours        []int                            `json:"preview_hours"`
	DefaultPreviewHours int                              `json:"default_preview_hours"`
	MaxHistoryDays      int                              `json:"max_history_days"`
	MaxNameLength       int                              `json:"max_name_length"`
	MaxThreshold        int                              `json:"max_threshold"`
	Defaults            map[enums.AuditType]RuleDefaults `json:"defaults"`
	Aggregate           AggregateDefaults                `json:"aggregate"`
}

type RuleDefaults struct {
	Level         enums.AuditLevel `json:"level"`
	WindowMinutes int              `json:"window_minutes"`
	Threshold     int              `json:"threshold"`
	HistoryDays   int              `json:"history_days"`
}

type AggregateDefaults struct {
	Threshold     int              `json:"threshold"`
	WindowMinutes int              `json:"window_minutes"`
	GroupBy       enums.AuditGroup `json:"group_by"`
}

// RuleMetadata contains only form constraints and defaults. Logged actions require separate permission.
func RuleMetadata() RulePolicy {
	return RulePolicy{
		WindowMinutes:       RuleWindows(),
		PreviewHours:        PreviewHours(),
		DefaultPreviewHours: defaultPreviewHours,
		MaxHistoryDays:      MaxHistoryDays,
		MaxNameLength:       MaxRuleNameLength,
		MaxThreshold:        math.MaxInt32,
		Defaults: map[enums.AuditType]RuleDefaults{
			enums.AuditBruteForce:   {Level: enums.AuditHigh, WindowMinutes: defaultWindowMinutes, Threshold: defaultThreshold},
			enums.AuditNewIP:        {Level: enums.AuditMedium, HistoryDays: 30, Threshold: 1},
			enums.AuditAccessDenied: {Level: enums.AuditMedium, WindowMinutes: defaultWindowMinutes, Threshold: defaultThreshold},
		},
		Aggregate: AggregateDefaults{Threshold: defaultThreshold, WindowMinutes: defaultWindowMinutes, GroupBy: enums.GroupAdminIP},
	}
}
