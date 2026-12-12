package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"html"
	"math"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/logger"
)

// 被动健康监控的默认参数。
//
// 核心思想：不主动发探测请求，把真实用户请求的首字耗时当作零成本探针。
// 只有当"真实流量"出现持续变慢时才会自动停用账号，所以无人使用时不产生
// 任何成本，也不会因为无人使用而误判。
const (
	// 单次超阈值不算数，连续这么多次才停用。
	PassiveTTFTBreachStreak = 3
	// 绝对下限：首字低于这个值，无论基线多高都不算异常。
	PassiveTTFTMinFloorMs = 30000
	// 相对倍数：阈值 = max(下限, 该账号自身基线 P50 * 这个倍数)。
	PassiveTTFTBaselineFactor = 3.0
	// 基线回看窗口。
	PassiveTTFTBaselineWindow = 7 * 24 * time.Hour
	// 基线最少样本数，样本太少不用相对判定，只用品下限。
	PassiveTTFTBaselineMinSamples = 5
	// 硬上限：一旦超过这个值，单次即可触发（不等连续次数），但仍受全局保护。
	PassiveTTFTHardCeilingMs = 90000
	// 全局保护：同一窗口内超过这个比例的账号都在超阈值，判定为上游故障。
	PassiveGlobalProtectRatio = 0.5
	// 全局保护统计窗口。
	PassiveGlobalProtectWindow = 5 * time.Minute
	// 全局保护要求窗口内至少有这么多个账号出现过流量，否则判据不可信，
	// 先不下停用结论（避免"只有 2 个账号时刚好看 50%"这种伪判据）。
	PassiveGlobalProtectMinPeers = 3
	// 自动停用后的复活窗口：窗口内真实请求正常则自动恢复调度。
	PassiveAutoRestoreWindow = 30 * time.Minute
	// 采样保留时长。
	PassiveSampleRetention = 7 * 24 * time.Hour
)

// PassiveHealthConfig 被动监控的可调参数（超管可在巡检设置里调整）。
type PassiveHealthConfig struct {
	Enabled        bool    `json:"enabled"`
	MinFloorMs     int     `json:"min_floor_ms"`
	HardCeilingMs  int     `json:"hard_ceiling_ms"`
	BreachStreak   int     `json:"breach_streak"`
	BaselineFactor float64 `json:"baseline_factor"`
	// 0 表示使用内置默认值 0.5；设为 1 表示永不触发全局保护（不推荐）。
	GlobalProtectRatio float64 `json:"global_protect_ratio"`
	AutoRestoreMinutes int     `json:"auto_restore_minutes"`
}

// DefaultPassiveHealthConfig 返回默认参数。
func DefaultPassiveHealthConfig() PassiveHealthConfig {
	return PassiveHealthConfig{
		Enabled:            true,
		MinFloorMs:         PassiveTTFTMinFloorMs,
		HardCeilingMs:      PassiveTTFTHardCeilingMs,
		BreachStreak:       PassiveTTFTBreachStreak,
		BaselineFactor:     PassiveTTFTBaselineFactor,
		GlobalProtectRatio: PassiveGlobalProtectRatio,
		AutoRestoreMinutes: int(PassiveAutoRestoreWindow / time.Minute),
	}
}

func (c PassiveHealthConfig) normalized() PassiveHealthConfig {
	d := DefaultPassiveHealthConfig()
	if c.MinFloorMs <= 0 {
		c.MinFloorMs = d.MinFloorMs
	}
	if c.HardCeilingMs <= 0 {
		c.HardCeilingMs = d.HardCeilingMs
	}
	if c.HardCeilingMs < c.MinFloorMs {
		c.HardCeilingMs = c.MinFloorMs
	}
	if c.BreachStreak <= 0 {
		c.BreachStreak = d.BreachStreak
	}
	if c.BreachStreak > 10 {
		c.BreachStreak = 10
	}
	if c.BaselineFactor < 1 {
		c.BaselineFactor = d.BaselineFactor
	}
	if c.GlobalProtectRatio <= 0 || c.GlobalProtectRatio > 1 {
		c.GlobalProtectRatio = d.GlobalProtectRatio
	}
	if c.AutoRestoreMinutes <= 0 {
		c.AutoRestoreMinutes = d.AutoRestoreMinutes
	}
	return c
}

