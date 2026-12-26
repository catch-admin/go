package models

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"plugins/admin/enums"
)

type DictItem struct {
	model.Model

	ID          int64        `json:"id"`
	DictID      int64        `json:"dict_id"`
	Label       string       `json:"label"`
	Value       string       `json:"value"`
	TagType     *string      `json:"tag_type"`
	Sort        int32        `json:"sort"`
	Status      enums.Status `json:"status" db:",default"`
	Description *string      `json:"description"`
	CreatorID   int64        `json:"creator_id"`
	CreatedAt   *time.Time   `json:"created_at"`
	UpdatedAt   *time.Time   `json:"updated_at"`
}

func (*DictItem) TableName() string { return "admin_dict_items" }

func DictItems(dictID int64) *model.Builder[DictItem] {
	return model.Query[DictItem]().WhereEq("dict_id", dictID)
}

func CreateDictItem(ctx context.Context, item *DictItem) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := model.Query[Dict]().LockForUpdate().Find(ctx, item.DictID); err != nil {
			return err
		}
		return model.Create(ctx, item)
	})
}

func dictValue(code, value string) *model.Builder[DictItem] {
	return model.Query[DictItem]().Join("admin_dicts as d", "d.id", "=", "dict_id").
		WhereEq("d.code", code).WhereEq("value", value)
}

// FindDictItem resolves an existing value for display, including disabled items.
func FindDictItem(ctx context.Context, code, value string) (DictItem, error) {
	return dictValue(code, value).First(db.Writer(ctx))
}

// ValidDictValue checks that both the dictionary and the selected item are enabled.
func ValidDictValue(ctx context.Context, code, value string) (bool, error) {
	return dictValue(code, value).WhereEq("d.status", enums.StatusEnabled).
		WhereEq("status", enums.StatusEnabled).Exists(db.Writer(ctx))
}

// ValidDictChange takes the stored value from the business record, including historical values.
func ValidDictChange(ctx context.Context, code, stored, value string) (bool, error) {
	if stored == value {
		return true, nil
	}
	return ValidDictValue(ctx, code, value)
}
