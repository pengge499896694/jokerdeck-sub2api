package service

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
)

func TestHealthProbeExplicitRejectionsReleaseBudgetButUncertainResponsesRetainIt(t *testing.T) {
	for _, status := range []int{400, 401, 403, 404, 429, 200, 500} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			capture := &healthUsageCapture{}
			ctx := context.WithValue(context.Background(), healthUsageContextKey{}, capture)
			response := &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(`{"error":{"message":"rejected"}}`))}
			captureHealthProbeResponse(ctx, response)
			_, err := io.ReadAll(response.Body)
			require.NoError(t, err)
			require.NoError(t, response.Body.Close())
			usage := capture.result()
			require.EqualValues(t, 1, usage.Requests)
			budget := &healthProbeBudget{limit: 1, inflight: .05}
			budget.complete(.05, usage)
			if status == 200 || status == 500 {
				require.InDelta(t, .05, budget.snapshot("").Used, 1e-9)
				require.EqualValues(t, 1, budget.snapshot("").UnreportedRequests)
			} else {
				require.Zero(t, budget.snapshot("").Used)
				require.Zero(t, budget.snapshot("").UnreportedRequests)
			}
		})
	}
}

func TestHealthProbeRejectedRetryDoesNotReserveSuccessfulPricedRequestAgain(t *testing.T) {
	budget := &healthProbeBudget{limit: 1, inflight: .05}
	budget.complete(.05, HealthProbeUsage{Requests: 2, ReportedRequests: 1, PricedRequests: 1, RejectedRequests: 1, CostUSD: .002})
	require.InDelta(t, .002, budget.snapshot("").Used, 1e-9)
	require.Zero(t, budget.snapshot("").UnreportedRequests)
}

func TestConfiguredManualRunKeepsFreeModeWithProgressAndExhaustedBudget(t *testing.T) {
	s, _ := newTestMonitor()
	s.freeProbe = func(context.Context, *Account) (string, string) { return "catalog_ok", "" }
	s.probe = func(context.Context, int64, string) (*ScheduledTestResult, error) {
		t.Error("generation request was sent after budget exhaustion")
		return nil, nil
	}
	require.NoError(t, s.saveState(context.Background(), AccountHealthMonitorState{DailyBudget: HealthMonitorDailyBudget{Date: healthBudgetDate(time.Now()), Used: 1}}))
	require.NoError(t, s.RunConfiguredNow(context.Background()))
	s.runs.Wait()
	_, state, err := s.read(context.Background())
	require.NoError(t, err)
	require.Equal(t, "free_first", state.RunMode)
	require.Equal(t, "catalog_ok", state.Groups[0].Accounts[0].Connection)
	require.Equal(t, 1., state.DailyBudget.Used)
}

func TestHealthProbeBudgetReservesConcurrentCostsAndKeepsUnknownUsage(t *testing.T) {
	a := Account{Platform: PlatformOpenAI}
	// 单次预留 = 64 输入 x $1e-6 + 64 输出 x $2e-6 = $0.000192。
	// 限额设为略低于两倍预留，确保"并发第二笔被拒"，同时验证新口径数量级。
	unit := float64(healthProbeReserveInputTokens)*1e-6 + float64(healthProbeReserveOutputTokens)*2e-6
	require.InDelta(t, 0.000192, unit, 1e-9, "预留口径必须对齐真实探测请求规模")
	b := &healthProbeBudget{limit: unit * 1.5, pricing: testHealthMonitorPricing()}
	reserved, err := b.reserve(a, "gpt-6.2-sol")
	require.NoError(t, err)
	require.InDelta(t, unit, reserved, 1e-9)
	_, err = b.reserve(a, "gpt-6.2-sol")
	require.ErrorIs(t, err, errHealthProbeBudget)
	b.complete(reserved, HealthProbeUsage{Requests: 1})
	require.InDelta(t, reserved, b.snapshot("2026-12-11").Used, 1e-10)
	require.EqualValues(t, 1, b.snapshot("2026-12-11").UnreportedRequests)
	_, err = b.reserve(a, "gpt-image-2")
	require.ErrorIs(t, err, errHealthProbeBudget)
}

