package service

import (
	"github.com/stretchr/testify/require"
	"testing"
)

func TestAccountPoolSyncReplacesCatalogAndPreservesValidAliases(t *testing.T) {
	before := map[string]string{"alias": "model-a", "old": "gone", "*": "*", "model-b": "model-b"}
	got, result, err := BuildUpstreamSyncedMapping(before, []string{"model-a", "model-c", "model-c"}, "replace")
	require.NoError(t, err)
	require.Equal(t, map[string]any{"alias": "model-a", "model-a": "model-a", "model-c": "model-c"}, got)
	require.Equal(t, 2, result.Added)
	require.Equal(t, 3, result.Removed)
	require.Equal(t, 3, result.TotalModels)
	require.Equal(t, "gone", before["old"], "building a replacement must not mutate the existing credentials")
}
func TestAccountPoolSyncMergeAndEmptyCatalog(t *testing.T) {
	got, result, err := BuildUpstreamSyncedMapping(map[string]string{"old": "gone", "alias": "model-a"}, []string{"model-b"}, "merge")
	require.NoError(t, err)
	require.Equal(t, "gone", got["old"])
	require.Equal(t, 1, result.Added)
	require.Zero(t, result.Removed)
	for _, models := range [][]string{nil, {"", "*", "?"}} {
		got, _, err = BuildUpstreamSyncedMapping(map[string]string{"old": "gone"}, models, "replace")
		require.Error(t, err)
		require.Nil(t, got)
	}
}
