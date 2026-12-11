package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAccountHealthProbeUsageCapturesCumulativeStreamsAndRetries(t *testing.T) {
	capture := &healthUsageCapture{}
	ctx := context.WithValue(context.Background(), healthUsageContextKey{}, capture)
	streams := []string{
		"data: {\"type\":\"message_start\",\"message\":{\"usage\":{\"input_tokens\":10,\"cache_read_input_tokens\":3,\"cache_creation_input_tokens\":2,\"output_tokens\":0}}}\n\ndata: {\"usage\":{\"output_tokens\":2}}\n\ndata: {\"usage\":{\"output_tokens\":5}}\n",
		"data: {\"response\":{\"usage\":{\"input_tokens\":20,\"output_tokens\":7,\"input_tokens_details\":{\"cached_tokens\":4},\"output_tokens_details\":{\"reasoning_tokens\":3}}}}\n",
		"{\"usageMetadata\":{\"promptTokenCount\":30,\"candidatesTokenCount\":4,\"thoughtsTokenCount\":6,\"cachedContentTokenCount\":2}}",
		"{\"error\":{\"message\":\"forbidden\"}}",
	}
	for _, stream := range streams {
		resp := &http.Response{Body: io.NopCloser(strings.NewReader(stream))}
		captureHealthProbeResponse(ctx, resp)
		captureHealthProbeResponse(ctx, resp)
		_, err := io.Copy(io.Discard, resp.Body)
		require.NoError(t, err)
		require.NoError(t, resp.Body.Close())
	}
	u := capture.result()
	require.EqualValues(t, 4, u.Requests)
	require.EqualValues(t, 3, u.ReportedRequests)
	require.EqualValues(t, 65, u.InputTokens)
	require.EqualValues(t, 22, u.OutputTokens)
	require.EqualValues(t, 9, u.CachedTokens)
	require.EqualValues(t, 2, u.CacheCreationTokens)
}

func TestAccountHealthProbeSmallPayloadOnlyAffectsHealthChecks(t *testing.T) {
	for _, tc := range []struct {
		url    string
		health bool
		capped bool
	}{
		{"https://upstream.test/v1/responses", false, false},
		{"https://upstream.test/v1/responses", true, true},
		{"https://chatgpt.com/backend-api/codex/responses", true, false},
	} {
		ctx := context.WithValue(context.Background(), accountHealthProbeContextKey{}, tc.health)
		payload := `{"model":"gpt-6.2-sol","instructions":"very long instructions","input":"hi","stream":true}`
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, tc.url, strings.NewReader(payload))
		require.NoError(t, err)
		prepareHealthProbeRequest(req)
		data, err := io.ReadAll(req.Body)
		require.NoError(t, err)
		if !tc.health {
			require.Equal(t, payload, string(data))
			continue
		}
		var p map[string]any
		require.NoError(t, json.Unmarshal(data, &p))
		require.Equal(t, "Reply only OK.", p["instructions"])
		_, capped := p["max_output_tokens"]
		require.Equal(t, tc.capped, capped)
		require.EqualValues(t, len(data), req.ContentLength)
	}
	ctx := context.WithValue(context.Background(), accountHealthProbeContextKey{}, true)
	payload := `{"messages":[],"max_tokens":256}`
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://bedrock.test/model/claude/invoke", strings.NewReader(payload))
	prepareHealthProbeRequest(req)
	data, _ := io.ReadAll(req.Body)
	require.Equal(t, payload, string(data), "never rewrite signed Bedrock bodies")
}

func TestAccountHealthProbeRejectedOutputCapFallsBackAndCountsBothRequests(t *testing.T) {
	capture := &healthUsageCapture{}
	ctx := context.WithValue(context.WithValue(context.Background(), accountHealthProbeContextKey{}, true), healthUsageContextKey{}, capture)
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, "https://upstream.test/v1/responses", strings.NewReader(`{"model":"test","input":"hi"}`))
	requests := 0
	resp, err := healthProbeRoundTrip(req, func(r *http.Request) (*http.Response, error) {
		requests++
		data, _ := io.ReadAll(r.Body)
		if requests == 1 {
			require.Contains(t, string(data), "max_output_tokens")
			return &http.Response{StatusCode: 400, Body: io.NopCloser(strings.NewReader(`{"error":{"message":"Unsupported parameter max_output_tokens"}}`))}, nil
		}
		require.NotContains(t, string(data), "max_output_tokens")
		require.Contains(t, string(data), "Reply only OK.")
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("data: {\"response\":{\"usage\":{\"input_tokens\":8,\"output_tokens\":1}}}\n"))}, nil
	})
	require.NoError(t, err)
	_, err = io.Copy(io.Discard, resp.Body)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	require.Equal(t, 2, requests)
	require.EqualValues(t, 2, capture.result().Requests)
	require.EqualValues(t, 1, capture.result().ReportedRequests)
}

