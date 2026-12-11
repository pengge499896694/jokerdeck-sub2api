package repository

import (
	"context"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/stretchr/testify/require"
)

func TestHealthProbeHistoryIsScopedAndReadsSettlementWithoutBilling(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	r := &healthProbePaymentRepository{db: db}
	start := time.Date(2026, 12, 11, 0, 0, 0, 0, time.UTC)
	end := start.Add(24 * time.Hour)
	filter := service.PaidHealthProbeHistoryFilter{Pagination: pagination.PaginationParams{Page: 2, PageSize: 20}, GroupID: 7, Start: &start, End: &end}
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT count\(\*\).*FROM health_probe_payments WHERE user_id=\$1 AND group_id=\$2 AND created_at>=\$3 AND created_at<\$4`).WithArgs(int64(42), int64(7), start, end).WillReturnRows(sqlmock.NewRows([]string{"total", "charged", "tokens"}).AddRow(21, .21, 11))
	mock.ExpectQuery(`SELECT id,group_id.*FROM health_probe_payments WHERE user_id=\$1 AND group_id=\$2 AND created_at>=\$3 AND created_at<\$4 ORDER BY created_at DESC,id DESC LIMIT \$5 OFFSET \$6`).WithArgs(int64(42), int64(7), start, end, 20, 20).WillReturnRows(sqlmock.NewRows([]string{"id", "group_id", "group_name", "status", "tokens", "reserved", "charged", "refunded", "created_at"}).AddRow("receipt", 7, "deleted-group", "completed", 11, 1, .21, .79, start))
	mock.ExpectCommit()
	result, err := r.ListHistory(context.Background(), 42, filter)
	require.NoError(t, err)
	require.EqualValues(t, 21, result.Total)
	require.Equal(t, .21, result.TotalCharged)
	require.EqualValues(t, 11, result.TotalTokens)
	require.Equal(t, "deleted-group", result.Items[0].GroupName)
	require.Equal(t, .79, result.Items[0].Refunded)
	require.NoError(t, mock.ExpectationsWereMet())
}

func TestHealthProbeHistoryCapsPageSizeAndReturnsAnEmptyArray(t *testing.T) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT count\(\*\).*WHERE user_id=\$1`).WithArgs(int64(42)).WillReturnRows(sqlmock.NewRows([]string{"total", "charged", "tokens"}).AddRow(0, 0, 0))
	mock.ExpectQuery(`SELECT id,group_id.*WHERE user_id=\$1 ORDER BY created_at DESC,id DESC LIMIT \$2 OFFSET \$3`).WithArgs(int64(42), 100, 0).WillReturnRows(sqlmock.NewRows([]string{"id", "group_id", "group_name", "status", "tokens", "reserved", "charged", "refunded", "created_at"}))
	mock.ExpectCommit()
	result, err := (&healthProbePaymentRepository{db: db}).ListHistory(context.Background(), 42, service.PaidHealthProbeHistoryFilter{Pagination: pagination.PaginationParams{PageSize: 1000}})
	require.NoError(t, err)
	require.Equal(t, 100, result.PageSize)
	require.NotNil(t, result.Items)
	require.Empty(t, result.Items)
	require.NoError(t, mock.ExpectationsWereMet())
}
