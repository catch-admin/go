package requests

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type FileFolder struct {
	ParentID validation.Sometimes[int64] `json:"parent_id" description:"父目录 ID，0 为根目录"`
	Name     string                      `json:"name" description:"目录名称"`
}

func (f *FileFolder) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ParentID, rule.Min(0)),
		rule.Field(&f.Name, rule.Bail, rule.Required, rule.Max(128), rule.NotIn(".", "..").Message("core.validation.not_in"),
			rule.Regex(`^[^/\\[:cntrl:]]+$`).Message("system.folder.invalid_name")),
	)
}
