package middleware

import (
	"fmt"
	"net/http"

	"go-rbac-api/config"
	"github.com/gin-gonic/gin"
)

// Authorize checks if the user has permission for the specified resource and action
func Authorize(obj string, act string) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Get user and tenant from context (set by AuthMiddleware)
		username, _ := c.Get("username")
		tenantName, _ := c.Get("tenant_name")

		// Casbin Enforce: (sub, dom, obj, act)
		sub := username.(string)
		dom := tenantName.(string)

		// Check permission
		allowed, err := config.Enforcer.Enforce(sub, dom, obj, act)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error occurred during authorization"})
			c.Abort()
			return
		}

		if !allowed {
			c.JSON(http.StatusForbidden, gin.H{
				"error": fmt.Sprintf("Access denied: User %s in tenant %s cannot %s on %s", sub, dom, act, obj),
			})
			c.Abort()
			return
		}

		c.Next()
	}
}
