package service

import (
	"context"
	"fmt"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// ---------- fakes ----------

type fakeSweepRepo struct {
	mu      sync.Mutex
	sweep   *AccountHealthSweep
	items   []AccountHealthSweepItem
	updated []AccountHealthSweep
}

func (r *fakeSweepRepo) CreateSweep(_ context.Context, sweep *AccountHealthSweep) (*AccountHealthSweep, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	sweep.ID = 1
	r.sweep = sweep
	return sweep, nil
}

func (r *fakeSweepRepo) GetSweep(_ context.Context, _ int64) (*AccountHealthSweep, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.sweep == nil {
		return nil, ErrAccountHealthSweepNotFound
	}
	copyOf := *r.sweep
	return &copyOf, nil
}

func (r *fakeSweepRepo) UpdateSweep(_ context.Context, sweep *AccountHealthSweep) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	copyOf := *sweep
	r.sweep = &copyOf
	r.updated = append(r.updated, copyOf)
	return nil
}

func (r *fakeSweepRepo) ListItems(_ context.Context, _ int64) ([]AccountHealthSweepItem, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]AccountHealthSweepItem, len(r.items))
	copy(out, r.items)
	return out, nil
}

func (r *fakeSweepRepo) SaveItem(_ context.Context, item *AccountHealthSweepItem) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.items = append(r.items, *item)
	return nil
}

func (r *fakeSweepRepo) RecoverInterruptedSweeps(context.Context, string) (int64, error) {
	return 0, nil
}

func (r *fakeSweepRepo) DeleteSweepsBefore(context.Context, time.Time) (int64, error) { return 0, nil }

type fakeSweepAccountRepo struct {
	AccountRepository
	accounts      map[int64]*Account
	groupAccounts []Account
	deleted       []int64
	schedulable   map[int64]bool
}

func (r *fakeSweepAccountRepo) ListByGroup(context.Context, int64) ([]Account, error) {
	return r.groupAccounts, nil
}

func (r *fakeSweepAccountRepo) GetByIDs(_ context.Context, ids []int64) ([]*Account, error) {
	out := make([]*Account, 0, len(ids))
	for _, id := range ids {
		if account, ok := r.accounts[id]; ok {
			out = append(out, account)
		}
	}
	return out, nil
}

func (r *fakeSweepAccountRepo) SetSchedulable(_ context.Context, id int64, schedulable bool) error {
	r.schedulable[id] = schedulable
	return nil
}

func (r *fakeSweepAccountRepo) Delete(_ context.Context, id int64) error {
	r.deleted = append(r.deleted, id)
	return nil
}

func (r *fakeSweepAccountRepo) ListShadowsByParent(context.Context, int64) ([]*Account, error) {
	return nil, nil
}

// ---------- helpers ----------

func newSweepFixture(t *testing.T, accounts []Account, probe healthSweepProbe) (*AccountHealthSweepService, *fakeSweepRepo, *fakeSweepAccountRepo) {
	t.Helper()
	sweepRepo := &fakeSweepRepo{}
	byID := make(map[int64]*Account, len(accounts))
	for i := range accounts {
		byID[accounts[i].ID] = &accounts[i]
	}
	accountRepo := &fakeSweepAccountRepo{
		accounts:      byID,
		groupAccounts: accounts,
		schedulable:   map[int64]bool{},
	}
	svc := NewAccountHealthSweepService(sweepRepo, accountRepo, nil, nil)
	svc.probe = probe
	return svc, sweepRepo, accountRepo
}

func okResult(latencyMs int64) (*ScheduledTestResult, error) {
	return &ScheduledTestResult{Status: "success", LatencyMs: latencyMs}, nil
}

func failedResult(message string, status int) (*ScheduledTestResult, error) {
	return &ScheduledTestResult{Status: "failed", ErrorMessage: message, HTTPStatus: status}, nil
}

// ---------- tests ----------

