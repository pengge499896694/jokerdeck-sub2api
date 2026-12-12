package service

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestAccountHealthEmailRecordsSuccessFailureAndValidation(t *testing.T) {
	s, _ := newTestMonitor()
	ctx := context.Background()
	require.NoError(t, s.SendTestEmail(ctx, "", "Email test", "body"))
	s.send = func(context.Context, string, string, string) error { return errors.New("smtp auth: 535 Login fail") }
	err := s.SendTestEmail(ctx, "", "Email test failed", "body")
	require.Error(t, err)
	require.Contains(t, err.Error(), "SMTP 535")
	require.Contains(t, err.Error(), "已保存的邮箱设置")
	require.Contains(t, err.Error(), "先保存设置")
	require.Error(t, s.SendTestEmail(ctx, "bad", "invalid", "body"))
	records, err := s.HealthEmailRecords(ctx)
	require.NoError(t, err)
	require.Len(t, records, 2)
	bySubject := map[string]HealthEmailRecord{}
	for _, record := range records {
		bySubject[record.Subject] = record
	}
	require.Equal(t, "failed", bySubject["Email test failed"].Status)
	require.Contains(t, bySubject["Email test failed"].Error, "授权码")
	require.Equal(t, "success", bySubject["Email test"].Status)
	require.NotNil(t, bySubject["Email test"].FinishedAt)
	raw, _ := json.Marshal(records)
	require.NotContains(t, string(raw), "body")
}
func TestAccountHealthEmailRecordsRetention(t *testing.T) {
	s, _ := newTestMonitor()
	ctx := context.Background()
	for i := 0; i < 102; i++ {
		require.NoError(t, s.sendRecordedHealthEmail(ctx, "test@example.com", "test", "not stored", "test"))
	}
	records, err := s.HealthEmailRecords(ctx)
	require.NoError(t, err)
	require.Len(t, records, 100)
}

func TestAccountHealthEmailRecordsBatchDeleteSelectedOnly(t *testing.T) {
	s, _ := newTestMonitor()
	ctx := context.Background()
	require.NoError(t, s.settings.Set(ctx, "smtp_host", "smtp.example.com"))
	for _, id := range []string{strings.Repeat("a", 32), strings.Repeat("b", 32), strings.Repeat("c", 32)} {
		require.NoError(t, s.saveHealthEmailRecord(ctx, HealthEmailRecord{ID: id, Status: "failed"}))
	}
	deleted, err := s.DeleteHealthEmailRecords(ctx, []string{strings.Repeat("a", 32), strings.Repeat("a", 32), strings.Repeat("c", 32), strings.Repeat("d", 32)})
	require.NoError(t, err)
	require.Equal(t, 2, deleted)
	records, err := s.HealthEmailRecords(ctx)
	require.NoError(t, err)
	require.Len(t, records, 1)
	require.Equal(t, strings.Repeat("b", 32), records[0].ID)
	values, err := s.settings.GetAll(ctx)
	require.NoError(t, err)
	require.Equal(t, "smtp.example.com", values["smtp_host"])
	deleted, err = s.DeleteHealthEmailRecords(ctx, []string{strings.Repeat("a", 32)})
	require.NoError(t, err)
	require.Zero(t, deleted)
}

func TestAccountHealthEmailRecordsBatchDeleteValidatesBeforeDeleting(t *testing.T) {
	valid := strings.Repeat("a", 32)
	for _, ids := range [][]string{nil, {}, {valid, "smtp_host"}, {valid, strings.Repeat("g", 32)}, {valid, strings.Repeat("a", 31)}, make([]string, 101)} {
		s, _ := newTestMonitor()
		ctx := context.Background()
		require.NoError(t, s.saveHealthEmailRecord(ctx, HealthEmailRecord{ID: valid, Status: "success"}))
		deleted, err := s.DeleteHealthEmailRecords(ctx, ids)
		require.Error(t, err)
		require.Zero(t, deleted)
		records, err := s.HealthEmailRecords(ctx)
		require.NoError(t, err)
		require.Len(t, records, 1)
	}
}

func TestAccountHealthEmailRecordsBatchDeleteRejectsSendingBeforeDeleting(t *testing.T) {
	s, _ := newTestMonitor()
	ctx := context.Background()
	finishedID, sendingID := strings.Repeat("a", 32), strings.Repeat("b", 32)
	require.NoError(t, s.saveHealthEmailRecord(ctx, HealthEmailRecord{ID: finishedID, Status: "success"}))
	require.NoError(t, s.saveHealthEmailRecord(ctx, HealthEmailRecord{ID: sendingID, Status: "sending"}))
	deleted, err := s.DeleteHealthEmailRecords(ctx, []string{finishedID, sendingID})
	require.ErrorContains(t, err, "仍在发送")
	require.Zero(t, deleted)
	records, err := s.HealthEmailRecords(ctx)
	require.NoError(t, err)
	require.Len(t, records, 2)
}

func TestAccountHealthManualRunWorksWithAutomaticDisabledAndExhaustedBudget(t *testing.T) {
	s, _ := newTestMonitor()
	ctx := context.Background()
	config := DefaultAccountHealthMonitorConfig()
	require.False(t, config.Enabled)
	config.DailyBudgetLimit = .001
	raw, _ := json.Marshal(config)
	require.NoError(t, s.settings.Set(ctx, healthMonitorConfigKey, string(raw)))
	state := AccountHealthMonitorState{DailyBudget: HealthMonitorDailyBudget{Date: healthBudgetDate(time.Now()), Used: 2}}
	require.NoError(t, s.saveState(ctx, state))
	s.pricing = nil
	var calls atomic.Int32
	s.probe = func(context.Context, int64, string) (*ScheduledTestResult, error) {
		calls.Add(1)
		return &ScheduledTestResult{Status: "success", Usage: HealthProbeUsage{Requests: 1, ReportedRequests: 1, InputTokens: 7, OutputTokens: 2}}, nil
	}
	require.NoError(t, s.RunNow(ctx))
	s.runs.Wait()
	view, err := s.Get(ctx)
	require.NoError(t, err)
	require.False(t, view.Config.Enabled)
	require.EqualValues(t, 2, calls.Load())
	require.Equal(t, "full", view.State.RunMode)
	require.EqualValues(t, 14, view.State.LastUsage.InputTokens)
	require.Nil(t, view.State.NextRunAt)
}
