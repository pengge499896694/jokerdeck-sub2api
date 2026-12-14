package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/claude"
	"github.com/Wei-Shaw/sub2api/internal/pkg/geminicli"
	"github.com/Wei-Shaw/sub2api/internal/pkg/openai"
	"github.com/Wei-Shaw/sub2api/internal/pkg/xai"
)

const AccountHealthBlockedModelsKey = "health_probe_blocked_models"
const AccountHealthAutoDisabledKey = "health_probe_auto_disabled"
const accountHealthResultsKey = "health_probe_model_results"

type accountHealthProbeContextKey struct{}

type healthModelProgressContextKey struct{}
type healthModelProgressCallbacks struct {
	Planned   func(int)
	Completed func(int64, HealthProbeUsage)
}

// Health probes decide account availability after all models complete. A single
// model failure must not mutate the account-wide authentication/error state.
func isAccountHealthProbe(ctx context.Context) bool {
	value, _ := ctx.Value(accountHealthProbeContextKey{}).(bool)
	return value
}

type AccountModelHealthResult struct {
	// Set on view projection from current account/model scheduling state.
	Schedulable  *bool            `json:"schedulable,omitempty"`
	Skipped      bool             `json:"skipped,omitempty"`
	Source       string           `json:"source,omitempty"`
	Usage        HealthProbeUsage `json:"usage"`
	ModelID      string           `json:"model_id"`
	Healthy      bool             `json:"healthy"`
	LatencyMs    int64            `json:"latency_ms"`
	HTTPStatus   int              `json:"http_status,omitempty"`
	ErrorMessage string           `json:"error_message,omitempty"`
	Attempts     int              `json:"attempts"`
	CheckedAt    time.Time        `json:"checked_at"`
}

func accountHealthModelKey(platform, model string) string {
	if platform == PlatformOpenAI {
		if canonical := canonicalizeOpenAIModelAliasSpelling(model); canonical != "" {
			model = canonical
			for _, alias := range []string{"gpt-6.1sol", "gpt-6.1terra", "gpt-6.2sol", "gpt-6.2astra"} {
				if strings.HasPrefix(model, alias) {
					model = strings.Replace(model, alias, alias[:7]+"-"+alias[7:], 1)
					break
				}
			}
		}
	}
	return strings.ToLower(strings.TrimSpace(normalizeRequestedModelForLookup(platform, strings.TrimPrefix(strings.TrimSpace(model), "models/"))))
}

func accountHealthModelKeyForAccount(account *Account, model string) string {
	if account.IsOpenAI() && account.IsOpenAIPassthroughEnabled() {
		return strings.ToLower(strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(model), "models/")))
	}
	return accountHealthModelKey(account.Platform, model)
}

func accountHealthBlockedModels(account *Account) []string {
	if account == nil {
		return nil
	}
	switch value := account.Extra[AccountHealthBlockedModelsKey].(type) {
	case []string:
		return value
	case []any:
		models := make([]string, 0, len(value))
		for _, item := range value {
			if model, ok := item.(string); ok {
				models = append(models, model)
			}
		}
		return models
	}
	return nil
}

func (a *Account) IsHealthProbeModelBlocked(model string) bool {
	if a == nil {
		return false
	}
	requested := accountHealthModelKeyForAccount(a, model)
	mappedModel := accountHealthProbeUpstreamModel(a, model)
	mapped := accountHealthModelKeyForAccount(a, mappedModel)
	requestedBase, mappedBase := requested, mapped
	if a.IsOpenAI() && !a.IsOpenAIPassthroughEnabled() {
		requestedBase = accountHealthModelKey(a.Platform, NormalizeOpenAICompatRequestedModel(model))
		mappedBase = accountHealthModelKey(a.Platform, NormalizeOpenAICompatRequestedModel(mappedModel))
	}
	for _, blocked := range accountHealthBlockedModels(a) {
		key := accountHealthModelKeyForAccount(a, blocked)
		if key != "" && (key == requested || key == mapped || key == requestedBase || key == mappedBase) {
			return true
		}
	}
	return false
}

