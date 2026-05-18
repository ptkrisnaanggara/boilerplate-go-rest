package controllers

import (
	"net/http"

	"boilerplate-go-rest/app/helpers"

	"github.com/gin-gonic/gin"
)

// Controller is the base controller
type Controller struct{}

// HelloWorld returns a simple greeting
// @Summary		Show a hello world message
// @Tags		root
// @Accept		json
// @Produce		json
// @Success		200	{object}	helpers.Response
// @Router		/ [get]
func (*Controller) HelloWorld(ctx *gin.Context) {
	helpers.ResponseSuccess(ctx, http.StatusOK, "Welcome to Go API Boilerplate!", map[string]any{
		"greeting": "Hello World!",
	})
}

// HealthCheck returns the health status of the API
// @Summary		Health check endpoint
// @Tags		health
// @Accept		json
// @Produce		json
// @Success		200	{object}	helpers.Response
// @Router		/health [get]
func (*Controller) HealthCheck(ctx *gin.Context) {
	helpers.ResponseSuccess(ctx, http.StatusOK, "OK", map[string]any{
		"status": "healthy",
	})
}

// Profile returns the authenticated user's profile
// @Summary		Get user profile
// @Tags		user
// @Produce		json
// @Security	BearerAuth
// @Success		200	{object}	helpers.Response
// @Router		/api/v1/profile [get]
func (*Controller) Profile(ctx *gin.Context) {
	userID := ctx.GetUint("user_id")
	userUID := ctx.GetString("user_uid")

	helpers.ResponseSuccess(ctx, http.StatusOK, "Profile retrieved successfully", map[string]any{
		"user_id":  userID,
		"user_uid": userUID,
	})
}
