package scopes

import (
	"time"

	"gorm.io/gorm"
)

// ==============================
// Soft Delete Support
// ==============================

// SoftDeleteModel adds soft delete support to any model
type SoftDeleteModel struct {
	DeletedAt *int64 `gorm:"index" json:"deleted_at,omitempty"`
}

// IsSoftDeleted returns true if the record is soft-deleted
func (m *SoftDeleteModel) IsSoftDeleted() bool {
	return m.DeletedAt != nil
}

// ==============================
// Query Scopes
// ==============================

// NotDeleted filters out soft-deleted records (where deleted_at IS NULL)
func NotDeleted(db *gorm.DB) *gorm.DB {
	return db.Where("deleted_at IS NULL")
}

// OnlyDeleted returns only soft-deleted records
func OnlyDeleted(db *gorm.DB) *gorm.DB {
	return db.Where("deleted_at IS NOT NULL")
}

// WithDeleted includes all records (both deleted and not deleted)
func WithDeleted(db *gorm.DB) *gorm.DB {
	return db.Unscoped()
}

// CreatedAfter filters records created after a given time
func CreatedAfter(t time.Time) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("created_at > ?", t.Unix())
	}
}

// CreatedBefore filters records created before a given time
func CreatedBefore(t time.Time) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("created_at < ?", t.Unix())
	}
}

// CreatedBetween filters records created between two times
func CreatedBetween(start, end time.Time) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("created_at BETWEEN ? AND ?", start.Unix(), end.Unix())
	}
}

// OrderByLatest orders by created_at DESC
func OrderByLatest(db *gorm.DB) *gorm.DB {
	return db.Order("created_at DESC")
}

// OrderByOldest orders by created_at ASC
func OrderByOldest(db *gorm.DB) *gorm.DB {
	return db.Order("created_at ASC")
}

// WhereActive is a common scope for active records (not deleted)
func WhereActive(db *gorm.DB) *gorm.DB {
	return db.Where("deleted_at IS NULL")
}

// Search performs a case-insensitive LIKE search on a column
func Search(column, keyword string) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if keyword == "" {
			return db
		}
		return db.Where(column+" ILIKE ?", "%"+keyword+"%")
	}
}

// WhereIn filters by a column being in a list of values
func WhereIn(column string, values interface{}) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where(column+" IN ?", values)
	}
}

// Paginate applies offset and limit for pagination
func Paginate(page, limit int) func(db *gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		if page <= 0 {
			page = 1
		}
		if limit <= 0 {
			limit = 15
		}
		if limit > 100 {
			limit = 100
		}
		offset := (page - 1) * limit
		return db.Offset(offset).Limit(limit)
	}
}

// ==============================
// Soft Delete Helper Functions
// ==============================

// SoftDelete sets deleted_at to current timestamp
func SoftDelete(db *gorm.DB, model interface{}, id uint) error {
	now := time.Now().Unix()
	return db.Model(model).Where("id = ? AND deleted_at IS NULL", id).
		Update("deleted_at", now).Error
}

// Restore clears deleted_at (un-deletes a record)
func Restore(db *gorm.DB, model interface{}, id uint) error {
	return db.Model(model).Where("id = ?", id).
		Update("deleted_at", nil).Error
}

// ForceDelete permanently removes a record
func ForceDelete(db *gorm.DB, model interface{}, id uint) error {
	return db.Unscoped().Where("id = ?", id).Delete(model).Error
}
