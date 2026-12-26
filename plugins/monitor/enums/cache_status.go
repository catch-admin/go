package enums

type CacheStatus string

const (
	CacheConnected    CacheStatus = "connected"
	CachePartial      CacheStatus = "partial"
	CacheLocal        CacheStatus = "local"
	CacheDisabled     CacheStatus = "disabled"
	CacheUnsupported  CacheStatus = "unsupported"
	CacheUnconfigured CacheStatus = "unconfigured"
	CacheUnavailable  CacheStatus = "unavailable"
)

type CacheIssue string

const (
	CacheConfigMissing    CacheIssue = "config_missing"
	CacheConnectionFailed CacheIssue = "connection_failed"
	CacheTimeout          CacheIssue = "timeout"
	CacheMetricsDenied    CacheIssue = "metrics_denied"
	CacheInvalidMetric    CacheIssue = "invalid_metric"
	CacheClusterScope     CacheIssue = "cluster_scope"
)

type CacheKeyScope string

const (
	CacheKeyPrefix CacheKeyScope = "prefix"
	CacheKeyTable  CacheKeyScope = "table"
	CacheKeyDB     CacheKeyScope = "db"
)
