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
