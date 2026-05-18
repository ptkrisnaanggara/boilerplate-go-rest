package middleware

import (
	"net/http"
	"strings"
	"time"

	"boilerplate-go-rest/app/casts"
	"boilerplate-go-rest/app/helpers"
	"boilerplate-go-rest/app/services"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware validates JWT tokens and adds user info to context
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		tokenString, shouldReturn := checkTokenExist(c)
		if shouldReturn {
			return
		}

		if !strings.HasPrefix(tokenString, "Bearer ") {
			helpers.ResponseError(c, http.StatusUnauthorized, "TOKEN_NOT_VALID")
			c.Abort()
			return
		}

		tokenString = strings.TrimPrefix(tokenString, "Bearer ")

		token, err := services.ValidateToken(tokenString)
		if err != nil || !token.Valid {
			helpers.ResponseError(c, http.StatusUnauthorized, "TOKEN_NOT_VALID")
			c.Abort()
			return
		}

		claims := casts.ParseJwtClaims(token.Claims)

		if claims.ExpiredAt < time.Now().Unix() {
			helpers.ResponseError(c, http.StatusUnauthorized, "TOKEN_EXPIRED")
			c.Abort()
			return
		}

		c.Set("user_id", claims.UserID)
		c.Set("user_uid", claims.UserUid)
		c.Next()
	}
}

func checkTokenExist(c *gin.Context) (string, bool) {
	tokenString := c.GetHeader("Authorization")
	if tokenString == "" {
		helpers.ResponseError(c, http.StatusUnauthorized, "TOKEN_IS_REQUIRED")
		c.Abort()
		return "", true
	}
	return tokenString, false
}

// GetUserID retrieves user_id from context
func GetUserID(c *gin.Context) uint {
	if userID, exists := c.Get("user_id"); exists {
		return userID.(uint)
	}
	return 0
}

// GetUserUID retrieves user_uid from context
func GetUserUID(c *gin.Context) string {
	if userUID, exists := c.Get("user_uid"); exists {
		return userUID.(string)
	}
	return ""
}
