package service

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

// passiveTestAccounts 记录调度开关调用，不触网。
type passiveTestAccounts struct {
	AccountRepository
	accounts  map[int64]*Account
	schedules map[int64]bool
	disabled  []int64
	restored  []int64
}

func newPassiveTestAccounts(accs ...*Account) *passiveTestAccounts {
	r := &passiveTestAccounts{accounts: map[int64]*Account{}, schedules: map[int64]bool{}}
	for _, a := range accs {
		a.Schedulable = true
		a.Status = StatusActive
		r.accounts[a.ID] = a
		r.schedules[a.ID] = true
	}
	return r
}

func (r *passiveTestAccounts) GetByID(_ context.Context, id int64) (*Account, error) {
	return r.accounts[id], nil
}

func (r *passiveTestAccounts) ListByGroup(_ context.Context, groupID int64) ([]Account, error) {
	out := []Account{}
	for _, a := range r.accounts {
		for _, gid := range a.GroupIDs {
			if gid == groupID {
				out = append(out, *a)
			}
		}
	}
	return out, nil
}

func (r *passiveTestAccounts) SetHealthProbeSchedulable(_ context.Context, id int64, enabled bool) (bool, error) {
	a, ok := r.accounts[id]
	if !ok || a.Status != StatusActive {
		return false, nil
	}
	if !enabled && !r.schedules[id] {
		return false, nil
	}
	r.schedules[id] = enabled
	if enabled {
		r.restored = append(r.restored, id)
	} else {
		r.disabled = append(r.disabled, id)
	}
	return true, nil
}

// newTestPassive 构造一个不落库（db=nil）的被动监控，便于纯逻辑测试。
func newTestPassive(accounts *passiveTestAccounts, cfg PassiveHealthConfig) *PassiveHealthMonitor {
	m := NewPassiveHealthMonitor(nil, accounts, nil, nil, cfg)
	m.Stop()
	return m
}

func passiveAccount(id int64, groupIDs ...int64) *Account {
	return &Account{ID: id, Name: "acc", Platform: PlatformOpenAI, GroupIDs: groupIDs}
}

// passiveGroup 构造一个包含 n 个正常账号的场景，返回被测账号与其余健康账号。
//
// 真实分组通常有多个可用账号，全局保护的判据正建立在"多数账号是否正常"
// 之上，因此除单账号特例外，测试都从多个账号起步。
func passiveGroup(t *testing.T, repo *passiveTestAccounts, healthy int, cfg PassiveHealthConfig) (*PassiveHealthMonitor, []*Account) {
	t.Helper()
	peers := make([]*Account, 0, healthy)
	base := int64(9000)
	for i := 0; i < healthy; i++ {
		p := passiveAccount(base + int64(i))
		if _, exists := repo.accounts[p.ID]; !exists {
			repo.accounts[p.ID] = p
			repo.schedules[p.ID] = true
		}
		peers = append(peers, p)
	}
	m := newTestPassive(repo, cfg)
	// 先让同行账号跑一轮正常请求，建立窗口内样本。
	for _, p := range peers {
		m.Observe(*p, "gpt-5", 900, true)
	}
	return m, peers
}

// 单次超阈值不停用：必须连续 N 次。
func TestPassiveRequiresConsecutiveBreaches(t *testing.T) {
	cfg := DefaultPassiveHealthConfig()
	cfg.BreachStreak = 3
	cfg.MinFloorMs = 30000
	acc := passiveAccount(1, 10)
	repo := newPassiveTestAccounts(acc)
	m, _ := passiveGroup(t, repo, 3, cfg)

	m.Observe(*acc, "gpt-5", 45000, true)
	m.Observe(*acc, "gpt-5", 45000, true)
	require.Empty(t, repo.disabled, "两次不该停用")

	m.Observe(*acc, "gpt-5", 45000, true)
	require.Equal(t, []int64{1}, repo.disabled, "连续三次应停用")
}

// 中间有一次正常就清零，不能累计。
func TestPassiveHealthyRequestResetsStreak(t *testing.T) {
	cfg := DefaultPassiveHealthConfig()
	cfg.BreachStreak = 3
	cfg.MinFloorMs = 30000
	acc := passiveAccount(2)
	repo := newPassiveTestAccounts(acc)
	m, _ := passiveGroup(t, repo, 3, cfg)

	m.Observe(*acc, "gpt-5", 45000, true)
	m.Observe(*acc, "gpt-5", 45000, true)
	m.Observe(*acc, "gpt-5", 1200, true) // 正常，清零
	m.Observe(*acc, "gpt-5", 45000, true)
	m.Observe(*acc, "gpt-5", 45000, true)

	require.Empty(t, repo.disabled, "被正常请求打断后不应累计到停用")
}

// 非流式请求没有真实首字，必须跳过判定。
func TestPassiveIgnoresNonStreaming(t *testing.T) {
	cfg := DefaultPassiveHealthConfig()
	cfg.BreachStreak = 1
	cfg.MinFloorMs = 30000
	acc := passiveAccount(3)
	repo := newPassiveTestAccounts(acc)
	m, _ := passiveGroup(t, repo, 3, cfg)

	for i := 0; i < 5; i++ {
		m.Observe(*acc, "gpt-5", 60000, false)
	}
	require.Empty(t, repo.disabled, "非流式请求总耗时不是首字，不能据此停用")
}

