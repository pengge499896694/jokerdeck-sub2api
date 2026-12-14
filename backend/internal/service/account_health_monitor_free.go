package service

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

type healthFreeContextKey struct{}

var liveAccountHealth = struct {
	sync.RWMutex
	accounts map[int64]map[string]AccountModelHealthResult
	count    int
	failures map[int64]struct {
		model string
		at    time.Time
	}
}{accounts: map[int64]map[string]AccountModelHealthResult{}, failures: map[int64]struct {
	model string
	at    time.Time
}{}}

func ObserveFailedAccountRequest(id int64, model string, err error) {
	var failure *UpstreamFailoverError
	if id <= 0 || model == "" || !errors.As(err, &failure) || failure.RequestScopedTransient || failure.StatusCode == 504 || (failure.StatusCode != 401 && failure.StatusCode != 403 && failure.StatusCode != 404 && failure.StatusCode < 500) {
		return
	}
	liveAccountHealth.Lock()
	defer liveAccountHealth.Unlock()
	if len(liveAccountHealth.failures) >= 10000 {
		return
	}
	liveAccountHealth.failures[id] = struct {
		model string
		at    time.Time
	}{model, time.Now().UTC()}
	m := liveAccountHealth.accounts[id]
	if m == nil {
		m = map[string]AccountModelHealthResult{}
	}
	if _, exists := m[model]; !exists {
		if liveAccountHealth.count >= 10000 || len(m) >= 300 {
			return
		}
		liveAccountHealth.count++
	}
	m[model] = AccountModelHealthResult{ModelID: model, Healthy: false, Attempts: 1, CheckedAt: time.Now().UTC(), Source: "real_request", HTTPStatus: failure.StatusCode}
	liveAccountHealth.accounts[id] = m
}

// activePassiveHealth 是被动健康监控的进程级单例。
//
// 它由 ProvideAccountHealthSweepService 在装配时注入，转发路径通过
// ObservePassiveAccountHealth 访问。用单例是为了让 handler 层不必携带
// 一个额外依赖，也保证整个进程只维护一份连续计数状态。
var activePassiveHealth atomic.Pointer[PassiveHealthMonitor]

// SetActivePassiveHealth 注入全局被动监控实例。
func SetActivePassiveHealth(m *PassiveHealthMonitor) {
	activePassiveHealth.Store(m)
}

// ObservePassiveAccountHealth 记录一次真实请求的首字耗时。
//
// 与 ObserveHealthyAccountRequest 的区别：这里需要首字耗时（TTFT）与是否为
// 流式请求，因为只有流式响应才有真实首字，非流式的总耗时不能当首字用。
// 该调用位于用户请求关键路径，内部只做内存判定，绝不阻塞。
func ObservePassiveAccountHealth(account *Account, model string, firstTokenMs *int, streaming bool) *UserPassiveRecord {
	m := activePassiveHealth.Load()
	if m == nil || firstTokenMs == nil || account == nil || healthProbeMediaModel(model) {
		return nil
	}
	return m.Observe(*account, model, *firstTokenMs, streaming)
}

// Called only after successful forwarding, never from the billing path (which
// also bills interrupted/failed responses). No additional provider request.
func ObserveHealthyAccountRequest(id int64, model string, duration time.Duration) {
	if id <= 0 || model == "" {
		return
	}
	liveAccountHealth.Lock()
	defer liveAccountHealth.Unlock()
	m := liveAccountHealth.accounts[id]
	if m == nil {
		m = map[string]AccountModelHealthResult{}
	}
	if _, exists := m[model]; !exists {
		if liveAccountHealth.count >= 10000 || len(m) >= 300 {
			return
		}
		liveAccountHealth.count++
	}
	m[model] = AccountModelHealthResult{ModelID: model, Healthy: true, Attempts: 1, CheckedAt: time.Now().UTC(), LatencyMs: duration.Milliseconds(), Source: "real_request"}
	liveAccountHealth.accounts[id] = m
}

func observedAccountModels(a Account, existing []AccountModelHealthResult) []AccountModelHealthResult {
	models := map[string]AccountModelHealthResult{}
	add := func(m AccountModelHealthResult) {
		key := healthSummaryModelID(a.Platform, m.ModelID)
		old, ok := models[key]
		if !ok || old.Skipped && !m.Skipped || old.Skipped == m.Skipped && (m.CheckedAt.After(old.CheckedAt) || m.CheckedAt.Equal(old.CheckedAt) && m.Healthy) {
			models[key] = m
		}
	}
	data, _ := json.Marshal(a.Extra[accountHealthResultsKey])
	var saved []AccountModelHealthResult
	_ = json.Unmarshal(data, &saved)
	for _, m := range append(saved, existing...) {
		add(m)
	}
	liveAccountHealth.RLock()
	for _, m := range liveAccountHealth.accounts[a.ID] {
		if a.IsModelSupported(m.ModelID) {
			add(m)
		}
	}
	liveAccountHealth.RUnlock()
	result := []AccountModelHealthResult{}
	for _, m := range models {
		result = append(result, m)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ModelID < result[j].ModelID })
	return result
}

