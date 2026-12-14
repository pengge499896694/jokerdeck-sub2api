package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"html"
	"math"
	"net/mail"
	"sort"
	"strings"
	"sync"
	"time"

	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

const healthMonitorConfigKey = "account_health_monitor_config"
const healthMonitorStateKey = "account_health_monitor_state"
const healthMonitorUsageKey = "account_health_monitor_usage"
const healthMonitorLockKey = "account_health_monitor:run"
const healthMonitorMaxDuration = 30 * time.Minute

type AccountHealthMonitorConfig struct {
	DailyBudgetLimit     float64 `json:"daily_budget_limit"`
	ProbeMode            string  `json:"probe_mode"`
	Enabled              bool    `json:"enabled"`
	IntervalMinutes      int     `json:"interval_minutes"`
	NightIntervalMinutes int     `json:"night_interval_minutes"`
	Concurrency          int     `json:"concurrency"`
	TimeoutSeconds       int     `json:"timeout_seconds"`
	Recipient            string  `json:"recipient"`
	NotificationGroupIDs []int64 `json:"notification_group_ids"`
	// Passive 是被动健康监控（真实请求首字耗时判定）的参数。
	Passive PassiveHealthConfig `json:"passive"`
}

func DefaultAccountHealthMonitorConfig() AccountHealthMonitorConfig {
	return AccountHealthMonitorConfig{Enabled: false, IntervalMinutes: 60, NightIntervalMinutes: 180, DailyBudgetLimit: 1, ProbeMode: "free_first", Concurrency: 10, TimeoutSeconds: 30, Recipient: "499896694@qq.com", NotificationGroupIDs: []int64{}, Passive: DefaultPassiveHealthConfig()}
}

func validateHealthMonitorConfig(c AccountHealthMonitorConfig) error {
	if c.DailyBudgetLimit < 0 || c.DailyBudgetLimit > 1000 || math.IsNaN(c.DailyBudgetLimit) || math.IsInf(c.DailyBudgetLimit, 0) || (c.ProbeMode != "" && c.ProbeMode != "free_first" && c.ProbeMode != "full") {
		return infraerrors.BadRequest("INVALID_HEALTH_MONITOR_CONFIG", "daily budget must be 0–1000; probe mode must be free_first or full")
	}
	if c.NightIntervalMinutes < 5 || c.NightIntervalMinutes > 1440 {
		return infraerrors.BadRequest("INVALID_HEALTH_MONITOR_CONFIG", "night interval must be 5–1440 minutes")
	}
	if c.IntervalMinutes < 5 || c.IntervalMinutes > 1440 || c.Concurrency < 1 || c.Concurrency > 20 || c.TimeoutSeconds < 5 || c.TimeoutSeconds > 120 {
		return infraerrors.BadRequest("INVALID_HEALTH_MONITOR_CONFIG", "interval must be 5–1440 minutes, concurrency 1–20, timeout 5–120 seconds")
	}
	address, err := mail.ParseAddress(c.Recipient)
	if err != nil || address.Address != c.Recipient || strings.ContainsAny(c.Recipient, "\r\n") {
		return infraerrors.BadRequest("INVALID_HEALTH_MONITOR_RECIPIENT", "enter one valid notification email address")
	}
	if len(c.NotificationGroupIDs) > 1000 {
		return infraerrors.BadRequest("INVALID_HEALTH_MONITOR_GROUPS", "select at most 1000 notification groups")
	}
	for _, id := range c.NotificationGroupIDs {
		if id <= 0 {
			return infraerrors.BadRequest("INVALID_HEALTH_MONITOR_GROUPS", "notification group IDs must be positive")
		}
	}
	return nil
}

func (c AccountHealthMonitorConfig) notifiesGroup(id int64) bool {
	for _, selected := range c.NotificationGroupIDs {
		if selected == id {
			return true
		}
	}
	return false
}

type AccountHealthMonitorAccount struct {
	Partial             bool                       `json:"partial,omitempty"`
	Connection          string                     `json:"connection,omitempty"`
	ConnectionCheckedAt *time.Time                 `json:"connection_checked_at,omitempty"`
	Usage               HealthProbeUsage           `json:"usage"`
	ID                  int64                      `json:"id"`
	Name                string                     `json:"name"`
	State               string                     `json:"state"`
	Error               string                     `json:"error,omitempty"`
	Schedulable         bool                       `json:"schedulable"`
	Models              []AccountModelHealthResult `json:"models"`
}

