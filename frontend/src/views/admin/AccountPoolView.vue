<template>
  <AppLayout>
    <div class="space-y-6 p-4 sm:p-6">
      <div class="flex flex-wrap items-center justify-between gap-3">
        <div><h1 class="text-xl font-semibold text-gray-900 dark:text-white">批量加号 / 号池维护</h1><p class="mt-2 text-sm text-gray-500">填写上游、获取模型、选择本站分组，一次新增多个 API Key 账号。</p></div>
        <RouterLink to="/admin/accounts" class="btn btn-secondary">返回账号管理</RouterLink>
      </div>
      <p v-if="error" role="alert" class="rounded-xl bg-red-50 p-3 text-red-700 dark:bg-red-900/20 dark:text-red-300">{{ error }}</p>
      <p v-if="notice" role="status" class="rounded-xl bg-emerald-50 p-3 text-emerald-700 dark:bg-emerald-900/20 dark:text-emerald-300">{{ notice }}</p>
      <section class="space-y-4 rounded-2xl border border-gray-200 bg-white p-5 dark:border-dark-700 dark:bg-dark-800">
        <h2 class="font-semibold">1. 填写上游账号</h2>
        <div class="grid gap-4 md:grid-cols-3">
          <label class="text-sm">平台<select v-model="platform" data-testid="pool-platform" class="input mt-1 w-full" :disabled="!!rows.length || busy"><option v-for="item in platforms" :key="item.value" :value="item.value">{{ item.label }}</option></select></label>
          <label class="text-sm">公共上游地址<input v-model.trim="baseUrl" data-testid="pool-base-url" class="input mt-1 w-full" placeholder="https://relay.example.com" :disabled="busy" /></label>
          <label class="text-sm">账号名称前缀<input v-model="prefix" class="input mt-1 w-full" maxlength="100" :disabled="busy" /></label>
        </div>
        <label class="block text-sm">批量 Key（每行一个，最多 100 行）<textarea v-model="input" data-testid="pool-keys" class="input mt-1 w-full font-mono" rows="5" autocomplete="off" spellcheck="false" :disabled="busy" placeholder="sk-第一个Key&#10;sk-第二个Key&#10;也可逐行填写：名称|上游地址|Key" /></label>
        <p class="text-xs text-gray-500">公共地址适用于同一上游的多个 Key；不同上游使用“名称|上游地址|Key”。Key 仅用于当前操作，不保存到浏览器。</p>
        <div class="flex flex-wrap gap-3"><button class="btn btn-secondary" data-testid="pool-prepare" :disabled="busy || !input.trim()" @click="prepare">生成账号列表</button><button v-if="rows.length" class="btn btn-secondary" :disabled="busy" @click="reset">清空列表</button></div>
      </section>
      <section v-if="rows.length" class="space-y-4 rounded-2xl border border-gray-200 bg-white p-5 dark:border-dark-700 dark:bg-dark-800">
        <div class="flex flex-wrap items-center justify-between gap-3"><h2 class="font-semibold">2. 获取并选择模型（{{ rows.length }} 个账号）</h2><button class="btn btn-secondary" data-testid="pool-discover" :disabled="busy" @click="discoverAll">{{ discovering ? '正在获取模型…' : '批量获取模型' }}</button></div>
        <p class="text-xs text-gray-500">只请求上游模型列表；是否能实际调用以本站权限与真实请求为准。获取失败的账号不会提交。</p>
        <div data-testid="pool-account-grid" class="grid items-start gap-4 md:grid-cols-2 xl:grid-cols-3">
          <article v-for="row in rows" :key="row.localId" data-testid="pool-account-card" class="min-w-0 overflow-hidden rounded-2xl border bg-white shadow-sm dark:bg-dark-800" :class="row.error ? 'border-red-200 dark:border-red-900/50' : 'border-gray-200 dark:border-dark-700'">
            <div class="h-1" :class="row.created ? 'bg-emerald-500' : row.error ? 'bg-red-500' : row.models.length ? 'bg-blue-500' : 'bg-gray-300 dark:bg-dark-600'" />
            <div class="space-y-4 p-4">
              <div class="flex items-center justify-between gap-3"><span class="text-xs font-medium text-gray-500">账号 {{ rows.indexOf(row) + 1 }}</span><span class="rounded-full px-2.5 py-1 text-xs" :class="row.created ? 'bg-emerald-50 text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300' : row.error ? 'bg-red-50 text-red-700 dark:bg-red-900/30 dark:text-red-300' : 'bg-gray-100 text-gray-600 dark:bg-dark-700 dark:text-dark-300'">{{ row.created ? `已创建 #${row.accountId}` : row.loading ? '获取中…' : row.error ? '获取失败' : row.models.length ? '模型已就绪' : '待获取模型' }}</span></div>
              <input v-model.trim="row.name" class="input w-full font-medium" aria-label="账号名称" maxlength="128" :disabled="busy || row.created" />
              <p class="break-all text-xs text-gray-500">{{ row.baseUrl }}</p>
              <div class="flex items-baseline gap-1.5"><span class="text-3xl font-semibold tabular-nums text-gray-900 dark:text-white">{{ row.selected.length }}</span><span class="text-sm text-gray-500">/ {{ row.models.length }} 个模型已选择</span></div>
              <div v-if="row.models.length" class="flex flex-wrap gap-1.5"><span v-for="model in row.selected.slice(0, 6)" :key="model" class="max-w-full break-all rounded-lg bg-blue-50 px-2 py-1 text-xs text-blue-700 dark:bg-blue-900/20 dark:text-blue-300">{{ model }}</span><span v-if="row.selected.length > 6" class="rounded-lg bg-gray-100 px-2 py-1 text-xs text-gray-500 dark:bg-dark-700">另有 {{ row.selected.length - 6 }} 个</span></div>
              <p v-if="row.error" role="alert" class="break-words text-sm text-red-600">{{ row.error }}</p>
              <p v-if="row.warning" class="rounded-lg bg-amber-50 p-2 text-xs text-amber-700 dark:bg-amber-900/20 dark:text-amber-300">{{ row.warning }}</p>
              <p v-if="row.billingLoading" class="text-xs text-gray-500">正在获取上游声明倍率…</p>
              <p v-else-if="row.declaredRate != null" data-testid="pool-declared-rate" class="text-sm text-emerald-700 dark:text-emerald-300">上游声明倍率 <span class="font-semibold tabular-nums">{{ multiplier(row.declaredRate) }}×</span></p>
              <div class="flex flex-wrap gap-2"><button class="btn btn-secondary text-xs" :disabled="busy || row.created" @click="discover(row)">{{ row.models.length ? '重新获取模型' : '获取模型' }}</button><button class="btn btn-secondary text-xs" :disabled="busy" @click="remove(row.localId)">移出列表</button></div>
            </div>
            <details v-if="row.models.length && !row.created" class="border-t border-gray-100 dark:border-dark-700"><summary class="cursor-pointer px-4 py-3 text-sm font-medium text-gray-600 hover:bg-gray-50 dark:text-dark-200 dark:hover:bg-dark-700/50">选择模型（{{ row.selected.length }} / {{ row.models.length }}）</summary><div class="space-y-3 border-t border-gray-100 p-4 dark:border-dark-700"><input v-model.trim="row.modelSearch" class="input w-full text-xs" aria-label="搜索模型" placeholder="搜索模型名称" /><div class="flex gap-3 text-xs"><button class="text-blue-600 dark:text-blue-400" :disabled="busy" @click="row.selected = [...row.models]">全选</button><button class="text-gray-500" :disabled="busy" @click="row.selected = []">清空</button></div><div class="flex max-h-60 flex-wrap gap-2 overflow-auto"><label v-for="model in filteredModels(row)" :key="model" class="inline-flex max-w-full cursor-pointer items-start gap-2 rounded-lg border px-2.5 py-1.5 text-xs" :class="row.selected.includes(model) ? 'border-blue-200 bg-blue-50 text-blue-700 dark:border-blue-900 dark:bg-blue-900/20 dark:text-blue-300' : 'border-gray-200 text-gray-600 dark:border-dark-600 dark:text-dark-300'"><input v-model="row.selected" type="checkbox" :value="model" :disabled="busy" class="mt-0.5 shrink-0" /><span class="break-all">{{ model }}</span></label><p v-if="!filteredModels(row).length" class="text-xs text-gray-500">没有匹配的模型</p></div></div></details>
          </article>
        </div>
      </section>
      <section class="space-y-4 rounded-2xl border border-gray-200 bg-white p-5 dark:border-dark-700 dark:bg-dark-800">
        <div class="flex flex-wrap items-center justify-between gap-3"><h2 class="font-semibold">3. 选择本站已有分组</h2><button class="btn btn-secondary" :disabled="coverageLoading" @click="loadCoverage">刷新号池</button></div>
        <p v-if="!groups.length" class="text-sm text-gray-500">{{ groupsLoading ? '正在加载分组…' : '没有可用分组，请先在分组管理中创建。' }}</p>
        <div class="grid gap-3 sm:grid-cols-[1fr_15rem]"><label class="text-sm">搜索分组<input v-model.trim="groupSearch" data-testid="pool-group-search" class="input mt-1 w-full" placeholder="输入分组名称、编号或协议" /></label><label class="text-sm">协议筛选<select v-model="groupProtocol" data-testid="pool-group-protocol" class="input mt-1 w-full"><option value="">全部协议</option><option v-for="item in groupProtocols" :key="item.value" :value="item.value">{{ item.label }}</option></select></label></div>
        <div class="flex flex-wrap items-center gap-2 text-xs text-gray-500"><span>已选 {{ groupIds.length }} 个 · 当前显示 {{ filteredGroups.length }} / {{ groups.length }} 个</span><button v-if="groupSearch || groupProtocol" class="text-blue-600 dark:text-blue-400" @click="groupSearch = ''; groupProtocol = ''">清除筛选</button><button v-for="group in selectedGroups" :key="group.id" class="inline-flex max-w-full items-center gap-2 rounded-full bg-blue-50 px-3 py-1 text-blue-700 dark:bg-blue-900/20 dark:text-blue-300" :aria-label="`取消选择分组 ${group.name}`" :disabled="busy" @click="groupIds = groupIds.filter(id => id !== group.id)"><span class="truncate">{{ group.name }}</span><span aria-hidden="true">×</span></button></div>
        <p v-if="groups.length && !filteredGroups.length" class="py-5 text-center text-sm text-gray-500">没有匹配的分组，请调整名称或协议筛选。</p>
        <div class="grid gap-3 md:grid-cols-2 xl:grid-cols-3"><label v-for="group in filteredGroups" :key="group.id" data-testid="pool-group-card" class="pool-group-card flex cursor-pointer items-start gap-3 rounded-xl border p-4 text-gray-900 transition-colors dark:text-gray-100" :class="{ 'pool-group-card-selected': groupIds.includes(group.id) }" :style="{ '--pool-group-accent': platformAccentColor(group.platform) }"><input v-model="groupIds" type="checkbox" :value="group.id" :disabled="busy" class="mt-1 shrink-0" /><div class="min-w-0 flex-1 space-y-2"><div class="flex flex-wrap items-center justify-between gap-2"><span class="break-words font-medium">{{ group.name }} <span class="text-xs font-normal text-gray-400">#{{ group.id }}</span></span><span class="rounded-full bg-emerald-50 px-2.5 py-1 text-xs font-medium text-emerald-700 dark:bg-emerald-900/30 dark:text-emerald-300">计费倍率 {{ multiplier(group.rate_multiplier) }}×</span></div><p class="text-xs text-gray-500">{{ protocolLabel(group) }}</p><p v-if="group.peak_rate_enabled" class="text-xs text-amber-700 dark:text-amber-300">高峰加乘 {{ multiplier(group.peak_rate_multiplier) }}× · {{ group.peak_start }}–{{ group.peak_end }}</p><template v-if="coverage[group.id]"><p class="text-sm">可用账号 {{ coverage[group.id].available_accounts }} / 全部 {{ coverage[group.id].total_accounts }} · 可用模型 {{ coverage[group.id].available_models }} / 全部 {{ coverage[group.id].total_models }}</p><p v-if="coverage[group.id].uncatalogued_accounts" class="text-xs text-amber-700">{{ coverage[group.id].uncatalogued_accounts }} 个账号未配置明确模型清单，数量按已知模型统计。</p></template><p v-else-if="groupIds.includes(group.id)" class="text-xs text-gray-500">{{ coverageLoading ? '加载号池信息…' : '点击刷新号池查看覆盖' }}</p></div></label></div>
        <p class="text-xs text-gray-500">可用指当前可调度且未被隔离；按模型 ID 去重，不会发收费探测请求。下表同时列出待新增模型目前有多少账号可用。</p>
        <div v-for="id in groupIds" :key="id"><details v-if="coverage[id]?.models.length"><summary class="cursor-pointer text-sm">{{ groups.find(g => g.id === id)?.name }}：查看模型覆盖</summary><div class="mt-3 max-h-72 overflow-auto"><table class="w-full text-left text-xs"><thead><tr><th class="p-2">模型</th><th class="p-2">可用账号 / 支持账号</th><th class="p-2">分组允许</th></tr></thead><tbody><tr v-for="model in coverage[id].models" :key="model.model"><td class="break-all p-2">{{ model.model }}</td><td class="p-2" :class="model.available_accounts ? 'text-emerald-600' : 'text-amber-700'">{{ model.available_accounts }} / {{ model.total_accounts }}</td><td class="p-2">{{ model.allowed ? '允许' : '白名单未允许' }}</td></tr></tbody></table></div></details></div>
      </section>
      <section v-if="rows.length" class="space-y-4 rounded-2xl border border-gray-200 bg-white p-5 dark:border-dark-700 dark:bg-dark-800">
        <h2 class="font-semibold">4. 批量新增账号</h2>
        <div class="grid gap-4 sm:grid-cols-3"><label class="text-sm">每账号并发<input v-model.number="concurrency" data-testid="pool-concurrency" class="input mt-1 w-full" type="number" min="1" max="1000" :disabled="busy" /><span class="mt-1 block text-xs text-gray-500">默认 200，应用于本批每个新增账号。</span></label><label class="text-sm">优先级<input v-model.number="priority" class="input mt-1 w-full" type="number" min="0" max="1000" :disabled="busy" /></label><label class="text-sm">计费倍率<input v-model.number="rate" class="input mt-1 w-full" type="number" min="0" max="1000" step="0.01" :disabled="busy" /></label></div>
        <label class="flex items-start gap-2 text-sm"><input v-model="confirmMixed" type="checkbox" :disabled="busy" />允许跨平台混合分组（仅在你确认所选分组支持这些账号时勾选）</label>
        <p class="text-sm">本次将新增 {{ ready.length }} 个账号，绑定 {{ groupIds.length }} 个分组。已成功的账号不会再次提交；失败项可修正后重试。</p>
        <p class="text-xs text-gray-500">新增成功后自动获取上游声明倍率；有明确结果时显示在账号卡片中。</p>
        <button class="btn btn-primary" data-testid="pool-create" :disabled="busy || !ready.length || !groupIds.length" @click="submit">{{ billingProbing ? '正在获取上游声明倍率…' : submitting ? '正在新增…' : `新增 ${ready.length} 个账号` }}</button>
      </section>
    </div>
  </AppLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import AppLayout from '@/components/layout/AppLayout.vue'