func TestHealthSweepProbesOnlySelectedGroupAccounts(t *testing.T) {
	accounts := []Account{
		{ID: 1, Name: "healthy", Platform: PlatformOpenAI, Status: StatusActive, Schedulable: true},
		{ID: 2, Name: "selected", Platform: PlatformOpenAI, Status: StatusActive, Schedulable: true},
		{ID: 3, Name: "also selected", Platform: PlatformOpenAI, Status: StatusActive, Schedulable: true},
	}
	for _, ids := range [][]int64{{2}, {2, 3, 2}} {
		t.Run(fmt.Sprint(ids), func(t *testing.T) {
			var mu sync.Mutex
			probed := []int64{}
			svc, repo, _ := newSweepFixture(t, accounts, func(_ context.Context, id int64, model string) (*ScheduledTestResult, error) {
				mu.Lock()
				probed = append(probed, id)
				mu.Unlock()
				return okResult(100)
			})
			_, err := svc.CreateAndStart(context.Background(), CreateAccountHealthSweepInput{GroupID: 9, AccountIDs: ids})
			require.NoError(t, err)
			require.Eventually(t, func() bool {
				current, _ := repo.GetSweep(context.Background(), 1)
				return current != nil && current.Status == HealthSweepStatusCompleted
			}, 5*time.Second, 10*time.Millisecond)
			want := []int64{2}
			if len(ids) > 1 {
				want = append(want, 3)
			}
			mu.Lock()
			require.ElementsMatch(t, want, probed)
			mu.Unlock()
			detail, err := svc.GetDetail(context.Background(), 1)
			require.NoError(t, err)
			require.Equal(t, len(want), detail.Progress.Total)
			require.Len(t, detail.Items, len(want))
		})
	}
}

func TestHealthSweepRejectsInvalidSelectionBeforeStarting(t *testing.T) {
	for _, ids := range [][]int64{{}, {0}, {-1}, {99}, {1, 99}} {
		t.Run(fmt.Sprint(ids), func(t *testing.T) {
			svc, repo, _ := newSweepFixture(t, []Account{{ID: 1}}, func(context.Context, int64, string) (*ScheduledTestResult, error) {
				t.Error("invalid selection must not send any probe")
				return okResult(100)
			})
			_, err := svc.CreateAndStart(context.Background(), CreateAccountHealthSweepInput{GroupID: 9, AccountIDs: ids})
			require.Error(t, err)
			require.Nil(t, repo.sweep)
		})
	}
}

func TestHealthSweepBucketsByOutcome(t *testing.T) {
	accounts := []Account{
		{ID: 1, Name: "fast", Platform: PlatformOpenAI, Status: StatusActive, Schedulable: true},
		{ID: 2, Name: "slow", Platform: PlatformOpenAI, Status: StatusActive, Schedulable: true},
		{ID: 3, Name: "forbidden", Platform: PlatformOpenAI, Status: StatusActive, Schedulable: true},
		{ID: 4, Name: "disabled", Platform: PlatformOpenAI, Status: StatusDisabled, Schedulable: false},
	}

	probe := func(_ context.Context, accountID int64, _ string) (*ScheduledTestResult, error) {
		switch accountID {
		case 1:
			return okResult(800)
		case 2:
			return okResult(25000)
		case 3:
			return failedResult("API returned 403: forbidden", 403)
		}
		t.Fatalf("account %d should have been skipped", accountID)
		return nil, nil
	}

	svc, repo, _ := newSweepFixture(t, accounts, probe)
	sweep, err := svc.CreateAndStart(context.Background(), CreateAccountHealthSweepInput{GroupID: 9})
	require.NoError(t, err)
	require.NotZero(t, sweep.ID)

	// run() is launched in the background; wait for the terminal state.
	require.Eventually(t, func() bool {
		current, _ := repo.GetSweep(context.Background(), 1)
		return current != nil && current.Status == HealthSweepStatusCompleted
	}, 5*time.Second, 10*time.Millisecond)

	final, err := repo.GetSweep(context.Background(), 1)
	require.NoError(t, err)
	require.Equal(t, 4, final.Total)
	require.Equal(t, 1, final.HealthyCount)
	require.Equal(t, 1, final.SlowCount)
	require.Equal(t, 1, final.FailedCount)
	require.Equal(t, 1, final.SkippedCount)
	// succeeded counts slow + healthy: the probe worked.
	require.Equal(t, 2, final.Succeeded)

	items, err := repo.ListItems(context.Background(), 1)
	require.NoError(t, err)
	require.Len(t, items, 4)

	byAccount := map[int64]AccountHealthSweepItem{}
	for _, item := range items {
		byAccount[item.AccountID] = item
	}
	require.Equal(t, HealthSweepVerdictHealthy, byAccount[1].Verdict)
	require.Equal(t, HealthSweepVerdictSlow, byAccount[2].Verdict)
	require.Equal(t, HealthSweepVerdictFailed, byAccount[3].Verdict)
	require.Equal(t, HealthSweepErrorUpstreamForbidden, byAccount[3].ErrorCategory)
	require.NotNil(t, byAccount[3].HTTPStatus)
	require.Equal(t, 403, *byAccount[3].HTTPStatus)
	require.Equal(t, HealthSweepVerdictSkipped, byAccount[4].Verdict)
	require.Equal(t, "not_schedulable", byAccount[4].ErrorCategory)
}