type AccountHealthMonitorGroup struct {
	Platform          string                        `json:"platform"`
	RateMultiplier    float64                       `json:"rate_multiplier"`
	Checked           bool                          `json:"checked"`
	CheckedAt         *time.Time                    `json:"checked_at"`
	Usage             HealthProbeUsage              `json:"usage"`
	Progress          HealthMonitorProgress         `json:"progress"`
	ID                int64                         `json:"id"`
	Name              string                        `json:"name"`
	Total             int                           `json:"total"`
	Healthy           int                           `json:"healthy"`
	Unknown           int                           `json:"unknown"`
	Outage            bool                          `json:"outage"`
	NotifiedAt        *time.Time                    `json:"notified_at,omitempty"`
	NotificationError string                        `json:"notification_error,omitempty"`
	Error             string                        `json:"error,omitempty"`
	Accounts          []AccountHealthMonitorAccount `json:"accounts"`
	Models            []AccountHealthMonitorModel   `json:"models"`
}

type AccountHealthMonitorState struct {
	RunMode            string                      `json:"run_mode,omitempty"`
	DailyBudget        HealthMonitorDailyBudget    `json:"daily_budget"`
	Progress           HealthMonitorProgress       `json:"progress"`
	RunGroupID         int64                       `json:"run_group_id,omitempty"`
	ScheduleStartedAt  *time.Time                  `json:"schedule_started_at,omitempty"`
	ScheduleFinishedAt *time.Time                  `json:"schedule_finished_at,omitempty"`
	UsageStartedAt     *time.Time                  `json:"usage_started_at,omitempty"`
	LastUsage          HealthProbeUsage            `json:"last_usage"`
	CumulativeUsage    map[int64]HealthProbeUsage  `json:"cumulative_usage,omitempty"`
	InitializedAt      *time.Time                  `json:"initialized_at,omitempty"`
	Running            bool                        `json:"running"`
	StartedAt          *time.Time                  `json:"started_at"`
	FinishedAt         *time.Time                  `json:"finished_at"`
	NextRunAt          *time.Time                  `json:"next_run_at"`
	Error              string                      `json:"error,omitempty"`
	Groups             []AccountHealthMonitorGroup `json:"groups"`
}

type AccountHealthMonitorView struct {
	PaidRevenue    float64                    `json:"paid_revenue"`
	PaidFees       float64                    `json:"paid_fees"`
	Usage          HealthProbeUsage           `json:"usage"`
	Config         AccountHealthMonitorConfig `json:"config"`
	State          AccountHealthMonitorState  `json:"state"`
	SMTPConfigured bool                       `json:"smtp_configured"`
}

// All replicas coordinate scans through a durable leader lock. State lives in
// settings and model isolation lives in account Extra; neither requires a migration.
type AccountHealthMonitorService struct {
	userPassive         UserPassiveRecordStore
	payments            HealthProbePaymentRepository
	invalidateBalance   func(context.Context, int64) error
	freeProbe           func(context.Context, *Account) (string, string)
	lastPaymentRecovery time.Time
	settings            SettingRepository
	groups              GroupRepository
	accounts            AccountRepository
	testSvc             *AccountTestService
	email               *EmailService
	lock                LeaderLockCache
	db                  *sql.DB
	pricing             *PricingService
	probe               healthSweepProbe
	discover            func(context.Context, *Account) ([]string, error)
	send                func(context.Context, string, string, string) error
	mu                  sync.Mutex
	busy                bool
	cancel              context.CancelFunc
	cancelAutomatic     bool
	lifecycleCtx        context.Context
	stop                context.CancelFunc
	done                chan struct{}
	runs                sync.WaitGroup
}

func NewAccountHealthMonitorService(settings SettingRepository, groups GroupRepository, accounts AccountRepository, testSvc *AccountTestService, email *EmailService, lock LeaderLockCache, db *sql.DB) *AccountHealthMonitorService {
	ctx, stop := context.WithCancel(context.Background())
	s := &AccountHealthMonitorService{settings: settings, groups: groups, accounts: accounts, testSvc: testSvc, email: email, lock: lock, db: db, lifecycleCtx: ctx, stop: stop, done: make(chan struct{})}
	s.probe = testSvc.RunTestBackground
	s.discover = func(ctx context.Context, account *Account) ([]string, error) {
		return discoverAccountHealthModels(ctx, testSvc, account)
	}
	s.send = func(ctx context.Context, to, subject, body string) error {
		if email == nil {
			return fmt.Errorf("SMTP is not configured")
		}
		return email.SendEmail(ctx, to, subject, body)
	}
	return s
}

