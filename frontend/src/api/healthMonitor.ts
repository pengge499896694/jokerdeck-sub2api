import { apiClient } from './client'
import type { GroupPlatform } from '@/types'

export type UserPassiveKind = 'ttft' | '404' | '503' | '403'
export interface UserPassiveRecord {
  id: string; key_name: string; kind: UserPassiveKind; event: string
  ttft_ms: number; threshold_ms: number; breach_streak: number; detail: string; created_at: string
}
export interface UserPassiveRecords { items: UserPassiveRecord[]; total: number; page: number; page_size: number }
export async function getUserPassiveRecords(kind: UserPassiveKind, page = 1, signal?: AbortSignal): Promise<UserPassiveRecords> {
  const { data } = await apiClient.get<UserPassiveRecords>('/groups/health-monitor/passive-records', { params: { kind, page, page_size: 20 }, signal })
  return data
}

export interface HealthProbeUsage {
  rejected_requests?: number
  input_tokens: number
  output_tokens: number
  cached_tokens: number
  requests: number
  reported_requests: number
}

export interface GroupModelHealth {
	checked_at?: string | null
	source?: string
  model_id: string
  status: 'available' | 'unavailable' | 'unknown'
}

export interface GroupHealthSummary {
	platform?: GroupPlatform
	rate_multiplier?: number
  usage?: HealthProbeUsage
  checked_at?: string | null
  id: number
  name: string
  total: number
  healthy: number
  checked?: boolean
  models?: GroupModelHealth[]
}

export interface GroupHealthOverview {
  last_usage?: HealthProbeUsage
  usage?: HealthProbeUsage
  usage_started_at?: string | null
  checked_at: string | null
  enabled: boolean
  passive_enabled?: boolean
  next_run_at?: string | null
  running: boolean
  started_at: string | null
  groups: GroupHealthSummary[]
}

export async function getGroupHealthOverview(signal?: AbortSignal): Promise<GroupHealthOverview> {
  const { data } = await apiClient.get<GroupHealthOverview>('/groups/health-monitor', { signal })
  return data
}

export interface PaidProbeQuote { group_id: number; models: string[]; accounts: number; tests: number; fee_percent: number; note: string }
export interface PaidProbePayment { id: string; group_id: number; status: 'reserved' | 'completed' | 'failed'; reserved: number; cost: number; fee: number; charged: number; result: GroupHealthSummary & { error?: string } }
export async function quotePaidProbe(groupId: number): Promise<PaidProbeQuote> {
  const { data } = await apiClient.get<PaidProbeQuote>('/groups/health-monitor/paid/quote', { params: { group_id: groupId } }); return data
}
export async function runPaidProbe(request: { id: string; group_id: number; models: string[]; max_charge: number; confirmed: boolean }): Promise<PaidProbePayment> {
  const { data } = await apiClient.post<PaidProbePayment>('/groups/health-monitor/paid', request); return data
}
export async function getPaidProbe(id: string): Promise<PaidProbePayment> {
  const { data } = await apiClient.get<PaidProbePayment>(`/groups/health-monitor/paid/${encodeURIComponent(id)}`); return data
}

export interface PaidProbeHistoryRecord {
  id: string; group_id: number; group_name: string; status: 'reserved' | 'completed' | 'failed'
  tokens: number; reserved: number; charged: number; refunded: number; created_at: string
}
export interface PaidProbeHistory {
  items: PaidProbeHistoryRecord[]; total: number; page: number; page_size: number
  total_charged: number; total_tokens: number
}
export async function getPaidProbeHistory(params: { page: number; page_size: number; group_id?: number; start_time: string; end_time: string }, signal?: AbortSignal): Promise<PaidProbeHistory> {
  const { data } = await apiClient.get<PaidProbeHistory>('/usage/group-probes', { params, signal }); return data
}
