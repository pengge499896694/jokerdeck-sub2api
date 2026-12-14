//go:build integration

package repository

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/stretchr/testify/require"
)

func TestAccountBillingExpiredFilter(t *testing.T) {
	ctx := context.Background()
	tx := testEntTx(t)
	repo := newAccountRepositoryWithSQL(tx.Client(), tx, nil)
	_, err := tx.ExecContext(ctx, `UPDATE accounts SET extra = extra - 'upstream_billing_probe'`)
	require.NoError(t, err)
	var now time.Time
	require.NoError(t, scanSingleRow(ctx, tx, `SELECT NOW()`, nil, &now))
	// Encoding time.Time produces the same nine-digit timestamps as the probe.
	now = now.Truncate(time.Second).Add(123456789 * time.Nanosecond)
	received := now.Add(-10 * time.Minute)
	fresh := now.Add(time.Hour)
	next := now.Add(20 * time.Minute)
	withOffset := time.FixedZone("UTC+8", 8*60*60)
	snapshot := func(status string, receivedAt, freshUntil, nextProbeAt any) map[string]any {
		return map[string]any{
			"status": status, "received_at": receivedAt,
			"fresh_until": freshUntil, "next_probe_at": nextProbeAt,
			"data": map[string]any{"effective_rate_multiplier": 0.6},
		}
	}
	cases := []struct {
		name    string
		kind    string
		probe   any
		expired bool
	}{
		{name: "fresh-nanoseconds-utc", probe: snapshot("ok", received, fresh, next)},
		{name: "fresh-nanoseconds-offset", probe: snapshot("ok", received.In(withOffset), fresh.In(withOffset), next.In(withOffset))},
		{name: "fresh-microseconds", probe: snapshot("ok", received.Truncate(time.Microsecond), fresh.Truncate(time.Microsecond), next)},
		{name: "fresh-whole-seconds", probe: snapshot("ok", received.Truncate(time.Second), fresh.Truncate(time.Second), next)},
		{name: "fresh-retained-after-failure", probe: snapshot("failed", received, fresh, next)},
		{name: "fresh-legacy", probe: snapshot("ok", received, nil, next)},
		{name: "expired-nanoseconds", probe: snapshot("ok", now.Add(-2*time.Hour), now.Add(-time.Hour), next), expired: true},
		{name: "expired-legacy", probe: snapshot("ok", now.Add(-2*time.Hour), nil, now.Add(-90*time.Minute)), expired: true},
		{name: "expired-retained-after-failure", probe: snapshot("failed", now.Add(-2*time.Hour), now.Add(-time.Hour), next), expired: true},
		{name: "invalid-received-calendar", probe: snapshot("ok", "2026-99-99T00:00:00.123456789Z", fresh, next), expired: true},
		{name: "invalid-fresh-calendar", probe: snapshot("ok", received, "2026-99-99T00:00:00.123456789Z", next), expired: true},
		{name: "invalid-legacy-next", probe: snapshot("ok", received, nil, "not-a-time"), expired: true},
		{name: "invalid-deadline-order", probe: snapshot("ok", received, received.Add(-time.Minute), next), expired: true},
		{name: "future-clock-skew", probe: snapshot("ok", now.Add(6*time.Minute), fresh, next), expired: true},
		{name: "tolerated-clock-skew", probe: snapshot("ok", now.Add(time.Minute), fresh, next)},
		{name: "unsupported", probe: snapshot("unsupported", received, now.Add(-time.Minute), next)},
		{name: "failed-without-success", probe: map[string]any{"status": "failed", "next_probe_at": next}},
		{name: "missing-snapshot"},
		{name: "oauth-expired", kind: "oauth", probe: snapshot("ok", now.Add(-2*time.Hour), now.Add(-time.Hour), next)},
	}
	wantIDs := []int64{}
	for _, tc := range cases {
		kind := tc.kind
		if kind == "" {
			kind = "apikey"
		}
		extra, err := json.Marshal(map[string]any{"upstream_billing_probe": tc.probe})
		require.NoError(t, err)
		var id int64
		require.NoError(t, scanSingleRow(ctx, tx, `
			INSERT INTO accounts (name, platform, type, status, extra)
			VALUES ($1, 'openai', $2, 'active', $3::jsonb) RETURNING id
		`, []any{tc.name, kind, string(extra)}, &id), tc.name)
		if tc.expired {
			wantIDs = append(wantIDs, id)
		}
	}
	accounts, page, err := repo.ListWithFilters(ctx, pagination.PaginationParams{Page: 1, PageSize: 100}, "", "", "billing_expired", "", 0, "")
	require.NoError(t, err)
	gotIDs := make([]int64, 0, len(accounts))
	for _, account := range accounts {
		gotIDs = append(gotIDs, account.ID)
	}
	require.ElementsMatch(t, wantIDs, gotIDs)
	require.Equal(t, int64(len(wantIDs)), page.Total)
}
