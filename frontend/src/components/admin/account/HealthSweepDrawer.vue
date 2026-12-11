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
          <span class="mb-1 block">{{ t('admin.accounts.healthSweep.commonModel') }}</span>
          <input v-model.trim="modelId" :disabled="busy || loadingModels" list="health-sweep-model-candidates" type="text" class="input w-full" :placeholder="t('admin.accounts.healthSweep.modelPlaceholder')" @change="persistModelPreferences" />
          <datalist id="health-sweep-model-candidates"><option v-for="model in commonModelCandidates" :key="model" :value="model" /></datalist>
        </label>
        <button data-testid="sweep-start" type="button" class="btn btn-primary" :disabled="!canStart || !retestRows.length" @click="start(retestRows.map(row => row.id))">
          <LoadingSpinner v-if="starting" size="sm" class="mr-2" />
          {{ t('admin.accounts.healthSweep.retestUnhealthy') }}
        </button>
        <button data-testid="sweep-start-all" type="button" class="btn btn-secondary" :disabled="!canStart" @click="start()">{{ t('admin.accounts.healthSweep.testAll') }}</button>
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
          <button data-testid="sweep-test-selected" type="button" class="btn btn-primary btn-sm" :disabled="!canStart || !selectedIds.length" @click="start(selectedIds)">{{ t('admin.accounts.healthSweep.testSelected') }}</button>
          <button data-testid="sweep-auto-priority" type="button" class="btn btn-secondary btn-sm" :disabled="busy || loadingAccounts || !priorityRows.length" :title="t('admin.accounts.healthSweep.priorityHint')" @click="assignPriorities">{{ t('admin.accounts.healthSweep.autoPriority') }}</button>
          <button data-testid="sweep-enable" type="button" class="btn btn-secondary btn-sm" :disabled="busy || !selectedReenableableRows.length" @click="enableSelected">{{ t('admin.accounts.healthSweep.enableSelected') }}</button>
          <button data-testid="sweep-disable" type="button" class="btn btn-secondary btn-sm" :disabled="busy || !selectedActionRows('disable').length" @click="apply('disable')">{{ t('admin.accounts.healthSweep.disableSelected') }}</button>
          <button data-testid="sweep-delete" type="button" class="btn btn-sm bg-red-600 text-white hover:bg-red-700" :disabled="busy || !selectedActionRows('delete').length" @click="apply('delete')">{{ t('admin.accounts.healthSweep.deleteSelected') }}</button>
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
              <th v-for="column in ['account', 'availability', 'latency', 'status', 'model', 'error', 'priority', 'action']" :key="column" class="px-3 py-3 font-medium" :aria-sort="column === 'latency' ? latencySort === 'asc' ? 'ascending' : 'descending' : undefined">
                <button v-if="column === 'latency'" data-testid="sweep-sort-latency" type="button" class="inline-flex items-center gap-1" @click="latencySort = latencySort === 'asc' ? 'desc' : 'asc'">{{ t('admin.accounts.healthSweep.columns.latency') }} <span aria-hidden="true">{{ latencySort === 'asc' ? '↑' : '↓' }}</span></button>
                <span v-else>{{ t(`admin.accounts.healthSweep.columns.${column}`) }}</span>
              </th>
            </tr>
          </thead>
          <tbody class="divide-y divide-gray-100 dark:divide-dark-800">
            <tr v-for="row in visibleRows" :key="row.id" :data-account-id="row.id" class="align-top">
              <td class="px-3 py-3"><input v-model="selectedIds" type="checkbox" :value="row.id" :aria-label="t('admin.accounts.healthSweep.selectAccount', { name: row.name })" :disabled="busy || !canSelect(row)" /></td>
              <td class="px-3 py-3"><div class="font-medium text-gray-900 dark:text-white">{{ row.name }}</div><div class="mt-1 text-xs text-gray-500">{{ row.platform }} · #{{ row.id }}</div></td>
              <td class="whitespace-nowrap px-3 py-3"><span class="inline-flex rounded-md px-2 py-1 text-xs font-medium" :class="verdictClass(row.item?.verdict)">{{ availability(row.item, row.id) }}</span></td>
              <td class="whitespace-nowrap px-3 py-3 font-mono text-gray-700 dark:text-dark-200">{{ row.item ? formatLatency(row.item.latency_ms) : '—' }}</td>
              <td class="px-3 py-3 text-gray-600 dark:text-dark-300">{{ row.item?.http_status ?? '—' }}</td>
              <td class="max-w-64 px-3 py-3 text-xs text-gray-600 dark:text-dark-300">
                <div v-if="row.item?.probe_model" class="mb-1 break-words text-gray-500">{{ t('admin.accounts.healthSweep.lastProbeModel', { model: row.item.probe_model }) }}</div>
                <select v-if="modelOptions(row).length" :value="selectedModels[row.id] || ''" :disabled="busy || accountModelLoading[row.id]" class="input min-w-52 text-xs" @change="updateSelectedModel(row.id, $event)">
                  <option value="">{{ t('admin.accounts.healthSweep.followCommon') }}</option>
                  <option v-for="model in modelOptions(row)" :key="model.id" :value="model.id">{{ model.id }}</option>
                </select>
                <div v-if="!selectedModels[row.id] && resolveModel(row)" class="mt-1 break-words text-gray-500">{{ t('admin.accounts.healthSweep.resolvedModel', { model: resolveModel(row) }) }}</div>
                <span v-else-if="accountModelLoading[row.id]">{{ t('admin.accounts.healthSweep.fetchingModels') }}</span>
                <span v-else>—</span>
                <button type="button" class="ml-2 text-primary-600 hover:underline disabled:opacity-50" :disabled="busy || accountModelLoading[row.id]" @click="refreshAccountModels(row.id)">{{ t('admin.accounts.healthSweep.refreshModels') }}</button>
              </td>
              <td class="min-w-56 max-w-md px-3 py-3 text-xs text-gray-600 dark:text-dark-300"><div v-if="row.item?.verdict === 'skipped'" class="mb-1 font-medium">{{ skipReason(row.item) }}</div><div v-else-if="row.item?.error_category" class="mb-1 font-medium">{{ row.item.error_category }}</div><div v-if="accountModelErrors[row.id]" class="whitespace-pre-wrap break-words text-red-600">{{ accountModelErrors[row.id] }}</div><div class="whitespace-pre-wrap break-words">{{ row.item?.verdict !== 'skipped' ? row.item?.error_message || '—' : '—' }}</div></td>
              <td class="px-3 py-3 font-mono text-gray-700 dark:text-dark-200">{{ row.priority ?? '—' }}</td>
              <td class="whitespace-nowrap px-3 py-3 text-xs text-gray-500">
                <button data-testid="sweep-test-account" type="button" class="mr-3 text-primary-600 hover:underline disabled:opacity-50" :disabled="!canStart || !canSelect(row)" @click="start([row.id])">{{ t('admin.accounts.healthSweep.testAccount') }}</button>
                <button v-if="canReenable(row)" type="button" class="text-primary-600 hover:underline disabled:opacity-50" :disabled="busy || enablingIds.includes(row.id)" @click="enableForNextSweep(row)">
                  <LoadingSpinner v-if="enablingIds.includes(row.id)" size="sm" class="mr-1 inline-block" />{{ t('admin.accounts.healthSweep.enableForNextSweep') }}
                </button>
                <span v-else>{{ actions[row.id] ? t(`admin.accounts.healthSweep.actions.${actions[row.id]}`) : '—' }}</span>
              </td>
            </tr>
            <tr v-if="!visibleRows.length"><td colspan="9" class="px-3 py-12 text-center text-gray-500"><LoadingSpinner v-if="loadingAccounts" size="sm" class="mx-auto mb-2" />{{ t(loadingAccounts ? 'admin.accounts.healthSweep.loading' : 'admin.accounts.healthSweep.empty') }}</td></tr>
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
import { list, applyHealthSweep, createHealthSweep, getAvailableModels, getHealthSweep, setSchedulable, update as updateAccount, type HealthSweepAction, type HealthSweepDetail, type HealthSweepItem, type HealthSweepVerdict } from '@/api/admin/accounts'
import { getById as getGroupById } from '@/api/admin/groups'
import type { AccountListItem, ClaudeModel } from '@/types'

