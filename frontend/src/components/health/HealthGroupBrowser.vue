<template>
  <section class="space-y-5" data-testid="health-group-browser">
    <div class="space-y-4 rounded-2xl border border-gray-200 bg-white p-4 dark:border-dark-700 dark:bg-dark-800">
      <div class="flex flex-wrap gap-2" role="tablist" :aria-label="t('admin.accounts.healthMonitor.protocolFilter')">
        <button v-for="tab in tabs" :key="tab.value" type="button" role="tab" :aria-selected="provider === tab.value" :data-testid="`health-protocol-${tab.value}`" class="inline-flex items-center gap-2 rounded-xl border px-4 py-2 text-sm font-medium transition-colors focus-visible:outline focus-visible:outline-2 focus-visible:outline-offset-2" :class="[tab.value === 'all' ? 'border-gray-200 bg-gray-50 text-gray-700 dark:border-dark-600 dark:bg-dark-700 dark:text-dark-100' : HEALTH_PROVIDER_CLASSES[tab.value], provider === tab.value ? 'ring-2 ring-current ring-offset-2 dark:ring-offset-dark-800' : 'opacity-70 hover:opacity-100']" @click="selectProvider(tab.value)">
          <PlatformIcon v-if="tab.value === 'anthropic' || tab.value === 'openai'" :platform="tab.value" size="sm" />
          {{ tab.label }}<span class="rounded-md bg-black/5 px-1.5 text-xs tabular-nums dark:bg-white/10">{{ tab.count }}</span>
        </button>
      </div>
      <div class="grid gap-3 sm:grid-cols-2 lg:grid-cols-3">
        <label class="text-xs font-medium text-gray-500 dark:text-dark-300">{{ t('admin.accounts.healthMonitor.searchModel') }}
          <input v-model="modelQuery" data-testid="health-model-search" type="search" class="input mt-1 w-full" :placeholder="t('admin.accounts.healthMonitor.searchModelPlaceholder')" />
        </label>
        <label class="text-xs font-medium text-gray-500 dark:text-dark-300">{{ t('admin.accounts.healthMonitor.searchGroup') }}
          <input v-model="groupQuery" data-testid="health-group-search" type="search" class="input mt-1 w-full" :placeholder="t('admin.accounts.healthMonitor.searchGroupPlaceholder')" />
        </label>
        <label class="text-xs font-medium text-gray-500 dark:text-dark-300">{{ t('admin.accounts.healthMonitor.groupView') }}
          <select v-model="selectedGroup" data-testid="health-group-select" class="input mt-1 w-full">
            <option value="all">{{ t('admin.accounts.healthMonitor.allGroups') }}</option>
            <option v-for="group in groupOptions" :key="group.id" :value="String(group.id)">{{ group.name }}{{ group.rate_multiplier != null ? ` · ${group.rate_multiplier}x` : '' }}</option>
          </select>
        </label>
      </div>
      <div class="flex flex-wrap items-center justify-between gap-2 text-xs text-gray-500 dark:text-dark-300">
        <span>{{ t('admin.accounts.healthMonitor.browserCount', { count: filtered.length, total: groups.length }) }} · {{ t('admin.accounts.healthMonitor.rateDescending') }}</span>
        <button v-if="provider !== 'all' || modelQuery || groupQuery || selectedGroup !== 'all'" data-testid="health-clear-filters" class="font-medium text-primary-600 hover:underline dark:text-primary-400" type="button" @click="reset">{{ t('admin.accounts.healthMonitor.clearFilters') }}</button>
      </div>
    </div>
    <p class="text-xs leading-6 text-gray-500 dark:text-dark-300">{{ t('admin.accounts.healthMonitor.availabilityRule') }}</p>
    <section v-for="section in sections" :key="section.provider" :data-testid="`health-section-${section.provider}`" class="space-y-4">
      <header class="flex items-center gap-3 border-b border-gray-200 pb-3 dark:border-dark-700">
        <h2 class="inline-flex items-center gap-2 rounded-lg border px-3 py-1.5 text-sm font-semibold" :class="HEALTH_PROVIDER_CLASSES[section.provider]">{{ t(`admin.accounts.healthMonitor.protocols.${section.provider}`) }}</h2>
        <span class="text-xs text-gray-400">{{ t('admin.accounts.healthMonitor.sectionCount', { count: section.groups.length }) }}</span>
      </header>
      <div class="grid items-start gap-5 md:grid-cols-2 xl:grid-cols-3">
        <GroupHealthCard v-for="group in section.groups" :key="group.id" :group="group" :show-usage-details="showUsageDetails" :model-query="modelQuery">
          <template v-if="$slots.actions" #actions><slot name="actions" :group="group" /></template>
          <template v-if="$slots.accounts" #default><slot name="accounts" :group="group" /></template>
        </GroupHealthCard>
      </div>
    </section>
    <p v-if="!filtered.length" data-testid="health-no-matches" class="rounded-2xl border border-dashed border-gray-200 p-10 text-center text-gray-500 dark:border-dark-700">{{ t(groups.length ? 'admin.accounts.healthMonitor.noMatchingGroups' : 'admin.accounts.healthMonitor.noVisibleGroups') }}</p>
  </section>
</template>

<script setup lang="ts" generic="T extends GroupHealthSummary">
import { computed, ref } from 'vue'
import { useI18n } from 'vue-i18n'
import type { GroupHealthSummary } from '@/api/healthMonitor'
import PlatformIcon from '@/components/common/PlatformIcon.vue'
import GroupHealthCard from './GroupHealthCard.vue'
import { KEY_GROUP_PROVIDERS, type KeyGroupProvider } from '@/utils/keyGroupProviders'
import { HEALTH_PROVIDER_CLASSES, healthGroupProvider, healthModelID, mergeHealthModels, sortHealthGroups } from '@/utils/healthGroups'

const props = withDefaults(defineProps<{ groups: T[]; showUsageDetails?: boolean }>(), { showUsageDetails: false })
const { t } = useI18n()
const provider = ref<KeyGroupProvider | 'all'>('all')
const modelQuery = ref('')
const groupQuery = ref('')
const selectedGroup = ref('all')
const normalized = computed(() => sortHealthGroups(props.groups).map(group => ({ ...group, models: mergeHealthModels(group.models, group.platform) })))
const tabs = computed(() => [
  { value: 'all' as const, label: t('admin.accounts.healthMonitor.allProtocols'), count: props.groups.length },
  ...KEY_GROUP_PROVIDERS.map(value => ({ value, label: t(`admin.accounts.healthMonitor.protocols.${value}`), count: props.groups.filter(group => healthGroupProvider(group) === value).length }))
])
const groupOptions = computed(() => normalized.value.filter(group => (provider.value === 'all' || healthGroupProvider(group) === provider.value) && group.name.toLowerCase().includes(groupQuery.value.trim().toLowerCase())))
const filtered = computed(() => groupOptions.value.filter(group => (selectedGroup.value === 'all' || String(group.id) === selectedGroup.value) && (!modelQuery.value.trim() || group.models.some(model => model.model_id.includes(healthModelID(modelQuery.value, group.platform))))))
const sections = computed(() => KEY_GROUP_PROVIDERS.map(value => ({ provider: value, groups: filtered.value.filter(group => healthGroupProvider(group) === value) })).filter(section => section.groups.length))
function selectProvider(value: KeyGroupProvider | 'all') { provider.value = value; selectedGroup.value = 'all' }
function reset() { provider.value = 'all'; modelQuery.value = ''; groupQuery.value = ''; selectedGroup.value = 'all' }
</script>
