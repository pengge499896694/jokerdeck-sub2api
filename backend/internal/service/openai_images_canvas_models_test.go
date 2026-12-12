//go:build unit

package service

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestParseOpenAIImagesCanvasModels(t *testing.T) {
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
	service := &OpenAIGatewayService{}
	for _, model := range models {
		t.Run(model, func(t *testing.T) {
			body, err := json.Marshal(map[string]any{"model": model, "prompt": "test", "n": 1, "size": "1024x1024"})
			require.NoError(t, err)
			ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
			ctx.Request = httptest.NewRequest(http.MethodPost, "/v1/images/generations", nil)
			ctx.Request.Header.Set("Content-Type", "application/json")
			request, err := service.ParseOpenAIImagesRequest(ctx, body)
			require.NoError(t, err)
			require.Equal(t, model, request.Model)
			require.JSONEq(t, string(body), string(request.Body))
			if isGeminiCompatibleImageModel(model) {
				require.Equal(t, OpenAIImagesCapabilityAPIKey, request.RequiredCapability)
			}
		})
	}
	for _, model := range []string{"[AS专线] gemini-3-pro", "gemini-3-flash", "unknown"} {
		require.Error(t, validateCompatibleImagesModel(model))
	}
}

func TestCompatibleImagesForwardCanvasAliases(t *testing.T) {
	for _, model := range []string{"[AS专线] gemini-3.1-flash-image", "[AS专线] nano-banana-2.1", "[超分] gpt-image-2", "nano-banana-2"} {
		t.Run(model, func(t *testing.T) {
			target := openAIImageModelID(model)
			body, err := json.Marshal(map[string]any{"model": model, "prompt": "test", "custom_field": "preserved"})
			require.NoError(t, err)
			ctx, _ := gin.CreateTestContext(httptest.NewRecorder())
			ctx.Request = httptest.NewRequest(http.MethodPost, "/v1/images/generations", nil)
			ctx.Request.Header.Set("Content-Type", "application/json")
			upstream := &httpUpstreamRecorder{resp: &http.Response{StatusCode: http.StatusOK, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"data":[{"b64_json":"aW1hZ2U="}]}`))}}
			svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
			parsed, err := svc.ParseOpenAIImagesRequest(ctx, body)
			require.NoError(t, err)
			account := &Account{ID: 1, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Credentials: map[string]any{"api_key": "test", "base_url": "https://provider.example/v1", "model_mapping": map[string]any{model: target}}}
			result, err := svc.ForwardImages(ctx.Request.Context(), ctx, account, body, parsed, "")
			require.NoError(t, err)
			require.Equal(t, model, result.Model)
			require.Equal(t, target, result.UpstreamModel)
			var forwarded map[string]any
			require.NoError(t, json.Unmarshal(upstream.lastBody, &forwarded))
			require.Equal(t, target, forwarded["model"])
			require.Equal(t, "preserved", forwarded["custom_field"])
		})
	}
}
