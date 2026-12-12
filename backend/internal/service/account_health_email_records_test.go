package service

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/stretchr/testify/require"
	"sync/atomic"
	"testing"
	"time"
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
