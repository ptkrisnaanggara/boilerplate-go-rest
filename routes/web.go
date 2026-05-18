package routes

import (
	"boilerplate-go-rest/app/controllers"
	"boilerplate-go-rest/app/middleware"
	"boilerplate-go-rest/app/repository"
	"boilerplate-go-rest/app/services"
	"boilerplate-go-rest/config"
	"boilerplate-go-rest/facades"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(route *gin.Engine, cfg *config.Config) {
	apiKey := cfg.JWT.Secret // Use a separate API_KEY env in production

	// ============================================
	// Initialize services and controllers
	// ============================================
	userRepo := repository.NewUserRepository(facades.DB)
	userService := services.NewUserService(userRepo, cfg.JWT)
	authController := controllers.NewAuthController(userService, cfg.JWT)
	userController := controllers.NewUserController(userService)

	// ============================================
	// Public routes (no auth required)
	// ============================================
	route.GET("", (&controllers.Controller{}).HelloWorld)
	route.GET("/health", (&controllers.Controller{}).HealthCheck)

	// ============================================
	// API v1 routes
	// ============================================
	v1 := route.Group("/api/v1")
	v1.Use(middleware.ApiKeyMiddleware(apiKey))
	v1.Use(middleware.RequiredHeadersMiddleware())
	{
		// ============================================
		// AUTH ROUTES (Public - no JWT required)
		// ============================================
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authController.Register)
			auth.POST("/login", authController.Login)
			auth.POST("/refresh", authController.RefreshToken)
		}

		// ============================================
		// PROTECTED ROUTES (JWT required)
		// ============================================
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(cfg.JWT))
		{
			// Auth (authenticated)
			protectedAuth := protected.Group("/auth")
			{
				protectedAuth.GET("/me", authController.Me)
				protectedAuth.POST("/logout", authController.Logout)
				protectedAuth.POST("/change-password", authController.ChangePassword)
			}

			// Profile (shortcut)
			protected.GET("/profile", (&controllers.Controller{}).Profile)

			// Users CRUD
			users := protected.Group("/users")
			{
				users.GET("", userController.List)
				users.GET("/:id", userController.Show)
				users.PUT("/:id", userController.Update)
				users.DELETE("/:id", userController.Delete)
			}

			// Admin-only routes example
			// admin := protected.Group("/admin")
			// admin.Use(middleware.RequireRole("admin"))
			// {
			// 	admin.GET("/dashboard", adminController.Dashboard)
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
	}
}
