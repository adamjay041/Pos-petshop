package http

import (
	"context"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/petshot/pos-backend/internal/domain"
)

func AuthMiddleware(tokenSvc domain.TokenService) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if !strings.HasPrefix(header, "Bearer ") {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token tidak ada", "code": "UNAUTHORIZED"})
			return
		}
		claims, err := tokenSvc.VerifyAccess(strings.TrimPrefix(header, "Bearer "))
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "Token tidak valid", "code": "UNAUTHORIZED"})
			return
		}
		// Inject claims ke request context — repository membaca tenant_id dari sini
		ctx := c.Request.Context()
		ctx = context.WithValue(ctx, domain.TenantIDKey, claims.TenantID)
		ctx = context.WithValue(ctx, domain.UserIDKey, claims.UserID)
		ctx = context.WithValue(ctx, domain.RoleKey, claims.Role)
		c.Request = c.Request.WithContext(ctx)
		c.Next()
	}
}

func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		role := domain.RoleFromCtx(c.Request.Context())
		for _, r := range roles {
			if role == r {
				c.Next()
				return
			}
		}
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "Tidak punya akses", "code": "FORBIDDEN"})
	}
}
