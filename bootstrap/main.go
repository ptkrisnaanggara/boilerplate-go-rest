package bootstrap

import (
	"fmt"
	"log"
	"os"

	"boilerplate-go-rest/app/helpers"
	"boilerplate-go-rest/cmd"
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
	err := godotenv.Load()
	if err != nil {
		log.Println("Warning: .env file not found")
	}

	// Route all standard logs (log.Printf, etc.) to ElasticSearch
	helpers.InitElasticLogger()

	app := &cli.App{
		Name:  "Go API Boilerplate",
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

	// CLI mode: run commands and exit
	if len(os.Args) > 1 {
		facades.ConnectDB()
		defer facades.CloseDB()
		facades.ConnectRedis()
		defer facades.CloseRedis()

		if err := app.Run(os.Args); err != nil {
			log.Fatal(err)
		}
		return
	}

	// Web server mode: initialize database and start server
	facades.ConnectDB()
	defer facades.CloseDB()
	facades.ConnectRedis()
	defer facades.CloseRedis()

	r := gin.Default()
	r = Router()

	appHost := helpers.GetEnv("APP_HOST", "localhost")
	appPort := helpers.GetEnv("APP_PORT", "8080")
	fmt.Printf("Server is running on %s:%s\n", appHost, appPort)
	r.Run(":" + appPort)
}

func Router() *gin.Engine {
	route := gin.Default()

	// CORS configuration
	allowedOrigins := helpers.GetEnv("CORS_ALLOWED_ORIGINS", "*")
	route.Use(cors.New(cors.Config{
		AllowOrigins:     []string{allowedOrigins},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
		AllowHeaders:     []string{"*"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Register routes
	routes.RegisterRoutes(route)

	// Swagger configuration
	appName := helpers.GetEnv("APP_NAME", "Go API Boilerplate")
	appVersion := helpers.GetEnv("APP_VERSION", "1.0.0")
	appHost := helpers.GetEnv("APP_HOST", "localhost")
	appPort := helpers.GetEnv("APP_PORT", "8080")
	appScheme := helpers.GetEnv("APP_SCHEME", "http")
	appDescription := helpers.GetEnv("APP_DESCRIPTION", "Clean architecture Go API boilerplate")

	var swaggerHost string
	if appScheme == "http" {
		swaggerHost = fmt.Sprintf("%s:%s", appHost, appPort)
	} else {
		swaggerHost = appHost
	}

	docs.SwaggerInfo.Title = appName
	docs.SwaggerInfo.Description = appDescription
	docs.SwaggerInfo.Version = appVersion
	docs.SwaggerInfo.Host = swaggerHost
	docs.SwaggerInfo.BasePath = "/"
	docs.SwaggerInfo.Schemes = []string{appScheme}

	route.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return route
}
