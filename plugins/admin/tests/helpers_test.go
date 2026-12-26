package admin_test

import (
	"slices"

	"plugins/admin"
	"plugins/system"
)

func builtInPermissions() []string {
	keys := append(admin.Entry().Manifest.Permissions, system.Entry().Manifest.Permissions...)
	slices.Sort(keys)
	return keys
}
