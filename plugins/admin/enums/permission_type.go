package enums

type PermissionType int

const (
	PermissionDirectory PermissionType = 1
	PermissionPage      PermissionType = 2
	PermissionAction    PermissionType = 3
	PermissionIframe    PermissionType = 4
	PermissionExternal  PermissionType = 5
)
