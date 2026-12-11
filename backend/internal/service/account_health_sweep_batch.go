package service

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

// newHealthSweepBatchID 生成批次 ID。
func newHealthSweepBatchID() string { return uuid.NewString() }

// 批次巡检发起方。
const (
	HealthSweepInitiatorAdmin = "admin"
	HealthSweepInitiatorUser  = "user"
)

// 批次状态。
const (
	HealthSweepBatchRunning   = "running"
	HealthSweepBatchCompleted = "completed"
	HealthSweepBatchFailed    = "failed"
	HealthSweepBatchCancelled = "cancelled"
)

// 多分组巡检的默认限额。
const (
	// 一次最多勾选的分组数，避免误操作把全站拉满。
	HealthSweepBatchMaxGroups = 50
	// 批次默认预算上限（美元）。0 表示不限；由调用方显式传入。
	HealthSweepBatchDefaultBudgetUSD = 2.0
)

// CreateHealthSweepBatchInput 是"巡检所选分组"的输入。
type CreateHealthSweepBatchInput struct {
	// GroupIDs 按顺序逐组执行；空表示当前调用方可见的全部启用分组。
	GroupIDs []int64
	// AccountIDs 仅对单分组有意义的精细选择；多分组时不使用。
	Concurrency     int
	SlowThresholdMs int
	TimeoutMs       int
	ModelID         string
	// BudgetUSD 批次共享预算上限；<=0 时使用默认值。
	BudgetUSD float64
	Initiator string
	// InitiatorID 是发起人用户 ID（超管即其管理员 ID，用户即本人 ID）。
	InitiatorID int64
}

// HealthSweepBatch 是一次"巡检所选分组"的任务头。
type HealthSweepBatch struct {
	ID           string     `json:"id"`
	Initiator    string     `json:"initiator"`
	InitiatorID  int64      `json:"initiator_id"`
	Status       string     `json:"status"`
	BudgetUSD    float64    `json:"budget_usd"`
	Requests     int64      `json:"requests"`
	CostUSD      float64    `json:"cost_usd"`
	ErrorMessage string     `json:"error_message,omitempty"`
	CreatedAt    time.Time  `json:"created_at"`
	FinishedAt   *time.Time `json:"finished_at"`
}

// HealthSweepBatchGroup 是批次内单个分组的执行状态。
type HealthSweepBatchGroup struct {
	GroupID   int64  `json:"group_id"`
	GroupName string `json:"group_name"`
	SweepID   int64  `json:"sweep_id"`
	Status    string `json:"status"`
	Total     int    `json:"total"`
	Completed int    `json:"completed"`
	Healthy   int    `json:"healthy"`
	Failed    int    `json:"failed"`
	Slow      int    `json:"slow"`
	Skipped   int    `json:"skipped"`
	Error     string `json:"error_message,omitempty"`
}

// HealthSweepBatchDetail 是轮询返回的聚合视图。
type HealthSweepBatchDetail struct {
	Batch    *HealthSweepBatch       `json:"batch"`
	Groups   []HealthSweepBatchGroup `json:"groups"`
	Progress struct {
		GroupsTotal     int  `json:"groups_total"`
		GroupsCompleted int  `json:"groups_completed"`
		AccountsTotal   int  `json:"accounts_total"`
		AccountsDone    int  `json:"accounts_done"`
		Running         bool `json:"running"`
	} `json:"progress"`
}

// HealthSweepBatchRunner 逐组执行巡检并维护批次级预算。
type HealthSweepBatchRunner struct {
	db     *sql.DB
	sweep  *AccountHealthSweepService
	groups GroupRepository

	mu       sync.Mutex
	costs    map[string]float64 // batchID -> 已花费用
	requests map[string]int64
}

// NewHealthSweepBatchRunner 创建批次执行器。
func NewHealthSweepBatchRunner(db *sql.DB, sweep *AccountHealthSweepService, groups GroupRepository) *HealthSweepBatchRunner {
	return &HealthSweepBatchRunner{db: db, sweep: sweep, groups: groups, costs: map[string]float64{}, requests: map[string]int64{}}
}

