<template>
  <div class="space-y-2 rounded-xl bg-gray-50 p-4 text-sm dark:bg-dark-900">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <span class="font-medium text-gray-700 dark:text-dark-100">{{ label }}</span>
      <span class="tabular-nums text-gray-900 dark:text-white">{{ usage?.reported_requests ? number(usage.input_tokens + usage.output_tokens) : '—' }} token</span>
    </div>
    <div class="flex flex-wrap gap-x-5 gap-y-1 text-xs text-gray-500 dark:text-dark-300">
      <span>{{ t('admin.accounts.healthMonitor.inputTokens') }} {{ usage?.reported_requests ? number(usage.input_tokens) : '—' }}</span>
      <span>{{ t('admin.accounts.healthMonitor.outputTokens') }} {{ usage?.reported_requests ? number(usage.output_tokens) : '—' }}</span>
      <span>{{ t('admin.accounts.healthMonitor.cachedTokens') }} {{ usage?.reported_requests ? number(usage.cached_tokens) : '—' }}</span>
      <span>{{ t('admin.accounts.healthMonitor.reportedRequests', { reported: usage?.reported_requests || 0, total: usage?.requests || 0 }) }}</span>
    </div>
    <p v-if="!usage?.requests" class="text-xs text-gray-500">{{ t('admin.accounts.healthMonitor.usageNotRecorded') }}</p>
    <p v-else-if="usage.reported_requests + (usage.rejected_requests || 0) < usage.requests" class="text-xs text-amber-700 dark:text-amber-400">{{ t('admin.accounts.healthMonitor.missingUsage', { count: usage.requests - usage.reported_requests - (usage.rejected_requests || 0) }) }}</p>
    <p v-if="usage?.rejected_requests" class="text-xs text-gray-500">{{ t('admin.accounts.healthMonitor.rejectedRequests', { count: usage.rejected_requests }) }}</p>
    <div v-if="showCost" class="border-t border-gray-200 pt-2 text-xs dark:border-dark-700">
      <p class="font-medium text-gray-700 dark:text-dark-100">{{ t('admin.accounts.healthMonitor.cost') }}: {{ pricedRequests ? `$${cost.toFixed(6)} USD` : '—' }}</p>
      <p class="mt-1 text-gray-500">{{ t('admin.accounts.healthMonitor.costHint') }}</p>
      <p v-if="usage && pricedRequests + (usage.rejected_requests || 0) < usage.requests" class="mt-1 text-amber-700 dark:text-amber-400">{{ t('admin.accounts.healthMonitor.unpricedRequests', { count: usage.requests - pricedRequests - (usage.rejected_requests || 0) }) }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useI18n } from 'vue-i18n'
import type { HealthProbeUsage } from '@/api/healthMonitor'
withDefaults(defineProps<{ usage?: HealthProbeUsage; label: string; showCost?: boolean; cost?: number; pricedRequests?: number }>(), { showCost: false, cost: 0, pricedRequests: 0 })
const { t, locale } = useI18n()
function number(value: number) { return value.toLocaleString(locale.value) }
</script>
