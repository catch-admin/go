package models

import (
	"time"

	"go.laravel.com/model"
)

type AdminSession struct {
	model.Model

	ID             int64      `json:"-"`
	AdminID        int64      `json:"-"`
	TokenHash      string     `json:"-"`
	TokenExpiresAt time.Time  `json:"-"`
	LoginAt        *time.Time `json:"-"`
	LoginIP        *string    `json:"-"`
}

func (*AdminSession) TableName() string { return "admin_sessions" }
