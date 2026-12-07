package routes

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/server/middleware"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRemotePairingLifecycle(t *testing.T) {
	gin.SetMode(gin.TestMode)
	remoteHub = &remoteStore{computers: map[string]*remoteComputer{}, pairings: map[string]*remotePairingState{}, tokens: map[string]remoteTokenRef{}}
	t.Cleanup(func() {
		remoteHub = &remoteStore{computers: map[string]*remoteComputer{}, pairings: map[string]*remotePairingState{}, tokens: map[string]remoteTokenRef{}}
	})

	router := gin.New()
	auth := middleware.JWTAuthMiddleware(func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 7})
		c.Next()
	})
	RegisterRemoteRoutes(router, router.Group("/api/v1"), auth)

	page := httptest.NewRecorder()
	router.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/remote", nil))
	require.Equal(t, http.StatusOK, page.Code)
	assert.Contains(t, page.Body.String(), "jokerDeck 手机遥控")
	assert.Contains(t, page.Body.String(), "/remote/app.js")

	call := func(method, path string, body any) (int, gin.H) {
		var reader *bytes.Reader
		if body == nil {
			reader = bytes.NewReader(nil)
		} else {
			encoded, err := json.Marshal(body)
			require.NoError(t, err)
			reader = bytes.NewReader(encoded)
		}
		request := httptest.NewRequest(method, path, reader)
		request.Header.Set("Content-Type", "application/json")
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
		var payload gin.H
		require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &payload))
		return recorder.Code, payload
	}
	data := func(payload gin.H) gin.H {
		value, ok := payload["data"].(map[string]any)
		require.True(t, ok, "response has data: %s", payload)
		return value
	}

	status, _ := call(http.MethodPost, "/api/v1/remote/device/register", gin.H{
		"computer_id": "computer-1", "name": "测试电脑", "platform": "windows",
	})
	require.Equal(t, http.StatusOK, status)

	status, payload := call(http.MethodPost, "/api/v1/remote/device/lifecycle", gin.H{"computer_id": "computer-1", "enabled": true})
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, true, data(payload)["enabled"])

	status, payload = call(http.MethodPost, "/api/v1/remote/pair/start", gin.H{"computer_id": "computer-1", "computer_name": "测试电脑"})
	require.Equal(t, http.StatusOK, status)
	code, ok := data(payload)["code"].(string)
	require.True(t, ok)
	require.Len(t, code, remoteCodeLength)
	assert.Contains(t, data(payload)["url"], "/remote#pair="+code)

	status, payload = call(http.MethodPost, "/api/v1/remote/pair/claim", gin.H{"code": code, "phone_name": "Pixel"})
	require.Equal(t, http.StatusOK, status)
	phoneID, ok := data(payload)["phone_id"].(string)
	require.True(t, ok)

	status, payload = call(http.MethodGet, "/api/v1/remote/pair/status?code="+code, nil)
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, "pending", data(payload)["status"])

	status, payload = call(http.MethodGet, "/api/v1/remote/device/lifecycle?computer_id=computer-1", nil)
	require.Equal(t, http.StatusOK, status)
	approvals, ok := data(payload)["approvals"].([]any)
	require.True(t, ok)
	require.Len(t, approvals, 1)

	status, _ = call(http.MethodPost, "/api/v1/remote/pair/approve", gin.H{"computer_id": "computer-1", "phone_id": phoneID, "allow": true})
	require.Equal(t, http.StatusOK, status)

	status, payload = call(http.MethodGet, "/api/v1/remote/pair/status?code="+code, nil)
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, "approved", data(payload)["status"])
	phoneToken, ok := data(payload)["phone_token"].(string)
	require.True(t, ok)
	require.NotEmpty(t, phoneToken)

	status, payload = call(http.MethodGet, "/api/v1/remote/device/lifecycle?computer_id=computer-1", nil)
	require.Equal(t, http.StatusOK, status)
	phones, ok := data(payload)["phones"].([]any)
	require.True(t, ok)
	require.Len(t, phones, 1)

	status, payload = call(http.MethodPost, "/api/v1/remote/command", gin.H{
		"computer_id": "computer-1", "phone_token": phoneToken, "action": "launch", "product": "codex",
	})
	require.Equal(t, http.StatusOK, status)
	commandID, ok := data(payload)["command_id"].(string)
	require.True(t, ok)

	status, payload = call(http.MethodGet, "/api/v1/remote/device/lifecycle?computer_id=computer-1&commands=1", nil)
	require.Equal(t, http.StatusOK, status)
	commands, ok := data(payload)["commands"].([]any)
	require.True(t, ok)
	require.Len(t, commands, 1)

	status, _ = call(http.MethodPost, "/api/v1/remote/device/results", gin.H{
		"computer_id": "computer-1",
		"results":     []gin.H{{"id": commandID, "status": "done", "message": "已启动 Codex"}},
	})
	require.Equal(t, http.StatusOK, status)

	status, payload = call(http.MethodGet, "/api/v1/remote/command/status?id="+commandID+"&phone_token="+phoneToken, nil)
	require.Equal(t, http.StatusOK, status)
	assert.Equal(t, "done", data(payload)["status"])
	assert.Equal(t, "已启动 Codex", data(payload)["message"])
}

func TestRemotePairingRejectsExpiredAndUnknownCodes(t *testing.T) {
	gin.SetMode(gin.TestMode)
	remoteHub = &remoteStore{computers: map[string]*remoteComputer{}, pairings: map[string]*remotePairingState{}, tokens: map[string]remoteTokenRef{}}
	defer func() {
		remoteHub = &remoteStore{computers: map[string]*remoteComputer{}, pairings: map[string]*remotePairingState{}, tokens: map[string]remoteTokenRef{}}
	}()

	router := gin.New()
	auth := middleware.JWTAuthMiddleware(func(c *gin.Context) {
		c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 8})
		c.Next()
	})
	RegisterRemoteRoutes(router, router.Group("/api/v1"), auth)

	request := httptest.NewRequest(http.MethodPost, "/api/v1/remote/pair/claim", bytes.NewReader([]byte(`{"code":"ZZZZZZZZ"}`)))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	router.ServeHTTP(recorder, request)
	assert.Equal(t, http.StatusNotFound, recorder.Code)
}
