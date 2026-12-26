// Package enums defines the values stored and exposed by the monitor plugin.
package enums

import "slices"

type AuditType string

const (
	AuditBruteForce   AuditType = "brute_force"
	AuditNewIP        AuditType = "new_ip"
	AuditAccessDenied AuditType = "access_denied"
	AuditOperation    AuditType = "operation"
)

func BuiltinAuditTypes() []AuditType {
	return []AuditType{AuditBruteForce, AuditNewIP, AuditAccessDenied}
}

func (t AuditType) IsBuiltin() bool {
	return slices.Contains(BuiltinAuditTypes(), t)
}

func AuditTypes() []AuditType {
	return append(BuiltinAuditTypes(), AuditOperation)
}
