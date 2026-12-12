package repository

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/require"
)

func TestUserPassiveRecordOwnershipAndStreak(t *testing.T) {
	db := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: db.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	store := NewUserPassiveRecordStore(client)
	ctx := context.Background()
	row := service.UserPassiveRecord{Kind: "ttft", KeyName: "my-key", Event: "首字超阈值", TTFTMs: 40000, ThresholdMs: 30000, CreatedAt: time.Now().UTC()}
	require.NoError(t, store.Append(ctx, 11, 1, row))
	require.NoError(t, store.Append(ctx, 22, 2, row))
	require.NoError(t, store.Append(ctx, 11, 1, row))
	rows, err := store.List(ctx, 11, "ttft", 1, 20)
	require.NoError(t, err)
	require.EqualValues(t, 2, rows.Total)
	streaks := []int{rows.Items[0].BreachStreak, rows.Items[1].BreachStreak}
	require.ElementsMatch(t, []int{1, 2}, streaks)
	other, err := store.List(ctx, 22, "ttft", 1, 20)
	require.NoError(t, err)
	require.Len(t, other.Items, 1)
	require.Equal(t, 1, other.Items[0].BreachStreak)
	row.Event = "正常"
	row.CreatedAt = row.CreatedAt.Add(time.Second)
	require.NoError(t, store.Append(ctx, 11, 1, row))
	rows, err = store.List(ctx, 11, "ttft", 1, 20)
	require.NoError(t, err)
	require.Zero(t, rows.Items[0].BreachStreak)
	data, err := json.Marshal(rows)
	require.NoError(t, err)
	for _, secret := range []string{"account_id", "account_name", "upstream", "user_id", "api_key_id"} {
		require.False(t, strings.Contains(string(data), secret))
	}
	require.Contains(t, string(data), "my-key")
}

func TestUserPassiveRecordBoundedRetention(t *testing.T) {
	db := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: db.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	store := NewUserPassiveRecordStore(client)
	ctx := context.Background()
	for i := 0; i < 505; i++ {
		require.NoError(t, store.Append(ctx, 11, 1, service.UserPassiveRecord{Kind: "404", Event: "本地拦截", CreatedAt: time.Now().Add(time.Duration(i) * time.Millisecond)}))
	}
	require.NoError(t, store.Append(ctx, 11, 1, service.UserPassiveRecord{Kind: "403", CreatedAt: time.Now().Add(-8 * 24 * time.Hour)}))
	rows, err := store.List(ctx, 11, "404", 1, 20)
	require.NoError(t, err)
	require.EqualValues(t, 500, rows.Total)
	require.Len(t, rows.Items, 20)
	rows, err = store.List(ctx, 11, "403", 1, 20)
	require.NoError(t, err)
	require.Zero(t, rows.Total)
	_, err = store.List(ctx, 0, "404", 1, 20)
	require.Error(t, err)
}
