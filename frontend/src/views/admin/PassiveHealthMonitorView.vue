<template>
  <AppLayout>
    <div class="space-y-6 p-4 sm:p-6">
      <div class="flex flex-wrap items-start justify-between gap-3">
        <div>
          <h1 class="text-xl font-semibold text-gray-900 dark:text-white">{{ t('admin.accounts.healthMonitor.passiveTitle') }}</h1>
          <p class="mt-2 text-sm text-gray-500 dark:text-dark-300">{{ t('admin.accounts.healthMonitor.passiveRecordsHint') }}</p>
        </div>
        <button class="btn btn-secondary" :disabled="loading" @click="load()">{{ t('common.refresh') }}</button>
      </div>
      <p v-if="error" role="alert" class="rounded-xl bg-red-50 p-3 text-sm text-red-700 dark:bg-red-900/20 dark:text-red-300">{{ error }}</p>
      <p v-if="notice" role="status" class="text-sm text-emerald-600">{{ notice }}</p>
      <form v-if="draft" class="card space-y-4 p-5" @submit.prevent="save">
        <label class="flex items-center gap-3 font-medium text-gray-900 dark:text-white">
          <input v-model="draft.config.enabled" data-testid="passive-enabled" type="checkbox" :disabled="saving" />
          {{ t('admin.accounts.healthMonitor.passiveEnabled') }}
        </label>
        <p class="text-sm text-gray-500">{{ t('admin.accounts.healthMonitor.passiveIndependentHint') }}</p>
        <details>
          <summary class="cursor-pointer text-sm font-medium">{{ t('admin.accounts.healthMonitor.advancedSettings') }}</summary>
          <div class="mt-4 grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
            <label v-for="field in fields" :key="field.key" class="text-sm">
              {{ t(`admin.accounts.healthMonitor.${field.label}`) }}
              <input v-model.number="draft.config[field.key]" :data-testid="`passive-${field.key}`" class="input mt-1 w-full" type="number" :min="field.min" :max="field.max" :step="field.step || 1" required :disabled="saving" />
            </label>
          </div>
          <p class="mt-3 text-xs text-gray-500">{{ t('admin.accounts.healthMonitor.passiveHint') }}</p>
        </details>
        <details>
          <summary class="cursor-pointer text-sm font-medium">{{ t('admin.accounts.healthMonitor.notificationSettings') }}</summary>
          <div class="mt-4 space-y-4">
            <label class="block max-w-md text-sm">{{ t('admin.accounts.healthMonitor.recipient') }}<input v-model.trim="draft.recipient" class="input mt-1 w-full" type="email" required :disabled="saving" /></label>
            <p class="text-xs text-gray-500">{{ t('admin.accounts.healthMonitor.notificationGroupsHint') }}</p>
            <div class="flex gap-2">
              <button type="button" class="btn btn-secondary" :disabled="saving" @click="draft.notification_group_ids = groups.map(g => g.id)">{{ t('admin.accounts.healthMonitor.selectAllGroups') }}</button>
              <button type="button" class="btn btn-secondary" :disabled="saving" @click="draft.notification_group_ids = []">{{ t('admin.accounts.healthMonitor.clearGroups') }}</button>
            </div>
            <div class="grid max-h-48 gap-2 overflow-y-auto sm:grid-cols-2 xl:grid-cols-3">
              <label v-for="group in groups" :key="group.id" class="flex items-center gap-2 text-sm"><input v-model="draft.notification_group_ids" type="checkbox" :value="group.id" :disabled="saving" />{{ group.name }}</label>
            </div>
            <label class="block text-sm">{{ t('admin.accounts.healthMonitor.emailSubject') }}<input v-model="emailSubject" class="input mt-1 w-full" maxlength="200" /></label>
            <label class="block text-sm">{{ t('admin.accounts.healthMonitor.emailBody') }}<textarea v-model="emailBody" class="input mt-1 w-full" rows="2" maxlength="20000" /></label>
            <button type="button" class="btn btn-secondary" :disabled="sendingEmail || !emailSubject.trim() || !emailBody.trim()" @click="testEmail">{{ t('admin.accounts.healthMonitor.sendTestEmail') }}</button>
          </div>
        </details>
        <button data-testid="passive-save" type="submit" class="btn btn-primary" :disabled="saving">{{ t('common.save') }}</button>
      </form>
      <HealthEmailRecords :refresh-key="emailRefreshKey" />
      <section class="card space-y-4 p-5">
        <div class="flex flex-wrap gap-2">
          <button v-for="tab in (['events', 'samples'] as const)" :key="tab" :data-testid="`passive-tab-${tab}`" class="btn" :class="kind === tab ? 'btn-primary' : 'btn-secondary'" @click="changeKind(tab)">{{ t(`admin.accounts.healthMonitor.recordKinds.${tab}`) }}</button>
        </div>
        <form class="flex flex-wrap items-end gap-3" @submit.prevent="search">
          <label class="text-sm">{{ t('admin.accounts.healthMonitor.recordGroup') }}<select v-model.number="groupId" class="input mt-1 block"><option :value="0">{{ t('admin.accounts.healthMonitor.allGroups') }}</option><option v-for="group in groups" :key="group.id" :value="group.id">{{ group.name }}</option></select></label>
          <label class="text-sm">{{ t('admin.accounts.healthMonitor.recordAccount') }}<input v-model.number="accountId" type="number" min="1" class="input mt-1 block w-32" /></label>
          <label class="text-sm">{{ t('admin.accounts.healthMonitor.recordModel') }}<input v-model.trim="model" class="input mt-1 block w-44" /></label>
          <label class="text-sm">{{ t('admin.accounts.healthMonitor.recordEvent') }}<select v-model="event" class="input mt-1 block"><option value="">{{ t('admin.accounts.healthMonitor.allEvents') }}</option><option v-for="value in eventOptions" :key="value" :value="value">{{ t(`admin.accounts.healthMonitor.passiveEvents.${value}`) }}</option></select></label>
          <label class="text-sm">{{ t('admin.accounts.healthMonitor.recordStart') }}<input v-model="startDate" class="input mt-1 block" type="date" required /></label>
          <label class="text-sm">{{ t('admin.accounts.healthMonitor.recordEnd') }}<input v-model="endDate" class="input mt-1 block" type="date" required /></label>
          <button class="btn btn-primary" type="submit" :disabled="loading">{{ t('common.search') }}</button>
        </form>
        <div class="overflow-x-auto">
          <table class="min-w-full text-sm">
            <thead><tr class="border-b border-gray-200 text-left text-gray-500 dark:border-dark-700"><th v-for="column in columns" :key="column" class="whitespace-nowrap px-3 py-3">{{ t(`admin.accounts.healthMonitor.${column}`) }}</th></tr></thead>
            <tbody>
              <tr v-for="record in result?.items || []" :key="record.id" class="border-b border-gray-100 dark:border-dark-700">
                <td class="whitespace-nowrap px-3 py-3">{{ date(record.created_at) }}</td>
                <td class="px-3 py-3">{{ record.account_name || '—' }} #{{ record.account_id }}</td>
                <td class="min-w-32 px-3 py-3">{{ record.group_names || '—' }}</td>
                <td class="px-3 py-3">{{ record.model || '—' }}</td>
                <td class="whitespace-nowrap px-3 py-3" :class="['normal', 'auto_restored', 'streak_reset'].includes(record.event) ? 'text-emerald-600' : 'text-amber-600'">{{ t(`admin.accounts.healthMonitor.passiveEvents.${record.event}`) }}</td>
                <td class="whitespace-nowrap px-3 py-3 tabular-nums">{{ record.ttft_ms }} / {{ record.threshold_ms }} ms</td>
                <td class="px-3 py-3 tabular-nums">{{ record.breach_streak }}</td>
                <td class="min-w-64 px-3 py-3">{{ record.detail || '—' }}<span v-if="record.breach_ratio"> · {{ (record.breach_ratio * 100).toFixed(1) }}%</span></td>
              </tr>
              <tr v-if="!result?.items.length"><td :colspan="columns.length" class="p-8 text-center text-gray-500">{{ t(loading ? 'common.loading' : 'admin.accounts.healthMonitor.noPassiveRecords') }}</td></tr>
            </tbody>
          </table>
        </div>
        <div class="flex items-center justify-between text-sm text-gray-500">
          <span>{{ t('admin.accounts.healthMonitor.recordTotal', { total: result?.total || 0 }) }} · {{ page }} / {{ pageCount }}</span>
          <div class="flex gap-2"><button class="btn btn-secondary" :disabled="loading || page <= 1" @click="page--; load()">{{ t('admin.accounts.healthMonitor.previousPage') }}</button><button class="btn btn-secondary" :disabled="loading || page >= pageCount" @click="page++; load()">{{ t('admin.accounts.healthMonitor.nextPage') }}</button></div>
        </div>
      </section>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import HealthEmailRecords from '@/components/health/HealthEmailRecords.vue'
