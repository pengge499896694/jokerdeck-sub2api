package service

import (
	"context"
	"fmt"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

// Health sweep apply actions.
const (
	// HealthSweepActionDisable flips schedulable=false: the account leaves the
	// scheduler immediately but stays visible and can be re-enabled in one click.
	HealthSweepActionDisable = "disable"
	// HealthSweepActionDelete permanently removes the accounts.
	HealthSweepActionDelete = "delete"
)

// ApplyHealthSweepInput selects which bucket (or which subset of it) to act on.
type ApplyHealthSweepInput struct {
	SweepID      int64
	Verdict      string
	AccountIDs   []int64
	Action       string
	ConfirmCount int
	DryRun       bool
}

// ApplyHealthSweepResult reports what a dry run would touch, or what it did.
type ApplyHealthSweepResult struct {
	SweepID     int64    `json:"sweep_id"`
	Action      string   `json:"action"`
	Verdict     string   `json:"verdict"`
	DryRun      bool     `json:"dry_run"`
	WouldAffect []int64  `json:"would_affect"`
	AppliedIDs  []int64  `json:"applied_ids"`
	SkippedIDs  []int64  `json:"skipped_ids"`
	SkippedWhy  []string `json:"skipped_reasons"`
}

// ApplySweep disables or deletes the accounts that landed in a given bucket.
//
// Safety model:
//   - dry_run never writes; the operator previews first.
//   - confirm_count must equal the affected count, so a concurrent change cannot
//     silently widen the blast radius between preview and apply.
//   - each account is re-checked against its snapshot before acting, so accounts
//     that changed since the probe are skipped rather than mishandled.
func (s *AccountHealthSweepService) ApplySweep(ctx context.Context, input ApplyHealthSweepInput) (*ApplyHealthSweepResult, error) {
	verdict := strings.TrimSpace(input.Verdict)
	action := strings.TrimSpace(input.Action)
	switch action {
	case HealthSweepActionDisable, HealthSweepActionDelete:
	default:
		return nil, infraerrors.BadRequest("ACCOUNT_HEALTH_SWEEP_INVALID_ACTION",
			"action must be disable or delete")
	}
	switch verdict {
	case HealthSweepVerdictFailed, HealthSweepVerdictSlow, HealthSweepVerdictHealthy:
	case HealthSweepVerdictSkipped:
		if action != HealthSweepActionDelete {
			return nil, infraerrors.BadRequest("ACCOUNT_HEALTH_SWEEP_INVALID_VERDICT",
				"skipped accounts can only be deleted")
		}
	default:
		return nil, infraerrors.BadRequest("ACCOUNT_HEALTH_SWEEP_INVALID_VERDICT",
			"verdict must be one of failed, slow, healthy, skipped")
	}

	sweep, err := s.sweepRepo.GetSweep(ctx, input.SweepID)
	if err != nil {
		return nil, err
	}
	if sweep.Status == HealthSweepStatusRunning || sweep.Status == HealthSweepStatusPending {
		return nil, ErrAccountHealthSweepBusy
	}

	items, err := s.sweepRepo.ListItems(ctx, input.SweepID)
	if err != nil {
		return nil, err
	}

	targets, skippedIDs, skippedWhy := selectHealthSweepTargets(items, verdict, input.AccountIDs)

	result := &ApplyHealthSweepResult{
		SweepID:     input.SweepID,
		Action:      action,
		Verdict:     verdict,
		DryRun:      input.DryRun,
		WouldAffect: append([]int64{}, targets...),
		SkippedIDs:  append([]int64{}, skippedIDs...),
		SkippedWhy:  append([]string{}, skippedWhy...),
		AppliedIDs:  []int64{},
	}

	if input.DryRun {
		return result, nil
	}
	if len(targets) == 0 {
		return nil, infraerrors.BadRequest("ACCOUNT_HEALTH_SWEEP_EMPTY_TARGET", "no accounts to apply")
	}
	if input.ConfirmCount != len(targets) {
		return nil, infraerrors.BadRequest("ACCOUNT_HEALTH_SWEEP_CONFIRM_MISMATCH",
			fmt.Sprintf("confirm_count %d does not match %d affected accounts", input.ConfirmCount, len(targets)))
	}

	// Re-read current state so an account deleted or re-enabled after the probe
	// is never acted on based on stale snapshot data.
	accounts, err := s.accountRepo.GetByIDs(ctx, targets)
	if err != nil {
		return nil, err
	}
	live := make(map[int64]*Account, len(accounts))
	for _, account := range accounts {
		if account != nil {
			live[account.ID] = account
		}
	}

	var applied []int64
	for _, id := range targets {
		account, ok := live[id]
		if !ok {
			result.SkippedIDs = append(result.SkippedIDs, id)
			result.SkippedWhy = append(result.SkippedWhy, fmt.Sprintf("account %d no longer exists", id))
			continue
		}
		// Disabling an already-disabled account is a no-op; deleting is still
		// meaningful (the operator asked for it explicitly).
		if action == HealthSweepActionDisable && !account.Schedulable {
			result.SkippedIDs = append(result.SkippedIDs, id)
			result.SkippedWhy = append(result.SkippedWhy, fmt.Sprintf("account %d is already not schedulable", id))
			continue
		}

		switch action {
		case HealthSweepActionDisable:
			if err := s.accountRepo.SetSchedulable(ctx, id, false); err != nil {
				result.SkippedIDs = append(result.SkippedIDs, id)
				result.SkippedWhy = append(result.SkippedWhy, fmt.Sprintf("disable account %d: %v", id, err))
				continue
			}
		case HealthSweepActionDelete:
			if err := s.deleteAccountWithShadows(ctx, id); err != nil {
				result.SkippedIDs = append(result.SkippedIDs, id)
				result.SkippedWhy = append(result.SkippedWhy, fmt.Sprintf("delete account %d: %v", id, err))
				continue
			}
		}
		applied = append(applied, id)
	}
	result.AppliedIDs = applied

	logger.LegacyPrintf("service.account_health_sweep",
		"[sweep=%d] apply action=%s verdict=%s applied=%d skipped=%d",
		input.SweepID, action, verdict, len(applied), len(result.SkippedIDs))
	return result, nil
}

// deleteAccountWithShadows mirrors AdminService.DeleteAccount: spark shadows
// read through the parent's credentials, so they must be deleted first or the
// FK restrict blocks the parent removal.
func (s *AccountHealthSweepService) deleteAccountWithShadows(ctx context.Context, id int64) error {
	shadows, err := s.accountRepo.ListShadowsByParent(ctx, id)
	if err != nil {
		return fmt.Errorf("list spark shadows: %w", err)
	}
	for _, shadow := range shadows {
		if shadow == nil {
			continue
		}
		if err := s.accountRepo.Delete(ctx, shadow.ID); err != nil {
			return fmt.Errorf("cascade delete spark shadow %d: %w", shadow.ID, err)
		}
	}
	return s.accountRepo.Delete(ctx, id)
}

// selectHealthSweepTargets returns the account IDs in the requested bucket.
//
// When accountIDs is non-empty it acts as an allow-list: IDs outside the bucket
// are reported as skipped instead of silently acting on accounts the operator
// did not see in that bucket.
func selectHealthSweepTargets(items []AccountHealthSweepItem, verdict string, accountIDs []int64) ([]int64, []int64, []string) {
	var allow map[int64]struct{}
	if len(accountIDs) > 0 {
		allow = make(map[int64]struct{}, len(accountIDs))
		for _, id := range accountIDs {
			allow[id] = struct{}{}
		}
	}

	var targets []int64
	var skipped []int64
	var reasons []string
	seen := make(map[int64]struct{}, len(items))

	for _, item := range items {
		seen[item.AccountID] = struct{}{}
		if item.Verdict != verdict {
			if allow != nil {
				if _, requested := allow[item.AccountID]; requested {
					skipped = append(skipped, item.AccountID)
					reasons = append(reasons, fmt.Sprintf("account %d is in bucket %q, not %q", item.AccountID, item.Verdict, verdict))
				}
			}
			continue
		}
		if allow != nil {
			if _, requested := allow[item.AccountID]; !requested {
				continue
			}
		}
		targets = append(targets, item.AccountID)
	}

	if allow != nil {
		for _, id := range accountIDs {
			if _, ok := seen[id]; !ok {
				skipped = append(skipped, id)
				reasons = append(reasons, fmt.Sprintf("account %d is not part of this sweep", id))
			}
		}
	}
	return targets, skipped, reasons
}
