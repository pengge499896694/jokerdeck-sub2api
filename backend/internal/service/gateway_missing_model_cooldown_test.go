//go:build unit

package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestMissingModelCooldownDiagnosisRemainsModelSpecific(t *testing.T) {
	for _, reason := range []string{upstreamModelNotFoundReason, upstreamModelNotFound401Reason, "429"} {
		t.Run(reason, func(t *testing.T) {
			account := Account{ID: 962, Platform: PlatformOpenAI, Status: StatusActive, Schedulable: true,
				Credentials: map[string]any{"model_mapping": map[string]any{"gpt-6-luna": "gpt-6-luna", "gpt-6.1-sol": "gpt-6.1-sol"}}}
			setAccountModelRateLimitSnapshot(&account, "gpt-6-luna", time.Now().Add(time.Minute), reason, time.Now())
			repo := &mockAccountRepoForPlatform{accounts: []Account{account}, accountsByID: map[int64]*Account{account.ID: &account}}
			generic := &GatewayService{cfg: testConfig(), accountRepo: repo}
			openai := &OpenAIGatewayService{cfg: testConfig(), accountRepo: repo}
			for _, gateway := range []ModelAvailabilityDiagnoser{generic, openai} {
				diagnosis := gateway.DiagnoseModelAvailabilityForPlatform(context.Background(), nil, "gpt-6-luna", PlatformOpenAI)
				require.True(t, diagnosis.HasAccountsInPool)
				require.Equal(t, reason == "429", diagnosis.HasModelSupport, "only authoritative missing-model cooldowns establish absence")
				require.True(t, gateway.DiagnoseModelAvailabilityForPlatform(context.Background(), nil, "gpt-6.1-sol", PlatformOpenAI).HasModelSupport)
			}
		})
	}
}