func accountHealthProbeUpstreamModel(account *Account, model string) string {
	if account.IsOpenAI() && account.IsOpenAIPassthroughEnabled() {
		return model
	}
	return account.GetMappedModel(model)
}

// Discovery uses the original account configuration so isolated models remain
// eligible for recovery probes. It never rewrites the credential mapping.
func accountWithoutHealthIsolation(account *Account) *Account {
	copyAccount := *account
	copyAccount.Extra = make(map[string]any, len(account.Extra))
	for key, value := range account.Extra {
		copyAccount.Extra[key] = value
	}
	delete(copyAccount.Extra, AccountHealthBlockedModelsKey)
	return &copyAccount
}

func discoverAccountHealthModels(ctx context.Context, testSvc *AccountTestService, account *Account) ([]string, error) {
	account = accountWithoutHealthIsolation(account)
	var models []string
	mapping := stringMappingFromRaw(account.Credentials["model_mapping"])
	if len(mapping) == 0 && account.Platform == PlatformAntigravity {
		mapping = account.GetModelMapping()
	}
	if account.IsOpenAI() && account.IsOpenAIPassthroughEnabled() && !account.IsOpenAIPassthroughModelFilterEnabled() {
		mapping = nil
	}
	for model := range mapping {
		if model != "" && !strings.Contains(model, "*") {
			models = append(models, model)
		}
	}
	if len(models) > 0 {
		sort.Strings(models)
		return models, nil
	}
	if account.IsOpenAI() && testSvc != nil {
		catalog, err := testSvc.FetchOpenAIAccountModels(ctx, account)
		if err == nil && len(catalog) > 0 {
			for _, model := range catalog {
				models = append(models, model.ID)
			}
			return uniqueHealthModels(models), nil
		}
		// API-key discovery failure is not evidence that every locally guessed
		// model is unavailable. Preserve the account and report discovery failure.
		if account.Type == AccountTypeAPIKey {
			if err == nil {
				return nil, fmt.Errorf("model discovery returned an empty catalog")
			}
			return nil, fmt.Errorf("model discovery failed: %w", err)
		}
	}
	switch {
	case account.IsOpenAI():
		for _, model := range openai.DefaultModels {
			models = append(models, model.ID)
		}
	case account.IsGemini():
		catalog := geminicli.DefaultModels
		if account.IsGeminiGoogleOne() {
			catalog = geminicli.GoogleOneModels
		}
		for _, model := range catalog {
			models = append(models, model.ID)
		}
	case account.Platform == PlatformGrok:
		for _, model := range xai.DefaultModels() {
			models = append(models, model.ID)
		}
		models = append(models, "grok")
	case account.IsOllamaCloud():
		models = account.GetOllamaCloudOutboundModels()
	case account.IsTypeSafe():
		models = []string{"jev-latest"}
	default:
		for _, model := range claude.DefaultModels {
			models = append(models, model.ID)
		}
	}
	return uniqueHealthModels(models), nil
}

func uniqueHealthModels(models []string) []string {
	result := make([]string, 0, len(models))
	seen := make(map[string]bool)
	for _, model := range models {
		model = strings.TrimSpace(model)
		key := strings.ToLower(model)
		if model != "" && !strings.Contains(model, "*") && !seen[key] {
			result = append(result, model)
			seen[key] = true
		}
	}
	return result
}

