package enums

type AuditLevel string

const (
	AuditLow      AuditLevel = "low"
	AuditMedium   AuditLevel = "medium"
	AuditHigh     AuditLevel = "high"
	AuditCritical AuditLevel = "critical"
)

const (
	MinMediumScore   = 40
	MinHighScore     = 70
	MinCriticalScore = 90
	CriticalScore    = 95
)

func AuditLevels() []AuditLevel {
	return []AuditLevel{AuditLow, AuditMedium, AuditHigh, AuditCritical}
}

func (l AuditLevel) Valid() bool {
	_, ok := l.Score()
	return ok
}

func (l AuditLevel) Score() (int, bool) {
	switch l {
	case AuditLow:
		return 25, true
	case AuditMedium:
		return 55, true
	case AuditHigh:
		return 80, true
	case AuditCritical:
		return CriticalScore, true
	default:
		return 0, false
	}
}

func AuditLevelFromScore(score int) AuditLevel {
	switch {
	case score >= MinCriticalScore:
		return AuditCritical
	case score >= MinHighScore:
		return AuditHigh
	case score >= MinMediumScore:
		return AuditMedium
	default:
		return AuditLow
	}
}
