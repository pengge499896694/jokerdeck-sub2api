<template>
  <BaseDialog :show="show" :title="dialogTitle" width="full" @close="handleClose">
    <div class="space-y-4">
      <p class="text-sm text-gray-600 dark:text-dark-300">{{ t('admin.accounts.healthSweep.tableIntro') }}</p>
      <div class="flex flex-wrap items-end gap-4 rounded-xl bg-gray-50 p-4 dark:bg-dark-800">
        <label class="text-sm text-gray-700 dark:text-dark-200">
          <span class="mb-1 block">{{ t('admin.accounts.healthSweep.slowThreshold') }} ({{ t('admin.accounts.healthSweep.seconds') }})</span>
          <input v-model.number="slowThresholdSeconds" :disabled="busy" type="number" min="1" max="600" class="input w-28" />
        </label>
        <label class="text-sm text-gray-700 dark:text-dark-200">
          <span class="mb-1 block">{{ t('admin.accounts.healthSweep.concurrency') }}</span>
          <input v-model.number="concurrency" :disabled="busy" type="number" min="1" max="20" class="input w-24" />
        </label>
        <label class="min-w-48 flex-1 text-sm text-gray-700 dark:text-dark-200">
          <span class="mb-1 block">{{ t('admin.accounts.healthSweep.model') }}</span>
          <input v-model.trim="modelId" :disabled="busy" type="text" class="input w-full" :placeholder="t('admin.accounts.healthSweep.modelPlaceholder')" />
        </label>
        <button data-testid="sweep-start" type="button" class="btn btn-primary" :disabled="busy || loadingAccounts || !!accountsError || rows.length === 0" @click="start">
          <LoadingSpinner v-if="starting" size="sm" class="mr-2" />
          {{ t(detail ? 'admin.accounts.healthSweep.restart' : 'admin.accounts.healthSweep.start') }}
        </button>
      </div>
      <div v-if="detail" class="space-y-2">
        <div class="flex justify-between text-sm text-gray-600 dark:text-dark-300">
          <span>{{ t('admin.accounts.healthSweep.progress', { done: detail.progress.completed, total: detail.progress.total }) }}</span>
          <span>{{ t(`admin.accounts.healthSweep.status.${detail.sweep.status}`) }}</span>
        </div>
        <div class="h-2 overflow-hidden rounded-full bg-gray-200 dark:bg-dark-700"><div class="h-full bg-primary-500 transition-all" :style="{ width: `${progressPercent}%` }"></div></div>
        <p v-if="detail.sweep.error_message" class="text-sm text-red-600">{{ detail.sweep.error_message }}</p>
      </div>
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div class="flex flex-wrap gap-2">
          <button v-for="filter in filters" :key="filter.value" type="button" class="rounded-lg px-3 py-1.5 text-sm" :class="activeFilter === filter.value ? 'bg-primary-600 text-white' : 'bg-gray-100 text-gray-700 dark:bg-dark-700 dark:text-dark-200'" @click="activeFilter = filter.value">
            {{ filter.label }} <span class="ml-1 opacity-80">{{ filter.count }}</span>
          </button>
        </div>
        <div class="flex flex-wrap items-center gap-2">
          <span class="text-sm text-gray-500">{{ t('admin.accounts.healthSweep.selectedCount', { count: selectedIds.length }) }}</span>
          <button data-testid="sweep-disable" type="button" class="btn btn-secondary btn-sm" :disabled="busy || !selectedIds.length" @click="apply('disable')">{{ t('admin.accounts.healthSweep.disableSelected') }}</button>
          <button data-testid="sweep-delete" type="button" class="btn btn-sm bg-red-600 text-white hover:bg-red-700" :disabled="busy || !selectedIds.length" @click="apply('delete')">{{ t('admin.accounts.healthSweep.deleteSelected') }}</button>
        </div>
      </div>
      <p v-if="applyNotice" role="status" class="rounded-lg bg-emerald-50 p-3 text-sm text-emerald-700 dark:bg-emerald-900/20 dark:text-emerald-300">{{ applyNotice }}</p>
      <p v-if="errorMessage" role="alert" class="rounded-lg bg-red-50 p-3 text-sm text-red-700 dark:bg-red-900/20 dark:text-red-300">{{ errorMessage }}</p>
      <div v-if="accountsError" role="alert" class="flex items-center gap-3 text-sm text-red-600">
        {{ t('admin.accounts.healthSweep.loadFailed') }}: {{ accountsError }}
        <button type="button" class="btn btn-secondary btn-sm" @click="loadAccounts(generation)">{{ t('admin.accounts.healthSweep.retry') }}</button>
      </div>
      <div class="h-[min(52vh,620px)] min-h-64 overflow-auto rounded-xl border border-gray-200 dark:border-dark-700">
        <table class="w-full min-w-[1050px] divide-y divide-gray-200 text-sm dark:divide-dark-700">
          <thead class="sticky top-0 z-10 bg-gray-50 text-left text-gray-600 dark:bg-dark-800 dark:text-dark-300">
            <tr>
              <th class="w-10 px-3 py-3"><input type="checkbox" :aria-label="t('admin.accounts.healthSweep.selectAll')" :checked="allSelected" :indeterminate.prop="someSelected && !allSelected" :disabled="!selectableRows.length || busy" @change="toggleAll" /></th>
              <th v-for="column in ['account', 'availability', 'latency', 'status', 'model', 'error', 'action']" :key="column" class="px-3 py-3 font-medium">{{ t(`admin.accounts.healthSweep.columns.${column}`) }}</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
            <tr v-for="row in visibleRows" :key="row.id" :data-account-id="row.id" class="align-top">
              <td class="px-3 py-3"><input v-model="selectedIds" type="checkbox" :value="row.id" :aria-label="t('admin.accounts.healthSweep.selectAccount', { name: row.name })" :disabled="busy || !canSelect(row)" /></td>
              <td class="px-3 py-3"><div class="font-medium text-gray-900 dark:text-white">{{ row.name }}</div><div class="mt-1 text-xs text-gray-500">{{ row.platform }} · #{{ row.id }}</div></td>
              <td class="whitespace-nowrap px-3 py-3"><span class="inline-flex rounded-md px-2 py-1 text-xs font-medium" :class="verdictClass(row.item?.verdict)">{{ availability(row.item) }}</span></td>
              <td class="whitespace-nowrap px-3 py-3 font-mono text-gray-700 dark:text-dark-200">{{ row.item ? formatLatency(row.item.latency_ms) : '—' }}</td>
              <td class="px-3 py-3 text-gray-600 dark:text-dark-300">{{ row.item?.http_status ?? '—' }}</td>
              <td class="max-w-44 break-words px-3 py-3 text-xs text-gray-600 dark:text-dark-300">{{ row.item?.probe_model || '—' }}</td>
              <td class="min-w-56 max-w-md px-3 py-3 text-xs text-gray-600 dark:text-dark-300"><div v-if="row.item?.error_category" class="mb-1 font-medium">{{ row.item.error_category }}</div><div class="whitespace-pre-wrap break-words">{{ row.item?.error_message || '—' }}</div></td>
              <td class="whitespace-nowrap px-3 py-3 text-xs text-gray-500">{{ actions[row.id] ? t(`admin.accounts.healthSweep.actions.${actions[row.id]}`) : '—' }}</td>
            </tr>
            <tr v-if="!visibleRows.length"><td colspan="8" class="px-3 py-12 text-center text-gray-500"><LoadingSpinner v-if="loadingAccounts" size="sm" class="mx-auto mb-2" />{{ t(loadingAccounts ? 'admin.accounts.healthSweep.loading' : 'admin.accounts.healthSweep.empty') }}</td></tr>
          </tbody>
        </table>
      </div>
      <div class="flex items-center justify-between gap-4 text-xs text-gray-500"><span>{{ t('admin.accounts.healthSweep.selectionHint') }}</span><button type="button" class="btn btn-secondary" :disabled="applying" @click="handleClose">{{ t('common.close') }}</button></div>
    </div>
  </BaseDialog>
