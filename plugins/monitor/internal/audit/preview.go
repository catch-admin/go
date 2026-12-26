package audit

import (
	"context"
	"time"

	"plugins/monitor/enums"
	"plugins/monitor/internal/ipmask"
	"plugins/monitor/models"
)

type PreviewResult struct {
	Scanned int             `json:"scanned" description:"扫描记录数"`
	Matched int             `json:"matched" description:"命中记录数"`
	Events  int             `json:"events" description:"预计事件数"`
	Admins  int             `json:"admins" description:"涉及的管理员数"`
	Samples []previewSample `json:"samples" description:"命中样本"`
}

type previewSample struct {
	At    time.Time `json:"at"`
	IP    string    `json:"ip"`
	Count int       `json:"count"`
}

func Preview(ctx context.Context, rule models.AuditRule, from, to time.Time) (PreviewResult, error) {
	out := PreviewResult{Samples: []previewSample{}}
	groups := make(map[string]int)
	admins := make(map[int64]bool)
	a := analysis{from: from, to: to, preview: true}
	a.emit = func(_ context.Context, c candidate) error {
		if c.adminID != nil {
			admins[*c.adminID] = true
		}
		index, ok := groups[c.group]
		if !ok {
			index = len(out.Samples)
			out.Events++
			if rule.Type != enums.AuditOperation || rule.Threshold > 1 {
				groups[c.group] = index
			}
			if index < 5 {
				out.Samples = append(out.Samples, previewSample{At: c.at, IP: ipmask.Audit(*c.ip)})
			}
		}
		if index < len(out.Samples) {
			out.Samples[index].Count++
		}
		return nil
	}
	err := a.evaluate(ctx, []models.AuditRule{rule})
	out.Scanned, out.Matched, out.Admins = a.scanned, a.matched, len(admins)
	return out, err
}