func (s *AccountHealthMonitorService) inspectFree(ctx context.Context, a Account, c AccountHealthMonitorConfig, slots chan struct{}) AccountHealthMonitorAccount {
	report := AccountHealthMonitorAccount{ID: a.ID, Name: a.Name, Schedulable: a.Schedulable, State: "unknown", Models: observedAccountModels(a, nil), Partial: true}
	if a.Status == StatusDisabled || (!a.Schedulable && !accountHealthAutoDisabled(&a)) {
		report.State = "manual_disabled"
		report.Partial = false
		return report
	}
	if a.ExpiresAt != nil && !a.ExpiresAt.After(time.Now()) {
		report.State = "expired"
		report.Partial = false
		return report
	}
	probeCtx, cancel := context.WithTimeout(ctx, time.Duration(c.TimeoutSeconds)*time.Second)
	defer cancel()
	select {
	case slots <- struct{}{}:
	case <-probeCtx.Done():
		report.Error = "free check cancelled"
		return report
	}
	if s.freeProbe != nil {
		report.Connection, report.Error = s.freeProbe(probeCtx, &a)
	} else {
		report.Connection = "unsupported"
	}
	<-slots
	now := time.Now().UTC()
	report.ConnectionCheckedAt = &now
	// Existing results retain their own real verification timestamps. Directory
	// or quota checks never create a successful model result.
	fresh := false
	recoveryHealthy := false
	latest := time.Time{}
	for _, m := range report.Models {
		if m.Healthy && m.CheckedAt.After(latest) {
			latest = m.CheckedAt
		}
	}
	liveAccountHealth.RLock()
	failure := liveAccountHealth.failures[a.ID]
	liveAccountHealth.RUnlock()
	suspect := failure.at.After(latest)
	for _, m := range report.Models {
		if m.Healthy && time.Since(m.CheckedAt) < time.Hour {
			fresh = true
			if m.Source == "real_request" {
				recoveryHealthy = true
			}
		}
	}
	if !fresh || report.Error != "" || suspect {
		models := []string{}
		for _, m := range report.Models {
			models = append(models, m.ModelID)
		}
		if len(models) == 0 {
			for m := range accountWithoutHealthIsolation(&a).GetModelMapping() {
				models = append(models, m)
			}
		}
		models = uniqueHealthModels(models)
		for _, model := range models {
			exists := false
			for _, m := range report.Models {
				if m.ModelID == model {
					exists = true
				}
			}
			if !exists {
				report.Models = append(report.Models, AccountModelHealthResult{ModelID: model, Skipped: true, Source: "unverified"})
			}
		}
		// A single cheapest text probe supplies fresh generation evidence; full
		// model testing remains an explicit administrator/user-paid operation.
		price := func(model string) float64 {
			if s.pricing == nil || healthProbeMediaModel(model) {
				return 1e20
			}
			p := s.pricing.GetIdentifiedModelPricing(accountHealthProbeUpstreamModel(&a, model))
			if p == nil || p.TokenPricingAbsent {
				return 1e20
			}
			return p.InputCostPerToken*8192 + p.OutputCostPerToken*512
		}
		sort.SliceStable(models, func(i, j int) bool { return price(models[i]) < price(models[j]) })
		if suspect && price(failure.model) < 1e20 {
			models = append([]string{failure.model}, models...)
		}
		if len(models) > 0 && price(models[0]) < 1e20 {
			results := s.inspectModels(ctx, a, models[:1], c, slots)
			if len(results) > 0 && !results[0].Skipped {
				recoveryHealthy = recoveryHealthy || results[0].Healthy
				freshAccount, err := s.accounts.GetByID(ctx, a.ID)
				if err == nil && freshAccount != nil && freshAccount.Status != StatusDisabled {
					_ = persistAccountHealthModels(ctx, s.accounts, freshAccount, results)
				}
				for _, m := range results {
					report.Usage.add(m.Usage)
					updated := false
					for i := range report.Models {
						if report.Models[i].ModelID == m.ModelID {
							report.Models[i] = m
							updated = true
						}
					}
					if !updated {
						report.Models = append(report.Models, m)
					}
				}
			}
		}
	}
	for _, m := range report.Models {
		if m.Healthy && !m.Skipped {
			report.State = "healthy"
			break
		}
	}
	if recoveryHealthy {
		freshAccount, err := s.accounts.GetByID(ctx, a.ID)
		if err == nil && freshAccount != nil && freshAccount.Status != StatusDisabled {
			verified := []AccountModelHealthResult{}
			for _, m := range report.Models {
				if m.Healthy && m.Source == "real_request" && time.Since(m.CheckedAt) < time.Hour {
					verified = append(verified, m)
				}
			}
			if len(verified) > 0 {
				_ = persistAccountHealthModels(ctx, s.accounts, freshAccount, verified)
			}
			if accountHealthAutoDisabled(freshAccount) {
				if updater, ok := s.accounts.(interface {
					SetHealthProbeSchedulable(context.Context, int64, bool) (bool, error)
				}); ok {
					applied, updateErr := updater.SetHealthProbeSchedulable(ctx, freshAccount.ID, true)
					if updateErr == nil && applied {
						report.Schedulable = true
					}
				}
			}
		}
	}
	if report.State == "unknown" && accountHealthAutoDisabled(&a) {
		report.State = "unhealthy"
		report.Partial = false
	}
	return report
}
