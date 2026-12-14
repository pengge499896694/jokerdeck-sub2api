package service

import (
	"context"
	"html"
	"net/mail"
	"sort"
	"strings"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
)

type HealthMonitorProgress struct {
	Total           int `json:"total"`
	Completed       int `json:"completed"`
	ModelsTotal     int `json:"models_total"`
	ModelsCompleted int `json:"models_completed"`
}

var healthMonitorBeijing = time.FixedZone("Asia/Shanghai", 8*60*60)

type healthMonitorUsageLedger struct {
	DailyBudget HealthMonitorDailyBudget   `json:"daily_budget"`
	StartedAt   *time.Time                 `json:"started_at"`
	Accounts    map[int64]HealthProbeUsage `json:"accounts"`
}

func normalizeHealthMonitorIntervals(c *AccountHealthMonitorConfig) {
	if c.IntervalMinutes == 0 {
		c.IntervalMinutes = 60
	}
	if c.NightIntervalMinutes == 0 {
		c.NightIntervalMinutes = 60
	}
}
func healthMonitorNextSlot(c AccountHealthMonitorConfig, anchor time.Time) time.Time {
	local := anchor.In(healthMonitorBeijing)
	interval := c.IntervalMinutes
	boundary := time.Date(local.Year(), local.Month(), local.Day(), 22, 0, 0, 0, healthMonitorBeijing)
	if local.Hour() < 8 {
		interval = c.NightIntervalMinutes
		boundary = time.Date(local.Year(), local.Month(), local.Day(), 8, 0, 0, 0, healthMonitorBeijing)
	}
	if local.Hour() >= 22 {
		interval = c.NightIntervalMinutes
		boundary = time.Date(local.Year(), local.Month(), local.Day()+1, 8, 0, 0, 0, healthMonitorBeijing)
	}
	if interval < 5 {
		interval = 60
	}
	next := anchor.Add(time.Duration(interval) * time.Minute)
	if next.After(boundary) {
		next = boundary
	}
	return next.UTC()
}
func healthMonitorNextRun(c AccountHealthMonitorConfig, state AccountHealthMonitorState) *time.Time {
	if !c.Enabled {
		return nil
	}
	if state.Running {
		return state.NextRunAt
	}
	start, finish := state.ScheduleStartedAt, state.ScheduleFinishedAt
	if start == nil {
		start = state.StartedAt
		finish = state.FinishedAt
	}
	if start == nil {
		start = finish
	}
	if start == nil {
		start = state.InitializedAt
	}
	if start == nil {
		return state.NextRunAt
	}
	next := healthMonitorNextSlot(c, *start)
	if finish != nil {
		for finish.After(next) {
			next = healthMonitorNextSlot(c, next)
		}
	}
	return &next
}

