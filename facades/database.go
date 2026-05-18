package facades

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"sync"
	"time"

	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	DB    *gorm.DB
	SqlDB *sql.DB
	once  sync.Once
)

// ConnectDB initializes the GORM DB connection using singleton pattern.
func ConnectDB(envFiles ...string) *gorm.DB {
	once.Do(func() {
		loadEnv(envFiles...)
		validateEnvVars([]string{"PG_HOST", "PG_PORT", "PG_DB", "PG_USER"})

		dsn := buildDSN()
		var err error

		DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger:      newGormLogger(),
			PrepareStmt: true,
		})
		if err != nil {
			log.Fatalf("Failed to connect to the database: %v", err)
		}

		SqlDB, err = DB.DB()
		if err != nil {
			log.Fatalf("Failed to get SQL DB object: %v", err)
		}

		configureConnectionPool(SqlDB)
		log.Println("PostgreSQL database connection established successfully")
	})

	return DB
}

// CloseDB closes the database connection gracefully.
func CloseDB() {
	if SqlDB != nil {
		if err := SqlDB.Close(); err != nil {
			log.Printf("Error closing DB connection: %v", err)
		} else {
			log.Println("Database connection closed")
		}
	}
}

// ==============================
// Helpers below
// ==============================

func loadEnv(files ...string) {
	if len(files) == 0 {
		return
	}
	if err := godotenv.Load(files...); err != nil {
		log.Printf("Could not load .env files: %v", err)
	} else {
		log.Println(".env files loaded successfully")
	}
}

func validateEnvVars(required []string) {
	for _, key := range required {
		if os.Getenv(key) == "" {
			log.Fatalf("Missing required environment variable: %s", key)
		}
	}
}

func buildDSN() string {
	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s dbname=%s sslmode=disable TimeZone=UTC",
		os.Getenv("PG_HOST"),
		os.Getenv("PG_PORT"),
		os.Getenv("PG_USER"),
		os.Getenv("PG_DB"),
	)
	if pwd := os.Getenv("PG_PASSWORD"); pwd != "" {
		dsn += fmt.Sprintf(" password=%s", pwd)
	}
	return dsn
}

func configureConnectionPool(db *sql.DB) {
	db.SetMaxIdleConns(10)
	db.SetMaxOpenConns(200)
	db.SetConnMaxLifetime(15 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)
}

func newGormLogger() logger.Interface {
	return logger.New(
		log.New(os.Stdout, "\r\n", log.LstdFlags),
		logger.Config{
			SlowThreshold:             500 * time.Millisecond,
			LogLevel:                  logger.Warn,
			Colorful:                  true,
			IgnoreRecordNotFoundError: false,
		},
	)
}
