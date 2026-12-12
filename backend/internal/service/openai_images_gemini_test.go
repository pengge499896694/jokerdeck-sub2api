//go:build unit

package service

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
	"github.com/tidwall/gjson"
)

func TestGeminiImagesNativeBridge(t *testing.T) {
	gin.SetMode(gin.TestMode)
	const model = "[AS专线] gemini-nano-banana-3"
	body := []byte(`{"model":"` + model + `","prompt":"adult beach portrait","size":"3840x2160","n":1}`)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodPost, openAIImagesGenerationsEndpoint, bytes.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	upstream := &httpUpstreamRecorder{resp: &http.Response{StatusCode: 200, Header: http.Header{"Content-Type": {"application/json"}}, Body: io.NopCloser(strings.NewReader(`{"candidates":[{"content":{"parts":[{"inlineData":{"mimeType":"image/png","data":"aW1hZ2U="}}]}}],"usageMetadata":{"promptTokenCount":12,"candidatesTokenCount":100}}`))}}
	svc := &OpenAIGatewayService{cfg: &config.Config{}, httpUpstream: upstream}
	parsed, err := svc.ParseOpenAIImagesRequest(c, body)
	require.NoError(t, err)
	result, err := svc.ForwardImages(context.Background(), c, &Account{ID: 1, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Credentials: map[string]any{"base_url": "https://compatible.example", "api_key": "test-key"}, Extra: map[string]any{"gemini_native_images": true}}, body, parsed, "")
	require.NoError(t, err)
	require.Equal(t, "/v1beta/models/"+model+":generateContent", upstream.lastReq.URL.Path)
	require.Equal(t, HTTPUpstreamProfileMedia, HTTPUpstreamProfileFromContext(upstream.lastReq.Context()))
	require.Equal(t, "adult beach portrait", gjson.GetBytes(upstream.lastBody, "contents.0.parts.0.text").String())
	require.Equal(t, "16:9", gjson.GetBytes(upstream.lastBody, "generationConfig.imageConfig.aspectRatio").String())
	require.Equal(t, "4K", gjson.GetBytes(upstream.lastBody, "generationConfig.imageConfig.imageSize").String())
	require.Equal(t, 1, result.ImageCount)
	require.Equal(t, 12, result.Usage.InputTokens)
	require.Equal(t, "aW1hZ2U=", gjson.Get(rec.Body.String(), "data.0.b64_json").String())
}

func TestGeminiImagesRefusalHasNoBillableOutput(t *testing.T) {
	images, _, detail := normalizeGeminiImagesResponse([]byte(`{"promptFeedback":{"blockReason":"SAFETY"},"candidates":[]}`))
	require.Empty(t, images)
	require.Equal(t, "SAFETY", detail)
	images, _, detail = normalizeGeminiImagesResponse([]byte(`{"candidates":[{"finishMessage":"provider image unavailable","content":{"parts":[{"text":"explanation"}]}}]}`))
	require.Empty(t, images)
	require.Equal(t, "provider image unavailable", detail)
	for _, model := range []string{"gemini-image/../../other", "gemini-image?key=value", "[AS专线] gemini-image#fragment"} {
		_, err := geminiSupplierImageURL("https://compatible.example", model)
		require.Error(t, err)
	}
}

func TestGeminiImagesOnlyCountsImageParts(t *testing.T) {
	images, _, _ := normalizeGeminiImagesResponse([]byte(`{"candidates":[{"content":{"parts":[{"inlineData":{"mimeType":"audio/wav","data":"YXVkaW8="}},{"inlineData":{"data":"dW5rbm93bg=="}},{"fileData":{"mimeType":"text/plain","fileUri":"https://example.com/text"}},{"inline_data":{"mime_type":"image/png","data":"aW1hZ2U="}},{"file_data":{"mime_type":"image/jpeg","file_uri":"https://example.com/image.jpg"}}]}}]}`))
	require.Len(t, images, 2)
	require.Equal(t, "aW1hZ2U=", images[0]["b64_json"])
	require.Equal(t, "https://example.com/image.jpg", images[1]["url"])
}
