<template>
  <div class="space-y-3">
    <button :data-testid="`paid-probe-open-${groupId}`" class="btn btn-secondary w-full" :disabled="busy || running || payment?.status === 'reserved'" @click="open">{{ t('admin.accounts.healthMonitor.paidProbe') }}</button>
    <div v-if="quote" class="space-y-3 rounded-xl border border-emerald-200 bg-emerald-50/50 p-3 text-sm dark:border-emerald-900 dark:bg-emerald-900/10">
      <p>{{ t('admin.accounts.healthMonitor.paidProbeHint') }}</p>
      <p class="text-xs text-gray-500">{{ t('admin.accounts.healthMonitor.paidSharedHint') }}</p>
      <p class="text-xs text-gray-500">{{ t('admin.accounts.healthMonitor.paidProbeScope', { accounts: quote.accounts, tests: quote.tests }) }}</p>
      <div class="flex max-h-40 flex-wrap gap-2 overflow-y-auto">
        <label v-for="model in quote.models" :key="model" class="flex items-center gap-2 rounded-md bg-white px-2 py-1 dark:bg-dark-800"><input v-model="selected" type="checkbox" :value="model" :disabled="busy" />{{ model }}</label>
      </div>
      <label class="block">{{ t('admin.accounts.healthMonitor.paidMaximum') }}<input v-model.number="maximum" data-testid="paid-probe-maximum" class="input mt-1 w-full" type="number" min="0.01" max="10" step="0.01" :disabled="busy" /></label>
      <label class="flex items-start gap-2"><input v-model="confirmed" data-testid="paid-probe-consent" type="checkbox" :disabled="busy" /><span>{{ t('admin.accounts.healthMonitor.paidConsent', { maximum }) }}</span></label>
      <div class="flex gap-2"><button data-testid="paid-probe-confirm" class="btn btn-primary" :disabled="busy || !confirmed || !selected.length || maximum < 0.01 || maximum > 10" @click="finalConfirm = true">{{ t('admin.accounts.healthMonitor.paidReview') }}</button><button class="btn btn-secondary" :disabled="busy" @click="quote = null">{{ t('common.cancel') }}</button></div>
    </div>
    <p v-if="error" role="alert" class="text-sm text-red-600">{{ error }}</p>
    <div v-if="payment" data-testid="paid-probe-receipt" class="space-y-2 rounded-xl bg-gray-50 p-3 text-sm dark:bg-dark-900">
      <p v-if="payment.status === 'reserved'" role="status">{{ t('admin.accounts.healthMonitor.paidRunning') }} · {{ t('admin.accounts.healthMonitor.paidReserved') }} {{ amount(payment.reserved) }}</p>
      <template v-else>
        <p>{{ t('admin.accounts.healthMonitor.paidCharged') }} ${{ amount(payment.charged) }} USD</p>
        <p>{{ t('admin.accounts.healthMonitor.paidRefunded') }} ${{ amount(Math.max(0, payment.reserved - payment.charged)) }} USD</p>
        <p class="text-xs text-gray-500">测试计价费用 ${{ amount(payment.cost) }} USD · 服务费 ${{ amount(payment.fee) }} USD</p>
        <p v-if="payment.result?.error" class="text-red-600">{{ payment.result.error }}</p>
        <div class="flex flex-wrap gap-2"><span v-for="model in payment.result?.models || []" :key="model.model_id" class="rounded-md px-2 py-1 text-xs" :class="model.status === 'available' ? 'bg-emerald-100 text-emerald-800' : model.status === 'unavailable' ? 'bg-red-100 text-red-800' : 'bg-gray-200 text-gray-600'">{{ model.model_id }} · {{ t(`admin.accounts.healthMonitor.modelStates.${model.status}`) }}</span></div>
        <p v-if="payment.result?.usage" class="text-xs text-gray-500">{{ t('admin.accounts.healthMonitor.paidTokens') }} {{ ((payment.result.usage.input_tokens || 0) + (payment.result.usage.output_tokens || 0)).toLocaleString() }} token</p>
        <p v-if="payment.result?.usage" class="text-xs text-gray-500">输入 {{ (payment.result.usage.input_tokens || 0).toLocaleString() }} · 输出 {{ (payment.result.usage.output_tokens || 0).toLocaleString() }} token · {{ payment.result.usage.reported_requests < payment.result.usage.requests ? '部分上游未回报用量，统计不完整' : '已回报用量已统计' }}</p>
      </template>
      <button class="btn btn-secondary text-xs" :disabled="busy" @click="refreshPayment">{{ t('common.refresh') }}</button>
    </div>
    <ConfirmDialog :show="finalConfirm" :title="t('admin.accounts.healthMonitor.paidFinalTitle')" :message="t('admin.accounts.healthMonitor.paidFinalMessage', { maximum })" :confirm-text="t('admin.accounts.healthMonitor.paidStart')" @cancel="finalConfirm = false" @confirm="confirmAndStart" />
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import { quotePaidProbe, runPaidProbe, getPaidProbe, type PaidProbeQuote, type PaidProbePayment } from '@/api/healthMonitor'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
const props = defineProps<{ groupId: number; running?: boolean }>()
const emit = defineEmits<{ completed: []; reserved: [] }>()
const { t } = useI18n()
const busy = ref(false), error = ref(''), confirmed = ref(false), maximum = ref(1)
const finalConfirm = ref(false)
const selected = ref<string[]>([]), quote = ref<PaidProbeQuote | null>(null), payment = ref<PaidProbePayment | null>(null)
let requestId = '', disposed = false, timer: ReturnType<typeof setTimeout> | undefined
const storageKey = `paid-group-probe-${props.groupId}`
function remember(value: string) { try { if (value) sessionStorage.setItem(storageKey, value); else sessionStorage.removeItem(storageKey) } catch { /* Storage can be unavailable. Server idempotency remains authoritative. */ } }
const amount = (value: number) => Number(value || 0).toFixed(8).replace(/\.?0+$/, '')
function confirmAndStart() { if (!finalConfirm.value || busy.value) return; finalConfirm.value = false; void start() }
async function open() {
  if (busy.value) return
  busy.value = true; error.value = ''; confirmed.value = false
  if (payment.value?.status !== 'reserved' && payment.value) { requestId = ''; remember('') }
  try { const value = await quotePaidProbe(props.groupId); if (!disposed) { quote.value = value; selected.value = [...value.models] } }
  catch (err) { error.value = err instanceof Error ? err.message : String(err) }
  finally { busy.value = false }
}
async function start() {
  if (busy.value || !confirmed.value || !selected.value.length) return
  busy.value = true; error.value = ''
  requestId ||= crypto.randomUUID()
  remember(requestId)
  try { payment.value = await runPaidProbe({ id: requestId, group_id: props.groupId, models: [...selected.value], max_charge: maximum.value, confirmed: true }); quote.value = null; emit('reserved'); if (payment.value.status !== 'reserved') emit('completed'); schedule() }
  catch (err) {
    error.value = err instanceof Error ? err.message : String(err)
    try { payment.value = await getPaidProbe(requestId); quote.value = null; emit('reserved'); schedule() } catch { /* Retry keeps the same idempotency key. */ }
  }
  finally { busy.value = false }
}
function schedule() { if (timer) clearTimeout(timer); if (!disposed && payment.value?.status === 'reserved') timer = setTimeout(() => { void refreshPayment() }, 3000) }
async function refreshPayment() {
  if (!payment.value || busy.value || disposed) return
  busy.value = true
  try { payment.value = await getPaidProbe(payment.value.id); if (payment.value.status !== 'reserved') { remember(''); emit('completed') } error.value = '' }
  catch (err) { error.value = err instanceof Error ? err.message : String(err) }
  finally { busy.value = false; schedule() }
}
onUnmounted(() => { disposed = true; if (timer) clearTimeout(timer) })
onMounted(async () => {
  try { requestId = sessionStorage.getItem(storageKey) || '' } catch { return }
  if (!requestId) return
  busy.value = true
  try { payment.value = await getPaidProbe(requestId); if (payment.value.status !== 'reserved') remember(''); schedule() }
  catch { /* An uncertain request retains its key for a safe retry. */ }
  finally { busy.value = false }
})
</script>
