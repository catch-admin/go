package enums

type AuditAction string

const (
	AuditAcknowledge AuditAction = "acknowledge"
	AuditResolve     AuditAction = "resolve"
	AuditIgnore      AuditAction = "ignore"
	AuditReopen      AuditAction = "reopen"
)

func AuditActions() []AuditAction {
	return []AuditAction{AuditAcknowledge, AuditResolve, AuditIgnore, AuditReopen}
}

func (a AuditAction) RequiresRemark() bool {
	return a != AuditAcknowledge
}