// StartBatch 校验并异步执行一次多分组巡检，立即返回批次 ID。
//
// 预算语义：整个批次共享一个上限。若前几组已把预算用完，后续分组会被标记为
// 预算不足而跳过，绝不停用账号，也不会让总费用超过上限。
func (s *HealthSweepBatchRunner) StartBatch(ctx context.Context, input CreateHealthSweepBatchInput) (*HealthSweepBatch, error) {
	if s.sweep == nil {
		return nil, infraerrors.BadRequest("HEALTH_SWEEP_UNAVAILABLE", "health sweep is unavailable")
	}
	if input.Initiator == "" {
		input.Initiator = HealthSweepInitiatorAdmin
	}
	if input.Initiator != HealthSweepInitiatorAdmin && input.Initiator != HealthSweepInitiatorUser {
		return nil, infraerrors.BadRequest("INVALID_INITIATOR", "initiator must be admin or user")
	}
	groupIDs, names, err := s.resolveGroups(ctx, input.GroupIDs)
	if err != nil {
		return nil, err
	}
	budget := input.BudgetUSD
	if budget <= 0 {
		budget = HealthSweepBatchDefaultBudgetUSD
	}

	batch := &HealthSweepBatch{
		ID:          newHealthSweepBatchID(),
		Initiator:   input.Initiator,
		InitiatorID: input.InitiatorID,
		Status:      HealthSweepBatchRunning,
		BudgetUSD:   budget,
		CreatedAt:   time.Now().UTC(),
	}
	if err := s.insertBatch(ctx, batch); err != nil {
		return nil, err
	}

	// 批次必须比创建它的 HTTP 请求活得更久。
	runCtx := context.WithoutCancel(ctx)
	go s.runBatch(runCtx, batch, groupIDs, names, input)
	return batch, nil
}

// resolveGroups 展开并校验目标分组。未指定时取全部启用分组。
func (s *HealthSweepBatchRunner) resolveGroups(ctx context.Context, requested []int64) ([]int64, map[int64]string, error) {
	names := make(map[int64]string)
	if len(requested) == 0 {
		if s.groups == nil {
			return nil, nil, infraerrors.BadRequest("HEALTH_SWEEP_NO_GROUPS", "no groups available")
		}
		groups, err := s.groups.ListActive(ctx)
		if err != nil {
			return nil, nil, err
		}
		ids := make([]int64, 0, len(groups))
		for _, group := range groups {
			ids = append(ids, group.ID)
			names[group.ID] = group.Name
		}
		if len(ids) == 0 {
			return nil, nil, infraerrors.BadRequest("HEALTH_SWEEP_NO_GROUPS", "no active groups")
		}
		return ids, names, nil
	}

	seen := make(map[int64]bool, len(requested))
	ids := make([]int64, 0, len(requested))
	for _, id := range requested {
		if id <= 0 || seen[id] {
			continue
		}
		seen[id] = true
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil, nil, infraerrors.BadRequest("HEALTH_SWEEP_NO_GROUPS", "select at least one group")
	}
	if len(ids) > HealthSweepBatchMaxGroups {
		return nil, nil, infraerrors.BadRequest("HEALTH_SWEEP_TOO_MANY_GROUPS",
			fmt.Sprintf("select at most %d groups", HealthSweepBatchMaxGroups))
	}
	if s.groups != nil {
		for _, id := range ids {
			group, err := s.groups.GetByID(ctx, id)
			if err != nil || group == nil {
				return nil, nil, infraerrors.BadRequest("HEALTH_SWEEP_INVALID_GROUP",
					fmt.Sprintf("group %d does not exist", id))
			}
			names[id] = group.Name
		}
	}
	return ids, names, nil
}

// runBatch 逐组串行执行：串行而非并发，是为了让批次预算能准确生效。
func (s *HealthSweepBatchRunner) runBatch(ctx context.Context, batch *HealthSweepBatch, groupIDs []int64, names map[int64]string, input CreateHealthSweepBatchInput) {
	failed := ""
	for _, groupID := range groupIDs {
		if ctx.Err() != nil {
			failed = "batch cancelled"
			break
		}
		// 预算检查：已花费达到上限就停止后续分组。
		if spent := s.spent(batch.ID); batch.BudgetUSD > 0 && spent >= batch.BudgetUSD {
			failed = fmt.Sprintf("budget exhausted after %d group(s); remaining groups skipped", len(groupIDs))
			logger.LegacyPrintf("service.health_sweep_batch",
				"[batch=%s] budget exhausted spent=%.6f limit=%.6f", batch.ID, spent, batch.BudgetUSD)
			break
		}
		// 单分组复用既有巡检：它负责并发、超时、分桶与持久化。
		_, err := s.sweep.CreateAndStart(ctx, CreateAccountHealthSweepInput{
			GroupID:         groupID,
			Concurrency:     input.Concurrency,
			SlowThresholdMs: input.SlowThresholdMs,
			TimeoutMs:       input.TimeoutMs,
			ModelID:         input.ModelID,
			CreatedBy:       input.InitiatorID,
		})
		if err != nil {
			logger.LegacyPrintf("service.health_sweep_batch", "[batch=%s] group=%d start failed: %v", batch.ID, groupID, err)
			failed = fmt.Sprintf("group %d: %v", groupID, err)
			continue
		}
		// 等待该组结束，避免多组同时打满上游并让预算失真。
		s.waitGroup(ctx, groupID, names)
	}

	status := HealthSweepBatchCompleted
	if failed != "" {
		status = HealthSweepBatchFailed
	}
	spent, requests := s.spentWithRequests(batch.ID)
	s.finishBatch(ctx, batch.ID, status, failed, spent, requests)
}

