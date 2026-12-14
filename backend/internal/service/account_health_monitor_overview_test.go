package service

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAccountHealthMonitorOverviewScopesGroupsAndRedactsAccountDetails(t *testing.T) {
	s, repo := newTestMonitor()
	repo.accounts[77] = Account{ID: 77, Name: "secret-account", Status: StatusActive, Schedulable: true}
	repo.accounts[78] = Account{ID: 78, Name: "other-secret", Status: StatusActive, Extra: map[string]any{AccountHealthAutoDisabledKey: true}}
	repo.groups[1] = []int64{77, 78}
	now := time.Now().UTC()
	state := AccountHealthMonitorState{FinishedAt: &now, Error: "private scan error", Groups: []AccountHealthMonitorGroup{
		{ID: 1, Name: "old-name", Total: 2, Healthy: 1, NotificationError: "private SMTP error", Accounts: []AccountHealthMonitorAccount{
			{ID: 77, Name: "secret-account", State: "healthy", Schedulable: true, Error: "private upstream error", Models: []AccountModelHealthResult{{ModelID: "good", Healthy: true, Attempts: 1}, {ModelID: "bad", Attempts: 2}, {ModelID: "not-allowed", Healthy: true, Attempts: 1}}},
			{ID: 78, Name: "other-secret", State: "unhealthy", Models: []AccountModelHealthResult{{ModelID: "good", Attempts: 2}}},
		}},
		{ID: 2, Name: "hidden-group", Total: 8, Healthy: 8},
	}}
	require.NoError(t, s.saveState(context.Background(), state))
	visible := []Group{{ID: 1, Name: "visible-group", ModelAllowlist: GroupModelAllowlist{Enabled: true, Models: []string{"good", "bad"}}}}
	view, err := s.GetOverview(context.Background(), visible)
	require.NoError(t, err)
	require.Len(t, view.Groups, 1)
	require.Equal(t, "visible-group", view.Groups[0].Name)
	require.Equal(t, 1, view.Groups[0].Healthy)
	require.Equal(t, 2, view.Groups[0].Total)
	require.True(t, view.Groups[0].Checked)
	require.Equal(t, []AccountHealthMonitorModel{{ModelID: "bad", Status: "unavailable"}, {ModelID: "good", Status: "available"}}, view.Groups[0].Models)
	body, err := json.Marshal(view)
	require.NoError(t, err)
	for _, secret := range []string{"secret-account", "other-secret", "hidden-group", "private", "accounts", "recipient", "smtp", "error", "not-allowed"} {
		require.NotContains(t, string(body), secret)
	}
	require.Zero(t, repo.writes, "user reads must never probe or change accounts")
	empty, err := s.GetOverview(context.Background(), nil)
	require.NoError(t, err)
	require.Empty(t, empty.Groups)
}

func TestAccountHealthMonitorOverviewUnscannedAndUnknownGroupsStayPending(t *testing.T) {
	s, repo := newTestMonitor()
	repo.groups[1] = []int64{}
	for i := int64(1); i <= 20; i++ {
		repo.accounts[i] = Account{ID: i, Status: StatusActive, Schedulable: true}
		repo.groups[1] = append(repo.groups[1], i)
	}
	visible := []Group{{ID: 1, Name: "pending", AccountCount: 20, ModelAllowlist: GroupModelAllowlist{Enabled: true, Models: []string{"good"}}}}
	view, err := s.GetOverview(context.Background(), visible)
	require.NoError(t, err)
	require.False(t, view.Groups[0].Checked)
	require.Equal(t, 20, view.Groups[0].Total)
	require.Equal(t, "unknown", view.Groups[0].Models[0].Status)
	now := time.Now()
	require.NoError(t, s.saveState(context.Background(), AccountHealthMonitorState{FinishedAt: &now, Groups: []AccountHealthMonitorGroup{{ID: 1, Total: 20, Unknown: 1}}}))
	view, err = s.GetOverview(context.Background(), visible)
	require.NoError(t, err)
	require.False(t, view.Groups[0].Checked)
	require.Equal(t, "unknown", view.Groups[0].Models[0].Status)
}

