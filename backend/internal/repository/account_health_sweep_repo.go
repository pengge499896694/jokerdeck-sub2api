package repository

import (
	"context"
	"database/sql"
	"errors"
	"time"

	dbent "github.com/Wei-Shaw/sub2api/ent"
	"github.com/Wei-Shaw/sub2api/ent/accounthealthsweep"
	"github.com/Wei-Shaw/sub2api/ent/accounthealthsweepitem"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

// accountHealthSweepRepository 实现 service.AccountHealthSweepRepository。
//
// 选型说明：
//   - 全部走 ent：查询简单，没有需要手工优化的聚合
//   - 明细写入是逐行 upsert（同一 sweep 内 account_id 唯一），
//     使执行过程中就能轮询到部分结果
//   - batch_id 是后加的列且不进 ent schema，故用原生 SQL 读写，
//     避免为单个聚合字段重新生成整套 ent 代码。
type accountHealthSweepRepository struct {
	client *dbent.Client
	// sqlDB 用于 batch_id 这类未纳入 ent schema 的列。
	sqlDB *sql.DB
}

// NewAccountHealthSweepRepository 创建仓储实例。
func NewAccountHealthSweepRepository(client *dbent.Client, sqlDB *sql.DB) service.AccountHealthSweepRepository {
	return &accountHealthSweepRepository{client: client, sqlDB: sqlDB}
}

func (r *accountHealthSweepRepository) CreateSweep(ctx context.Context, sweep *service.AccountHealthSweep) (*service.AccountHealthSweep, error) {
	client := clientFromContext(ctx, r.client)
	create := client.AccountHealthSweep.Create().
		SetGroupID(sweep.GroupID).
		SetGroupName(sweep.GroupName).
		SetConcurrency(sweep.Concurrency).
		SetSlowThresholdMs(sweep.SlowThresholdMs).
		SetTimeoutMs(sweep.TimeoutMs).
		SetCreatedBy(sweep.CreatedBy)
	if sweep.ModelID != "" {
		create = create.SetModelID(sweep.ModelID)
	}
	if len(sweep.AccountModelIDs) > 0 {
		create = create.SetAccountModelIds(sweep.AccountModelIDs)
	}
	created, err := create.Save(ctx)
	if err != nil {
		return nil, err
	}
	// batch_id 不在 ent schema 内，单独回写。
	if sweep.BatchID != "" && r.sqlDB != nil {
		if _, err := r.sqlDB.ExecContext(ctx,
			`UPDATE account_health_sweeps SET batch_id = $1::uuid WHERE id = $2`, sweep.BatchID, created.ID); err != nil {
			return nil, err
		}
	}
	result := sweepEntityToService(created)
	result.BatchID = sweep.BatchID
	return result, nil
}

func (r *accountHealthSweepRepository) GetSweep(ctx context.Context, id int64) (*service.AccountHealthSweep, error) {
	client := clientFromContext(ctx, r.client)
	entity, err := client.AccountHealthSweep.Get(ctx, id)
	if err != nil {
		if dbent.IsNotFound(err) {
			return nil, service.ErrAccountHealthSweepNotFound
		}
		return nil, err
	}
	return sweepEntityToService(entity), nil
}

func (r *accountHealthSweepRepository) UpdateSweep(ctx context.Context, sweep *service.AccountHealthSweep) error {
	if sweep == nil || sweep.ID == 0 {
		return errors.New("sweep id is required")
	}
	client := clientFromContext(ctx, r.client)
	update := client.AccountHealthSweep.UpdateOneID(sweep.ID).
		SetStatus(accounthealthsweep.Status(sweep.Status)).
		SetTotal(sweep.Total).
		SetSucceeded(sweep.Succeeded).
		SetFailedCount(sweep.FailedCount).
		SetSlowCount(sweep.SlowCount).
		SetHealthyCount(sweep.HealthyCount).
		SetSkippedCount(sweep.SkippedCount)
	if sweep.ErrorMessage != "" {
		update = update.SetErrorMessage(sweep.ErrorMessage)
	} else {
		update = update.ClearErrorMessage()
	}
	if sweep.StartedAt != nil {
		update = update.SetStartedAt(*sweep.StartedAt)
	}
	if sweep.FinishedAt != nil {
		update = update.SetFinishedAt(*sweep.FinishedAt)
	}
	_, err := update.Save(ctx)
	if err != nil {
		if dbent.IsNotFound(err) {
			return service.ErrAccountHealthSweepNotFound
		}
		return err
	}
	return nil
}

func (r *accountHealthSweepRepository) ListItems(ctx context.Context, sweepID int64) ([]service.AccountHealthSweepItem, error) {
	client := clientFromContext(ctx, r.client)
	entities, err := client.AccountHealthSweepItem.Query().
		Where(accounthealthsweepitem.SweepIDEQ(sweepID)).
		Order(dbent.Asc(accounthealthsweepitem.FieldAccountID)).
		All(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]service.AccountHealthSweepItem, 0, len(entities))
	for _, entity := range entities {
		items = append(items, sweepItemEntityToService(entity))
	}
	return items, nil
}

