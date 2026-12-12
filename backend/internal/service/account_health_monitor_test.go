package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

type monitorSettings struct {
	SettingRepository
	mu     sync.Mutex
	values map[string]string
}

func (r *monitorSettings) GetMultiple(_ context.Context, keys []string) (map[string]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := map[string]string{}
	for _, key := range keys {
		out[key] = r.values[key]
	}
	return out, nil
}
func (r *monitorSettings) Set(_ context.Context, key, value string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.values[key] = value
	return nil
}

func (r *monitorSettings) GetAll(context.Context) (map[string]string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make(map[string]string, len(r.values))
	for key, value := range r.values {
		out[key] = value
	}
	return out, nil
}
func (r *monitorSettings) Delete(_ context.Context, key string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.values, key)
	return nil
}

type monitorGroups struct {
	GroupRepository
	groups []Group
}

func (r *monitorGroups) ListActive(context.Context) ([]Group, error) { return r.groups, nil }

type monitorAccounts struct {
	AccountRepository
	mu       sync.Mutex
	accounts map[int64]Account
	groups   map[int64][]int64
	writes   int
}

func (r *monitorAccounts) SetHealthProbeSchedulable(_ context.Context, id int64, enabled bool) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	a := r.accounts[id]
	if a.Status == StatusDisabled || (!a.Schedulable && !accountHealthAutoDisabled(&a)) {
		return false, nil
	}
	a.Extra = cloneMonitorExtra(a.Extra)
	a.Extra[AccountHealthAutoDisabledKey] = !enabled
	a.Schedulable = enabled
	if enabled {
		a.Status = StatusActive
		a.ErrorMessage = ""
	}
	r.accounts[id] = a
	r.writes++
	return true, nil
}

func (r *monitorAccounts) GetByID(_ context.Context, id int64) (*Account, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	account, ok := r.accounts[id]
	if !ok {
		return nil, fmt.Errorf("missing account")
	}
	account.Extra = cloneMonitorExtra(account.Extra)
	return &account, nil
}
func cloneMonitorExtra(extra map[string]any) map[string]any {
	result := map[string]any{}
	for k, v := range extra {
		result[k] = v
	}
	return result
}
func (r *monitorAccounts) ListByGroup(ctx context.Context, id int64) ([]Account, error) {
	out := []Account{}
	for _, accountID := range r.groups[id] {
		account, err := r.GetByID(ctx, accountID)
		if err != nil {
			return nil, err
		}
		out = append(out, *account)
	}
	return out, nil
}
func (r *monitorAccounts) UpdateExtra(_ context.Context, id int64, updates map[string]any) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	a := r.accounts[id]
	a.Extra = cloneMonitorExtra(a.Extra)
	for k, v := range updates {
		a.Extra[k] = v
	}
	r.accounts[id] = a
	r.writes++
	return nil
}
func (r *monitorAccounts) SetSchedulable(_ context.Context, id int64, enabled bool) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	a := r.accounts[id]
	a.Schedulable = enabled
	r.accounts[id] = a
	r.writes++
	return nil
}
func (r *monitorAccounts) ClearError(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	a := r.accounts[id]
	a.Status = StatusActive
	r.accounts[id] = a
	return nil
}

func newTestMonitor() (*AccountHealthMonitorService, *monitorAccounts) {
	r := &monitorAccounts{accounts: map[int64]Account{1: {ID: 1, Name: "account-a", Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Schedulable: true, Status: StatusActive, Extra: map[string]any{}, Credentials: map[string]any{"model_mapping": map[string]any{"gpt-6.1-sol": "gpt-6.1-sol", "gpt-6.2sol": "gpt-6.2sol"}}}}, groups: map[int64][]int64{1: {1}}}
	config := DefaultAccountHealthMonitorConfig()
	config.Enabled = true
	raw, _ := json.Marshal(config)
	s := NewAccountHealthMonitorService(&monitorSettings{values: map[string]string{healthMonitorConfigKey: string(raw)}}, &monitorGroups{groups: []Group{{ID: 1, Name: "group", Status: StatusActive}}}, r, nil, nil, nil, nil)
	s.discover = func(context.Context, *Account) ([]string, error) { return []string{"gpt-6.1-sol", "gpt-6.2sol"}, nil }
	s.pricing = testHealthMonitorPricing()
	s.send = func(context.Context, string, string, string) error { return nil }
	return s, r
}

