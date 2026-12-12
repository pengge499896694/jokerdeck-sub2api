package service

import (
	infraerrors "github.com/Wei-Shaw/sub2api/internal/pkg/errors"
	"strings"
)

type AccountPoolSyncResult struct {
	AccountID   int64  `json:"account_id"`
	Name        string `json:"name"`
	TotalModels int    `json:"total_models"`
	Added       int    `json:"added"`
	Removed     int    `json:"removed"`
}

// Replacement keeps concrete aliases only while their target remains in the
// live upstream catalog. Merge leaves existing mappings intact and adds IDs.
func BuildUpstreamSyncedMapping(previous map[string]string, models []string, mode string) (map[string]any, AccountPoolSyncResult, error) {
	var result AccountPoolSyncResult
	if mode != "replace" && mode != "merge" {
		return nil, result, infraerrors.BadRequest("INVALID_MODEL_SYNC_MODE", "请选择同步更新或合并新增")
	}
	live := map[string]bool{}
	for _, model := range models {
		model = strings.TrimSpace(model)
		if model != "" && len(model) <= 200 && !strings.ContainsAny(model, "*?") {
			live[model] = true
		}
	}
	if len(live) == 0 || len(live) > 2000 {
		return nil, result, infraerrors.BadRequest("INVALID_UPSTREAM_CATALOG", "上游没有返回有效模型列表，现有模型配置未修改")
	}
	mapping := map[string]any{}
	for model := range live {
		mapping[model] = model
	}
	for alias, target := range previous {
		if mode == "merge" || (live[target] && !strings.ContainsAny(alias, "*?")) {
			mapping[alias] = target
		}
	}
	for model := range mapping {
		if _, ok := previous[model]; !ok {
			result.Added++
		}
	}
	for model := range previous {
		if _, ok := mapping[model]; !ok {
			result.Removed++
		}
	}
	result.TotalModels = len(mapping)
	return mapping, result, nil
}
