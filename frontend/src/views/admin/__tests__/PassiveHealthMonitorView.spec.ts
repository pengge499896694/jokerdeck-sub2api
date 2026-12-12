import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import PassiveHealthMonitorView from '../PassiveHealthMonitorView.vue'

const mocks = vi.hoisted(() => ({ get: vi.fn(), save: vi.fn(), email: vi.fn(), groups: vi.fn() }))
vi.mock('@/api/admin/healthMonitor', () => ({ getPassiveHealthRecords: mocks.get, configurePassiveHealthMonitor: mocks.save, sendHealthMonitorTestEmail: mocks.email, getHealthEmailRecords: async () => [], deleteHealthEmailRecords: vi.fn() }))
vi.mock('@/api/admin/groups', () => ({ getAll: mocks.groups }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('vue-i18n', async () => { const { ref } = await import('vue'); return { useI18n: () => ({ t: (key: string) => key, locale: ref('zh-CN') }) } })
const initial = {
  config: { enabled: true, min_floor_ms: 30000, hard_ceiling_ms: 90000, breach_streak: 3, baseline_factor: 3, global_protect_ratio: 0.5, auto_restore_minutes: 30 },
  recipient: 'admin@example.com', notification_group_ids: [7], total: 1, page: 1, page_size: 20,
  items: [{ id: 1, account_id: 8, account_name: 'Account eight', group_names: 'Group seven', model: 'text-model', event: 'auto_disabled', ttft_ms: 45000, threshold_ms: 30000, breach_streak: 3, detail: 'Slow first token', created_at: '2026-12-12T01:00:00Z', breach_ratio: 0 }]
}
beforeEach(() => {
  vi.useFakeTimers(); vi.clearAllMocks()
  mocks.get.mockResolvedValue(structuredClone(initial))
  mocks.groups.mockResolvedValue([{ id: 7, name: 'Group seven' }])
  mocks.save.mockImplementation(async value => ({ config: { passive: value.config, recipient: value.recipient, notification_group_ids: value.notification_group_ids } }))
})
afterEach(() => { vi.useRealTimers() })
describe('PassiveHealthMonitorView', () => {
  it('shows actions and sampling tabs without starting extra probes', async () => {
    const wrapper = mount(PassiveHealthMonitorView); await flushPromises()
    expect(wrapper.text()).toContain('Account eight')
    expect(wrapper.text()).toContain('Slow first token')
    expect(wrapper.text()).toContain('45000 / 30000 ms')
    await wrapper.get('[data-testid="passive-tab-samples"]').trigger('click'); await flushPromises()
    expect(mocks.get).toHaveBeenLastCalledWith(expect.objectContaining({ kind: 'samples', page: 1 }), expect.any(AbortSignal))
    expect(mocks.save).not.toHaveBeenCalled()
    expect(mocks.email).not.toHaveBeenCalled()
    wrapper.unmount()
  })
  it('preserves unsaved passive settings during polling and saves them independently', async () => {
    const wrapper = mount(PassiveHealthMonitorView); await flushPromises()
    await wrapper.get('[data-testid="passive-enabled"]').setValue(false)
    await wrapper.get('[data-testid="passive-min_floor_ms"]').setValue(45000)
    await vi.advanceTimersByTimeAsync(15000); await flushPromises()
    expect((wrapper.get('[data-testid="passive-enabled"]').element as HTMLInputElement).checked).toBe(false)
    await wrapper.get('form').trigger('submit'); await flushPromises()
    expect(mocks.save).toHaveBeenCalledWith({ config: { ...initial.config, enabled: false, min_floor_ms: 45000 }, recipient: initial.recipient, notification_group_ids: [7] })
    wrapper.unmount()
  })
  it('reports record lookup errors', async () => {
    mocks.get.mockRejectedValue(new Error('邮件记录查询失败'))
    const wrapper = mount(PassiveHealthMonitorView); await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain('邮件记录查询失败')
    wrapper.unmount()
  })
  it('reloads the newly selected tab after an in-flight lookup finishes', async () => {
    let finish!: (value: typeof initial) => void
    mocks.get.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
    const wrapper = mount(PassiveHealthMonitorView); await flushPromises()
    await wrapper.get('[data-testid="passive-tab-samples"]').trigger('click')
    finish(structuredClone(initial)); await flushPromises()
    expect(mocks.get).toHaveBeenLastCalledWith(expect.objectContaining({ kind: 'samples' }), expect.any(AbortSignal))
    wrapper.unmount()
  })
})