func (r *accountHealthSweepRepository) SaveItem(ctx context.Context, item *service.AccountHealthSweepItem) error {
	if item == nil {
		return errors.New("item is required")
	}
	client := clientFromContext(ctx, r.client)

	var httpStatus sql.NullInt64
	if item.HTTPStatus != nil {
		httpStatus = sql.NullInt64{Int64: int64(*item.HTTPStatus), Valid: true}
	}

	saved, err := client.AccountHealthSweepItem.Create().
		SetSweepID(item.SweepID).
		SetAccountID(item.AccountID).
		SetAccountName(item.AccountName).
		SetPlatform(item.Platform).
		SetSnapshotSchedulable(item.SnapshotSchedulable).
		SetSnapshotStatus(item.SnapshotStatus).
		SetVerdict(accounthealthsweepitem.Verdict(item.Verdict)).
		SetNillableHTTPStatus(nullIntPointer(httpStatus)).
		SetLatencyMs(item.LatencyMs).
		SetErrorCategory(item.ErrorCategory).
		SetErrorMessage(item.ErrorMessage).
		SetProbeModel(item.ProbeModel).
		OnConflictColumns(accounthealthsweepitem.FieldSweepID, accounthealthsweepitem.FieldAccountID).
		UpdateNewValues().
		ID(ctx)
	if err != nil {
		return err
	}
	item.ID = saved
	return nil
}

func (r *accountHealthSweepRepository) RecoverInterruptedSweeps(ctx context.Context, reason string) (int64, error) {
	if reason == "" {
		reason = "interrupted"
	}
	client := clientFromContext(ctx, r.client)
	now := time.Now()
	affected, err := client.AccountHealthSweep.Update().
		Where(
			accounthealthsweep.StatusIn(accounthealthsweep.StatusPending, accounthealthsweep.StatusRunning),
			accounthealthsweep.FinishedAtIsNil(),
		).
		SetStatus(accounthealthsweep.StatusFailed).
		SetErrorMessage(reason).
		SetFinishedAt(now).
		Save(ctx)
	if err != nil {
		return 0, err
	}
	return int64(affected), nil
}

func (r *accountHealthSweepRepository) DeleteSweepsBefore(ctx context.Context, cutoff time.Time) (int64, error) {
	client := clientFromContext(ctx, r.client)
	affected, err := client.AccountHealthSweep.Delete().
		Where(accounthealthsweep.CreatedAtLT(cutoff)).
		Exec(ctx)
	if err != nil {
		return 0, err
	}
	return int64(affected), nil
}

func sweepEntityToService(entity *dbent.AccountHealthSweep) *service.AccountHealthSweep {
	if entity == nil {
		return nil
	}
	return &service.AccountHealthSweep{
		ID:              entity.ID,
		GroupID:         entity.GroupID,
		GroupName:       entity.GroupName,
		Status:          string(entity.Status),
		Concurrency:     entity.Concurrency,
		SlowThresholdMs: entity.SlowThresholdMs,
		TimeoutMs:       entity.TimeoutMs,
		ModelID:         derefString(entity.ModelID),
		AccountModelIDs: entity.AccountModelIds,
		Total:           entity.Total,
		Succeeded:       entity.Succeeded,
		FailedCount:     entity.FailedCount,
		SlowCount:       entity.SlowCount,
		HealthyCount:    entity.HealthyCount,
		SkippedCount:    entity.SkippedCount,
		ErrorMessage:    derefString(entity.ErrorMessage),
		CreatedBy:       entity.CreatedBy,
		StartedAt:       entity.StartedAt,
		FinishedAt:      entity.FinishedAt,
		CreatedAt:       entity.CreatedAt,
		UpdatedAt:       entity.UpdatedAt,
	}
}

func sweepItemEntityToService(entity *dbent.AccountHealthSweepItem) service.AccountHealthSweepItem {
	item := service.AccountHealthSweepItem{
		ID:                  entity.ID,
		SweepID:             entity.SweepID,
		AccountID:           entity.AccountID,
		AccountName:         entity.AccountName,
		Platform:            entity.Platform,
		SnapshotSchedulable: entity.SnapshotSchedulable,
		SnapshotStatus:      entity.SnapshotStatus,
		Verdict:             string(entity.Verdict),
		LatencyMs:           entity.LatencyMs,
		ErrorCategory:       entity.ErrorCategory,
		ErrorMessage:        entity.ErrorMessage,
		ProbeModel:          entity.ProbeModel,
		FinishedAt:          entity.FinishedAt,
	}
	if entity.HTTPStatus != nil {
		status := *entity.HTTPStatus
		item.HTTPStatus = &status
	}
	return item
}

// nullIntPointer converts sql.NullInt64 into the optional int ent expects.
func nullIntPointer(value sql.NullInt64) *int {
	if !value.Valid {
		return nil
	}
	converted := int(value.Int64)
	return &converted
}
