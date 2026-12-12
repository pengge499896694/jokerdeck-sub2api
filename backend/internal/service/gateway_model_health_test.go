//go:build unit

package service

import (
	"context"
	"encoding/json"
	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
	"testing"
	"time"
)

type canvasModelHealthRepo struct {
	AccountRepository
	accounts []Account
	group    int64
}

func (r *canvasModelHealthRepo) ListModelAvailabilityCandidates(_ context.Context, group *int64, _ []string, _ bool) ([]Account, error) {
	if group == nil || *group != r.group {
		return nil, nil
	}
	return r.accounts, nil
}

func TestGatewayModelHealthReadsScopedEvidenceWithoutProbes(t *testing.T) {
	const good = "gemini-nano-banana-3"
	const blocked = "[超分] gpt-image-2"
	now := time.Now()
	repo := &canvasModelHealthRepo{group: 39, accounts: []Account{{ID: 991030, Platform: PlatformOpenAI, Status: StatusActive, Schedulable: true, Credentials: map[string]any{"api_key": "private-key", "model_mapping": map[string]string{good: good, blocked: blocked, "gpt-image-2": "gpt-image-2"}}, Extra: map[string]any{AccountHealthBlockedModelsKey: []string{blocked}, accountHealthResultsKey: []AccountModelHealthResult{{ModelID: good, Healthy: true, Attempts: 1, Source: "real_request", CheckedAt: now}, {ModelID: "gpt-image-2", Healthy: true, Attempts: 1, CheckedAt: now.Add(-2 * time.Hour)}}}}}}
	svc := &GatewayService{cfg: &config.Config{}, accountRepo: repo}
	group := int64(39)
	states, err := svc.GetModelHealth(context.Background(), &group, PlatformOpenAI, []string{good, blocked, "gpt-image-2"})
	require.NoError(t, err)
	require.Equal(t, "available", states[0].Status)
	require.Equal(t, "isolated", states[1].Status)
	require.Equal(t, "unknown", states[2].Status)
	body, err := json.Marshal(states)
	require.NoError(t, err)
	require.NotContains(t, string(body), "private-key")
	require.NotContains(t, string(body), "991030")
	group = 40
	states, err = svc.GetModelHealth(context.Background(), &group, PlatformOpenAI, []string{good})
	require.NoError(t, err)
	require.Equal(t, "unknown", states[0].Status)
}