func TestAccountHealthMonitorOverviewShowsRunningAndScheduledTimes(t *testing.T) {
	s, _ := newTestMonitor()
	start := time.Date(2026, 12, 11, 8, 0, 0, 0, time.UTC)
	last := start.Add(-10 * time.Minute)
	state := AccountHealthMonitorState{Running: true, StartedAt: &start, FinishedAt: &last}
	require.NoError(t, s.saveState(context.Background(), state))
	view, err := s.GetOverview(context.Background(), nil)
	require.NoError(t, err)
	require.True(t, view.Enabled)
	require.True(t, view.Running)
	require.Equal(t, start, *view.StartedAt)
	require.Equal(t, last, *view.CheckedAt, "retain the last completed results timestamp during probes")
	require.Nil(t, view.NextRunAt)
	finish := start.Add(5 * time.Minute)
	state.Running = false
	state.FinishedAt = &finish
	require.NoError(t, s.saveState(context.Background(), state))
	view, err = s.GetOverview(context.Background(), nil)
	require.NoError(t, err)
	require.NotNil(t, view.NextRunAt)
	require.True(t, view.PassiveEnabled)
}

func TestAccountHealthMonitorModelsMergeAliasesAcrossSources(t *testing.T) {
	now := time.Now().UTC()
	failed := AccountHealthMonitorAccount{State: "unhealthy", Models: []AccountModelHealthResult{{ModelID: "claude-fable-5-2", Attempts: 2, CheckedAt: now}}}
	working := AccountHealthMonitorAccount{State: "healthy", Schedulable: true, Models: []AccountModelHealthResult{{ModelID: "claude-fable-5.2", Healthy: true, Attempts: 1, CheckedAt: now.Add(-time.Minute), Source: "real_request"}}}
	group := &Group{Platform: PlatformAnthropic, ModelAllowlist: GroupModelAllowlist{Enabled: true, Models: []string{"claude-fable-5-2"}}}
	for _, accounts := range [][]AccountHealthMonitorAccount{{failed, working}, {working, failed}} {
		models := summarizeAccountHealthModels(AccountHealthMonitorGroup{Accounts: accounts}, group, true)
		require.Len(t, models, 1)
		require.Equal(t, "claude-fable-5-2", models[0].ModelID)
		require.Equal(t, "available", models[0].Status, "one working account is sufficient, regardless of iteration order")
		require.Equal(t, working.Models[0].CheckedAt, *models[0].CheckedAt, "availability time must come from the working source")
		require.Equal(t, "real_request", models[0].Source)
	}
}

func TestAccountHealthMonitorModelsUseLatestResultPerAccount(t *testing.T) {
	now := time.Now().UTC()
	for _, newestHealthy := range []bool{true, false} {
		older := AccountModelHealthResult{ModelID: "claude-fable-5-2", Healthy: !newestHealthy, Attempts: 1, CheckedAt: now.Add(-time.Minute)}
		newer := AccountModelHealthResult{ModelID: "claude-fable-5.2", Healthy: newestHealthy, Attempts: 1, CheckedAt: now, Source: "real_request"}
		for _, results := range [][]AccountModelHealthResult{{older, newer}, {newer, older}} {
			models := summarizeAccountHealthModels(AccountHealthMonitorGroup{Accounts: []AccountHealthMonitorAccount{{State: "healthy", Schedulable: true, Models: results}}}, &Group{Platform: PlatformAnthropic}, true)
			require.Len(t, models, 1)
			want := "unavailable"
			if newestHealthy {
				want = "available"
			}
			require.Equal(t, want, models[0].Status)
			require.Equal(t, now, *models[0].CheckedAt)
		}
	}
	// Projection must use the same latest result when counting healthy accounts.
	observed := observedAccountModels(Account{ID: 90000001, Platform: PlatformAnthropic}, []AccountModelHealthResult{
		{ModelID: "claude-fable-5-2", Healthy: true, Attempts: 1, CheckedAt: now.Add(-time.Minute)},
		{ModelID: "claude-fable-5.2", Attempts: 1, CheckedAt: now},
	})
	require.Len(t, observed, 1)
	require.False(t, observed[0].Healthy)
}

func TestAccountHealthMonitorModelsPendingSourcesDoNotDeclareOutage(t *testing.T) {
	failed := AccountHealthMonitorAccount{State: "unhealthy", Models: []AccountModelHealthResult{{ModelID: "claude-fable-5-2", Attempts: 2}}}
	pending := AccountHealthMonitorAccount{State: "unknown", Schedulable: true, Models: []AccountModelHealthResult{{ModelID: "claude-fable-5.2", Skipped: true}}}
	group := &Group{Platform: PlatformAnthropic, ModelAllowlist: GroupModelAllowlist{Enabled: true, Models: []string{"claude-fable-5.2"}}}
	for _, accounts := range [][]AccountHealthMonitorAccount{{failed, pending}, {pending, failed}} {
		models := summarizeAccountHealthModels(AccountHealthMonitorGroup{Accounts: accounts}, group, false)
		require.Len(t, models, 1)
		require.Equal(t, "unknown", models[0].Status)
	}
	models := summarizeAccountHealthModels(AccountHealthMonitorGroup{Accounts: []AccountHealthMonitorAccount{failed, failed}}, group, true)
	require.Equal(t, "unavailable", models[0].Status, "allowlist placeholders must not obscure confirmed failures")
	models = summarizeAccountHealthModels(AccountHealthMonitorGroup{Accounts: []AccountHealthMonitorAccount{failed, {State: "unknown", Schedulable: true}}}, group, false)
	require.Equal(t, "unknown", models[0].Status, "an undiscovered active source has not failed every candidate")
}

