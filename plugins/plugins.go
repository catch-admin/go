// Package plugins lists the plugins compiled into this application.
package plugins

import (
	"go.catchadmin.com/catchadmin/plugin"

	"plugins/admin"
	"plugins/monitor"
	"plugins/system"
)

func All() []plugin.Entry {
	return []plugin.Entry{
		admin.Entry(),
		system.Entry(),
		monitor.Entry(),
	}
}
