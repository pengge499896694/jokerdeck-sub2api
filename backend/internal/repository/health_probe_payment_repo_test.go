package repository

import (
	"context"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestHealthProbeReserveRollsBackJobWhenBalanceInsufficient(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	r := &healthProbePaymentRepository{db: db}
	p := &service.PaidHealthProbePayment{ID: "id", UserID: 42, GroupID: 1, Fingerprint: "fp", Reserved: 1}
	mock.ExpectBegin()
	mock.ExpectExec("INSERT INTO health_probe_payments").WithArgs("id", int64(42), int64(1), "fp", 1.).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("UPDATE users SET balance=balance-").WithArgs(1., int64(42)).WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectRollback()
	ok, err := r.Reserve(context.Background(), p)
	require.Error(t, err)
	require.False(t, ok)
	require.NoError(t, mock.ExpectationsWereMet())
}
func TestHealthProbeSettlementLocksReceiptAndDoesNotDeductTwice(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	r := &healthProbePaymentRepository{db: db}
	p := &service.PaidHealthProbePayment{ID: "id", UserID: 42, Reserved: 1, Status: "completed", Cost: .2, Charged: .21, Fee: .01}
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT user_id,reserved,status.*FOR UPDATE").WithArgs("id").WillReturnRows(sqlmock.NewRows([]string{"user_id", "reserved", "status"}).AddRow(42, 1, "reserved"))
	mock.ExpectExec("UPDATE users SET balance=balance\\+\\$1-\\$2").WithArgs(1., .21, int64(42)).WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec("UPDATE health_probe_payments SET status").WithArgs("id", "completed", .2, .01, .21, "{}").WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectCommit()
	require.NoError(t, r.Settle(context.Background(), p))
	mock.ExpectBegin()
	mock.ExpectQuery("SELECT user_id,reserved,status.*FOR UPDATE").WithArgs("id").WillReturnRows(sqlmock.NewRows([]string{"user_id", "reserved", "status"}).AddRow(42, 1, "completed"))
	mock.ExpectRollback()
	require.NoError(t, r.Settle(context.Background(), p))
	require.NoError(t, mock.ExpectationsWereMet())
}