import { getAll } from '@/api/admin/groups'
import { batchCreate, probeUpstreamBilling, syncUpstreamModelsPreview } from '@/api/admin/accounts'
import { getPoolCoverage, type PoolCoverage } from '@/api/admin/accountPool'
import { CONCRETE_PLATFORM_OPTIONS } from '@/constants/platforms'
import { parsePoolRows, poolError, poolModelWarning, type PoolInputRow } from '@/utils/accountPool'
import { platformAccentColor } from '@/utils/platformColors'
import type { AccountPlatform, AdminGroup } from '@/types'

interface Row extends PoolInputRow { localId: number; models: string[]; selected: string[]; modelSearch: string; loading: boolean; created: boolean; accountId?: number; error: string; warning: string; billingLoading?: boolean; declaredRate?: number }
const platforms = computed(() => CONCRETE_PLATFORM_OPTIONS.filter(item => ['openai', 'anthropic', 'gemini', 'grok', 'ollama'].includes(item.value)))
const platform = ref<AccountPlatform>('openai'), baseUrl = ref(''), prefix = ref('上游'), input = ref('')
const rows = ref<Row[]>([]), groups = ref<AdminGroup[]>([]), groupIds = ref<number[]>([]), coverage = ref<Record<number, PoolCoverage>>({})
const concurrency = ref(200), priority = ref(0), rate = ref(1), confirmMixed = ref(false)
const groupSearch = ref(''), groupProtocol = ref(''), billingProbing = ref(false)
const protocolNames: Record<string, string> = { openai: 'OpenAI · Responses / Chat Completions', anthropic: 'Claude · Messages', gemini: 'Gemini · 原生协议', grok: 'Grok · OpenAI 兼容协议', ollama: 'Ollama · 原生协议', antigravity: 'Antigravity · Claude / Gemini', composite: '组合分组 · 多协议' }
function protocolLabel(group: AdminGroup) { return (protocolNames[group.platform] || group.platform) + (group.platform === 'openai' && group.allow_messages_dispatch ? ' / Messages' : '') }
const groupProtocols = computed(() => [...new Set(groups.value.map(group => group.platform))].map(value => ({ value, label: protocolNames[value] || value })))
const filteredGroups = computed(() => {
  const terms = groupSearch.value.toLocaleLowerCase().split(/\s+/).filter(Boolean)
  return groups.value.filter(group => (!groupProtocol.value || group.platform === groupProtocol.value) && terms.every(term => `${group.name} ${group.id} ${group.platform} ${protocolLabel(group)}`.toLocaleLowerCase().includes(term)))
})
const selectedGroups = computed(() => groups.value.filter(group => groupIds.value.includes(group.id)))
function multiplier(value?: number) { return typeof value === 'number' && Number.isFinite(value) ? Number(value.toPrecision(12)).toString() : '—' }
function filteredModels(row: Row) { return row.models.filter(model => model.toLocaleLowerCase().includes(row.modelSearch.toLocaleLowerCase())) }
const discovering = ref(false), submitting = ref(false), coverageLoading = ref(false), groupsLoading = ref(false), error = ref(''), notice = ref('')
const busy = computed(() => discovering.value || submitting.value || rows.value.some(row => row.loading))
const ready = computed(() => rows.value.filter(row => !row.created && row.models.length && row.selected.length))
const modelIds = computed(() => [...new Set(rows.value.flatMap(row => row.selected))].sort())
const controller = new AbortController()
let sequence = 0, coverageVersion = 0, timer: ReturnType<typeof setTimeout> | undefined
function prepare() {
  try {
    if (rows.value.length) throw new Error('请先清空现有列表，再生成新一批账号')
    rows.value = parsePoolRows(input.value, baseUrl.value, prefix.value).map(row => ({ ...row, localId: ++sequence, models: [], selected: [], modelSearch: '', loading: false, created: false, error: '', warning: '' }))
    input.value = ''; error.value = ''; notice.value = '账号列表已生成，请获取模型。'
  } catch (err) { error.value = poolError(err) }
}
function reset() { rows.value = []; input.value = ''; error.value = ''; notice.value = '' }
function remove(id: number) { rows.value = rows.value.filter(row => row.localId !== id) }
async function discover(row: Row) {
  row.loading = true; row.error = ''; row.warning = ''
  try {
    const result = await syncUpstreamModelsPreview({ platform: platform.value, type: 'apikey', base_url: row.baseUrl, api_key: row.apiKey })
    if (result.discovery_source === 'configured_fallback') throw new Error('上游没有返回真实模型列表，请检查地址和 Key 后重试')
    row.models = [...new Set(result.models.filter(model => model && model.length <= 200))].slice(0, 2000)
    if (!row.models.length) throw new Error('上游没有返回模型，请检查地址和 Key')
    row.selected = [...row.models]; row.warning = (result.warnings || []).map(poolModelWarning).join('；')
  } catch (err) { row.models = []; row.selected = []; row.error = poolError(err).split(row.apiKey).join('[redacted]') }
  finally { row.loading = false }
}
async function discoverAll() {
  discovering.value = true; error.value = ''; notice.value = ''
  const pending = rows.value.filter(row => !row.created); let index = 0
  try { await Promise.all(Array.from({ length: Math.min(4, pending.length) }, async () => { while (index < pending.length) { await discover(pending[index++]) } })) }
  finally { discovering.value = false; notice.value = `模型获取完成，${ready.value.length} 个账号可提交。` }
}
async function loadCoverage() {
  const version = ++coverageVersion; coverageLoading.value = true
  try {
    const results = await Promise.all(groupIds.value.map(async id => [id, await getPoolCoverage(id, modelIds.value.slice(0, 2000), controller.signal)] as const))
    if (version === coverageVersion) coverage.value = Object.fromEntries(results)
  } catch (err) { if (!controller.signal.aborted && version === coverageVersion) error.value = poolError(err) }
  finally { if (version === coverageVersion) coverageLoading.value = false }
}
async function submit() {
  if (busy.value) return
  error.value = ''; notice.value = ''
  if (![concurrency.value, priority.value].every(Number.isInteger) || concurrency.value < 1 || concurrency.value > 1000 || priority.value < 0 || priority.value > 1000 || !Number.isFinite(rate.value) || rate.value < 0 || rate.value > 1000) { error.value = '请检查并发、优先级和倍率'; return }
  const pending = [...ready.value]
  if (!pending.length || !groupIds.value.length || pending.some(row => !row.name.trim())) { error.value = '请填写名称、选择模型和分组'; return }
  submitting.value = true
  try {
    const result = await batchCreate(pending.map(row => ({ name: row.name.trim(), platform: platform.value, type: 'apikey', credentials: { base_url: row.baseUrl, api_key: row.apiKey, model_mapping: Object.fromEntries(row.selected.map(model => [model, model])) }, group_ids: [...groupIds.value], concurrency: concurrency.value, priority: priority.value, rate_multiplier: rate.value, confirm_mixed_channel_risk: confirmMixed.value })))
    const created: Row[] = []
    pending.forEach((row, index) => { const item = result.results[index]; if (item?.success) { row.created = true; row.accountId = item.id; row.apiKey = ''; row.error = ''; if (item.id) created.push(row) } else { row.error = poolError(item?.error || '未返回明确结果，请先核对账号管理').split(row.apiKey).join('[已隐藏]') } })
    notice.value = `新增成功 ${result.success} 个，失败 ${result.failed} 个。`
    await Promise.all([loadCoverage(), discoverBilling(created)])
  } catch (err) { error.value = poolError(err); notice.value = '如请求超时，请先在账号管理核对结果，再操作重试。' }
  finally { submitting.value = false }
}
async function discoverBilling(created: Row[]) {
  if (!created.length) return
  billingProbing.value = true
  let index = 0
  try {
    await Promise.all(Array.from({ length: Math.min(3, created.length) }, async () => {
      while (index < created.length && !controller.signal.aborted) {
        const row = created[index++]; row.billingLoading = true
        try {
          const result = await probeUpstreamBilling(row.accountId!, controller.signal)
          const value = result.snapshot?.data?.effective_rate_multiplier
          if (result.account_id === row.accountId && result.snapshot?.status === 'ok' && typeof value === 'number' && Number.isFinite(value) && value >= 0) row.declaredRate = value
        } catch { /* Optional upstream declarations never change a successful creation. */ }
        finally { row.billingLoading = false }
      }
    }))
  } finally { billingProbing.value = false }
}
watch([groupIds, modelIds], () => { if (timer) clearTimeout(timer); timer = setTimeout(() => { void loadCoverage() }, 350) }, { deep: true })
onMounted(async () => { groupsLoading.value = true; try { groups.value = await getAll() } catch (err) { error.value = poolError(err) } finally { groupsLoading.value = false } })
onUnmounted(() => { controller.abort(); if (timer) clearTimeout(timer); rows.value.forEach(row => { row.apiKey = '' }); input.value = '' })
</script>

<style scoped>
.pool-group-card {
  --pool-group-surface: #fff;
  --pool-group-fill: 14%;
  --pool-group-border: 40%;
  background-color: color-mix(in srgb, var(--pool-group-accent) var(--pool-group-fill), var(--pool-group-surface));
  border-color: color-mix(in srgb, var(--pool-group-accent) var(--pool-group-border), var(--pool-group-surface));
}

.pool-group-card:hover {
  --pool-group-fill: 20%;
}

.pool-group-card-selected,
.pool-group-card-selected:hover {
  --pool-group-fill: 26%;
  --pool-group-border: 100%;
  box-shadow: 0 0 0 1px var(--pool-group-accent);
}

.pool-group-card input {
  accent-color: var(--pool-group-accent);
}

.dark .pool-group-card {
  --pool-group-surface: #1e293b;
  --pool-group-fill: 20%;
  --pool-group-border: 60%;
}

.dark .pool-group-card:hover {
  --pool-group-fill: 26%;
}

.dark .pool-group-card-selected,
.dark .pool-group-card-selected:hover {
  --pool-group-fill: 32%;
  --pool-group-border: 100%;
}
</style>
