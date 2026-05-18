package controllers

import (
	"net/http"
	"strconv"

	"boilerplate-go-rest/app/apperror"
	"boilerplate-go-rest/app/helpers"
	"boilerplate-go-rest/app/middleware"
	"boilerplate-go-rest/app/requests"
	"boilerplate-go-rest/app/responses"
	"boilerplate-go-rest/app/services"
	"boilerplate-go-rest/config"

	"github.com/gin-gonic/gin"
)

// AuthController handles authentication endpoints
type AuthController struct {
	userService *services.UserService
	jwtConfig   config.JWTConfig
}

// NewAuthController creates a new auth controller
func NewAuthController(userService *services.UserService, jwtCfg config.JWTConfig) *AuthController {
	return &AuthController{
		userService: userService,
		jwtConfig:   jwtCfg,
	}
}

// Register creates a new user account
// @Summary		Register a new user
// @Tags		auth
// @Accept		json
// @Produce		json
// @Param		body	body		requests.RegisterRequest	true	"Register request"
// @Success		201		{object}	helpers.Response
// @Failure		409		{object}	middleware.ErrorResponse
// @Failure		422		{object}	middleware.ErrorResponse
// @Router		/api/v1/auth/register [post]
func (c *AuthController) Register(ctx *gin.Context) {
	var req requests.RegisterRequest
	if appErr := helpers.BindAndValidate(ctx, &req); appErr != nil {
		helpers.ResponseError(ctx, appErr)
		return
	}

	user, tokenPair, err := c.userService.Register(ctx.Request.Context(), req)
	if err != nil {
		appErr := apperror.FromError(err)
		helpers.ResponseError(ctx, appErr)
		return
	}

	helpers.Created(ctx, "Registration successful", responses.LoginResponse{
		User:         responses.ToUserResponse(user),
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		TokenType:    tokenPair.TokenType,
		ExpiresIn:    tokenPair.ExpiresIn,
	})
}

// Login authenticates a user
// @Summary		Login with email and password
// @Tags		auth
// @Accept		json
// @Produce		json
// @Param		body	body		requests.LoginRequest	true	"Login request"
// @Success		200		{object}	helpers.Response
// @Failure		401		{object}	middleware.ErrorResponse
// @Failure		422		{object}	middleware.ErrorResponse
// @Router		/api/v1/auth/login [post]
func (c *AuthController) Login(ctx *gin.Context) {
	var req requests.LoginRequest
	if appErr := helpers.BindAndValidate(ctx, &req); appErr != nil {
		helpers.ResponseError(ctx, appErr)
		return
	}

	user, tokenPair, err := c.userService.Login(ctx.Request.Context(), req)
	if err != nil {
		appErr := apperror.FromError(err)
		helpers.ResponseError(ctx, appErr)
		return
	}

	helpers.OK(ctx, "Login successful", responses.LoginResponse{
		User:         responses.ToUserResponse(user),
		AccessToken:  tokenPair.AccessToken,
		RefreshToken: tokenPair.RefreshToken,
		TokenType:    tokenPair.TokenType,
		ExpiresIn:    tokenPair.ExpiresIn,
	})
}

// RefreshToken refreshes the access token
// @Summary		Refresh access token
// @Tags		auth
// @Accept		json
// @Produce		json
// @Param		body	body		requests.RefreshTokenRequest	true	"Refresh token request"
// @Success		200		{object}	helpers.Response
// @Failure		401		{object}	middleware.ErrorResponse
// @Router		/api/v1/auth/refresh [post]
func (c *AuthController) RefreshToken(ctx *gin.Context) {
	var req requests.RefreshTokenRequest
	if appErr := helpers.BindAndValidate(ctx, &req); appErr != nil {
		helpers.ResponseError(ctx, appErr)
		return
	}

	tokenPair, err := c.userService.RefreshToken(ctx.Request.Context(), req.RefreshToken)
	if err != nil {
		appErr := apperror.FromError(err)
		helpers.ResponseError(ctx, appErr)
		return
	}

	helpers.OK(ctx, "Token refreshed", gin.H{
		"access_token":  tokenPair.AccessToken,
		"refresh_token": tokenPair.RefreshToken,
		"token_type":    tokenPair.TokenType,
		"expires_in":    tokenPair.ExpiresIn,
	})
}

// Logout revokes the current token
// @Summary		Logout (revoke token)
// @Tags		auth
// @Produce		json
// @Security	BearerAuth
// @Success		200	{object}	helpers.Response
// @Router		/api/v1/auth/logout [post]
func (c *AuthController) Logout(ctx *gin.Context) {
	if err := middleware.HandleLogout(ctx, c.jwtConfig); err != nil {
		appErr := apperror.FromError(err)
		helpers.ResponseError(ctx, appErr)
		return
	}

	helpers.OK(ctx, "Logged out successfully", nil)
}

// Me returns the current authenticated user's profile
// @Summary		Get current user profile
// @Tags		auth
// @Produce		json
// @Security	BearerAuth
// @Success		200	{object}	helpers.Response
// @Router		/api/v1/auth/me [get]
func (c *AuthController) Me(ctx *gin.Context) {
	userID := middleware.GetUserID(ctx)
	if userID == 0 {
		helpers.ResponseError(ctx, apperror.Unauthorized("User not found in context"))
		return
	}

	user, err := c.userService.GetByID(ctx.Request.Context(), userID)
	if err != nil {
		appErr := apperror.FromError(err)
		helpers.ResponseError(ctx, appErr)
		return
	}

	helpers.OK(ctx, "Profile retrieved", responses.ToUserResponse(user))
}