func testHealthMonitorPricing() *PricingService {
	p := &LiteLLMModelPricing{InputCostPerToken: 1e-6, OutputCostPerToken: 2e-6}
	return &PricingService{pricingData: map[string]*LiteLLMModelPricing{"gpt-6.1-sol": p, "gpt-6.2-sol": p, "gpt-6.2sol": p}}
}

func TestHealthMonitorBudgetResetUsesBeijingCalendar(t *testing.T) {
	c := DefaultAccountHealthMonitorConfig()
	state := AccountHealthMonitorState{DailyBudget: HealthMonitorDailyBudget{Date: "2026-12-11", Used: 1}}
	before, _ := time.Parse(time.RFC3339, "2026-12-11T23:59:00+08:00")
	require.Equal(t, 1., currentHealthMonitorBudget(c, state, before).Used)
	require.Zero(t, currentHealthMonitorBudget(c, state, before.Add(time.Minute)).Used)
}

func TestFreeChecksNeverInventModelAvailabilityAndContinueAfterBudget(t *testing.T) {
	s, repo := newTestMonitor()
	s.freeProbe = func(context.Context, *Account) (string, string) { return "catalog_ok", "" }
	s.probe = func(context.Context, int64, string) (*ScheduledTestResult, error) {
		t.Fatal("budget exhausted but generation probe ran")
		return nil, nil
	}
	ctx := context.WithValue(context.Background(), healthBudgetContextKey{}, &healthProbeBudget{limit: 1, used: 1, pricing: s.pricing})
	a, _ := repo.GetByID(ctx, 1)
	report := s.inspectFree(ctx, *a, DefaultAccountHealthMonitorConfig(), make(chan struct{}, 2))
	require.Equal(t, "catalog_ok", report.Connection)
	require.Equal(t, "unknown", report.State)
	require.True(t, a.Schedulable)
	require.Zero(t, repo.writes)
}

func TestRealUserRequestProvidesModelEvidenceWithoutGenerationProbe(t *testing.T) {
	s, repo := newTestMonitor()
	a, _ := repo.GetByID(context.Background(), 1)
	a.ID = 701
	ObserveHealthyAccountRequest(a.ID, "gpt-6.2sol", 20*time.Millisecond)
	s.freeProbe = func(context.Context, *Account) (string, string) { return "quota_ok", "" }
	s.probe = func(context.Context, int64, string) (*ScheduledTestResult, error) {
		t.Fatal("recent successful request should avoid additional probe")
		return nil, nil
	}
	report := s.inspectFree(context.Background(), *a, DefaultAccountHealthMonitorConfig(), make(chan struct{}, 1))
	require.Equal(t, "healthy", report.State)
	require.Len(t, report.Models, 1)
	require.Equal(t, "real_request", report.Models[0].Source)
	require.Zero(t, report.Usage.Requests)
}

type testProbePayments struct {
	sync.Mutex
	balance           float64
	jobs              map[string]PaidHealthProbePayment
	reserves, settles int
}

func (r *testProbePayments) Get(_ context.Context, id string, userID int64) (*PaidHealthProbePayment, error) {
	r.Lock()
	defer r.Unlock()
	p, ok := r.jobs[id]
	if !ok || p.UserID != userID {
		return nil, infraerrors.NotFound("PAID_PROBE_NOT_FOUND", "not found")
	}
	return &p, nil
}
func (r *testProbePayments) Reserve(_ context.Context, p *PaidHealthProbePayment) (bool, error) {
	r.Lock()
	defer r.Unlock()
	if _, ok := r.jobs[p.ID]; ok {
		return false, nil
	}
	if r.balance < p.Reserved {
		return false, infraerrors.BadRequest("INSUFFICIENT_PROBE_BALANCE", "insufficient")
	}
	r.balance -= p.Reserved
	r.jobs[p.ID] = *p
	r.reserves++
	return true, nil
}
func (r *testProbePayments) Settle(_ context.Context, p *PaidHealthProbePayment) error {
	r.Lock()
	defer r.Unlock()
	if r.jobs[p.ID].Status != "reserved" {
		return nil
	}
	r.balance += p.Reserved - p.Charged
	r.jobs[p.ID] = *p
	r.settles++
	return nil
}
func (*testProbePayments) Recover(context.Context) ([]int64, error)          { return nil, nil }
func (*testProbePayments) Revenue(context.Context) (float64, float64, error) { return 0, 0, nil }
func (*testProbePayments) ListHistory(context.Context, int64, PaidHealthProbeHistoryFilter) (*PaidHealthProbeHistory, error) {
	return &PaidHealthProbeHistory{Items: []PaidHealthProbeHistoryRecord{}}, nil
}

