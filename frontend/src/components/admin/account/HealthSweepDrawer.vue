<template>
  <BaseDialog :show="show" :title="t('admin.accounts.healthSweep.title')" width="extra-wide" @close="handleClose">
    <!-- 1. 发起配置 -->
    <div v-if="!detail" class="space-y-4">
      <p class="text-sm text-gray-600 dark:text-dark-300">
        {{ t('admin.accounts.healthSweep.intro') }}
      </p>

      <div class="grid gap-4 sm:grid-cols-2">
        <div>
          <label class="mb-1 block text-sm font-medium text-gray-700 dark:text-dark-200">
            {{ t('admin.accounts.healthSweep.slowThreshold') }}
          </label>
          <div class="flex items-center gap-2">
            <input
              v-model.number="slowThresholdSeconds"
              type="number"
              min="1"
              max="600"
              class="input w-28"
            />
            <span class="text-sm text-gray-500 dark:text-dark-400">{{ t('admin.accounts.healthSweep.seconds') }}</span>
          </div>
          <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
            {{ t('admin.accounts.healthSweep.slowThresholdHint') }}
          </p>
        </div>

        <div>
          <label class="mb-1 block text-sm font-medium text-gray-700 dark:text-dark-200">
            {{ t('admin.accounts.healthSweep.concurrency') }}
          </label>
          <input v-model.number="concurrency" type="number" min="1" max="20" class="input w-28" />
          <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
            {{ t('admin.accounts.healthSweep.concurrencyHint', { count: accountCount }) }}
          </p>
        </div>
      </div>

      <div>
        <label class="mb-1 block text-sm font-medium text-gray-700 dark:text-dark-200">
          {{ t('admin.accounts.healthSweep.model') }}
        </label>
        <input
          v-model.trim="modelId"
          type="text"
          class="input w-full"
          :placeholder="t('admin.accounts.healthSweep.modelPlaceholder')"
        />
        <p class="mt-1 text-xs text-gray-500 dark:text-dark-400">
          {{ t('admin.accounts.healthSweep.modelHint') }}
        </p>
      </div>

      <p v-if="errorMessage" class="rounded-lg bg-red-50 p-3 text-sm text-red-700 dark:bg-red-900/20 dark:text-red-300">
        {{ errorMessage }}
      </p>

      <div class="flex justify-end gap-3">
        <button type="button" class="btn btn-secondary" @click="handleClose">
          {{ t('common.cancel') }}
        </button>
        <button type="button" class="btn btn-primary" :disabled="starting" @click="start">
          <LoadingSpinner v-if="starting" size="sm" class="mr-2" />
          {{ t('admin.accounts.healthSweep.start') }}
        </button>
      </div>
    </div>

    <!-- 2. 进度 + 结果 -->
    <div v-else class="space-y-4">
      <div class="rounded-lg bg-gray-50 p-3 dark:bg-dark-800">
        <div class="mb-2 flex items-center justify-between text-sm">
          <span class="font-medium text-gray-700 dark:text-dark-200">
            {{ t('admin.accounts.healthSweep.progress', { done: detail.progress.completed, total: detail.progress.total }) }}
          </span>
          <span class="text-gray-500 dark:text-dark-400">{{ t(`admin.accounts.healthSweep.status.${detail.sweep.status}`) }}</span>
        </div>
        <div class="h-2 overflow-hidden rounded-full bg-gray-200 dark:bg-dark-700">
          <div
            class="h-full rounded-full bg-primary-500 transition-all"
            :style="{ width: `${progressPercent}%` }"
          ></div>
        </div>
      </div>

      <p v-if="detail.sweep.error_message" class="rounded-lg bg-red-50 p-3 text-sm text-red-700 dark:bg-red-900/20 dark:text-red-300">
        {{ detail.sweep.error_message }}
      </p>

      <!-- 分桶 -->
      <div class="flex flex-wrap gap-2">
        <button
          v-for="bucket in buckets"
          :key="bucket.verdict"
          type="button"
          class="rounded-lg px-3 py-1.5 text-sm font-medium transition-colors"
          :class="
            activeVerdict === bucket.verdict
              ? 'bg-primary-600 text-white'
              : 'bg-gray-100 text-gray-700 hover:bg-gray-200 dark:bg-dark-700 dark:text-dark-200 dark:hover:bg-dark-600'
          "
          @click="activeVerdict = bucket.verdict"
        >
          {{ t(`admin.accounts.healthSweep.verdict.${bucket.verdict}`) }}
          <span class="ml-1 opacity-80">{{ bucket.items.length }}</span>
        </button>
      </div>

      <!-- 处置条 -->
      <div
        v-if="activeVerdict === 'failed' || activeVerdict === 'slow'"
        class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-gray-200 p-3 dark:border-dark-700"
      >
        <span class="text-sm text-gray-600 dark:text-dark-300">
          {{ t('admin.accounts.healthSweep.selectedCount', { count: selectedIds.length }) }}
        </span>
        <div class="flex flex-wrap gap-2">
          <button type="button" class="btn btn-secondary btn-sm" :disabled="applying || selectedIds.length === 0" @click="apply('disable')">
            {{ t('admin.accounts.healthSweep.disableSelected') }}
          </button>
          <button
            type="button"
            class="btn btn-sm bg-red-600 text-white hover:bg-red-700"
            :disabled="applying || selectedIds.length === 0"
            @click="apply('delete')"
          >
            {{ t('admin.accounts.healthSweep.deleteSelected') }}
          </button>
        </div>
      </div>

      <p v-if="applyNotice" class="rounded-lg bg-emerald-50 p-3 text-sm text-emerald-700 dark:bg-emerald-900/20 dark:text-emerald-300">
        {{ applyNotice }}
      </p>
      <p v-if="errorMessage" class="rounded-lg bg-red-50 p-3 text-sm text-red-700 dark:bg-red-900/20 dark:text-red-300">
        {{ errorMessage }}
      </p>

      <!-- 明细 -->
      <div class="max-h-96 overflow-auto rounded-lg border border-gray-200 dark:border-dark-700">
        <table class="min-w-full divide-y divide-gray-200 text-sm dark:divide-dark-700">
          <thead class="sticky top-0 bg-gray-50 dark:bg-dark-800">
            <tr>
              <th v-if="selectable" class="w-10 px-3 py-2">
                <input
                  type="checkbox"
                  :checked="allSelected"
                  :indeterminate.prop="someSelected && !allSelected"
                  @change="toggleAll"
                />
              </th>
              <th class="px-3 py-2 text-left font-medium">{{ t('admin.accounts.healthSweep.columns.account') }}</th>
              <th class="px-3 py-2 text-left font-medium">{{ t('admin.accounts.healthSweep.columns.status') }}</th>
              <th class="px-3 py-2 text-left font-medium">{{ t('admin.accounts.healthSweep.columns.latency') }}</th>
              <th class="px-3 py-2 text-left font-medium">{{ t('admin.accounts.healthSweep.columns.error') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
            <tr v-for="item in activeItems" :key="item.account_id">
              <td v-if="selectable" class="px-3 py-2">
                <input v-model="selectedIds" type="checkbox" :value="item.account_id" />
              </td>
              <td class="px-3 py-2">
                <div class="font-medium text-gray-900 dark:text-white">{{ item.account_name || `#${item.account_id}` }}</div>
                <div class="text-xs text-gray-500 dark:text-dark-400">{{ item.platform }} · #{{ item.account_id }}</div>
              </td>
              <td class="px-3 py-2">
                <span
                  class="inline-flex rounded px-2 py-0.5 text-xs font-medium"
                  :class="statusClass(item.http_status)"
                >
                  {{ item.http_status ?? t('admin.accounts.healthSweep.noResponse') }}
                </span>
              </td>
              <td class="px-3 py-2 text-gray-700 dark:text-dark-200">{{ formatLatency(item.latency_ms) }}</td>
              <td class="max-w-xs truncate px-3 py-2 text-xs text-gray-500 dark:text-dark-400" :title="item.error_message">
                {{ item.error_category || '—' }}
              </td>
            </tr>
            <tr v-if="activeItems.length === 0">
              <td :colspan="selectable ? 5 : 4" class="px-3 py-6 text-center text-gray-500 dark:text-dark-400">
                {{ t('admin.accounts.healthSweep.empty') }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="flex justify-end gap-3">
        <button type="button" class="btn btn-secondary" @click="handleClose">
          {{ t('common.close') }}
        </button>
      </div>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import {
  applyHealthSweep,
  createHealthSweep,
  getHealthSweep,
  type HealthSweepAction,
  type HealthSweepDetail,
  type HealthSweepItem,
  type HealthSweepVerdict
} from '@/api/admin/accounts'

const props = defineProps<{
  show: boolean
  groupId: number | null
  accountCount: number
}>()

const emit = defineEmits<{
  (e: 'close'): void
  (e: 'changed'): void
}>()

const { t } = useI18n()

const slowThresholdSeconds = ref(20)
const concurrency = ref(5)
const modelId = ref('')

const starting = ref(false)
const applying = ref(false)
const errorMessage = ref('')
const applyNotice = ref('')

const detail = ref<HealthSweepDetail | null>(null)
const activeVerdict = ref<HealthSweepVerdict>('failed')
const selectedIds = ref<number[]>([])

let pollTimer: ReturnType<typeof setTimeout> | null = null
let pollAbort: AbortController | null = null

const progressPercent = computed(() => {
  if (!detail.value || detail.value.progress.total === 0) return 0
  return Math.min(100, (detail.value.progress.completed / detail.value.progress.total) * 100)
})

const buckets = computed(() => {
  const order: HealthSweepVerdict[] = ['failed', 'slow', 'healthy', 'skipped']
  const byVerdict = new Map<HealthSweepVerdict, HealthSweepItem[]>()
  for (const item of detail.value?.items ?? []) {
    const list = byVerdict.get(item.verdict) ?? []
    list.push(item)
    byVerdict.set(item.verdict, list)
  }
  return order.map((verdict) => ({ verdict, items: byVerdict.get(verdict) ?? [] }))
})

const activeItems = computed(
  () => buckets.value.find((bucket) => bucket.verdict === activeVerdict.value)?.items ?? []
)

const selectable = computed(() => activeVerdict.value === 'failed' || activeVerdict.value === 'slow')

const allSelected = computed(
  () => activeItems.value.length > 0 && selectedIds.value.length === activeItems.value.length
)
const someSelected = computed(() => selectedIds.value.length > 0)

function toggleAll() {
  selectedIds.value = allSelected.value ? [] : activeItems.value.map((item) => item.account_id)
}

function statusClass(httpStatus: number | null) {
  if (httpStatus === null) return 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-dark-300'
  if (httpStatus >= 500) return 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-300'
  if (httpStatus >= 400) return 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'
  return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
}

function formatLatency(ms: number) {
  if (ms <= 0) return '—'
  return ms >= 1000 ? `${(ms / 1000).toFixed(1)}s` : `${ms}ms`
}

function stopPolling() {
  if (pollTimer) {
    clearTimeout(pollTimer)
    pollTimer = null
  }
  pollAbort?.abort()
  pollAbort = null
}

async function poll(sweepId: number) {
  pollAbort = new AbortController()
  try {
    const next = await getHealthSweep(sweepId, { signal: pollAbort.signal })
    detail.value = next
    if (next.progress.running) {
      pollTimer = setTimeout(() => void poll(sweepId), 1000)
    }
  } catch (error) {
    if ((error as Error)?.name === 'CanceledError' || (error as Error)?.name === 'AbortError') return
    errorMessage.value = (error as Error)?.message || String(error)
  }
}

async function start() {
  if (!props.groupId) return
  starting.value = true
  errorMessage.value = ''
  applyNotice.value = ''
  try {
    const sweep = await createHealthSweep({
      group_id: props.groupId,
      concurrency: concurrency.value,
      slow_threshold_ms: Math.max(1, slowThresholdSeconds.value) * 1000,
      model_id: modelId.value || undefined
    })
    activeVerdict.value = 'failed'
    selectedIds.value = []
    detail.value = {
      sweep,
      progress: { total: sweep.total, completed: 0, running: true },
      items: []
    }
    await poll(sweep.id)
  } catch (error) {
    errorMessage.value = (error as Error)?.message || String(error)
  } finally {
    starting.value = false
  }
}

async function apply(action: HealthSweepAction) {
  if (!detail.value) return
  const sweepId = detail.value.sweep.id
  applying.value = true
  errorMessage.value = ''
  applyNotice.value = ''
  try {
    const payload = {
      verdict: activeVerdict.value as Exclude<HealthSweepVerdict, 'skipped'>,
      action,
      account_ids: selectedIds.value
    }
    // Always preview first: the backend refuses a write whose affected count
    // does not match, so the confirmation is derived from this preview.
    const preview = await applyHealthSweep(sweepId, { ...payload, dry_run: true })
    const count = preview.would_affect.length
    if (count === 0) {
      applyNotice.value = t('admin.accounts.healthSweep.nothingToApply')
      return
    }

    const confirmText =
      action === 'delete'
        ? t('admin.accounts.healthSweep.confirmDelete', { count })
        : t('admin.accounts.healthSweep.confirmDisable', { count })
    if (!window.confirm(confirmText)) return

    const result = await applyHealthSweep(sweepId, { ...payload, confirm_count: count })
    applyNotice.value = t('admin.accounts.healthSweep.applyDone', {
      count: result.applied_ids.length,
      skipped: result.skipped_ids.length
    })
    selectedIds.value = []
    emit('changed')
    await poll(sweepId)
  } catch (error) {
    errorMessage.value = (error as Error)?.message || String(error)
  } finally {
    applying.value = false
  }
}

function handleClose() {
  stopPolling()
  emit('close')
}

watch(
  () => props.show,
  (visible) => {
    if (!visible) {
      stopPolling()
      detail.value = null
      selectedIds.value = []
      errorMessage.value = ''
      applyNotice.value = ''
    }
  }
)

watch(activeVerdict, () => {
  selectedIds.value = []
})

onUnmounted(stopPolling)
</script>
