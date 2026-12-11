package service

import (
	"context"
	"time"
)

// Health sweep task states.
const (
	HealthSweepStatusPending   = "pending"
	HealthSweepStatusRunning   = "running"
	HealthSweepStatusCompleted = "completed"
	HealthSweepStatusFailed    = "failed"
	HealthSweepStatusCancelled = "cancelled"
)

// Health sweep defaults.
const (
	HealthSweepDefaultConcurrency     = 5
	HealthSweepMaxConcurrency         = 20
	HealthSweepDefaultSlowThresholdMs = 20000
	HealthSweepDefaultTimeoutMs       = 30000
	HealthSweepMaxTimeoutMs           = 300000
	HealthSweepMaxErrorLength         = 2000
	HealthSweepRetention              = 30 * 24 * time.Hour
)

// AccountHealthSweep is one "test every account in this group" run.
type AccountHealthSweep struct {
	ID              int64             `json:"id"`
	GroupID         int64             `json:"group_id"`
	GroupName       string            `json:"group_name"`
	// BatchID 非空表示这是"巡检所选分组"批次中的一个子任务。
	BatchID         string            `json:"batch_id,omitempty"`
	Status          string            `json:"status"`
	Concurrency     int               `json:"concurrency"`
	SlowThresholdMs int               `json:"slow_threshold_ms"`
	TimeoutMs       int               `json:"timeout_ms"`
	ModelID         string            `json:"model_id"`
	AccountModelIDs map[string]string `json:"account_model_ids"`
	Total           int               `json:"total"`
	Succeeded       int               `json:"succeeded"`
	FailedCount     int               `json:"failed_count"`
	SlowCount       int               `json:"slow_count"`
	HealthyCount    int               `json:"healthy_count"`
	SkippedCount    int               `json:"skipped_count"`
	ErrorMessage    string            `json:"error_message,omitempty"`
	CreatedBy       int64             `json:"created_by"`
	StartedAt       *time.Time        `json:"started_at"`
	FinishedAt      *time.Time        `json:"finished_at"`
	CreatedAt       time.Time         `json:"created_at"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

// AccountHealthSweepItem is the per-account outcome of a probe.
type AccountHealthSweepItem struct {
	ID                  int64     `json:"id"`
	SweepID             int64     `json:"sweep_id"`
	AccountID           int64     `json:"account_id"`
	AccountName         string    `json:"account_name"`
	Platform            string    `json:"platform"`
	SnapshotSchedulable bool      `json:"snapshot_schedulable"`
	SnapshotStatus      string    `json:"snapshot_status"`
	Verdict             string    `json:"verdict"`
	HTTPStatus          *int      `json:"http_status"`
	LatencyMs           int       `json:"latency_ms"`
	ErrorCategory       string    `json:"error_category,omitempty"`
	ErrorMessage        string    `json:"error_message,omitempty"`
	ProbeModel          string    `json:"probe_model,omitempty"`
	FinishedAt          time.Time `json:"finished_at"`
}

// CreateAccountHealthSweepInput is the validated input for a new sweep.
type CreateAccountHealthSweepInput struct {
	GroupID int64
	// BatchID 由多分组巡检传入，用于把各分组的子任务归到同一批次。
	BatchID string
	// Nil tests the whole group; a non-empty list tests only these accounts.
	AccountIDs             []int64
	Concurrency            int
	SlowThresholdMs        int
	TimeoutMs              int
	ModelID                string
	AccountModelIDs        map[string]string
	AccountModelCandidates map[string][]string
	CreatedBy              int64
}

// AccountHealthSweepRepository persists sweeps and their items.
type AccountHealthSweepRepository interface {
	CreateSweep(ctx context.Context, sweep *AccountHealthSweep) (*AccountHealthSweep, error)
	GetSweep(ctx context.Context, id int64) (*AccountHealthSweep, error)
	// UpdateSweep persists the task-level counters and terminal state.
	UpdateSweep(ctx context.Context, sweep *AccountHealthSweep) error
	ListItems(ctx context.Context, sweepID int64) ([]AccountHealthSweepItem, error)
	SaveItem(ctx context.Context, item *AccountHealthSweepItem) error
	// RecoverInterruptedSweeps marks sweeps left "running" by a restart as failed.
	RecoverInterruptedSweeps(ctx context.Context, reason string) (int64, error)
	// DeleteSweepsBefore prunes sweeps (and their items via cascade) older than cutoff.
	DeleteSweepsBefore(ctx context.Context, cutoff time.Time) (int64, error)
}
