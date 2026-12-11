import { apiClient } from '../client'
import type { GroupModelHealth, HealthProbeUsage } from '../healthMonitor'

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
  concurrency: number
  timeout_seconds: number
  recipient: string
  notification_group_ids: number[]
  /** 被动健康监控参数（首字耗时判定）。 */
  passive?: PassiveHealthConfig
}
export interface ModelHealthResult {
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
export interface HealthMonitorGroup {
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
    started_at: string | null
    finished_at: string | null
    error?: string
    groups: HealthMonitorGroup[]
  }
}
export async function getHealthMonitor(signal?: AbortSignal): Promise<HealthMonitorView> {
  const { data } = await apiClient.get<HealthMonitorView>('/admin/accounts/health-monitor', { signal })
  return data
}
export async function configureHealthMonitor(config: HealthMonitorConfig): Promise<HealthMonitorView> {
  const { data } = await apiClient.put<HealthMonitorView>('/admin/accounts/health-monitor', config)
  return data
}
export async function runHealthMonitor(groupId?: number, mode?: 'free'): Promise<void> {
  await apiClient.post('/admin/accounts/health-monitor/run', mode ? { mode } : groupId ? { group_id: groupId } : undefined)
}

export async function sendHealthMonitorTestEmail(request: { recipient: string; subject: string; body: string }): Promise<void> {
  await apiClient.post('/admin/accounts/health-monitor/test-email', request)
}
