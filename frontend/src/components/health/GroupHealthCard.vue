<template>
  <article data-testid="health-group-card" class="min-w-0 overflow-hidden rounded-2xl border bg-white shadow-sm transition-shadow hover:shadow-md dark:bg-dark-800" :class="tone === 'unavailable' ? 'border-red-200 dark:border-red-900/50' : 'border-gray-200 dark:border-dark-700'">
    <div class="h-1" :class="tone === 'available' ? 'bg-emerald-500' : tone === 'unavailable' ? 'bg-red-500' : 'bg-gray-300 dark:bg-dark-600'" />
    <div class="space-y-5 p-5">
      <div class="flex items-start justify-between gap-3">
        <h2 class="min-w-0 break-words text-lg font-semibold text-gray-900 dark:text-white">{{ group.name }}</h2>
        <span class="inline-flex shrink-0 items-center gap-1.5 rounded-full px-2.5 py-1 text-xs font-medium" :class="statusClass(tone)">
          <span class="h-1.5 w-1.5 rounded-full bg-current" />{{ statusLabel(tone) }}
        </span>
      </div>
      <div class="flex flex-wrap items-center gap-2 text-xs">
        <span data-testid="health-group-protocol" class="inline-flex items-center gap-1.5 rounded-lg border px-2.5 py-1 font-medium" :class="HEALTH_PROVIDER_CLASSES[provider]">
          <PlatformIcon v-if="group.platform" :platform="group.platform" size="sm" />{{ t(`admin.accounts.healthMonitor.protocols.${provider}`) }}
        </span>
        <span v-if="group.rate_multiplier != null" data-testid="health-group-rate" class="rounded-lg bg-gray-100 px-2.5 py-1 font-semibold tabular-nums text-gray-700 dark:bg-dark-700 dark:text-dark-100">{{ group.rate_multiplier }}x</span>
      </div>
      <slot name="actions" />
      <div>
        <p class="mb-1 text-xs font-medium text-gray-500 dark:text-dark-300">{{ t('admin.accounts.healthMonitor.availableAccounts') }}</p>
        <div data-testid="health-account-count" class="flex items-baseline gap-1.5 tabular-nums">
          <span class="text-4xl font-bold tracking-tight" :class="tone === 'unavailable' ? 'text-red-600 dark:text-red-400' : tone === 'available' ? 'text-emerald-600 dark:text-emerald-400' : 'text-gray-400'">{{ group.checked === false ? '—' : group.healthy }}</span>
          <span class="text-xl text-gray-400">/ {{ group.total }}</span>
        </div>
        <div class="mt-3 h-1.5 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700">
          <div class="h-full rounded-full bg-emerald-500 transition-all" :style="{ width: `${percent}%` }" />
        </div>
      </div>
      <div class="border-t border-gray-100 pt-4 dark:border-dark-700">
        <div class="mb-3 flex items-center justify-between gap-2">
          <h3 class="text-xs font-medium text-gray-500 dark:text-dark-300">{{ t('admin.accounts.healthMonitor.modelAvailability') }}</h3>
          <span v-if="models.length" class="text-xs tabular-nums text-gray-400">{{ availableModels }} / {{ models.length }}</span>
        </div>
        <div v-if="models.length" :id="`health-models-${group.id}`" class="flex flex-wrap gap-2">
          <span v-for="model in visibleModels" :key="model.model_id" :data-model="model.model_id" :data-status="model.status" class="inline-flex max-w-full items-center gap-1.5 rounded-lg border px-2.5 py-1.5 text-xs font-medium" :class="modelClass(model.status)" :title="`${statusLabel(model.status)}${model.checked_at ? ' · ' + new Date(model.checked_at).toLocaleString(locale) : ''}${model.source === 'real_request' ? ' · ' + t('admin.accounts.healthMonitor.realRequest') : ''}`">
            <span class="h-1.5 w-1.5 shrink-0 rounded-full bg-current" /><span class="break-all">{{ model.model_id }}</span><span class="sr-only">{{ statusLabel(model.status) }}</span>
          </span>
        </div>
        <p v-else class="text-sm text-gray-400">{{ t('admin.accounts.healthMonitor.modelsPending') }}</p>
        <button v-if="models.length > modelLimit && !modelQuery.trim()" data-testid="health-expand-models" type="button" :aria-expanded="expanded" :aria-controls="`health-models-${group.id}`" class="mt-3 text-xs font-medium text-primary-600 hover:underline dark:text-primary-400" @click="expanded = !expanded">{{ expanded ? t('admin.accounts.healthMonitor.collapseModels') : t('admin.accounts.healthMonitor.expandModels', { count: models.length - modelLimit }) }}</button>
      </div>
      <p data-testid="group-last-check" class="text-xs text-gray-400">{{ t('admin.accounts.healthMonitor.lastGroupCheck') }}: {{ group.checked_at ? new Date(group.checked_at).toLocaleString(locale) : t('admin.accounts.healthMonitor.neverChecked') }}</p>
      <HealthUsageSummary v-if="showUsageDetails" :usage="group.usage" :label="t('admin.accounts.healthMonitor.groupUsage')" />
    </div>
    <details v-if="$slots.default" data-testid="health-account-details" class="border-t border-gray-100 dark:border-dark-700">
      <summary class="cursor-pointer px-5 py-3 text-sm font-medium text-gray-600 hover:bg-gray-50 dark:text-dark-200 dark:hover:bg-dark-700/50">{{ t('admin.accounts.healthMonitor.accountDetails') }}</summary>
      <div class="border-t border-gray-100 p-4 dark:border-dark-700"><slot /></div>
    </details>
  </article>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { GroupHealthSummary, GroupModelHealth } from '@/api/healthMonitor'
