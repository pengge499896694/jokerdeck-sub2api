package service

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

func TestPoolAccount503StopsSchedulingAndSwitches(t *testing.T) {
	repo := &openAIAuthPolicyAccountRepo{}
	rateLimits := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	gateway := &OpenAIGatewayService{rateLimitService: rateLimits}
	rateLimits.SetAccountRuntimeBlocker(gateway)
	account := &Account{ID: 952, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive, Schedulable: true,
		Credentials: map[string]any{"pool_mode": true}}
	body := []byte(`{"error":{"code":"server_error","message":"service unavailable"}}`)

	disabled := gateway.handleOpenAIAccountUpstreamError(context.Background(), account, http.StatusServiceUnavailable, nil, body, "gpt-6-luna")
	require.True(t, disabled)
	require.Equal(t, 1, repo.tempCalls)
	require.Zero(t, repo.setErrorCalls, "recoverable 503 must not permanently disable the account")
	require.True(t, gateway.isOpenAIAccountRuntimeBlocked(account))
	require.NotNil(t, account.TempUnschedulableUntil)
	require.WithinDuration(t, time.Now().Add(upstream503Cooldown), *account.TempUnschedulableUntil, 5*time.Second)
	failover := gateway.newOpenAIAccountFailoverError(account, http.StatusServiceUnavailable, nil, body, "service unavailable", disabled, true)
	require.False(t, failover.RetryableOnSameAccount)
	require.False(t, failover.ForceSameAccountRetry)
}

func TestPoolAccount403UsesAccountCooldown(t *testing.T) {
	repo := &openAIAuthPolicyAccountRepo{}
	rateLimits := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	rateLimits.openAI403CounterCache = &openAIAuthPolicy403Counter{counts: []int64{1}}
	account := &Account{ID: 953, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Status: StatusActive, Schedulable: true,
		Credentials: map[string]any{"pool_mode": true}}
	require.Equal(t, ErrorPolicyNone, rateLimits.CheckErrorPolicy(context.Background(), account, http.StatusForbidden, nil))
	require.True(t, rateLimits.HandleUpstreamError(context.Background(), account, http.StatusForbidden, nil,
		[]byte(`{"error":{"message":"account permission denied"}}`)))
	require.Equal(t, 1, repo.tempCalls)
	require.Zero(t, repo.setErrorCalls)
}

func Test503RequestCapacityDoesNotPauseAccount(t *testing.T) {
	repo := &openAIAuthPolicyAccountRepo{}
	rateLimits := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	account := &Account{ID: 954, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Credentials: map[string]any{"pool_mode": true}}
	require.False(t, rateLimits.HandleUpstreamError(context.Background(), account, http.StatusServiceUnavailable, nil,
		[]byte(`{"error":{"code":"server_is_overloaded","message":"Our servers are currently overloaded. Please try again later."}}`)))
	require.Zero(t, repo.tempCalls)
	require.Zero(t, repo.setErrorCalls)
}

func Test503CooldownHonorsBoundedRetryAfter(t *testing.T) {
	repo := &openAIAuthPolicyAccountRepo{}
	rateLimits := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	account := &Account{ID: 955, Platform: PlatformOpenAI, Type: AccountTypeAPIKey}
	require.True(t, rateLimits.handle503(context.Background(), account, http.Header{"Retry-After": {"3600"}}, nil))
	require.WithinDuration(t, time.Now().Add(5*time.Minute), *account.TempUnschedulableUntil, 5*time.Second)
}

func TestPoolStream503KeepsImmediateFailover(t *testing.T) {
	repo := &openAIAuthPolicyAccountRepo{}
	rateLimits := NewRateLimitService(repo, nil, &config.Config{}, nil, nil)
	gateway := &OpenAIGatewayService{rateLimitService: rateLimits}
	account := &Account{ID: 956, Platform: PlatformOpenAI, Type: AccountTypeAPIKey, Credentials: map[string]any{"pool_mode": true}}
	body := []byte(`{"type":"response.failed","response":{"error":{"code":"server_error","status_code":503,"message":"service unavailable"}}}`)
	failover := gateway.newOpenAIStreamFailoverError(nil, account, true, "", body, "service unavailable")
	require.Equal(t, http.StatusServiceUnavailable, failover.StatusCode)
	require.False(t, failover.RetryableOnSameAccount, "stream wrapper must not restore same-account retries")
	require.Equal(t, 1, repo.tempCalls)
}
