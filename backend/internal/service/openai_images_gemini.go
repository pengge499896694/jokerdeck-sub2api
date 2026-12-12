package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tidwall/gjson"
)

var geminiSupplierModelSegment = regexp.MustCompile(`^(?:\[[\p{L}\p{N} _-]+\] *)?[A-Za-z0-9._-]+$`)

func geminiSupplierImageURL(base, model string) (*url.URL, error) {
	if len(model) > maxUpstreamPathSegmentLen || !geminiSupplierModelSegment.MatchString(model) || !isSafeUpstreamPathSegment(openAIImageModelID(model)) {
		return nil, fmt.Errorf("invalid supplier Gemini image model")
	}
	return url.Parse(base + "/v1beta/models/" + url.PathEscape(model) + ":generateContent")
}

// Opt-in for suppliers that require Gemini's native contents protocol even when
// the public channel exposes an OpenAI Images endpoint. Other channels retain
// their existing Images passthrough contract.
func (s *OpenAIGatewayService) geminiImagesPayload(ctx context.Context, account *Account, parsed *OpenAIImagesRequest) ([]byte, error) {
	parts := []any{map[string]any{"text": parsed.Prompt}}
	for _, upload := range parsed.Uploads {
		parts = append(parts, map[string]any{"inlineData": map[string]string{"mimeType": detectedImageContentType(upload.Data), "data": base64.StdEncoding.EncodeToString(upload.Data)}})
	}
	for _, source := range parsed.InputImageURLs {
		encoded, err := s.fetchOpenAIImageURLBase64(ctx, account, source)
		if err != nil {
			return nil, err
		}
		data, err := base64.StdEncoding.DecodeString(encoded)
		if err != nil {
			return nil, err
		}
		parts = append(parts, map[string]any{"inlineData": map[string]string{"mimeType": detectedImageContentType(data), "data": encoded}})
	}
	imageConfig := map[string]string{}
	if parsed.SizeTier != "" {
		imageConfig["imageSize"] = strings.ToUpper(parsed.SizeTier)
	}
	if dimensions := strings.Split(parsed.Size, "x"); len(dimensions) == 2 {
		width, _ := strconv.Atoi(dimensions[0])
		height, _ := strconv.Atoi(dimensions[1])
		if width > 0 && height > 0 {
			a, b := width, height
			for b != 0 {
				a, b = b, a%b
			}
			imageConfig["aspectRatio"] = fmt.Sprintf("%d:%d", width/a, height/a)
		}
	}
	return json.Marshal(map[string]any{
		"contents":         []any{map[string]any{"role": "user", "parts": parts}},
		"generationConfig": map[string]any{"responseModalities": []string{"TEXT", "IMAGE"}, "imageConfig": imageConfig},
	})
}

func normalizeGeminiImagesResponse(body []byte) ([]map[string]string, OpenAIUsage, string) {
	images := []map[string]string{}
	detail := gjson.GetBytes(body, "error.message").String()
	if detail == "" {
		detail = gjson.GetBytes(body, "promptFeedback.blockReasonMessage").String()
	}
	if detail == "" {
		detail = gjson.GetBytes(body, "promptFeedback.blockReason").String()
	}
	for _, candidate := range gjson.GetBytes(body, "candidates").Array() {
		if detail == "" {
			detail = candidate.Get("finishMessage").String()
		}
		for _, part := range candidate.Get("content.parts").Array() {
			if !geminiPartIsImage(part) {
				continue
			}
			inline := part.Get("inlineData")
			if !inline.Exists() {
				inline = part.Get("inline_data")
			}
			if data := inline.Get("data").String(); data != "" {
				images = append(images, map[string]string{"b64_json": data})
				continue
			}
			file := part.Get("fileData.fileUri").String()
			if file == "" {
				file = part.Get("file_data.file_uri").String()
			}
			if file != "" {
				images = append(images, map[string]string{"url": file})
			}
		}
		if detail == "" && len(images) == 0 {
			detail = candidate.Get("finishReason").String()
		}
	}
	usage := OpenAIUsage{
		InputTokens:  int(gjson.GetBytes(body, "usageMetadata.promptTokenCount").Int()),
		OutputTokens: int(gjson.GetBytes(body, "usageMetadata.candidatesTokenCount").Int()),
	}
	return images, usage, detail
}

