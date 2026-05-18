package models

import (
	"boilerplate-go-rest/app/helpers"
	"time"

	"gorm.io/gorm"
)

// User is a sample model demonstrating the boilerplate pattern
type User struct {
	BaseModel
	UID       string `gorm:"type:uuid;uniqueIndex" json:"uid"`
	Name      string `gorm:"type:varchar(255);not null" json:"name"`
	Email     string `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	Password  string `gorm:"type:varchar(255);not null" json:"-"`
	Role      string `gorm:"type:varchar(50);default:'user'" json:"role"`
	DeletedAt *int64 `gorm:"index" json:"deleted_at,omitempty"`
}

// TableName overrides the table name
func (User) TableName() string {
	return "users"
}

// BeforeCreate hook for User
func (u *User) BeforeCreate(tx *gorm.DB) error {
	now := helpers.NowTimestamp()
	u.CreatedAt = now
	u.UpdatedAt = now
	if u.UID == "" {
		u.UID = helpers.GenerateReference()
	}
	return nil
}

// NowTimestamp returns current unix timestamp (exported for use in repository)
func NowTimestamp() int64 {
	return time.Now().Unix()
}
