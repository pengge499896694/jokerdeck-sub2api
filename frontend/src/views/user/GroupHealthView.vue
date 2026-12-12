<template>
  <AppLayout>
    <div class="space-y-6 p-4 sm:p-6">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h1 class="text-xl font-semibold text-gray-900 dark:text-white">{{ t('admin.accounts.healthMonitor.title') }}</h1>
          <p class="mt-2 text-sm text-gray-500 dark:text-dark-300">{{ t('admin.accounts.healthMonitor.userDescription') }}</p>
        </div>
        <button class="btn btn-secondary" :disabled="loading" @click="load">{{ t('common.refresh') }}</button>
      </div>
      <HealthFeatureGuide />
      <div class="flex flex-wrap items-center justify-between gap-3 text-xs text-gray-500 dark:text-dark-300">
        <div class="flex flex-wrap gap-4">
          <span class="inline-flex items-center gap-1.5"><span class="h-2 w-2 rounded-full bg-emerald-500" />{{ t('admin.accounts.healthMonitor.modelStates.available') }}</span>
          <span class="inline-flex items-center gap-1.5"><span class="h-2 w-2 rounded-full bg-red-500" />{{ t('admin.accounts.healthMonitor.modelStates.unavailable') }}</span>
          <span class="inline-flex items-center gap-1.5"><span class="h-2 w-2 rounded-full bg-gray-400" />{{ t('admin.accounts.healthMonitor.modelStates.unknown') }}</span>
        </div>
        <span>{{ t('admin.accounts.healthMonitor.lastUpdated') }}: {{ view?.checked_at ? new Date(view.checked_at).toLocaleString(locale) : '—' }}</span>
      </div>
      <p v-if="error" role="alert" class="rounded-xl bg-red-50 p-3 text-sm text-red-700 dark:bg-red-900/20 dark:text-red-300">{{ error }}</p>
      <div v-if="view" data-testid="monitor-run-status" class="flex flex-wrap gap-4 rounded-xl bg-gray-50 p-4 text-sm text-gray-700 dark:bg-dark-800 dark:text-dark-200">
        <span>{{ t('admin.accounts.healthMonitor.status') }}: {{ t(view.running ? 'admin.accounts.healthMonitor.running' : view.enabled ? 'admin.accounts.healthMonitor.waiting' : 'admin.accounts.healthMonitor.stopped') }}</span>
        <span>{{ t(view.passive_enabled ? 'admin.accounts.healthMonitor.passiveWatch' : 'admin.accounts.healthMonitor.passiveOff') }}</span>
        <span>{{ t('admin.accounts.healthMonitor.lastStarted') }}: {{ date(view.started_at) }}</span>
      </div>
      <p v-if="view?.running" role="status" class="text-sm text-emerald-700 dark:text-emerald-400">{{ t('admin.accounts.healthMonitor.runningHint') }}</p>
      <p v-if="view?.last_usage" data-testid="user-probe-token-total" class="text-sm text-gray-500 dark:text-dark-300">{{ t('admin.accounts.healthMonitor.lastUsage') }} · {{ ((view.last_usage.input_tokens || 0) + (view.last_usage.output_tokens || 0)).toLocaleString(locale) }} token</p>
      <div v-if="view?.groups.length" class="grid items-start gap-5 md:grid-cols-2 xl:grid-cols-3">
        <GroupHealthCard v-for="group in view.groups" :key="group.id" :group="group" :show-usage-details="false"><template #actions><PaidGroupProbe :group-id="group.id" :running="view.running" @reserved="refreshAfterPaid" @completed="refreshAfterPaid" /></template></GroupHealthCard>
      </div>
      <p v-else-if="view" class="rounded-2xl border border-dashed border-gray-200 p-12 text-center text-gray-500 dark:border-dark-700">{{ t('admin.accounts.healthMonitor.noVisibleGroups') }}</p>
      <UserPassiveRecords />
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import AppLayout from '@/components/layout/AppLayout.vue'
import GroupHealthCard from '@/components/health/GroupHealthCard.vue'
import PaidGroupProbe from '@/components/health/PaidGroupProbe.vue'
import UserPassiveRecords from '@/components/health/UserPassiveRecords.vue'
import HealthFeatureGuide from '@/components/health/HealthFeatureGuide.vue'
import { poolError } from '@/utils/accountPool'
import { getGroupHealthOverview, type GroupHealthOverview } from '@/api/healthMonitor'

const { t, locale } = useI18n()
const view = ref<GroupHealthOverview | null>(null)
const loading = ref(false)
const error = ref('')
const controller = new AbortController()
let timer: ReturnType<typeof setInterval> | undefined
function date(value?: string | null) { return value ? new Date(value).toLocaleString(locale.value) : '—' }
async function load() {
  if (loading.value) return
  loading.value = true
  try { view.value = await getGroupHealthOverview(controller.signal); error.value = '' }
  catch (err) { if (!controller.signal.aborted) error.value = poolError(err) }
  finally { loading.value = false }
}
async function refreshAfterPaid() {
  const { useAuthStore } = await import('@/stores/auth')
  await Promise.allSettled([load(), useAuthStore().refreshUser()])
}
onMounted(() => { void load(); timer = setInterval(() => { void load() }, 15000) })
onUnmounted(() => { controller.abort(); if (timer) clearInterval(timer) })
</script>
