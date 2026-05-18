package middleware

import (
	"bytes"
	"context"
	"crypto/subtle"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"runtime/debug"
	"time"

	"boilerplate-go-rest/app/apperror"
	"boilerplate-go-rest/app/logger"
	"boilerplate-go-rest/config"
	"boilerplate-go-rest/facades"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
)

// ==============================
// Request ID Middleware
// ==============================

// RequestIDMiddleware generates or extracts a unique request ID for tracing
func RequestIDMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		requestID := c.GetHeader("X-Request-Id")
		if requestID == "" {
			requestID = uuid.New().String()
		}

		c.Set("request_id", requestID)
		c.Header("X-Request-Id", requestID)

		// Inject into context for structured logging
		ctx := context.WithValue(c.Request.Context(), logger.RequestIDKey, requestID)
		c.Request = c.Request.WithContext(ctx)

		c.Next()
	}
}

// ==============================
// Timeout Middleware
// ==============================

// TimeoutMiddleware aborts requests that exceed the configured timeout
func TimeoutMiddleware(timeout time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), timeout)
		defer cancel()

		c.Request = c.Request.WithContext(ctx)
		c.Next()

		if ctx.Err() == context.DeadlineExceeded {
			c.Abort()
			respondError(c, apperror.Timeout("Request timeout exceeded"))
		}
	}
}

// ==============================
// Recovery Middleware (Panic Recovery)
// ==============================

// RecoveryMiddleware recovers from panics and returns a proper error response
func RecoveryMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				stack := string(debug.Stack())
				logger.Error(c.Request.Context(), "Panic recovered",
					fmt.Errorf("panic: %v", r),
					slog.String("stack", stack),
				)

				c.Abort()
				respondError(c, apperror.Internal("Internal server error"))
			}
		}()
		c.Next()
	}
}

// ==============================
// Secure Headers Middleware
// ==============================

// SecureHeadersMiddleware adds security-related HTTP headers
func SecureHeadersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("X-XSS-Protection", "1; mode=block")
		c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Content-Security-Policy", "default-src 'self'")
		c.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		c.Header("Cache-Control", "no-store, no-cache, must-revalidate")
		c.Header("Pragma", "no-cache")

		c.Next()
	}
}

// ==============================
// API Key Middleware (constant-time comparison)
// ==============================

// ApiKeyMiddleware validates the X-API-Key header using constant-time comparison
func ApiKeyMiddleware(apiKey string) gin.HandlerFunc {
	return func(c *gin.Context) {
		provided := c.GetHeader("X-API-Key")
		if provided == "" {
			c.Abort()
			respondError(c, apperror.Unauthorized("X-API-Key header is required"))
			return
		}

		if apiKey == "" {
			c.Abort()
			respondError(c, apperror.Internal("API key is not configured"))
			return
		}

		// Constant-time comparison to prevent timing attacks
		if subtle.ConstantTimeCompare([]byte(provided), []byte(apiKey)) != 1 {
			c.Abort()
			respondError(c, apperror.Unauthorized("Invalid API key"))
			return
		}

		c.Next()
	}
}

// ==============================
// Required Headers Middleware
// ==============================

// RequiredHeadersMiddleware validates required correlation headers
func RequiredHeadersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		correlationID := c.GetHeader("X-Correlation-Id")
		if correlationID == "" {
			c.Abort()
			respondError(c, apperror.BadRequest("X-Correlation-Id header is required"))
			return
		}

		transmissionDateTime := c.GetHeader("X-Transmission-Date-Time")
		if transmissionDateTime == "" {
			c.Abort()
			respondError(c, apperror.BadRequest("X-Transmission-Date-Time header is required"))
			return
		}

		c.Set("correlation_id", correlationID)
		c.Set("transmission_date_time", transmissionDateTime)

		c.Next()
	}
}

// ==============================
// Logger Middleware (Structured)
// ==============================

