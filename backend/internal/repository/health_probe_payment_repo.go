package repository

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/service"
)

type healthProbePaymentRepository struct{ db *sql.DB }

func (r *healthProbePaymentRepository) ListHistory(ctx context.Context, userID int64, filter service.PaidHealthProbeHistoryFilter) (*service.PaidHealthProbeHistory, error) {
	args := []any{userID}
	conditions := []string{"user_id=$1"}
	add := func(column, operator string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf("%s%s$%d", column, operator, len(args)))
	}
	if filter.GroupID > 0 {
		add("group_id", "=", filter.GroupID)
	}
	if filter.Start != nil {
		add("created_at", ">=", *filter.Start)
	}
	if filter.End != nil {
		add("created_at", "<", *filter.End)
	}
	where := strings.Join(conditions, " AND ")
	tokens := "(COALESCE((result->'usage'->>'input_tokens')::bigint,0)+COALESCE((result->'usage'->>'output_tokens')::bigint,0))"
	page := filter.Pagination.Page
	if page < 1 {
		page = 1
	}
	limit := filter.Pagination.Limit()
	if limit > 100 {
		limit = 100
	}
	filter.Pagination.Page, filter.Pagination.PageSize = page, limit
	result := &service.PaidHealthProbeHistory{Items: []service.PaidHealthProbeHistoryRecord{}, Page: page, PageSize: limit}
	// Keep count, totals, and rows consistent while another scan settles.
	tx, err := r.db.BeginTx(ctx, &sql.TxOptions{ReadOnly: true, Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	err = tx.QueryRowContext(ctx, "SELECT count(*),COALESCE(SUM(charged),0),COALESCE(SUM("+tokens+"),0) FROM health_probe_payments WHERE "+where, args...).Scan(&result.Total, &result.TotalCharged, &result.TotalTokens)
	if err != nil {
		return nil, err
	}
	args = append(args, limit, filter.Pagination.Offset())
	query := "SELECT id,group_id,COALESCE(result->>'name',''),status," + tokens + ",reserved,charged,CASE WHEN status='reserved' THEN 0 ELSE reserved-charged END,created_at FROM health_probe_payments WHERE " + where + fmt.Sprintf(" ORDER BY created_at DESC,id DESC LIMIT $%d OFFSET $%d", len(args)-1, len(args))
	rows, err := tx.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var record service.PaidHealthProbeHistoryRecord
		if err = rows.Scan(&record.ID, &record.GroupID, &record.GroupName, &record.Status, &record.Tokens, &record.Reserved, &record.Charged, &record.Refunded, &record.CreatedAt); err != nil {
			rows.Close()
			return nil, err
		}
		result.Items = append(result.Items, record)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	return result, tx.Commit()
}

func NewHealthProbePaymentRepository(db *sql.DB) service.HealthProbePaymentRepository {
	return &healthProbePaymentRepository{db: db}
}

func (r *healthProbePaymentRepository) Reserve(ctx context.Context, p *service.PaidHealthProbePayment) (bool, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return false, err
	}
	defer tx.Rollback()
	res, err := tx.ExecContext(ctx, `INSERT INTO health_probe_payments (id,user_id,group_id,request_fingerprint,reserved) VALUES($1,$2,$3,$4,$5) ON CONFLICT(id) DO NOTHING`, p.ID, p.UserID, p.GroupID, p.Fingerprint, p.Reserved)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	if n == 0 {
		return false, nil
	}
	res, err = tx.ExecContext(ctx, `UPDATE users SET balance=balance-$1,frozen_balance=frozen_balance+$1,updated_at=NOW() WHERE id=$2 AND deleted_at IS NULL AND status='active' AND balance >= $1`, p.Reserved, p.UserID)
	if err != nil {
		return false, err
	}
	n, err = res.RowsAffected()
	if err != nil {
		return false, err
	}
	if n != 1 {
		return false, infraerrors.BadRequest("INSUFFICIENT_PROBE_BALANCE", "insufficient available balance for the confirmed probe maximum")
	}
	return true, tx.Commit()
}

