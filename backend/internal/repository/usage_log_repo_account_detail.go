package repository

import (
	"context"
	"fmt"
	"strings"

	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
)

// accountUsageDetailModelExpr 与 admin usage 列表保持一致：优先展示客户端请求的模型，
// 历史行没有 requested_model 时回退到 model。
const accountUsageDetailModelExpr = "COALESCE(NULLIF(TRIM(ul.requested_model), ''), NULLIF(TRIM(ul.model), ''), 'unknown')"

// GetAccountUsageDetail 按「日期 + 用户 + API Key + 模型」聚合单个账号的用量与费用。
// 日期按传入时区切分；Email 过滤大小写不敏感且精确匹配。
func (r *usageLogRepository) GetAccountUsageDetail(ctx context.Context, filters usagestats.AccountUsageDetailFilters, timezoneName string) (*usagestats.AccountUsageDetailResponse, error) {
	query, args, err := buildAccountUsageDetailQuery(filters, timezoneName)
	if err != nil {
		return nil, err
	}

	rows, err := r.sql.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer func() { _ = rows.Close() }()

	resp := &usagestats.AccountUsageDetailResponse{
		Rows: make([]usagestats.AccountUsageDetailRow, 0),
	}
	users := make(map[int64]struct{})
	apiKeys := make(map[int64]struct{})
	models := make(map[string]struct{})

	for rows.Next() {
		var row usagestats.AccountUsageDetailRow
		if err := rows.Scan(
			&row.Date,
			&row.UserID,
			&row.Email,
			&row.Username,
			&row.APIKeyID,
			&row.APIKeyName,
			&row.Model,
			&row.Requests,
			&row.InputTokens,
			&row.OutputTokens,
			&row.CacheCreationTokens,
			&row.CacheReadTokens,
			&row.TotalCost,
			&row.ActualCost,
			&row.AccountCost,
		); err != nil {
			return nil, err
		}
		row.TotalTokens = row.InputTokens + row.OutputTokens + row.CacheCreationTokens + row.CacheReadTokens
		resp.Rows = append(resp.Rows, row)

		resp.Summary.TotalRequests += row.Requests
		resp.Summary.TotalInputTokens += row.InputTokens
		resp.Summary.TotalOutputTokens += row.OutputTokens
		resp.Summary.TotalCacheCreationTokens += row.CacheCreationTokens
		resp.Summary.TotalCacheReadTokens += row.CacheReadTokens
		resp.Summary.TotalCost += row.TotalCost
		resp.Summary.TotalActualCost += row.ActualCost
		resp.Summary.TotalAccountCost += row.AccountCost

		users[row.UserID] = struct{}{}
		if row.APIKeyID > 0 {
			apiKeys[row.APIKeyID] = struct{}{}
		}
		models[row.Model] = struct{}{}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	resp.Summary.TotalTokens = resp.Summary.TotalInputTokens + resp.Summary.TotalOutputTokens +
		resp.Summary.TotalCacheCreationTokens + resp.Summary.TotalCacheReadTokens
	resp.Summary.UserCount = len(users)
	resp.Summary.APIKeyCount = len(apiKeys)
	resp.Summary.ModelCount = len(models)

	return resp, nil
}

// buildAccountUsageDetailQuery 构造聚合查询。独立成函数便于在不依赖数据库的情况下做单元测试。
func buildAccountUsageDetailQuery(filters usagestats.AccountUsageDetailFilters, timezoneName string) (string, []any, error) {
	email := strings.TrimSpace(filters.Email)
	if filters.UserID <= 0 && email == "" {
		return "", nil, fmt.Errorf("account usage detail requires user_id or email")
	}
	if filters.StartTime.IsZero() || filters.EndTime.IsZero() || !filters.StartTime.Before(filters.EndTime) {
		return "", nil, fmt.Errorf("invalid time range")
	}

	conditions := []string{"ul.created_at >= $1", "ul.created_at < $2"}
	args := []any{filters.StartTime, filters.EndTime}

	if filters.UserID > 0 {
		conditions = append(conditions, fmt.Sprintf("ul.user_id = $%d", len(args)+1))
		args = append(args, filters.UserID)
	}
	if email != "" {
		conditions = append(conditions, fmt.Sprintf("LOWER(u.email) = LOWER($%d)", len(args)+1))
		args = append(args, email)
	}
	if filters.APIKeyID > 0 {
		conditions = append(conditions, fmt.Sprintf("ul.api_key_id = $%d", len(args)+1))
		args = append(args, filters.APIKeyID)
	}
	if model := strings.TrimSpace(filters.Model); model != "" {
		conditions = append(conditions, fmt.Sprintf("%s = $%d", accountUsageDetailModelExpr, len(args)+1))
		args = append(args, model)
	}

	tz := strings.TrimSpace(timezoneName)
	if tz == "" {
		tz = resolveUsageStatsTimezone()
	}
	args = append(args, tz)
	tzPlaceholder := fmt.Sprintf("$%d", len(args))

	query := fmt.Sprintf(`
			SELECT
				TO_CHAR(ul.created_at AT TIME ZONE %s, 'YYYY-MM-DD') AS usage_date,
				ul.user_id,
				COALESCE(NULLIF(TRIM(u.email), ''), '') AS email,
				COALESCE(NULLIF(TRIM(u.username), ''), '') AS username,
				ul.api_key_id,
				COALESCE(NULLIF(TRIM(k.name), ''), '') AS api_key_name,
				%s AS model_name,
				COUNT(*) AS requests,
				COALESCE(SUM(ul.input_tokens), 0) AS input_tokens,
				COALESCE(SUM(ul.output_tokens), 0) AS output_tokens,
				COALESCE(SUM(ul.cache_creation_tokens), 0) AS cache_creation_tokens,
				COALESCE(SUM(ul.cache_read_tokens), 0) AS cache_read_tokens,
				COALESCE(SUM(ul.total_cost), 0) AS total_cost,
				COALESCE(SUM(ul.actual_cost), 0) AS actual_cost,
				COALESCE(SUM(COALESCE(ul.account_stats_cost, ul.total_cost) * COALESCE(ul.account_rate_multiplier, 1)), 0) AS account_cost
			FROM usage_logs ul
			LEFT JOIN users u ON u.id = ul.user_id
			LEFT JOIN api_keys k ON k.id = ul.api_key_id
			%s
			GROUP BY 1, 2, 3, 4, 5, 6, 7
			ORDER BY usage_date DESC, account_cost DESC, requests DESC
		`, tzPlaceholder, accountUsageDetailModelExpr, buildWhere(conditions))

	return query, args, nil
}
