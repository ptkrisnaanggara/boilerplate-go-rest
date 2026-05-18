package repository

import (
	"context"
	"fmt"

	"boilerplate-go-rest/app/apperror"

	"gorm.io/gorm"
)

// Repository is a generic repository interface for CRUD operations
type Repository[T any] interface {
	Create(ctx context.Context, entity *T) error
	FindByID(ctx context.Context, id uint) (*T, error)
	FindAll(ctx context.Context, opts ...QueryOption) ([]T, int64, error)
	Update(ctx context.Context, entity *T) error
	Delete(ctx context.Context, id uint) error
	FindOne(ctx context.Context, opts ...QueryOption) (*T, error)
	Count(ctx context.Context, opts ...QueryOption) (int64, error)
	Exists(ctx context.Context, opts ...QueryOption) (bool, error)
}

// QueryOption is a function that modifies a GORM query
type QueryOption func(*gorm.DB) *gorm.DB

// BaseRepository implements the generic Repository interface
type BaseRepository[T any] struct {
	db *gorm.DB
}

// NewBaseRepository creates a new base repository
func NewBaseRepository[T any](db *gorm.DB) *BaseRepository[T] {
	return &BaseRepository[T]{db: db}
}

// Create inserts a new entity
func (r *BaseRepository[T]) Create(ctx context.Context, entity *T) error {
	result := r.db.WithContext(ctx).Create(entity)
	if result.Error != nil {
		return apperror.Internal("Failed to create record").Wrap(result.Error)
	}
	return nil
}

// FindByID finds an entity by its primary key
func (r *BaseRepository[T]) FindByID(ctx context.Context, id uint) (*T, error) {
	var entity T
	result := r.db.WithContext(ctx).First(&entity, id)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, apperror.NotFound(fmt.Sprintf("record with id %d", id))
		}
		return nil, apperror.Internal("Failed to find record").Wrap(result.Error)
	}
	return &entity, nil
}

// FindAll returns paginated results with total count
func (r *BaseRepository[T]) FindAll(ctx context.Context, opts ...QueryOption) ([]T, int64, error) {
	var entities []T
	var total int64

	query := r.db.WithContext(ctx).Model(new(T))
	for _, opt := range opts {
		query = opt(query)
	}

	// Count total before pagination
	countQuery := r.db.WithContext(ctx).Model(new(T))
	for _, opt := range opts {
		// Skip pagination options for count
		countQuery = opt(countQuery)
	}
	countQuery.Count(&total)

	result := query.Find(&entities)
	if result.Error != nil {
		return nil, 0, apperror.Internal("Failed to fetch records").Wrap(result.Error)
	}

	return entities, total, nil
}

// Update saves changes to an existing entity
func (r *BaseRepository[T]) Update(ctx context.Context, entity *T) error {
	result := r.db.WithContext(ctx).Save(entity)
	if result.Error != nil {
		return apperror.Internal("Failed to update record").Wrap(result.Error)
	}
	return nil
}

// Delete removes an entity by ID (soft delete if model supports it)
func (r *BaseRepository[T]) Delete(ctx context.Context, id uint) error {
	var entity T
	result := r.db.WithContext(ctx).Delete(&entity, id)
	if result.Error != nil {
		return apperror.Internal("Failed to delete record").Wrap(result.Error)
	}
	if result.RowsAffected == 0 {
		return apperror.NotFound(fmt.Sprintf("record with id %d", id))
	}
	return nil
}

// FindOne finds a single entity matching the query options
func (r *BaseRepository[T]) FindOne(ctx context.Context, opts ...QueryOption) (*T, error) {
	var entity T
	query := r.db.WithContext(ctx)
	for _, opt := range opts {
		query = opt(query)
	}
	result := query.First(&entity)
	if result.Error != nil {
		if result.Error == gorm.ErrRecordNotFound {
			return nil, apperror.NotFound("record")
		}
		return nil, apperror.Internal("Failed to find record").Wrap(result.Error)
	}
	return &entity, nil
}

// Count returns the number of records matching the query options
func (r *BaseRepository[T]) Count(ctx context.Context, opts ...QueryOption) (int64, error) {
	var count int64
	query := r.db.WithContext(ctx).Model(new(T))
	for _, opt := range opts {
		query = opt(query)
	}
	result := query.Count(&count)
	if result.Error != nil {
		return 0, apperror.Internal("Failed to count records").Wrap(result.Error)
	}
	return count, nil
}

// Exists checks if any record matches the query options
func (r *BaseRepository[T]) Exists(ctx context.Context, opts ...QueryOption) (bool, error) {
	count, err := r.Count(ctx, opts...)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// WithTx returns a new repository instance using the given transaction
func (r *BaseRepository[T]) WithTx(tx *gorm.DB) *BaseRepository[T] {
	return &BaseRepository[T]{db: tx}
}

// DB returns the underlying gorm.DB (for advanced queries)
func (r *BaseRepository[T]) DB() *gorm.DB {
	return r.db
}

// ==============================
// Common Query Options
// ==============================

// Where adds a WHERE clause
func Where(query string, args ...interface{}) QueryOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where(query, args...)
	}
}

// OrderBy adds an ORDER BY clause
func OrderBy(column string) QueryOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Order(column)
	}
}

// Limit adds a LIMIT clause
func Limit(limit int) QueryOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Limit(limit)
	}
}

// Offset adds an OFFSET clause
func Offset(offset int) QueryOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Offset(offset)
	}
}

// Paginate adds pagination (page is 1-indexed)
func Paginate(page, limit int) QueryOption {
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

// Preload eager-loads a relationship
func Preload(relation string, args ...interface{}) QueryOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Preload(relation, args...)
	}
}

// Select specifies which columns to select
func Select(columns ...string) QueryOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Select(columns)
	}
}

// WithDeleted includes soft-deleted records
func WithDeleted() QueryOption {
	return func(db *gorm.DB) *gorm.DB {
		return db.Unscoped()
	}
}