func TestAccountHealthMonitorPartialFailureIsolationRecovery(t *testing.T) {
	s, repo := newTestMonitor()
	var calls atomic.Int32
	s.discover = func(context.Context, *Account) ([]string, error) {
		return []string{"m1", "m2", "m3", "m4", "m5", "m6"}, nil
	}
	s.probe = func(ctx context.Context, _ int64, model string) (*ScheduledTestResult, error) {
		require.True(t, isAccountHealthProbe(ctx))
		calls.Add(1)
		if model == "m6" {
			return &ScheduledTestResult{Status: "failed", HTTPStatus: 403, ErrorMessage: "API returned 403"}, nil
		}
		return &ScheduledTestResult{Status: "success", LatencyMs: 5}, nil
	}
	config := DefaultAccountHealthMonitorConfig()
	groups, err := s.scan(context.Background(), config, nil)
	require.NoError(t, err)
	require.Equal(t, 1, groups[0].Healthy)
	require.Equal(t, int32(7), calls.Load())
	account, err := repo.GetByID(context.Background(), 1)
	require.NoError(t, err)
	require.True(t, account.Schedulable)
	require.Equal(t, []string{"m6"}, accountHealthBlockedModels(account))
	require.True(t, account.IsHealthProbeModelBlocked("m6"))
	require.False(t, account.IsHealthProbeModelBlocked("m5"))
	s.probe = func(context.Context, int64, string) (*ScheduledTestResult, error) {
		return &ScheduledTestResult{Status: "failed", ErrorMessage: "API returned 502"}, nil
	}
	groups, err = s.scan(context.Background(), config, groups)
	require.NoError(t, err)
	require.True(t, groups[0].Outage)
	account, _ = repo.GetByID(context.Background(), 1)
	require.False(t, account.Schedulable)
	require.True(t, accountHealthAutoDisabled(account))
	s.probe = func(context.Context, int64, string) (*ScheduledTestResult, error) {
		return &ScheduledTestResult{Status: "success", LatencyMs: 2}, nil
	}
	groups, err = s.scan(context.Background(), config, groups)
	require.NoError(t, err)
	require.False(t, groups[0].Outage)
	require.Nil(t, groups[0].NotifiedAt)
	account, _ = repo.GetByID(context.Background(), 1)
	require.True(t, account.Schedulable)
	require.False(t, accountHealthAutoDisabled(account))
	require.Empty(t, accountHealthBlockedModels(account))
	account.Credentials = nil
	require.True(t, account.IsModelSupported("m6"))
}

func TestAccountHealthMonitorAlternativeAndGroupOutageEmails(t *testing.T) {
	s, repo := newTestMonitor()
	s.groups = &monitorGroups{groups: []Group{{ID: 1, Name: "first"}, {ID: 2, Name: "second", ModelAllowlist: GroupModelAllowlist{Enabled: true, Models: []string{"gpt-6.1-sol"}}}}}
	repo.groups[2] = []int64{1}
	var probes atomic.Int32
	emails := 0
	s.probe = func(_ context.Context, _ int64, model string) (*ScheduledTestResult, error) {
		probes.Add(1)
		if model == "gpt-6.1-sol" {
			return &ScheduledTestResult{Status: "failed", ErrorMessage: "403"}, nil
		}
		return &ScheduledTestResult{Status: "success", LatencyMs: 8}, nil
	}
	s.send = func(_ context.Context, to, subject, body string) error {
		require.Equal(t, "499896694@qq.com", to)
		require.Contains(t, body, "second")
		emails++
		return nil
	}
	config := DefaultAccountHealthMonitorConfig()
	config.NotificationGroupIDs = []int64{2}
	_, err := s.Configure(context.Background(), config)
	require.NoError(t, err)
	groups, err := s.scan(context.Background(), config, nil)
	require.NoError(t, err)
	require.Equal(t, int32(3), probes.Load(), "shared account should be tested once across both groups")
	require.Equal(t, 1, groups[0].Healthy)
	require.True(t, groups[1].Outage)
	require.Equal(t, 1, emails)
	groups, err = s.scan(context.Background(), config, groups)
	require.NoError(t, err)
	require.Equal(t, 1, emails)
	s.probe = func(context.Context, int64, string) (*ScheduledTestResult, error) {
		return &ScheduledTestResult{Status: "success"}, nil
	}
	groups, err = s.scan(context.Background(), config, groups)
	require.NoError(t, err)
	require.False(t, groups[1].Outage)
	s.probe = func(_ context.Context, _ int64, model string) (*ScheduledTestResult, error) {
		if model == "gpt-6.1-sol" {
			return &ScheduledTestResult{Status: "failed", ErrorMessage: "403"}, nil
		}
		return &ScheduledTestResult{Status: "success"}, nil
	}
	_, err = s.scan(context.Background(), config, groups)
	require.NoError(t, err)
	require.Equal(t, 2, emails)
}

