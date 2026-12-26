package enums

import "slices"

type AuditStatus string

const (
	AuditPending      AuditStatus = "pending"
	AuditAcknowledged AuditStatus = "acknowledged"
	AuditResolved     AuditStatus = "resolved"
	AuditIgnored      AuditStatus = "ignored"
)

func OpenAuditStatuses() []AuditStatus {
	return []AuditStatus{AuditPending, AuditAcknowledged}
}

func AuditStatuses() []AuditStatus {
	return append(OpenAuditStatuses(), AuditResolved, AuditIgnored)
}

func (s AuditStatus) IsOpen() bool {
	return slices.Contains(OpenAuditStatuses(), s)
}

// Transition applies only to actions requested by an operator.
func (s AuditStatus) Transition(action AuditAction) (AuditStatus, bool) {
	switch {
	case action == AuditAcknowledge && s == AuditPending:
		return AuditAcknowledged, true
	case action == AuditResolve && s.IsOpen():
		return AuditResolved, true
	case action == AuditIgnore && s.IsOpen():
		return AuditIgnored, true
	case action == AuditReopen && (s == AuditResolved || s == AuditIgnored):
		return AuditPending, true
	default:
		return s, false
	}
}

func (s AuditStatus) AllowedActions() []AuditAction {
	actions := make([]AuditAction, 0, 3)
	for _, action := range AuditActions() {
		if _, ok := s.Transition(action); ok {
			actions = append(actions, action)
		}
	}
	return actions
}

func (s AuditStatus) ShouldReopenOnEscalation(previousScore, nextScore int) bool {
	return s == AuditAcknowledged && previousScore < MinCriticalScore && nextScore >= MinCriticalScore
}

type AuditScope string

const (
	AuditScopeAll  AuditScope = "all"
	AuditScopeOpen AuditScope = "open"
)
