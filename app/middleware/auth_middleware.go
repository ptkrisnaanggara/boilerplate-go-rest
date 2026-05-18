package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"boilerplate-go-rest/app/apperror"
	"boilerplate-go-rest/app/logger"
	"boilerplate-go-rest/config"
	"boilerplate-go-rest/facades"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// AuthMiddleware validates JWT tokens and adds user info to context
func AuthMiddleware(cfg config.JWTConfig) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.Abort()
			respondError(c, apperror.Unauthorized("Authorization header is required"))
			return
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.Abort()
			respondError(c, apperror.Unauthorized("Invalid authorization format. Use: Bearer <token>"))
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")
		if tokenString == "" {
			c.Abort()
			respondError(c, apperror.Unauthorized("Token is required"))
			return
		}

		// Check if token is blacklisted
		if isTokenBlacklisted(c.Request.Context(), tokenString) {
			c.Abort()
			respondError(c, apperror.Unauthorized("Token has been revoked"))
			return
		}

		// Parse and validate token
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, apperror.Unauthorized("Invalid token signing method")
			}
			return []byte(cfg.Secret), nil
		})

		if err != nil || !token.Valid {
			c.Abort()
			respondError(c, apperror.Unauthorized("Invalid or expired token"))
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.Abort()
			respondError(c, apperror.Unauthorized("Invalid token claims"))
			return
		}

		// Validate expiration
		if exp, ok := claims["exp"].(float64); ok {
			if time.Now().Unix() > int64(exp) {
				c.Abort()
				respondError(c, apperror.Unauthorized("Token has expired"))
				return
			}
		}

		// Validate issuer
		if iss, ok := claims["iss"].(string); ok {
			if iss != cfg.Issuer {
				c.Abort()
				respondError(c, apperror.Unauthorized("Invalid token issuer"))
				return
			}
		}

		// Extract user info
		if userID, ok := claims["user_id"].(float64); ok {
			c.Set("user_id", uint(userID))
			ctx := context.WithValue(c.Request.Context(), logger.UserIDKey, uint(userID))
			c.Request = c.Request.WithContext(ctx)
		}
		if userUID, ok := claims["user_uid"].(string); ok {
			c.Set("user_uid", userUID)
		}
		if role, ok := claims["role"].(string); ok {
			c.Set("user_role", role)
		}

		c.Set("token", tokenString)
		c.Next()
	}
}

// isTokenBlacklisted checks if a token has been revoked via Redis
func isTokenBlacklisted(ctx context.Context, token string) bool {
	if facades.RedisClient == nil {
		return false
	}

	exists, err := facades.RedisClient.Exists(ctx, "blacklist:"+token).Result()
	if err != nil {
		logger.Warn(ctx, "Failed to check token blacklist",
			slog.String("error", err.Error()),
		)
		return false
	}
	return exists > 0
}

// GetUserID retrieves user_id from context
func GetUserID(c *gin.Context) uint {
	if userID, exists := c.Get("user_id"); exists {
		if id, ok := userID.(uint); ok {
			return id
		}
	}
	return 0
}

// GetUserUID retrieves user_uid from context
func GetUserUID(c *gin.Context) string {
	if userUID, exists := c.Get("user_uid"); exists {
		if uid, ok := userUID.(string); ok {
			return uid
		}
	}
	return ""
}

// GetUserRole retrieves user_role from context
func GetUserRole(c *gin.Context) string {
	if role, exists := c.Get("user_role"); exists {
		if r, ok := role.(string); ok {
			return r
		}
	}
	return ""
}

// RequireRole creates a middleware that requires a specific role
func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole := GetUserRole(c)
		if userRole == "" {
			c.Abort()
			respondError(c, apperror.Forbidden("No role assigned"))
			return
		}

		for _, role := range roles {
			if userRole == role {
				c.Next()
				return
			}
		}

		c.Abort()
		respondError(c, apperror.Forbidden("Insufficient permissions"))
	}
}

// BlacklistToken adds a token to the Redis blacklist
func BlacklistToken(ctx context.Context, token string, expiry time.Duration) error {
	if facades.RedisClient == nil {
		return nil
	}
	return facades.RedisClient.SetEx(ctx, "blacklist:"+token, "1", expiry).Err()
}

// HandleLogout blacklists the current token
func HandleLogout(c *gin.Context, cfg config.JWTConfig) error {
	token, exists := c.Get("token")
	if !exists {
		return apperror.BadRequest("No token found")
	}

	tokenStr, ok := token.(string)
	if !ok {
		return apperror.Internal("Invalid token type in context")
	}

	return BlacklistToken(c.Request.Context(), tokenStr, cfg.AccessTokenExpiry)
}

// CasbinMiddleware handles role-based access control using Casbin
func CasbinMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := GetUserRole(c)
		if role == "" {
			c.Abort()
			respondError(c, apperror.Forbidden("No role assigned"))
			return
		}
		// TODO: integrate with casbin enforcer when policy is loaded
		c.Next()
	}
}

// respondUnauthorized is a helper for 401 responses
func respondUnauthorized(c *gin.Context, message string) {
	c.JSON(http.StatusUnauthorized, ErrorResponse{
		Status:  http.StatusUnauthorized,
		Code:    string(apperror.CodeUnauthorized),
		Message: message,
	})
}
