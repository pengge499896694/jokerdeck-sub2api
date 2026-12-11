package service

import (
	"context"
	"encoding/json"
	"regexp"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/stretchr/testify/require"
)

func TestPassiveRecordsFilterAndPagination(t *testing.T) {
	s, _ := newTestMonitor()
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()
	s.db = db
	start := time.Now().UTC().Add(-time.Hour)
	filter := PassiveHealthRecordFilter{Kind: "samples", GroupID: 7, Model: "model' OR TRUE --", Event: "breach", Start: &start, Page: 2, PageSize: 20}
	query, count, args, err := passiveHealthRecordsQuery(filter)
	require.NoError(t, err)
	require.NotContains(t, query, filter.Model)
	require.Len(t, args, 4)
	mock.ExpectQuery(regexp.QuoteMeta(count)).WithArgs(int64(7), filter.Model, true, start).WillReturnRows(sqlmock.NewRows([]string{"count"}).AddRow(21))
	mock.ExpectQuery(regexp.QuoteMeta(query+" LIMIT $5 OFFSET $6")).WithArgs(int64(7), filter.Model, true, start, 20, int64(20)).WillReturnRows(sqlmock.NewRows([]string{"id", "account_id", "account_name", "group_names", "model", "event", "ttft_ms", "threshold_ms", "breach_streak", "breach_ratio", "detail", "created_at"}).AddRow(9, 3, "account", "group seven", filter.Model, "breach", 45000, 30000, 2, 0, "", start))
	result, err := s.ListPassiveRecords(context.Background(), filter)
	require.NoError(t, err)
	require.EqualValues(t, 21, result.Total)
	require.Len(t, result.Items, 1)
	require.Equal(t, "group seven", result.Items[0].GroupNames)
	require.Equal(t, 45000, result.Items[0].TTFTMs)
	require.NoError(t, mock.ExpectationsWereMet())
	_, _, _, err = passiveHealthRecordsQuery(PassiveHealthRecordFilter{Kind: "other"})
	require.Error(t, err)
}

func TestPassiveConfigReloadAndHotThresholdUpdate(t *testing.T) {
	m := newTestPassive(newPassiveTestAccounts(), DefaultPassiveHealthConfig())
	m.baselines[1] = 20000
	m.thresholds[1] = 60000
	config := DefaultAccountHealthMonitorConfig()
	config.Enabled = false
	config.Passive.Enabled = false
	config.Passive.BaselineFactor = 4
	data, err := json.Marshal(config)
	require.NoError(t, err)
	m.SetSettings(&monitorSettings{values: map[string]string{healthMonitorConfigKey: string(data)}})
	require.False(t, m.Config().Enabled, "saved passive switch survives a restart")
	require.Equal(t, 80000, m.cachedThreshold(1, m.Config()))
	config.Passive.Enabled = true
	config.Passive.BaselineFactor = 2
	m.SetConfig(config.Passive)
	require.Equal(t, 40000, m.cachedThreshold(1, m.Config()), "threshold changes apply immediately")
}
