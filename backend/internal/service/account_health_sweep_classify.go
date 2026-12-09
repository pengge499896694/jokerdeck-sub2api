package service

import (
	"context"
	"errors"
	"strings"
)

// Health sweep verdicts (account_health_sweep_items.verdict).
const (
	HealthSweepVerdictHealthy = "healthy"
	HealthSweepVerdictSlow    = "slow"
	HealthSweepVerdictFailed  = "failed"
	HealthSweepVerdictSkipped = "skipped"
)

// Health sweep error categories. The vocabulary mirrors the channel monitor
// taxonomy (channel_monitor_v2_error_taxonomy.go) so operators see consistent
// wording across the panel, but the values are produced by a separate function:
// the monitor's classifier is version-pinned to already stored rows, so reusing
// it would make future monitor changes silently reinterpret sweep history.
const (
	HealthSweepErrorAuthentication      = "authentication"
	HealthSweepErrorUpstreamForbidden   = "upstream_forbidden"
	HealthSweepErrorUpstream5xx         = "upstream_5xx"
	HealthSweepErrorRateOrCapacity      = "rate_or_capacity"
	HealthSweepErrorTimeout             = "timeout"
	HealthSweepErrorTransportOrStream   = "transport_or_stream"
	HealthSweepErrorQuotaOrBalance      = "quota_or_balance"
	HealthSweepErrorModelUnsupported    = "model_unsupported"
	HealthSweepErrorContextLimit        = "context_limit"
	HealthSweepErrorInvalidRequest      = "invalid_request"
	HealthSweepErrorNotFound            = "not_found"
	HealthSweepErrorContentPolicy       = "content_policy"
	HealthSweepErrorOther               = "other"
)

// classifyHealthSweepFailure maps a probe failure to an HTTP status code (0 when
// none was observed) and a stable error category.
//
// Ordering matters: once categories are stored, changing this order changes how
// historical rows is reported, so append new checks at the end.
func classifyHealthSweepFailure(errorMessage string, timedOut bool) (int, string) {
	// A deadline has no upstream status; reporting it as a timeout is more
	// actionable than whatever text the partially-read body produced.
	if timedOut {
		return 0, HealthSweepErrorTimeout
	}

	status, ok := extractUpstreamHTTPStatus(errorMessage)
	if !ok {
		status = 0
	}
	text := strings.ToLower(errorMessage)

	switch {
	case healthSweepContainsAny(text, "cyber_policy", "content policy", "content_policy", "safety policy", "moderation", "blocked keyword"):
		return status, HealthSweepErrorContentPolicy
	case status == 401 || healthSweepContainsAny(text, "unauthorized", "invalid api key", "invalid_api_key", "authentication failed", "401"):
		return status, HealthSweepErrorAuthentication
	case healthSweepContainsAny(text, "context window", "context length", "maximum prompt length", "too many tokens"):
		return status, HealthSweepErrorContextLimit
	case healthSweepContainsAny(text, "does not support the requested model", "model not supported", "unsupported model", "not supported by any configured account"):
		return status, HealthSweepErrorModelUnsupported
	case healthSweepContainsAny(text, "run out of credits", "insufficient balance", "insufficient quota", "quota exceeded", "billing hard limit", "payment required", "402"):
		return status, HealthSweepErrorQuotaOrBalance
	case status == 429 || healthSweepContainsAny(text, "rate limit", "rate_limit", "high demand", "overloaded", "concurrency limit", "429"):
		return status, HealthSweepErrorRateOrCapacity
	case status == 408 || status == 504 || healthSweepContainsAny(text, "timeout", "deadline exceeded", "gateway time-out", "gateway timeout", "524"):
		return status, HealthSweepErrorTimeout
	case healthSweepContainsAny(text, "missing required parameter", "failed to deserialize", "invalid request", "invalid_request"):
		return status, HealthSweepErrorInvalidRequest
	case healthSweepContainsAny(text, "connection reset", "connection refused", "unexpected eof", "no such host", "tls:", "stream read error", "transport", "broken pipe"):
		return status, HealthSweepErrorTransportOrStream
	case status == 403 || healthSweepContainsAny(text, "forbidden", "403"):
		return status, HealthSweepErrorUpstreamForbidden
	case status == 404:
		return status, HealthSweepErrorNotFound
	case status >= 500:
		return status, HealthSweepErrorUpstream5xx
	}
	return status, HealthSweepErrorOther
}

// healthSweepVerdict decides which bucket a probe outcome belongs to.
//
//   - failed : the probe errored or the service reported failure
//   - slow   : the probe succeeded but crossed the threshold
//   - healthy: the probe succeeded within the threshold
//
// Threshold comparison is inclusive: a probe of exactly 20000ms is "slow" when
// the threshold is 20000ms, matching the "over 20s" operator expectation.
func healthSweepVerdict(failed bool, latencyMs int64, slowThresholdMs int) string {
	if failed {
		return HealthSweepVerdictFailed
	}
	if slowThresholdMs > 0 && latencyMs >= int64(slowThresholdMs) {
		return HealthSweepVerdictSlow
	}
	return HealthSweepVerdictHealthy
}

// isProbeTimeout reports whether the probe context hit its deadline.
func isProbeTimeout(ctxErr error) bool {
	return errors.Is(ctxErr, context.DeadlineExceeded)
}

func healthSweepContainsAny(text string, needles ...string) bool {
	for _, needle := range needles {
		if strings.Contains(text, needle) {
			return true
		}
	}
	return false
}