func TestHealthSweepUsesPerAccountProbeModelsAndSkipsMissingSelections(t *testing.T) {
	accounts := []Account{
		{ID: 21, Name: "selected", Platform: PlatformOpenAI, Status: StatusActive, Schedulable: true},
		{ID: 22, Name: "unmatched", Platform: PlatformOpenAI, Status: StatusActive, Schedulable: true},
	}
	var probedModels sync.Map
	probe := func(_ context.Context, accountID int64, modelID string) (*ScheduledTestResult, error) {
		probedModels.Store(accountID, modelID)
		return okResult(100)
	}
	svc, repo, _ := newSweepFixture(t, accounts, probe)
	_, err := svc.CreateAndStart(context.Background(), CreateAccountHealthSweepInput{
		GroupID: 9,
		AccountModelIDs: map[string]string{
			"21": "gpt-5.5",
			"22": "",
		},
	})
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		current, _ := repo.GetSweep(context.Background(), 1)
		return current != nil && current.Status == HealthSweepStatusCompleted
	}, 5*time.Second, 10*time.Millisecond)

	model, found := probedModels.Load(int64(21))
	require.True(t, found)
	require.Equal(t, "gpt-5.5", model)
	_, found = probedModels.Load(int64(22))
	require.False(t, found, "an account without a resolved model must not send a probe")

	items, err := repo.ListItems(context.Background(), 1)
	require.NoError(t, err)
	require.Len(t, items, 2)
	byAccount := map[int64]AccountHealthSweepItem{}
	for _, item := range items {
		byAccount[item.AccountID] = item
	}
	require.Equal(t, "gpt-5.5", byAccount[21].ProbeModel)
	require.Equal(t, HealthSweepVerdictSkipped, byAccount[22].Verdict)
	require.Equal(t, "no_compatible_model", byAccount[22].ErrorCategory)
}

func TestHealthSweepIsolatesProbePanics(t *testing.T) {
	accounts := []Account{
		{ID: 1, Name: "ok", Status: StatusActive, Schedulable: true},
		{ID: 2, Name: "boom", Status: StatusActive, Schedulable: true},
	}
	probe := func(_ context.Context, accountID int64, _ string) (*ScheduledTestResult, error) {
		if accountID == 2 {
			panic("upstream client exploded")
		}
		return okResult(100)
	}

	svc, repo, _ := newSweepFixture(t, accounts, probe)
	_, err := svc.CreateAndStart(context.Background(), CreateAccountHealthSweepInput{GroupID: 9})
	require.NoError(t, err)

	require.Eventually(t, func() bool {
		current, _ := repo.GetSweep(context.Background(), 1)
		return current != nil && current.Status == HealthSweepStatusCompleted
	}, 5*time.Second, 10*time.Millisecond)

	items, err := repo.ListItems(context.Background(), 1)
	require.NoError(t, err)
	require.Len(t, items, 2)
	byAccount := map[int64]AccountHealthSweepItem{}
	for _, item := range items {
		byAccount[item.AccountID] = item
	}
	require.Equal(t, HealthSweepVerdictHealthy, byAccount[1].Verdict)
	require.Equal(t, HealthSweepVerdictFailed, byAccount[2].Verdict, "a panic must not abort the batch")
}

