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

func TestAccountHealthSweepModelSelectionsMigration(t *testing.T) {
	content, err := FS.ReadFile("257_account_health_sweep_model_selections.sql")
	require.NoError(t, err)
	sql := strings.Join(strings.Fields(string(content)), " ")
	require.Contains(t, sql, "ALTER TABLE account_health_sweeps")
	require.Contains(t, sql, "ADD COLUMN IF NOT EXISTS account_model_ids JSONB")
}

// TestAccountHealthPassiveMigration guards the passive-monitor tables.
// The (account_id, sampled_at) index is what keeps the per-account consecutive
// breach count and the P50 baseline cheap; the (sampled_at, breach, account_id)
// index is what makes the global-protection ratio query bounded.
func TestAccountHealthPassiveMigration(t *testing.T) {
	content, err := FS.ReadFile("259_account_health_passive.sql")
	require.NoError(t, err)
	sql := strings.Join(strings.Fields(string(content)), " ")

	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS account_health_ttft_samples")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS account_health_auto_events")
	require.Contains(t, sql, "CREATE TABLE IF NOT EXISTS account_health_group_alerts")

	// 采样表必须能按账号回看窗口，否则基线计算会全表扫描。
	require.Contains(t, sql, "idx_account_health_ttft_samples_account_time")
	// 全局保护按时间窗口统计，必须有对应索引。
	require.Contains(t, sql, "idx_account_health_ttft_samples_time_breach")
	// 分组告警去重靠主键。
	require.Contains(t, sql, "group_id BIGINT PRIMARY KEY")
}
