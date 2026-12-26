package models

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"plugins/admin/enums"
	"plugins/system/systemerr"
)

type Dict struct {
	model.Model

	ID          int64        `json:"id"`
	Name        string       `json:"name"`
	Code        string       `json:"code"`
	Status      enums.Status `json:"status" db:",default"`
	Description *string      `json:"description"`
	CreatorID   int64        `json:"creator_id"`
	CreatedAt   *time.Time   `json:"created_at"`
	UpdatedAt   *time.Time   `json:"updated_at"`
}

func (*Dict) TableName() string { return "admin_dicts" }

// DeleteEmptyDict locks the same parent row as CreateDictItem.
func DeleteEmptyDict(ctx context.Context, id int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		dict, err := model.Query[Dict]().LockForUpdate().Find(ctx, id)
		if err != nil {
			return err
		}
		hasItems, err := DictItems(dict.ID).Exists(ctx)
		if err != nil {
			return err
		}
		if hasItems {
			return systemerr.DictNotEmpty
		}
		return model.Delete(ctx, &dict)
	})
}

type DictOption struct {
	Label    string  `json:"label"`
	Value    string  `json:"value"`
	TagType  *string `json:"tag_type"`
	Disabled bool    `json:"disabled"`
}

// DictOptions includes inactive values only for displaying existing records.
func DictOptions(ctx context.Context, code string, current ...string) ([]DictOption, error) {
	enabled := func(q *db.Query) *db.Query {
		return q.WhereEq("admin_dicts.status", enums.StatusEnabled).WhereEq("i.status", enums.StatusEnabled)
	}
	visible := func(q *db.Query) *db.Query {
		if len(current) == 0 {
			return enabled(q)
		}
		return q.WhereIn("i.value", current).OrWhereGroup(enabled)
	}
	// Keep the parent row even when there are no choices, to distinguish an unknown code.
	rows, err := model.Query[Dict]().
		LeftJoinOn("admin_dict_items as i", func(q *db.Query) *db.Query {
			return q.WhereColumn("i.dict_id", "=", "admin_dicts.id").WhereGroup(visible)
		}).
		WhereEq("code", code).Select().
		Select("admin_dicts.status as dict_status", "i.status", "i.label", "i.value", "i.tag_type").
		OrderBy("i.sort").OrderBy("i.id").Get[struct {
		DictStatus enums.Status
		Status     *enums.Status
		Label      *string
		Value      *string
		TagType    *string
	}](db.Writer(ctx))
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, &db.NotFoundError{Table: "admin_dicts"}
	}
	options := make([]DictOption, 0, len(rows))
	for _, row := range rows {
		if row.Value == nil {
			continue
		}
		options = append(options, DictOption{
			Label: *row.Label, Value: *row.Value, TagType: row.TagType,
			Disabled: row.DictStatus != enums.StatusEnabled || *row.Status != enums.StatusEnabled,
		})
	}
	return options, nil
}