func (r *healthProbePaymentRepository) Settle(ctx context.Context, p *service.PaidHealthProbePayment) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var userID int64
	var reserved float64
	var status string
	err = tx.QueryRowContext(ctx, `SELECT user_id,reserved,status FROM health_probe_payments WHERE id=$1 FOR UPDATE`, p.ID).Scan(&userID, &reserved, &status)
	if err != nil {
		return err
	}
	if userID != p.UserID || reserved != p.Reserved {
		return infraerrors.Conflict("PAID_PROBE_CONFLICT", "settlement does not match its reservation")
	}
	if status != "reserved" {
		return nil
	}
	if math.IsNaN(p.Cost) || math.IsInf(p.Cost, 0) || math.IsNaN(p.Charged) || math.IsInf(p.Charged, 0) || math.IsNaN(p.Fee) || math.IsInf(p.Fee, 0) || p.Charged < 0 || p.Charged > reserved || p.Cost < 0 || p.Fee < 0 || p.Fee > p.Charged || (p.Status != "completed" && p.Status != "failed") {
		return infraerrors.BadRequest("INVALID_PROBE_SETTLEMENT", "invalid settlement")
	}
	res, err := tx.ExecContext(ctx, `UPDATE users SET balance=balance+$1-$2,frozen_balance=frozen_balance-$1,updated_at=NOW() WHERE id=$3 AND frozen_balance >= $1`, reserved, p.Charged, userID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return errors.New("probe reservation is missing from frozen balance")
	}
	if len(p.Result) == 0 {
		p.Result = json.RawMessage(`{}`)
	}
	_, err = tx.ExecContext(ctx, `UPDATE health_probe_payments SET status=$2,cost=$3,fee=$4,charged=$5,result=$6::jsonb,updated_at=NOW() WHERE id=$1`, p.ID, p.Status, p.Cost, p.Fee, p.Charged, string(p.Result))
	if err != nil {
		return err
	}
	return tx.Commit()
}

func (r *healthProbePaymentRepository) Get(ctx context.Context, id string, userID int64) (*service.PaidHealthProbePayment, error) {
	p := &service.PaidHealthProbePayment{}
	err := r.db.QueryRowContext(ctx, `SELECT id,user_id,group_id,request_fingerprint,status,reserved,cost,fee,charged,result FROM health_probe_payments WHERE id=$1 AND user_id=$2`, id, userID).Scan(&p.ID, &p.UserID, &p.GroupID, &p.Fingerprint, &p.Status, &p.Reserved, &p.Cost, &p.Fee, &p.Charged, &p.Result)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, infraerrors.NotFound("PAID_PROBE_NOT_FOUND", "probe was not found")
	}
	return p, err
}

// A dead process cannot keep a user's funds frozen indefinitely. Live probes
// have a 30-minute deadline; only reservations older than 45 minutes qualify.
func (r *healthProbePaymentRepository) Recover(ctx context.Context) ([]int64, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id,user_id,reserved FROM health_probe_payments WHERE status='reserved' AND created_at < NOW()-INTERVAL '45 minutes' ORDER BY created_at LIMIT 100`)
	if err != nil {
		return nil, err
	}
	var pending []*service.PaidHealthProbePayment
	for rows.Next() {
		p := &service.PaidHealthProbePayment{Status: "failed", Result: json.RawMessage(`{"error":"interrupted probe; reservation refunded"}`)}
		if err = rows.Scan(&p.ID, &p.UserID, &p.Reserved); err != nil {
			rows.Close()
			return nil, err
		}
		pending = append(pending, p)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return nil, err
	}
	var ids []int64
	for _, p := range pending {
		if err = r.Settle(ctx, p); err != nil {
			return ids, err
		}
		ids = append(ids, p.UserID)
	}
	return ids, nil
}

func (r *healthProbePaymentRepository) Revenue(ctx context.Context) (float64, float64, error) {
	var charged, fee float64
	err := r.db.QueryRowContext(ctx, `SELECT COALESCE(SUM(charged),0),COALESCE(SUM(fee),0) FROM health_probe_payments WHERE status IN ('completed','failed')`).Scan(&charged, &fee)
	return charged, fee, err
}
