package enums

type AuditResult string

const (
	ResultAll     AuditResult = "all"
	ResultSuccess AuditResult = "success"
	ResultFailure AuditResult = "failure"
	ResultDenied  AuditResult = "denied"
)

func AuditResults() []AuditResult {
	return []AuditResult{ResultAll, ResultSuccess, ResultFailure, ResultDenied}
}

type AuditGroup string

const (
	GroupAdmin   AuditGroup = "admin"
	GroupIP      AuditGroup = "ip"
	GroupAdminIP AuditGroup = "admin_ip"
)

func AuditGroups() []AuditGroup {
	return []AuditGroup{GroupAdmin, GroupIP, GroupAdminIP}
}

type RuleSource string

const (
	RuleBuiltin RuleSource = "builtin"
	RuleCustom  RuleSource = "custom"
)
