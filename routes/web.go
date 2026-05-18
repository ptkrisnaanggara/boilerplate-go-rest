package routes

import (
	"boilerplate-go-rest/app/controllers"
	"boilerplate-go-rest/app/middleware"
	"boilerplate-go-rest/config"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(route *gin.Engine, cfg *config.Config) {
	apiKey := cfg.JWT.Secret // Use a separate API_KEY env in production

	// Public routes (no auth required)
	route.GET("", (&controllers.Controller{}).HelloWorld)
	route.GET("/health", (&controllers.Controller{}).HealthCheck)

	// API v1 routes
	v1 := route.Group("/api/v1")
	v1.Use(middleware.ApiKeyMiddleware(apiKey))
	v1.Use(middleware.RequiredHeadersMiddleware())
	{
		// ============================================
		// PUBLIC ROUTES (API Key required, no JWT)
		// ============================================
		// Add your public routes here
		// Example:
		// auth := v1.Group("/auth")
		// {
		// 	auth.POST("/login", authController.Login)
		// 	auth.POST("/register", authController.Register)
		// 	auth.POST("/refresh", authController.RefreshToken)
		// }

		// ============================================
		// PROTECTED ROUTES (API Key + JWT required)
		// ============================================
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(cfg.JWT))
		{
			protected.GET("/profile", (&controllers.Controller{}).Profile)

			// Add your protected routes here
			// Example:
			// users := protected.Group("/users")
			// users.Use(middleware.RequireRole("admin"))
			// {
			// 	users.GET("", userController.List)
			// 	users.GET("/:id", userController.Show)
			// 	users.PUT("/:id", userController.Update)
			// 	users.DELETE("/:id", userController.Delete)
			// }
		}
	}

	// ============================================
	// INTERNAL ROUTES (Service-to-service)
	// ============================================
	internal := route.Group("/internal")
	internal.Use(middleware.ApiKeyMiddleware(apiKey))
	internal.Use(middleware.RequiredHeadersMiddleware())
	{
		// Add your internal/service-to-service routes here
		// These routes are protected by API key but don't require JWT
		// Example:
		// internal.POST("/sync", syncController.Sync)
		// internal.POST("/webhook", webhookController.Handle)
	}
}