func (s *OpenAIGatewayService) forwardGeminiImagesAPIKey(ctx context.Context, c *gin.Context, account *Account, parsed *OpenAIImagesRequest, requestModel, upstreamModel string) (*OpenAIForwardResult, error) {
	start := time.Now()
	upstreamCtx, release := detachUpstreamContext(ctx, s.openAIImageDrainTimeout())
	defer release()
	payload, err := s.geminiImagesPayload(upstreamCtx, account, parsed)
	if err != nil {
		return nil, err
	}
	token, _, err := s.GetAccessToken(upstreamCtx, account)
	if err != nil {
		return nil, err
	}
	validated, err := s.validateUpstreamBaseURL(account.GetOpenAIBaseURL())
	if err != nil {
		return nil, err
	}
	base := strings.TrimSuffix(strings.TrimSuffix(strings.TrimRight(validated, "/"), "/v1beta"), "/v1")
	targetURL, err := geminiSupplierImageURL(base, upstreamModel)
	if err != nil {
		return nil, err
	}
	proxy := ""
	if account.ProxyID != nil && account.Proxy != nil {
		proxy = account.Proxy.URL()
	}
	images := []map[string]string{}
	usage := OpenAIUsage{}
	var headers http.Header
	count := parsed.N
	if count < 1 {
		count = 1
	}
	for index := 0; index < count; index++ {
		req, err := s.buildOpenAIImagesRequest(upstreamCtx, c, account, payload, "application/json", token, openAIImagesGenerationsEndpoint)
		if err != nil {
			return nil, err
		}
		req.URL = targetURL
		req.Header.Set("x-goog-api-key", token)
		resp, err := s.doOpenAIUpstream(req, proxy, account)
		if err != nil {
			if len(images) > 0 {
				break
			}
			return nil, fmt.Errorf("upstream request failed: %s", sanitizeUpstreamErrorMessage(err.Error()))
		}
		headers = resp.Header.Clone()
		if resp.StatusCode >= 400 {
			if len(images) > 0 {
				_ = resp.Body.Close()
				break
			}
			return s.handleOpenAIImagesErrorResponse(upstreamCtx, resp, c, account, upstreamModel)
		}
		body, readErr := ReadUpstreamResponseBody(resp.Body, s.cfg, c, openAITooLargeError)
		_ = resp.Body.Close()
		if readErr != nil {
			if len(images) > 0 {
				break
			}
			return nil, readErr
		}
		output, used, detail := normalizeGeminiImagesResponse(body)
		if len(output) == 0 {
			if len(images) > 0 {
				break
			}
			if detail == "" {
				detail = "Gemini did not return image output"
			}
			// Preserve native refusal/error details and zero billable output.
			envelope, _ := json.Marshal(map[string]any{"error": map[string]string{"message": detail, "type": "invalid_request_error"}})
			resp.StatusCode = http.StatusBadRequest
			resp.Body = io.NopCloser(bytes.NewReader(envelope))
			return s.handleOpenAIImagesErrorResponse(upstreamCtx, resp, c, account, upstreamModel)
		}
		images = append(images, output...)
		usage.InputTokens += used.InputTokens
		usage.OutputTokens += used.OutputTokens
	}
	body, err := json.Marshal(map[string]any{"created": time.Now().Unix(), "data": images, "usage": map[string]int{"input_tokens": usage.InputTokens, "output_tokens": usage.OutputTokens}})
	if err != nil {
		return nil, err
	}
	c.Data(http.StatusOK, "application/json", body)
	return &OpenAIForwardResult{RequestID: headers.Get("x-request-id"), Model: requestModel, UpstreamModel: upstreamModel, Usage: usage, ImageEndpoint: true, ImageCount: len(images), ImageSize: parsed.SizeTier, ImageInputSize: parsed.Size, ResponseHeaders: headers, Duration: time.Since(start)}, nil
}
