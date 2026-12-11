<template>
  <AppLayout>
    <div class="space-y-6">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 class="text-xl font-semibold text-gray-900 dark:text-white">
            {{ t('admin.accountUsage.title') }}
          </h1>
          <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">
            {{ t('admin.accountUsage.description') }}
          </p>
        </div>
        <button
          class="btn btn-secondary"
          :disabled="loading || !rows.length"
          @click="exportExcel"
        >
          <Icon name="download" size="sm" class="mr-1.5" />
          {{ exporting ? t('admin.accountUsage.exporting') : t('admin.accountUsage.exportExcel') }}
        </button>
      </div>

      <div class="card p-4">
        <div class="flex flex-wrap items-end gap-4">
          <div v-if="authStore.isAdmin" class="w-72">
            <label class="mb-1 block text-sm font-medium text-gray-700 dark:text-gray-300">
              {{ t('admin.accountUsage.accountEmail') }}
            </label>
            <Select
              v-model="selectedUserId"
              :options="accountOptions"
              remote
              searchable
              clearable
              :loading="searchingUsers"
              :placeholder="t('admin.accountUsage.accountEmailPlaceholder')"
              :search-placeholder="t('admin.accountUsage.accountEmailPlaceholder')"
              @search="searchAccounts"
              @change="onAccountChange"
            />
          </div>

          <div>
            <label class="mb-1 block text-sm font-medium text-gray-700 dark:text-gray-300">
              {{ t('admin.accountUsage.dateRange') }}
            </label>
            <DateRangePicker v-model:start-date="startDate" v-model:end-date="endDate" @change="loadDetail" />
          </div>

          <div class="w-56">
            <label class="mb-1 block text-sm font-medium text-gray-700 dark:text-gray-300">
              {{ t('admin.accountUsage.apiKeyFilter') }}
            </label>
            <Select
              v-model="selectedApiKeyId"
              :options="apiKeyOptions"
              clearable
              :loading="loadingKeys"
              :placeholder="t('admin.accountUsage.allApiKeys')"
              @change="loadDetail"
            />
          </div>

          <div class="w-56">
            <label class="mb-1 block text-sm font-medium text-gray-700 dark:text-gray-300">
              {{ t('admin.accountUsage.modelFilter') }}
            </label>
            <Select v-model="modelFilter" data-testid="account-usage-model" :options="modelOptions" searchable clearable :placeholder="t('admin.accountUsage.modelPlaceholder')" @change="loadDetail" />
          </div>

          <button class="btn btn-primary" :disabled="loading || !selectedUserId" @click="loadDetail">
            <Icon name="search" size="sm" class="mr-1.5" :class="{ 'animate-spin': loading }" />
            {{ loading ? t('admin.accountUsage.loading') : t('admin.accountUsage.query') }}
          </button>
        </div>
      </div>

      <div class="grid grid-cols-2 gap-4 lg:grid-cols-4">
        <div class="card p-4">
          <p class="text-xs font-medium text-gray-500">{{ t('admin.accountUsage.requests') }}</p>
          <p class="mt-1 text-xl font-bold">{{ formatInt(summary.total_requests) }}</p>
        </div>
        <div class="card p-4">
          <p class="text-xs font-medium text-gray-500">{{ t('admin.accountUsage.totalTokens') }}</p>
          <p class="mt-1 text-xl font-bold">{{ formatInt(summary.total_tokens) }}</p>
          <p class="mt-1 text-xs text-gray-400">
            {{ t('admin.accountUsage.inputTokens') }} {{ formatInt(summary.total_input_tokens) }} /
            {{ t('admin.accountUsage.outputTokens') }} {{ formatInt(summary.total_output_tokens) }} /
            {{ t('admin.accountUsage.cacheTokens') }} {{ formatInt(summary.total_cache_creation_tokens + summary.total_cache_read_tokens) }}
          </p>
        </div>
        <div class="card p-4">
          <p class="text-xs font-medium text-gray-500">{{ t('admin.accountUsage.actualCost') }}</p>
          <p class="mt-1 text-xl font-bold text-green-600">${{ formatMoney(summary.total_actual_cost) }}</p>
          <p class="mt-1 text-xs text-gray-400">
            {{ t('admin.accountUsage.standardCost') }} ${{ formatMoney(summary.total_cost) }}
            <span v-if="authStore.isAdmin"> · {{ t('admin.accountUsage.accountCost') }} ${{ formatMoney(summary.total_account_cost) }}</span>
          </p>
        </div>
        <div class="card p-4">
          <p class="text-xs font-medium text-gray-500">{{ t('admin.accountUsage.dimensions') }}</p>
          <p class="mt-1 text-xl font-bold">
            {{ summary.api_key_count }} {{ t('admin.accountUsage.apiKey') }} / {{ summary.model_count }} {{ t('admin.accountUsage.model') }}
          </p>
          <p class="mt-1 text-xs text-gray-400">
            {{ t('admin.accountUsage.rows', { count: rows.length }) }}
          </p>
        </div>
      </div>

      <div class="card overflow-hidden">
        <div class="overflow-x-auto">
          <table class="min-w-full divide-y divide-gray-200 text-sm dark:divide-dark-700">
            <thead class="bg-gray-50 dark:bg-dark-800">
              <tr>
                <th v-for="col in columns" :key="col.key" class="whitespace-nowrap px-3 py-2 text-left font-medium text-gray-600 dark:text-gray-300">
                  {{ col.label }}
                </th>
              </tr>
            </thead>
            <tbody class="divide-y divide-gray-100 dark:divide-dark-700">
              <tr v-if="loading">
                <td :colspan="columns.length" class="px-3 py-10 text-center text-gray-500">
                  {{ t('admin.accountUsage.loading') }}
                </td>
              </tr>
              <tr v-else-if="!rows.length">
                <td :colspan="columns.length" class="px-3 py-10 text-center text-gray-500">
                  {{ t('admin.accountUsage.noData') }}
                </td>
              </tr>
              <template v-else>
                <tr
                  v-for="row in rows"
                  :key="`${row.date}-${row.api_key_id}-${row.model}`"
                  class="hover:bg-gray-50 dark:hover:bg-dark-800/50"
                >
                <td class="whitespace-nowrap px-3 py-2 tabular-nums">{{ row.date }}</td>
                <td class="whitespace-nowrap px-3 py-2">
                  <div class="font-medium text-gray-900 dark:text-white">{{ row.email || row.username || `#${row.user_id}` }}</div>
                  <div v-if="row.email && row.username" class="text-xs text-gray-400">{{ row.username }}</div>
                </td>
                <td class="max-w-48 truncate px-3 py-2" :title="row.api_key_name">
                  {{ row.api_key_name || `#${row.api_key_id}` }}
                </td>
                <td class="max-w-56 truncate px-3 py-2" :title="row.model">{{ row.model }}</td>
                <td class="whitespace-nowrap px-3 py-2 text-right tabular-nums">{{ formatInt(row.requests) }}</td>
                <td class="whitespace-nowrap px-3 py-2 text-right tabular-nums">{{ formatInt(row.input_tokens) }}</td>
                <td class="whitespace-nowrap px-3 py-2 text-right tabular-nums">{{ formatInt(row.output_tokens) }}</td>
                <td class="whitespace-nowrap px-3 py-2 text-right tabular-nums">{{ formatInt(row.cache_creation_tokens) }}</td>
                <td class="whitespace-nowrap px-3 py-2 text-right tabular-nums">{{ formatInt(row.cache_read_tokens) }}</td>
                <td class="whitespace-nowrap px-3 py-2 text-right font-medium tabular-nums">{{ formatInt(row.total_tokens) }}</td>
                <td class="whitespace-nowrap px-3 py-2 text-right tabular-nums">${{ formatMoney(row.total_cost) }}</td>
                <td class="whitespace-nowrap px-3 py-2 text-right font-medium tabular-nums text-green-600">${{ formatMoney(row.actual_cost) }}</td>
                <td v-if="authStore.isAdmin" class="whitespace-nowrap px-3 py-2 text-right tabular-nums">${{ formatMoney(row.account_cost) }}</td>
                </tr>
              </template>
            </tbody>
          </table>
        </div>
      </div>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { saveAs } from 'file-saver'
