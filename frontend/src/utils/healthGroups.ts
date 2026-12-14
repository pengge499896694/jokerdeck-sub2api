import type { GroupHealthSummary, GroupModelHealth } from '@/api/healthMonitor'
import type { GroupPlatform } from '@/types'
import { getKeyGroupProvider, type KeyGroupProvider } from './keyGroupProviders'

export const HEALTH_PROVIDER_CLASSES: Record<KeyGroupProvider, string> = {
  anthropic: 'border-orange-200 bg-orange-50 text-orange-700 dark:border-orange-800 dark:bg-orange-900/20 dark:text-orange-300',
  openai: 'border-emerald-200 bg-emerald-50 text-emerald-700 dark:border-emerald-800 dark:bg-emerald-900/20 dark:text-emerald-300',
  domestic: 'border-blue-200 bg-blue-50 text-blue-700 dark:border-blue-800 dark:bg-blue-900/20 dark:text-blue-300',
  other: 'border-purple-200 bg-purple-50 text-purple-700 dark:border-purple-800 dark:bg-purple-900/20 dark:text-purple-300'
}

export function healthGroupProvider(group: GroupHealthSummary): KeyGroupProvider {
  return getKeyGroupProvider(group.platform ?? 'composite')
}

export function healthModelID(model: string, platform?: GroupPlatform): string {
  let id = model.trim().toLowerCase().replace(/^models\//, '')
    .replace(/^(claude-[a-z]+-\d+)\.(\d+)(.*)$/, '$1-$2$3')
  if (platform === 'openai') id = id.replace(/^(gpt-6\.[12])(sol|terra|astra)(?=-|$)/, '$1-$2')
  return id
}

// Also handles older cached responses that still contain spelling aliases.
export function mergeHealthModels(models: GroupModelHealth[] = [], platform?: GroupPlatform): GroupModelHealth[] {
  const merged = new Map<string, GroupModelHealth>()
  const rank = { available: 2, unknown: 1, unavailable: 0 }
  for (const model of models) {
    const id = healthModelID(model.model_id, platform)
    if (!id) continue
    const previous = merged.get(id)
    if (!previous || rank[model.status] > rank[previous.status] || model.status === previous.status && (model.checked_at ?? '') > (previous.checked_at ?? '')) {
      merged.set(id, { ...model, model_id: id })
    }
  }
  return [...merged.values()].sort((a, b) => a.model_id.localeCompare(b.model_id, undefined, { numeric: true }))
}

export function sortHealthGroups<T extends GroupHealthSummary>(groups: T[]): T[] {
  return [...groups].sort((a, b) => (b.rate_multiplier ?? 0) - (a.rate_multiplier ?? 0) || a.id - b.id)
}
