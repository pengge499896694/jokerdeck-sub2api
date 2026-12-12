import { apiClient } from '../client'
export interface PoolCoverage {
  group_id: number; total_accounts: number; available_accounts: number
  total_models: number; available_models: number; uncatalogued_accounts: number
  models: { model: string; total_accounts: number; available_accounts: number; allowed: boolean }[]
}
export async function getPoolCoverage(groupId: number, models: string[], signal?: AbortSignal): Promise<PoolCoverage> {
  const { data } = await apiClient.post<PoolCoverage>('/admin/accounts/pool/group-coverage', { group_id: groupId, models }, { signal })
  return data
}
export interface PoolSyncResult { account_id: number; name: string; total_models: number; added: number; removed: number }
export async function applyUpstreamModels(id: number, mode: 'replace' | 'merge', signal?: AbortSignal): Promise<PoolSyncResult> {
  const { data } = await apiClient.post<PoolSyncResult>(`/admin/accounts/${id}/models/apply-upstream`, { mode }, { signal, timeout: 60000 })
  return data
}
