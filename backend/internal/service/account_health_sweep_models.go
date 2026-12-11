package service

import (
	"context"
	"fmt"
	"strings"
	"time"
)

func (s *AccountHealthSweepService) probeAccountModels(ctx context.Context, sweep *AccountHealthSweep, account *Account, models []string, slots chan struct{}) {
	if len(models) == 0 || len(models) > 300 {
		s.recordItem(ctx, sweep, account, AccountHealthSweepItem{Verdict: HealthSweepVerdictSkipped, ErrorCategory: "no_compatible_model", ErrorMessage: "no complete compatible model selection (maximum 300 models)"})
		return
	}
	results := inspectAccountHealthModels(ctx, account.ID, models, time.Duration(sweep.TimeoutMs)*time.Millisecond, slots, s.probe)
	item := AccountHealthSweepItem{Verdict: HealthSweepVerdictFailed, ProbeModel: models[0]}
	failed := make([]string, 0)
	for _, result := range results {
		if result.Attempts == 0 {
			item.ErrorCategory = HealthSweepErrorOther
			item.ErrorMessage = "model scan incomplete"
			s.recordItem(ctx, sweep, account, item)
			return
		}
		if result.Healthy {
			if item.Verdict == HealthSweepVerdictFailed || int(result.LatencyMs) < item.LatencyMs {
				item.ProbeModel = result.ModelID
				item.LatencyMs = int(result.LatencyMs)
				item.Verdict = healthSweepVerdict(false, result.LatencyMs, sweep.SlowThresholdMs)
			}
		} else {
			failed = append(failed, fmt.Sprintf("%s: %s", result.ModelID, result.ErrorMessage))
			if item.Verdict == HealthSweepVerdictFailed {
				item.LatencyMs = int(result.LatencyMs)
				item.ErrorCategory, _, item.HTTPStatus = s.classify(result.ErrorMessage, false)
			}
		}
	}
	item.ErrorMessage = truncateHealthSweepMessage(strings.Join(failed, "; "))
	if err := persistAccountHealthModels(ctx, s.accountRepo, account, results); err != nil {
		item.Verdict = HealthSweepVerdictFailed
		item.ErrorCategory = HealthSweepErrorOther
		item.ErrorMessage = "could not persist model isolation: " + err.Error()
	}
	s.recordItem(ctx, sweep, account, item)
}