func (s *AccountHealthMonitorService) read(ctx context.Context) (AccountHealthMonitorConfig, AccountHealthMonitorState, error) {
	config := DefaultAccountHealthMonitorConfig()
	state := AccountHealthMonitorState{Groups: []AccountHealthMonitorGroup{}}
	values, err := s.settings.GetMultiple(ctx, []string{healthMonitorConfigKey, healthMonitorStateKey, healthMonitorUsageKey})
	if err != nil {
		return config, state, err
	}
	if value := values[healthMonitorConfigKey]; value != "" {
		if err := json.Unmarshal([]byte(value), &config); err != nil {
			return config, state, fmt.Errorf("invalid saved monitor config: %w", err)
		}
		if err := validateHealthMonitorConfig(config); err != nil {
			return config, state, err
		}
	}
	if value := values[healthMonitorStateKey]; value != "" {
		if err := json.Unmarshal([]byte(value), &state); err != nil {
			return config, state, fmt.Errorf("invalid saved monitor state: %w", err)
		}
	}
	if value := values[healthMonitorUsageKey]; value != "" {
		var ledger healthMonitorUsageLedger
		if err := json.Unmarshal([]byte(value), &ledger); err != nil {
			return config, state, fmt.Errorf("invalid saved monitor usage: %w", err)
		}
		state.CumulativeUsage = ledger.Accounts
		state.DailyBudget = ledger.DailyBudget
		state.UsageStartedAt = ledger.StartedAt
	}
	for i := range state.Groups {
		if state.Groups[i].CheckedAt == nil {
			state.Groups[i].CheckedAt = state.FinishedAt
		}
	}
	if config.NotificationGroupIDs == nil {
		config.NotificationGroupIDs = []int64{}
	}
	// 旧数据没有 passive 字段：用默认值补齐，并归一化任何越界配置。
	config.Passive = config.Passive.normalized()
	return config, state, nil
}

func (s *AccountHealthMonitorService) saveState(ctx context.Context, state AccountHealthMonitorState) error {
	// Keep billing history independent of replaceable scan snapshots and older
	// replicas, which do not understand the newly added state fields.
	if state.CumulativeUsage != nil {
		ledger, err := json.Marshal(healthMonitorUsageLedger{StartedAt: state.UsageStartedAt, Accounts: state.CumulativeUsage, DailyBudget: state.DailyBudget})
		if err != nil {
			return err
		}
		if err := s.settings.Set(ctx, healthMonitorUsageKey, string(ledger)); err != nil {
			return err
		}
	}
	data, err := json.Marshal(state)
	if err != nil {
		return err
	}
	return s.settings.Set(ctx, healthMonitorStateKey, string(data))
}

func (s *AccountHealthMonitorService) Get(ctx context.Context) (*AccountHealthMonitorView, error) {
	config, state, err := s.read(ctx)
	if err != nil {
		return nil, err
	}
	state.NextRunAt = healthMonitorNextRun(config, state)
	if s.groups != nil && s.accounts != nil {
		groups, err := s.groups.ListActive(ctx)
		if err != nil {
			return nil, err
		}
		state.Groups, err = s.projectGroups(ctx, groups, state.Groups)
		if err != nil {
			return nil, err
		}
	}
	var usage HealthProbeUsage
	for _, value := range state.CumulativeUsage {
		usage.add(value)
	}
	configured := false
	if s.email != nil {
		_, err := s.email.GetSMTPConfig(ctx)
		configured = err == nil
	}
	state.DailyBudget = currentHealthMonitorBudget(config, state, time.Now())
	view := &AccountHealthMonitorView{Config: config, State: state, SMTPConfigured: configured, Usage: usage}
	if s.payments != nil {
		view.PaidRevenue, view.PaidFees, err = s.payments.Revenue(ctx)
		if err != nil {
			return nil, err
		}
	}
	return view, nil
}

func (s *AccountHealthMonitorService) Configure(ctx context.Context, config AccountHealthMonitorConfig) (*AccountHealthMonitorView, error) {
	normalizeHealthMonitorIntervals(&config)
	config.Recipient = strings.TrimSpace(config.Recipient)
	if err := validateHealthMonitorConfig(config); err != nil {
		return nil, err
	}
	selected := make([]int64, 0, len(config.NotificationGroupIDs))
	seen := make(map[int64]bool)
	for _, id := range config.NotificationGroupIDs {
		if !seen[id] {
			selected = append(selected, id)
			seen[id] = true
		}
	}
	sort.Slice(selected, func(i, j int) bool { return selected[i] < selected[j] })
	config.NotificationGroupIDs = selected
	// 归一化后再落库，避免把越界阈值存进设置。
	config.Passive = config.Passive.normalized()
	data, _ := json.Marshal(config)
	if err := s.settings.Set(ctx, healthMonitorConfigKey, string(data)); err != nil {
		return nil, err
	}
	// 阈值改动必须立即作用于正在运行的被动监控（它读的是内存配置）。
	if global := activePassiveHealth.Load(); global != nil {
		global.SetConfig(config.Passive)
	}
	if !config.Enabled {
		s.mu.Lock()
		if s.cancel != nil && s.cancelAutomatic {
			s.cancel()
		}
		s.mu.Unlock()
	}
	return s.Get(ctx)
}

