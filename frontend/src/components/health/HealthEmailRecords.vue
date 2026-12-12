<template>
  <section class="card space-y-4 p-5" data-testid="health-email-records">
    <div class="flex flex-wrap items-center justify-between gap-3"><h2 class="font-semibold">告警邮件发送记录</h2><button type="button" class="btn btn-secondary" :disabled="loading" @click="load">刷新记录</button></div>
    <p class="text-xs text-gray-500">保留最近 100 次测试和分组告警的发送结果，记录收件人、时间、状态和失败原因。</p>
    <p v-if="error" role="alert" class="text-sm text-red-600">{{ error }}</p>
    <p v-if="!items.length" class="text-sm text-gray-500">{{ loading ? '加载中…' : '暂无发送记录' }}</p>
    <div v-else class="overflow-x-auto"><table class="w-full text-left text-sm"><thead><tr><th class="p-2">时间 / 类型</th><th class="p-2">收件人 / 主题</th><th class="p-2">结果</th></tr></thead><tbody><tr v-for="item in items" :key="item.id" class="border-t border-gray-100 dark:border-dark-700"><td class="whitespace-nowrap p-2">{{ new Date(item.created_at).toLocaleString() }}<p class="mt-1 text-xs text-gray-500">{{ item.kind === 'test' ? '测试发送' : '分组告警' }}</p></td><td class="p-2"><p class="break-all">{{ item.recipient }}</p><p class="mt-1 break-words text-xs text-gray-500">{{ item.subject }}</p></td><td class="min-w-48 p-2"><span :class="item.status === 'success' ? 'text-emerald-600' : item.status === 'failed' ? 'text-red-600' : 'text-amber-700'">{{ item.status === 'success' ? '发送成功' : item.status === 'failed' ? '发送失败' : '发送中 / 尚未确认结果' }}</span><p v-if="item.error" class="mt-1 max-w-xl break-words text-xs text-red-600">{{ item.error }}</p></td></tr></tbody></table></div>
  </section>
</template>
<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from 'vue'
import { getHealthEmailRecords, type HealthEmailRecord } from '@/api/admin/healthMonitor'
import { poolError } from '@/utils/accountPool'
const props = defineProps<{ refreshKey?: number }>()
const items = ref<HealthEmailRecord[]>([]), loading = ref(false), error = ref('')
const controller = new AbortController()
async function load() { if (loading.value) return; loading.value = true; try { items.value = await getHealthEmailRecords(controller.signal); error.value = '' } catch (err) { if (!controller.signal.aborted) error.value = poolError(err) } finally { loading.value = false } }
watch(() => props.refreshKey, () => { void load() })
onMounted(() => { void load() })
onUnmounted(() => { controller.abort() })
</script>
