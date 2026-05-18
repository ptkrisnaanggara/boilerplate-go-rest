package bootstrap

import (
	"context"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"boilerplate-go-rest/app/logger"
	"boilerplate-go-rest/app/middleware"
	"boilerplate-go-rest/cmd"
	"boilerplate-go-rest/config"
	"boilerplate-go-rest/docs"
	"boilerplate-go-rest/facades"
	"boilerplate-go-rest/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/urfave/cli/v2"
)

func Init() {
	// Load .env file (non-fatal if missing)
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found, using system environment variables")
	}

	// Load and validate configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	// Initialize structured logger
	logger.Init(cfg.App.Env, cfg.App.Name)
	slog.Info("Configuration loaded successfully",
		slog.String("env", cfg.App.Env),
		slog.String("version", cfg.App.Version),
	)

	// CLI mode
	cliApp := &cli.App{
		Name:  cfg.App.Name,
		Usage: "CLI tool for managing the application",
		Commands: []*cli.Command{
			cmd.MakeMigrationCommand,
			cmd.MigrationCommand,
			cmd.RollbackCommand,
			cmd.MigrateAllCommand,
			cmd.RollbackAllCommand,
			cmd.RollbackBatchCommand,
			cmd.MigrateFreshCommand,
			cmd.MakeSeederCommand,
			cmd.DBSeedCommand,
			cmd.RollbackSeederCommand,
		},
	}

	if len(os.Args) > 1 {
		facades.ConnectDB(cfg)
		defer facades.CloseDB()
		facades.ConnectRedis(cfg)
		defer facades.CloseRedis()

		if err := cliApp.Run(os.Args); err != nil {
			log.Fatal(err)
		}
		return
	}

	// Web server mode
	facades.ConnectDB(cfg)
	defer facades.CloseDB()
	facades.ConnectRedis(cfg)
	defer facades.CloseRedis()

	router := setupRouter(cfg)
	startServer(cfg, router)
}

func setupRouter(cfg *config.Config) *gin.Engine {
	// Set Gin mode based on environment
	if cfg.IsProduction() {
		gin.SetMode(gin.ReleaseMode)
	}

	router := gin.New() // Use gin.New() instead of gin.Default() for custom middleware

	// ==============================
	// Global Middleware Stack (order matters)
	// ==============================
	router.Use(middleware.RecoveryMiddleware())    // 1. Panic recovery (must be first)
	router.Use(middleware.RequestIDMiddleware())   // 2. Request ID for tracing
	router.Use(middleware.SecureHeadersMiddleware()) // 3. Security headers
	router.Use(middleware.LoggerMiddleware())      // 4. Structured request logging
	router.Use(middleware.ErrorHandlerMiddleware()) // 5. Centralized error handling

	// CORS
	router.Use(cors.New(cors.Config{
		AllowOrigins:     cfg.CORS.AllowedOrigins,
		AllowMethods:     cfg.CORS.AllowedMethods,
		AllowHeaders:     cfg.CORS.AllowedHeaders,
		ExposeHeaders:    cfg.CORS.ExposedHeaders,
		AllowCredentials: cfg.CORS.AllowCredentials,
		MaxAge:           cfg.CORS.MaxAge,
	}))

	// Rate limiter
	router.Use(middleware.RateLimiterMiddleware(cfg.RateLimit))

	// Body size limit (10MB default)
	router.Use(middleware.BodySizeLimitMiddleware(10 << 20))

	// Register application routes
	routes.RegisterRoutes(router, cfg)

	// Swagger
	setupSwagger(router, cfg)

	return router
}

func setupSwagger(router *gin.Engine, cfg *config.Config) {
	var swaggerHost string
	if cfg.Server.Scheme == "http" {
		swaggerHost = fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	} else {
		swaggerHost = cfg.Server.Host
	}

	docs.SwaggerInfo.Title = cfg.App.Name
	docs.SwaggerInfo.Description = cfg.App.Description
	docs.SwaggerInfo.Version = cfg.App.Version
	docs.SwaggerInfo.Host = swaggerHost
	docs.SwaggerInfo.BasePath = "/"
	docs.SwaggerInfo.Schemes = []string{cfg.Server.Scheme}

	router.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}

// startServer starts the HTTP server with graceful shutdown
func startServer(cfg *config.Config, router *gin.Engine) {
	srv := &http.Server{
		Addr:         cfg.Server.ListenAddr(),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
		IdleTimeout:  cfg.Server.IdleTimeout,
	}

	// Start server in a goroutine
	go func() {
		slog.Info("Server starting",
			slog.String("addr", cfg.Server.ListenAddr()),
			slog.String("env", cfg.App.Env),
		)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			slog.Error("Server failed to start", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	slog.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		slog.Error("Server forced to shutdown", slog.String("error", err.Error()))
		os.Exit(1)
	}

	slog.Info("Server exited gracefully")
}
