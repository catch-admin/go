package enums

type ServerHealthStatus string

const (
	ServerHealthy  ServerHealthStatus = "healthy"
	ServerWarning  ServerHealthStatus = "warning"
	ServerCritical ServerHealthStatus = "critical"
	ServerUnknown  ServerHealthStatus = "unknown"
)

type AlertSeverity string

const (
	AlertWarning  AlertSeverity = AlertSeverity(ServerWarning)
	AlertCritical AlertSeverity = AlertSeverity(ServerCritical)
)

type ProbeIssue string

const (
	ProbeUnsupported  ProbeIssue = "unsupported"
	ProbeUnavailable  ProbeIssue = "unavailable"
	ProbeTimeout      ProbeIssue = "timeout"
	ProbeLimitReached ProbeIssue = "limit_reached"
)
