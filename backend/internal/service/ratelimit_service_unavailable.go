package service

import (
	"context"
	"log/slog"
	"net/http"
	"time"
)

const upstream503Cooldown = time.Minute

// handle503 parks an unavailable upstream without permanently disabling it.
// Request-specific capacity and policy rejections do not describe account health.
func (s *RateLimitService) handle503(ctx context.Context, account *Account, headers http.Header, body []byte) bool {
	if s == nil || account == nil {
		return false
	}
	if isOpenAIRequestScopedCapacityShed("", body) || isGrokContentPolicyRejection(http.StatusServiceUnavailable, body) {
		return false
	}
	if hit, _, _ := detectOpenAICyberPolicy(body); hit {
		return false
	}
	delay := upstream503Cooldown
	if hint, ok := parseUpstreamRetryAfterDelay(headers, body); ok && hint > delay {
		delay = min(hint, 5*time.Minute)
	}
	until := time.Now().Add(delay)
	// Keep an existing longer pause intact in the local snapshot as well.
	if account.TempUnschedulableUntil == nil || account.TempUnschedulableUntil.Before(until) {
		account.TempUnschedulableUntil = &until
		account.TempUnschedulableReason = "上游服务不可用（503），暂停调度并切换账号，冷却后自动恢复"
	}
	s.notifyAccountSchedulingBlocked(account, *account.TempUnschedulableUntil, "upstream_503")
	if s.accountRepo != nil {
		if err := s.accountRepo.SetTempUnschedulable(ctx, account.ID, until, account.TempUnschedulableReason); err != nil {
			slog.Warn("upstream_503_pause_failed", "account_id", account.ID, "error", err)
		}
	}
	return true
}