// PassiveHealthEvent 是一次判定动作，供记录与界面展示。
type PassiveHealthEvent struct {
	AccountID    int64     `json:"account_id"`
	AccountName  string    `json:"account_name"`
	Event        string    `json:"event"`
	Reason       string    `json:"reason,omitempty"`
	Model        string    `json:"model,omitempty"`
	TTFTMs       int       `json:"ttft_ms"`
	ThresholdMs  int       `json:"threshold_ms"`
	BreachStreak int       `json:"breach_streak"`
	BreachRatio  float64   `json:"breach_ratio,omitempty"`
	Detail       string    `json:"detail,omitempty"`
	CreatedAt    time.Time `json:"created_at"`
	GroupIDs     []int64   `json:"group_ids,omitempty"`
}

// 判定事件类型。
const (
	PassiveEventAutoDisabled  = "auto_disabled"
	PassiveEventAutoRestored  = "auto_restored"
	PassiveEventProtectedSkip = "protected_skip"
	PassiveEventStreakReset   = "streak_reset"
)

// passiveAccountState 是每账号的内存状态：连续超阈值次数与最近一次正常时间。
// 放在内存里是为了让转发路径上的判定纯内存、不加数据库往返；
// 采样明细异步落库，用于基线与审计。
type passiveAccountState struct {
	breachStreak   int
	lastBreachAt   time.Time
	lastHealthyAt  time.Time
	autoDisabledAt time.Time
	// 触发停用的那次原因，用于复活时写清原因。
	disableReason   string
	disableTTFTMs   int
	disableThreshMs int
}

// PassiveHealthMonitor 依据真实请求的首字耗时判定账号健康。
//
// 它只做三件事：
//  1. 记录采样（异步落库）；
//  2. 基于连续次数 + 相对基线判定是否停用；
//  3. 停用后窗口内出现正常请求则自动复活。
//
// 所有判定都受全局保护约束：大面积同时异常视为上游故障，只告警不停用。
type PassiveHealthMonitor struct {
	db       *sql.DB
	accounts AccountRepository
	groups   GroupRepository
	email    *EmailService
	settings SettingRepository
	config   PassiveHealthConfig

	mu     sync.Mutex
	states map[int64]*passiveAccountState
	// baselines 缓存每账号首字基线 P50，由后台定时刷新；
	// 判定路径只读缓存，绝不阻塞在数据库上。
	baselines map[int64]int
	// thresholds 由 baselines + 当前配置推导，避免每次判定重算。
	thresholds map[int64]int
	// 全局保护统计：窗口内见过流量的账号集合与其中超阈值的账号集合。
	windowStart      time.Time
	seenAccounts     map[int64]struct{}
	breachedAccounts map[int64]struct{}
	// 复活并发闸门，避免同一账号被重复恢复。
	restoring sync.Map
	// 异步落库的写入通道（有界，满了丢弃采样但绝不阻塞转发）。
	samples      chan passiveSample
	stopOnce     sync.Once
	stop         chan struct{}
	baselineOnce sync.Once
}

type passiveSample struct {
	accountID   int64
	model       string
	ttftMs      int
	thresholdMs int
	breach      bool
	streak      int
}

// NewPassiveHealthMonitor 创建被动监控。
func NewPassiveHealthMonitor(db *sql.DB, accounts AccountRepository, groups GroupRepository, email *EmailService, config PassiveHealthConfig) *PassiveHealthMonitor {
	m := &PassiveHealthMonitor{
		db:         db,
		accounts:   accounts,
		groups:     groups,
		email:      email,
		config:     config.normalized(),
		states:     make(map[int64]*passiveAccountState),
		baselines:  make(map[int64]int),
		thresholds: make(map[int64]int),
		samples:    make(chan passiveSample, 4096),
		stop:       make(chan struct{}),
	}
	m.windowStart = time.Now()
	m.seenAccounts = make(map[int64]struct{})
	m.breachedAccounts = make(map[int64]struct{})
	go m.writeLoop()
	return m
}

