package requests

import (
	"go.catchadmin.com/catchadmin/api"
	"go.catchadmin.com/catchadmin/resource"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"plugins/system/models"
)

type FileSearch struct {
	Scope    string `json:"scope" description:"默认本人，all 表示全部可见文件"`
	Keyword  string `json:"keyword" description:"原始文件名或显示名称关键词"`
	Kind     string `json:"kind" description:"文件类型标识"`
	Provider string `json:"provider" description:"存储厂商标识"`
}

type FileFilters struct {
	api.PageParams
	FileSearch
	FolderID string `json:"folder_id" description:"目录 ID，0 为根目录，省略时跨目录查询"`
}

func (f FileSearch) Apply(q *model.Builder[models.File]) *model.Builder[models.File] {
	if f.Keyword != "" {
		pattern := resource.Contains.LikePattern(f.Keyword)
		q = q.WhereGroup(func(q *model.Builder[models.File]) *model.Builder[models.File] {
			return q.WhereLike("original_name", pattern, false).OrWhereLike("display_name", pattern, false)
		})
	}
	if f.Provider != "" {
		q = q.WhereIn("disk", model.Query[models.FileStorage]().WhereEq("provider", f.Provider).Select("code"))
	}
	return q.WhereEqIf(f.Kind != "", "kind", f.Kind)
}

type FileIDs struct {
	IDs []int64 `json:"ids" description:"待操作的文件 ID 列表"`
}

func (f *FileIDs) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.IDs, rule.Bail, rule.Required, rule.Max(100),
		rule.Each(rule.Required, rule.Min(1), rule.Distinct)))
}

type MoveFiles struct {
	FileIDs
	FolderID int64 `json:"folder_id" description:"目标目录 ID，0 为根目录"`
}

func (f *MoveFiles) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.FolderID, rule.Required, rule.Min(0)))
}

type FileContentQuery struct {
	Disposition string `json:"disposition"`
}

type RenameFile struct {
	DisplayName string `json:"display_name" description:"新的显示名称"`
}
