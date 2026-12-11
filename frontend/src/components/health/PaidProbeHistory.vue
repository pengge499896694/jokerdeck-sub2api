<template>
  <section data-testid="paid-probe-history" class="card space-y-4 p-4 sm:p-6">
    <div class="flex flex-wrap items-end gap-3">
      <label class="text-sm">{{ t('admin.dashboard.timeRange') }}<div class="mt-1 flex gap-2"><input v-model="from" class="input" type="date" /><input v-model="through" class="input" type="date" /></div></label>
      <label class="text-sm">{{ t('admin.usage.group') }}<select v-model="groupId" data-testid="probe-history-group" class="input mt-1"><option :value="0">{{ t('admin.usage.allGroups') }}</option><option v-for="group in groups" :key="group.id" :value="group.id">{{ group.name }}</option></select></label>
      <button class="btn btn-secondary" :disabled="loading" @click="load">{{ t('common.refresh') }}</button>
    </div>
    <p class="text-sm text-gray-500">{{ t('admin.accounts.healthMonitor.paidHistoryHint') }}</p>
    <p v-if="error" role="alert" class="text-sm text-red-600">{{ error }}</p>
    <div v-if="history" data-testid="probe-history-totals" class="flex flex-wrap gap-5 rounded-xl bg-gray-50 p-3 text-sm dark:bg-dark-900">
      <span>{{ t('admin.accounts.healthMonitor.paidHistoryCount') }}: {{ history.total }}</span>
      <span>token: {{ history.total_tokens.toLocaleString() }}</span>
      <span>{{ t('admin.accounts.healthMonitor.paidCharged') }}: {{ amount(history.total_charged) }}</span>
    </div>
    <p v-if="loading" role="status" class="text-sm text-gray-500">{{ t('common.loading') }}</p>
    <div v-if="history?.items.length" class="overflow-x-auto">
      <table class="w-full text-left text-sm">
        <thead class="border-b text-gray-500"><tr><th class="p-3">{{ t('admin.accounts.healthMonitor.paidHistoryTime') }}</th><th class="p-3">{{ t('admin.usage.group') }}</th><th class="p-3">{{ t('admin.accounts.healthMonitor.status') }}</th><th class="p-3">token</th><th class="p-3">{{ t('admin.accounts.healthMonitor.paidCharged') }}</th><th class="p-3">{{ t('admin.accounts.healthMonitor.paidRefunded') }}</th></tr></thead>
        <tbody><tr v-for="item in history.items" :key="item.id" :data-testid="`probe-history-${item.id}`" class="border-b border-gray-100 dark:border-dark-700" :title="item.id">
          <td class="whitespace-nowrap p-3">{{ new Date(item.created_at).toLocaleString() }}</td>
          <td class="p-3">{{ item.group_name || `#${item.group_id}` }}</td>
          <td class="p-3"><span class="rounded-md px-2 py-1" :class="item.status === 'completed' ? 'bg-emerald-100 text-emerald-800' : item.status === 'failed' ? 'bg-red-100 text-red-800' : 'bg-amber-100 text-amber-800'">{{ t(`admin.accounts.healthMonitor.paidHistoryStates.${item.status}`) }}</span><p v-if="item.status === 'reserved'" class="mt-2 text-xs text-gray-500">{{ t('admin.accounts.healthMonitor.paidReserved') }} {{ amount(item.reserved) }}</p></td>
          <td class="p-3">{{ item.tokens.toLocaleString() }}</td><td class="p-3">{{ item.status === 'reserved' ? '—' : amount(item.charged) }}</td><td class="p-3">{{ item.status === 'reserved' ? '—' : amount(item.refunded) }}</td>
        </tr></tbody>
      </table>
    </div>
    <p v-else-if="history && !loading" data-testid="probe-history-empty" class="py-6 text-center text-sm text-gray-500">{{ t('admin.accounts.healthMonitor.paidHistoryEmpty') }}</p>
    <Pagination v-if="history && history.total > 0" :page="page" :page-size="size" :total="history.total" @update:page="page = $event" @update:pageSize="size = $event; page = 1" />
  </section>
</template>

<script setup lang="ts">
import { onUnmounted, ref, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import Pagination from '@/components/common/Pagination.vue'
import { getPaidProbeHistory, type PaidProbeHistory } from '@/api/healthMonitor'
const props = defineProps<{ startDate: string; endDate: string; groups: { id: number; name: string }[] }>()
const { t } = useI18n()
const from = ref(props.startDate), through = ref(props.endDate), groupId = ref(0), page = ref(1), size = ref(20)
const history = ref<PaidProbeHistory | null>(null), loading = ref(false), error = ref('')
let controller: AbortController | undefined, version = 0
const amount = (value: number) => Number(value || 0).toFixed(8).replace(/\.?0+$/, '')
async function load() {
  controller?.abort(); controller = new AbortController(); const current = ++version
  const start = new Date(`${from.value}T00:00:00`), end = new Date(`${through.value}T00:00:00`)
  end.setDate(end.getDate() + 1)
  if (!Number.isFinite(+start) || !Number.isFinite(+end) || start >= end) { history.value = null; error.value = t('admin.accounts.healthMonitor.paidHistoryInvalidRange'); loading.value = false; return }
  loading.value = true; error.value = ''
  try {
    const result = await getPaidProbeHistory({ page: page.value, page_size: size.value, group_id: groupId.value || undefined, start_time: start.toISOString(), end_time: end.toISOString() }, controller.signal)
    if (current === version) history.value = result
  } catch (err) { if (current === version && !controller.signal.aborted) { history.value = null; error.value = err instanceof Error ? err.message : String(err) } }
  finally { if (current === version) loading.value = false }
}
watch([from, through, groupId, size], () => { page.value = 1 })
watch([from, through, groupId, page, size], () => { void load() }, { immediate: true })
onUnmounted(() => { version++; controller?.abort() })
</script>