func (s *AccountHealthMonitorService) Start() {
	go func() {
		defer close(s.done)
		s.tick()
		ticker := time.NewTicker(10 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-s.lifecycleCtx.Done():
				return
			case <-ticker.C:
				s.tick()
			}
		}
	}()
}

func (s *AccountHealthMonitorService) Stop() {
	s.stop()
	s.mu.Lock()
	if s.cancel != nil {
		s.cancel()
	}
	s.mu.Unlock()
	<-s.done
	s.runs.Wait()
}

func (s *AccountHealthMonitorService) tick() {
	ctx, cancel := context.WithTimeout(s.lifecycleCtx, 5*time.Second)
	defer cancel()
	if s.payments != nil && time.Since(s.lastPaymentRecovery) > time.Minute {
		s.lastPaymentRecovery = time.Now()
		ids, recoverErr := s.payments.Recover(ctx)
		if recoverErr != nil {
			logger.LegacyPrintf("service.account_health_monitor", "payment recovery: %v", recoverErr)
		}
		for _, id := range ids {
			s.invalidateProbeBalance(id)
		}
	}
	config, state, err := s.read(ctx)
	if err != nil || !config.Enabled {
		return
	}
	if state.InitializedAt == nil && state.StartedAt == nil {
		// Coordinate initialization with scans so an empty snapshot cannot
		// overwrite a manual or paid scan started by another request/replica.
		s.mu.Lock()
		defer s.mu.Unlock()
		if s.busy {
			return
		}
		release, acquired := tryAcquireSingletonLeaderLock(ctx, s.lock, s.db, healthMonitorLockKey, fmt.Sprintf("init-%p", s), time.Minute)
		if !acquired {
			return
		}
		defer release()
		config, state, err = s.read(ctx)
		if err != nil || !config.Enabled || state.InitializedAt != nil || state.StartedAt != nil {
			return
		}
		now := time.Now().UTC()
		state.InitializedAt = &now
		state.NextRunAt = healthMonitorNextRun(config, state)
		if err := s.saveState(ctx, state); err != nil {
			logger.LegacyPrintf("service.account_health_monitor", "initialize schedule: %v", err)
		}
		return
	}
	next := healthMonitorNextRun(config, state)
	if next != nil && !next.After(time.Now()) {
		if err := s.startScan(ctx, false, 0, nil); err != nil {
			logger.LegacyPrintf("service.account_health_monitor", "scheduled scan: %v", err)
		}
	}
}

func (s *AccountHealthMonitorService) RunNow(ctx context.Context) error { return s.start(ctx, true) }
func (s *AccountHealthMonitorService) RunFreeNow(ctx context.Context) error {
	return s.startScan(ctx, true, 0, nil, true)
}
func (s *AccountHealthMonitorService) RunConfiguredNow(ctx context.Context) error {
	return s.RunNow(ctx)
}

func (s *AccountHealthMonitorService) RunGroup(ctx context.Context, id int64) error {
	groups, err := s.groups.ListActive(ctx)
	if err != nil {
		return err
	}
	for _, group := range groups {
		if group.ID == id {
			return s.startSelected(ctx, true, id)
		}
	}
	return infraerrors.BadRequest("INVALID_HEALTH_MONITOR_GROUP", "select an active group")
}

