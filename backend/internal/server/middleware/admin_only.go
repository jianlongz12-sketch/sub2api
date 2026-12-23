package middleware

import (
	"net/http"

	"github.com/Wei-Shaw/sub2api/internal/service"

	"github.com/gin-gonic/gin"
)

// SuperAdminOnly requires the owner's own login. A shared API key may be
// attributed to the first administrator, but it is not that user's session.
func SuperAdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		subject, ok := GetAuthSubjectFromContext(c)
		role, _ := GetUserRoleFromContext(c)
		user := service.User{ID: subject.UserID, Role: role}
		if !ok || !user.IsSuperAdmin() || c.GetString("auth_method") != service.AuditAuthMethodJWT {
			if c.GetString("auth_method") == service.AuditAuthMethodAdminAPIKey {
				c.Set("admin_key_denial_reason", "permission_denied")
			}
			AbortWithError(c, http.StatusForbidden, "FORBIDDEN", "Access denied")
			return
		}
		c.Next()
	}
}

// AdminOnly 管理员权限中间件
// 必须在JWTAuth中间件之后使用
func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role, ok := GetUserRoleFromContext(c)
		if !ok {
			AbortWithError(c, 401, "UNAUTHORIZED", "User not found in context")
			return
		}

		// 检查是否为管理员
		if role != service.RoleAdmin {
			AbortWithError(c, 403, "FORBIDDEN", "Admin access required")
			return
		}

		c.Next()
	}
}
