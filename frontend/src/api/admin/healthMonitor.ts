import { apiClient } from '../client'
import type { GroupHealthSummary, GroupModelHealth, HealthProbeUsage } from '../healthMonitor'

export interface AdminHealthProbeUsage extends HealthProbeUsage {
  cost_usd: number
  priced_requests: number
}
export interface HealthMonitorProgress { total: number; completed: number; models_total?: number; models_completed?: number }

export interface PassiveHealthConfig {
  enabled?: boolean
  min_floor_ms: number
  hard_ceiling_ms: number
  breach_streak: number
  baseline_factor: number
  global_protect_ratio: number
  auto_restore_minutes: number
}

export interface HealthMonitorConfig {
	probe_mode?: 'free_first' | 'full'
	daily_budget_limit?: number
  enabled: boolean
  interval_minutes?: number
  night_interval_minutes?: number
  concurrency: number
  timeout_seconds: number
  recipient: string
  notification_group_ids: number[]
  /** 被动健康监控参数（首字耗时判定）。 */
  passive?: PassiveHealthConfig
}
export interface ModelHealthResult {
	schedulable?: boolean
	skipped?: boolean
	source?: string
  usage?: AdminHealthProbeUsage
  model_id: string
  healthy: boolean
  latency_ms: number
  http_status?: number
  error_message?: string
  attempts: number
  checked_at: string
}
export interface HealthMonitorAccount {
	partial?: boolean
	connection?: string
	connection_checked_at?: string | null
  usage?: AdminHealthProbeUsage
  id: number
  name: string
  state: string
  error?: string
  schedulable: boolean
  models: ModelHealthResult[]
}
export interface HealthMonitorGroup extends GroupHealthSummary {
	checked?: boolean
  usage?: AdminHealthProbeUsage
  checked_at?: string | null
  progress?: HealthMonitorProgress
  id: number
  name: string
  total: number
  healthy: number
  unknown: number
  outage: boolean
  notified_at?: string
  notification_error?: string
  error?: string
  accounts: HealthMonitorAccount[]
  models?: GroupModelHealth[]
}
export interface HealthMonitorView {
	paid_revenue?: number
	paid_fees?: number
  usage?: AdminHealthProbeUsage
  config: HealthMonitorConfig
  smtp_configured: boolean
  state: {
    run_mode?: 'free_first' | 'full' | 'paid'
	 daily_budget?: { date: string; used: number; actual_cost: number; unreported_requests: number }
    usage_started_at?: string | null
    last_usage?: AdminHealthProbeUsage
    progress?: HealthMonitorProgress
    run_group_id?: number
    running: boolean
    next_run_at?: string | null
    started_at: string | null
    finished_at: string | null
    error?: string
    groups: HealthMonitorGroup[]
  }
}

export interface PassiveHealthRecord {
  id: number; account_id: number; account_name: string; group_names: string; model: string
  event: string; ttft_ms: number; threshold_ms: number; breach_streak: number
  breach_ratio: number; detail: string; created_at: string
}
export interface PassiveHealthRecords {
  config: PassiveHealthConfig; recipient: string; notification_group_ids: number[]
  items: PassiveHealthRecord[]; total: number; page: number; page_size: number
}
export interface PassiveHealthRecordParams {
  kind: 'events' | 'samples'; page: number; page_size: number; group_id?: number
  account_id?: number; model?: string; event?: string; start_time?: string; end_time?: string
}
export async function getPassiveHealthRecords(params: PassiveHealthRecordParams, signal?: AbortSignal): Promise<PassiveHealthRecords> {
  const { data } = await apiClient.get<PassiveHealthRecords>('/admin/accounts/passive-health-monitor', { params, signal })
  return data
}
export async function configurePassiveHealthMonitor(request: { config: PassiveHealthConfig; recipient: string; notification_group_ids: number[] }): Promise<HealthMonitorView> {
  const { data } = await apiClient.put<HealthMonitorView>('/admin/accounts/passive-health-monitor', request)
  return data
}
export async function getHealthMonitor(signal?: AbortSignal): Promise<HealthMonitorView> {
  const { data } = await apiClient.get<HealthMonitorView>('/admin/accounts/health-monitor', { signal })
  return data
}
export async function configureHealthMonitor(config: HealthMonitorConfig): Promise<HealthMonitorView> {
  const { enabled, interval_minutes, night_interval_minutes, concurrency, timeout_seconds, probe_mode, daily_budget_limit } = config
  const { data } = await apiClient.put<HealthMonitorView>('/admin/accounts/health-monitor', { enabled, interval_minutes, night_interval_minutes, concurrency, timeout_seconds, probe_mode, daily_budget_limit })
  return data
}
export async function runHealthMonitor(groupId?: number, mode?: 'free'): Promise<void> {
  await apiClient.post('/admin/accounts/health-monitor/run', mode ? { mode } : groupId ? { group_id: groupId, mode: 'full' } : { mode: 'full' })
}

export async function sendHealthMonitorTestEmail(request: { recipient: string; subject: string; body: string }): Promise<void> {
  await apiClient.post('/admin/accounts/health-monitor/test-email', request, { timeout: 60000 })
}

export interface HealthEmailRecord {
  id: string; recipient: string; subject: string; kind: string; status: 'sending' | 'success' | 'failed'
  error?: string; created_at: string; finished_at?: string
}
export async function getHealthEmailRecords(signal?: AbortSignal): Promise<HealthEmailRecord[]> {
  const { data } = await apiClient.get<{ items: HealthEmailRecord[] }>('/admin/accounts/health-monitor/email-records', { signal })
  return data.items
}

export async function deleteHealthEmailRecords(ids: string[], signal?: AbortSignal): Promise<{ deleted: number }> {
  const { data } = await apiClient.post<{ deleted: number }>('/admin/accounts/health-monitor/email-records/batch-delete', { ids }, { signal })
  return data
}
