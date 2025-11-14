package api

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/Sorkai/apms/internal/auth"
	"github.com/Sorkai/apms/pkg/utils"
)

// AuthMiddleware validates JWT tokens and exposes claims to downstream handlers.
func AuthMiddleware(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" || !strings.HasPrefix(strings.ToLower(header), "bearer ") {
			utils.JSONError(c, http.StatusUnauthorized, "missing token")
			c.Abort()
			return
		}
		token := strings.TrimSpace(header[7:])
		claims, err := auth.ParseToken(secret, token)
		if err != nil {
			utils.JSONError(c, http.StatusUnauthorized, "invalid token")
			c.Abort()
			return
		}
		c.Set("user_id", claims.UserID)
		c.Set("org_id", claims.OrgID)
		c.Set("role", claims.Role)
		c.Set("user_role", claims.UserRole)
		c.Next()
	}
}