// ChangePassword changes the current user's password
// @Summary		Change password
// @Tags		auth
// @Accept		json
// @Produce		json
// @Security	BearerAuth
// @Param		body	body		requests.ChangePasswordRequest	true	"Change password request"
// @Success		200		{object}	helpers.Response
// @Failure		400		{object}	middleware.ErrorResponse
// @Router		/api/v1/auth/change-password [post]
func (c *AuthController) ChangePassword(ctx *gin.Context) {
	var req requests.ChangePasswordRequest
	if appErr := helpers.BindAndValidate(ctx, &req); appErr != nil {
		helpers.ResponseError(ctx, appErr)
		return
	}

	userID := middleware.GetUserID(ctx)
	if err := c.userService.ChangePassword(ctx.Request.Context(), userID, req); err != nil {
		appErr := apperror.FromError(err)
		helpers.ResponseError(ctx, appErr)
		return
	}

	helpers.OK(ctx, "Password changed successfully", nil)
}

// ==============================
// User CRUD Controller
// ==============================

// UserController handles user CRUD endpoints
type UserController struct {
	userService *services.UserService
}

// NewUserController creates a new user controller
func NewUserController(userService *services.UserService) *UserController {
	return &UserController{userService: userService}
}

// List returns paginated users
// @Summary		List users
// @Tags		users
// @Produce		json
// @Security	BearerAuth
// @Param		page	query	int		false	"Page number"
// @Param		limit	query	int		false	"Items per page"
// @Param		search	query	string	false	"Search by name"
// @Param		role	query	string	false	"Filter by role"
// @Success		200	{object}	helpers.Response
// @Router		/api/v1/users [get]
func (c *UserController) List(ctx *gin.Context) {
	var req requests.ListUserRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		helpers.ResponseError(ctx, helpers.HandleValidationError(err))
		return
	}

	users, total, err := c.userService.List(ctx.Request.Context(), req)
	if err != nil {
		appErr := apperror.FromError(err)
		helpers.ResponseError(ctx, appErr)
		return
	}

	params := helpers.PaginationParams{
		Page:  req.Page,
		Limit: req.Limit,
	}
	if params.Page <= 0 {
		params.Page = 1
	}
	if params.Limit <= 0 {
		params.Limit = 15
	}

	meta := helpers.GetPaginationMeta(total, params)
	helpers.ResponseSuccessWithMeta(ctx, http.StatusOK, "Users retrieved", responses.ToUserListResponse(users), meta)
}

// Show returns a single user by ID
// @Summary		Get user by ID
// @Tags		users
// @Produce		json
// @Security	BearerAuth
// @Param		id	path	int	true	"User ID"
// @Success		200	{object}	helpers.Response
// @Failure		404	{object}	middleware.ErrorResponse
// @Router		/api/v1/users/{id} [get]
func (c *UserController) Show(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		helpers.ResponseError(ctx, apperror.BadRequest("Invalid user ID"))
		return
	}

	user, svcErr := c.userService.GetByID(ctx.Request.Context(), uint(id))
	if svcErr != nil {
		appErr := apperror.FromError(svcErr)
		helpers.ResponseError(ctx, appErr)
		return
	}

	helpers.OK(ctx, "User retrieved", responses.ToUserResponse(user))
}

// Update updates a user
// @Summary		Update user
// @Tags		users
// @Accept		json
// @Produce		json
// @Security	BearerAuth
// @Param		id		path	int						true	"User ID"
// @Param		body	body	requests.UpdateUserRequest	true	"Update request"
// @Success		200	{object}	helpers.Response
// @Failure		404	{object}	middleware.ErrorResponse
// @Failure		409	{object}	middleware.ErrorResponse
// @Router		/api/v1/users/{id} [put]
func (c *UserController) Update(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		helpers.ResponseError(ctx, apperror.BadRequest("Invalid user ID"))
		return
	}

	var req requests.UpdateUserRequest
	if appErr := helpers.BindAndValidate(ctx, &req); appErr != nil {
		helpers.ResponseError(ctx, appErr)
		return
	}

	user, svcErr := c.userService.Update(ctx.Request.Context(), uint(id), req)
	if svcErr != nil {
		appErr := apperror.FromError(svcErr)
		helpers.ResponseError(ctx, appErr)
		return
	}

	helpers.OK(ctx, "User updated", responses.ToUserResponse(user))
}

// Delete soft-deletes a user
// @Summary		Delete user
// @Tags		users
// @Produce		json
// @Security	BearerAuth
// @Param		id	path	int	true	"User ID"
// @Success		200	{object}	helpers.Response
// @Failure		404	{object}	middleware.ErrorResponse
// @Router		/api/v1/users/{id} [delete]
func (c *UserController) Delete(ctx *gin.Context) {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		helpers.ResponseError(ctx, apperror.BadRequest("Invalid user ID"))
		return
	}

	if svcErr := c.userService.Delete(ctx.Request.Context(), uint(id)); svcErr != nil {
		appErr := apperror.FromError(svcErr)
		helpers.ResponseError(ctx, appErr)
		return
	}

	helpers.OK(ctx, "User deleted", nil)
}