import AppLayout from '@/components/layout/AppLayout.vue'
import Select from '@/components/common/Select.vue'
import DateRangePicker from '@/components/common/DateRangePicker.vue'
import Icon from '@/components/icons/Icon.vue'
import { adminUsageAPI } from '@/api/admin/usage'
import type { SimpleUser } from '@/api/admin/usage'
import { getAccountUsageDetail } from '@/api/admin/accountUsage'
import type { AccountUsageDetailResponse, AccountUsageDetailRow } from '@/api/admin/accountUsage'
import { useAppStore } from '@/stores/app'
import { useAuthStore } from '@/stores/auth'

const DEFAULT_EMAIL = 'hry@163.com'

const { t } = useI18n()
const appStore = useAppStore()
const authStore = useAuthStore()

const selectedUserId = ref<number | null>(null)
const selectedApiKeyId = ref<number | null>(null)
const accountOptions = ref<Array<{ value: number; label: string }>>([])
const apiKeyOptions = ref<Array<{ value: number; label: string }>>([])
const searchingUsers = ref(false)
const loadingKeys = ref(false)
const loading = ref(false)
const exporting = ref(false)
const modelFilter = ref<string | null>('')
const modelOptions = ref<Array<{ value: string; label: string }>>([])
let loadVersion = 0
const rows = ref<AccountUsageDetailRow[]>([])
const summary = ref<AccountUsageDetailResponse['summary']>(emptySummary())