func TestApplySweepDryRunDoesNotWrite(t *testing.T) {
	accounts := []Account{
		{ID: 1, Name: "bad", Status: StatusActive, Schedulable: true},
	}
	probe := func(context.Context, int64, string) (*ScheduledTestResult, error) {
		return failedResult("API returned 502: bad gateway", 502)
	}
	svc, repo, accountRepo := newSweepFixture(t, accounts, probe)

	_, err := svc.CreateAndStart(context.Background(), CreateAccountHealthSweepInput{GroupID: 9})
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		current, _ := repo.GetSweep(context.Background(), 1)
		return current != nil && current.Status == HealthSweepStatusCompleted
	}, 5*time.Second, 10*time.Millisecond)

	result, err := svc.ApplySweep(context.Background(), ApplyHealthSweepInput{
		SweepID: 1, Verdict: HealthSweepVerdictFailed, Action: HealthSweepActionDelete, DryRun: true,
	})
	require.NoError(t, err)
	require.Equal(t, []int64{1}, result.WouldAffect)
	require.Empty(t, accountRepo.deleted, "dry run must not delete")
}

func TestApplySweepRequiresMatchingConfirmCount(t *testing.T) {
	accounts := []Account{{ID: 1, Name: "bad", Status: StatusActive, Schedulable: true}}
	probe := func(context.Context, int64, string) (*ScheduledTestResult, error) {
		return failedResult("API returned 502: bad gateway", 502)
	}
	svc, repo, _ := newSweepFixture(t, accounts, probe)
	_, err := svc.CreateAndStart(context.Background(), CreateAccountHealthSweepInput{GroupID: 9})
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		current, _ := repo.GetSweep(context.Background(), 1)
		return current != nil && current.Status == HealthSweepStatusCompleted
	}, 5*time.Second, 10*time.Millisecond)

	_, err = svc.ApplySweep(context.Background(), ApplyHealthSweepInput{
		SweepID: 1, Verdict: HealthSweepVerdictFailed, Action: HealthSweepActionDelete, ConfirmCount: 5,
	})
	require.Error(t, err)
}

func TestApplySweepDisableAndDelete(t *testing.T) {
	accounts := []Account{
		{ID: 1, Name: "bad", Status: StatusActive, Schedulable: true},
		{ID: 2, Name: "bad2", Status: StatusActive, Schedulable: true},
	}
	probe := func(context.Context, int64, string) (*ScheduledTestResult, error) {
		return failedResult("API returned 403: forbidden", 403)
	}
	svc, repo, accountRepo := newSweepFixture(t, accounts, probe)
	_, err := svc.CreateAndStart(context.Background(), CreateAccountHealthSweepInput{GroupID: 9})
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		current, _ := repo.GetSweep(context.Background(), 1)
		return current != nil && current.Status == HealthSweepStatusCompleted
	}, 5*time.Second, 10*time.Millisecond)

	result, err := svc.ApplySweep(context.Background(), ApplyHealthSweepInput{
		SweepID: 1, Verdict: HealthSweepVerdictFailed, Action: HealthSweepActionDisable, ConfirmCount: 2,
	})
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{1, 2}, result.AppliedIDs)
	require.False(t, accountRepo.schedulable[1])
	require.False(t, accountRepo.schedulable[2])

	result, err = svc.ApplySweep(context.Background(), ApplyHealthSweepInput{
		SweepID: 1, Verdict: HealthSweepVerdictFailed, Action: HealthSweepActionDelete, ConfirmCount: 2,
	})
	require.NoError(t, err)
	require.ElementsMatch(t, []int64{1, 2}, result.AppliedIDs)
	require.ElementsMatch(t, []int64{1, 2}, accountRepo.deleted)
}