const props = defineProps<{ show: boolean; groupId: number | null; groupName?: string; accountCount: number }>()
const emit = defineEmits<{ (e: 'close'): void; (e: 'changed'): void }>()
const { t } = useI18n()
const slowThresholdSeconds = ref(20)
const concurrency = ref(5)
const modelId = ref('')
const groupModelCandidates = ref<string[]>([])
const accountModels = ref<Record<number, ClaudeModel[]>>({})
const accountModelLoading = ref<Record<number, boolean>>({})
const accountModelErrors = ref<Record<number, string>>({})
const selectedModels = ref<Record<number, string>>({})
const starting = ref(false)
const applying = ref(false)
const loadingAccounts = ref(false)
const accountsError = ref('')
const errorMessage = ref('')
const applyNotice = ref('')
const accounts = ref<AccountListItem[]>([])
const loadingModels = ref(false)
const detail = ref<HealthSweepDetail | null>(null)
const results = ref<Record<number, HealthSweepItem>>({})
const testingIds = ref<number[]>([])
const latencySort = ref<'asc' | 'desc'>('asc')
const activeFilter = ref<'all' | HealthSweepVerdict>('all')
const selectedIds = ref<number[]>([])
const actions = ref<Record<number, HealthSweepAction>>({})
const enablingIds = ref<number[]>([])
const lastSweeps = new Map<number, { detail: HealthSweepDetail; actions: Record<number, HealthSweepAction>; results: Record<number, HealthSweepItem>; testingIds: number[] }>()
let generation = 0
let pollTimer: ReturnType<typeof setTimeout> | null = null
let pollAbort: AbortController | null = null
let listAbort: AbortController | null = null
let modelListAbort: AbortController | null = null
type Row = { id: number; name: string; platform: string; priority?: number; item?: HealthSweepItem }
const busy = computed(() => starting.value || applying.value || enablingIds.value.length > 0 || !!detail.value?.progress.running)
const modelsLoading = computed(() => loadingModels.value || Object.values(accountModelLoading.value).some(Boolean))
const canStart = computed(() => !busy.value && !loadingAccounts.value && !modelsLoading.value && !accountsError.value && rows.value.some(canSelect))
const dialogTitle = computed(() => `${t('admin.accounts.healthSweep.title')}${props.groupName ? ` · ${props.groupName}` : ''}`)
const progressPercent = computed(() => detail.value?.progress.total ? Math.min(100, detail.value.progress.completed / detail.value.progress.total * 100) : 0)
const rows = computed<Row[]>(() => {
  return accounts.value.filter(a => actions.value[a.id] !== 'delete').map(a => ({ id: a.id, name: a.name, platform: a.platform, priority: a.priority, item: results.value[a.id] }))
})
const commonModelCandidates = computed(() => [...new Set([
  ...groupModelCandidates.value,
  ...Object.values(accountModels.value).flatMap(models => models.map(model => model.id))
])])
function compareLatency(a: Row, b: Row, direction: 'asc' | 'desc' = 'asc') {
  const left = a.item?.latency_ms ?? 0, right = b.item?.latency_ms ?? 0
  const leftValid = Number.isFinite(left) && left > 0, rightValid = Number.isFinite(right) && right > 0
  if (leftValid !== rightValid) return leftValid ? -1 : 1
  return (leftValid ? (direction === 'asc' ? left - right : right - left) : 0) || a.id - b.id
}
const visibleRows = computed(() => rows.value.filter(row => activeFilter.value === 'all' || row.item?.verdict === activeFilter.value).sort((a, b) => compareLatency(a, b, latencySort.value)))
const retestRows = computed(() => rows.value.filter(row => canSelect(row) && row.item?.verdict !== 'healthy'))
const priorityRows = computed(() => rows.value.filter(row => !actions.value[row.id] && (row.item?.verdict === 'healthy' || row.item?.verdict === 'slow') && Number.isFinite(row.item.latency_ms) && row.item.latency_ms > 0).sort((a, b) => compareLatency(a, b)))
const filters = computed(() => (['all', 'failed', 'slow', 'healthy', 'skipped'] as const).map(value => ({ value, label: t(value === 'all' ? 'admin.accounts.healthSweep.allAccounts' : `admin.accounts.healthSweep.verdict.${value}`), count: rows.value.filter(r => value === 'all' || r.item?.verdict === value).length })))
function canSelect(row: Row) { return actions.value[row.id] !== 'delete' }
function selectedActionRows(action: HealthSweepAction) {
  return rows.value.filter(row => selectedIds.value.includes(row.id) && !actions.value[row.id] && (row.item?.verdict === 'failed' || row.item?.verdict === 'slow' || (action === 'delete' && row.item?.verdict === 'skipped')))
}
function canReenable(row: Row) {
  if (row.item?.verdict !== 'skipped') return false
  if (row.item.error_category === 'status_disabled' || row.item.error_category === 'inactive') return true
  return row.item.error_category === 'not_schedulable' && row.item.snapshot_status !== 'error'
}
const selectableRows = computed(() => visibleRows.value.filter(canSelect))
const selectedReenableableRows = computed(() => rows.value.filter(row => selectedIds.value.includes(row.id) && canReenable(row)))
const allSelected = computed(() => selectableRows.value.length > 0 && selectableRows.value.every(r => selectedIds.value.includes(r.id)))
const someSelected = computed(() => selectableRows.value.some(r => selectedIds.value.includes(r.id)))
function toggleAll() {
  const ids = new Set(selectedIds.value)
  for (const row of selectableRows.value) { if (allSelected.value) ids.delete(row.id); else ids.add(row.id) }
  selectedIds.value = [...ids]
}
function availability(item?: HealthSweepItem, accountId?: number) {
  const key = item ? item.verdict : detail.value?.progress.running && testingIds.value.includes(accountId ?? 0) ? 'waiting' : 'untested'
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
function modelOptions(row: Row) { return accountModels.value[row.id] || [] }
function updateSelectedModel(accountId: number, event: Event) {
  const model = (event.target as HTMLSelectElement).value
  if (model) selectedModels.value[accountId] = model
  else delete selectedModels.value[accountId]
  persistModelPreferences()
}
function modelPreferenceKey(groupId: number) { return `sub2api:health-sweep-models:${groupId}` }
function restoreModelPreferences(groupId: number) {
  try {
    const raw = globalThis.localStorage?.getItem(modelPreferenceKey(groupId))
    if (!raw) return
    const saved = JSON.parse(raw) as { common_model?: unknown; account_models?: unknown }
    modelId.value = typeof saved.common_model === 'string' ? saved.common_model : ''
    if (typeof saved.account_models === 'object' && saved.account_models !== null && !Array.isArray(saved.account_models)) {
      selectedModels.value = Object.fromEntries(Object.entries(saved.account_models).filter((entry): entry is [string, string] => typeof entry[1] === 'string'))
    }
  } catch {
    modelId.value = ''
    selectedModels.value = {}
  }
}
function persistModelPreferences() {
  if (!props.groupId) return
  try {
    globalThis.localStorage?.setItem(modelPreferenceKey(props.groupId), JSON.stringify({
      common_model: modelId.value.trim(),
      account_models: selectedModels.value
    }))
  } catch {
    // Preferences remain available in this dialog if browser storage is unavailable.
  }
}
function normalizeModel(model: string) { return model.trim().toLowerCase().replace(/^models\//, '') }
function modelMatches(option: string, candidate: string) {
  const left = normalizeModel(option)
  const right = normalizeModel(candidate)
  if (!left || !right) return false
  if (left === right) return true
  if (!right.includes('*')) return false
  const parts = right.split('*')
  if (!left.startsWith(parts[0])) return false
  let rest = left.slice(parts[0].length)
  for (const part of parts.slice(1, -1)) {
    const index = rest.indexOf(part)
    if (index < 0) return false
    rest = rest.slice(index + part.length)
  }
  return rest.endsWith(parts[parts.length - 1])
}
function resolveModel(row: Row) {
  const options = modelOptions(row)
  const explicit = selectedModels.value[row.id]?.trim()
  if (explicit) return explicit
  const common = modelId.value.trim()
  if (common) {
    const matched = options.find(model => modelMatches(model.id, common))
    if (matched) return matched.id
  }
  for (const candidate of groupModelCandidates.value) {
    const matched = options.find(model => modelMatches(model.id, candidate))
    if (matched) return matched.id
  }
  if (!common && !groupModelCandidates.value.length) return options[0]?.id || ''
  return ''
}
function resolvedAccountModels(accountIds: number[]) {
  const result: Record<string, string> = {}
  for (const row of rows.value.filter(row => accountIds.includes(row.id))) {
    result[String(row.id)] = resolveModel(row)
  }
  return result
}
function resolvedModelCandidates(accountIds: number[]) {
  const result: Record<string, string[]> = {}
  for (const row of rows.value.filter(row => accountIds.includes(row.id))) {
    const preferred = resolveModel(row)
    const alternatives = modelOptions(row).map(model => model.id).filter(model => !groupModelCandidates.value.length || groupModelCandidates.value.some(candidate => modelMatches(model, candidate)))
    result[String(row.id)] = [...new Set([preferred, ...alternatives].filter(Boolean))]
  }
  return result
}
function skipReason(item: HealthSweepItem) {
  const reasons: Record<string, string> = {
    not_schedulable: 'admin.accounts.healthSweep.skipReasons.notSchedulable',
    inactive: 'admin.accounts.healthSweep.skipReasons.inactive',
    status_disabled: 'admin.accounts.healthSweep.skipReasons.disabled',
    status_error: 'admin.accounts.healthSweep.skipReasons.error',
    no_compatible_model: 'admin.accounts.healthSweep.skipReasons.noCompatibleModel'
  }
  const category = item.error_category || ''
  return t(reasons[category] || category || 'admin.accounts.healthSweep.skipReasons.unknown')
}
function current(g: number) { return g === generation && props.show }
function stopPolling() { if (pollTimer) clearTimeout(pollTimer); pollTimer = null; pollAbort?.abort(); pollAbort = null }
function invalidate() { generation++; stopPolling(); listAbort?.abort(); listAbort = null; modelListAbort?.abort(); modelListAbort = null }
function remember() { if (props.groupId && detail.value) lastSweeps.set(props.groupId, { detail: detail.value, actions: { ...actions.value }, results: { ...results.value }, testingIds: [...testingIds.value] }) }
async function enableForNextSweep(row: Row) {
  if (!row.item || !canReenable(row) || enablingIds.value.includes(row.id)) return
  const g = generation
  enablingIds.value = [...enablingIds.value, row.id]
  errorMessage.value = ''
  try {
    if (row.item.snapshot_status === 'disabled' || row.item.error_category === 'status_disabled') {
      await updateAccount(row.id, { status: 'active' })
    }
    await setSchedulable(row.id, true)
    if (!current(g) || !detail.value) return
    delete results.value[row.id]
    detail.value.items = detail.value.items.filter(item => item.account_id !== row.id)
    detail.value.progress.completed = Math.max(0, detail.value.progress.completed - 1)
    detail.value.progress.total = Math.max(0, detail.value.progress.total - 1)
    detail.value.sweep.total = Math.max(0, detail.value.sweep.total - 1)
    detail.value.sweep.skipped_count = Math.max(0, detail.value.sweep.skipped_count - 1)
    selectedIds.value = selectedIds.value.filter(id => id !== row.id)
    remember()
    emit('changed')
    await loadAccounts(g)
    if (current(g)) await refreshAccountModels(row.id)
  } catch (error) {
    if (current(g)) errorMessage.value = message(error)
  } finally {
    if (current(g)) enablingIds.value = enablingIds.value.filter(id => id !== row.id)
  }
}
async function enableSelected() {
  const rowsToEnable = [...selectedReenableableRows.value]
  for (const row of rowsToEnable) await enableForNextSweep(row)
}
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
    await loadModelOptions(g)
  } catch (error) { if (current(g) && !controller.signal.aborted) accountsError.value = message(error) }
  finally { if (current(g) && listAbort === controller) loadingAccounts.value = false }
}
async function refreshAccountModels(accountId: number) {
  const g = generation
  const controller = new AbortController()
  accountModelLoading.value[accountId] = true
  delete accountModelErrors.value[accountId]
  try {
    const models = await getAvailableModels(accountId, { signal: controller.signal, includeBlocked: true })
    if (!current(g)) return
    accountModels.value[accountId] = models
    if (selectedModels.value[accountId] && !accountModels.value[accountId].some(model => model.id === selectedModels.value[accountId])) {
      delete selectedModels.value[accountId]
    }
  } catch (error) {
    if (current(g) && !controller.signal.aborted) accountModelErrors.value[accountId] = message(error)
  } finally {
    if (current(g)) accountModelLoading.value[accountId] = false
  }
}
async function loadModelOptions(g: number) {
  if (!current(g) || !props.groupId) return
  loadingModels.value = true
  groupModelCandidates.value = []
  accountModels.value = {}
  accountModelLoading.value = {}
  accountModelErrors.value = {}
  modelListAbort?.abort()
  const controller = new AbortController()
  modelListAbort = controller
  try {
    const group = await getGroupById(props.groupId)
    if (!current(g)) return
    groupModelCandidates.value = group.model_allowlist?.enabled ? group.model_allowlist.models || [] : []
    if (!current(g)) return
    for (let offset = 0; offset < accounts.value.length; offset += 5) {
      if (!current(g) || controller.signal.aborted) return
      const batch = accounts.value.slice(offset, offset + 5)
      await Promise.all(batch.map(async account => {
        accountModelLoading.value[account.id] = true
        try {
          const models = await getAvailableModels(account.id, { signal: controller.signal, includeBlocked: true })
          if (!current(g) || controller.signal.aborted) return
          accountModels.value[account.id] = models
          const selectedModel = selectedModels.value[account.id]
          if (selectedModel && !models.some(model => model.id === selectedModel)) delete selectedModels.value[account.id]
        } catch (error) {
          if (current(g) && !controller.signal.aborted) {
            accountModelErrors.value[account.id] = message(error)
            accountModels.value[account.id] = []
          }
        } finally {
          if (current(g)) accountModelLoading.value[account.id] = false
        }
      }))
    }
    persistModelPreferences()
  } catch (error) {
    if (current(g)) errorMessage.value = message(error)
  } finally {
    if (current(g)) loadingModels.value = false
  }
}
async function poll(sweepId: number, g: number) {
  if (!current(g)) return
  const controller = new AbortController()
  pollAbort = controller
  try {
    const response = await getHealthSweep(sweepId, { signal: controller.signal })
    if (!current(g) || controller.signal.aborted) return
    const next = { ...response, sweep: { ...response.sweep }, progress: { ...response.progress }, items: [...response.items] }
    pruneDeletedItems(next)
    detail.value = next
    for (const item of next.items) {
      results.value[item.account_id] = item
      if (item.probe_model && !selectedModels.value[item.account_id]) selectedModels.value[item.account_id] = item.probe_model
    }
    persistModelPreferences()
    remember()
    if (next.progress.running) pollTimer = setTimeout(() => void poll(sweepId, g), 1000)
  } catch (error) {
    if (!current(g) || controller.signal.aborted) return
    errorMessage.value = message(error)
    if (detail.value?.progress.running) pollTimer = setTimeout(() => void poll(sweepId, g), 3000)
  }
}
function pruneDeletedItems(next: HealthSweepDetail) {
  const deleted = new Set(Object.entries(actions.value).filter(([, action]) => action === 'delete').map(([id]) => Number(id)))
  if (!deleted.size) return
  const removed = next.items.filter(item => deleted.has(item.account_id))
  if (!removed.length) return
  next.items = next.items.filter(item => !deleted.has(item.account_id))
  next.progress.completed = Math.max(0, next.progress.completed - removed.length)
  next.progress.total = Math.max(0, next.progress.total - removed.length)
  next.sweep.total = Math.max(0, next.sweep.total - removed.length)
  next.sweep.failed_count = Math.max(0, next.sweep.failed_count - removed.filter(item => item.verdict === 'failed').length)
  next.sweep.slow_count = Math.max(0, next.sweep.slow_count - removed.filter(item => item.verdict === 'slow').length)
  next.sweep.healthy_count = Math.max(0, next.sweep.healthy_count - removed.filter(item => item.verdict === 'healthy').length)
  next.sweep.skipped_count = Math.max(0, next.sweep.skipped_count - removed.filter(item => item.verdict === 'skipped').length)
}
async function start(accountIds?: number[]) {
  const groupId = props.groupId
  if (!groupId || !canStart.value) return
  const ids = [...new Set(accountIds ?? rows.value.filter(canSelect).map(row => row.id))]
  if (!ids.length) return
  const g = generation
  const retainedResults = { ...results.value }, retainedActions = { ...actions.value }
  for (const id of ids) { delete retainedResults[id]; delete retainedActions[id] }
  starting.value = true
  errorMessage.value = ''; applyNotice.value = ''
  try {
    const sweep = await createHealthSweep({ group_id: groupId, account_ids: ids, concurrency: concurrency.value, slow_threshold_ms: Math.max(1, slowThresholdSeconds.value) * 1000, model_id: modelId.value || undefined, account_model_ids: resolvedAccountModels(ids), account_model_candidates: resolvedModelCandidates(ids) })
    const next = { sweep, progress: { total: sweep.total, completed: 0, running: sweep.status === 'pending' || sweep.status === 'running' }, items: [] }
    lastSweeps.set(groupId, { detail: next, actions: retainedActions, results: retainedResults, testingIds: ids })
    if (!current(g)) return
    stopPolling(); detail.value = next; results.value = retainedResults; testingIds.value = ids; selectedIds.value = []; actions.value = retainedActions; activeFilter.value = 'all'
    await poll(sweep.id, g)
  } catch (error) { if (current(g)) errorMessage.value = message(error) }
  finally { if (current(g)) starting.value = false }
}
async function assignPriorities() {
  if (busy.value || loadingAccounts.value || !priorityRows.value.length) return
  const ranked = [...priorityRows.value], g = generation
  applying.value = true; errorMessage.value = ''; applyNotice.value = ''
  let count = 0
  const failures: string[] = []
  try {
    for (const [index, row] of ranked.entries()) {
      if (!current(g)) return
      try {
        await updateAccount(row.id, { priority: index + 1 })
        if (!current(g)) return
        const account = accounts.value.find(account => account.id === row.id)
        if (account) account.priority = index + 1
        count++
      } catch (error) { failures.push(`${row.name} (#${row.id}): ${message(error)}`) }
    }
    if (current(g)) {
      applyNotice.value = t('admin.accounts.healthSweep.priorityDone', { count, failed: failures.length })
      if (failures.length) errorMessage.value = failures.join('\n')
    }
  } finally {
    if (count) emit('changed')
    if (current(g)) applying.value = false
  }
}
async function apply(action: HealthSweepAction) {
  if (!detail.value || busy.value || !selectedIds.value.length) return
  const sweepId = detail.value.sweep.id, g = generation
  applying.value = true; errorMessage.value = ''; applyNotice.value = ''
  let applied = 0, skipped = 0
  const deletedIds: number[] = []
  try {
    const groups = new Map<string, { sweepId: number; verdict: HealthSweepVerdict; ids: number[] }>()
    for (const row of selectedActionRows(action)) {
      const item = row.item!
      const key = `${item.sweep_id}:${item.verdict}`
      const group = groups.get(key) ?? { sweepId: item.sweep_id, verdict: item.verdict, ids: [] }
      group.ids.push(row.id); groups.set(key, group)
    }
    const previews = []
    for (const group of groups.values()) {
      const preview = await applyHealthSweep(group.sweepId, { verdict: group.verdict, action, account_ids: group.ids, dry_run: true })
      if (!current(g)) return
      previews.push({ ...group, preview })
    }
    const count = previews.reduce((sum, p) => sum + (p.preview.would_affect?.length ?? 0), 0)
    if (!count) { applyNotice.value = t('admin.accounts.healthSweep.nothingToApply'); return }
    if (!window.confirm(t(action === 'delete' ? 'admin.accounts.healthSweep.confirmDelete' : 'admin.accounts.healthSweep.confirmDisable', { count }))) return
    for (const p of previews) {
      if (!current(g)) return
      const wouldAffectCount = p.preview.would_affect?.length ?? 0
      if (!wouldAffectCount) { skipped += p.preview.skipped_ids?.length ?? 0; continue }
      const result = await applyHealthSweep(p.sweepId, { verdict: p.verdict, action, account_ids: p.ids, confirm_count: wouldAffectCount })
      if (!current(g)) return
      const appliedIDs = result.applied_ids || []
      applied += appliedIDs.length; skipped += result.skipped_ids?.length ?? 0
      for (const id of appliedIDs) actions.value[id] = action
      if (action === 'delete') {
        deletedIds.push(...appliedIDs)
        for (const id of appliedIDs) delete results.value[id]
      }
      selectedIds.value = selectedIds.value.filter(id => !appliedIDs.includes(id))
      remember()
      if (appliedIDs.length) emit('changed')
    }
    if (deletedIds.length && detail.value) {
      const deleted = new Set(deletedIds)
      const removedItems = detail.value.items.filter(item => deleted.has(item.account_id))
      detail.value.items = detail.value.items.filter(item => !deleted.has(item.account_id))
      detail.value.progress.completed = Math.max(0, detail.value.progress.completed - removedItems.length)
      detail.value.progress.total = Math.max(0, detail.value.progress.total - removedItems.length)
      detail.value.sweep.total = Math.max(0, detail.value.sweep.total - removedItems.length)
      detail.value.sweep.failed_count = Math.max(0, detail.value.sweep.failed_count - removedItems.filter(item => item.verdict === 'failed').length)
      detail.value.sweep.slow_count = Math.max(0, detail.value.sweep.slow_count - removedItems.filter(item => item.verdict === 'slow').length)
      detail.value.sweep.healthy_count = Math.max(0, detail.value.sweep.healthy_count - removedItems.filter(item => item.verdict === 'healthy').length)
      detail.value.sweep.skipped_count = Math.max(0, detail.value.sweep.skipped_count - removedItems.filter(item => item.verdict === 'skipped').length)
      await loadAccounts(g)
    }
    applyNotice.value = t('admin.accounts.healthSweep.applyDone', { count: applied, skipped })
    await poll(sweepId, g)
  } catch (error) {
    if (current(g)) { errorMessage.value = message(error); if (applied) applyNotice.value = t('admin.accounts.healthSweep.applyDone', { count: applied, skipped }) }
  } finally { if (current(g)) applying.value = false }
}
function handleClose() { if (applying.value) return; remember(); invalidate(); emit('close') }
watch(() => [props.show, props.groupId] as const, ([show, groupId]) => {
  invalidate(); accounts.value = []; detail.value = null; selectedIds.value = []; actions.value = {}; enablingIds.value = []; errorMessage.value = ''; applyNotice.value = ''; accountsError.value = ''; loadingAccounts.value = false; loadingModels.value = false; accountModels.value = {}; accountModelLoading.value = {}; accountModelErrors.value = {}; selectedModels.value = {}; groupModelCandidates.value = []; modelId.value = ''; starting.value = false; applying.value = false; activeFilter.value = 'all'
  if (!show || !groupId) return
  results.value = {}; testingIds.value = []; latencySort.value = 'asc'
  restoreModelPreferences(groupId)
  const saved = lastSweeps.get(groupId)
  if (saved) { detail.value = saved.detail; actions.value = { ...saved.actions }; results.value = { ...saved.results }; testingIds.value = [...saved.testingIds]; void poll(saved.detail.sweep.id, generation) }
  void loadAccounts(generation)
}, { immediate: true })
onUnmounted(invalidate)
</script>
