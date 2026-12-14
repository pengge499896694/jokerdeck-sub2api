import { describe, expect, it, vi } from 'vitest'
import { mount } from '@vue/test-utils'
import HealthGroupBrowser from '../HealthGroupBrowser.vue'
import GroupHealthCard from '../GroupHealthCard.vue'
import type { GroupHealthSummary } from '@/api/healthMonitor'

vi.mock('vue-i18n', async () => {
  const { ref } = await import('vue')
  return { useI18n: () => ({ t: (key: string) => key, locale: ref('zh-CN') }) }
})

const groups: GroupHealthSummary[] = [
  { id: 1, name: 'Claude basic', platform: 'anthropic', rate_multiplier: 1, total: 2, healthy: 1, models: [{ model_id: 'claude-fable-5-2', status: 'unavailable' }, { model_id: 'claude-fable-5.2', status: 'available' }, { model_id: 'claude-fable-5-1', status: 'unknown' }] },
  { id: 2, name: 'Claude premium', platform: 'anthropic', rate_multiplier: 4, total: 1, healthy: 1, models: [{ model_id: 'claude-sonnet-5', status: 'available' }] },
  { id: 3, name: 'GPT pool', platform: 'openai', rate_multiplier: 0.5, total: 1, healthy: 1, models: [{ model_id: 'gpt-6.1-sol', status: 'available' }] },
  { id: 4, name: 'DeepSeek pool', platform: 'deepseek', rate_multiplier: 0, total: 1, healthy: 0, models: [] },
  { id: 5, name: 'Gemini pool', platform: 'gemini', rate_multiplier: 2, total: 1, healthy: 0, models: [] }
]

describe('HealthGroupBrowser', () => {
  it('defaults to all protocols, separates sections and sorts groups by descending rate', () => {
    const wrapper = mount(HealthGroupBrowser, { props: { groups } })
    expect(wrapper.get('[data-testid="health-protocol-all"]').attributes('aria-selected')).toBe('true')
    expect(wrapper.findAll('[data-testid="health-group-card"]')).toHaveLength(5)
    expect(wrapper.get('[data-testid="health-section-anthropic"]').findAll('article h2').map(header => header.text())).toEqual(['Claude premium', 'Claude basic'])
    expect(wrapper.get('[data-testid="health-section-domestic"]').text()).toContain('DeepSeek pool')
    expect(wrapper.get('[data-testid="health-section-other"]').text()).toContain('Gemini pool')
    expect(wrapper.get('[data-testid="health-protocol-anthropic"]').classes()).toContain('text-orange-700')
    expect(wrapper.get('[data-testid="health-protocol-openai"]').classes()).toContain('text-emerald-700')
    expect(wrapper.findAll('[data-model="claude-fable-5-2"]')).toHaveLength(1)
    expect(wrapper.get('[data-model="claude-fable-5-2"]').attributes('data-status')).toBe('available')
    expect(wrapper.text()).toContain('0x')
  })

  it('combines model and group searches and supports viewing one group and clearing filters', async () => {
    const wrapper = mount(HealthGroupBrowser, { props: { groups } })
    await wrapper.get('[data-testid="health-model-search"]').setValue(' CLAUDE-FABLE-5.2 ')
    expect(wrapper.findAll('article h2').map(header => header.text())).toEqual(['Claude basic'])
    expect(wrapper.find('[data-model="claude-fable-5-1"]').exists()).toBe(false)
    await wrapper.get('[data-testid="health-group-search"]').setValue('premium')
    expect(wrapper.find('[data-testid="health-no-matches"]').exists()).toBe(true)
    await wrapper.get('[data-testid="health-clear-filters"]').trigger('click')
    await wrapper.get('[data-testid="health-group-select"]').setValue('3')
    expect(wrapper.findAll('article h2').map(header => header.text())).toEqual(['GPT pool'])
    await wrapper.get('[data-testid="health-protocol-domestic"]').trigger('click')
    expect(wrapper.findAll('article h2').map(header => header.text())).toEqual(['DeepSeek pool'])
  })

  it('keeps filters while data refreshes and uses newly returned status and rates', async () => {
    const wrapper = mount(HealthGroupBrowser, { props: { groups } })
    await wrapper.get('[data-testid="health-protocol-openai"]').trigger('click')
    await wrapper.get('[data-testid="health-model-search"]').setValue('gpt')
    await wrapper.setProps({ groups: [{ ...groups[2], rate_multiplier: 6, models: [{ model_id: 'gpt-6.1-sol', status: 'unavailable' }] }] })
    expect(wrapper.get('[data-testid="health-protocol-openai"]').attributes('aria-selected')).toBe('true')
    expect(wrapper.get('[data-model="gpt-6.1-sol"]').attributes('data-status')).toBe('unavailable')
    expect(wrapper.get('[data-testid="health-group-rate"]').text()).toBe('6x')
  })

  it('collapses long model lists, expands them and shows matching models beyond the limit', async () => {
    const group = { ...groups[2], models: Array.from({ length: 40 }, (_, index) => ({ model_id: `model-${index}`, status: 'available' as const })) }
    const wrapper = mount(GroupHealthCard, { props: { group, showUsageDetails: false } })
    expect(wrapper.findAll('[data-model]')).toHaveLength(12)
    await wrapper.get('[data-testid="health-expand-models"]').trigger('click')
    expect(wrapper.findAll('[data-model]')).toHaveLength(40)
    await wrapper.get('[data-testid="health-expand-models"]').trigger('click')
    await wrapper.setProps({ modelQuery: 'model-39' })
    expect(wrapper.findAll('[data-model]')).toHaveLength(1)
    expect(wrapper.get('[data-model="model-39"]').exists()).toBe(true)
  })
})