// Membership and manual account changes are read on every view request, so old
// snapshots cannot resurrect deleted groups/accounts or advertise disabled ones.
func (s *AccountHealthMonitorService) projectGroups(ctx context.Context, groups []Group, previous []AccountHealthMonitorGroup) ([]AccountHealthMonitorGroup, error) {
	old := map[int64]AccountHealthMonitorGroup{}
	for _, g := range previous {
		old[g.ID] = g
	}
	result := make([]AccountHealthMonitorGroup, 0, len(groups))
	for _, group := range groups {
		g := old[group.ID]
		g.ID = group.ID
		g.Name = group.Name
		g.Platform = group.Platform
		g.RateMultiplier = group.RateMultiplier
		accounts, err := s.accounts.ListByGroup(ctx, group.ID)
		if err != nil {
			return nil, err
		}
		byID := map[int64]AccountHealthMonitorAccount{}
		for _, a := range g.Accounts {
			byID[a.ID] = a
		}
		g.Accounts = []AccountHealthMonitorAccount{}
		g.Total = len(accounts)
		g.Healthy = 0
		g.Unknown = 0
		g.Usage = HealthProbeUsage{}
		for _, a := range accounts {
			report, exists := byID[a.ID]
			if !exists {
				report = AccountHealthMonitorAccount{ID: a.ID, State: "unknown", Models: []AccountModelHealthResult{}}
			}
			report.Name = a.Name
			report.Schedulable = a.Schedulable
			report.Models = observedAccountModels(a, report.Models)
			if report.State == "healthy" {
				report.State = "unknown"
			}
			for i := range report.Models {
				m := &report.Models[i]
				canSchedule := a.IsSchedulable() && a.IsModelSupported(m.ModelID) && a.GetModelRateLimitRemainingTimeWithContext(ctx, m.ModelID) <= 0
				m.Schedulable = &canSchedule
				if !m.Skipped && !m.CheckedAt.IsZero() && (g.CheckedAt == nil || m.CheckedAt.After(*g.CheckedAt)) {
					checkedAt := m.CheckedAt
					g.CheckedAt = &checkedAt
				}
				if !m.Skipped && m.Healthy && canSchedule && healthSummaryModelAllowed(&group, m.ModelID) {
					report.State = "healthy"
				}
			}
			if a.Status == StatusDisabled || (!a.Schedulable && !accountHealthAutoDisabled(&a)) {
				report.State = "manual_disabled"
			}
			if a.ExpiresAt != nil && !a.ExpiresAt.After(time.Now()) {
				report.State = "expired"
				report.Schedulable = false
			}
			if report.State == "unknown" {
				g.Unknown++
			}
			if report.State == "healthy" && report.Schedulable {
				for _, model := range report.Models {
					if model.Healthy && !model.Skipped && (model.Schedulable == nil || *model.Schedulable) && healthSummaryModelAllowed(&group, model.ModelID) {
						g.Healthy++
						break
					}
				}
			}
			g.Usage.add(report.Usage)
			g.Accounts = append(g.Accounts, report)
		}
		g.Outage = g.Healthy == 0 && g.Unknown == 0 && g.CheckedAt != nil
		g.Checked = g.CheckedAt != nil && g.Error == "" && (g.Unknown == 0 || g.Healthy > 0)
		g.Models = summarizeAccountHealthModels(g, &group, g.CheckedAt != nil)
		result = append(result, g)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}

func healthProbeMediaModel(model string) bool {
	m := strings.ToLower(model)
	return IsGPTImageGenerationModel(model) || isImageGenerationModel(model) || strings.Contains(m, "nano") || strings.Contains(m, "image") || strings.Contains(m, "video") || strings.Contains(m, "tts") || strings.Contains(m, "voice")
}

func (s *AccountHealthMonitorService) priceUsage(account Account, model string, usage HealthProbeUsage) HealthProbeUsage {
	if usage.ReportedRequests == 0 || s.pricing == nil || healthProbeMediaModel(model) {
		return usage
	}
	price := s.pricing.GetIdentifiedModelPricing(accountHealthProbeUpstreamModel(&account, model))
	if price == nil || price.TokenPricingAbsent {
		return usage
	}
	input := healthMaxInt64(0, usage.InputTokens-usage.CachedTokens-usage.CacheCreationTokens)
	cacheRate := price.CacheReadInputTokenCost
	if cacheRate == 0 && !price.SupportsPromptCaching {
		cacheRate = price.InputCostPerToken
	}
	creationRate := price.CacheCreationInputTokenCost
	if creationRate == 0 {
		creationRate = price.InputCostPerToken
	}
	usage.CostUSD = float64(input)*price.InputCostPerToken + float64(usage.OutputTokens)*price.OutputCostPerToken + float64(usage.CachedTokens)*cacheRate + float64(usage.CacheCreationTokens)*creationRate
	usage.CostUSD *= account.BillingRateMultiplier()
	usage.PricedRequests = usage.ReportedRequests
	return usage
}

// Every reported model status is based on this round's real probe.
func (s *AccountHealthMonitorService) inspectModels(ctx context.Context, account Account, models []string, c AccountHealthMonitorConfig, slots chan struct{}) []AccountModelHealthResult {
	aliases := map[string][]string{}
	representatives := []string{}
	for _, model := range uniqueHealthModels(models) {
		key := accountHealthProbeUpstreamModel(&account, model)
		if len(aliases[key]) == 0 {
			representatives = append(representatives, model)
		}
		aliases[key] = append(aliases[key], model)
	}
	pricedProbe := func(ctx context.Context, id int64, model string) (*ScheduledTestResult, error) {
		return s.probeWithBudget(ctx, account, model)
	}
	actual := inspectAccountHealthModels(ctx, account.ID, representatives, time.Duration(c.TimeoutSeconds)*time.Second, slots, pricedProbe)
	results := []AccountModelHealthResult{}
	for _, result := range actual {
		key := accountHealthProbeUpstreamModel(&account, result.ModelID)
		for i, alias := range aliases[key] {
			copyResult := result
			copyResult.ModelID = alias
			if i > 0 {
				copyResult.Usage = HealthProbeUsage{}
			}
			results = append(results, copyResult)
		}
	}
	sort.Slice(results, func(i, j int) bool { return results[i].ModelID < results[j].ModelID })
	return results
}

func (s *AccountHealthMonitorService) SendTestEmail(ctx context.Context, recipient, subject, body string) error {
	config, _, err := s.read(ctx)
	if err != nil {
		return err
	}
	recipient = strings.TrimSpace(recipient)
	if recipient == "" {
		recipient = config.Recipient
	}
	address, err := mail.ParseAddress(recipient)
	if err != nil || address.Address != recipient || strings.ContainsAny(recipient, "\r\n") {
		return infraerrors.BadRequest("INVALID_TEST_EMAIL", "enter one valid recipient")
	}
	subject = strings.TrimSpace(subject)
	if subject == "" || len(subject) > 200 || strings.ContainsAny(subject, "\r\n") || len(body) == 0 || len(body) > 20000 {
		return infraerrors.BadRequest("INVALID_TEST_EMAIL", "subject must be 1–200 characters without newlines; body must be 1–20000 characters")
	}
	if err := s.sendRecordedHealthEmail(ctx, recipient, subject, "<div style=\"white-space:pre-wrap\">"+html.EscapeString(body)+"</div>", "test"); err != nil {
		return infraerrors.BadRequest("TEST_EMAIL_FAILED", s.safeHealthEmailError(ctx, err))
	}
	return nil
}