// LoggerMiddleware logs HTTP requests with structured logging
func LoggerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()

		// Read request body for logging (only in non-production)
		var reqBody string
		if os.Getenv("APP_ENV") != "production" {
			if c.Request.Body != nil {
				bodyBytes, _ := io.ReadAll(c.Request.Body)
				c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
				reqBody = string(bodyBytes)
				if len(reqBody) > 2048 {
					reqBody = reqBody[:2048] + "...[truncated]"
				}
			}
		}

		// Process request
		c.Next()

		// Log after request
		latency := time.Since(start)
		requestID, _ := c.Get("request_id")

		logger.LogHTTPRequest(c.Request.Context(), logger.HTTPRequestLog{
			Method:     c.Request.Method,
			Path:       c.Request.URL.Path,
			StatusCode: c.Writer.Status(),
			Latency:    latency,
			ClientIP:   c.ClientIP(),
			UserAgent:  c.Request.UserAgent(),
			RequestID:  fmt.Sprintf("%v", requestID),
		})

		_ = reqBody
	}
}

// ==============================
// Rate Limiter (Sliding Window)
// ==============================

// rateLimitSkipPaths are exempt from rate limiting
var rateLimitSkipPaths = map[string]bool{
	"/":       true,
	"/health": true,
}

// RateLimiterMiddleware provides sliding window rate limiting using Redis
func RateLimiterMiddleware(cfg config.RateLimitConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !cfg.Enabled {
			c.Next()
			return
		}

		if rateLimitSkipPaths[c.FullPath()] {
			c.Next()
			return
		}

		if facades.RedisClient == nil {
			c.Next()
			return
		}

		ctx := c.Request.Context()
		key := fmt.Sprintf("ratelimit:%s:%s", c.ClientIP(), c.FullPath())
		now := time.Now()
		windowStart := now.Add(-cfg.Window)

		pipe := facades.RedisClient.Pipeline()

		// Remove old entries outside the window
		pipe.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%d", windowStart.UnixNano()))

		// Count current entries in window
		countCmd := pipe.ZCard(ctx, key)

		// Add current request
		pipe.ZAdd(ctx, key, redis.Z{
			Score:  float64(now.UnixNano()),
			Member: fmt.Sprintf("%d", now.UnixNano()),
		})

		// Set expiry on the key
		pipe.Expire(ctx, key, cfg.Window*2)

		_, err := pipe.Exec(ctx)
		if err != nil {
			// If Redis fails, allow the request (fail-open)
			logger.Warn(ctx, "Rate limiter Redis error, allowing request",
				slog.String("error", err.Error()),
			)
			c.Next()
			return
		}

		count := countCmd.Val()
		if count >= int64(cfg.Requests) {
			c.Header("Retry-After", fmt.Sprintf("%d", int(cfg.Window.Seconds())))
			c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", cfg.Requests))
			c.Header("X-RateLimit-Remaining", "0")
			c.Abort()
			respondError(c, apperror.TooManyRequests("Rate limit exceeded"))
			return
		}

		// Set rate limit headers
		remaining := int64(cfg.Requests) - count - 1
		if remaining < 0 {
			remaining = 0
		}
		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", cfg.Requests))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))

		c.Next()
	}
}

// ==============================
// Body Size Limiter
// ==============================

// BodySizeLimitMiddleware limits the request body size
func BodySizeLimitMiddleware(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.Request.ContentLength > maxBytes {
			c.Abort()
			respondError(c, apperror.BadRequest("Request body too large"))
			return
		}
		c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		c.Next()
	}
}

// ==============================
// Error Response Helper
// ==============================

// ErrorResponse is the standard error response format
type ErrorResponse struct {
	Status  int               `json:"status"`
	Code    string            `json:"code"`
	Message string            `json:"message"`
	Detail  string            `json:"detail,omitempty"`
	Fields  map[string]string `json:"fields,omitempty"`
}

func respondError(c *gin.Context, err *apperror.AppError) {
	c.JSON(err.HTTPStatus, ErrorResponse{
		Status:  err.HTTPStatus,
		Code:    string(err.Code),
		Message: err.Message,
		Detail:  err.Detail,
		Fields:  err.Fields,
	})
}

// ErrorHandlerMiddleware is a centralized error handler
func ErrorHandlerMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()

		if len(c.Errors) > 0 {
			lastErr := c.Errors.Last()
			appErr := apperror.FromError(lastErr.Err)

			if appErr.HTTPStatus >= 500 {
				logger.Error(c.Request.Context(), "Unhandled server error", appErr.Err)
			}

			if !c.Writer.Written() {
				respondError(c, appErr)
			}
		}
	}
}
