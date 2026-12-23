package routes

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	adminhandler "github.com/Wei-Shaw/sub2api/internal/handler/admin"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type adminRouteUserService struct{ service.AdminService }

func (adminRouteUserService) GetUser(_ context.Context, id int64) (*service.User, error) {
	return &service.User{ID: id, Role: service.RoleUser}, nil
}

func superAdminTestRouter(id int64, role, authMethod string) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	h := &handler.Handlers{Admin: &handler.AdminHandlers{
		Account: &adminhandler.AccountHandler{},
		User:    adminhandler.NewUserHandler(adminRouteUserService{}, nil, nil, nil, nil, nil, nil),
	}}
	auth := middleware.AdminAuthMiddleware(func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: id})
		c.Set(string(middleware.ContextKeyUserRole), role)
		c.Set("auth_method", authMethod)
		c.Next()
	})
	audit := middleware.AuditLogMiddleware(func(c *gin.Context) { c.Next() })
	stepUp := middleware.StepUpAuthMiddleware(func(c *gin.Context) { c.AbortWithStatus(http.StatusPreconditionRequired) })
	RegisterAdminRoutes(router.Group("/api/v1"), h, auth, audit, stepUp, nil, nil)
	return router
}

func TestAccountManagementRequiresOwnerSession(t *testing.T) {
	const defaults = "/api/v1/admin/accounts/antigravity/default-model-mapping"
	for _, tc := range []struct {
		name   string
		id     int64
		role   string
		method string
		want   int
	}{
		{"owner", 1, service.RoleAdmin, service.AuditAuthMethodJWT, http.StatusOK},
		{"other admin", 2, service.RoleAdmin, service.AuditAuthMethodJWT, http.StatusForbidden},
		{"not an admin", 1, service.RoleUser, service.AuditAuthMethodJWT, http.StatusForbidden},
		{"key attributed to owner", 1, service.RoleAdmin, service.AuditAuthMethodAdminAPIKey, http.StatusForbidden},
		{"MCP access token", 1, service.RoleAdmin, service.AuditAuthMethodMCPOAuth, http.StatusForbidden},
		{"unknown method", 1, service.RoleAdmin, "", http.StatusForbidden},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			superAdminTestRouter(tc.id, tc.role, tc.method).ServeHTTP(w, httptest.NewRequest(http.MethodGet, defaults, nil))
			require.Equal(t, tc.want, w.Code)
			require.NotContains(t, w.Body.String(), "super_admin")
		})
	}

	// 账号导出仍然要求二次验证。
	w := httptest.NewRecorder()
	superAdminTestRouter(1, service.RoleAdmin, service.AuditAuthMethodJWT).ServeHTTP(w,
		httptest.NewRequest(http.MethodGet, "/api/v1/admin/accounts/data", nil))
	require.Equal(t, http.StatusPreconditionRequired, w.Code)
}

func TestAccountManagementRoutesRejectOrdinaryAdmins(t *testing.T) {
	router := superAdminTestRouter(2, service.RoleAdmin, service.AuditAuthMethodJWT)
	for _, tc := range []struct{ method, path string }{
		{"GET", "/accounts"},
		{"POST", "/accounts"},
		{"GET", "/accounts/data"},
		{"DELETE", "/accounts/12"},
		{"POST", "/accounts/bulk-update"},
		{"GET", "/accounts/12/scheduled-test-plans"},
		{"POST", "/scheduled-test-plans"},
		{"POST", "/openai/create-from-oauth"},
		{"POST", "/gemini/oauth/exchange-code"},
		{"POST", "/antigravity/oauth/refresh-token"},
		{"POST", "/grok/sso-to-oauth"},
		{"GET", "/cn-providers/accounts/12/balance"},
	} {
		w := httptest.NewRecorder()
		router.ServeHTTP(w, httptest.NewRequest(tc.method, "/api/v1/admin"+tc.path, nil))
		require.Equal(t, http.StatusForbidden, w.Code, tc.path)
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin/users/2", nil))
	require.Equal(t, http.StatusOK, w.Code)
}

func TestAdminRoutesHideOwnerAsUserTarget(t *testing.T) {
	for _, actorID := range []int64{1, 2} {
		router := superAdminTestRouter(actorID, service.RoleAdmin, service.AuditAuthMethodJWT)
		for _, route := range router.Routes() {
			if !strings.Contains(route.Path, "/users/:") {
				continue
			}
			path := strings.NewReplacer(":user_id", "1", ":id", "1").Replace(route.Path)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(route.Method, path, nil))
			require.Equal(t, http.StatusNotFound, w.Code, route.Method+" "+path)
			require.Contains(t, w.Body.String(), "USER_NOT_FOUND", path)
		}
		for _, path := range []string{"/users/01?include_deleted=true", "/users/+1", "/affiliates/users/0001/overview"} {
			w := httptest.NewRecorder()
			router.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/v1/admin"+path, nil))
			require.Equal(t, http.StatusNotFound, w.Code, path)
			require.Contains(t, w.Body.String(), "USER_NOT_FOUND", path)
		}
	}
}
