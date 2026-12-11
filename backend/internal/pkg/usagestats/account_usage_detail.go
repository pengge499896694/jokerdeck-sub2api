package usagestats

import "time"

// AccountUsageDetailFilters 描述账号消费明细的过滤条件。
// UserID 与 Email 至少提供一个；Email 按大小写不敏感精确匹配。
type AccountUsageDetailFilters struct {
	UserID    int64
	Email     string
	APIKeyID  int64
	Model     string
	StartTime time.Time
	EndTime   time.Time
}

// AccountUsageDetailRow 是按「日期 + 账号 + API Key + 模型」聚合后的一行用量。
type AccountUsageDetailRow struct {
	Date                string  `json:"date"`
	UserID              int64   `json:"user_id"`
	Email               string  `json:"email"`
	Username            string  `json:"username"`
	APIKeyID            int64   `json:"api_key_id"`
	APIKeyName          string  `json:"api_key_name"`
	Model               string  `json:"model"`
	Requests            int64   `json:"requests"`
	InputTokens         int64   `json:"input_tokens"`
	OutputTokens        int64   `json:"output_tokens"`
	CacheCreationTokens int64   `json:"cache_creation_tokens"`
	CacheReadTokens     int64   `json:"cache_read_tokens"`
	TotalTokens         int64   `json:"total_tokens"`
	TotalCost           float64 `json:"total_cost"`
	ActualCost          float64 `json:"actual_cost"`
	AccountCost         float64 `json:"account_cost"`
}

// AccountUsageDetailSummary 是同一过滤条件下的汇总值。
type AccountUsageDetailSummary struct {
	TotalRequests            int64   `json:"total_requests"`
	TotalInputTokens         int64   `json:"total_input_tokens"`
	TotalOutputTokens        int64   `json:"total_output_tokens"`
	TotalCacheCreationTokens int64   `json:"total_cache_creation_tokens"`
	TotalCacheReadTokens     int64   `json:"total_cache_read_tokens"`
	TotalTokens              int64   `json:"total_tokens"`
	TotalCost                float64 `json:"total_cost"`
	TotalActualCost          float64 `json:"total_actual_cost"`
	TotalAccountCost         float64 `json:"total_account_cost"`
	UserCount                int     `json:"user_count"`
	APIKeyCount              int     `json:"api_key_count"`
	ModelCount               int     `json:"model_count"`
}

// AccountUsageDetailResponse 是账号消费明细接口的响应体。
type AccountUsageDetailResponse struct {
	Models  []string                  `json:"models"`
	APIKeys []AccountUsageDetailKey   `json:"api_keys"`
	Summary AccountUsageDetailSummary `json:"summary"`
	Rows    []AccountUsageDetailRow   `json:"rows"`
}

type AccountUsageDetailKey struct {
	Value int64  `json:"value"`
	Label string `json:"label"`
}