func TestPaidProbeChargesReportedUsagePlusFeeOnceAndProtectsOwnership(t *testing.T) {
	s, repo := newTestMonitor()
	config := DefaultAccountHealthMonitorConfig()
	config.Enabled = false
	_, err := s.Configure(context.Background(), config)
	require.NoError(t, err)
	// No saved scan or model mapping: the user must be able to discover and
	// fund the first real probe while administrator scheduling is disabled.
	account := repo.accounts[1]
	account.Credentials = nil
	repo.accounts[1] = account
	payments := &testProbePayments{balance: 2, jobs: map[string]PaidHealthProbePayment{}}
	s.payments = payments
	s.probe = func(context.Context, int64, string) (*ScheduledTestResult, error) {
		return &ScheduledTestResult{Status: "success", Usage: HealthProbeUsage{Requests: 1, ReportedRequests: 1, InputTokens: 100, OutputTokens: 10}}, nil
	}
	request := PaidHealthProbeRequest{ID: uuid.NewString(), GroupID: 1, MaxCharge: 1, Models: []string{"gpt-6.2sol"}, Confirmed: true}
	group := Group{ID: 1, Name: "group", Status: StatusActive}
	_, err = s.RunPaidProbe(context.Background(), 42, group, request)
	require.NoError(t, err)
	s.runs.Wait()
	p, err := s.GetPaidProbe(context.Background(), request.ID, 42)
	require.NoError(t, err)
	require.Greater(t, p.Cost, 0.)
	require.InDelta(t, p.Cost*1.05, p.Charged, 1e-8)
	require.InDelta(t, 2-p.Charged, payments.balance, 1e-8)
	shared, err := s.GetOverview(context.Background(), []Group{group})
	require.NoError(t, err)
	require.False(t, shared.Enabled)
	require.True(t, shared.PassiveEnabled)
	require.NotNil(t, shared.Groups[0].CheckedAt)
	require.Equal(t, "available", shared.Groups[0].Models[0].Status)
	_, err = s.RunPaidProbe(context.Background(), 42, group, request)
	require.NoError(t, err)
	require.Equal(t, 1, payments.reserves)
	require.Equal(t, 1, payments.settles)
	_, err = s.GetPaidProbe(context.Background(), request.ID, 99)
	require.True(t, infraerrors.IsNotFound(err))
	request.MaxCharge = 2
	_, err = s.RunPaidProbe(context.Background(), 42, group, request)
	require.True(t, infraerrors.IsConflict(err))
	var result map[string]any
	require.NoError(t, json.Unmarshal(p.Result, &result))
	for _, key := range []string{"accounts", "recipient", "notification_error", "cost_usd"} {
		require.NotContains(t, result, key)
	}
}

func TestPaidProbeCannotRunWithoutConsentOrSufficientBalance(t *testing.T) {
	s, _ := newTestMonitor()
	s.payments = &testProbePayments{balance: .1, jobs: map[string]PaidHealthProbePayment{}}
	s.probe = func(context.Context, int64, string) (*ScheduledTestResult, error) {
		t.Fatal("unfunded probe ran")
		return nil, nil
	}
	request := PaidHealthProbeRequest{ID: uuid.NewString(), GroupID: 1, MaxCharge: 1, Confirmed: false}
	_, err := s.RunPaidProbe(context.Background(), 42, Group{ID: 1}, request)
	require.Error(t, err)
	request.Confirmed = true
	_, err = s.RunPaidProbe(context.Background(), 42, Group{ID: 1}, request)
	require.Error(t, err)
	s.runs.Wait()
}