import { poolError } from '@/utils/accountPool'
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import { getAll } from '@/api/admin/groups'
import { configurePassiveHealthMonitor, getPassiveHealthRecords, sendHealthMonitorTestEmail, type PassiveHealthConfig, type PassiveHealthRecords } from '@/api/admin/healthMonitor'

const { t, locale } = useI18n()
const result = ref<PassiveHealthRecords | null>(null)
const draft = ref<{ config: PassiveHealthConfig; recipient: string; notification_group_ids: number[] } | null>(null)
const groups = ref<{ id: number; name: string }[]>([])
const kind = ref<'events' | 'samples'>('events'), event = ref(''), model = ref('')
const groupId = ref(0), accountId = ref<number | ''>(''), page = ref(1)
const loading = ref(false), saving = ref(false), error = ref(''), notice = ref(''), sendingEmail = ref(false)
const emailRefreshKey = ref(0)
const emailSubject = ref(t('admin.accounts.healthMonitor.defaultEmailSubject')), emailBody = ref(t('admin.accounts.healthMonitor.defaultEmailBody'))
const formatDate = (value: Date) => `${value.getFullYear()}-${String(value.getMonth() + 1).padStart(2, '0')}-${String(value.getDate()).padStart(2, '0')}`
const today = new Date(), firstDay = new Date(today)
firstDay.setDate(firstDay.getDate() - 6)
const startDate = ref(formatDate(firstDay)), endDate = ref(formatDate(today))
const eventOptions = computed(() => kind.value === 'samples' ? ['normal', 'breach'] : ['auto_disabled', 'auto_restored', 'protected_skip', 'streak_reset'])
const pageCount = computed(() => Math.max(1, Math.ceil((result.value?.total || 0) / 20)))
const columns = ['recordTime', 'recordAccount', 'recordGroup', 'recordModel', 'recordEvent', 'recordTTFT', 'recordStreak', 'recordDetail']
const fields: { key: Exclude<keyof PassiveHealthConfig, 'enabled'>; label: string; min: number; max: number; step?: number }[] = [
  { key: 'min_floor_ms', label: 'passiveFloor', min: 1000, max: 600000 },
  { key: 'hard_ceiling_ms', label: 'passiveHardCeiling', min: 1000, max: 900000 },
  { key: 'breach_streak', label: 'passiveStreak', min: 1, max: 10 },
  { key: 'baseline_factor', label: 'passiveFactor', min: 1, max: 20, step: 0.5 },
  { key: 'global_protect_ratio', label: 'passiveProtectRatio', min: 0.05, max: 1, step: 0.05 },
  { key: 'auto_restore_minutes', label: 'passiveRestore', min: 1, max: 1440 }
]
const controller = new AbortController()
let timer: ReturnType<typeof setInterval> | undefined
let reloadPending = false
const message = poolError
const date = (value: string) => new Date(value).toLocaleString(locale.value)
async function load() {
  if (loading.value) { reloadPending = true; return }
  loading.value = true
  try {
    const start = new Date(`${startDate.value}T00:00:00`), end = new Date(`${endDate.value}T00:00:00`)
    end.setDate(end.getDate() + 1)
    if (!Number.isFinite(start.getTime()) || !Number.isFinite(end.getTime()) || start >= end) throw new Error(t('admin.accounts.healthMonitor.paidHistoryInvalidRange'))
    result.value = await getPassiveHealthRecords({ kind: kind.value, page: page.value, page_size: 20, group_id: groupId.value || undefined, account_id: accountId.value || undefined, model: model.value || undefined, event: event.value || undefined, start_time: start.toISOString(), end_time: end.toISOString() }, controller.signal)
    if (!draft.value) draft.value = { config: { ...result.value.config }, recipient: result.value.recipient, notification_group_ids: [...result.value.notification_group_ids] }
    error.value = ''
  } catch (err) { if (!controller.signal.aborted) error.value = message(err) }
  finally { loading.value = false; if (reloadPending && !controller.signal.aborted) { reloadPending = false; void load() } }
}
function search() { page.value = 1; void load() }
function changeKind(value: 'events' | 'samples') { kind.value = value; event.value = ''; search() }
async function save() {
  if (!draft.value || saving.value) return
  saving.value = true; notice.value = ''
  try {
    const view = await configurePassiveHealthMonitor(draft.value)
    draft.value = { config: { ...view.config.passive! }, recipient: view.config.recipient, notification_group_ids: [...view.config.notification_group_ids] }
    notice.value = t('admin.accounts.healthMonitor.saved'); await load()
  } catch (err) { error.value = message(err) }
  finally { saving.value = false }
}
async function testEmail() {
  if (!draft.value || sendingEmail.value) return
  sendingEmail.value = true; notice.value = ''; error.value = ''
  try { await sendHealthMonitorTestEmail({ recipient: draft.value.recipient, subject: emailSubject.value, body: emailBody.value }); notice.value = t('admin.accounts.healthMonitor.emailSent') }
  catch (err) { error.value = message(err) }
  finally { sendingEmail.value = false; emailRefreshKey.value++ }
}
onMounted(() => {
  void load()
  void getAll().then(value => { groups.value = value }).catch(err => { error.value = message(err) })
  timer = setInterval(() => { void load() }, 15000)
})
onUnmounted(() => { controller.abort(); if (timer) clearInterval(timer) })
</script>