func (s *AccountHealthMonitorService) start(ctx context.Context, manual bool) error {
	return s.startSelected(ctx, manual, 0)
}
func (s *AccountHealthMonitorService) startSelected(ctx context.Context, manual bool, groupID int64) error {
	return s.startScan(ctx, manual, groupID, nil)
}
func (s *AccountHealthMonitorService) startScan(ctx context.Context, manual bool, groupID int64, paid *paidHealthProbePlan, freeOverride ...bool) error {
	forceFree := len(freeOverride) > 0 && freeOverride[0]
	if paid != nil {
		copyPlan := *paid
		copyPayment := *paid.payment
		copyPlan.payment = &copyPayment
		paid = &copyPlan
	}
	s.mu.Lock()
	if s.busy || s.lifecycleCtx.Err() != nil {
		s.mu.Unlock()
		return infraerrors.Conflict("HEALTH_MONITOR_RUNNING", "a scan is already running or the server is stopping")
	}
	s.busy = true
	s.runs.Add(1)
	s.mu.Unlock()
	started := false
	defer func() {
		if !started {
			s.mu.Lock()
			s.busy = false
			s.mu.Unlock()
			s.runs.Done()
		}
	}()
	release, acquired := tryAcquireSingletonLeaderLock(ctx, s.lock, s.db, healthMonitorLockKey, fmt.Sprintf("scan-%p-%d", s, time.Now().UnixNano()), 45*time.Minute)
	if !acquired {
		return infraerrors.Conflict("HEALTH_MONITOR_RUNNING", "a scan is already running on another instance")
	}
	config, previous, err := s.read(ctx)
	if err != nil {
		release()
		return err
	}
	if !config.Enabled && paid == nil && !manual {
		release()
		return infraerrors.BadRequest("HEALTH_MONITOR_DISABLED", "enable automatic checks before starting a scan")
	}
	if !manual {
		due := healthMonitorNextRun(config, previous)
		if due == nil || due.After(time.Now()) {
			release()
			return nil
		}
	}
	now := time.Now().UTC()
	next := now.Add(healthMonitorMaxDuration + time.Minute)
	daily := currentHealthMonitorBudget(config, previous, now)
	if paid == nil && !manual && !forceFree && config.ProbeMode != "free_first" && config.DailyBudgetLimit > 0 && daily.Used >= config.DailyBudgetLimit {
		release()
		return infraerrors.BadRequest("HEALTH_MONITOR_BUDGET_EXHAUSTED", "daily probe budget exhausted; free checks remain available in free_first mode")
	}
	if paid != nil {
		reserved, reserveErr := s.payments.Reserve(ctx, paid.payment)
		if reserveErr != nil {
			release()
			return reserveErr
		}
		if !reserved {
			release()
			return infraerrors.Conflict("PAID_PROBE_EXISTS", "probe already exists; refresh its result")
		}
		s.invalidateProbeBalance(paid.payment.UserID)
		defer func() {
			if !started {
				paid.payment.Status = "failed"
				s.settleProbePayment(paid.payment)
			}
		}()
	}
	state := previous
	state.RunMode = "full"
	if forceFree || (!manual && config.ProbeMode == "free_first") {
		state.RunMode = "free_first"
	}
	if paid != nil {
		state.RunMode = "paid"
	}
	state.DailyBudget = daily
	if state.ScheduleStartedAt == nil {
		state.ScheduleStartedAt = previous.StartedAt
		state.ScheduleFinishedAt = previous.FinishedAt
		if state.ScheduleStartedAt == nil {
			state.ScheduleStartedAt = previous.InitializedAt
		}
	}
	if groupID == 0 {
		state.ScheduleStartedAt = &now
	}
	state.RunGroupID = groupID
	state.Progress = HealthMonitorProgress{}
	state.LastUsage = HealthProbeUsage{}
	if state.CumulativeUsage == nil {
		state.CumulativeUsage = map[int64]HealthProbeUsage{}
	}
	if state.UsageStartedAt == nil {
		state.UsageStartedAt = &now
	}
	activeGroups, err := s.groups.ListActive(ctx)
	if err != nil {
		release()
		return err
	}
	state.Groups, err = s.projectGroups(ctx, activeGroups, previous.Groups)
	if err != nil {
		release()
		return err
	}
	for i := range state.Groups {
		if groupID == 0 || state.Groups[i].ID == groupID {
			state.Groups[i].Progress = HealthMonitorProgress{Total: state.Groups[i].Total}
			for j := range state.Groups[i].Accounts {
				state.Groups[i].Accounts[j].Usage = HealthProbeUsage{}
			}
		}
	}
	state.Running = true
	state.StartedAt = &now
	state.NextRunAt = &next
	state.Error = ""
	if err := s.saveState(ctx, state); err != nil {
		release()
		return err
	}
	runCtx, cancel := context.WithTimeout(s.lifecycleCtx, healthMonitorMaxDuration)
	budget := &healthProbeBudget{ignoreLimit: manual && paid == nil && !forceFree, limit: config.DailyBudgetLimit, used: daily.Used, actual: daily.ActualCost, unreported: daily.UnreportedRequests, pricing: s.pricing}
	if paid != nil {
		budget = &healthProbeBudget{limit: paid.payment.Reserved / healthProbeFeeMultiplier, pricing: s.pricing}
		runCtx = context.WithValue(runCtx, healthPaidContextKey{}, paid)
	}
	runCtx = context.WithValue(runCtx, healthBudgetContextKey{}, budget)
	if forceFree {
		runCtx = context.WithValue(runCtx, healthFreeContextKey{}, true)
	}
	s.mu.Lock()
	s.cancel = cancel
	s.cancelAutomatic = !manual && paid == nil
	s.mu.Unlock()
	started = true
	logger.LegacyPrintf("service.account_health_monitor", "scan started at %s (manual=%t)", now.Format(time.RFC3339), manual)
	go func() {
		defer s.runs.Done()
		defer release()
		defer cancel()
		defer func() { s.mu.Lock(); s.cancel = nil; s.busy = false; s.mu.Unlock() }()
		defer func() {
			if value := recover(); value != nil {
				state.Error = fmt.Sprintf("scan panicked: %v", value)
			}
			finished := time.Now().UTC()
			state.Running = false
			state.FinishedAt = &finished
			if groupID == 0 {
				state.ScheduleFinishedAt = &finished
			}
			state.NextRunAt = healthMonitorNextRun(config, state)
			if paid == nil {
				state.DailyBudget = budget.snapshot(daily.Date)
			}
			if paid != nil {
				healthProbeSettlement(paid.payment, state.LastUsage)
				paid.payment.Status = "completed"
				if state.Error != "" {
					paid.payment.Status = "failed"
				}
				for _, g := range state.Groups {
					if g.ID == groupID {
						summary := AccountHealthMonitorSummaryGroup{ID: g.ID, Name: g.Name, Platform: g.Platform, RateMultiplier: g.RateMultiplier, Total: g.Total, Healthy: g.Healthy, Checked: g.CheckedAt != nil && (g.Unknown == 0 || g.Healthy > 0), CheckedAt: g.CheckedAt, Usage: healthProbeTokenSummary(g.Usage), Models: summarizeAccountHealthModels(g, nil, g.CheckedAt != nil)}
						paid.payment.Result, _ = json.Marshal(summary)
					}
				}
				s.settleProbePayment(paid.payment)
			}
			persistCtx, done := context.WithTimeout(context.Background(), 5*time.Second)
			defer done()
			if err := s.saveState(persistCtx, state); err != nil {
				logger.LegacyPrintf("service.account_health_monitor", "save result: %v", err)
			}
			logger.LegacyPrintf("service.account_health_monitor", "scan finished at %s (groups=%d, error=%t)", finished.Format(time.RFC3339), len(state.Groups), state.Error != "")
		}()
		var progressMu sync.Mutex
		lastSave := time.Time{}
		persistProgress := func(force bool) {
			if paid == nil {
				state.DailyBudget = budget.snapshot(daily.Date)
			}
			if time.Since(lastSave) >= time.Second || force {
				persistCtx, done := context.WithTimeout(context.Background(), 5*time.Second)
				if saveErr := s.saveState(persistCtx, state); saveErr != nil {
					logger.LegacyPrintf("service.account_health_monitor", "save progress: %v", saveErr)
				}
				done()
				lastSave = time.Now()
			}
		}
		modelProgress := &healthModelProgressCallbacks{
			Planned: func(n int) {
				progressMu.Lock()
				defer progressMu.Unlock()
				state.Progress.ModelsTotal += n
				persistProgress(false)
			},
			Completed: func(id int64, usage HealthProbeUsage) {
				progressMu.Lock()
				defer progressMu.Unlock()
				state.Progress.ModelsCompleted++
				accumulated := state.CumulativeUsage[id]
				accumulated.add(usage)
				state.CumulativeUsage[id] = accumulated
				state.LastUsage.add(usage)
				persistProgress(false)
			},
		}
		runCtx = context.WithValue(runCtx, healthModelProgressContextKey{}, modelProgress)
		progress := func(total, completed int, account *AccountHealthMonitorAccount) {
			progressMu.Lock()
			defer progressMu.Unlock()
			state.Progress.Total = total
			state.Progress.Completed = completed
			if account != nil {
				for i := range state.Groups {
					g := &state.Groups[i]
					for j := range g.Accounts {
						if g.Accounts[j].ID == account.ID {
							g.Accounts[j] = *account
							if groupID == 0 || g.ID == groupID {
								g.Progress.Completed++
							}
							break
						}
					}
				}
			}
			persistProgress(completed == total)
		}
		state.Groups, err = s.scanSelected(runCtx, config, previous.Groups, groupID, manual, progress)
		if err != nil {
			state.Error = err.Error()
		}
	}()
	return nil
}

