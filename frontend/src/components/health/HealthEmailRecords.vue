<template>
  <section class="card space-y-4 p-5" data-testid="health-email-records">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <h2 class="font-semibold">告警邮件发送记录</h2>
      <div class="flex flex-wrap items-center gap-2">
        <span v-if="selectedIds.length" class="text-xs text-gray-500">已选择 {{ selectedIds.length }} 条</span>
        <button type="button" class="btn btn-danger" data-testid="email-records-batch-delete" :disabled="busy || !selectedIds.length" @click="deleteIds = [...selectedIds]">
          {{ deleting ? '删除中…' : '批量删除' }}
        </button>
        <button type="button" class="btn btn-secondary" data-testid="email-records-refresh" :disabled="busy" @click="load">刷新记录</button>
      </div>
    </div>
    <p class="text-xs text-gray-500">保留最近 100 次测试和分组告警的发送结果，记录收件人、时间、状态和失败原因。勾选记录后可批量删除，发送中的记录需等待发送完成。</p>
    <p v-if="error" role="alert" class="text-sm text-red-600">{{ error }}</p>
    <p v-if="notice" role="status" class="text-sm text-emerald-600">{{ notice }}</p>
    <p v-if="!items.length" class="text-sm text-gray-500">{{ loading ? '加载中…' : '暂无发送记录' }}</p>
    <div v-else class="overflow-x-auto">
      <table class="w-full text-left text-sm">
        <thead>
          <tr>
            <th class="w-10 p-2">
              <input type="checkbox" class="checkbox" aria-label="全选可删除的邮件记录" data-testid="email-records-select-all" :checked="allSelected" :indeterminate="selectedIds.length > 0 && !allSelected" :disabled="busy || !deletableIds.length" @change="toggleAll" />
            </th>
            <th class="p-2">时间 / 类型</th>
            <th class="p-2">收件人 / 主题</th>
            <th class="p-2">结果</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in items" :key="item.id" class="border-t border-gray-100 dark:border-dark-700">
            <td class="p-2">
              <input v-model="selectedIds" type="checkbox" class="checkbox" :value="item.id" :aria-label="`选择邮件记录：${item.subject}`" :data-testid="`email-record-select-${item.id}`" :disabled="busy || item.status === 'sending'" />
            </td>
            <td class="whitespace-nowrap p-2">
              {{ new Date(item.created_at).toLocaleString() }}
              <p class="mt-1 text-xs text-gray-500">{{ item.kind === 'test' ? '测试发送' : '分组告警' }}</p>
            </td>
            <td class="p-2">
              <p class="break-all">{{ item.recipient }}</p>
              <p class="mt-1 break-words text-xs text-gray-500">{{ item.subject }}</p>
            </td>
            <td class="min-w-48 p-2">
              <span :class="item.status === 'success' ? 'text-emerald-600' : item.status === 'failed' ? 'text-red-600' : 'text-amber-700'">{{ item.status === 'success' ? '发送成功' : item.status === 'failed' ? '发送失败' : '发送中 / 尚未确认结果' }}</span>
              <p v-if="item.error" class="mt-1 max-w-xl break-words text-xs text-red-600">{{ item.error }}</p>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <ConfirmDialog
      :show="deleteIds.length > 0"
      title="批量删除邮件发送记录"
      :message="`确定删除选中的 ${deleteIds.length} 条邮件发送记录吗？删除后无法恢复。`"
      confirm-text="确认删除"
      cancel-text="取消"
      :danger="true"
      @confirm="batchDelete"
      @cancel="deleteIds = []"
    />
  </section>
</template>
<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { deleteHealthEmailRecords, getHealthEmailRecords, type HealthEmailRecord } from '@/api/admin/healthMonitor'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import { poolError } from '@/utils/accountPool'
const props = defineProps<{ refreshKey?: number }>()
const items = ref<HealthEmailRecord[]>([])
const selectedIds = ref<string[]>([])
const deleteIds = ref<string[]>([])
const loading = ref(false)
const deleting = ref(false)
const error = ref('')
const notice = ref('')
const busy = computed(() => loading.value || deleting.value)
const deletableIds = computed(() => items.value.filter(item => item.status !== 'sending').map(item => item.id))
const allSelected = computed(() => deletableIds.value.length > 0 && deletableIds.value.every(id => selectedIds.value.includes(id)))
const controller = new AbortController()

function toggleAll() {
  selectedIds.value = allSelected.value ? [] : [...deletableIds.value]
}

async function load() {
  if (loading.value) return
  loading.value = true
  try {
    items.value = await getHealthEmailRecords(controller.signal)
    selectedIds.value = selectedIds.value.filter(id => deletableIds.value.includes(id))
    error.value = ''
  } catch (err) {
    if (!controller.signal.aborted) error.value = poolError(err)
  } finally {
    loading.value = false
  }
}

async function batchDelete() {
  if (busy.value || !deleteIds.value.length) return
  const ids = [...deleteIds.value]
  deleteIds.value = []
  deleting.value = true
  error.value = ''
  notice.value = ''
  let deleteError = ''
  try {
    const result = await deleteHealthEmailRecords(ids, controller.signal)
    selectedIds.value = selectedIds.value.filter(id => !ids.includes(id))
    notice.value = `已删除 ${result.deleted} 条邮件发送记录`
  } catch (err) {
    if (!controller.signal.aborted) deleteError = poolError(err)
  } finally {
    if (!controller.signal.aborted) {
      await load()
      if (deleteError) error.value = deleteError
    }
    deleting.value = false
  }
}

watch(() => props.refreshKey, () => { if (!deleting.value) void load() })
onMounted(() => { void load() })
onUnmounted(() => { controller.abort() })
</script>
