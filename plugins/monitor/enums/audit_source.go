package enums

type AuditSource string

const (
	SourceLogin     AuditSource = "login"
	SourceOperation AuditSource = "operation"
)

type ScanStatus string

const (
	ScanPaused      ScanStatus = "paused"
	ScanPending     ScanStatus = "pending"
	ScanOK          ScanStatus = "ok"
	ScanUnavailable ScanStatus = "unavailable"
)
