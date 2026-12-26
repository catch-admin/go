package models

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	admin "plugins/admin/models"
)

const (
	FileKindImage    = "image"
	FileKindDocument = "document"
	FileKindVideo    = "video"
	FileKindAudio    = "audio"
	FileKindArchive  = "archive"
	FileKindOther    = "other"
)

type File struct {
	model.Model

	ID           int64      `json:"id"`
	FolderID     int64      `json:"folder_id" db:",default"`
	CreatorID    int64      `json:"creator_id"`
	OriginalName string     `json:"original_name"`
	DisplayName  string     `json:"display_name"`
	Disk         string     `json:"disk"`
	ObjectKey    string     `json:"-"`
	Kind         string     `json:"kind"`
	MimeType     string     `json:"mime_type"`
	SizeBytes    int64      `json:"size_bytes"`
	CreatedAt    *time.Time `json:"created_at"`
	UpdatedAt    *time.Time `json:"updated_at"`
	DeletedAt    *time.Time `json:"-"`

	IsPublic bool    `json:"-" db:"-"`
	URL      *string `json:"-" db:"-"`

	Creator *admin.Admin `json:"-" model:"belongs_to"`
	Folder  *FileFolder  `json:"-" model:"belongs_to"`
	Storage *FileStorage `json:"-" model:"belongs_to,foreign_key=disk,owner_key=code"`
}

func (*File) TableName() string { return "admin_files" }

func FileRows(q *model.Builder[File]) *db.Query {
	return q.LeftJoin("admin as creator", "creator.id", "=", "creator_id").
		LeftJoin("admin_file_folders as folder", "folder.id", "=", "folder_id").
		LeftJoin("admin_file_storages as storage", "storage.code", "=", "disk").
		Select("id", "creator_id", "folder_id", "original_name", "display_name", "kind", "mime_type", "size_bytes", "created_at").
		Select("creator.username as owner_name", "folder.name as directory_name", "storage.is_public as public",
			"storage.provider as disk_provider", "storage.name as disk_name")
}

type FolderUsage struct {
	FolderID, Amount, Bytes int64
}

func FileUsage(ctx context.Context, q *model.Builder[File]) ([]FolderUsage, error) {
	return q.GroupBy("folder_id").Select("folder_id").
		Select("count(*) as amount", "sum(size_bytes) as bytes").Get[FolderUsage](ctx)
}