// Each failed model receives one confirming retry. The semaphore is shared
// across accounts, so account and model fan-out cannot multiply concurrency.
func inspectAccountHealthModels(ctx context.Context, accountID int64, models []string, timeout time.Duration, slots chan struct{}, probe healthSweepProbe) []AccountModelHealthResult {
	models = uniqueHealthModels(models)
	progress, _ := ctx.Value(healthModelProgressContextKey{}).(*healthModelProgressCallbacks)
	if progress != nil {
		progress.Planned(len(models))
	}
	results := make([]AccountModelHealthResult, len(models))
	var wg sync.WaitGroup
	for index, model := range models {
		wg.Add(1)
		go func(index int, model string) {
			defer wg.Done()
			item := AccountModelHealthResult{ModelID: model, Source: "probe"}
			defer func() {
				if recovered := recover(); recovered != nil {
					item.ErrorMessage = fmt.Sprintf("probe panicked: %v", recovered)
				}
				if !item.Skipped && item.Attempts > 0 {
					item.CheckedAt = time.Now()
				}
				results[index] = item
				if progress != nil {
					progress.Completed(accountID, item.Usage)
				}
			}()
			select {
			case slots <- struct{}{}:
			case <-ctx.Done():
				item.ErrorMessage = ctx.Err().Error()
				return
			}
			defer func() { <-slots }()
			for attempt := 1; attempt <= 2; attempt++ {
				if ctx.Err() != nil {
					item.ErrorMessage = ctx.Err().Error()
					return
				}
				probeCtx, cancel := context.WithTimeout(context.WithValue(ctx, accountHealthProbeContextKey{}, true), timeout)
				started := time.Now()
				result, err := probe(probeCtx, accountID, model)
				if errors.Is(err, errHealthProbeBudget) {
					cancel()
					item.Skipped = true
					item.ErrorMessage = "预算不足或模型未定价，未发出探测请求"
					return
				}
				item.Attempts = attempt
				item.LatencyMs = time.Since(started).Milliseconds()
				cancel()
				if err != nil {
					item.ErrorMessage = truncateHealthSweepMessage(err.Error())
				} else if result == nil {
					item.ErrorMessage = "probe returned no result"
				} else {
					item.Usage.add(result.Usage)
					item.Healthy = result.Status == "success"
					item.HTTPStatus = result.HTTPStatus
					item.ErrorMessage = truncateHealthSweepMessage(result.ErrorMessage)
					if result.LatencyMs > 0 {
						item.LatencyMs = result.LatencyMs
					}
				}
				if item.Healthy {
					item.ErrorMessage = ""
					return
				}
			}
		}(index, model)
	}
	wg.Wait()
	return results
}

func persistAccountHealthModels(ctx context.Context, repo AccountRepository, account *Account, results []AccountModelHealthResult) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	blocked := make(map[string]string)
	targets := make(map[string]string)
	healthyTargets := make(map[string]bool)
	for _, model := range accountHealthBlockedModels(account) {
		blocked[accountHealthModelKeyForAccount(account, model)] = model
	}
	for _, result := range results {
		if result.Skipped || result.Attempts == 0 {
			continue
		}
		key := accountHealthModelKeyForAccount(account, result.ModelID)
		target := accountHealthProbeUpstreamModel(account, result.ModelID)
		targetKey := accountHealthModelKeyForAccount(account, target)
		targets[targetKey] = target
		healthyTargets[targetKey] = healthyTargets[targetKey] || result.Healthy
		if result.Healthy {
			delete(blocked, key)
		} else {
			// A synthetic media probe can fail because its protocol or time budget
			// differs from a real generation. Keep that evidence informational.
			if healthProbeMediaModel(result.ModelID) && result.Source != "real_request" {
				delete(targets, targetKey)
				continue
			}
			blocked[key] = result.ModelID
		}
	}
	for key, target := range targets {
		if healthyTargets[key] {
			delete(blocked, key)
		} else {
			blocked[key] = target
		}
	}
	models := make([]string, 0, len(blocked))
	for _, model := range blocked {
		models = append(models, model)
	}
	sort.Strings(models)
	merged := observedAccountModels(*account, results)
	return repo.UpdateExtra(ctx, account.ID, map[string]any{AccountHealthBlockedModelsKey: models, accountHealthResultsKey: merged, "health_probe_checked_at": time.Now().UTC().Format(time.RFC3339)})
}

func healthModelBlockedForAccounts(accounts []Account, model string) bool {
	blocked := false
	for i := range accounts {
		if accounts[i].IsHealthProbeModelBlocked(model) {
			blocked = true
		} else if accounts[i].IsModelSupported(model) {
			return false
		}
	}
	return blocked
}

func filterHealthBlockedModelIDs(accounts []Account, models []string) []string {
	filtered := make([]string, 0, len(models))
	for _, model := range models {
		if !healthModelBlockedForAccounts(accounts, model) {
			filtered = append(filtered, model)
		}
	}
	return filtered
}
