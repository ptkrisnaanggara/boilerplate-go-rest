package facades

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"boilerplate-go-rest/config"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var (
	DB    *gorm.DB
	SqlDB *sql.DB
	dbOnce sync.Once
)

// ConnectDB initializes the GORM DB connection using singleton pattern.
func ConnectDB(cfg *config.Config) *gorm.DB {
	dbOnce.Do(func() {
		dsn := cfg.Database.DSN()
		var err error

		gormLogger := logger.New(
			slog.NewLogLogger(slog.Default().Handler(), slog.LevelWarn),
			logger.Config{
				SlowThreshold:             500 * time.Millisecond,
				LogLevel:                  getGormLogLevel(cfg.App.Env),
				Colorful:                  !cfg.IsProduction(),
				IgnoreRecordNotFoundError: true,
			},
		)

		DB, err = gorm.Open(postgres.Open(dsn), &gorm.Config{
			Logger:      gormLogger,
			PrepareStmt: true,
		})
		if err != nil {
			slog.Error("Failed to connect to database", slog.String("error", err.Error()))
			panic(fmt.Sprintf("Failed to connect to database: %v", err))
		}

		SqlDB, err = DB.DB()
		if err != nil {
			slog.Error("Failed to get SQL DB object", slog.String("error", err.Error()))
			panic(fmt.Sprintf("Failed to get SQL DB object: %v", err))
		}

		// Configure connection pool
		SqlDB.SetMaxIdleConns(cfg.Database.MaxIdleConns)
		SqlDB.SetMaxOpenConns(cfg.Database.MaxOpenConns)
		SqlDB.SetConnMaxLifetime(cfg.Database.ConnMaxLifetime)
		SqlDB.SetConnMaxIdleTime(cfg.Database.ConnMaxIdleTime)

		// Verify connection
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := SqlDB.PingContext(ctx); err != nil {
			slog.Error("Failed to ping database", slog.String("error", err.Error()))
			panic(fmt.Sprintf("Failed to ping database: %v", err))
		}

		slog.Info("PostgreSQL connection established",
			slog.String("host", cfg.Database.Host),
			slog.String("database", cfg.Database.Name),
			slog.Int("max_open_conns", cfg.Database.MaxOpenConns),
		)
	})

	return DB
}

// CloseDB closes the database connection gracefully.
func CloseDB() {
	if SqlDB != nil {
		if err := SqlDB.Close(); err != nil {
			slog.Error("Error closing DB connection", slog.String("error", err.Error()))
		} else {
			slog.Info("Database connection closed")
		}
	}
}

func getGormLogLevel(env string) logger.LogLevel {
	switch env {
	case "production":
		return logger.Error
	case "development":
		return logger.Warn
	default:
		return logger.Warn
	}
}
