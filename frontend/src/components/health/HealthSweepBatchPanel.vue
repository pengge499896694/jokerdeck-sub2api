<template>
  <section class="space-y-4 rounded-2xl border border-gray-200 bg-white p-5 dark:border-dark-700 dark:bg-dark-800">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <h2 class="font-medium text-gray-900 dark:text-white">{{ t('admin.accounts.healthSweep.batch.title') }}</h2>
        <p class="mt-1 text-sm text-gray-500 dark:text-dark-300">{{ t('admin.accounts.healthSweep.batch.hint') }}</p>
      </div>
      <span v-if="!canRun" class="rounded-lg bg-amber-50 px-3 py-1.5 text-xs text-amber-700 dark:bg-amber-900/20 dark:text-amber-300">{{ t('admin.accounts.healthSweep.batch.needGroups') }}</span>
    </div>

    <!-- 分组勾选 -->
    <div class="rounded-xl border border-gray-200 p-4 dark:border-dark-700">
      <div class="mb-3 flex flex-wrap items-center gap-2">
        <span class="text-sm font-medium text-gray-700 dark:text-dark-200">{{ t('admin.accounts.healthSweep.batch.selected', { count: selected.length }) }}</span>
        <button data-testid="batch-select-all" type="button" class="btn btn-secondary btn-sm" :disabled="busy || !groups.length" @click="selectAll">{{ t('admin.accounts.healthSweep.batch.selectAll') }}</button>
        <button data-testid="batch-clear" type="button" class="btn btn-secondary btn-sm" :disabled="busy || !selected.length" @click="selected = []">{{ t('admin.accounts.healthSweep.batch.clear') }}</button>
      </div>
      <p v-if="groupsError" role="alert" class="mb-2 text-sm text-red-600">{{ groupsError }}</p>
      <div class="grid max-h-56 gap-2 overflow-y-auto sm:grid-cols-2 xl:grid-cols-3">
        <label v-for="group in groups" :key="group.id" class="flex cursor-pointer items-center gap-3 rounded-lg border p-2.5 text-sm dark:border-dark-700" :class="selected.includes(group.id) ? 'border-emerald-300 bg-emerald-50 dark:bg-emerald-900/20' : 'border-gray-200'">
          <input v-model="selected" :data-testid="`batch-group-${group.id}`" type="checkbox" :value="group.id" :disabled="busy" />
          <span class="min-w-0 break-all text-gray-900 dark:text-white">{{ group.name }}</span>
        </label>
      </div>
    </div>

    <!-- 预算与发起 -->
    <div class="flex flex-wrap items-end gap-4">
      <label class="text-sm text-gray-700 dark:text-dark-200">
        <span class="mb-1 block">{{ t('admin.accounts.healthSweep.batch.budget') }}</span>
        <input v-model.number="budget" data-testid="batch-budget" class="input w-32" type="number" min="0" max="1000" step="0.01" :disabled="busy" />
      </label>
      <label class="text-sm text-gray-700 dark:text-dark-200">
        <span class="mb-1 block">{{ t('admin.accounts.healthSweep.concurrency') }}</span>
        <input v-model.number="concurrency" class="input w-24" type="number" min="1" max="20" :disabled="busy" />
      </label>
      <button data-testid="batch-start" type="button" class="btn btn-primary" :disabled="!canRun" @click="start">
        <LoadingSpinner v-if="starting" size="sm" class="mr-2" />
        {{ t('admin.accounts.healthSweep.batch.start') }}
      </button>
      <p class="text-xs text-gray-500 dark:text-dark-300">{{ t('admin.accounts.healthSweep.batch.budgetHint', { budget }) }}</p>
    </div>

    <p v-if="errorMessage" role="alert" class="rounded-lg bg-red-50 p-3 text-sm text-red-700 dark:bg-red-900/20 dark:text-red-300">{{ errorMessage }}</p>

    <!-- 进度 + 账单 -->
    <div v-if="detail" data-testid="batch-progress" class="space-y-3">
      <div class="flex flex-wrap justify-between gap-2 text-sm text-gray-600 dark:text-dark-300">
        <span>{{ t('admin.accounts.healthSweep.batch.progress', { done: detail.progress.groups_completed, total: detail.progress.groups_total }) }}</span>
        <span>{{ t('admin.accounts.healthSweep.batch.accounts', { done: detail.progress.accounts_done, total: detail.progress.accounts_total }) }}</span>
      </div>
      <div role="progressbar" :aria-valuenow="detail.progress.groups_completed" :aria-valuemax="detail.progress.groups_total || 1" aria-valuemin="0" class="h-2 overflow-hidden rounded-full bg-gray-200 dark:bg-dark-700">
        <div class="h-full bg-primary-500 transition-all" :style="{ width: `${percent}%` }" />
      </div>

      <div class="rounded-xl border border-amber-200 bg-amber-50 p-4 text-sm dark:border-amber-900 dark:bg-amber-900/10">
        <p data-testid="batch-cost" class="font-medium">{{ t('admin.accounts.healthSweep.batch.cost', { cost: detail.batch.cost_usd.toFixed(6) }) }}</p>
        <p class="mt-1 text-xs text-gray-600 dark:text-dark-300">{{ t('admin.accounts.healthSweep.batch.requests', { count: detail.batch.requests, budget: detail.batch.budget_usd }) }}</p>
        <p class="mt-1 text-xs text-gray-500">{{ t('admin.accounts.healthSweep.batch.costHint') }}</p>
        <p v-if="detail.batch.error_message" class="mt-2 text-xs text-amber-700 dark:text-amber-300">{{ detail.batch.error_message }}</p>
      </div>

      <div class="overflow-auto rounded-xl border border-gray-200 dark:border-dark-700">
        <table class="w-full min-w-[720px] divide-y divide-gray-200 text-sm dark:divide-dark-700">
          <thead class="bg-gray-50 text-left text-gray-600 dark:bg-dark-800 dark:text-dark-300">
            <tr>
              <th class="px-3 py-2 font-medium">{{ t('admin.accounts.healthSweep.batch.columns.group') }}</th>
              <th class="px-3 py-2 font-medium">{{ t('admin.accounts.healthSweep.batch.columns.status') }}</th>
              <th class="px-3 py-2 font-medium">{{ t('admin.accounts.healthSweep.batch.columns.result') }}</th>
              <th class="px-3 py-2 font-medium">{{ t('admin.accounts.healthSweep.batch.columns.error') }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
            <tr v-for="group in detail.groups" :key="group.group_id">
              <td class="px-3 py-2 text-gray-900 dark:text-white">{{ group.group_name || `#${group.group_id}` }}</td>
              <td class="px-3 py-2 text-gray-600 dark:text-dark-300">{{ t(`admin.accounts.healthSweep.batch.states.${group.status}`) }}</td>
              <td class="whitespace-nowrap px-3 py-2 font-mono text-gray-700 dark:text-dark-200">{{ group.completed }} / {{ group.total }}</td>
              <td class="px-3 py-2 text-xs text-gray-500">{{ group.error_message || '—' }}</td>
            </tr>
            <tr v-if="!detail.groups.length"><td colspan="4" class="px-3 py-6 text-center text-gray-500">{{ t('admin.accounts.healthSweep.batch.waiting') }}</td></tr>
          </tbody>
        </table>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { computed, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import { createHealthSweepBatch, getHealthSweepBatch, type HealthSweepBatchDetail } from '@/api/admin/accounts'

const props = defineProps<{ groups: { id: number; name: string }[]; groupsError?: string }>()
const { t } = useI18n()

const selected = ref<number[]>([])
const budget = ref(2)
const concurrency = ref(5)
const starting = ref(false)
const errorMessage = ref('')
const detail = ref<HealthSweepBatchDetail | null>(null)
let pollTimer: ReturnType<typeof setTimeout> | null = null
let pollAbort: AbortController | null = null

const canRun = computed(() => !busy.value && (selected.value.length > 0 || props.groups.length > 0))
const busy = computed(() => starting.value || !!detail.value?.progress.running)
const percent = computed(() => {
  const p = detail.value?.progress
  if (!p || !p.groups_total) return 0
  return Math.min(100, (p.groups_completed / p.groups_total) * 100)
})

function selectAll() { selected.value = props.groups.map(group => group.id) }
function stopPolling() {
  if (pollTimer) clearTimeout(pollTimer)
  pollTimer = null
  pollAbort?.abort()
  pollAbort = null
}

async function start() {
  if (!canRun.value) return
  starting.value = true
  errorMessage.value = ''
  try {
    const batch = await createHealthSweepBatch({
      group_ids: [...selected.value],
      concurrency: concurrency.value,
      budget_usd: budget.value
    })
    detail.value = {
      batch,
      groups: [],
      progress: { groups_total: 0, groups_completed: 0, accounts_total: 0, accounts_done: 0, running: true }
    }
    void poll(batch.id)
  } catch (error) {
    errorMessage.value = (error as Error)?.message || String(error)
  } finally {
    starting.value = false
  }
}

async function poll(batchId: string) {
  stopPolling()
  const controller = new AbortController()
  pollAbort = controller
  try {
    const next = await getHealthSweepBatch(batchId, { signal: controller.signal })
    if (controller.signal.aborted) return
    detail.value = next
    if (next.progress.running) pollTimer = setTimeout(() => void poll(batchId), 2000)
  } catch (error) {
    if (controller.signal.aborted) return
    errorMessage.value = (error as Error)?.message || String(error)
    // 出错也继续轮询，避免短暂网络抖动让进度条永久卡死。
    if (detail.value?.progress.running) pollTimer = setTimeout(() => void poll(batchId), 5000)
  }
}

onUnmounted(stopPolling)
</script>
