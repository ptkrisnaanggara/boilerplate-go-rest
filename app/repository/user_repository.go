package repository

import (
	"context"

	"boilerplate-go-rest/app/models"

	"gorm.io/gorm"
)

// UserRepository extends BaseRepository with user-specific queries
type UserRepository struct {
	*BaseRepository[models.User]
}

// NewUserRepository creates a new user repository
func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{
		BaseRepository: NewBaseRepository[models.User](db),
	}
}

// FindByEmail finds a user by email address
func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	return r.FindOne(ctx, Where("email = ? AND deleted_at IS NULL", email))
}

// FindByUID finds a user by UID
func (r *UserRepository) FindByUID(ctx context.Context, uid string) (*models.User, error) {
	return r.FindOne(ctx, Where("uid = ? AND deleted_at IS NULL", uid))
}

// ExistsByEmail checks if a user with the given email exists
func (r *UserRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	return r.Exists(ctx, Where("email = ? AND deleted_at IS NULL", email))
}

// FindActive returns all active (non-deleted) users with pagination
func (r *UserRepository) FindActive(ctx context.Context, page, limit int) ([]models.User, int64, error) {
	return r.FindAll(ctx,
		Where("deleted_at IS NULL"),
		OrderBy("created_at DESC"),
		Paginate(page, limit),
	)
}

// SearchByName searches users by name (case-insensitive)
func (r *UserRepository) SearchByName(ctx context.Context, keyword string, page, limit int) ([]models.User, int64, error) {
	opts := []QueryOption{
		Where("deleted_at IS NULL"),
		OrderBy("created_at DESC"),
		Paginate(page, limit),
	}
	if keyword != "" {
		opts = append(opts, Where("name ILIKE ?", "%"+keyword+"%"))
	}
	return r.FindAll(ctx, opts...)
}

// UpdateRole updates a user's role
func (r *UserRepository) UpdateRole(ctx context.Context, id uint, role string) error {
	result := r.DB().WithContext(ctx).Model(&models.User{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Update("role", role)
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// SoftDelete soft-deletes a user by setting deleted_at
func (r *UserRepository) SoftDelete(ctx context.Context, id uint) error {
	result := r.DB().WithContext(ctx).Model(&models.User{}).
		Where("id = ? AND deleted_at IS NULL", id).
		Update("deleted_at", models.NowTimestamp())
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
