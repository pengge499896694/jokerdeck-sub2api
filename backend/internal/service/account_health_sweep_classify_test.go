package service

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestExtractUpstreamHTTPStatus(t *testing.T) {
	cases := []struct {
		name   string
		input  string
		want   int
		wantOK bool
	}{
		{"claude errMsg", `API returned 403: {"error":"forbidden"}`, 403, true},
		{"chat completions", `Chat Completions API (/v1/chat/completions) returned 502: bad gateway`, 502, true},
		{"grok images", `Grok images API returned 429: slow down`, 429, true},
		{"status= form", `crs login failed: status=401 body=xxx`, 401, true},
		{"no status", `Request failed: dial tcp: connection refused`, 0, false},
		{"non-http number", `unexpected 4001 items`, 0, false},
		{"status out of range", `API returned 999: weird`, 0, false},
		{"empty", ``, 0, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := extractUpstreamHTTPStatus(tc.input)
			require.Equal(t, tc.wantOK, ok)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestClassifyHealthSweepFailure(t *testing.T) {
	cases := []struct {
		name     string
		message  string
		timedOut bool
		want     string
	}{
		{"403 forbidden", `API returned 403: {"error":"forbidden"}`, false, HealthSweepErrorUpstreamForbidden},
		{"502 upstream", `Chat Completions API returned 502: bad gateway`, false, HealthSweepErrorUpstream5xx},
		{"401 auth", `API returned 401: invalid key`, false, HealthSweepErrorAuthentication},
		{"429 rate", `API returned 429: slow down`, false, HealthSweepErrorRateOrCapacity},
		{"504 gateway timeout", `API returned 504: timeout`, false, HealthSweepErrorTimeout},
		{"402 quota", `API returned 402: insufficient balance`, false, HealthSweepErrorQuotaOrBalance},
		{"transport", `Request failed: connection reset by peer`, false, HealthSweepErrorTransportOrStream},
		{"model unsupported", `model not supported on this gateway`, false, HealthSweepErrorModelUnsupported},
		{"context limit", `context length exceeded`, false, HealthSweepErrorContextLimit},
		{"timeout flag wins", `API returned 200: partial`, true, HealthSweepErrorTimeout},
		{"unknown", `something odd happened`, false, HealthSweepErrorOther},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, category := classifyHealthSweepFailure(tc.message, tc.timedOut)
			require.Equal(t, tc.want, category)
		})
	}
}

func TestHealthSweepVerdict(t *testing.T) {
	cases := []struct {
		name      string
		failed    bool
		latencyMs int64
		threshold int
		want      string
	}{
		{"failed beats latency", true, 10, 20000, HealthSweepVerdictFailed},
		{"well under threshold", false, 1200, 20000, HealthSweepVerdictHealthy},
		{"exactly at threshold is slow", false, 20000, 20000, HealthSweepVerdictSlow},
		{"above threshold", false, 20001, 20000, HealthSweepVerdictSlow},
		{"zero threshold never marks slow", false, 999999, 0, HealthSweepVerdictHealthy},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			require.Equal(t, tc.want, healthSweepVerdict(tc.failed, tc.latencyMs, tc.threshold))
		})
	}
}
