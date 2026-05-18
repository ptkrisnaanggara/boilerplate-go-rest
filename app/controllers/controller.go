package controllers

import (
	"context"
	"net/http"
	"time"

	"boilerplate-go-rest/app/helpers"
	"boilerplate-go-rest/facades"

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
	helpers.OK(ctx, "Welcome to Go API Boilerplate!", map[string]any{
		"greeting": "Hello World!",
		"version":  "1.0.0",
	})
}

// HealthCheck returns the health status of the API with dependency checks
// @Summary		Health check endpoint
// @Tags		health
// @Accept		json
// @Produce		json
// @Success		200	{object}	helpers.Response
// @Failure		503	{object}	helpers.Response
// @Router		/health [get]
func (*Controller) HealthCheck(ctx *gin.Context) {
	checks := make(map[string]interface{})
	healthy := true

	// Check PostgreSQL
	dbStatus := checkDatabase()
	checks["database"] = dbStatus
	if dbStatus["status"] != "up" {
		healthy = false
	}

	// Check Redis
	redisStatus := checkRedis(ctx.Request.Context())
	checks["redis"] = redisStatus
	if redisStatus["status"] != "up" {
		healthy = false
	}

	status := http.StatusOK
	message := "All systems operational"
	if !healthy {
		status = http.StatusServiceUnavailable
		message = "One or more dependencies are unhealthy"
	}

	helpers.ResponseSuccess(ctx, status, message, map[string]any{
		"status":    boolToStatus(healthy),
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"checks":    checks,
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
	userRole := ctx.GetString("user_role")

	helpers.OK(ctx, "Profile retrieved successfully", map[string]any{
		"user_id":  userID,
		"user_uid": userUID,
		"role":     userRole,
	})
}

// ==============================
// Health check helpers
// ==============================

func checkDatabase() map[string]interface{} {
	result := map[string]interface{}{
		"status": "down",
	}

	if facades.SqlDB == nil {
		result["error"] = "Database connection not initialized"
		return result
	}

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()

	if err := facades.SqlDB.PingContext(ctx); err != nil {
		result["error"] = "Database ping failed"
		return result
	}

	stats := facades.SqlDB.Stats()
	result["status"] = "up"
	result["open_connections"] = stats.OpenConnections
	result["in_use"] = stats.InUse
	result["idle"] = stats.Idle

	return result
}

func checkRedis(ctx context.Context) map[string]interface{} {
	result := map[string]interface{}{
		"status": "down",
	}

	if facades.RedisClient == nil {
		result["error"] = "Redis connection not initialized"
		return result
	}

	timeoutCtx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	if err := facades.RedisClient.Ping(timeoutCtx).Err(); err != nil {
		result["error"] = "Redis ping failed"
		return result
	}

	result["status"] = "up"
	return result
}

func boolToStatus(healthy bool) string {
	if healthy {
		return "healthy"
	}
	return "unhealthy"
}
