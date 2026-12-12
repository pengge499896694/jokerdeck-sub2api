package service

import (
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

func TestAccountPoolCoverageCountsSupportAndSchedulingSeparately(t *testing.T) {
	group := &Group{ID: 7, Status: StatusActive, ModelAllowlist: GroupModelAllowlist{Enabled: true, Models: []string{"a", "b"}}}
	accounts := []Account{
		{ID: 1, Status: StatusActive, Schedulable: true, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Credentials: map[string]any{"model_mapping": map[string]any{"a": "a", "b": "b"}}, Extra: map[string]any{AccountHealthBlockedModelsKey: []string{"b"}}},
		{ID: 2, Status: StatusDisabled, Schedulable: true, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Credentials: map[string]any{"model_mapping": map[string]any{"b": "b", "c": "c"}}},
	}
	got := BuildAccountPoolCoverage(group, accounts, []string{"a", "b", "d"})
	require.Equal(t, 2, got.TotalAccounts)
	require.Equal(t, 1, got.AvailableAccounts)
	require.Equal(t, 2, got.TotalModels)
	require.Equal(t, 1, got.AvailableModels)
	require.Len(t, got.Models, 4)
	require.Equal(t, 2, got.Models[1].TotalAccounts)
	require.Zero(t, got.Models[1].AvailableAccounts)
	require.False(t, got.Models[2].Allowed)
	require.True(t, accounts[0].IsHealthProbeModelBlocked("b"), "coverage must not mutate isolation")
}
func TestAccountPoolCoverageDoesNotInventUnmappedCatalog(t *testing.T) {
	got := BuildAccountPoolCoverage(&Group{ID: 1, Status: StatusActive}, []Account{{ID: 1, Status: StatusActive, Schedulable: true, Platform: PlatformOpenAI, Type: AccountTypeAPIKey}}, nil)
	require.Equal(t, 1, got.UncataloguedAccounts)
	require.Zero(t, got.TotalModels)
	expiry := time.Now().Add(-time.Hour)
	got = BuildAccountPoolCoverage(&Group{ID: 1, Status: StatusActive}, []Account{{ID: 1, Status: StatusActive, Schedulable: true, ExpiresAt: &expiry, AutoPauseOnExpired: true, Platform: PlatformOpenAI, Type: AccountTypeAPIKey}}, []string{"a"})
	require.Zero(t, got.AvailableAccounts)
	require.Zero(t, got.AvailableModels)
}
