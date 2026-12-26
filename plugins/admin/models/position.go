package models

import (
	"context"
	"time"

	"go.laravel.com/model"

	"plugins/admin/enums"
)

type Position struct {
	model.Model

	ID          int64        `json:"id"`
	Name        string       `json:"name"`
	Code        *string      `json:"code"`
	Description *string      `json:"description"`
	Status      enums.Status `json:"status" db:",default"`
	Sort        int32        `json:"sort" db:",default"`
	CreatorID   int64        `json:"creator_id" db:",default"`
	CreatedAt   *time.Time   `json:"created_at"`
	UpdatedAt   *time.Time   `json:"updated_at"`
	DeletedAt   *time.Time   `json:"-"`

	Creator *Admin  `json:"-" model:"belongs_to"`
	Admins  []Admin `json:"-" model:"belongs_to_many,table=admin_has_positions"`
}

func (*Position) TableName() string { return "admin_positions" }

func (position *Position) Deleting(ctx context.Context) error {
	_, err := model.Sync(ctx, position, "admins", []int64{})
	return err
}