import HealthUsageSummary from './HealthUsageSummary.vue'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import { HEALTH_PROVIDER_CLASSES, healthGroupProvider, healthModelID, mergeHealthModels } from '@/utils/healthGroups'

const props = withDefaults(defineProps<{ group: GroupHealthSummary & { unknown?: number }; showUsageDetails?: boolean; modelQuery?: string }>(), { showUsageDetails: true, modelQuery: '' })
const { t, locale } = useI18n()
const provider = computed(() => healthGroupProvider(props.group))
const modelLimit = 12
const expanded = ref(false)
const models = computed(() => mergeHealthModels(props.group.models, props.group.platform).filter(model => model.model_id.includes(healthModelID(props.modelQuery, props.group.platform))))
const visibleModels = computed(() => expanded.value || props.modelQuery.trim() ? models.value : models.value.slice(0, modelLimit))
const tone = computed<GroupModelHealth['status']>(() => props.group.checked === false || (props.group.healthy === 0 && (props.group.unknown || 0) > 0) ? 'unknown' : props.group.healthy > 0 ? 'available' : 'unavailable')
const percent = computed(() => props.group.total > 0 ? Math.min(100, Math.max(0, props.group.healthy / props.group.total * 100)) : 0)
const availableModels = computed(() => models.value.filter(model => model.status === 'available').length)
function statusLabel(status: GroupModelHealth['status']) { return t(`admin.accounts.healthMonitor.modelStates.${status}`) }
function statusClass(status: GroupModelHealth['status']) {
  return status === 'available' ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300' : status === 'unavailable' ? 'bg-red-50 text-red-700 dark:bg-red-900/30 dark:text-red-300' : 'bg-gray-100 text-gray-500 dark:bg-dark-700 dark:text-dark-300'
}
function modelClass(status: GroupModelHealth['status']) {
  return `${statusClass(status)} ${status === 'available' ? 'border-emerald-200 dark:border-emerald-900/50' : status === 'unavailable' ? 'border-red-200 dark:border-red-900/50' : 'border-gray-200 dark:border-dark-600'}`
}
</script>
