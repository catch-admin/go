package monitor_test

import (
	"slices"
	"testing"

	"plugins/monitor/enums"
)

func TestAuditLevelScores(t *testing.T) {
	for level, want := range map[enums.AuditLevel]int{"low": 25, "medium": 55, "high": 80, "critical": 95} {
		score, ok := level.Score()
		if !ok || score != want || enums.AuditLevelFromScore(score) != level {
			t.Errorf("level %q: score = %d, valid = %t, want %d", level, score, ok, want)
		}
	}
	if _, ok := enums.AuditLevel("invalid").Score(); ok {
		t.Error("unknown level received a score")
	}
	for score, want := range map[int]enums.AuditLevel{
		39: "low", 40: "medium", 69: "medium", 70: "high", 89: "high", 90: "critical",
	} {
		if got := enums.AuditLevelFromScore(score); got != want {
			t.Errorf("score %d: level = %q, want %q", score, got, want)
		}
	}
}

func TestAuditTransitions(t *testing.T) {
	for _, tc := range []struct {
		status  enums.AuditStatus
		actions []enums.AuditAction
		targets []enums.AuditStatus
	}{
		{"pending", []enums.AuditAction{"acknowledge", "resolve", "ignore"}, []enums.AuditStatus{"acknowledged", "resolved", "ignored"}},
		{"acknowledged", []enums.AuditAction{"resolve", "ignore"}, []enums.AuditStatus{"resolved", "ignored"}},
		{"resolved", []enums.AuditAction{"reopen"}, []enums.AuditStatus{"pending"}},
		{"ignored", []enums.AuditAction{"reopen"}, []enums.AuditStatus{"pending"}},
		{"unknown", nil, nil},
	} {
		if got := tc.status.AllowedActions(); !slices.Equal(got, tc.actions) {
			t.Errorf("%s: actions = %v, want %v", tc.status, got, tc.actions)
		}
		for _, action := range append(enums.AuditActions(), "unknown") {
			next, ok := tc.status.Transition(action)
			i := slices.Index(tc.actions, action)
			if i < 0 {
				if ok || next != tc.status {
					t.Errorf("%s accepted %s, resulting status %s", tc.status, action, next)
				}
			} else if !ok || next != tc.targets[i] {
				t.Errorf("%s + %s = %s, want %s", tc.status, action, next, tc.targets[i])
			}
		}
	}
}

func TestOnlyAcknowledgedEventsReopenOnCriticalEscalation(t *testing.T) {
	for _, status := range enums.AuditStatuses() {
		if status.ShouldReopenOnEscalation(89, 90) != (status == enums.AuditAcknowledged) {
			t.Errorf("unexpected critical escalation for %s", status)
		}
		if status.ShouldReopenOnEscalation(80, 89) || status.ShouldReopenOnEscalation(90, 95) {
			t.Errorf("%s reopened without crossing the critical threshold", status)
		}
	}
}