func TestPaidProbeQuoteUsesGroupCandidatesWhenCatalogIsUnavailable(t *testing.T) {
	s, repo := newTestMonitor()
	account := repo.accounts[1]
	account.Credentials = nil
	repo.accounts[1] = account
	s.discover = func(context.Context, *Account) ([]string, error) {
		return nil, infraerrors.ServiceUnavailable("CATALOG_UNAVAILABLE", "catalog unavailable")
	}
	s.probe = func(context.Context, int64, string) (*ScheduledTestResult, error) {
		t.Fatal("quoting must not send generation requests")
		return nil, nil
	}
	group := Group{ID: 1, ModelAllowlist: GroupModelAllowlist{Enabled: true, Models: []string{"gpt-6.2sol"}}}
	quote, err := s.QuotePaidProbe(context.Background(), group, nil)
	require.NoError(t, err)
	require.Equal(t, []string{"gpt-6.2sol"}, quote.Models)
	require.Equal(t, 1, quote.Tests)
}

func TestPaidProbeIsNotCancelledByAdministratorDisablingSchedule(t *testing.T) {
	s, _ := newTestMonitor()
	s.payments = &testProbePayments{balance: 2, jobs: map[string]PaidHealthProbePayment{}}
	entered, finish := make(chan struct{}, 1), make(chan struct{})
	var finishOnce sync.Once
	defer finishOnce.Do(func() { close(finish) })
	s.probe = func(ctx context.Context, _ int64, _ string) (*ScheduledTestResult, error) {
		select {
		case entered <- struct{}{}:
		default:
		}
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-finish:
			return &ScheduledTestResult{Status: "success", Usage: HealthProbeUsage{Requests: 1, ReportedRequests: 1, InputTokens: 10}}, nil
		}
	}
	request := PaidHealthProbeRequest{ID: uuid.NewString(), GroupID: 1, MaxCharge: 1, Models: []string{"gpt-6.2sol"}, Confirmed: true}
	_, err := s.RunPaidProbe(context.Background(), 42, Group{ID: 1}, request)
	require.NoError(t, err)
	select {
	case <-entered:
	case <-time.After(time.Second):
		t.Fatal("paid probe did not start")
	}
	config := DefaultAccountHealthMonitorConfig()
	config.Enabled = false
	_, err = s.Configure(context.Background(), config)
	require.NoError(t, err)
	finishOnce.Do(func() { close(finish) })
	s.runs.Wait()
	result, err := s.GetPaidProbe(context.Background(), request.ID, 42)
	require.NoError(t, err)
	require.Equal(t, "completed", result.Status)
	require.Contains(t, string(result.Result), `"status":"available"`)
}

func TestProbeSettlementNeverChargesBeyondConfirmedMaximum(t *testing.T) {
	p := &PaidHealthProbePayment{Reserved: 1}
	healthProbeSettlement(p, HealthProbeUsage{CostUSD: 2})
	require.Equal(t, 1., p.Charged)
	require.Zero(t, p.Fee)
	healthProbeSettlement(p, HealthProbeUsage{})
	require.Zero(t, p.Charged)
}

func TestHealthProbeMappedAliasesShareOneRealRequestAndUsage(t *testing.T) {
	s, repo := newTestMonitor()
	a, _ := repo.GetByID(context.Background(), 1)
	a.Credentials = map[string]any{"model_mapping": map[string]any{"alias-a": "gpt-6.2sol", "alias-b": "gpt-6.2sol"}}
	calls := 0
	s.probe = func(context.Context, int64, string) (*ScheduledTestResult, error) {
		calls++
		return &ScheduledTestResult{Status: "success", Usage: HealthProbeUsage{Requests: 1, ReportedRequests: 1, InputTokens: 100}}, nil
	}
	results := s.inspectModels(context.Background(), *a, []string{"alias-a", "alias-b"}, DefaultAccountHealthMonitorConfig(), make(chan struct{}, 2))
	require.Equal(t, 1, calls)
	require.Len(t, results, 2)
	var usage HealthProbeUsage
	for _, m := range results {
		require.True(t, m.Healthy)
		usage.add(m.Usage)
	}
	require.EqualValues(t, 1, usage.Requests)
	require.EqualValues(t, 100, usage.InputTokens)
}
