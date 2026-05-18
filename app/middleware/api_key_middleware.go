package middleware

import (
	"net/http"
	"os"

	"boilerplate-go-rest/app/helpers"

	"github.com/gin-gonic/gin"
)

// ApiKeyMiddleware validates the X-API-Key header against the configured API key.
func ApiKeyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		apiKey := c.GetHeader("X-API-Key")
		if apiKey == "" {
			helpers.ResponseError(c, http.StatusUnauthorized, "X-API-Key header is required")
			c.Abort()
			return
		}

		expectedKey := os.Getenv("API_KEY")
		if expectedKey == "" {
			helpers.ResponseError(c, http.StatusInternalServerError, "API key is not configured")
			c.Abort()
			return
		}

		if apiKey != expectedKey {
			helpers.ResponseError(c, http.StatusUnauthorized, "Invalid API key")
			c.Abort()
			return
		}

		c.Next()
	}
}

// RequiredHeadersMiddleware validates that X-Correlation-Id and
// X-Transmission-Date-Time headers are present in the request.
func RequiredHeadersMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		correlationID := c.GetHeader("X-Correlation-Id")
		if correlationID == "" {
			helpers.ResponseError(c, http.StatusBadRequest, "X-Correlation-Id header is required")
			c.Abort()
			return
		}

		transmissionDateTime := c.GetHeader("X-Transmission-Date-Time")
		if transmissionDateTime == "" {
			helpers.ResponseError(c, http.StatusBadRequest, "X-Transmission-Date-Time header is required")
			c.Abort()
			return
		}

		c.Set("correlation_id", correlationID)
		c.Set("transmission_date_time", transmissionDateTime)

		c.Next()
	}
}