func TestApplySweepRejectsBucketsOutsideAllowedList(t *testing.T) {
	items := []AccountHealthSweepItem{
		{AccountID: 1, Verdict: HealthSweepVerdictFailed},
		{AccountID: 2, Verdict: HealthSweepVerdictSlow},
	}
	targets, skipped, reasons := selectHealthSweepTargets(items, HealthSweepVerdictFailed, []int64{2})
	require.Empty(t, targets)
	require.Equal(t, []int64{2}, skipped)
	require.Len(t, reasons, 1)
}

func TestApplySweepCanDeleteSkippedUnschedulableAccounts(t *testing.T) {
	accounts := []Account{{
		ID: 31, Name: "disabled", Status: StatusDisabled, Schedulable: false,
	}}
	probe := func(context.Context, int64, string) (*ScheduledTestResult, error) {
		t.Fatal("a disabled account must not be probed")
		return nil, nil
	}
	svc, repo, accountRepo := newSweepFixture(t, accounts, probe)
	_, err := svc.CreateAndStart(context.Background(), CreateAccountHealthSweepInput{GroupID: 9})
	require.NoError(t, err)
	require.Eventually(t, func() bool {
		current, _ := repo.GetSweep(context.Background(), 1)
		return current != nil && current.Status == HealthSweepStatusCompleted
	}, 5*time.Second, 10*time.Millisecond)

	preview, err := svc.ApplySweep(context.Background(), ApplyHealthSweepInput{
		SweepID: 1, Verdict: HealthSweepVerdictSkipped, AccountIDs: []int64{31},
		Action: HealthSweepActionDelete, DryRun: true,
	})
	require.NoError(t, err)
	require.Equal(t, []int64{31}, preview.WouldAffect)
	require.Empty(t, accountRepo.deleted)

	result, err := svc.ApplySweep(context.Background(), ApplyHealthSweepInput{
		SweepID: 1, Verdict: HealthSweepVerdictSkipped, AccountIDs: []int64{31},
		Action: HealthSweepActionDelete, ConfirmCount: 1,
	})
	require.NoError(t, err)
	require.Equal(t, []int64{31}, result.AppliedIDs)
	require.Equal(t, []int64{31}, accountRepo.deleted)
}

func TestApplySweepReturnsEmptyArraysInsteadOfNull(t *testing.T) {
	svc, repo, _ := newSweepFixture(t, nil, nil)
	repo.sweep = &AccountHealthSweep{ID: 1, Status: HealthSweepStatusCompleted}
	repo.items = []AccountHealthSweepItem{{AccountID: 1, Verdict: HealthSweepVerdictFailed}}
	result, err := svc.ApplySweep(context.Background(), ApplyHealthSweepInput{
		SweepID: 1, Verdict: HealthSweepVerdictFailed, AccountIDs: []int64{1},
		Action: HealthSweepActionDelete, DryRun: true,
	})
	require.NoError(t, err)
	require.NotNil(t, result.WouldAffect)
	require.NotNil(t, result.SkippedIDs)
	require.NotNil(t, result.SkippedWhy)
}

func TestNormalizeHealthSweepInputKeepsTimeoutAboveThreshold(t *testing.T) {
	normalized := normalizeHealthSweepInput(CreateAccountHealthSweepInput{
		Concurrency:     999,
		SlowThresholdMs: 20000,
		TimeoutMs:       1000,
	})
	require.Equal(t, HealthSweepMaxConcurrency, normalized.Concurrency)
	require.Greater(t, normalized.TimeoutMs, normalized.SlowThresholdMs,
		"a timeout below the slow threshold would turn slow accounts into failures")
}