func accountHealthAutoDisabled(account *Account) bool {
	value, _ := account.Extra[AccountHealthAutoDisabledKey].(bool)
	return value
}

func (s *AccountHealthMonitorService) inspect(ctx context.Context, account Account, config AccountHealthMonitorConfig, slots chan struct{}) AccountHealthMonitorAccount {
	free, _ := ctx.Value(healthFreeContextKey{}).(bool)
	if free {
		return s.inspectFree(ctx, account, config, slots)
	}
	report := AccountHealthMonitorAccount{ID: account.ID, Name: account.Name, Schedulable: account.Schedulable, Models: []AccountModelHealthResult{}}
	if account.Status == StatusDisabled || (!account.Schedulable && !accountHealthAutoDisabled(&account)) {
		report.State = "manual_disabled"
		return report
	}
	if account.ExpiresAt != nil && !account.ExpiresAt.After(time.Now()) {
		report.State = "expired"
		return report
	}
	discoveryCtx, cancel := context.WithTimeout(ctx, time.Duration(config.TimeoutSeconds)*time.Second)
	select {
	case slots <- struct{}{}:
	case <-discoveryCtx.Done():
		cancel()
		report.State = "unknown"
		report.Error = "discovery cancelled"
		return report
	}
	models, err := func() ([]string, error) {
		defer cancel()
		defer func() { <-slots }()
		if paid, _ := ctx.Value(healthPaidContextKey{}).(*paidHealthProbePlan); paid != nil {
			report.Partial = true
			return paid.models[account.ID], nil
		}
		return s.discover(discoveryCtx, &account)
	}()
	if err != nil || len(models) == 0 || len(models) > 300 {
		report.State = "unknown"
		report.Error = "no complete model catalog available (maximum 300 models)"
		if err != nil {
			report.Error = truncateHealthSweepMessage(err.Error())
		}
		return report
	}
	report.Models = s.inspectModels(ctx, account, models, config, slots)
	for _, model := range report.Models {
		report.Usage.add(model.Usage)
	}
	if ctx.Err() != nil {
		report.State = "unknown"
		report.Error = ctx.Err().Error()
		return report
	}
	for _, result := range report.Models {
		if result.Attempts == 0 || result.Skipped {
			report.Partial = true
		}
	}
	// Re-read immediately before applying results to respect manual changes made
	// during the scan and preserve the newest isolation state.
	fresh, err := s.accounts.GetByID(ctx, account.ID)
	if err != nil || fresh == nil {
		report.State = "unknown"
		report.Error = "account changed or could not be reloaded"
		return report
	}
	if fresh.Status == StatusDisabled || (!fresh.Schedulable && !accountHealthAutoDisabled(fresh)) {
		report.State = "manual_disabled"
		report.Schedulable = false
		return report
	}
	if err := persistAccountHealthModels(ctx, s.accounts, fresh, report.Models); err != nil {
		report.State = "unknown"
		report.Error = err.Error()
		return report
	}
	healthy := false
	for _, result := range report.Models {
		healthy = healthy || result.Healthy
	}
	if healthy {
		report.State = "healthy"
	} else if !report.Partial {
		report.State = "unhealthy"
	} else {
		report.State = "unknown"
		report.Error = "部分模型未验证（费用预算或定价限制）；未因此停用账号"
	}
	if (!healthy && !report.Partial) || (healthy && (fresh.Status == StatusError || accountHealthAutoDisabled(fresh))) {
		updater, ok := s.accounts.(interface {
			SetHealthProbeSchedulable(context.Context, int64, bool) (bool, error)
		})
		if !ok {
			report.State = "unknown"
			report.Error = "atomic health scheduling is unavailable"
			return report
		}
		applied, updateErr := updater.SetHealthProbeSchedulable(ctx, fresh.ID, healthy)
		if updateErr != nil {
			report.State = "unknown"
			report.Error = truncateHealthSweepMessage(updateErr.Error())
		} else if !applied {
			report.State = "manual_disabled"
			report.Schedulable = false
		} else {
			report.Schedulable = healthy
		}
	}
	return report
}

