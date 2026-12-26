package requests

import "go.laravel.com/web"

type Upload struct {
	File     *web.Upload `json:"file" description:"待上传文件"`
	FolderID int64       `json:"folder_id,omitzero" description:"目标目录 ID"`
}
