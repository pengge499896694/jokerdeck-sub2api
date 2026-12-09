package migrations

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

// TestAccountHealthSweepsMigration guards the sweep tables: the item rows must
// cascade with their sweep, and the (sweep_id, account_id) uniqueness is what
// lets the runner persist results incrementally while the UI polls.
func TestAccountHealthSweepsMigration(t *testing.T) {
	content, err := FS.ReadFile("256_account_health_sweeps.sql")
	require.NoError(t, err)

	sql := strings.Join(strings.Fields(string(content)), " ")

	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS account_health_sweeps")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS account_health_sweep_items")
	require.Contains(t, sql, "REFERENCES account_health_sweeps(id) ON DELETE CASCADE")
	require.Contains(t, sql, "CREATE UNIQUE INDEX IF NOT EXISTS idx_account_health_sweep_items_sweep_account")
	require.Contains(t, sql, "CREATE INDEX IF NOT EXISTS idx_account_health_sweep_items_sweep_verdict")
	require.Contains(t, sql, "CREATE INDEX IF NOT EXISTS idx_account_health_sweeps_group_created")
}
