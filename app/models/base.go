package models

import (
	"boilerplate-go-rest/app/helpers"

	"gorm.io/gorm"
)

// BaseModel contains common fields for all models
type BaseModel struct {
	ID        uint  `gorm:"primarykey" json:"id"`
	CreatedAt int64 `json:"created_at"`
	UpdatedAt int64 `json:"updated_at"`
}

// BeforeCreate hook sets timestamps
func (b *BaseModel) BeforeCreate(tx *gorm.DB) error {
	now := helpers.NowTimestamp()
	b.CreatedAt = now
	b.UpdatedAt = now
	return nil
}

// TimestampModel contains soft delete fields
type TimestampModel struct {
	CreatedAt int64  `json:"created_at"`
	UpdatedAt int64  `json:"updated_at"`
	DeletedAt *int64 `json:"deleted_at,omitempty"`
}