func TestAccountHealthMonitorDayNightBoundaries(t *testing.T) {
	c := DefaultAccountHealthMonitorConfig()
	c.IntervalMinutes = 15
	c.NightIntervalMinutes = 60
	for _, tc := range []struct{ time, want string }{
		{"2026-12-11T07:50:00+08:00", "2026-12-11T08:00:00+08:00"},
		{"2026-12-11T08:00:00+08:00", "2026-12-11T08:15:00+08:00"},
		{"2026-12-11T21:55:00+08:00", "2026-12-11T22:00:00+08:00"},
		{"2026-12-11T22:00:00+08:00", "2026-12-11T23:00:00+08:00"},
	} {
		start, _ := time.Parse(time.RFC3339, tc.time)
		want, _ := time.Parse(time.RFC3339, tc.want)
		require.True(t, want.Equal(healthMonitorNextSlot(c, start)))
	}
}

func TestAccountHealthMonitorEveryRoundKeepsRealModelResults(t *testing.T) {
	s, repo := newTestMonitor()
	var calls atomic.Int32
	s.probe = func(_ context.Context, _ int64, model string) (*ScheduledTestResult, error) {
		calls.Add(1)
		return &ScheduledTestResult{Status: "success", Usage: HealthProbeUsage{InputTokens: 10, OutputTokens: 2, Requests: 1, ReportedRequests: 1}}, nil
	}
	first, err := s.scan(context.Background(), DefaultAccountHealthMonitorConfig(), nil)
	require.NoError(t, err)
	s.probe = func(_ context.Context, _ int64, model string) (*ScheduledTestResult, error) {
		calls.Add(1)
		status := "success"
		if model == "gpt-6.1-sol" {
			status = "failed"
		}
		return &ScheduledTestResult{Status: status, Usage: HealthProbeUsage{InputTokens: 10, OutputTokens: 2, Requests: 1, ReportedRequests: 1}}, nil
	}
	second, err := s.scan(context.Background(), DefaultAccountHealthMonitorConfig(), first)
	require.NoError(t, err)
	require.EqualValues(t, 5, calls.Load())
	require.Len(t, second[0].Accounts[0].Models, 2)
	for _, model := range second[0].Accounts[0].Models {
		require.Equal(t, model.ModelID != "gpt-6.1-sol", model.Healthy)
	}
	require.EqualValues(t, 3, second[0].Usage.Requests)
	require.EqualValues(t, 30, second[0].Usage.InputTokens)
	a, _ := repo.GetByID(context.Background(), 1)
	require.True(t, a.IsHealthProbeModelBlocked("gpt-6.1-sol"))
	require.True(t, a.Schedulable)
}

func TestAccountHealthMonitorLiveMembershipAndUserUsagePrivacy(t *testing.T) {
	s, repo := newTestMonitor()
	s.groups = &monitorGroups{groups: []Group{{ID: 1, Name: "renamed", Status: StatusActive}, {ID: 3, Name: "new", Status: StatusActive}}}
	repo.groups[3] = []int64{1}
	now := time.Now().UTC()
	state := AccountHealthMonitorState{FinishedAt: &now, CumulativeUsage: map[int64]HealthProbeUsage{1: {InputTokens: 100, OutputTokens: 10, Requests: 2, ReportedRequests: 2, CostUSD: 9, PricedRequests: 2}, 8: {InputTokens: 999, CostUSD: 99}}, Groups: []AccountHealthMonitorGroup{
		{ID: 1, Name: "old", CheckedAt: &now, Accounts: []AccountHealthMonitorAccount{{ID: 1, Name: "secret", State: "healthy", Schedulable: true, Models: []AccountModelHealthResult{{ModelID: "gpt-6.2-sol", Healthy: true, Attempts: 1}}}, {ID: 99, Name: "deleted", State: "healthy"}}},
		{ID: 2, Name: "deleted-group"},
	}}
	require.NoError(t, s.saveState(context.Background(), state))
	v, err := s.Get(context.Background())
	require.NoError(t, err)
	require.Len(t, v.State.Groups, 2)
	require.Equal(t, "renamed", v.State.Groups[0].Name)
	require.Len(t, v.State.Groups[0].Accounts, 1)
	require.Equal(t, 1, v.State.Groups[0].Total)
	require.Equal(t, "new", v.State.Groups[1].Name)
	require.Nil(t, v.State.Groups[1].CheckedAt)
	visible, _ := s.groups.ListActive(context.Background())
	user, err := s.GetOverview(context.Background(), visible)
	require.NoError(t, err)
	require.False(t, user.Groups[1].Checked, "new groups must remain pending until their first actual test")
	require.EqualValues(t, 100, user.Usage.InputTokens, "shared accounts count once")
	data, err := json.Marshal(user)
	require.NoError(t, err)
	for _, secret := range []string{"cost_usd", "priced_requests", "cumulative_usage", "secret", "deleted", "999"} {
		require.NotContains(t, string(data), secret)
	}
	require.Equal(t, 108., v.Usage.CostUSD, "global history is retained even for removed accounts")
}

