package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"boilerplate-go-rest/app/helpers"
	"boilerplate-go-rest/facades"

	"github.com/gin-gonic/gin"
)

// rateLimitSkipPaths are exempt from rate limiting (probes, infra checks).
var rateLimitSkipPaths = map[string]bool{
	"/":       true,
	"/health": true,
}

// RateLimiterMiddleware provides rate limiting using Redis
func RateLimiterMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		if rateLimitSkipPaths[c.FullPath()] {
			c.Next()
			return
		}

		if facades.RedisClient == nil {
			c.Next()
			return
		}

		ctx := context.Background()
		key := fmt.Sprintf("rate_limit:%s", c.ClientIP())

		val, err := facades.RedisClient.Get(ctx, key).Int()
		if err != nil && err.Error() != "redis: nil" {
			c.Next()
			return
		}

		limit := helpers.GetEnvInt("RATE_LIMIT_REQUESTS", 100)

		if val >= limit {
			helpers.ResponseError(c, http.StatusTooManyRequests, "RATE_LIMIT_EXCEEDED")
			c.Abort()
			return
		}

		duration, _ := time.ParseDuration(helpers.GetEnv("RATE_LIMIT_DURATION", "1m"))
		if val == 0 {
			facades.RedisClient.SetEx(ctx, key, 1, duration)
		} else {
			facades.RedisClient.Incr(ctx, key)
		}

		c.Next()
	}
}