// 硬上限：超过硬上限单次即可触发，且不受样本数限制。
func TestPassiveHardCeilingTriggersImmediately(t *testing.T) {
	cfg := DefaultPassiveHealthConfig()
	cfg.BreachStreak = 3
	cfg.MinFloorMs = 30000
	cfg.HardCeilingMs = 90000
	acc := passiveAccount(4)
	repo := newPassiveTestAccounts(acc)
	m := newTestPassive(repo, cfg)

	m.Observe(*acc, "claude-opus", 120000, true)
	require.Equal(t, []int64{4}, repo.disabled, "超过硬上限应立刻停用")
}

// 全局保护：多数账号同时超阈值时只告警，不停用任何账号。
func TestPassiveGlobalProtectSkipsDisable(t *testing.T) {
	cfg := DefaultPassiveHealthConfig()
	cfg.BreachStreak = 1
	cfg.MinFloorMs = 30000
	cfg.GlobalProtectRatio = 0.5
	repo := newPassiveTestAccounts()
	m, peers := passiveGroup(t, repo, 3, cfg)

	// 三个账号同时超阈值 -> 3/3 = 100% > 50% -> 全部保护。
	for _, p := range peers {
		m.Observe(*p, "gpt-5", 60000, true)
	}
	require.Empty(t, repo.disabled, "大面积同时异常应判定为上游故障，不停用账号")
}

// 少数账号异常时全局保护不应生效，仍要正常停用。
func TestPassiveGlobalProtectAllowsMinorityFailure(t *testing.T) {
	cfg := DefaultPassiveHealthConfig()
	cfg.BreachStreak = 1
	cfg.MinFloorMs = 30000
	cfg.GlobalProtectRatio = 0.5
	acc := passiveAccount(21)
	repo := newPassiveTestAccounts(acc)
	m, _ := passiveGroup(t, repo, 9, cfg)

	// 9 个健康账号 + 1 个异常 -> 1/10 = 10%，应正常停用。
	m.Observe(*acc, "gpt-5", 60000, true)
	require.Equal(t, []int64{21}, repo.disabled, "少数账号异常应正常停用")
}

// 自动停用后窗口内正常请求应自动复活。
func TestPassiveAutoRestoreWithinWindow(t *testing.T) {
	cfg := DefaultPassiveHealthConfig()
	cfg.BreachStreak = 1
	cfg.MinFloorMs = 30000
	cfg.AutoRestoreMinutes = 30
	acc := passiveAccount(31)
	repo := newPassiveTestAccounts(acc)
	m, _ := passiveGroup(t, repo, 3, cfg)

	m.Observe(*acc, "gpt-5", 60000, true)
	require.Equal(t, []int64{31}, repo.disabled)

	// 同一账号出现正常请求 => 自动恢复。
	m.Observe(*acc, "gpt-5", 1000, true)
	require.Equal(t, []int64{31}, repo.restored, "窗口内正常请求应恢复调度")
}

// 连续超阈值不会重复停用同一个账号。
func TestPassiveDoesNotDisableTwice(t *testing.T) {
	cfg := DefaultPassiveHealthConfig()
	cfg.BreachStreak = 1
	cfg.MinFloorMs = 30000
	acc := passiveAccount(41)
	repo := newPassiveTestAccounts(acc)
	m, _ := passiveGroup(t, repo, 3, cfg)

	m.Observe(*acc, "gpt-5", 60000, true)
	m.Observe(*acc, "gpt-5", 60000, true)
	m.Observe(*acc, "gpt-5", 60000, true)

	require.Len(t, repo.disabled, 1, "同一账号只应停用一次")
}

// 阈值必须随基线抬高，否则思考型模型会被误停。
func TestPassiveThresholdUsesBaseline(t *testing.T) {
	m := newTestPassive(newPassiveTestAccounts(), DefaultPassiveHealthConfig())

	withBaseline := m.thresholdFor(PassiveHealthConfig{MinFloorMs: 30000, BaselineFactor: 3}, 25000)
	require.Equal(t, 75000, withBaseline, "基线 25s x3 应把阈值抬到 75s")

	lowBaseline := m.thresholdFor(PassiveHealthConfig{MinFloorMs: 30000, BaselineFactor: 3}, 3000)
	require.Equal(t, 30000, lowBaseline, "基线很低时使用绝对下限")

	noBaseline := m.thresholdFor(PassiveHealthConfig{MinFloorMs: 30000, BaselineFactor: 3}, 0)
	require.Equal(t, 30000, noBaseline, "无基线时只使用绝对下限")
}

// 配置归一化：非法值必须回落到默认，避免误配置导致全部官号被判异常。
func TestPassiveConfigNormalize(t *testing.T) {
	c := PassiveHealthConfig{}.normalized()
	require.True(t, c.BreachStreak >= 1)
	require.Equal(t, PassiveTTFTMinFloorMs, c.MinFloorMs)
	require.Equal(t, PassiveGlobalProtectRatio, c.GlobalProtectRatio)

	c2 := PassiveHealthConfig{MinFloorMs: 60000, HardCeilingMs: 1000}.normalized()
	require.GreaterOrEqual(t, c2.HardCeilingMs, c2.MinFloorMs)
}

// 判定路径必须不阻塞：异步通道满时也要立即返回。
func TestPassiveObserveNeverBlocks(t *testing.T) {
	cfg := DefaultPassiveHealthConfig()
	acc := passiveAccount(51)
	repo := newPassiveTestAccounts(acc)
	m := NewPassiveHealthMonitor(nil, repo, nil, nil, cfg)
	defer m.Stop()

	for i := 0; i < cap(m.samples); i++ {
		m.samples <- passiveSample{accountID: 51}
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		for i := 0; i < 100; i++ {
			m.Observe(*acc, "gpt-5", 1200, true)
		}
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("Observe 阻塞了请求关键路径")
	}
}
