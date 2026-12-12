<template>
  <section class="space-y-4 rounded-2xl border border-gray-200 bg-white p-4 dark:border-dark-700 dark:bg-dark-800 sm:p-5" data-testid="user-passive-records">
    <div class="flex flex-wrap items-start justify-between gap-3">
      <div><h2 class="font-semibold text-gray-900 dark:text-white">我的被动监控</h2><p class="mt-2 text-sm text-gray-500 dark:text-dark-300">只展示当前账号自己的请求与密钥名。最近 7 天，每类最多保留 500 条；首字耗时来自真实流式请求，不额外发起测试或扣费。</p></div>
      <button class="btn btn-secondary" :disabled="loading" @click="load">刷新记录</button>
    </div>
    <div class="flex flex-wrap gap-2" role="tablist" aria-label="监控类型">
      <button v-for="tab in tabs" :key="tab.kind" role="tab" class="rounded-lg px-4 py-2 text-sm" :class="kind === tab.kind ? 'bg-emerald-600 text-white' : 'bg-gray-100 text-gray-700 dark:bg-dark-700 dark:text-dark-200'" :aria-selected="kind === tab.kind" @click="select(tab.kind)">{{ tab.label }}</button>
    </div>
    <p v-if="error" role="alert" class="text-sm text-red-600">{{ error }}</p>
    <div class="overflow-x-auto" :aria-busy="loading">
      <table class="w-full min-w-[850px] text-left text-sm">
        <thead class="border-b border-gray-200 text-gray-500 dark:border-dark-700"><tr><th class="p-3">时间</th><th class="p-3">密钥名</th><th class="p-3">检测结果 / 处置</th><th class="p-3">首字耗时 / 阈值</th><th class="p-3">连续异常次数</th><th class="p-3">原因与处置详情</th></tr></thead>
        <tbody class="divide-y divide-gray-100 text-gray-700 dark:divide-dark-700 dark:text-dark-200">
          <tr v-for="row in records.items" :key="row.id"><td class="whitespace-nowrap p-3">{{ date(row.created_at) }}</td><td class="max-w-40 break-words p-3">{{ row.key_name || '未命名密钥' }}</td><td class="whitespace-nowrap p-3"><span class="rounded-md px-2 py-1 text-xs" :class="row.event === '正常' || row.event === '已恢复响应' ? 'bg-emerald-100 text-emerald-800' : 'bg-amber-100 text-amber-800'">{{ row.event }}</span></td><td class="whitespace-nowrap p-3">{{ row.kind === 'ttft' ? `${seconds(row.ttft_ms)} / ${seconds(row.threshold_ms)}` : '—' }}</td><td class="p-3">{{ row.kind === 'ttft' ? row.breach_streak : '—' }}</td><td class="min-w-64 p-3">{{ row.detail }}</td></tr>
          <tr v-if="!records.items.length"><td colspan="6" class="p-8 text-center text-gray-500">{{ loading ? '正在加载…' : '暂无记录。上线后的真实请求会在此展示。' }}</td></tr>
        </tbody>
      </table>
    </div>
    <div class="flex items-center justify-between text-sm text-gray-500"><span>共 {{ records.total }} 条 · 第 {{ page }} 页</span><div class="flex gap-2"><button class="btn btn-secondary" :disabled="loading || page <= 1" @click="changePage(-1)">上一页</button><button class="btn btn-secondary" :disabled="loading || page * 20 >= records.total" @click="changePage(1)">下一页</button></div></div>
    <p class="text-xs text-gray-500">连续异常次数只统计当前密钥自身的首字异常；平台处置还会结合来源健康状态与全局保护。404、403、503 按本次请求检测结果展示，恢复响应表示请求最终成功。</p>
  </section>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { getUserPassiveRecords, type UserPassiveKind, type UserPassiveRecords } from '@/api/healthMonitor'
import { poolError } from '@/utils/accountPool'
const tabs: { kind: UserPassiveKind; label: string }[] = [{ kind: 'ttft', label: '首字耗时' }, { kind: '404', label: '404 模型 / 路由' }, { kind: '503', label: '503 服务异常' }, { kind: '403', label: '403 权限异常' }]
const kind = ref<UserPassiveKind>('ttft'), page = ref(1), loading = ref(false), error = ref('')
const records = ref<UserPassiveRecords>({ items: [], total: 0, page: 1, page_size: 20 })
let controller: AbortController | undefined, timer: ReturnType<typeof setInterval> | undefined
const seconds = (ms: number) => `${(ms / 1000).toFixed(2)} 秒`
const date = (value: string) => new Date(value).toLocaleString('zh-CN', { hour12: false })
async function load() {
  controller?.abort(); const current = new AbortController(); controller = current
  loading.value = true; error.value = ''
  try { const result = await getUserPassiveRecords(kind.value, page.value, current.signal); if (!current.signal.aborted) records.value = result }
  catch (err) { if (!current.signal.aborted) error.value = poolError(err) }
  finally { if (!current.signal.aborted) loading.value = false }
}
function select(value: UserPassiveKind) { if (kind.value === value) return; kind.value = value; page.value = 1; records.value = { items: [], total: 0, page: 1, page_size: 20 }; void load() }
function changePage(delta: number) { page.value += delta; void load() }
onMounted(() => { void load(); timer = setInterval(() => { if (!loading.value) void load() }, 15000) })
onUnmounted(() => { controller?.abort(); if (timer) clearInterval(timer) })
</script>
