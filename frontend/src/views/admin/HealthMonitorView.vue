<template>
  <AppLayout>
    <div class="space-y-6 p-4 sm:p-6">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 class="text-xl font-semibold text-gray-900 dark:text-white">{{ t('admin.accounts.healthMonitor.title') }}</h1>
          <p class="mt-2 text-sm text-gray-600 dark:text-dark-300">{{ t('admin.accounts.healthMonitor.description') }}</p>
        </div>
        <div class="flex gap-2">
          <button class="btn btn-primary" :disabled="starting || view?.state.running || !view?.config.enabled" @click="run()">{{ t('admin.accounts.healthMonitor.runNow') }}</button>
          <button class="btn btn-secondary" :disabled="loading" @click="load()">{{ t('common.refresh') }}</button>
        </div>
      </div>
      <p v-if="error" role="alert" class="rounded-xl bg-red-50 p-3 text-red-700 dark:bg-red-900/20 dark:text-red-300">{{ error }}</p>
      <p v-if="notice" role="status" class="rounded-xl bg-emerald-50 p-3 text-emerald-700 dark:bg-emerald-900/20 dark:text-emerald-300">{{ notice }}</p>
      <details v-if="draft" class="rounded-2xl border border-gray-200 bg-white dark:border-dark-700 dark:bg-dark-800">
        <summary class="cursor-pointer p-5 font-medium text-gray-900 dark:text-white">{{ t('admin.accounts.healthMonitor.settings') }} <span class="ml-2 text-xs font-normal text-gray-500">{{ draft.enabled ? t('admin.accounts.healthMonitor.passiveOn') : t('admin.accounts.healthMonitor.passiveOff') }}</span></summary>
      <form class="space-y-4 border-t border-gray-100 p-5 dark:border-dark-700" @submit.prevent="save">
        <label class="flex items-center gap-3 font-medium text-gray-900 dark:text-white">
          <input v-model="draft.enabled" data-testid="monitor-enabled" type="checkbox" :disabled="saving" />
          {{ t('admin.accounts.healthMonitor.enabled') }}
        </label>
        <div class="grid gap-4 sm:grid-cols-2 xl:grid-cols-4">
          <label class="text-sm text-gray-700 dark:text-dark-200">{{ t('admin.accounts.healthMonitor.probeMode') }}<select v-model="draft.probe_mode" data-testid="monitor-probe-mode" class="input mt-1 w-full"><option value="free_first">{{ t('admin.accounts.healthMonitor.freeFirst') }}</option><option value="full">{{ t('admin.accounts.healthMonitor.fullMode') }}</option></select></label>
          <label class="text-sm text-gray-700 dark:text-dark-200">{{ t('admin.accounts.healthMonitor.dailyBudget') }}<input v-model.number="draft.daily_budget_limit" data-testid="monitor-daily-budget" class="input mt-1 w-full" type="number" min="0" max="1000" step="0.01" required /></label>
          <label class="text-sm text-gray-700 dark:text-dark-200">
            {{ t('admin.accounts.healthMonitor.concurrency') }}
            <input v-model.number="draft.concurrency" class="input mt-1 w-full" type="number" min="1" max="20" required />
          </label>
          <label class="text-sm text-gray-700 dark:text-dark-200">
            {{ t('admin.accounts.healthMonitor.timeout') }}
            <input v-model.number="draft.timeout_seconds" class="input mt-1 w-full" type="number" min="5" max="120" required />
          </label>
          <label class="text-sm text-gray-700 dark:text-dark-200">
            {{ t('admin.accounts.healthMonitor.recipient') }}
            <input v-model.trim="draft.recipient" data-testid="monitor-recipient" class="input mt-1 w-full" type="email" required />
          </label>
          <label class="text-sm text-gray-700 dark:text-dark-200">
            {{ t('admin.accounts.healthMonitor.passiveFloor') }}
            <input v-model.number="draft.passive.min_floor_ms" data-testid="monitor-passive-floor" class="input mt-1 w-full" type="number" min="1000" max="600000" required />
          </label>
          <label class="text-sm text-gray-700 dark:text-dark-200">
            {{ t('admin.accounts.healthMonitor.passiveHardCeiling') }}
            <input v-model.number="draft.passive.hard_ceiling_ms" data-testid="monitor-passive-hard-ceiling" class="input mt-1 w-full" type="number" min="1000" max="900000" required />
          </label>
          <label class="text-sm text-gray-700 dark:text-dark-200">
            {{ t('admin.accounts.healthMonitor.passiveStreak') }}
            <input v-model.number="draft.passive.breach_streak" data-testid="monitor-passive-streak" class="input mt-1 w-full" type="number" min="1" max="10" required />
          </label>
          <label class="text-sm text-gray-700 dark:text-dark-200">
            {{ t('admin.accounts.healthMonitor.passiveFactor') }}
            <input v-model.number="draft.passive.baseline_factor" data-testid="monitor-passive-factor" class="input mt-1 w-full" type="number" min="1" max="20" step="0.5" required />
          </label>
          <label class="text-sm text-gray-700 dark:text-dark-200">
            {{ t('admin.accounts.healthMonitor.passiveProtectRatio') }}
            <input v-model.number="draft.passive.global_protect_ratio" data-testid="monitor-passive-protect" class="input mt-1 w-full" type="number" min="0.05" max="1" step="0.05" required />
          </label>
          <label class="text-sm text-gray-700 dark:text-dark-200">
            {{ t('admin.accounts.healthMonitor.passiveRestore') }}
            <input v-model.number="draft.passive.auto_restore_minutes" data-testid="monitor-passive-restore" class="input mt-1 w-full" type="number" min="1" max="1440" required />
          </label>
        </div>
        <p class="text-sm text-gray-500 dark:text-dark-300">{{ t('admin.accounts.healthMonitor.policy') }}</p>
        <p class="text-sm text-gray-500 dark:text-dark-300">{{ t('admin.accounts.healthMonitor.economyHint') }}</p>
        <fieldset class="rounded-xl border border-gray-200 p-4 dark:border-dark-700">
          <legend class="px-2 text-sm font-medium text-gray-900 dark:text-white">{{ t('admin.accounts.healthMonitor.notificationGroups') }} · {{ draft.notification_group_ids.length }}</legend>
          <p class="mb-3 text-sm text-gray-500 dark:text-dark-300">{{ t('admin.accounts.healthMonitor.notificationGroupsHint') }}</p>
          <p v-if="groupsError" role="alert" class="mb-3 text-sm text-red-600">{{ groupsError }}</p>
          <div class="mb-3 flex gap-3">
            <button data-testid="monitor-select-all-groups" class="btn btn-secondary" type="button" :disabled="saving || !notificationGroups.length" @click="draft.notification_group_ids = notificationGroups.map(group => group.id)">{{ t('admin.accounts.healthMonitor.selectAllGroups') }}</button>
            <button data-testid="monitor-clear-groups" class="btn btn-secondary" type="button" :disabled="saving" @click="draft.notification_group_ids = []">{{ t('admin.accounts.healthMonitor.clearGroups') }}</button>
          </div>
          <div class="grid max-h-64 gap-2 overflow-y-auto sm:grid-cols-2 xl:grid-cols-3">
            <label v-for="group in notificationGroups" :key="group.id" class="flex cursor-pointer items-center gap-3 rounded-lg border p-3 text-sm dark:border-dark-700" :class="draft.notification_group_ids.includes(group.id) ? 'border-emerald-300 bg-emerald-50 dark:bg-emerald-900/20' : 'border-gray-200'">
              <input v-model="draft.notification_group_ids" :data-testid="`monitor-notify-group-${group.id}`" type="checkbox" :value="group.id" :disabled="saving" />
              <span class="min-w-0 break-all text-gray-900 dark:text-white">{{ group.name }}</span>
            </label>
          </div>
        </fieldset>
        <p class="text-sm text-gray-500 dark:text-dark-300">{{ t('admin.accounts.healthMonitor.scheduleHint') }}</p>
        <p v-if="view && !view.smtp_configured" class="text-sm text-amber-700 dark:text-amber-400">{{ t('admin.accounts.healthMonitor.smtpMissing') }}</p>
        <fieldset class="space-y-3 rounded-xl border border-gray-200 p-4 dark:border-dark-700">
          <legend class="px-2 text-sm font-medium text-gray-900 dark:text-white">{{ t('admin.accounts.healthMonitor.testEmail') }}</legend>
          <label class="block text-sm text-gray-700 dark:text-dark-200">{{ t('admin.accounts.healthMonitor.emailSubject') }}<input v-model="emailSubject" data-testid="monitor-email-subject" class="input mt-1 w-full" maxlength="200" /></label>
          <label class="block text-sm text-gray-700 dark:text-dark-200">{{ t('admin.accounts.healthMonitor.emailBody') }}<textarea v-model="emailBody" data-testid="monitor-email-body" class="input mt-1 w-full" rows="3" maxlength="20000" /></label>
          <p class="text-xs text-gray-500">{{ t('admin.accounts.healthMonitor.testEmailHint') }} {{ draft.recipient }}</p>
          <button data-testid="monitor-test-email" class="btn btn-secondary" type="button" :disabled="sendingEmail || !emailSubject.trim() || !emailBody.trim()" @click="testEmail">{{ t(sendingEmail ? 'admin.accounts.healthMonitor.sendingEmail' : 'admin.accounts.healthMonitor.sendTestEmail') }}</button>
        </fieldset>
        <div class="flex gap-3">
          <button data-testid="monitor-save" class="btn btn-primary" type="submit" :disabled="saving">{{ t('common.save') }}</button>
          <button data-testid="monitor-run" class="btn btn-secondary" type="button" :disabled="saving || starting || view?.state.running || !view?.config.enabled" @click="run()">{{ t('admin.accounts.healthMonitor.runNow') }}</button>
          <button data-testid="monitor-run-free" class="btn btn-secondary" type="button" :disabled="saving || starting || view?.state.running || !view?.config.enabled" @click="run(undefined, 'free')">{{ t('admin.accounts.healthMonitor.runFreeNow') }}</button>
        </div>
      </form>
      </details>
      <div v-if="view" class="flex flex-wrap gap-6 rounded-xl bg-gray-50 p-4 text-sm text-gray-700 dark:bg-dark-800 dark:text-dark-200">
        <span>{{ t('admin.accounts.healthMonitor.status') }}: {{ t(view.state.running ? 'admin.accounts.healthMonitor.running' : view.config.enabled ? 'admin.accounts.healthMonitor.passiveWatch' : 'admin.accounts.healthMonitor.passiveOff') }}</span>
        <span>{{ t('admin.accounts.healthMonitor.lastStarted') }}: {{ date(view.state.started_at) }}</span>
        <span v-if="view.state.run_mode">{{ t('admin.accounts.healthMonitor.lastRunMode') }}: {{ t(view.state.run_mode === 'free_first' ? 'admin.accounts.healthMonitor.freeFirst' : view.state.run_mode === 'paid' ? 'admin.accounts.healthMonitor.paidProbe' : 'admin.accounts.healthMonitor.fullMode') }}</span>
        <span>{{ t('admin.accounts.healthMonitor.lastRun') }}: {{ date(view.state.finished_at) }}</span>
      </div>
      <p v-if="view?.state.running" role="status" class="text-sm text-emerald-700 dark:text-emerald-400">{{ t('admin.accounts.healthMonitor.runningHint') }}</p>
      <div v-if="view?.state.running" class="space-y-2 rounded-xl border border-emerald-200 p-4 dark:border-emerald-900">
        <div class="flex justify-between text-sm text-emerald-700 dark:text-emerald-400"><span>{{ t('admin.accounts.healthMonitor.progress') }}</span><span>{{ view.state.progress?.completed || 0 }} / {{ view.state.progress?.total || 0 }}</span></div>
        <p v-if="view.state.progress?.models_total" class="text-xs text-gray-500">{{ t('admin.accounts.healthMonitor.modelProgress') }}: {{ view.state.progress.models_completed || 0 }} / {{ view.state.progress.models_total }}</p>
        <div role="progressbar" :aria-valuenow="progressCompleted" :aria-valuemax="progressTotal" aria-valuemin="0" :aria-label="t(view.state.progress?.models_total ? 'admin.accounts.healthMonitor.modelProgress' : 'admin.accounts.healthMonitor.progress')" class="h-2 overflow-hidden rounded-full bg-gray-100 dark:bg-dark-700"><div class="h-full rounded-full bg-emerald-500 transition-all" :style="{ width: `${progressPercent}%` }" /></div>
      </div>
      <div v-if="view" class="grid gap-4 md:grid-cols-2">
        <HealthUsageSummary :usage="view.usage" :label="t('admin.accounts.healthMonitor.cumulativeUsage')" show-cost :cost="view.usage?.cost_usd" :priced-requests="view.usage?.priced_requests" />
        <HealthUsageSummary :usage="view.state.last_usage" :label="t('admin.accounts.healthMonitor.lastUsage')" show-cost :cost="view.state.last_usage?.cost_usd" :priced-requests="view.state.last_usage?.priced_requests" />
      </div>
      <div v-if="view?.state.daily_budget" data-testid="monitor-budget-summary" class="space-y-2 rounded-xl border border-amber-200 bg-amber-50 p-4 text-sm dark:border-amber-900 dark:bg-amber-900/10">
        <p>{{ t('admin.accounts.healthMonitor.todayBudget') }}: {{ view.state.daily_budget.used.toFixed(6) }} / {{ view.config.daily_budget_limit ?? 1 }} · {{ view.state.daily_budget.date }}</p>
        <p>{{ t('admin.accounts.healthMonitor.todayActual') }}: {{ view.state.daily_budget.actual_cost.toFixed(6) }}</p>
        <p>{{ t('admin.accounts.healthMonitor.todayUncertain') }}: {{ Math.max(0, view.state.daily_budget.used - view.state.daily_budget.actual_cost).toFixed(6) }}</p>
        <p class="text-xs">{{ t('admin.accounts.healthMonitor.budgetHint') }}</p>
        <p>{{ t('admin.accounts.healthMonitor.paidRevenue') }}: {{ (view.paid_revenue || 0).toFixed(8) }} · {{ t('admin.accounts.healthMonitor.paidFees') }}: {{ (view.paid_fees || 0).toFixed(8) }}</p>
      </div>
      <p v-if="view?.state.usage_started_at" class="text-xs text-gray-500">{{ t('admin.accounts.healthMonitor.usageSince') }}: {{ date(view.state.usage_started_at) }}</p>
      <section v-if="view" data-testid="monitor-passive-summary" class="space-y-2 rounded-xl border border-sky-200 bg-sky-50 p-4 text-sm dark:border-sky-900 dark:bg-sky-900/10">
        <h3 class="font-medium text-gray-900 dark:text-white">{{ t('admin.accounts.healthMonitor.passiveTitle') }}</h3>
        <p class="text-gray-600 dark:text-dark-300">{{ t('admin.accounts.healthMonitor.passiveHint') }}</p>
      </section>
      <!-- 巡检所选分组：超管可勾选任意分组批量下发真实探测，并给出整批账单。 -->
      <HealthSweepBatchPanel :groups="notificationGroups" :groups-error="groupsError" />
      <p v-if="view?.state.error" role="alert" class="text-sm text-red-600">{{ view.state.error }}</p>
      <p v-if="view && !view.state.groups?.length" class="py-6 text-center text-gray-500">{{ t('admin.accounts.healthMonitor.noResults') }}</p>
      <section class="grid items-start gap-5 xl:grid-cols-2">
      <GroupHealthCard v-for="group in view?.state.groups || []" :key="group.id" :group="group">
        <template #actions>
          <button :data-testid="`monitor-run-group-${group.id}`" class="btn btn-secondary w-full" :disabled="starting || view?.state.running || !view?.config.enabled" @click="run(group.id)">{{ t('admin.accounts.healthMonitor.runGroup') }}</button>
        </template>
        <div class="mb-3 flex flex-wrap gap-3 text-xs text-gray-500">
          <span>#{{ group.id }}</span>
          <span v-if="group.unknown" class="text-amber-600">{{ t('admin.accounts.healthMonitor.unknownCount', { count: group.unknown }) }}</span>
          <span v-if="group.notified_at">{{ t('admin.accounts.healthMonitor.notified') }} {{ date(group.notified_at) }}</span>
        </div>
          <p v-if="group.notification_error || group.error" class="text-sm text-red-600">{{ group.notification_error || group.error }}</p>
        <div class="grid gap-3 sm:grid-cols-2">
          <div v-for="account in group.accounts" :key="account.id" class="min-w-0 rounded-xl border bg-gray-50 p-3 dark:bg-dark-900" :class="account.state === 'healthy' ? 'border-emerald-200 dark:border-emerald-900/40' : account.state === 'unhealthy' ? 'border-red-200 dark:border-red-900/40' : 'border-gray-200 dark:border-dark-700'">
            <div class="flex flex-wrap items-center gap-3 text-sm">
              <span class="break-all font-medium text-gray-900 dark:text-white">{{ account.name }} #{{ account.id }}</span>
              <span :class="account.state === 'healthy' ? 'text-emerald-600' : account.state === 'unhealthy' ? 'text-red-600' : 'text-gray-500'">{{ accountState(account.state) }}</span>
              <span v-if="account.error" class="text-red-600">{{ account.error }}</span>
            </div>
            <p v-if="account.connection" class="mt-2 text-xs text-gray-500">{{ t('admin.accounts.healthMonitor.freeConnection') }}: {{ t(`admin.accounts.healthMonitor.connections.${account.connection}`) }} · {{ date(account.connection_checked_at) }}</p>
            <div class="mt-3 flex flex-wrap gap-2">
              <button :data-testid="`monitor-edit-${account.id}`" class="btn btn-secondary text-xs" :disabled="managing" @click="editAccount(account.id)">{{ t('common.edit') }}</button>
              <button v-if="account.schedulable" :data-testid="`monitor-disable-${account.id}`" class="btn btn-secondary text-xs" :disabled="managing" @click="pendingAction = { account, action: 'disable' }">{{ t('admin.accounts.healthMonitor.disableAccount') }}</button>
              <button :data-testid="`monitor-delete-${account.id}`" class="btn btn-secondary text-xs text-red-600" :disabled="managing" @click="pendingAction = { account, action: 'delete' }">{{ t('common.delete') }}</button>
            </div>
            <div class="mt-2 flex flex-wrap gap-2">
              <span v-for="model in account.models" :key="model.model_id" class="max-w-full rounded-md px-2 py-1 text-xs" :class="model.skipped ? 'bg-gray-100 text-gray-500' : model.healthy ? 'bg-emerald-100 text-emerald-800 dark:bg-emerald-900/30 dark:text-emerald-300' : 'bg-red-100 text-red-800 dark:bg-red-900/30 dark:text-red-300'" :title="model.error_message">
                {{ model.model_id }} · {{ model.skipped ? t('admin.accounts.healthMonitor.modelStates.unknown') : model.healthy ? `${model.latency_ms} ms` : t('admin.accounts.healthMonitor.isolated') }}
                <span v-if="model.source === 'real_request'"> · {{ t('admin.accounts.healthMonitor.realRequest') }}</span>
                <span class="ml-1 opacity-75">{{ date(model.checked_at) }}</span>
              </span>
            </div>
          </div>
        </div>
      </GroupHealthCard>
      </section>
      <EditAccountModal :show="!!editingAccount" :account="editingAccount" :proxies="editProxies" :groups="editGroups" @close="editingAccount = null" @updated="accountUpdated" />
      <ConfirmDialog :show="!!pendingAction" :title="t(pendingAction?.action === 'delete' ? 'admin.accounts.deleteAccount' : 'admin.accounts.healthMonitor.disableAccount')" :message="t('admin.accounts.healthMonitor.manageConfirm', { name: pendingAction?.account.name })" :danger="true" @confirm="confirmAction" @cancel="pendingAction = null" />
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import GroupHealthCard from '@/components/health/GroupHealthCard.vue'
import HealthUsageSummary from '@/components/health/HealthUsageSummary.vue'
import HealthSweepBatchPanel from '@/components/health/HealthSweepBatchPanel.vue'
import EditAccountModal from '@/components/account/EditAccountModal.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import { getById, update as updateAccount, deleteAccount } from '@/api/admin/accounts'
import { getAll as getAllProxies } from '@/api/admin/proxies'
import type { Account, AdminGroup, Proxy } from '@/types'
import { getAll as getAllGroups } from '@/api/admin/groups'
import { configureHealthMonitor, getHealthMonitor, runHealthMonitor, sendHealthMonitorTestEmail, type HealthMonitorConfig, type HealthMonitorView, type HealthMonitorAccount, type PassiveHealthConfig } from '@/api/admin/healthMonitor'

