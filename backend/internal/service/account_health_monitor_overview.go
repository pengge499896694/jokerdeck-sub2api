package service

import (
	"context"
	"sort"
	"strings"
	"time"
)

type AccountHealthMonitorModel struct {
	CheckedAt *time.Time `json:"checked_at,omitempty"`
	Source    string     `json:"source,omitempty"`
	ModelID   string     `json:"model_id"`
	Status    string     `json:"status"`
}

// The user response is an explicit allowlist of fields. Account identities,
// errors, notification settings and upstream details never enter this DTO.
type AccountHealthMonitorSummaryGroup struct {
	Usage     HealthProbeTokenSummary     `json:"usage"`
	CheckedAt *time.Time                  `json:"checked_at"`
	ID        int64                       `json:"id"`
	Name      string                      `json:"name"`
	Total     int                         `json:"total"`
	Healthy   int                         `json:"healthy"`
	Checked   bool                        `json:"checked"`
	Models    []AccountHealthMonitorModel `json:"models"`
}

type AccountHealthMonitorOverview struct {
	LastUsage      HealthProbeTokenSummary            `json:"last_usage"`
	Usage          HealthProbeTokenSummary            `json:"usage"`
	UsageStartedAt *time.Time                         `json:"usage_started_at"`
	CheckedAt      *time.Time                         `json:"checked_at"`
	Enabled        bool                               `json:"enabled"`
	PassiveEnabled bool                               `json:"passive_enabled"`
	Running        bool                               `json:"running"`
	StartedAt      *time.Time                         `json:"started_at"`
	NextRunAt      *time.Time                         `json:"next_run_at"`
	Groups         []AccountHealthMonitorSummaryGroup `json:"groups"`
}

func summarizeAccountHealthModels(report AccountHealthMonitorGroup, group *Group, checked bool) []AccountHealthMonitorModel {
	models := make(map[string]AccountHealthMonitorModel)
	add := func(model string, status string) {
		model = strings.TrimSpace(model)
		if model == "" || strings.Contains(model, "*") || (group != nil && !group.ModelAllowlist.Allows(model)) {
			return
		}
		key := strings.ToLower(model)
		previous, exists := models[key]
		if exists && (previous.Status == "available" || previous.Status == "unavailable" && status == "unknown") {
			return
		}
		models[key] = AccountHealthMonitorModel{ModelID: model, Status: status}
	}
	if group != nil && group.ModelAllowlistEnabled() {
		for _, model := range group.ModelAllowlist.Models {
			add(model, "unknown")
		}
	}
	for _, account := range report.Accounts {
		for _, model := range account.Models {
			status := "unknown"
			if account.State == "healthy" && account.Schedulable && model.Healthy && !model.Skipped {
				status = "available"
			} else if model.Attempts > 0 && !model.Skipped && account.State != "manual_disabled" && account.State != "expired" {
				status = "unavailable"
			}
			add(model.ModelID, status)
			key := strings.ToLower(strings.TrimSpace(model.ModelID))
			if v, exists := models[key]; exists && v.Status == status && !model.Skipped && !model.CheckedAt.IsZero() && (v.CheckedAt == nil || model.CheckedAt.After(*v.CheckedAt)) {
				checkedAt := model.CheckedAt
				v.CheckedAt = &checkedAt
				v.Source = model.Source
				models[key] = v
			}
		}
	}
	result := make([]AccountHealthMonitorModel, 0, len(models))
	for _, model := range models {
		result = append(result, model)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ModelID < result[j].ModelID })
	return result
}

// Only groups authorized by the caller are projected, using the latest scan.
// This read never starts probes or exposes the administrator monitor response.
func (s *AccountHealthMonitorService) GetOverview(ctx context.Context, visible []Group) (*AccountHealthMonitorOverview, error) {
	config, state, err := s.read(ctx)
	if err != nil {
		return nil, err
	}
	if s.accounts != nil {
		state.Groups, err = s.projectGroups(ctx, visible, state.Groups)
		if err != nil {
			return nil, err
		}
	}
	previous := make(map[int64]AccountHealthMonitorGroup, len(state.Groups))
	for _, report := range state.Groups {
		previous[report.ID] = report
	}
	view := &AccountHealthMonitorOverview{CheckedAt: state.FinishedAt, UsageStartedAt: state.UsageStartedAt, Enabled: config.Enabled, PassiveEnabled: config.Passive.Enabled, Running: state.Running, StartedAt: state.StartedAt, Groups: make([]AccountHealthMonitorSummaryGroup, 0, len(visible))}
	seen := map[int64]bool{}
	var usage, lastUsage HealthProbeUsage
	view.NextRunAt = healthMonitorNextRun(config, state)
	for _, group := range visible {
		report, exists := previous[group.ID]
		checked := exists && report.Error == "" && report.CheckedAt != nil && (report.Unknown == 0 || report.Healthy > 0)
		summary := AccountHealthMonitorSummaryGroup{ID: group.ID, Name: group.Name, Total: report.Total, Healthy: report.Healthy, Checked: checked}
		summary.CheckedAt = report.CheckedAt
		summary.Usage = healthProbeTokenSummary(report.Usage)
		for _, account := range report.Accounts {
			if !seen[account.ID] {
				seen[account.ID] = true
				usage.add(state.CumulativeUsage[account.ID])
				if state.RunGroupID == 0 || state.RunGroupID == group.ID {
					lastUsage.add(account.Usage)
				}
			}
		}
		if !exists {
			summary.Total = int(group.AccountCount)
		}
		summary.Models = summarizeAccountHealthModels(report, &group, checked)
		view.Groups = append(view.Groups, summary)
	}
	view.Usage = healthProbeTokenSummary(usage)
	view.LastUsage = healthProbeTokenSummary(lastUsage)
	sort.Slice(view.Groups, func(i, j int) bool { return view.Groups[i].ID < view.Groups[j].ID })
	return view, nil
}

// A separate token-only type ensures costs cannot leak through JSON nesting.
type HealthProbeTokenSummary struct {
	InputTokens      int64 `json:"input_tokens"`
	OutputTokens     int64 `json:"output_tokens"`
	CachedTokens     int64 `json:"cached_tokens"`
	Requests         int64 `json:"requests"`
	ReportedRequests int64 `json:"reported_requests"`
}

func healthProbeTokenSummary(u HealthProbeUsage) HealthProbeTokenSummary {
	return HealthProbeTokenSummary{InputTokens: u.InputTokens, OutputTokens: u.OutputTokens, CachedTokens: u.CachedTokens, Requests: u.Requests, ReportedRequests: u.ReportedRequests}
}