func (s *AccountHealthMonitorService) scan(ctx context.Context, config AccountHealthMonitorConfig, previous []AccountHealthMonitorGroup) ([]AccountHealthMonitorGroup, error) {
	return s.scanSelected(ctx, config, previous, 0, true, nil)
}
func (s *AccountHealthMonitorService) scanSelected(ctx context.Context, config AccountHealthMonitorConfig, previous []AccountHealthMonitorGroup, groupID int64, manual bool, progress func(int, int, *AccountHealthMonitorAccount)) ([]AccountHealthMonitorGroup, error) {
	if !manual && config.ProbeMode == "free_first" {
		ctx = context.WithValue(ctx, healthFreeContextKey{}, true)
	}
	groups, err := s.groups.ListActive(ctx)
	if err != nil {
		return previous, err
	}
	sort.Slice(groups, func(i, j int) bool { return groups[i].ID < groups[j].ID })
	old := make(map[int64]AccountHealthMonitorGroup)
	for _, group := range previous {
		old[group.ID] = group
	}
	members := make(map[int64][]Account)
	accounts := make(map[int64]Account)
	reports := make([]AccountHealthMonitorGroup, len(groups))
	for i, group := range groups {
		reports[i] = AccountHealthMonitorGroup{ID: group.ID, Name: group.Name, Platform: group.Platform, RateMultiplier: group.RateMultiplier, Accounts: []AccountHealthMonitorAccount{}}
		list, err := s.accounts.ListByGroup(ctx, group.ID)
		if err != nil {
			reports[i].Error = err.Error()
			reports[i].Unknown = 1
			reports[i].NotifiedAt = old[group.ID].NotifiedAt
			continue
		}
		members[group.ID] = list
		reports[i].Total = len(list)
		if groupID != 0 && group.ID != groupID {
			if saved, exists := old[group.ID]; exists {
				reports[i] = saved
			}
			continue
		}
		for _, account := range list {
			if paid, _ := ctx.Value(healthPaidContextKey{}).(*paidHealthProbePlan); paid != nil && len(paid.models[account.ID]) == 0 {
				continue
			}
			accounts[account.ID] = account
		}
	}
	slots := make(chan struct{}, config.Concurrency)
	jobs := make(chan Account)
	outcomes := make(map[int64]AccountHealthMonitorAccount)
	var mu sync.Mutex
	var wg sync.WaitGroup
	completed := 0
	if progress != nil {
		progress(len(accounts), 0, nil)
	}
	for i := 0; i < config.Concurrency; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for account := range jobs {
				report := func() (report AccountHealthMonitorAccount) {
					defer func() {
						if recovered := recover(); recovered != nil {
							report = AccountHealthMonitorAccount{ID: account.ID, Name: account.Name, State: "unknown", Error: fmt.Sprintf("account scan panicked: %v", recovered), Models: []AccountModelHealthResult{}}
						}
					}()
					return s.inspect(ctx, account, config, slots)
				}()
				mu.Lock()
				outcomes[account.ID] = report
				completed++
				if progress != nil {
					progress(len(accounts), completed, &report)
				}
				mu.Unlock()
			}
		}()
	}
	for _, account := range accounts {
		if ctx.Err() != nil {
			break
		}
		select {
		case jobs <- account:
		case <-ctx.Done():
		}
	}
	close(jobs)
	wg.Wait()
	for i, group := range groups {
		report := &reports[i]
		if groupID != 0 && group.ID != groupID {
			for j := range report.Accounts {
				if outcome, exists := outcomes[report.Accounts[j].ID]; exists {
					report.Accounts[j] = outcome
				}
			}
			continue
		}
		now := time.Now().UTC()
		report.CheckedAt = &now
		report.Progress.Total = len(members[group.ID])
		for _, account := range members[group.ID] {
			outcome, ok := outcomes[account.ID]
			if !ok {
				outcome = AccountHealthMonitorAccount{ID: account.ID, Name: account.Name, State: "unknown", Error: "scan incomplete", Models: []AccountModelHealthResult{}}
			}
			report.Accounts = append(report.Accounts, outcome)
			report.Usage.add(outcome.Usage)
			if ok {
				report.Progress.Completed++
			}
			if outcome.State == "unknown" || outcome.Partial {
				report.Unknown++
			}
			if outcome.State == "healthy" && outcome.Schedulable {
				for _, result := range outcome.Models {
					if result.Healthy && group.ModelAllowlist.Allows(result.ModelID) {
						report.Healthy++
						break
					}
				}
			}
		}
		if report.Healthy > 0 {
			continue
		}
		if report.Unknown > 0 || ctx.Err() != nil {
			report.NotifiedAt = old[group.ID].NotifiedAt
			continue
		}
		report.Outage = report.Healthy == 0
		if !report.Outage {
			continue
		}
		report.NotifiedAt = old[group.ID].NotifiedAt
		if report.NotifiedAt != nil {
			continue
		}
		// Recheck selected groups immediately before sending:
		// an administrator may remove a group while its probes are running.
		latest, _, err := s.read(ctx)
		if err != nil || !latest.notifiesGroup(group.ID) {
			continue
		}
		active, activeErr := s.groups.ListActive(ctx)
		stillActive := false
		for _, current := range active {
			if current.ID == group.ID {
				stillActive = true
			}
		}
		if activeErr != nil || !stillActive {
			continue
		}
		body := fmt.Sprintf("<h2>分组无可用健康账号</h2><p>分组：%s（ID %d）</p><p>账号总数：%d；可用健康账号：0。</p><p>已验证每个账号的候选模型，失败模型已隔离；全部失败的账号已停止调度。请登录管理端的自动分组巡检查看结果。</p>", html.EscapeString(group.Name), group.ID, report.Total)
		if err := s.sendRecordedHealthEmail(ctx, latest.Recipient, "Sub2API 分组不可用告警", body, "group_alert"); err != nil {
			report.NotificationError = s.safeHealthEmailError(ctx, err)
			continue
		}
		notified := time.Now().UTC()
		report.NotifiedAt = &notified
	}
	if ctx.Err() != nil {
		return reports, ctx.Err()
	}
	return reports, nil
}