// SetSettings 注入设置仓储，用于读取告警收件人与通知分组。
func (m *PassiveHealthMonitor) SetSettings(settings SettingRepository) {
	if m == nil {
		return
	}
	m.settings = settings
	m.refreshConfig(context.Background())
}

func (m *PassiveHealthMonitor) refreshConfig(ctx context.Context) {
	if m.settings == nil {
		return
	}
	queryCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	values, err := m.settings.GetMultiple(queryCtx, []string{healthMonitorConfigKey})
	if err != nil {
		return
	}
	config := DefaultAccountHealthMonitorConfig()
	if value := values[healthMonitorConfigKey]; value != "" {
		if json.Unmarshal([]byte(value), &config) != nil {
			return
		}
	}
	m.SetConfig(config.Passive)
}

// StartBaselineRefresher 启动后台基线刷新；judgement 路径只读缓存。
func (m *PassiveHealthMonitor) StartBaselineRefresher(ctx context.Context, interval time.Duration) {
	if m == nil || interval <= 0 {
		return
	}
	m.baselineOnce.Do(func() {
		go func() {
			ticker := time.NewTicker(interval)
			defer ticker.Stop()
			m.refreshBaselines(ctx)
			for {
				select {
				case <-m.stop:
					return
				case <-ctx.Done():
					return
				case <-ticker.C:
					m.refreshBaselines(ctx)
				}
			}
		}()
	})
}

// refreshBaselines 批量刷新所有已知账号的首字基线。
func (m *PassiveHealthMonitor) refreshBaselines(ctx context.Context) {
	m.refreshConfig(ctx)
	if m.db == nil {
		return
	}
	queryCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	rows, err := m.db.QueryContext(queryCtx, `
		SELECT account_id, ttft_ms
		FROM (
			SELECT account_id, ttft_ms,
			       ROW_NUMBER() OVER (PARTITION BY account_id ORDER BY ttft_ms) AS rn,
			       COUNT(*) OVER (PARTITION BY account_id) AS cnt
			FROM account_health_ttft_samples
			WHERE sampled_at > NOW() - $1::interval
		) s
		WHERE rn = (cnt + 1) / 2`,
		fmt.Sprintf("%d seconds", int(PassiveTTFTBaselineWindow.Seconds())))
	if err != nil {
		logger.LegacyPrintf("service.account_health_passive", "refresh baselines failed: %v", err)
		return
	}
	defer rows.Close()
	next := make(map[int64]int)
	for rows.Next() {
		var id int64
		var p50 int
		if err := rows.Scan(&id, &p50); err != nil {
			continue
		}
		next[id] = p50
	}
	if err := rows.Err(); err != nil {
		logger.LegacyPrintf("service.account_health_passive", "refresh baselines rows: %v", err)
		return
	}
	cfg := m.Config()
	thresholds := make(map[int64]int, len(next))
	for id, p50 := range next {
		thresholds[id] = m.thresholdFor(cfg, p50)
	}
	m.mu.Lock()
	m.baselines = next
	m.thresholds = thresholds
	m.mu.Unlock()
}

// SetConfig 热更新参数（供超管保存设置时调用）。
func (m *PassiveHealthMonitor) SetConfig(c PassiveHealthConfig) {
	if m == nil {
		return
	}
	m.mu.Lock()
	m.config = c.normalized()
	for id, p50 := range m.baselines {
		m.thresholds[id] = m.thresholdFor(m.config, p50)
	}
	m.mu.Unlock()
}

