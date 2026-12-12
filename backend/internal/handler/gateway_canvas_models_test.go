package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGatewayCanvasConfiguredModels(t *testing.T) {
	gin.SetMode(gin.TestMode)
	models := []string{
		"[AS专线] gemini-3-pro-image-preview", "[AS专线] gemini-3.1-flash-image",
		"[AS专线] gemini-nano-banana-3", "[AS专线] nano-banana-2.1",
		"[专线] gemini-3-pro-image-preview", "[专线] gemini-3.1-flash-image",
		"[超分] gpt-image-2", "[超分] gpt-image-2.5-flare", "[超分] gpt-image-2.5-sunburst",
		"gemini-3-pro-image-preview", "gemini-3.1-flash-image-preview",
		"gpt-image-2", "gpt-image-2.5-flare", "gpt-image-2.5-sunburst",
		"gpt-image-2.6-flare", "gpt-image-2.6-sunburst", "nano-banana-2", "nano-banana-2.1",
	}
	mapping := make(map[string]any, len(models))
	for _, model := range models {
		mapping[model] = model
	}
	blocked := models[6:9]
	account := service.Account{ID: 30, Platform: service.PlatformOpenAI, Type: service.AccountTypeAPIKey,
		Credentials: map[string]any{"model_mapping": mapping},
		Extra:       map[string]any{service.AccountHealthBlockedModelsKey: blocked},
	}
	const groupID int64 = 30
	repo := &gatewayModelsAccountRepoStub{byGroup: map[int64][]service.Account{groupID: {account}, groupID + 1: {{ID: 31, Platform: service.PlatformOpenAI, Credentials: map[string]any{"model_mapping": map[string]any{"other-group-model": "other-group-model"}}}}}}
	h := newGatewayModelsHandlerForTest(repo)
	list := func(query string, allowlist []string) []string {
		t.Helper()
		rec := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(rec)
		ctx.Request = httptest.NewRequest(http.MethodGet, "/v1/models"+query, nil)
		ctx.Set(string(middleware2.ContextKeyAPIKey), &service.APIKey{Group: &service.Group{ID: groupID, Platform: service.PlatformOpenAI,
			ModelAllowlist: service.GroupModelAllowlist{Enabled: allowlist != nil, Models: allowlist},
		}})
		h.Models(ctx)
		require.Equal(t, http.StatusOK, rec.Code)
		var response gatewayModelsResponseForTest
		require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &response))
		return modelIDsForTest(response.Data)
	}
	require.ElementsMatch(t, append(append([]string{}, models[:6]...), models[9:]...), list("", nil))
	require.ElementsMatch(t, models, list("?include_unavailable=true", nil))
	require.ElementsMatch(t, []string{models[6], models[0]}, list("?include_unavailable=true", []string{models[6], models[0], "other-group-model"}))
	// Listing configured models must not clear isolation or poison the normal cache.
	require.Len(t, list("", nil), 15)
	for _, model := range blocked {
		require.True(t, repo.byGroup[groupID][0].IsHealthProbeModelBlocked(model))
	}
}
