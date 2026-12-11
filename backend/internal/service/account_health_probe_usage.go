package service

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
)

// Input includes cached tokens; output includes reasoning tokens. No estimates
// are substituted when the upstream omits usage.
type HealthProbeUsage struct {
	InputTokens         int64   `json:"input_tokens"`
	OutputTokens        int64   `json:"output_tokens"`
	CachedTokens        int64   `json:"cached_tokens"`
	CacheCreationTokens int64   `json:"cache_creation_tokens"`
	Requests            int64   `json:"requests"`
	ReportedRequests    int64   `json:"reported_requests"`
	CostUSD             float64 `json:"cost_usd"`
	PricedRequests      int64   `json:"priced_requests"`
	RejectedRequests    int64   `json:"rejected_requests,omitempty"`
}

func (u *HealthProbeUsage) add(v HealthProbeUsage) {
	u.InputTokens += v.InputTokens
	u.OutputTokens += v.OutputTokens
	u.CachedTokens += v.CachedTokens
	u.CacheCreationTokens += v.CacheCreationTokens
	u.Requests += v.Requests
	u.ReportedRequests += v.ReportedRequests
	u.CostUSD += v.CostUSD
	u.PricedRequests += v.PricedRequests
	u.RejectedRequests += v.RejectedRequests
}

