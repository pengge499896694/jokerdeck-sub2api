package service

import (
	"context"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

// AccountHealthSweepService probes every account in a group and buckets the
// results so an operator can disable or delete unhealthy accounts in one click.
//
// The probe itself is not reimplemented here: it delegates to
// AccountTestService.RunTestBackground, which is the same path the scheduled
// account tests already exercise in production. This service is responsible for
// concurrency, timeouts, failure isolation, bucketing, and persistence.
type AccountHealthSweepService struct {
	sweepRepo   AccountHealthSweepRepository
	accountRepo AccountRepository
	groupRepo   GroupRepository
	testSvc     *AccountTestService
	counterMu   sync.Mutex
	Monitor     *AccountHealthMonitorService
	// Passive 是真实请求首字耗时驱动的被动健康监控（无额外探测成本）。
	Passive *PassiveHealthMonitor
	// batchRunner 负责多分组巡检的批次预算与账单；单分组巡检时为空。
	batchRunner *HealthSweepBatchRunner
	// Batch 暴露给 handler 层的批次入口。
	Batch *HealthSweepBatchRunner
	// probe is overridable in tests so unit tests never touch the network.
	probe healthSweepProbe
}

// healthSweepProbe is the seam used by tests to avoid real upstream I/O.
type healthSweepProbe func(ctx context.Context, accountID int64, modelID string) (*ScheduledTestResult, error)

// NewAccountHealthSweepService builds the service.
func NewAccountHealthSweepService(
	sweepRepo AccountHealthSweepRepository,
	accountRepo AccountRepository,
	groupRepo GroupRepository,
	testSvc *AccountTestService,
) *AccountHealthSweepService {
	svc := &AccountHealthSweepService{
		sweepRepo:   sweepRepo,
		accountRepo: accountRepo,
		groupRepo:   groupRepo,
		testSvc:     testSvc,
	}
	svc.probe = svc.runProbe
	return svc
}

// SetProbeForTest overrides the probe so tests never touch the network.
func (s *AccountHealthSweepService) SetProbeForTest(probe healthSweepProbe) {
	if probe != nil {
		s.probe = probe
	}
}

// runProbe is the production probe: the same background test the scheduled
// account tests use.
func (s *AccountHealthSweepService) runProbe(ctx context.Context, accountID int64, modelID string) (*ScheduledTestResult, error) {
	return s.testSvc.RunTestBackground(ctx, accountID, modelID)
}

// loadGroup resolves the target group and its display name.
func (s *AccountHealthSweepService) loadGroup(ctx context.Context, groupID int64) (*Group, error) {
	if s.groupRepo == nil {
		// Group lookups are optional in tests that only exercise the runner.
		return &Group{ID: groupID}, nil
	}
	group, err := s.groupRepo.GetByID(ctx, groupID)
	if err != nil {
		return nil, err
	}
	if group == nil {
		return nil, infraerrors.NotFound("GROUP_NOT_FOUND", "group not found")
	}
	return group, nil
}

// AccountHealthSweepDetail is the polling payload: task + progress + buckets.
type AccountHealthSweepDetail struct {
	Sweep *AccountHealthSweep `json:"sweep"`
	// Progress is derived so the UI does not have to recompute it while polling.
	Progress ProbeProgress `json:"progress"`
	// Items are the per-account results; they grow while the sweep runs.
	Items []AccountHealthSweepItem `json:"items"`
}

// ProbeProgress reports completion for the polling UI.
type ProbeProgress struct {
	Total     int  `json:"total"`
	Completed int  `json:"completed"`
	Running   bool `json:"running"`
}

// GetDetail returns a sweep with its progress and items.
func (s *AccountHealthSweepService) GetDetail(ctx context.Context, sweepID int64) (*AccountHealthSweepDetail, error) {
	sweep, err := s.sweepRepo.GetSweep(ctx, sweepID)
	if err != nil {
		return nil, err
	}
	items, err := s.sweepRepo.ListItems(ctx, sweepID)
	if err != nil {
		return nil, err
	}
	running := sweep.Status == HealthSweepStatusRunning || sweep.Status == HealthSweepStatusPending
	return &AccountHealthSweepDetail{
		Sweep: sweep,
		Progress: ProbeProgress{
			Total:     sweep.Total,
			Completed: len(items),
			Running:   running,
		},
		Items: items,
	}, nil
}

// RecoverInterruptedSweeps is called at startup so tasks killed by a restart do
// not stay "running" forever.
func (s *AccountHealthSweepService) RecoverInterruptedSweeps(ctx context.Context) {
	affected, err := s.sweepRepo.RecoverInterruptedSweeps(ctx, "interrupted by server restart")
	if err != nil {
		logger.LegacyPrintf("service.account_health_sweep", "recover interrupted sweeps failed: %v", err)
		return
	}
	if affected > 0 {
		logger.LegacyPrintf("service.account_health_sweep", "recovered %d interrupted sweeps", affected)
	}
}

// PurgeOldSweeps deletes sweeps past the retention window.
func (s *AccountHealthSweepService) PurgeOldSweeps(ctx context.Context) (int64, error) {
	return s.sweepRepo.DeleteSweepsBefore(ctx, time.Now().Add(-HealthSweepRetention))
}

// CreateAndStart validates the request, persists the sweep, and launches it in
// the background. It returns as soon as the task row exists.
func (s *AccountHealthSweepService) CreateAndStart(ctx context.Context, input CreateAccountHealthSweepInput) (*AccountHealthSweep, error) {
	if input.GroupID <= 0 {
		return nil, infraerrors.BadRequest("ACCOUNT_HEALTH_SWEEP_INVALID_GROUP", "group id is required")
	}
	group, err := s.loadGroup(ctx, input.GroupID)
	if err != nil {
		return nil, err
	}
	// Validate an explicit selection before creating a task. An empty or stale
	// selection must never fall back to probing the entire group.
	var accountIDs []int64
	if input.AccountIDs != nil {
		if len(input.AccountIDs) == 0 {
			return nil, infraerrors.BadRequest("ACCOUNT_HEALTH_SWEEP_EMPTY_SELECTION", "select at least one account")
		}
		accounts, err := s.accountRepo.ListByGroup(ctx, input.GroupID)
		if err != nil {
			return nil, err
		}
		members := make(map[int64]bool, len(accounts))
		for _, account := range accounts {
			members[account.ID] = true
		}
		seen := make(map[int64]bool, len(input.AccountIDs))
		for _, id := range input.AccountIDs {
			if id <= 0 || !members[id] {
				return nil, infraerrors.BadRequest("ACCOUNT_HEALTH_SWEEP_INVALID_ACCOUNT", "selected account does not belong to this group")
			}
			if !seen[id] {
				accountIDs = append(accountIDs, id)
				seen[id] = true
			}
		}
	}

	for _, models := range input.AccountModelCandidates {
		if len(models) > 300 {
			return nil, infraerrors.BadRequest("TOO_MANY_PROBE_MODELS", "maximum 300 candidate models per account")
		}
		for _, model := range models {
			if len(model) > 256 {
				return nil, infraerrors.BadRequest("INVALID_PROBE_MODEL", "model name is too long")
			}
		}
	}
	normalized := normalizeHealthSweepInput(input)
	sweep := &AccountHealthSweep{
		GroupID:         input.GroupID,
		GroupName:       group.Name,
		BatchID:         strings.TrimSpace(input.BatchID),
		Status:          HealthSweepStatusPending,
		Concurrency:     normalized.Concurrency,
		SlowThresholdMs: normalized.SlowThresholdMs,
		TimeoutMs:       normalized.TimeoutMs,
		ModelID:         normalized.ModelID,
		AccountModelIDs: normalized.AccountModelIDs,
		CreatedBy:       input.CreatedBy,
		Total:           len(accountIDs),
	}
	created, err := s.sweepRepo.CreateSweep(ctx, sweep)
	if err != nil {
		return nil, err
	}

	// The sweep must outlive the HTTP request that created it.
	runCtx := context.WithoutCancel(ctx)
	candidates := make(map[string][]string, len(input.AccountModelCandidates))
	for id, models := range input.AccountModelCandidates {
		candidates[id] = uniqueHealthModels(models)
	}
	go s.run(runCtx, created.ID, accountIDs, candidates)

	return created, nil
}

// normalizeHealthSweepInput clamps values into safe ranges.
func normalizeHealthSweepInput(input CreateAccountHealthSweepInput) CreateAccountHealthSweepInput {
	if input.Concurrency <= 0 {
		input.Concurrency = HealthSweepDefaultConcurrency
	}
	if input.Concurrency > HealthSweepMaxConcurrency {
		input.Concurrency = HealthSweepMaxConcurrency
	}
	if input.SlowThresholdMs <= 0 {
		input.SlowThresholdMs = HealthSweepDefaultSlowThresholdMs
	}
	if input.TimeoutMs <= 0 {
		input.TimeoutMs = HealthSweepDefaultTimeoutMs
	}
	if input.TimeoutMs > HealthSweepMaxTimeoutMs {
		input.TimeoutMs = HealthSweepMaxTimeoutMs
	}
	// The probe timeout must exceed the slow threshold, otherwise every slow
	// account would be killed and reported as a timeout failure instead.
	if input.TimeoutMs <= input.SlowThresholdMs {
		input.TimeoutMs = input.SlowThresholdMs + 10000
	}
	input.ModelID = strings.TrimSpace(input.ModelID)
	if input.AccountModelIDs != nil {
		accountModelIDs := make(map[string]string, len(input.AccountModelIDs))
		for accountID, modelID := range input.AccountModelIDs {
			accountModelIDs[accountID] = strings.TrimSpace(modelID)
		}
		input.AccountModelIDs = accountModelIDs
	}
	return input
}

// run executes one sweep to completion.
func (s *AccountHealthSweepService) run(ctx context.Context, sweepID int64, accountIDs []int64, candidateMaps ...map[string][]string) {
	sweep, err := s.sweepRepo.GetSweep(ctx, sweepID)
	if err != nil {
		logger.LegacyPrintf("service.account_health_sweep", "[sweep=%d] load failed: %v", sweepID, err)
		return
	}

	startedAt := time.Now()
	sweep.Status = HealthSweepStatusRunning
	sweep.StartedAt = &startedAt

	accounts, err := s.accountRepo.ListByGroup(ctx, sweep.GroupID)
	if err != nil {
		s.setTerminalFailure(ctx, sweep, fmt.Sprintf("list group accounts: %v", err))
		return
	}
	if accountIDs != nil {
		selected := make(map[int64]bool, len(accountIDs))
		for _, id := range accountIDs {
			selected[id] = true
		}
		filtered := make([]Account, 0, len(accountIDs))
		for _, account := range accounts {
			if selected[account.ID] {
				filtered = append(filtered, account)
			}
		}
		accounts = filtered
	}
	sweep.Total = len(accounts)
	if err := s.sweepRepo.UpdateSweep(ctx, sweep); err != nil {
		logger.LegacyPrintf("service.account_health_sweep", "[sweep=%d] start update failed: %v", sweepID, err)
		return
	}

	var candidates map[string][]string
	if len(candidateMaps) > 0 {
		candidates = candidateMaps[0]
	}
	group, err := s.loadGroup(ctx, sweep.GroupID)
	if err != nil {
		s.setTerminalFailure(ctx, sweep, err.Error())
		return
	}
	modelSlots := make(chan struct{}, healthSweepMaxInt(1, sweep.Concurrency))
	sem := make(chan struct{}, healthSweepMaxInt(1, sweep.Concurrency))
	var wg sync.WaitGroup

	for i := range accounts {
		account := accounts[i]

		// Already-unusable accounts are recorded without spending an upstream
		// request, which keeps the sweep cheap on large pools.
		_, multiModel := candidates[fmt.Sprint(account.ID)]
		if reason, skip := healthSweepSkipReason(&account); skip && !(multiModel && account.Status != StatusDisabled && (account.Schedulable || accountHealthAutoDisabled(&account))) {
			s.recordItem(ctx, sweep, &account, AccountHealthSweepItem{
				Verdict:       HealthSweepVerdictSkipped,
				ErrorCategory: reason,
				ErrorMessage:  reason,
			})
			continue
		}
		// An empty selection map is accepted for older callers and means that
		// each platform should use its own default test model. Once the map is
		// present, a blank or missing entry is an explicit "no compatible model"
		// result from model discovery and is skipped without an upstream call.
		selectedModel, hasSelection := sweep.AccountModelIDs[fmt.Sprint(account.ID)]
		if !multiModel && len(sweep.AccountModelIDs) > 0 && (!hasSelection || strings.TrimSpace(selectedModel) == "") {
			s.recordItem(ctx, sweep, &account, AccountHealthSweepItem{
				Verdict:       HealthSweepVerdictSkipped,
				ErrorCategory: "no_compatible_model",
				ErrorMessage:  "no compatible probe model was selected",
			})
			continue
		}

		wg.Add(1)
		sem <- struct{}{}
		go func(acc Account) {
			defer wg.Done()
			defer func() { <-sem }()
			defer func() {
				if rec := recover(); rec != nil {
					logger.LegacyPrintf("service.account_health_sweep", "[sweep=%d] account=%d panic: %v", sweepID, acc.ID, rec)
					s.recordItem(ctx, sweep, &acc, AccountHealthSweepItem{
						Verdict:       HealthSweepVerdictFailed,
						ErrorCategory: HealthSweepErrorOther,
						ErrorMessage:  fmt.Sprintf("probe panicked: %v", rec),
					})
				}
			}()
			if models, ok := candidates[fmt.Sprint(acc.ID)]; ok {
				allowed := make([]string, 0, len(models))
				for _, model := range models {
					if group.ModelAllowlist.Allows(model) {
						allowed = append(allowed, model)
					}
				}
				s.probeAccountModels(ctx, sweep, &acc, allowed, modelSlots)
			} else {
				s.probeAccount(ctx, sweep, &acc)
			}
		}(account)
	}
	wg.Wait()

	finishedAt := time.Now()
	sweep.Status = HealthSweepStatusCompleted
	sweep.FinishedAt = &finishedAt
	if err := s.sweepRepo.UpdateSweep(ctx, sweep); err != nil {
		logger.LegacyPrintf("service.account_health_sweep", "[sweep=%d] finish update failed: %v", sweepID, err)
	}
	logger.LegacyPrintf("service.account_health_sweep",
		"[sweep=%d] finished total=%d failed=%d slow=%d healthy=%d skipped=%d",
		sweepID, sweep.Total, sweep.FailedCount, sweep.SlowCount, sweep.HealthyCount, sweep.SkippedCount)
}

// probeAccount runs one probe and persists its bucket.
func (s *AccountHealthSweepService) probeAccount(ctx context.Context, sweep *AccountHealthSweep, account *Account) {
	startedAt := time.Now()
	probeCtx, cancel := context.WithTimeout(ctx, time.Duration(sweep.TimeoutMs)*time.Millisecond)
	defer cancel()

	probeModel := strings.TrimSpace(sweep.ModelID)
	if selectedModel, ok := sweep.AccountModelIDs[fmt.Sprint(account.ID)]; ok {
		probeModel = strings.TrimSpace(selectedModel)
	}
	result, err := s.probe(probeCtx, account.ID, probeModel)
	elapsed := time.Since(startedAt).Milliseconds()

	timedOut := isProbeTimeout(probeCtx.Err())
	item := AccountHealthSweepItem{
		ProbeModel: probeModel,
		FinishedAt: time.Now(),
	}

	switch {
	case err != nil:
		item.Verdict = HealthSweepVerdictFailed
		item.LatencyMs = int(elapsed)
		item.ErrorCategory, item.ErrorMessage, item.HTTPStatus = s.classify(err.Error(), timedOut)
	case result == nil:
		item.Verdict = HealthSweepVerdictFailed
		item.LatencyMs = int(elapsed)
		item.ErrorCategory, item.ErrorMessage, item.HTTPStatus = s.classify("probe returned no result", timedOut)
	case result.Status != "success":
		item.Verdict = HealthSweepVerdictFailed
		item.LatencyMs = int(elapsed)
		item.ErrorCategory, item.ErrorMessage, item.HTTPStatus = s.classify(result.ErrorMessage, timedOut)
		if item.HTTPStatus == nil && result.HTTPStatus > 0 {
			status := result.HTTPStatus
			item.HTTPStatus = &status
		}
	default:
		// Use the probe-reported latency: it is the value the operator sees in
		// the per-account test dialog, so the bucket always agrees with it.
		latency := result.LatencyMs
		if latency <= 0 {
			latency = elapsed
		}
		item.LatencyMs = int(latency)
		item.Verdict = healthSweepVerdict(false, latency, sweep.SlowThresholdMs)
	}

	// 批次账单：只统计真实发出的请求与上游返回的用量，便于跑完后给出总花费。
	s.accumulateBatchCost(sweep, account, probeModel, result)

	s.recordItem(ctx, sweep, account, item)
}

// accumulateBatchCost 把一次探测的费用累计到所属批次。
//
// 计价口径与自动巡检一致（上游返回 token × 配置价格 × 账号倍率）；
// 没有返回用量或缺少定价时只计请求数，不虚增费用。
func (s *AccountHealthSweepService) accumulateBatchCost(sweep *AccountHealthSweep, account *Account, model string, result *ScheduledTestResult) {
	if sweep.BatchID == "" || s.batchRunner == nil {
		return
	}
	requests := int64(1)
	var cost float64
	if result != nil && result.Usage.ReportedRequests > 0 && s.Monitor != nil && account != nil {
		priced := s.Monitor.priceUsage(*account, model, result.Usage)
		cost = priced.CostUSD
	}
	s.batchRunner.AddCost(sweep.BatchID, cost, requests)
}

// classify normalizes a probe failure into (category, message, http status).
func (s *AccountHealthSweepService) classify(message string, timedOut bool) (string, string, *int) {
	status, category := classifyHealthSweepFailure(message, timedOut)

	// Diagnostics: a failure that mentions a status code but classified as
	// "other" means the text format drifted from what the parser knows.
	if status == 0 && category == HealthSweepErrorOther {
		if matches := scanFailureTextMatches(message); len(matches) > 0 {
			slog.Warn("account_health_sweep.unparsed_status",
				"component", "service.account_health_sweep",
				"matched", matches,
				"message", truncateHealthSweepMessage(message))
		}
	}

	var httpStatus *int
	if status > 0 {
		st := status
		httpStatus = &st
	}
	return category, truncateHealthSweepMessage(message), httpStatus
}

// recordItem fills snapshot fields, persists the item, and updates counters in
// memory (flushed to the DB by the caller at terminal state).
func (s *AccountHealthSweepService) recordItem(ctx context.Context, sweep *AccountHealthSweep, account *Account, item AccountHealthSweepItem) {
	item.SweepID = sweep.ID
	item.AccountID = account.ID
	item.AccountName = account.Name
	item.Platform = account.Platform
	item.SnapshotSchedulable = account.Schedulable
	item.SnapshotStatus = account.Status
	if item.FinishedAt.IsZero() {
		item.FinishedAt = time.Now()
	}

	if err := s.sweepRepo.SaveItem(ctx, &item); err != nil {
		logger.LegacyPrintf("service.account_health_sweep", "[sweep=%d] save item account=%d failed: %v", sweep.ID, account.ID, err)
	}

	s.counterMu.Lock()
	defer s.counterMu.Unlock()
	switch item.Verdict {
	case HealthSweepVerdictFailed:
		sweep.FailedCount++
	case HealthSweepVerdictSlow:
		sweep.SlowCount++
		sweep.Succeeded++
	case HealthSweepVerdictHealthy:
		sweep.HealthyCount++
		sweep.Succeeded++
	case HealthSweepVerdictSkipped:
		sweep.SkippedCount++
	}
}

func (s *AccountHealthSweepService) setTerminalFailure(ctx context.Context, sweep *AccountHealthSweep, reason string) {
	finishedAt := time.Now()
	sweep.Status = HealthSweepStatusFailed
	sweep.ErrorMessage = reason
	sweep.FinishedAt = &finishedAt
	if err := s.sweepRepo.UpdateSweep(ctx, sweep); err != nil {
		logger.LegacyPrintf("service.account_health_sweep", "[sweep=%d] failure update failed: %v", sweep.ID, err)
	}
}

// healthSweepSkipReason reports whether an account should not be probed.
//
// Accounts that are already unusable are recorded without spending an upstream
// request: probing them cannot tell the operator anything they do not already
// know, and on a large pool that is a lot of wasted quota.
func healthSweepSkipReason(account *Account) (string, bool) {
	if account == nil {
		return "account_missing", true
	}
	if !account.Schedulable {
		return "not_schedulable", true
	}
	switch account.Status {
	case StatusDisabled, StatusError:
		return "status_" + account.Status, true
	}
	return "", false
}

func truncateHealthSweepMessage(message string) string {
	trimmed := strings.TrimSpace(message)
	if len(trimmed) <= HealthSweepMaxErrorLength {
		return trimmed
	}
	return trimmed[:HealthSweepMaxErrorLength] + "...(truncated)"
}

func healthSweepMaxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
