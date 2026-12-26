package requests

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"plugins/monitor/internal/options"
)

type settingsForm options.Settings

func ValidateSettings(r *web.Request) (options.Settings, error) {
	f, err := r.Validate[settingsForm]()
	return options.Settings(f), err
}

func (f *settingsForm) Rules() validation.Rules {
	limits := options.Limits()
	number := func(value *int, bounds options.Bounds) rule.FieldRules {
		return rule.Field(value, rule.Required, rule.Between(bounds.Min, bounds.Max))
	}
	critical := func(value, warning *int, bounds options.Bounds, messageKey string) rule.FieldRules {
		return rule.Field(value, rule.Bail, rule.Required, rule.Between(bounds.Min, bounds.Max),
			rule.When(*warning > 0, rule.GT(warning).Message(messageKey)))
	}
	return validation.For(f,
		number(&f.ActiveMinutes, limits.ActiveMinutes),
		rule.Field(&f.SampleOnline, rule.Required),
		rule.Field(&f.SampleServer, rule.Required),
		rule.Field(&f.SampleCache, rule.Required),
		number(&f.DelayMinutes, limits.DelayMinutes),
		rule.Field(&f.PruneSamples, rule.Required),
		number(&f.RetentionDays, limits.RetentionDays),
		rule.Field(&f.PruneAt, rule.Required, rule.DateFormat("15:04")),
		number(&f.CPUWarning, limits.CPUWarning),
		critical(&f.CPUCritical, &f.CPUWarning, limits.CPUCritical, "monitor.settings.cpu_critical"),
		number(&f.MemoryWarning, limits.MemoryWarning),
		critical(&f.MemoryCritical, &f.MemoryWarning, limits.MemoryCritical, "monitor.settings.memory_critical"),
		number(&f.DiskWarning, limits.DiskWarning),
		critical(&f.DiskCritical, &f.DiskWarning, limits.DiskCritical, "monitor.settings.disk_critical"),
		number(&f.HitRateWarning, limits.HitRateWarning),
		number(&f.MinLookups, limits.MinLookups),
		number(&f.ProbeTimeoutMS, limits.ProbeTimeoutMS),
		rule.Field(&f.AutoAudit, rule.Required),
		number(&f.BacklogMinutes, limits.BacklogMinutes),
		number(&f.InitialHours, limits.InitialHours),
		number(&f.AnalysisHours, limits.AnalysisHours),
		rule.Field(&f.EventDays, rule.Bail, rule.Required, rule.Between(limits.EventDays.Min, limits.EventDays.Max),
			rule.When(f.EventDays > 0, rule.Min(limits.MinEventDays).Message("monitor.settings.event_days"))),
		rule.Field(&f.EvidenceDays, rule.Bail, rule.Required, rule.Between(limits.EvidenceDays.Min, limits.EvidenceDays.Max),
			rule.When(f.EventDays >= limits.MinEventDays, rule.LTE(&f.EventDays).Message("monitor.settings.evidence_days"))),
	)
}