// 与后端 DefaultPassiveHealthConfig 保持一致；后端会再做一次归一化兜底。
const DEFAULT_PASSIVE: PassiveHealthConfig = {
  min_floor_ms: 30000,
  hard_ceiling_ms: 90000,
  breach_streak: 3,
  baseline_factor: 3,
  global_protect_ratio: 0.5,
  auto_restore_minutes: 30
}

const { t, locale } = useI18n()
const view = ref<HealthMonitorView | null>(null)
// draft 每次都由 copyConfig 生成，passive 必存在；用 Required 让模板访问安全。
const draft = ref<(HealthMonitorConfig & { passive: PassiveHealthConfig }) | null>(null)
const loading = ref(false)
const saving = ref(false)
const starting = ref(false)
const error = ref('')
const notice = ref('')
const notificationGroups = ref<{ id: number; name: string }[]>([])
const groupsError = ref('')
const emailSubject = ref(t('admin.accounts.healthMonitor.defaultEmailSubject'))
const emailBody = ref(t('admin.accounts.healthMonitor.defaultEmailBody'))
const sendingEmail = ref(false)
const managing = ref(false)
const editingAccount = ref<Account | null>(null)
const editGroups = ref<AdminGroup[]>([])
const editProxies = ref<Proxy[]>([])
const pendingAction = ref<{ account: HealthMonitorAccount; action: 'disable' | 'delete' } | null>(null)
const progressTotal = computed(() => view.value?.state.progress?.models_total || view.value?.state.progress?.total || 0)
const progressCompleted = computed(() => view.value?.state.progress?.models_total ? view.value.state.progress.models_completed || 0 : view.value?.state.progress?.completed || 0)
const progressPercent = computed(() => progressTotal.value ? Math.min(100, progressCompleted.value / progressTotal.value * 100) : 0)
const controller = new AbortController()
let timer: ReturnType<typeof setInterval> | undefined

