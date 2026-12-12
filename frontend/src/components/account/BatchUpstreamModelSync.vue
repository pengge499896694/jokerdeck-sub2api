<template>
  <BaseDialog :show="show" title="批量同步上游支持模型" width="wide" :close-on-escape="!running" :close-on-click-outside="!running" :show-close-button="!running" @close="close">
    <div class="space-y-4">
      <p class="text-sm text-gray-500">已选择 {{ rows.length }} 个账号，最多同时同步 3 个。只获取模型列表并更新模型配置，每个账号单独报告结果。</p>
      <label class="block text-sm">更新方式<select v-model="mode" data-testid="batch-sync-mode" class="input mt-1 w-full" :disabled="running"><option value="replace">同步更新：移除已下线模型，保留仍有效的明确别名</option><option value="merge">合并新增：保留现有模型与别名，只添加新模型</option></select></label>
      <p class="text-xs text-amber-700 dark:text-amber-300">同步更新会移除不在上游列表中的模型和通配规则；模型列表获取失败或为空时保留原配置。健康隔离状态仍由真实巡检结果决定。</p>
      <p v-if="notice" role="status" class="text-sm text-gray-600 dark:text-dark-300">{{ notice }}</p>
      <div class="flex flex-wrap gap-4 text-sm"><span>成功 {{ successes }}</span><span>失败 {{ failures }}</span><span>已完成 {{ completed }} / {{ rows.length }}</span></div>
      <div class="max-h-96 overflow-auto"><table class="w-full text-left text-sm"><thead><tr><th class="p-2">账号</th><th class="p-2">状态</th><th class="p-2">模型更新 / 原因</th></tr></thead><tbody><tr v-for="row in rows" :key="row.id" class="border-t border-gray-100 dark:border-dark-700"><td class="break-all p-2">{{ row.name || `#${row.id}` }}</td><td class="whitespace-nowrap p-2" :class="row.state === 'success' ? 'text-emerald-600' : row.state === 'failed' ? 'text-red-600' : 'text-gray-500'">{{ row.state === 'success' ? '成功' : row.state === 'failed' ? '失败' : row.state === 'running' ? '同步中' : '待同步' }}</td><td class="break-words p-2 text-xs"><span v-if="row.result">新增 {{ row.result.added }} · 移除 {{ row.result.removed }} · 现有 {{ row.result.total_models }}</span><span v-else>{{ row.error }}</span></td></tr></tbody></table></div>
    </div>
    <template #footer><button v-if="running" class="btn btn-secondary" :disabled="stopping" @click="stopping = true">{{ stopping ? '正在等待当前账号结束…' : '停止后续同步' }}</button><button v-else class="btn btn-secondary" @click="close">关闭</button><button class="btn btn-primary" data-testid="batch-sync-start" :disabled="running || !pending.length" @click="start">{{ successes ? '继续 / 重试未成功账号' : '开始批量同步' }}</button></template>
  </BaseDialog>
</template>
<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import BaseDialog from '@/components/common/BaseDialog.vue'
import { applyUpstreamModels, type PoolSyncResult } from '@/api/admin/accountPool'
import { poolError } from '@/utils/accountPool'
const props = defineProps<{ show: boolean; accountIds: number[]; accountNames?: Record<number, string> }>()
const emit = defineEmits<{ (event: 'close'): void; (event: 'completed'): void }>()
interface Row { id: number; name?: string; state: 'pending' | 'running' | 'success' | 'failed'; error: string; result?: PoolSyncResult }
const rows = ref<Row[]>([]), mode = ref<'replace' | 'merge'>('replace'), running = ref(false), stopping = ref(false), notice = ref('')
const successes = computed(() => rows.value.filter(row => row.state === 'success').length)
const failures = computed(() => rows.value.filter(row => row.state === 'failed').length)
const completed = computed(() => successes.value + failures.value)
const pending = computed(() => rows.value.filter(row => row.state === 'pending' || row.state === 'failed'))
const controller = new AbortController()
watch(() => props.show, show => { if (show && !running.value) { rows.value = [...new Set(props.accountIds)].map(id => ({ id, name: props.accountNames?.[id], state: 'pending', error: '' })); notice.value = ''; stopping.value = false } }, { immediate: true })
function close() { if (!running.value) emit('close') }
async function start() {
  if (running.value) return
  running.value = true; stopping.value = false; notice.value = ''
  const queue = [...pending.value]; let index = 0
  try {
    await Promise.all(Array.from({ length: Math.min(3, queue.length) }, async () => {
      while (index < queue.length && !stopping.value && !controller.signal.aborted) {
        const row = queue[index++]; row.state = 'running'; row.error = ''
        try { row.result = await applyUpstreamModels(row.id, mode.value, controller.signal); row.name = row.result.name; row.state = 'success' }
        catch (err) { row.state = 'failed'; row.error = poolError(err) }
      }
    }))
    notice.value = stopping.value ? '已停止后续同步，已完成的更新已保留。' : '本批同步结束，失败账号可单独重试。'
    emit('completed')
  } finally { running.value = false }
}
onUnmounted(() => { controller.abort() })
</script>
