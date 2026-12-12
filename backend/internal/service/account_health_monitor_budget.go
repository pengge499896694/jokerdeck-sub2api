package service

import (
	"context"
	"errors"
	"math"
	"sync"
	"time"
)

var errHealthProbeBudget = errors.New("probe skipped: budget exhausted or model has no supported price")

// 探测请求的真实规模上限，用于预算预留。
//
// prompt 是固定的 "Reply only OK."（约 10-16 token），输出上限 16-256 token。
// 预留取 64 输入 + 64 输出，既覆盖系统提示词与推理开销，又不会把成本
// 高估两个数量级。真实费用仍以 usage 返回为准，超时未返回 usage 时才按
// 预留保守计入。
const (
	healthProbeReserveInputTokens  = 64
	healthProbeReserveOutputTokens = 64
)

type healthBudgetContextKey struct{}

type HealthMonitorDailyBudget struct {
	Date               string  `json:"date"`
	Used               float64 `json:"used"`
	ActualCost         float64 `json:"actual_cost"`
	UnreportedRequests int64   `json:"unreported_requests"`
}

// Reservations include a generous allowance for provider-injected context and
// reasoning. They limit admission; actual supplier invoices can still differ.
type healthProbeBudget struct {
	mu                    sync.Mutex
	limit, used, inflight float64
	actual                float64
	unreported            int64
	ignoreLimit           bool // Explicit administrator manual runs still record cost, without automatic admission limits.
	pricing               *PricingService
}

func (b *healthProbeBudget) reserve(a Account, model string) (float64, error) {
	if b == nil || b.limit <= 0 || b.ignoreLimit {
		return 0, nil
	}
	if b.pricing == nil || healthProbeMediaModel(model) {
		return 0, errHealthProbeBudget
	}
	p := b.pricing.GetIdentifiedModelPricing(accountHealthProbeUpstreamModel(&a, model))
	if p == nil || p.TokenPricingAbsent {
		return 0, errHealthProbeBudget
	}
	// 预留必须对齐真实请求规模：探测请求被 prepareHealthProbeRequest 改写为
	// 极短 prompt（"Reply only OK."）且输出上限 16–256 token。
	// 旧实现按 8192 输入 + 512 输出预留，会把单次成本高估约两个数量级
	// （例如 claude-opus 单项预留可达 $0.16，乘计费倍率后接近 $0.8），
	// 导致预算瞬间被"预留"吃光而实际几乎没花钱。
	amount := math.Max(.000001, (healthProbeReserveInputTokens*p.InputCostPerToken+healthProbeReserveOutputTokens*p.OutputCostPerToken)*a.BillingRateMultiplier())
	if math.IsNaN(amount) || math.IsInf(amount, 0) || amount < 0 {
		return 0, errHealthProbeBudget
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.used+b.inflight+amount > b.limit+1e-10 {
		return 0, errHealthProbeBudget
	}
	b.inflight += amount
	return amount, nil
}

func (b *healthProbeBudget) complete(reserved float64, usage HealthProbeUsage) {
	if b == nil || (b.limit <= 0 && !b.ignoreLimit) {
		return
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.inflight = math.Max(0, b.inflight-reserved)
	b.actual += usage.CostUSD
	uncertain := usage.Requests - usage.PricedRequests - usage.RejectedRequests
	if uncertain > 0 {
		b.used += math.Max(reserved, usage.CostUSD)
		b.unreported += uncertain
	} else {
		b.used += usage.CostUSD
	}
}

func (b *healthProbeBudget) snapshot(date string) HealthMonitorDailyBudget {
	b.mu.Lock()
	defer b.mu.Unlock()
	return HealthMonitorDailyBudget{Date: date, Used: b.used, ActualCost: b.actual, UnreportedRequests: b.unreported}
}

func healthBudgetDate(now time.Time) string { return now.In(healthMonitorBeijing).Format("2006-01-02") }
func healthBudgetTomorrow(now time.Time) time.Time {
	t := now.In(healthMonitorBeijing)
	return time.Date(t.Year(), t.Month(), t.Day()+1, 8, 0, 0, 0, healthMonitorBeijing).UTC()
}

func currentHealthMonitorBudget(c AccountHealthMonitorConfig, state AccountHealthMonitorState, now time.Time) HealthMonitorDailyBudget {
	b := state.DailyBudget
	if b.Date != healthBudgetDate(now) {
		b = HealthMonitorDailyBudget{Date: healthBudgetDate(now)}
	}
	return b
}

func (s *AccountHealthMonitorService) probeWithBudget(ctx context.Context, a Account, model string) (*ScheduledTestResult, error) {
	b, _ := ctx.Value(healthBudgetContextKey{}).(*healthProbeBudget)
	reserved, err := b.reserve(a, model)
	if err != nil {
		return nil, err
	}
	settled := false
	defer func() {
		if !settled {
			b.complete(reserved, HealthProbeUsage{Requests: 1})
		}
	}()
	result, err := s.probe(ctx, a.ID, model)
	var usage HealthProbeUsage
	if result != nil {
		copyResult := *result
		copyResult.Usage = s.priceUsage(a, model, result.Usage)
		result = &copyResult
		usage = copyResult.Usage
	} else {
		// A failed transport may have reached the supplier. Keep its reservation.
		usage.Requests = 1
	}
	b.complete(reserved, usage)
	settled = true
	return result, err
}