// Config 返回当前生效参数。
func (m *PassiveHealthMonitor) Config() PassiveHealthConfig {
	if m == nil {
		return DefaultPassiveHealthConfig()
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.config
}

// Stop 停止异步写入。
func (m *PassiveHealthMonitor) Stop() {
	if m == nil {
		return
	}
	m.stopOnce.Do(func() { close(m.stop) })
}

func (m *PassiveHealthMonitor) writeLoop() {
	for {
		select {
		case <-m.stop:
			return
		case s := <-m.samples:
			// 批量攒一下再写，降低数据库压力。
			batch := []passiveSample{s}
			drain := true
			for drain && len(batch) < 128 {
				select {
				case more := <-m.samples:
					batch = append(batch, more)
				default:
					drain = false
				}
			}
			m.writeSamples(batch)
		}
	}
}

func (m *PassiveHealthMonitor) writeSamples(batch []passiveSample) {
	if m.db == nil || len(batch) == 0 {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	var sb strings.Builder
	sb.WriteString("INSERT INTO account_health_ttft_samples (account_id, model, ttft_ms, threshold_ms, breach, breach_streak) VALUES ")
	args := make([]any, 0, len(batch)*6)
	for i, s := range batch {
		if i > 0 {
			sb.WriteString(",")
		}
		sb.WriteString(fmt.Sprintf("($%d,$%d,$%d,$%d,$%d,$%d)", len(args)+1, len(args)+2, len(args)+3, len(args)+4, len(args)+5, len(args)+6))
		args = append(args, s.accountID, truncatePassiveModel(s.model), s.ttftMs, s.thresholdMs, s.breach, s.streak)
	}
	if _, err := m.db.ExecContext(ctx, sb.String(), args...); err != nil {
		logger.LegacyPrintf("service.account_health_passive", "write samples failed: %v", err)
	}
}

func truncatePassiveModel(model string) string {
	model = strings.TrimSpace(model)
	if len(model) > 100 {
		return model[:100]
	}
	return model
}

// baselineP50 读取账号近 7 天的首字中位数作为基线。
// 返回 0 表示样本不足，调用方退化为只使用绝对下限。
func (m *PassiveHealthMonitor) baselineP50(ctx context.Context, accountID int64) int {
	if m.db == nil {
		return 0
	}
	var p50 sql.NullFloat64
	err := m.db.QueryRowContext(ctx, `
		SELECT PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY ttft_ms)
		FROM account_health_ttft_samples
		WHERE account_id = $1 AND sampled_at > NOW() - $2::interval`, accountID, fmt.Sprintf("%d seconds", int(PassiveTTFTBaselineWindow.Seconds()))).Scan(&p50)
	if err != nil || !p50.Valid {
		return 0
	}
	var count int
	if err := m.db.QueryRowContext(ctx, `
		SELECT COUNT(*) FROM account_health_ttft_samples
		WHERE account_id = $1 AND sampled_at > NOW() - $2::interval`, accountID, fmt.Sprintf("%d seconds", int(PassiveTTFTBaselineWindow.Seconds()))).Scan(&count); err != nil {
		return 0
	}
	if count < PassiveTTFTBaselineMinSamples {
		return 0
	}
	return int(math.Round(p50.Float64))
}

// thresholdFor 计算账号当前的判定阈值。
func (m *PassiveHealthMonitor) thresholdFor(cfg PassiveHealthConfig, baseline int) int {
	floor := float64(cfg.MinFloorMs)
	if baseline > 0 {
		relative := float64(baseline) * cfg.BaselineFactor
		if relative > floor {
			floor = relative
		}
	}
	return int(math.Round(floor))
}

// Observe 是转发成功路径上的入口：记录一次真实首字耗时并判定。
//
// 该函数必须是快速、非阻塞、绝不 panic 的，因为它位于用户请求的关键路径上。
// 任何数据库写入都走异步通道；只有状态判定在内存中完成。
func (m *PassiveHealthMonitor) Observe(account Account, model string, ttftMs int, streaming bool) (record *UserPassiveRecord) {
	if m == nil || ttftMs <= 0 || account.ID <= 0 {
		return
	}
	cfg := m.Config()
	if !cfg.Enabled {
		return
	}
	// 非流式请求拿不到真实首字，跳过判定，避免把总耗时误当首字。
	if !streaming {
		return
	}

	defer func() {
		if rec := recover(); rec != nil {
			logger.LegacyPrintf("service.account_health_passive", "observe panic: account=%d err=%v", account.ID, rec)
		}
	}()

	// 基线读取需要数据库；为了不在关键路径加往返，这里用内存缓存的阈值。
	// 基线在后台刷新，判定只用已缓存值。
	threshold := m.cachedThreshold(account.ID, cfg)

	hardCeiling := ttftMs >= cfg.HardCeilingMs
	breach := hardCeiling || ttftMs >= threshold
	record = &UserPassiveRecord{Kind: "ttft", Event: "正常", TTFTMs: ttftMs, ThresholdMs: threshold, Detail: "首字耗时正常。连续异常次数仅统计当前密钥自己的请求。"}
	if breach {
		record.Event, record.Detail = "首字超阈值", "本次首字耗时超阈值，系统继续观察并按连续异常与全局保护规则处理。连续异常次数仅统计当前密钥自己的请求。"
	}

	m.mu.Lock()
	st := m.states[account.ID]
	if st == nil {
		st = &passiveAccountState{}
		m.states[account.ID] = st
	}
	now := time.Now()
	// 全局保护窗口滚动。
	if now.Sub(m.windowStart) > PassiveGlobalProtectWindow {
		m.windowStart = now
		m.seenAccounts = make(map[int64]struct{})
		m.breachedAccounts = make(map[int64]struct{})
	}
	m.seenAccounts[account.ID] = struct{}{}

	if breach {
		st.breachStreak++
		st.lastBreachAt = now
		m.breachedAccounts[account.ID] = struct{}{}
	} else {
		// 一次正常请求就清零连续计数——我们要的是"持续慢"，不是"偶尔慢"。
		st.breachStreak = 0
		st.lastHealthyAt = now
	}
	streak := st.breachStreak
	autoDisabledAt := st.autoDisabledAt
	disableReason := st.disableReason
	seenCount := len(m.seenAccounts)
	breachedCount := len(m.breachedAccounts)
	m.mu.Unlock()

	// 异步落采样。
	select {
	case m.samples <- passiveSample{accountID: account.ID, model: model, ttftMs: ttftMs, thresholdMs: threshold, breach: breach, streak: streak}:
	default:
		// 通道满时丢弃采样，绝不阻塞转发。
	}

	// 已自动停用的账号：窗口内出现正常请求则复活。
	if autoDisabledAt != (time.Time{}) && !breach {
		m.maybeRestore(account, cfg, ttftMs, disableReason)
		return
	}
	if !breach {
		return
	}

	// 全局保护：大面积账号同时超阈值时判定为上游/网络故障，只告警不停用。
	//
	// 判据需要窗口内有足够多的账号流量样本。样本不足时无法区分"某个账号坏"
	// 与"上游整体坏"，此时先不下停用结论，连续计数保留，等证据变多再判定。
	// 单账号/小分组不会被永久保护：一旦窗口内出现足够多的正常账号，
	// 比例自然下降，累计的连续计数随即生效。
	if seenCount < PassiveGlobalProtectMinPeers {
		if !hardCeiling {
			// 硬上限不受样本数限制：首字超过 90 秒即使全站都慢，
			// 该账号也已不适合继续承接请求。
			return
		}
	} else {
		ratio := float64(breachedCount) / float64(seenCount)
		// 用 ">" 而不是 ">="：恰好一半账号异常时仍倾向判为个别账号故障。
		if ratio > cfg.GlobalProtectRatio {
			record.Event, record.Detail = "全局保护", "检测到首字超阈值；当前触发全局保护，本次未自动停用调度。"
			m.recordEvent(account, PassiveEventProtectedSkip, "global_protect", model, ttftMs, threshold, streak, ratio,
				fmt.Sprintf("%d/%d 个在用账号同时超阈值，判定为上游或网络故障，未停用任何账号", breachedCount, seenCount))
			return
		}
	}

	// 硬上限单次即可停用；其余情况需要满足连续次数。
	if !hardCeiling && streak < cfg.BreachStreak {
		return
	}

	// 达标：停用该账号。
	if m.autoDisable(account, model, ttftMs, threshold, streak) {
		record.Event, record.Detail = "已暂停调度", "首字耗时达到自动处置条件，系统已暂停异常来源的调度。当前请求已经返回，处置用于保护后续请求。"
	}
	return
}

// cachedThreshold 用内存缓存的基线计算阈值；缓存未命中时只使用绝对下限。
func (m *PassiveHealthMonitor) cachedThreshold(accountID int64, cfg PassiveHealthConfig) int {
	m.mu.Lock()
	threshold, ok := m.thresholds[accountID]
	m.mu.Unlock()
	if ok && threshold > 0 {
		return threshold
	}
	return m.thresholdFor(cfg, 0)
}

func (m *PassiveHealthMonitor) autoDisable(account Account, model string, ttftMs, threshold, streak int) (disabled bool) {
	m.mu.Lock()
	st := m.states[account.ID]
	if st == nil {
		st = &passiveAccountState{}
		m.states[account.ID] = st
	}
	// 已经停用就不要再停一次。
	if st.autoDisabledAt != (time.Time{}) {
		m.mu.Unlock()
		return
	}
	st.autoDisabledAt = time.Now()
	st.disableReason = "ttft_slow"
	st.disableTTFTMs = ttftMs
	st.disableThreshMs = threshold
	m.mu.Unlock()
	defer func() {
		if !disabled {
			m.mu.Lock()
			if st := m.states[account.ID]; st != nil {
				st.autoDisabledAt = time.Time{}
			}
			m.mu.Unlock()
		}
	}()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	updater, ok := m.accounts.(interface {
		SetHealthProbeSchedulable(context.Context, int64, bool) (bool, error)
	})
	if !ok {
		logger.LegacyPrintf("service.account_health_passive", "atomic health scheduling unavailable; account=%d not disabled", account.ID)
		return
	}
	applied, err := updater.SetHealthProbeSchedulable(ctx, account.ID, false)
	if err != nil {
		logger.LegacyPrintf("service.account_health_passive", "auto disable account=%d failed: %v", account.ID, err)
		return
	}
	if !applied {
		// 手动停用/已过期/状态不允许，属于预期情况，不视为失败。
		m.mu.Lock()
		if st := m.states[account.ID]; st != nil {
			st.autoDisabledAt = time.Time{}
		}
		m.mu.Unlock()
		return
	}

	detail := fmt.Sprintf("连续 %d 次首字超阈值（本次 %dms，阈值 %dms，模型 %s），已自动停用调度；%d 分钟内真实请求正常将自动恢复",
		streak, ttftMs, threshold, model, m.Config().AutoRestoreMinutes)
	m.recordEvent(account, PassiveEventAutoDisabled, "ttft_slow", model, ttftMs, threshold, streak, 0, detail)
	logger.LegacyPrintf("service.account_health_passive", "auto disabled account=%d streak=%d ttft=%dms threshold=%dms", account.ID, streak, ttftMs, threshold)

	// 停用可能让分组归零，事件驱动地检查一次。
	go m.checkGroupAvailability(ctx, account.ID, account.Name)
	return true
}

// maybeRestore 在自动停用窗口内检测到正常请求时恢复调度。
func (m *PassiveHealthMonitor) maybeRestore(account Account, cfg PassiveHealthConfig, ttftMs int, reason string) {
	m.mu.Lock()
	st := m.states[account.ID]
	if st == nil || st.autoDisabledAt == (time.Time{}) {
		m.mu.Unlock()
		return
	}
	window := time.Duration(cfg.AutoRestoreMinutes) * time.Minute
	if time.Since(st.autoDisabledAt) > window {
		m.mu.Unlock()
		return
	}
	disableFor := st.autoDisabledAt
	disableTTFT := st.disableTTFTMs
	disableThresh := st.disableThreshMs
	m.mu.Unlock()

	if _, loaded := m.restoring.LoadOrStore(account.ID, struct{}{}); loaded {
		return
	}
	defer m.restoring.Delete(account.ID)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	updater, ok := m.accounts.(interface {
		SetHealthProbeSchedulable(context.Context, int64, bool) (bool, error)
	})
	if !ok {
		return
	}
	applied, err := updater.SetHealthProbeSchedulable(ctx, account.ID, true)
	if err != nil || !applied {
		if err != nil {
			logger.LegacyPrintf("service.account_health_passive", "auto restore account=%d failed: %v", account.ID, err)
		}
		return
	}

	m.mu.Lock()
	if st := m.states[account.ID]; st != nil {
		st.autoDisabledAt = time.Time{}
		st.disableReason = ""
		st.breachStreak = 0
	}
	m.mu.Unlock()

	detail := fmt.Sprintf("窗口内出现正常请求（本次 %dms），已恢复调度；停用于 %s，停用前首字 %dms/阈值 %dms",
		ttftMs, disableFor.Format(time.RFC3339), disableTTFT, disableThresh)
	m.recordEvent(account, PassiveEventAutoRestored, reason, "", ttftMs, disableThresh, 0, 0, detail)
	logger.LegacyPrintf("service.account_health_passive", "auto restored account=%d ttft=%dms", account.ID, ttftMs)
}

// recordEvent 写入审计事件。
func (m *PassiveHealthMonitor) recordEvent(account Account, event, reason, model string, ttftMs, threshold, streak int, ratio float64, detail string) {
	if m.db == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, err := m.db.ExecContext(ctx, `
		INSERT INTO account_health_auto_events
			(account_id, account_name, event, reason, model, ttft_ms, threshold_ms, breach_streak, breach_ratio, detail)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
		account.ID, account.Name, event, reason, truncatePassiveModel(model), ttftMs, threshold, streak, ratio, detail); err != nil {
		logger.LegacyPrintf("service.account_health_passive", "record event failed: %v", err)
	}
}

// checkGroupAvailability 在账号被停用后检查其所属分组是否还有可用账号，
// 归零则发送一次邮件（持续故障不重复发送）。
func (m *PassiveHealthMonitor) checkGroupAvailability(ctx context.Context, accountID int64, accountName string) {
	if m.groups == nil || m.accounts == nil {
		return
	}
	groupIDs, err := m.groupIDsForAccount(ctx, accountID)
	if err != nil || len(groupIDs) == 0 {
		return
	}
	for _, groupID := range groupIDs {
		m.checkOneGroup(ctx, groupID, accountName)
	}
}

func (m *PassiveHealthMonitor) groupIDsForAccount(ctx context.Context, accountID int64) ([]int64, error) {
	account, err := m.accounts.GetByID(ctx, accountID)
	if err != nil || account == nil {
		return nil, err
	}
	if len(account.GroupIDs) > 0 {
		return account.GroupIDs, nil
	}
	ids := make([]int64, 0, len(account.AccountGroups))
	for _, binding := range account.AccountGroups {
		if binding.GroupID > 0 {
			ids = append(ids, binding.GroupID)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids, nil
}

func (m *PassiveHealthMonitor) checkOneGroup(ctx context.Context, groupID int64, accountName string) {
	if m.db == nil {
		return
	}
	members, err := m.accounts.ListByGroup(ctx, groupID)
	if err != nil {
		return
	}
	usable := 0
	for i := range members {
		a := &members[i]
		if a.Status == StatusDisabled || !a.Schedulable {
			continue
		}
		if a.ExpiresAt != nil && !a.ExpiresAt.After(time.Now()) {
			continue
		}
		usable++
	}
	groupName := ""
	if m.groups != nil {
		if g, gerr := m.groups.GetByID(ctx, groupID); gerr == nil && g != nil {
			groupName = g.Name
		}
	}

	if usable > 0 {
		// 恢复：清零告警，使下次故障能重新通知。
		if _, err := m.db.ExecContext(ctx, `
			UPDATE account_health_group_alerts
			SET recovered_at = NOW(), last_checked_at = NOW()
			WHERE group_id = $1 AND alerted_at IS NOT NULL AND recovered_at IS NULL`, groupID); err != nil {
			logger.LegacyPrintf("service.account_health_passive", "clear group alert failed: group=%d err=%v", groupID, err)
		}
		return
	}

	// 归零：只有此前没有未恢复的告警才发一次。
	res, err := m.db.ExecContext(ctx, `
		INSERT INTO account_health_group_alerts (group_id, group_name, alerted_at, last_checked_at)
		VALUES ($1, $2, NOW(), NOW())
		ON CONFLICT (group_id) DO UPDATE
		SET alerted_at = NOW(), recovered_at = NULL, last_checked_at = NOW(), group_name = EXCLUDED.group_name
		WHERE account_health_group_alerts.alerted_at IS NULL
		   OR account_health_group_alerts.recovered_at IS NOT NULL`, groupID, groupName)
	if err != nil {
		logger.LegacyPrintf("service.account_health_passive", "record group alert failed: group=%d err=%v", groupID, err)
		return
	}
	if affected, _ := res.RowsAffected(); affected == 0 {
		return // 已经在告警态，不重复发送。
	}

	m.sendGroupOutageEmail(ctx, groupID, groupName, accountName)
}

func (m *PassiveHealthMonitor) sendGroupOutageEmail(ctx context.Context, groupID int64, groupName, accountName string) {
	if m.email == nil {
		return
	}
	cfg, _, err := m.readMonitorConfig(ctx)
	if err != nil {
		return
	}
	if !cfg.notifiesGroup(groupID) {
		return
	}
	recipient := strings.TrimSpace(cfg.Recipient)
	if recipient == "" {
		return
	}
	if groupName == "" {
		groupName = fmt.Sprintf("分组 %d", groupID)
	}
	subject := fmt.Sprintf("[巡检告警] 分组「%s」已无可用账号，请及时补号", groupName)
	body := fmt.Sprintf(`<div style="white-space:pre-wrap">分组「%s」当前已无可用账号（全部停用、不可调度或已过期）。

触发事件：账号「%s」因首字耗时持续超阈值被自动停用。
处理建议：登录后台 -> 账号管理 -> 该分组，补号或恢复账号调度。

本封邮件在该分组持续无可用账号期间只发送一次；分组恢复可用后再次故障会重新通知。</div>`,
		html.EscapeString(groupName), html.EscapeString(accountName))
	if err := m.email.SendEmail(ctx, recipient, subject, body); err != nil {
		logger.LegacyPrintf("service.account_health_passive", "send group outage email failed: group=%d err=%v", groupID, err)
	}
}

func (m *PassiveHealthMonitor) readMonitorConfig(ctx context.Context) (AccountHealthMonitorConfig, AccountHealthMonitorState, error) {
	cfg := DefaultAccountHealthMonitorConfig()
	if m.settings == nil {
		return cfg, AccountHealthMonitorState{}, nil
	}
	values, err := m.settings.GetMultiple(ctx, []string{healthMonitorConfigKey})
	if err != nil {
		return cfg, AccountHealthMonitorState{}, err
	}
	if raw := values[healthMonitorConfigKey]; raw != "" {
		if uerr := json.Unmarshal([]byte(raw), &cfg); uerr != nil {
			return DefaultAccountHealthMonitorConfig(), AccountHealthMonitorState{}, uerr
		}
	}
	return cfg, AccountHealthMonitorState{}, nil
}
