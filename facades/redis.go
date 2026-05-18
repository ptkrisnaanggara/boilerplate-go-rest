package facades

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"boilerplate-go-rest/config"

	"github.com/redis/go-redis/v9"
)

var (
	RedisClient *redis.Client
	redisOnce   sync.Once
)

// ConnectRedis initializes the Redis connection using singleton pattern.
func ConnectRedis(cfg *config.Config) *redis.Client {
	redisOnce.Do(func() {
		RedisClient = redis.NewClient(&redis.Options{
			Addr:         cfg.Redis.Addr(),
			Password:     cfg.Redis.Password,
			DB:           cfg.Redis.DB,
			DialTimeout:  cfg.Redis.DialTimeout,
			ReadTimeout:  cfg.Redis.ReadTimeout,
			WriteTimeout: cfg.Redis.WriteTimeout,
			PoolSize:     cfg.Redis.PoolSize,
		})

		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		if err := RedisClient.Ping(ctx).Err(); err != nil {
			slog.Warn("Failed to connect to Redis (non-fatal)",
				slog.String("error", err.Error()),
				slog.String("addr", cfg.Redis.Addr()),
			)
			// Don't panic - Redis is optional for some features
		} else {
			info, _ := RedisClient.Info(ctx, "server").Result()
			_ = info
			slog.Info("Redis connection established",
				slog.String("addr", cfg.Redis.Addr()),
				slog.Int("pool_size", cfg.Redis.PoolSize),
			)
		}
	})

	return RedisClient
}

// CloseRedis closes the Redis connection gracefully.
func CloseRedis() {
	if RedisClient != nil {
		if err := RedisClient.Close(); err != nil {
			slog.Error("Error closing Redis connection", slog.String("error", err.Error()))
		} else {
			slog.Info("Redis connection closed")
		}
	}
}

// RedisHealthCheck pings Redis and returns an error if unhealthy
func RedisHealthCheck(ctx context.Context) error {
	if RedisClient == nil {
		return fmt.Errorf("redis client not initialized")
	}
	return RedisClient.Ping(ctx).Err()
}