func TestAccountHealthMonitorSingleGroupProgressAndLedger(t *testing.T) {
	s, repo := newTestMonitor()
	s.groups = &monitorGroups{groups: []Group{{ID: 1, Name: "one", Status: StatusActive}, {ID: 2, Name: "two", Status: StatusActive}}}
	repo.accounts[2] = repo.accounts[1]
	a := repo.accounts[2]
	a.ID = 2
	repo.accounts[2] = a
	repo.groups[2] = []int64{2}
	var calls atomic.Int32
	s.probe = func(_ context.Context, id int64, _ string) (*ScheduledTestResult, error) {
		require.EqualValues(t, 1, id)
		calls.Add(1)
		return &ScheduledTestResult{Status: "success", Usage: HealthProbeUsage{InputTokens: 10, Requests: 1, ReportedRequests: 1}}, nil
	}
	start := time.Now().Add(-5 * time.Minute)
	finish := start.Add(time.Minute)
	require.NoError(t, s.saveState(context.Background(), AccountHealthMonitorState{StartedAt: &start, FinishedAt: &finish, Groups: []AccountHealthMonitorGroup{{ID: 2, Name: "two", CheckedAt: &finish}}}))
	require.NoError(t, s.RunGroup(context.Background(), 1))
	s.runs.Wait()
	v, err := s.Get(context.Background())
	require.NoError(t, err)
	require.EqualValues(t, 2, calls.Load())
	require.Equal(t, HealthMonitorProgress{Total: 1, Completed: 1, ModelsTotal: 2, ModelsCompleted: 2}, v.State.Progress)
	require.EqualValues(t, 20, v.Usage.InputTokens)
	require.EqualValues(t, 20, v.State.LastUsage.InputTokens)
	require.True(t, v.State.ScheduleStartedAt.Equal(start), "single group check must not postpone automatic full checks")
	require.Len(t, v.State.Groups, 2)
	require.True(t, v.State.Groups[1].CheckedAt.Equal(finish))
}

func TestAccountHealthMonitorTestEmailValidationAndEscaping(t *testing.T) {
	s, _ := newTestMonitor()
	var sent int
	s.send = func(_ context.Context, to, subject, body string) error {
		sent++
		require.Equal(t, "499896694@qq.com", to)
		require.Equal(t, "Custom title", subject)
		require.Contains(t, body, "&lt;script&gt;")
		return nil
	}
	require.NoError(t, s.SendTestEmail(context.Background(), "", "Custom title", "<script>test</script>"))
	require.Equal(t, 1, sent)
	require.Error(t, s.SendTestEmail(context.Background(), "", "Bad\r\nBcc: secret@example.com", "test"))
	require.Equal(t, 1, sent)
}

func TestAccountHealthMonitorPricesOnlyIdentifiedTokens(t *testing.T) {
	s, _ := newTestMonitor()
	s.pricing = &PricingService{pricingData: map[string]*LiteLLMModelPricing{"known": {InputCostPerToken: 1e-6, OutputCostPerToken: 2e-6, CacheReadInputTokenCost: 0.5e-6, SupportsPromptCaching: true}}}
	u := HealthProbeUsage{InputTokens: 100, OutputTokens: 10, CachedTokens: 20, Requests: 1, ReportedRequests: 1}
	known := s.priceUsage(Account{}, "known", u)
	require.InDelta(t, 0.00011, known.CostUSD, 1e-10)
	require.EqualValues(t, 1, known.PricedRequests)
	unknown := s.priceUsage(Account{}, "unknown", u)
	require.Zero(t, unknown.PricedRequests)
	require.Zero(t, unknown.CostUSD)
}

func TestAccountHealthMonitorLedgerSurvivesSnapshotReplacement(t *testing.T) {
	s, _ := newTestMonitor()
	now := time.Now().UTC()
	require.NoError(t, s.saveState(context.Background(), AccountHealthMonitorState{UsageStartedAt: &now, CumulativeUsage: map[int64]HealthProbeUsage{1: {InputTokens: 200, CostUSD: 0.01}}}))
	require.NoError(t, s.settings.Set(context.Background(), healthMonitorStateKey, `{"groups":[]}`))
	v, err := s.Get(context.Background())
	require.NoError(t, err)
	require.EqualValues(t, 200, v.Usage.InputTokens)
	require.Equal(t, 0.01, v.Usage.CostUSD)
	require.True(t, v.State.UsageStartedAt.Equal(now))
}