func TestAccountHealthMonitorNotificationRetryAndManualStop(t *testing.T) {
	s, repo := newTestMonitor()
	emails := 0
	s.probe = func(context.Context, int64, string) (*ScheduledTestResult, error) {
		return &ScheduledTestResult{Status: "failed", ErrorMessage: "403"}, nil
	}
	s.send = func(context.Context, string, string, string) error {
		emails++
		if emails == 1 {
			return errors.New("SMTP unavailable")
		}
		return nil
	}
	config := DefaultAccountHealthMonitorConfig()
	config.NotificationGroupIDs = []int64{1}
	_, err := s.Configure(context.Background(), config)
	require.NoError(t, err)
	groups, err := s.scan(context.Background(), config, nil)
	require.NoError(t, err)
	require.Nil(t, groups[0].NotifiedAt)
	require.Contains(t, groups[0].NotificationError, "SMTP")
	groups, err = s.scan(context.Background(), config, groups)
	require.NoError(t, err)
	require.NotNil(t, groups[0].NotifiedAt)
	require.Equal(t, 2, emails)
	require.NoError(t, repo.UpdateExtra(context.Background(), 1, map[string]any{AccountHealthAutoDisabledKey: false}))
	s.probe = func(context.Context, int64, string) (*ScheduledTestResult, error) {
		t.Fatal("manually stopped account was probed")
		return nil, nil
	}
	groups, err = s.scan(context.Background(), config, groups)
	require.NoError(t, err)
	require.Equal(t, "manual_disabled", groups[0].Accounts[0].State)
	account, _ := repo.GetByID(context.Background(), 1)
	require.False(t, account.Schedulable)
}

func TestAccountHealthMonitorDiscoveryFailureAndCancelPreserveState(t *testing.T) {
	for _, cancelled := range []bool{false, true} {
		t.Run(fmt.Sprint(cancelled), func(t *testing.T) {
			s, repo := newTestMonitor()
			s.discover = func(context.Context, *Account) ([]string, error) { return nil, errors.New("catalog unavailable") }
			ctx, cancel := context.WithCancel(context.Background())
			if cancelled {
				cancel()
			} else {
				defer cancel()
			}
			groups, _ := s.scan(ctx, DefaultAccountHealthMonitorConfig(), nil)
			require.False(t, groups[0].Outage)
			require.Equal(t, 0, repo.writes)
			account, _ := repo.GetByID(context.Background(), 1)
			require.True(t, account.Schedulable)
		})
	}
}

func TestAccountHealthModelsSharedConcurrency(t *testing.T) {
	var active, peak atomic.Int32
	models := []string{"a", "b", "c", "d", "e", "f"}
	slots := make(chan struct{}, 2)
	probe := func(context.Context, int64, string) (*ScheduledTestResult, error) {
		n := active.Add(1)
		for old := peak.Load(); n > old; old = peak.Load() {
			if peak.CompareAndSwap(old, n) {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
		active.Add(-1)
		return &ScheduledTestResult{Status: "success"}, nil
	}
	var wg sync.WaitGroup
	for i := 0; i < 3; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			results := inspectAccountHealthModels(context.Background(), 1, models, time.Second, slots, probe)
			require.Len(t, results, 6)
		}()
	}
	wg.Wait()
	require.Equal(t, int32(2), peak.Load())
}

type refusingMonitorLock struct{}