const today = new Date()
const initialEnd = formatDateInput(today)
const initialStartDate = new Date(today)
initialStartDate.setDate(initialStartDate.getDate() - 29)
const startDate = ref(formatDateInput(initialStartDate))
const endDate = ref(initialEnd)

const columns = computed(() => [
  { key: 'date', label: t('admin.accountUsage.date') },
  { key: 'account', label: t('admin.accountUsage.account') },
  { key: 'api_key', label: t('admin.accountUsage.apiKey') },
  { key: 'model', label: t('admin.accountUsage.model') },
  { key: 'requests', label: t('admin.accountUsage.requests') },
  { key: 'input_tokens', label: t('admin.accountUsage.inputTokens') },
  { key: 'output_tokens', label: t('admin.accountUsage.outputTokens') },
  { key: 'cache_creation_tokens', label: t('admin.accountUsage.cacheCreationShort') },
  { key: 'cache_read_tokens', label: t('admin.accountUsage.cacheReadShort') },
  { key: 'total_tokens', label: t('admin.accountUsage.totalTokens') },
  { key: 'total_cost', label: t('admin.accountUsage.standardCost') },
  { key: 'actual_cost', label: t('admin.accountUsage.actualCost') },
  ...(authStore.isAdmin ? [{ key: 'account_cost', label: t('admin.accountUsage.accountCost') }] : [])
])

function emptySummary(): AccountUsageDetailResponse['summary'] {
  return {
    total_requests: 0,
    total_input_tokens: 0,
    total_output_tokens: 0,
    total_cache_creation_tokens: 0,
    total_cache_read_tokens: 0,
    total_tokens: 0,
    total_cost: 0,
    total_actual_cost: 0,
    total_account_cost: 0,
    user_count: 0,
    api_key_count: 0,
    model_count: 0
  }
}

function formatDateInput(date: Date): string {
  const year = date.getFullYear()
  const month = String(date.getMonth() + 1).padStart(2, '0')
  const day = String(date.getDate()).padStart(2, '0')
  return `${year}-${month}-${day}`
}

function formatInt(value: number | undefined | null): string {
  return (value ?? 0).toLocaleString()
}

function formatMoney(value: number | undefined | null): string {
  return (value ?? 0).toFixed(4)
}

async function searchAccounts(keyword: string) {
  if (!keyword.trim()) {
    accountOptions.value = []
    return
  }
  searchingUsers.value = true
  try {
    const users = await adminUsageAPI.searchUsers(keyword.trim())
    accountOptions.value = users.map((user: SimpleUser) => ({
      value: user.id,
      label: user.deleted ? `${user.email} (${t('admin.accountUsage.deleted')})` : user.email
    }))
  } catch {
    appStore.showError(t('admin.accountUsage.loadFailed'))
  } finally {
    searchingUsers.value = false
  }
}

async function onAccountChange(value: string | number | boolean | null) {
  loadVersion++
  const userId = typeof value === 'number' ? value : Number(value)
  selectedUserId.value = Number.isFinite(userId) && userId > 0 ? userId : null
  selectedApiKeyId.value = null
  apiKeyOptions.value = []
  modelFilter.value = ''
  modelOptions.value = []
  if (!selectedUserId.value) {
    loading.value = false
    rows.value = []
    summary.value = emptySummary()
    return
  }
  await loadKeys()
  await loadDetail()
}

