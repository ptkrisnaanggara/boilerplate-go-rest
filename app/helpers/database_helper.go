package helpers

import (
	"context"
	"fmt"

	"boilerplate-go-rest/facades"

	"gorm.io/gorm"
)

// TransactionFunc is a function that runs within a database transaction
type TransactionFunc func(tx *gorm.DB) error

// WithTransaction executes a function within a database transaction.
// It automatically commits on success and rolls back on error or panic.
func WithTransaction(ctx context.Context, fn TransactionFunc) error {
	tx := facades.DB.WithContext(ctx).Begin()
	if tx.Error != nil {
		return fmt.Errorf("failed to begin transaction: %w", tx.Error)
	}

	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r) // re-throw panic after rollback
		}
	}()

	if err := fn(tx); err != nil {
		tx.Rollback()
		return err
	}

	if err := tx.Commit().Error; err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// Paginate is a GORM scope for pagination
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