func healthMaxInt64(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

type healthUsageContextKey struct{}
type healthUsageCapture struct {
	mu       sync.Mutex
	requests []*healthUsageRequest
}
type healthUsageRequest struct {
	usage    HealthProbeUsage
	reported bool
	status   int
}

func (c *healthUsageCapture) result() HealthProbeUsage {
	c.mu.Lock()
	defer c.mu.Unlock()
	var total HealthProbeUsage
	for _, r := range c.requests {
		u := r.usage
		u.Requests = 1
		if r.reported {
			u.ReportedRequests = 1
		} else if healthProbeRejectedBeforeGeneration(r.status) {
			u.RejectedRequests = 1
		}
		total.add(u)
	}
	return total
}

func healthProbeRejectedBeforeGeneration(status int) bool {
	switch status {
	case 400, 401, 402, 403, 404, 405, 413, 415, 422, 429:
		return true
	default:
		return false
	}
}

func healthTokenNumber(v any) int64 {
	n, ok := v.(float64)
	if !ok || n < 0 || n > 1e12 {
		return 0
	}
	return int64(n)
}

// Each response owns a capture. Cumulative stream snapshots use maxima, while
// separate retries/fallback responses are added independently.
func (r *healthUsageRequest) observe(value map[string]any) {
	for _, key := range []string{"response", "message"} {
		if child, ok := value[key].(map[string]any); ok {
			r.observe(child)
		}
	}
	u, ok := value["usage"].(map[string]any)
	gemini := false
	if !ok {
		u, ok = value["usageMetadata"].(map[string]any)
		gemini = ok
	}
	if !ok {
		return
	}
	input, inputOK := u["input_tokens"]
	output, outputOK := u["output_tokens"]
	if !inputOK {
		input, inputOK = u["prompt_tokens"]
	}
	if !outputOK {
		output, outputOK = u["completion_tokens"]
	}
	cache := healthTokenNumber(u["cache_read_input_tokens"])
	created := healthTokenNumber(u["cache_creation_input_tokens"])
	if gemini {
		input, inputOK = u["promptTokenCount"]
		output, outputOK = u["candidatesTokenCount"]
		cache = healthTokenNumber(u["cachedContentTokenCount"])
	}
	if !inputOK && !outputOK {
		return
	}
	in, out := healthTokenNumber(input), healthTokenNumber(output)
	if _, anthropic := u["cache_read_input_tokens"]; anthropic {
		in += cache + created
	} else if _, anthropic := u["cache_creation_input_tokens"]; anthropic {
		in += created
	}
	if gemini {
		out += healthTokenNumber(u["thoughtsTokenCount"])
	}
	for _, key := range []string{"input_tokens_details", "prompt_tokens_details"} {
		if details, ok := u[key].(map[string]any); ok {
			cache = healthTokenNumber(details["cached_tokens"])
		}
	}
	r.reported = true
	r.usage.InputTokens = healthMaxInt64(r.usage.InputTokens, in)
	r.usage.OutputTokens = healthMaxInt64(r.usage.OutputTokens, out)
	r.usage.CachedTokens = healthMaxInt64(r.usage.CachedTokens, cache)
	r.usage.CacheCreationTokens = healthMaxInt64(r.usage.CacheCreationTokens, created)
}

type healthUsageBody struct {
	io.ReadCloser
	capture  *healthUsageCapture
	request  *healthUsageRequest
	pending  []byte
	raw      []byte
	streamed bool
}

func (b *healthUsageBody) parse(line []byte) {
	line = bytes.TrimSpace(line)
	if bytes.HasPrefix(line, []byte("data:")) {
		b.streamed = true
		line = bytes.TrimSpace(bytes.TrimPrefix(line, []byte("data:")))
	} else {
		return
	}
	var value map[string]any
	if json.Unmarshal(line, &value) == nil {
		b.capture.mu.Lock()
		b.request.observe(value)
		b.capture.mu.Unlock()
	}
}
func (b *healthUsageBody) Read(p []byte) (int, error) {
	n, err := b.ReadCloser.Read(p)
	if n > 0 {
		if len(b.raw)+n <= 2<<20 {
			b.raw = append(b.raw, p[:n]...)
		}
		b.pending = append(b.pending, p[:n]...)
		for {
			i := bytes.IndexByte(b.pending, '\n')
			if i < 0 {
				break
			}
			b.parse(b.pending[:i])
			b.pending = b.pending[i+1:]
		}
		if len(b.pending) > 2<<20 {
			b.pending = nil
		}
	}
	if err == io.EOF {
		b.finish()
	}
	return n, err
}
func (b *healthUsageBody) finish() {
	b.parse(b.pending)
	b.pending = nil
	if !b.streamed {
		var value map[string]any
		if json.Unmarshal(b.raw, &value) == nil {
			b.capture.mu.Lock()
			b.request.observe(value)
			b.capture.mu.Unlock()
		}
	}
}
func (b *healthUsageBody) Close() error { b.finish(); return b.ReadCloser.Close() }

func captureHealthProbeResponse(ctx context.Context, resp *http.Response) {
	capture, _ := ctx.Value(healthUsageContextKey{}).(*healthUsageCapture)
	if capture == nil || resp == nil || resp.Body == nil {
		return
	}
	if _, wrapped := resp.Body.(*healthUsageBody); wrapped {
		return
	}
	r := &healthUsageRequest{status: resp.StatusCode}
	capture.mu.Lock()
	capture.requests = append(capture.requests, r)
	capture.mu.Unlock()
	resp.Body = &healthUsageBody{ReadCloser: resp.Body, capture: capture, request: r}
}

// This decorator affects only health probes. Ordinary interactive account tests
// and gateway requests retain their existing bodies.
type healthProbeHTTPUpstream struct{ HTTPUpstream }

func wrapHealthProbeUpstream(upstream HTTPUpstream) HTTPUpstream {
	if upstream == nil {
		return nil
	}
	return healthProbeHTTPUpstream{upstream}
}

func captureHealthProbeTransportFailure(ctx context.Context) {
	if capture, ok := ctx.Value(healthUsageContextKey{}).(*healthUsageCapture); ok {
		capture.mu.Lock()
		capture.requests = append(capture.requests, &healthUsageRequest{})
		capture.mu.Unlock()
	}
}

func (h healthProbeHTTPUpstream) Do(req *http.Request, proxy string, id int64, concurrency int) (*http.Response, error) {
	return healthProbeRoundTrip(req, func(r *http.Request) (*http.Response, error) { return h.HTTPUpstream.Do(r, proxy, id, concurrency) })
}
func (h healthProbeHTTPUpstream) DoWithTLS(req *http.Request, proxy string, id int64, concurrency int, profile *tlsfingerprint.Profile) (*http.Response, error) {
	return healthProbeRoundTrip(req, func(r *http.Request) (*http.Response, error) {
		return h.HTTPUpstream.DoWithTLS(r, proxy, id, concurrency, profile)
	})
}

// Some compatible endpoints reject usage options or output caps. Retry only
// explicit parameter validation errors, so a saving optimization cannot mark a
// functioning account/model unavailable. Both requests remain in the ledger.
func healthProbeRoundTrip(req *http.Request, send func(*http.Request) (*http.Response, error)) (*http.Response, error) {
	prepareHealthProbeRequest(req)
	resp, err := send(req)
	captureHealthProbeResponse(req.Context(), resp)
	if resp == nil && err != nil {
		captureHealthProbeTransportFailure(req.Context())
	}
	if err != nil || resp == nil || resp.StatusCode != http.StatusBadRequest || !isAccountHealthProbe(req.Context()) || req.GetBody == nil {
		return resp, err
	}
	data, readErr := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	_ = resp.Body.Close()
	resp.Body = io.NopCloser(bytes.NewReader(data))
	if readErr != nil || req.Context().Err() != nil {
		return resp, err
	}
	message := strings.ToLower(string(data))
	parameterError := false
	for _, term := range []string{"unsupported", "unknown", "unrecognized", "not supported", "not allowed", "minimum", "must be"} {
		parameterError = parameterError || strings.Contains(message, term)
	}
	if !parameterError {
		return resp, err
	}
	body, bodyErr := req.GetBody()
	if bodyErr != nil {
		return resp, err
	}
	original, bodyErr := io.ReadAll(body)
	_ = body.Close()
	if bodyErr != nil {
		return resp, err
	}
	var payload map[string]any
	if json.Unmarshal(original, &payload) != nil {
		return resp, err
	}
	changed := false
	for _, parameter := range []string{"max_output_tokens", "max_completion_tokens", "max_tokens", "stream_options"} {
		if strings.Contains(message, parameter) {
			if _, exists := payload[parameter]; exists {
				delete(payload, parameter)
				changed = true
			}
		}
	}
	if !changed {
		return resp, err
	}
	encoded, _ := json.Marshal(payload)
	retry := req.Clone(req.Context())
	retry.Body = io.NopCloser(bytes.NewReader(encoded))
	retry.ContentLength = int64(len(encoded))
	retry.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(encoded)), nil }
	resp, err = send(retry)
	captureHealthProbeResponse(req.Context(), resp)
	if resp == nil && err != nil {
		captureHealthProbeTransportFailure(req.Context())
	}
	return resp, err
}

