package services

import (
	"context"
	"time"

	"boilerplate-go-rest/app/apperror"
	"boilerplate-go-rest/app/helpers"
	"boilerplate-go-rest/app/models"
	"boilerplate-go-rest/app/repository"
	"boilerplate-go-rest/app/requests"
	"boilerplate-go-rest/config"
)

// UserService handles user business logic
type UserService struct {
	repo       *repository.UserRepository
	jwtService *JWTService
}

// NewUserService creates a new user service
func NewUserService(repo *repository.UserRepository, jwtCfg config.JWTConfig) *UserService {
	return &UserService{
		repo:       repo,
		jwtService: NewJWTService(jwtCfg),
	}
}

// Register creates a new user account
func (s *UserService) Register(ctx context.Context, req requests.RegisterRequest) (*models.User, *TokenPair, error) {
	// Check if email already exists
	exists, err := s.repo.ExistsByEmail(ctx, req.Email)
	if err != nil {
		return nil, nil, apperror.Internal("Failed to check email").Wrap(err)
	}
	if exists {
		return nil, nil, apperror.Conflict("Email already registered")
	}

	// Hash password
	hashedPassword, err := helpers.HashPassword(req.Password)
	if err != nil {
		return nil, nil, apperror.Internal("Failed to hash password").Wrap(err)
	}

	// Create user
	user := &models.User{
		Name:     req.Name,
		Email:    req.Email,
		Password: hashedPassword,
		Role:     "user",
	}

	if err := s.repo.Create(ctx, user); err != nil {
		return nil, nil, err
	}

	// Generate token pair
	tokenPair, err := s.jwtService.GenerateTokenPair(user.ID, user.UID, user.Role)
	if err != nil {
		return nil, nil, err
	}

	return user, tokenPair, nil
}

// Login authenticates a user and returns tokens
func (s *UserService) Login(ctx context.Context, req requests.LoginRequest) (*models.User, *TokenPair, error) {
	// Find user by email
	user, err := s.repo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, nil, apperror.Unauthorized("Invalid email or password")
	}

	// Verify password
	if !helpers.CheckPassword(req.Password, user.Password) {
		return nil, nil, apperror.Unauthorized("Invalid email or password")
	}

	// Generate token pair
	tokenPair, err := s.jwtService.GenerateTokenPair(user.ID, user.UID, user.Role)
	if err != nil {
		return nil, nil, err
	}

	return user, tokenPair, nil
}

// RefreshToken refreshes the access token
func (s *UserService) RefreshToken(ctx context.Context, refreshToken string) (*TokenPair, error) {
	return s.jwtService.RefreshAccessToken(ctx, refreshToken)
}

// Logout revokes the current token
func (s *UserService) Logout(ctx context.Context, token string) error {
	return s.jwtService.RevokeToken(ctx, token)
}

// GetByID retrieves a user by ID
func (s *UserService) GetByID(ctx context.Context, id uint) (*models.User, error) {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user.DeletedAt != nil {
		return nil, apperror.NotFound("user")
	}
	return user, nil
}

// GetByUID retrieves a user by UID
func (s *UserService) GetByUID(ctx context.Context, uid string) (*models.User, error) {
	return s.repo.FindByUID(ctx, uid)
}

// List returns paginated users with optional search
func (s *UserService) List(ctx context.Context, req requests.ListUserRequest) ([]models.User, int64, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 15
	}

	if req.Search != "" {
		return s.repo.SearchByName(ctx, req.Search, page, limit)
	}

	return s.repo.FindActive(ctx, page, limit)
}

// Update updates a user's profile
func (s *UserService) Update(ctx context.Context, id uint, req requests.UpdateUserRequest) (*models.User, error) {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if user.DeletedAt != nil {
		return nil, apperror.NotFound("user")
	}

	// Check email uniqueness if changing email
	if req.Email != "" && req.Email != user.Email {
		exists, err := s.repo.ExistsByEmail(ctx, req.Email)
		if err != nil {
			return nil, apperror.Internal("Failed to check email").Wrap(err)
		}
		if exists {
			return nil, apperror.Conflict("Email already in use")
		}
		user.Email = req.Email
	}

	if req.Name != "" {
		user.Name = req.Name
	}
	if req.Role != "" {
		user.Role = req.Role
	}

	user.UpdatedAt = time.Now().Unix()

	if err := s.repo.Update(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

// ChangePassword changes a user's password
func (s *UserService) ChangePassword(ctx context.Context, id uint, req requests.ChangePasswordRequest) error {
	user, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}

	// Verify old password
	if !helpers.CheckPassword(req.OldPassword, user.Password) {
		return apperror.BadRequest("Current password is incorrect")
	}

	// Hash new password
	hashedPassword, err := helpers.HashPassword(req.NewPassword)
	if err != nil {
		return apperror.Internal("Failed to hash password").Wrap(err)
	}

	user.Password = hashedPassword
	user.UpdatedAt = time.Now().Unix()

	return s.repo.Update(ctx, user)
}

// Delete soft-deletes a user
func (s *UserService) Delete(ctx context.Context, id uint) error {
	return s.repo.SoftDelete(ctx, id)
}