func TestAccountHealthMonitorModelsDisabledSourcesCannotTurnGreen(t *testing.T) {
	for _, account := range []AccountHealthMonitorAccount{
		{State: "manual_disabled", Schedulable: true},
		{State: "expired", Schedulable: true},
		{State: "healthy", Schedulable: false},
	} {
		account.Models = []AccountModelHealthResult{{ModelID: "claude-fable-5.2", Healthy: true, Attempts: 1}}
		models := summarizeAccountHealthModels(AccountHealthMonitorGroup{Accounts: []AccountHealthMonitorAccount{account}}, nil, true)
		require.Equal(t, "unknown", models[0].Status)
	}
}

func TestAccountHealthMonitorModelIdentityPreservesVariants(t *testing.T) {
	account := AccountHealthMonitorAccount{State: "healthy", Schedulable: true}
	for _, id := range []string{"claude-fable-5-1", "claude-fable-5.1", "claude-fable-5-2", "claude-fable-5.2-thinking", "claude-fable-5-2-20261201", "custom-model-1.2", "custom-model-1-2"} {
		account.Models = append(account.Models, AccountModelHealthResult{ModelID: id, Healthy: true, Attempts: 1})
	}
	models := summarizeAccountHealthModels(AccountHealthMonitorGroup{Accounts: []AccountHealthMonitorAccount{account}}, nil, true)
	require.Len(t, models, 6, "merge version spelling only, retain different versions and variants")
}

func TestAccountHealthMonitorOverviewIncludesPublicMetadataAndDescendingRates(t *testing.T) {
	s, _ := newTestMonitor()
	visible := []Group{{ID: 1, Name: "Basic", Platform: PlatformAnthropic, RateMultiplier: 0.5}, {ID: 2, Name: "Premium", Platform: PlatformOpenAI, RateMultiplier: 3}, {ID: 3, Name: "Free", Platform: PlatformDeepseek, RateMultiplier: 0}}
	view, err := s.GetOverview(context.Background(), visible)
	require.NoError(t, err)
	require.Equal(t, int64(2), view.Groups[0].ID)
	require.Equal(t, PlatformOpenAI, view.Groups[0].Platform)
	require.Equal(t, 3.0, view.Groups[0].RateMultiplier)
	require.Equal(t, int64(3), view.Groups[2].ID)
}

func TestAccountHealthMonitorProjectionUsesCurrentSchedulingState(t *testing.T) {
	for _, blocked := range []string{"cooldown", "rate_limit", "overload", "health_block", "status_error", "unsupported"} {
		t.Run(blocked, func(t *testing.T) {
			s, repo := newTestMonitor()
			now := time.Now().UTC()
			until := now.Add(time.Hour)
			a := repo.accounts[1]
			switch blocked {
			case "cooldown":
				a.TempUnschedulableUntil = &until
			case "rate_limit":
				a.RateLimitResetAt = &until
			case "overload":
				a.OverloadUntil = &until
			case "health_block":
				a.Extra[AccountHealthBlockedModelsKey] = []string{"gpt-6.1-sol"}
			case "status_error":
				a.Status = StatusError
			case "unsupported":
				a.Credentials = map[string]any{"model_mapping": map[string]any{"other-model": "other-model"}}
			}
			repo.accounts[1] = a
			report := AccountHealthMonitorGroup{ID: 1, CheckedAt: &now, Accounts: []AccountHealthMonitorAccount{{ID: 1, State: "healthy", Schedulable: true, Models: []AccountModelHealthResult{{ModelID: "gpt-6.1-sol", Healthy: true, Attempts: 1, CheckedAt: now}}}}}
			projected, err := s.projectGroups(context.Background(), []Group{{ID: 1, Platform: PlatformOpenAI}}, []AccountHealthMonitorGroup{report})
			require.NoError(t, err)
			require.Zero(t, projected[0].Healthy)
			require.Equal(t, "unknown", projected[0].Models[0].Status, "old success cannot advertise a currently blocked source")
			require.Zero(t, repo.writes, "projection is read only")
		})
	}
}