func (*refusingMonitorLock) TryAcquireLeaderLock(context.Context, string, string, time.Duration) (bool, error) {
	return false, nil
}
func (*refusingMonitorLock) ReleaseLeaderLock(context.Context, string, string) error { return nil }
func TestAccountHealthMonitorSettingsAndSingleFlight(t *testing.T) {
	s, _ := newTestMonitor()
	view, err := s.Get(context.Background())
	require.NoError(t, err)
	expected := DefaultAccountHealthMonitorConfig()
	expected.Enabled = true
	require.Equal(t, expected, view.Config)
	invalid := view.Config
	invalid.IntervalMinutes = 1
	_, err = s.Configure(context.Background(), invalid)
	require.Error(t, err)
	invalid = view.Config
	invalid.Recipient = "a@example.com\r\nBcc: victim@example.com"
	_, err = s.Configure(context.Background(), invalid)
	require.Error(t, err)
	s.lock = &refusingMonitorLock{}
	require.Error(t, s.RunNow(context.Background()))
	s.lock = nil
	started := make(chan struct{}, 1)
	s.probe = func(ctx context.Context, _ int64, _ string) (*ScheduledTestResult, error) {
		select {
		case started <- struct{}{}:
		default:
		}
		<-ctx.Done()
		return nil, ctx.Err()
	}
	s.Start()
	defer s.Stop()
	require.NoError(t, s.RunNow(context.Background()))
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("not started")
	}
	require.Error(t, s.RunNow(context.Background()))
	config := view.Config
	config.Enabled = false
	_, err = s.Configure(context.Background(), config)
	require.NoError(t, err)
	stillRunning, err := s.Get(context.Background())
	require.NoError(t, err)
	require.True(t, stillRunning.State.Running, "automatic switch must not cancel a manual request")
	s.stop()
	require.Eventually(t, func() bool { v, err := s.Get(context.Background()); return err == nil && !v.State.Running }, time.Second, 5*time.Millisecond)
	require.Error(t, s.RunNow(context.Background()))
}

func TestAccountHealthSweepMultipleModelsPersistsAlternatives(t *testing.T) {
	s, repo := newTestMonitor()
	s.probe = func(_ context.Context, _ int64, model string) (*ScheduledTestResult, error) {
		if model == "gpt-6.1-sol" {
			return &ScheduledTestResult{Status: "failed", ErrorMessage: "403"}, nil
		}
		return &ScheduledTestResult{Status: "success", LatencyMs: 10}, nil
	}
	sweepRepo := &fakeSweepRepo{}
	sweepService := NewAccountHealthSweepService(sweepRepo, repo, nil, nil)
	sweepService.SetProbeForTest(s.probe)
	account, _ := repo.GetByID(context.Background(), 1)
	sweep := &AccountHealthSweep{ID: 1, TimeoutMs: 1000, SlowThresholdMs: 20000}
	sweepService.probeAccountModels(context.Background(), sweep, account, []string{"gpt-6.1-sol", "gpt-6.2sol"}, make(chan struct{}, 2))
	items, _ := sweepRepo.ListItems(context.Background(), 1)
	require.Len(t, items, 1)
	require.Equal(t, HealthSweepVerdictHealthy, items[0].Verdict)
	require.Equal(t, "gpt-6.2sol", items[0].ProbeModel)
	require.Equal(t, 10, items[0].LatencyMs)
	account, _ = repo.GetByID(context.Background(), 1)
	require.False(t, account.IsModelSupported("gpt-6.1-sol"))
	require.False(t, account.IsModelSupported("gpt-6.1sol-high"))
	require.True(t, account.IsModelSupported("gpt-6.2sol"))
	require.True(t, account.Schedulable)
	encoded, err := json.Marshal(account.Extra[accountHealthResultsKey])
	require.NoError(t, err)
	require.Contains(t, string(encoded), "gpt-6.2sol")
	models := filterHealthBlockedModelIDs([]Account{*account}, []string{"gpt-6.1-sol", "gpt-6.2sol"})
	sort.Strings(models)
	require.Equal(t, []string{"gpt-6.2sol"}, models)
}

