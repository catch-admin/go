package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_10_000000_create_admin_table", Run: createAdminTable},
	{Name: "2026_12_11_000000_create_admin_roles", Run: createAdminRoles},
	{Name: "2026_12_11_000001_create_admin_permissions", Run: createPermissionNodes},
	{Name: "2026_12_11_000002_create_admin_has_roles", Run: createAdminHasRoles},
	{Name: "2026_12_11_000003_create_admin_role_has_permissions", Run: createRoleHasPermissions},
	{Name: "2026_12_12_000004_create_admin_departments", Run: createAdminDepartments},
	{Name: "2026_12_12_000005_create_admin_positions", Run: createAdminPositions},
	{Name: "2026_12_12_000006_create_admin_has_positions", Run: createAdminHasPositions},
	{Name: "2026_12_12_000007_create_admin_role_has_departments", Run: createAdminRoleHasDepartments},
	{Name: "2026_12_12_000008_create_admin_operation_logs", Run: createAdminOperationLogs},
	{Name: "2026_12_12_000009_create_admin_login_logs", Run: createAdminLoginLogs},
	{Name: "2026_12_15_140000_create_admin_settings", Run: createAdminSettings},
	{Name: "2026_12_15_180001_create_admin_sessions", Run: createAdminSessions},
}
