package routes

import (
	"boilerplate-go-rest/app/controllers"
	"boilerplate-go-rest/app/middleware"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(route *gin.Engine) {
	// Global middleware
	route.Use(middleware.LoggerMiddleware())
	route.Use(middleware.RateLimiterMiddleware())

	// Public routes
	route.GET("", (&controllers.Controller{}).HelloWorld)
	route.GET("/health", (&controllers.Controller{}).HealthCheck)

	// API v1 routes
	v1 := route.Group("/api/v1")
	v1.Use(middleware.ApiKeyMiddleware())
	v1.Use(middleware.RequiredHeadersMiddleware())
	{
		// ============================================
		// PUBLIC ROUTES
		// ============================================
		// Add your public routes here
		// Example:
		// auth := v1.Group("/auth")
		// {
		// 	auth.POST("/login", authController.Login)
		// 	auth.POST("/register", authController.Register)
		// }

		// ============================================
		// PROTECTED ROUTES (Require Authentication)
		// ============================================
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware())
		{
			// Example protected route
			protected.GET("/profile", (&controllers.Controller{}).Profile)

			// Add your protected routes here
			// Example:
			// users := protected.Group("/users")
			// {
			// 	users.GET("", userController.List)
			// 	users.GET("/:id", userController.Show)
			// }
		}
	}

	// ============================================
	// INTERNAL ROUTES (API Key + Required Headers)
	// ============================================
	internal := route.Group("/internal")
	internal.Use(middleware.ApiKeyMiddleware())
	internal.Use(middleware.RequiredHeadersMiddleware())
	{
		// Add your internal/service-to-service routes here
		// Example:
		// internal.POST("/sync", syncController.Sync)
	}
}
