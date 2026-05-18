package middleware

import (
	"net/http"

	"boilerplate-go-rest/app/helpers"

	"github.com/casbin/casbin/v2"
	"github.com/gin-gonic/gin"
)

// CasbinMiddleware handles role-based access control using Casbin
func CasbinMiddleware(enforcer *casbin.Enforcer) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("user_role")
		if !exists {
			helpers.ResponseError(c, http.StatusUnauthorized, "Unauthorized")
			c.Abort()
			return
		}

		role, ok := userRole.(string)
		if !ok {
			helpers.ResponseError(c, http.StatusUnauthorized, "Unauthorized")
			c.Abort()
			return
		}

		allowed, err := enforcer.Enforce(role, c.Request.URL.Path, c.Request.Method)
		if err != nil {
			helpers.ResponseError(c, http.StatusInternalServerError, "Internal Server Error")
			c.Abort()
			return
		}

		if !allowed {
			helpers.ResponseError(c, http.StatusForbidden, "Forbidden")
			c.Abort()
			return
		}

		c.Next()
	}
}