func prepareHealthProbeRequest(req *http.Request) {
	if req == nil || !isAccountHealthProbe(req.Context()) || req.Method != http.MethodPost || req.Body == nil || req.GetBody == nil {
		return
	}
	reader, err := req.GetBody()
	if err != nil {
		return
	}
	data, err := io.ReadAll(io.LimitReader(reader, 2<<20))
	_ = reader.Close()
	if err != nil {
		return
	}
	var p map[string]any
	if json.Unmarshal(data, &p) != nil {
		return
	}
	// Internal Google envelopes carry model-specific identity/thinking options.
	// Preserve their protocol; the wrapper still records actual usage.
	if _, internal := p["request"].(map[string]any); internal {
		return
	}
	path := strings.ToLower(req.URL.Path)
	// Media probes validate actual generation; a text request cannot establish
	// image availability. Their missing token/pricing data stays explicitly unknown.
	if strings.Contains(path, "/images") || strings.Contains(path, "/videos") || strings.Contains(strings.ToLower(string(data)), "responsemodalities") {
		return
	}
	const prompt = "Reply only OK."
	switch {
	case strings.Contains(path, "responses") && !strings.HasSuffix(path, "/compact"):
		p["instructions"] = prompt
		p["input"] = []any{map[string]any{"role": "user", "content": []any{map[string]any{"type": "input_text", "text": "OK"}}}}
		// The Codex OAuth endpoint rejects output token caps.
		if req.URL.Hostname() != "chatgpt.com" && req.Host != "chatgpt.com" {
			p["max_output_tokens"] = 256
		}
	case strings.Contains(path, "chat/completions"):
		p["messages"] = []any{map[string]any{"role": "user", "content": prompt}}
		model, _ := p["model"].(string)
		if strings.HasPrefix(model, "gpt-") || strings.HasPrefix(model, "o") {
			p["max_completion_tokens"] = 256
		} else {
			p["max_tokens"] = 16
		}
		p["stream_options"] = map[string]any{"include_usage": true}
	case strings.Contains(path, "messages"):
		p["messages"] = []any{map[string]any{"role": "user", "content": prompt}}
		p["max_tokens"] = 16
	case strings.Contains(path, "generatecontent"):
		p["contents"] = []any{map[string]any{"role": "user", "parts": []any{map[string]any{"text": prompt}}}}
		p["generationConfig"] = map[string]any{"maxOutputTokens": 256}
	default:
		return
	}
	encoded, err := json.Marshal(p)
	if err != nil {
		return
	}
	_ = req.Body.Close()
	req.Body = io.NopCloser(bytes.NewReader(encoded))
	req.ContentLength = int64(len(encoded))
	req.GetBody = func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(encoded)), nil }
}
