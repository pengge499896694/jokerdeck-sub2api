/**
 * 账号消费明细 API（管理端）
 * 按「日期 + 账号 + API Key + 模型」聚合 Token 用量与费用。
 */

import { apiClient } from '../client'

export interface AccountUsageDetailRow {
  date: string
  user_id: number
  email: string
  username: string
  api_key_id: number
  api_key_name: string
  model: string
  requests: number
  input_tokens: number
  output_tokens: number
  cache_creation_tokens: number
  cache_read_tokens: number
  total_tokens: number
  total_cost: number
  actual_cost: number
  account_cost: number
}

export interface AccountUsageDetailSummary {
  total_requests: number
  total_input_tokens: number
  total_output_tokens: number
  total_cache_creation_tokens: number
  total_cache_read_tokens: number
  total_tokens: number
  total_cost: number
  total_actual_cost: number
  total_account_cost: number
  user_count: number
  api_key_count: number
  model_count: number
}

export interface AccountUsageDetailResponse {
  models: string[]
  api_keys: Array<{ value: number; label: string }>
  summary: AccountUsageDetailSummary
  rows: AccountUsageDetailRow[]
}

export interface AccountUsageDetailParams {
  user_id?: number
  email?: string
  api_key_id?: number
  model?: string
  start_date?: string
  end_date?: string
  timezone?: string
}

export async function getAccountUsageDetail(
  params: AccountUsageDetailParams,
  personal = false
): Promise<AccountUsageDetailResponse> {
  const { data } = await apiClient.get<AccountUsageDetailResponse>(personal ? '/usage/account-detail' : '/admin/usage/account-detail', {
    params
  })
  return data
}