function date(value?: string | null) { return value && !value.startsWith('0001-') ? new Date(value).toLocaleString(locale.value) : '—' }
function accountState(state: string) {
  const known = ['healthy', 'unhealthy', 'unknown', 'manual_disabled', 'expired']
  return known.includes(state) ? t(`admin.accounts.healthMonitor.states.${state}`) : state
}
function message(err: unknown) { return err instanceof Error ? err.message : String(err) }
function copyConfig(config: HealthMonitorConfig): HealthMonitorConfig & { passive: PassiveHealthConfig } {
  return {
    ...config,
    probe_mode: config.probe_mode || 'free_first',
    daily_budget_limit: config.daily_budget_limit ?? 1,
    notification_group_ids: [...(config.notification_group_ids || [])],
    passive: { ...DEFAULT_PASSIVE, ...(config.passive || {}) }
  }
}
async function loadGroups() {
  try { notificationGroups.value = await getAllGroups(); groupsError.value = '' }
  catch (err) { if (!controller.signal.aborted) groupsError.value = message(err) }
}
async function load(poll = false) {
  if (loading.value) return
  loading.value = true
  try {
    view.value = await getHealthMonitor(controller.signal)
    if (!draft.value || !poll) draft.value = copyConfig(view.value.config)
    if (!poll) void loadGroups()
    error.value = ''
  } catch (err) { if (!controller.signal.aborted) error.value = message(err) }
  finally { loading.value = false }
}
async function save() {
  if (!draft.value || saving.value) return
  saving.value = true; notice.value = ''; error.value = ''
  try { view.value = await configureHealthMonitor(copyConfig(draft.value)); draft.value = copyConfig(view.value.config); notice.value = t('admin.accounts.healthMonitor.saved') }
  catch (err) { error.value = message(err) }
  finally { saving.value = false }
}
async function run(groupId?: number, mode?: 'free') {
  if (starting.value || view.value?.state.running) return
  starting.value = true; notice.value = ''; error.value = ''
  try { if (mode) await runHealthMonitor(groupId, mode); else await runHealthMonitor(groupId); notice.value = t('admin.accounts.healthMonitor.started'); await load(true) }
  catch (err) { error.value = message(err) }
  finally { starting.value = false }
}
async function testEmail() {
  if (sendingEmail.value || !draft.value) return
  sendingEmail.value = true; error.value = ''; notice.value = ''
  try { await sendHealthMonitorTestEmail({ recipient: draft.value.recipient, subject: emailSubject.value, body: emailBody.value }); notice.value = t('admin.accounts.healthMonitor.emailSent') }
  catch (err) { error.value = message(err) }
  finally { sendingEmail.value = false }
}
async function editAccount(id: number) {
  if (managing.value) return
  managing.value = true; error.value = ''
  try { const [account, groups, proxies] = await Promise.all([getById(id), getAllGroups(), getAllProxies()]); editingAccount.value = account; editGroups.value = groups; editProxies.value = proxies }
  catch (err) { error.value = message(err) }
  finally { managing.value = false }
}
async function accountUpdated() { editingAccount.value = null; await load(true) }
async function confirmAction() {
  if (managing.value || !pendingAction.value) return
  const { account, action } = pendingAction.value
  managing.value = true; error.value = ''; notice.value = ''
  try { if (action === 'delete') await deleteAccount(account.id); else await updateAccount(account.id, { status: 'inactive', schedulable: false }); pendingAction.value = null; notice.value = t('admin.accounts.healthMonitor.accountManaged'); await load(true) }
  catch (err) { error.value = message(err) }
  finally { managing.value = false }
}
onMounted(() => { void load(); timer = setInterval(() => { void load(true) }, 5000) })
onUnmounted(() => { controller.abort(); if (timer) clearInterval(timer) })
</script>