func TestAccountHealthMonitorSelectedGroupsAndOutageDeduplication(t *testing.T) {
	s, repo := newTestMonitor()
	s.groups = &monitorGroups{groups: []Group{{ID: 1, Name: "first"}, {ID: 2, Name: "second"}}}
	repo.groups[2] = []int64{1}
	s.probe = func(context.Context, int64, string) (*ScheduledTestResult, error) {
		return &ScheduledTestResult{Status: "failed", ErrorMessage: "403"}, nil
	}
	emails := []string{}
	s.send = func(_ context.Context, _, _, body string) error { emails = append(emails, body); return nil }
	config := DefaultAccountHealthMonitorConfig()
	groups, err := s.scan(context.Background(), config, nil)
	require.NoError(t, err)
	require.Empty(t, emails, "empty and legacy selections must not notify all groups")
	require.True(t, groups[0].Outage)
	config.NotificationGroupIDs = []int64{1, 1}
	view, err := s.Configure(context.Background(), config)
	require.NoError(t, err)
	require.Equal(t, []int64{1}, view.Config.NotificationGroupIDs)
	groups, err = s.scan(context.Background(), config, groups)
	require.NoError(t, err)
	require.Len(t, emails, 1)
	require.Contains(t, emails[0], "first")
	require.Nil(t, groups[1].NotifiedAt)
	groups, err = s.scan(context.Background(), config, groups)
	require.NoError(t, err)
	require.Len(t, emails, 1)
	config.NotificationGroupIDs = []int64{1, 2}
	_, err = s.Configure(context.Background(), config)
	require.NoError(t, err)
	_, err = s.scan(context.Background(), config, groups)
	require.NoError(t, err)
	require.Len(t, emails, 2)
	require.Contains(t, emails[1], "second")
}

func TestAccountHealthMonitorRechecksNotificationSelectionDuringScan(t *testing.T) {
	s, _ := newTestMonitor()
	config := DefaultAccountHealthMonitorConfig()
	config.NotificationGroupIDs = []int64{1}
	_, err := s.Configure(context.Background(), config)
	require.NoError(t, err)
	s.discover = func(ctx context.Context, _ *Account) ([]string, error) {
		latest := config
		latest.NotificationGroupIDs = []int64{}
		_, err := s.Configure(ctx, latest)
		return []string{"model"}, err
	}
	s.probe = func(context.Context, int64, string) (*ScheduledTestResult, error) {
		return &ScheduledTestResult{Status: "failed"}, nil
	}
	s.send = func(context.Context, string, string, string) error {
		t.Error("deselected group received an email")
		return nil
	}
	groups, err := s.scan(context.Background(), config, nil)
	require.NoError(t, err)
	require.True(t, groups[0].Outage)
	require.Nil(t, groups[0].NotifiedAt)
	config.NotificationGroupIDs = []int64{0}
	_, err = s.Configure(context.Background(), config)
	require.Error(t, err)
}

func TestAccountHealthMonitorScheduledScanRespectsIndependentSwitch(t *testing.T) {
	for _, enabled := range []bool{true, false} {
		s, _ := newTestMonitor()
		config := DefaultAccountHealthMonitorConfig()
		config.Enabled = enabled
		config.ProbeMode = "full"
		_, err := s.Configure(context.Background(), config)
		require.NoError(t, err)
		start := time.Now().Add(-181 * time.Minute)
		finish := start.Add(5 * time.Minute)
		require.NoError(t, s.saveState(context.Background(), AccountHealthMonitorState{StartedAt: &start, FinishedAt: &finish}))
		probed := false
		s.probe = func(context.Context, int64, string) (*ScheduledTestResult, error) {
			probed = true
			return &ScheduledTestResult{Status: "success"}, nil
		}
		s.tick()
		s.runs.Wait()
		require.Equal(t, enabled, probed)
		view, err := s.Get(context.Background())
		require.NoError(t, err)
		require.True(t, view.Config.Passive.Enabled)
		if enabled {
			require.NotNil(t, view.State.NextRunAt)
		} else {
			require.Nil(t, view.State.NextRunAt)
		}
	}
}

func TestAccountHealthMonitorKnownRecoveryClearsOutageWithUnknownPeer(t *testing.T) {
	s, repo := newTestMonitor()
	repo.accounts[2] = Account{ID: 2, Name: "unknown", Platform: PlatformOpenAI, Status: StatusActive, Schedulable: true}
	repo.groups[1] = []int64{1, 2}
	s.discover = func(_ context.Context, a *Account) ([]string, error) {
		if a.ID == 2 {
			return nil, errors.New("catalog failed")
		}
		return []string{"gpt-6.2sol"}, nil
	}
	s.probe = func(context.Context, int64, string) (*ScheduledTestResult, error) {
		return &ScheduledTestResult{Status: "success"}, nil
	}
	previous := time.Now()
	groups, err := s.scan(context.Background(), DefaultAccountHealthMonitorConfig(), []AccountHealthMonitorGroup{{ID: 1, Outage: true, NotifiedAt: &previous}})
	require.NoError(t, err)
	require.Equal(t, 1, groups[0].Healthy)
	require.Equal(t, 1, groups[0].Unknown)
	require.Nil(t, groups[0].NotifiedAt)
}

