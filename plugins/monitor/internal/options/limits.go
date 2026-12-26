package options

const (
	MaxKeywordLength      = 100
	MaxRemarkLength       = 500
	MaxReplayDays         = 7
	MaxAnalysisHours      = MaxReplayDays * 24
	MinEventRetentionDays = MaxReplayDays + 1
	MaxRetentionDays      = 3650
)

type Bounds struct {
	Min int `json:"min"`
	Max int `json:"max"`
}

// SettingLimits is read-only form metadata, separate from persisted settings.
type SettingLimits struct {
	ActiveMinutes  Bounds `json:"active_minutes"`
	DelayMinutes   Bounds `json:"delay_minutes"`
	RetentionDays  Bounds `json:"retention_days"`
	CPUWarning     Bounds `json:"cpu_warning"`
	CPUCritical    Bounds `json:"cpu_critical"`
	MemoryWarning  Bounds `json:"memory_warning"`
	MemoryCritical Bounds `json:"memory_critical"`
	DiskWarning    Bounds `json:"disk_warning"`
	DiskCritical   Bounds `json:"disk_critical"`
	HitRateWarning Bounds `json:"hit_rate_warning"`
	MinLookups     Bounds `json:"min_lookups"`
	ProbeTimeoutMS Bounds `json:"probe_timeout_ms"`
	BacklogMinutes Bounds `json:"backlog_minutes"`
	InitialHours   Bounds `json:"initial_hours"`
	AnalysisHours  Bounds `json:"analysis_hours"`
	EventDays      Bounds `json:"event_days"`
	EvidenceDays   Bounds `json:"evidence_days"`
	MinEventDays   int    `json:"min_event_days"`
}

func Limits() SettingLimits {
	warning, critical := Bounds{1, 99}, Bounds{2, 100}
	analysis := Bounds{1, MaxAnalysisHours}
	retention := Bounds{0, MaxRetentionDays}
	return SettingLimits{
		ActiveMinutes:  Bounds{1, 1440},
		DelayMinutes:   Bounds{1, 60},
		RetentionDays:  Bounds{1, MaxRetentionDays},
		CPUWarning:     warning,
		CPUCritical:    critical,
		MemoryWarning:  warning,
		MemoryCritical: critical,
		DiskWarning:    warning,
		DiskCritical:   critical,
		HitRateWarning: Bounds{1, 100},
		MinLookups:     Bounds{1, 100_000_000},
		ProbeTimeoutMS: Bounds{100, 5000},
		BacklogMinutes: Bounds{5, 1440},
		InitialHours:   analysis,
		AnalysisHours:  analysis,
		EventDays:      retention,
		EvidenceDays:   retention,
		MinEventDays:   MinEventRetentionDays,
	}
}