// waitGroup 阻塞到该分组本轮 sweep 结束。
func (s *HealthSweepBatchRunner) waitGroup(ctx context.Context, groupID int64, names map[int64]string) {
	if s.db == nil {
		return
	}
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			var status string
			err := s.db.QueryRowContext(ctx, `
				SELECT status FROM account_health_sweeps
				WHERE group_id = $1
				ORDER BY created_at DESC, id DESC
				LIMIT 1`, groupID).Scan(&status)
			if err != nil {
				return
			}
			if status != HealthSweepStatusPending && status != HealthSweepStatusRunning {
				_ = names
				return
			}
		}
	}
}

func (s *HealthSweepBatchRunner) spent(batchID string) float64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.costs[batchID]
}

func (s *HealthSweepBatchRunner) spentWithRequests(batchID string) (float64, int64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.costs[batchID], s.requests[batchID]
}

// AddCost 由探测路径在拿到真实 usage 后调用，累计到批次账单。
func (s *HealthSweepBatchRunner) AddCost(batchID string, costUSD float64, requests int64) {
	if batchID == "" {
		return
	}
	s.mu.Lock()
	s.costs[batchID] += costUSD
	s.requests[batchID] += requests
	s.mu.Unlock()
}

// GetBatch 返回批次聚合进度，供前端轮询进度条与账单。
func (s *HealthSweepBatchRunner) GetBatch(ctx context.Context, id string) (*HealthSweepBatchDetail, error) {
	batch, err := s.loadBatch(ctx, id)
	if err != nil {
		return nil, err
	}
	detail := &HealthSweepBatchDetail{Batch: batch, Groups: []HealthSweepBatchGroup{}}
	if s.db == nil {
		return detail, nil
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT group_id, group_name, id, status, total, healthy_count, failed_count, slow_count, skipped_count,
		       COALESCE(error_message, '')
		FROM account_health_sweeps
		WHERE batch_id = $1::uuid
		ORDER BY group_id`, id)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var g HealthSweepBatchGroup
		if err := rows.Scan(&g.GroupID, &g.GroupName, &g.SweepID, &g.Status, &g.Total,
			&g.Healthy, &g.Failed, &g.Slow, &g.Skipped, &g.Error); err != nil {
			return nil, err
		}
		// 已完成数 = 各项之和；running 时是部分结果。
		g.Completed = g.Healthy + g.Failed + g.Slow + g.Skipped
		detail.Groups = append(detail.Groups, g)
		detail.Progress.AccountsTotal += g.Total
		detail.Progress.AccountsDone += g.Completed
		detail.Progress.GroupsTotal++
		if g.Status != HealthSweepStatusPending && g.Status != HealthSweepStatusRunning {
			detail.Progress.GroupsCompleted++
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	detail.Progress.Running = batch.Status == HealthSweepBatchRunning
	return detail, nil
}

func (s *HealthSweepBatchRunner) insertBatch(ctx context.Context, batch *HealthSweepBatch) error {
	if s.db == nil {
		return nil
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO account_health_sweep_batches (id, initiator, initiator_id, status, budget_usd)
		VALUES ($1::uuid, $2, $3, $4, $5)`,
		batch.ID, batch.Initiator, batch.InitiatorID, batch.Status, batch.BudgetUSD)
	return err
}

func (s *HealthSweepBatchRunner) finishBatch(ctx context.Context, id, status, message string, cost float64, requests int64) {
	if s.db == nil {
		return
	}
	if _, err := s.db.ExecContext(ctx, `
		UPDATE account_health_sweep_batches
		SET status = $2, error_message = $3, cost_usd = $4, requests = $5, finished_at = NOW()
		WHERE id = $1::uuid`, id, status, message, cost, requests); err != nil {
		logger.LegacyPrintf("service.health_sweep_batch", "[batch=%s] finish failed: %v", id, err)
	}
	s.mu.Lock()
	delete(s.costs, id)
	delete(s.requests, id)
	s.mu.Unlock()
}

func (s *HealthSweepBatchRunner) loadBatch(ctx context.Context, id string) (*HealthSweepBatch, error) {
	if s.db == nil {
		return nil, infraerrors.NotFound("HEALTH_SWEEP_BATCH_NOT_FOUND", "sweep batch not found")
	}
	var b HealthSweepBatch
	err := s.db.QueryRowContext(ctx, `
		SELECT id::text, initiator, initiator_id, status, budget_usd, requests, cost_usd,
		       COALESCE(error_message, ''), created_at, finished_at
		FROM account_health_sweep_batches WHERE id = $1::uuid`, id).
		Scan(&b.ID, &b.Initiator, &b.InitiatorID, &b.Status, &b.BudgetUSD, &b.Requests,
			&b.CostUSD, &b.ErrorMessage, &b.CreatedAt, &b.FinishedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, infraerrors.NotFound("HEALTH_SWEEP_BATCH_NOT_FOUND", "sweep batch not found")
		}
		return nil, err
	}
	return &b, nil
}
