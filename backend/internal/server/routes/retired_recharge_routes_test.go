package routes

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/handler"
	"github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestRetiredRechargeRoutesReturnNotFound(t *testing.T) {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	handlers := &handler.Handlers{
		Admin:         &handler.AdminHandlers{},
		RechargeTerms: handler.NewRechargeTermsHandler(nil),
	}
	deny := func(c *gin.Context) { c.AbortWithStatus(http.StatusUnauthorized) }
	pass := func(c *gin.Context) { c.Next() }
	v1 := router.Group("/api/v1")
	RegisterUserRoutes(v1, handlers, middleware.JWTAuthMiddleware(deny), middleware.AuditLogMiddleware(pass), nil, nil)
	RegisterAdminRoutes(v1, handlers, middleware.AdminAuthMiddleware(deny), middleware.AuditLogMiddleware(pass), middleware.StepUpAuthMiddleware(pass), nil, nil)

	for _, route := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/xianyu-recharge-orders"},
		{http.MethodPost, "/api/v1/xianyu-recharge-orders"},
		{http.MethodGet, "/api/v1/admin/xianyu-recharge-orders"},
		{http.MethodGet, "/api/v1/admin/xianyu-recharge-orders/pending-count"},
		{http.MethodPost, "/api/v1/admin/xianyu-recharge-orders/1/credit"},
		{http.MethodPost, "/api/v1/admin/xianyu-recharge-orders/1/reject"},
	} {
		t.Run(route.method+route.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(route.method, route.path, nil))
			require.Equal(t, http.StatusNotFound, response.Code)
		})
	}

	// Framework channels and shared store/payment consent stay registered and protected.
	for _, route := range []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/v1/channels/available"},
		{http.MethodGet, "/api/v1/recharge-terms"},
		{http.MethodPost, "/api/v1/recharge-terms/accept"},
	} {
		t.Run(route.method+route.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(route.method, route.path, nil))
			require.Equal(t, http.StatusUnauthorized, response.Code)
		})
	}
}