func TestAccountHealthProbeGrokDoesNotCoolDownEntireAccount(t *testing.T) {
	ctx := context.WithValue(context.Background(), accountHealthProbeContextKey{}, true)
	svc := &AccountTestService{accountRepo: &monitorAccounts{}}
	resp := &http.Response{StatusCode: 403, Header: http.Header{}, Body: io.NopCloser(strings.NewReader("model entitlement denied"))}
	svc.observeGrokTestResponse(ctx, &Account{ID: 1, Platform: PlatformGrok}, resp)
	body, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.Equal(t, "model entitlement denied", string(body))
}

func TestAccountHealthModelDiscoveryMatchesPassthroughAndOriginalMapping(t *testing.T) {
	gateway := newCodexModelsAPIKeyTestService(&codexModelsHTTPUpstreamStub{do: func(_ *http.Request, _ string, _ int64, _ int) (*http.Response, error) {
		return ordinaryModelsUpstreamResponse(`{"data":[{"id":"gpt-6.1-sol"},{"id":"gpt-6.2sol"}]}`), nil
	}})
	account := newCodexModelsAPIKeyTestAccount("https://health-models.example/v1")
	account.Extra = map[string]any{"openai_passthrough": true}
	account.Credentials["model_mapping"] = map[string]any{"old-alias": "old-target"}
	models, err := discoverAccountHealthModels(context.Background(), &AccountTestService{openaiGatewayService: gateway}, account)
	require.NoError(t, err)
	require.Equal(t, []string{"gpt-6.1-sol", "gpt-6.2sol"}, models)
	account.Extra["openai_passthrough"] = false
	models, err = discoverAccountHealthModels(context.Background(), nil, account)
	require.NoError(t, err)
	require.Equal(t, []string{"old-alias"}, models)
	grok := &Account{Platform: PlatformGrok, Type: AccountTypeAPIKey, Credentials: map[string]any{}}
	models, err = discoverAccountHealthModels(context.Background(), nil, grok)
	require.NoError(t, err)
	require.Less(t, len(models), 30)
}

func TestAccountHealthIsolationCoversOtherAliasesOfFailedTarget(t *testing.T) {
	_, repo := newTestMonitor()
	account := Account{ID: 1, Platform: PlatformGemini, Credentials: map[string]any{"model_mapping": map[string]any{"bad-alias": "bad-target", "other-alias": "bad-target", "good-alias": "good-target"}}, Extra: map[string]any{}}
	results := []AccountModelHealthResult{{ModelID: "bad-alias", Healthy: false, Attempts: 1}, {ModelID: "good-alias", Healthy: true, Attempts: 1}}
	require.NoError(t, persistAccountHealthModels(context.Background(), repo, &account, results))
	saved, _ := repo.GetByID(context.Background(), 1)
	account.Extra = saved.Extra
	require.True(t, account.IsHealthProbeModelBlocked("bad-alias"))
	require.True(t, account.IsHealthProbeModelBlocked("other-alias"))
	require.False(t, account.IsHealthProbeModelBlocked("good-alias"))
}

func TestAccountHealthPassthroughPreservesIndependentWireModelNames(t *testing.T) {
	_, repo := newTestMonitor()
	account := repo.accounts[1]
	account.Extra = map[string]any{"openai_passthrough": true}
	repo.accounts[1] = account
	results := []AccountModelHealthResult{{ModelID: "gpt-6.1sol", Healthy: false, Attempts: 1}, {ModelID: "gpt-6.1-sol", Healthy: true, Attempts: 1}}
	require.NoError(t, persistAccountHealthModels(context.Background(), repo, &account, results))
	saved, _ := repo.GetByID(context.Background(), 1)
	require.True(t, saved.IsHealthProbeModelBlocked("gpt-6.1sol"))
	require.False(t, saved.IsHealthProbeModelBlocked("gpt-6.1-sol"))
}
