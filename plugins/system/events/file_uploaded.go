package events

import "plugins/system/models"

// FileUploaded is dispatched after the file has been registered.
type FileUploaded struct {
	File models.File
}