async function loadKeys() {
  if (!selectedUserId.value) {
    apiKeyOptions.value = []
    return
  }
  loadingKeys.value = true
  try {
    const keys = await adminUsageAPI.searchApiKeys(selectedUserId.value)
    apiKeyOptions.value = keys.map((key) => ({ value: key.id, label: key.name }))
  } catch {
    apiKeyOptions.value = []
  } finally {
    loadingKeys.value = false
  }
}

async function loadDetail() {
  if (!selectedUserId.value) {
    return
  }
  loading.value = true
  const version = ++loadVersion
  try {
    const detail = await getAccountUsageDetail({
      user_id: selectedUserId.value,
      api_key_id: selectedApiKeyId.value || undefined,
      model: modelFilter.value?.trim() || undefined,
      start_date: startDate.value,
      end_date: endDate.value,
      timezone: Intl.DateTimeFormat().resolvedOptions().timeZone
    }, !authStore.isAdmin)
    if (version !== loadVersion) return
    modelOptions.value = (detail.models || []).map(value => ({ value, label: value }))
    if (!authStore.isAdmin) apiKeyOptions.value = detail.api_keys || []
    rows.value = detail.rows ?? []
    summary.value = detail.summary ?? emptySummary()
  } catch {
    if (version !== loadVersion) return
    rows.value = []
    summary.value = emptySummary()
    appStore.showError(t('admin.accountUsage.loadFailed'))
  } finally {
    if (version === loadVersion) loading.value = false
  }
}

async function exportExcel() {
  if (!rows.value.length) {
    return
  }
  exporting.value = true
  try {
    const XLSX = await import('xlsx')
    const header = columns.value.map((col) => col.label)
    const body = rows.value.map((row) => [
      row.date,
      row.email || row.username || `#${row.user_id}`,
      row.api_key_name || `#${row.api_key_id}`,
      row.model,
      row.requests,
      row.input_tokens,
      row.output_tokens,
      row.cache_creation_tokens,
      row.cache_read_tokens,
      row.total_tokens,
      Number(row.total_cost.toFixed(10)),
      Number(row.actual_cost.toFixed(10)),
      ...(authStore.isAdmin ? [Number(row.account_cost.toFixed(10))] : [])
    ])
    const worksheet = XLSX.utils.aoa_to_sheet([header, ...body])
    worksheet['!cols'] = [
      { wch: 12 }, { wch: 28 }, { wch: 24 }, { wch: 28 },
      { wch: 10 }, { wch: 14 }, { wch: 14 }, { wch: 14 },
      { wch: 14 }, { wch: 14 }, { wch: 12 }, { wch: 12 }, { wch: 12 }
    ]
    const workbook = XLSX.utils.book_new()
    XLSX.utils.book_append_sheet(workbook, worksheet, 'account-usage')
    const buffer = XLSX.write(workbook, { bookType: 'xlsx', type: 'array' })
    const accountLabel = accountOptions.value.find((option) => option.value === selectedUserId.value)?.label || `user-${selectedUserId.value}`
    saveAs(
      new Blob([buffer], { type: 'application/octet-stream' }),
      `account_usage_${accountLabel.replace(/[^\w.@-]+/g, '_')}_${startDate.value}_${endDate.value}.xlsx`
    )
    appStore.showSuccess(t('admin.accountUsage.exported'))
  } catch {
    appStore.showError(t('admin.accountUsage.exportFailed'))
  } finally {
    exporting.value = false
  }
}

onMounted(async () => {
  if (!authStore.isAdmin) {
    selectedUserId.value = authStore.user?.id || null
    accountOptions.value = [{ value: selectedUserId.value!, label: authStore.user?.email || '' }]
    await loadDetail()
    return
  }
  await searchAccounts(DEFAULT_EMAIL)
  const exact = accountOptions.value.find(
    (option) => option.label.toLowerCase() === DEFAULT_EMAIL
  )
  if (exact) {
    selectedUserId.value = exact.value
    await loadKeys()
    await loadDetail()
  }
})
</script>
