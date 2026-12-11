import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import GroupHealthView from '../GroupHealthView.vue'

const mocks = vi.hoisted(() => ({ get: vi.fn() }))
vi.mock('@/api/healthMonitor', () => ({ getGroupHealthOverview: mocks.get }))
vi.mock('vue-i18n', async () => {
  const { ref } = await import('vue')
  return { useI18n: () => ({ t: (key: string) => key, locale: ref('zh-CN') }) }
})
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
beforeEach(() => { vi.useFakeTimers(); vi.clearAllMocks() })
afterEach(() => { vi.useRealTimers() })

describe('GroupHealthView', () => {
  it('shows tokens without any cost or account management controls', async () => {
    mocks.get.mockResolvedValue({ checked_at: null, groups: [], usage: { input_tokens: 20, output_tokens: 5, cached_tokens: 0, requests: 1, reported_requests: 1, cost_usd: 9.99, priced_requests: 1 } })
    const wrapper = mount(GroupHealthView); await flushPromises()
    expect(wrapper.text()).toContain('25 token'); expect(wrapper.text()).not.toContain('USD'); expect(wrapper.text()).not.toContain('9.99')
    expect(wrapper.find('[data-testid="user-probe-token-total"]').exists()).toBe(true)
    expect(wrapper.text()).not.toContain('admin.accounts.healthMonitor.inputTokens')
    expect(wrapper.text()).not.toContain('admin.accounts.healthMonitor.reportedRequests')
    expect(wrapper.find('[data-testid="monitor-delete-8"]').exists()).toBe(false)
    wrapper.unmount()
  })
  it('shows a running scan while retaining old results then updates the completed timestamp automatically', async () => {
    const previous = { enabled: true, running: true, started_at: '2026-12-10T09:04:07Z', checked_at: '2026-12-10T08:49:07Z', groups: [] }
    mocks.get.mockResolvedValueOnce(previous).mockResolvedValue({ ...previous, running: false, checked_at: '2026-12-10T09:09:00Z' })
    const wrapper = mount(GroupHealthView); await flushPromises()
    expect(wrapper.get('[data-testid="monitor-run-status"]').text()).toContain('admin.accounts.healthMonitor.running')
    expect(wrapper.text()).toContain('admin.accounts.healthMonitor.runningHint')
    expect(wrapper.text()).toContain(new Date(previous.checked_at).toLocaleString('zh-CN'))
    await vi.advanceTimersByTimeAsync(15000); await flushPromises()
    // 定时巡检已取消：空闲状态显示"被动监控中"，且不再出现"下次巡检"。
    expect(wrapper.get('[data-testid="monitor-run-status"]').text()).toContain('admin.accounts.healthMonitor.passiveWatch')
    expect(wrapper.text()).not.toContain('admin.accounts.healthMonitor.nextRun')
    expect(wrapper.text()).not.toContain('admin.accounts.healthMonitor.runningHint')
    expect(wrapper.text()).toContain(new Date('2026-12-10T09:09:00Z').toLocaleString('zh-CN'))
    wrapper.unmount()
  })
  it('shows only summary cards and red/green model states without administrator controls or account details', async () => {
    mocks.get.mockResolvedValue({ checked_at: '2026-12-10T07:00:00Z', groups: [{ id: 1, name: 'GPT group', total: 20, healthy: 10, checked: true, models: [{ model_id: 'gpt-6.2sol', status: 'available' }, { model_id: 'gpt-6.1-sol', status: 'unavailable' }], usage: { input_tokens: 10, output_tokens: 2, cached_tokens: 0, requests: 3, reported_requests: 1 }, accounts: [{ name: 'private-account', error: 'private-error' }], notification_error: 'private-smtp' }] })
    const wrapper = mount(GroupHealthView); await flushPromises()
    expect(wrapper.findAll('[data-testid="health-group-card"]')).toHaveLength(1)
    expect(wrapper.get('[data-testid="health-account-count"]').text()).toContain('10')
    expect(wrapper.get('[data-testid="health-account-count"]').text()).toContain('/ 20')
    expect(wrapper.get('[data-model="gpt-6.2sol"]').classes()).toContain('text-emerald-700')
    expect(wrapper.get('[data-model="gpt-6.1-sol"]').classes()).toContain('text-red-700')
    expect(wrapper.find('[data-testid="health-account-details"]').exists()).toBe(false)
    expect(wrapper.find('form').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('admin.accounts.healthMonitor.groupUsage')
    expect(wrapper.text()).not.toContain('admin.accounts.healthMonitor.missingUsage')
    for (const secret of ['private-account', 'private-error', 'private-smtp']) expect(wrapper.text()).not.toContain(secret)
    wrapper.unmount()
  })
  it('renders untested models as pending and stops polling when unmounted', async () => {
    mocks.get.mockResolvedValue({ checked_at: null, groups: [{ id: 1, name: 'pending group', total: 20, healthy: 0, checked: false, models: [{ model_id: 'gpt-6.2sol', status: 'unknown' }] }] })
    const wrapper = mount(GroupHealthView); await flushPromises()
    expect(wrapper.get('[data-testid="health-account-count"]').text()).toContain('—')
    expect(wrapper.get('[data-model="gpt-6.2sol"]').attributes('data-status')).toBe('unknown')
    await vi.advanceTimersByTimeAsync(15000); await flushPromises()
    expect(mocks.get).toHaveBeenCalledTimes(2)
    wrapper.unmount(); await vi.advanceTimersByTimeAsync(15000)
    expect(mocks.get).toHaveBeenCalledTimes(2)
  })
})