</template>

<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import BaseDialog from '@/components/common/BaseDialog.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import { list, applyHealthSweep, createHealthSweep, getHealthSweep, type HealthSweepAction, type HealthSweepDetail, type HealthSweepItem, type HealthSweepVerdict } from '@/api/admin/accounts'
import type { AccountListItem } from '@/types'

const props = defineProps<{ show: boolean; groupId: number | null; groupName?: string; accountCount: number }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'changed'): void }>()
const { t } = useI18n()
const slowThresholdSeconds = ref(20)
const concurrency = ref(5)
const modelId = ref('')
const starting = ref(false)
const applying = ref(false)
const loadingAccounts = ref(false)
const accountsError = ref('')
const errorMessage = ref('')
const applyNotice = ref('')
const accounts = ref<AccountListItem[]>([])
const detail = ref<HealthSweepDetail | null>(null)
const activeFilter = ref<'all' | HealthSweepVerdict>('all')
const selectedIds = ref<number[]>([])
const actions = ref<Record<number, HealthSweepAction>>({})
const lastSweeps = new Map<number, { detail: HealthSweepDetail; actions: Record<number, HealthSweepAction> }>()
let generation = 0
let pollTimer: ReturnType<typeof setTimeout> | null = null
let pollAbort: AbortController | null = null
let listAbort: AbortController | null = null
type Row = { id: number; name: string; platform: string; item?: HealthSweepItem }
const busy = computed(() => starting.value || applying.value || !!detail.value?.progress.running)
const dialogTitle = computed(() => `${t('admin.accounts.healthSweep.title')}${props.groupName ? ` · ${props.groupName}` : ''}`)
const progressPercent = computed(() => detail.value?.progress.total ? Math.min(100, detail.value.progress.completed / detail.value.progress.total * 100) : 0)
const rows = computed<Row[]>(() => {
  const result = new Map<number, Row>(accounts.value.map(a => [a.id, { id: a.id, name: a.name, platform: a.platform }]))
  for (const item of detail.value?.items ?? []) result.set(item.account_id, { id: item.account_id, name: item.account_name || `#${item.account_id}`, platform: item.platform, item })
  return [...result.values()]
})
const visibleRows = computed(() => rows.value.filter(row => activeFilter.value === 'all' || row.item?.verdict === activeFilter.value))
const filters = computed(() => (['all', 'failed', 'slow', 'healthy', 'skipped'] as const).map(value => ({ value, label: t(value === 'all' ? 'admin.accounts.healthSweep.allAccounts' : `admin.accounts.healthSweep.verdict.${value}`), count: rows.value.filter(r => value === 'all' || r.item?.verdict === value).length })))
function canSelect(row: Row) { return detail.value?.sweep.status === 'completed' && !actions.value[row.id] && (row.item?.verdict === 'failed' || row.item?.verdict === 'slow') }
const selectableRows = computed(() => visibleRows.value.filter(canSelect))
const allSelected = computed(() => selectableRows.value.length > 0 && selectableRows.value.every(r => selectedIds.value.includes(r.id)))
const someSelected = computed(() => selectableRows.value.some(r => selectedIds.value.includes(r.id)))
function toggleAll() {
  const ids = new Set(selectedIds.value)
  for (const row of selectableRows.value) { if (allSelected.value) ids.delete(row.id); else ids.add(row.id) }
  selectedIds.value = [...ids]
}
function availability(item?: HealthSweepItem) {
  const key = item ? item.verdict : detail.value ? detail.value.progress.running ? 'waiting' : 'untested' : 'untested'
  return t(`admin.accounts.healthSweep.availability.${key}`)
}
function verdictClass(verdict?: HealthSweepVerdict) {
  if (verdict === 'healthy') return 'bg-emerald-100 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300'
  if (verdict === 'slow') return 'bg-amber-100 text-amber-700 dark:bg-amber-900/30 dark:text-amber-300'
  if (verdict === 'failed') return 'bg-red-100 text-red-700 dark:bg-red-900/30 dark:text-red-300'
  return 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-dark-300'
}
function formatLatency(ms: number) { return ms <= 0 ? '—' : ms >= 1000 ? `${(ms / 1000).toFixed(2)} s` : `${ms} ms` }
function message(error: unknown) { return (error as Error)?.message || String(error) }
function current(g: number) { return g === generation && props.show }
function stopPolling() { if (pollTimer) clearTimeout(pollTimer); pollTimer = null; pollAbort?.abort(); pollAbort = null }
function invalidate() { generation++; stopPolling(); listAbort?.abort(); listAbort = null }
function remember() { if (props.groupId && detail.value) lastSweeps.set(props.groupId, { detail: detail.value, actions: { ...actions.value } }) }
async function loadAccounts(g: number) {
  const groupId = props.groupId
  if (!groupId) return
  listAbort?.abort()
  const controller = new AbortController()
  listAbort = controller
  loadingAccounts.value = true
  accountsError.value = ''
  try {
    const loaded: AccountListItem[] = []
    for (let page = 1; ; page++) {
      const response = await list(page, 100, { group: String(groupId), lite: 'true' }, { signal: controller.signal })
      if (!current(g) || controller.signal.aborted) return
      loaded.push(...response.items)
      accounts.value = [...loaded]
      if (page >= response.pages || response.items.length === 0) break
    }
  } catch (error) { if (current(g) && !controller.signal.aborted) accountsError.value = message(error) }
  finally { if (current(g) && listAbort === controller) loadingAccounts.value = false }
}
async function poll(sweepId: number, g: number) {
  if (!current(g)) return
  const controller = new AbortController()
  pollAbort = controller
  try {
    const next = await getHealthSweep(sweepId, { signal: controller.signal })
    if (!current(g) || controller.signal.aborted) return
    detail.value = next
    remember()
    if (next.progress.running) pollTimer = setTimeout(() => void poll(sweepId, g), 1000)
  } catch (error) {
    if (!current(g) || controller.signal.aborted) return
    errorMessage.value = message(error)
    if (detail.value?.progress.running) pollTimer = setTimeout(() => void poll(sweepId, g), 3000)
  }
}
async function start() {
  const groupId = props.groupId
  if (!groupId || busy.value || loadingAccounts.value || accountsError.value) return
  const g = generation
  starting.value = true
  errorMessage.value = ''; applyNotice.value = ''
  try {
    const sweep = await createHealthSweep({ group_id: groupId, concurrency: concurrency.value, slow_threshold_ms: Math.max(1, slowThresholdSeconds.value) * 1000, model_id: modelId.value || undefined })
    const next = { sweep, progress: { total: sweep.total, completed: 0, running: sweep.status === 'pending' || sweep.status === 'running' }, items: [] }
    lastSweeps.set(groupId, { detail: next, actions: {} })
    if (!current(g)) return
    stopPolling(); detail.value = next; selectedIds.value = []; actions.value = {}; activeFilter.value = 'all'
    await poll(sweep.id, g)
  } catch (error) { if (current(g)) errorMessage.value = message(error) }
  finally { if (current(g)) starting.value = false }
}
async function apply(action: HealthSweepAction) {
  if (!detail.value || busy.value || !selectedIds.value.length) return
  const sweepId = detail.value.sweep.id, g = generation
  applying.value = true; errorMessage.value = ''; applyNotice.value = ''
  let applied = 0, skipped = 0
  try {
    const previews = []
    for (const verdict of ['failed', 'slow'] as const) {
      const ids = rows.value.filter(row => selectedIds.value.includes(row.id) && canSelect(row) && row.item?.verdict === verdict).map(row => row.id)
      if (!ids.length) continue
      const preview = await applyHealthSweep(sweepId, { verdict, action, account_ids: ids, dry_run: true })
      if (!current(g)) return
      previews.push({ verdict, ids, preview })
    }
    const count = previews.reduce((sum, p) => sum + p.preview.would_affect.length, 0)
    if (!count) { applyNotice.value = t('admin.accounts.healthSweep.nothingToApply'); return }
    if (!window.confirm(t(action === 'delete' ? 'admin.accounts.healthSweep.confirmDelete' : 'admin.accounts.healthSweep.confirmDisable', { count }))) return
    for (const p of previews) {
      if (!current(g)) return
      if (!p.preview.would_affect.length) { skipped += p.preview.skipped_ids.length; continue }
      const result = await applyHealthSweep(sweepId, { verdict: p.verdict, action, account_ids: p.ids, confirm_count: p.preview.would_affect.length })
      if (!current(g)) return
      applied += result.applied_ids.length; skipped += result.skipped_ids.length
      for (const id of result.applied_ids) actions.value[id] = action
      selectedIds.value = selectedIds.value.filter(id => !result.applied_ids.includes(id))
      remember()
      if (result.applied_ids.length) emit('changed')
    }
    applyNotice.value = t('admin.accounts.healthSweep.applyDone', { count: applied, skipped })
    await poll(sweepId, g)
  } catch (error) {
    if (current(g)) { errorMessage.value = message(error); if (applied) applyNotice.value = t('admin.accounts.healthSweep.applyDone', { count: applied, skipped }) }
  } finally { if (current(g)) applying.value = false }
}
function handleClose() { if (applying.value) return; remember(); invalidate(); emit('close') }
watch(() => [props.show, props.groupId] as const, ([show, groupId]) => {
  invalidate(); accounts.value = []; detail.value = null; selectedIds.value = []; actions.value = {}; errorMessage.value = ''; applyNotice.value = ''; accountsError.value = ''; loadingAccounts.value = false; starting.value = false; applying.value = false; activeFilter.value = 'all'
  if (!show || !groupId) return
  const saved = lastSweeps.get(groupId)
  if (saved) { detail.value = saved.detail; actions.value = { ...saved.actions }; void poll(saved.detail.sweep.id, generation) }
  void loadAccounts(generation)
}, { immediate: true })
onUnmounted(invalidate)
</script>
