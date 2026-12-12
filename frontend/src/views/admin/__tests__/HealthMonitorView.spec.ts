import { beforeEach, afterEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import HealthMonitorView from '../HealthMonitorView.vue'

const mocks = vi.hoisted(() => ({ get: vi.fn(), configure: vi.fn(), run: vi.fn(), groups: vi.fn(), send: vi.fn(), update: vi.fn(), delete: vi.fn() }))
vi.mock('@/api/admin/groups', () => ({ getAll: mocks.groups }))
vi.mock('@/api/admin/healthMonitor', () => ({ getHealthMonitor: mocks.get, configureHealthMonitor: mocks.configure, runHealthMonitor: mocks.run, sendHealthMonitorTestEmail: mocks.send }))
vi.mock('@/api/admin/accounts', () => ({ getById: vi.fn(), update: mocks.update, deleteAccount: mocks.delete }))
vi.mock('@/api/admin/proxies', () => ({ getAll: vi.fn() }))
vi.mock('@/components/account/EditAccountModal.vue', () => ({ default: { template: '<div />' } }))
vi.mock('@/components/common/ConfirmDialog.vue', () => ({ default: { props: ['show'], emits: ['confirm', 'cancel'], template: '<div v-if="show"><button data-testid="confirm-account" @click="$emit(\'confirm\')">Confirm</button></div>' } }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key, locale: { value: 'zh-CN' } }) }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('vue-router', () => ({ RouterLink: { props: ['to'], template: '<a :href="to"><slot /></a>' } }))
const initial = {
  config: {
    enabled: true, probe_mode: 'free_first', daily_budget_limit: 1, concurrency: 10, timeout_seconds: 30,
    recipient: '499896694@qq.com', notification_group_ids: [],
    // 被动监控参数：默认值与后端 DefaultPassiveHealthConfig 对齐。
    passive: { min_floor_ms: 30000, hard_ceiling_ms: 90000, breach_streak: 3, baseline_factor: 3, global_protect_ratio: 0.5, auto_restore_minutes: 30 }
  },
  smtp_configured: true,
  state: { running: false, started_at: null, finished_at: null, groups: [] }
}
beforeEach(() => { vi.useFakeTimers(); vi.clearAllMocks(); mocks.get.mockResolvedValue(structuredClone(initial)); mocks.configure.mockImplementation(async config => ({ ...structuredClone(initial), config })); mocks.run.mockResolvedValue(undefined); mocks.groups.mockResolvedValue([{ id: 1, name: 'First' }, { id: 2, name: 'Second' }]) })
afterEach(() => { vi.useRealTimers() })

describe('HealthMonitorView', () => {
  it('preserves unsaved schedule changes while polling and saves the independent switch', async () => {
    const wrapper = mount(HealthMonitorView); await flushPromises()
    await wrapper.get('[data-testid="monitor-interval"]').setValue(90)
    await vi.advanceTimersByTimeAsync(5000); await flushPromises()
    expect((wrapper.get('[data-testid="monitor-interval"]').element as HTMLInputElement).value).toBe('90')
    await wrapper.get('[data-testid="monitor-enabled"]').setValue(false)
    await wrapper.get('form').trigger('submit'); await flushPromises()
    expect(mocks.configure).toHaveBeenLastCalledWith({ ...initial.config, enabled: false, interval_minutes: 90, night_interval_minutes: 180 })
    expect(wrapper.find('[data-testid="monitor-passive-floor"]').exists()).toBe(false)
    expect(wrapper.get('[data-testid="monitor-run"]').attributes('disabled')).toBeUndefined()
    wrapper.unmount()
  })
  it('links the separate passive monitor and displays the next scheduled scan', async () => {
    const wrapper = mount(HealthMonitorView); await flushPromises()
    expect(wrapper.find('[data-testid="monitor-night-interval"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('admin.accounts.healthMonitor.nextRun')
    expect(wrapper.find('a[href="/admin/passive-health-monitor"]').exists()).toBe(true)
    wrapper.unmount()
  })
  it('retains unsaved edits when polling and starts a run only once', async () => {
    const wrapper = mount(HealthMonitorView); await flushPromises()
    await wrapper.get('[data-testid="monitor-interval"]').setValue(120)
    await vi.advanceTimersByTimeAsync(5000); await flushPromises()
    expect((wrapper.get('[data-testid="monitor-interval"]').element as HTMLInputElement).value).toBe('120')
    await wrapper.get('[data-testid="monitor-run"]').trigger('click'); await flushPromises()
    expect(mocks.run).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })
  it('shows model isolation, group outage and email delivery errors', async () => {
    mocks.get.mockResolvedValue({ ...initial, state: { ...initial.state, groups: [{ id: 1, name: 'GPT group', total: 1, healthy: 0, unknown: 0, outage: true, notification_error: 'SMTP timeout', accounts: [{ id: 8, name: 'account-a', state: 'unhealthy', schedulable: false, models: [{ model_id: 'gpt-6.1-sol', healthy: false, latency_ms: 10, attempts: 2, error_message: '403' }] }] }] } })
    const wrapper = mount(HealthMonitorView); await flushPromises()
    expect(wrapper.text()).toContain('SMTP timeout'); expect(wrapper.text()).toContain('gpt-6.1-sol'); expect(wrapper.text()).toContain('admin.accounts.healthMonitor.isolated')
    expect(wrapper.findAll('[data-testid="health-group-card"]')).toHaveLength(1)
    expect(wrapper.find('[data-testid="health-account-details"]').exists()).toBe(true)
    expect(wrapper.text()).toContain('account-a')
    wrapper.unmount()
  })
  it('tests one group and keeps every model real status and timestamp visible', async () => {
    const checked = '2026-12-11T01:10:00Z'
    mocks.get.mockResolvedValue({ ...initial, state: { ...initial.state, groups: [{ id: 7, name: 'Group seven', total: 1, healthy: 1, accounts: [{ id: 8, name: 'Account', state: 'healthy', schedulable: true, models: [{ model_id: 'works', healthy: true, latency_ms: 12, checked_at: checked }, { model_id: 'fails', healthy: false, checked_at: checked }] }] }] } })
    const wrapper = mount(HealthMonitorView); await flushPromises()
    expect(wrapper.text()).toContain('works'); expect(wrapper.text()).toContain('fails')
    expect(wrapper.text()).toContain(new Date(checked).toLocaleString('zh-CN'))
    expect(wrapper.text()).not.toContain('admin.accounts.healthMonitor.reusedResult')
    await wrapper.get('[data-testid="monitor-run-group-7"]').trigger('click'); await flushPromises()
    expect(mocks.run).toHaveBeenLastCalledWith(7)
    wrapper.unmount()
  })
  it('shows live progress and token/cost summaries', async () => {
    mocks.get.mockResolvedValue({ ...initial, usage: { input_tokens: 100, output_tokens: 20, cached_tokens: 10, requests: 3, reported_requests: 2, cost_usd: 0.123, priced_requests: 2 }, state: { ...initial.state, running: true, last_usage: { input_tokens: 100, output_tokens: 20, cached_tokens: 10, requests: 3, reported_requests: 2, cost_usd: 0.123, priced_requests: 2 }, progress: { total: 10, completed: 4 } } })
    const wrapper = mount(HealthMonitorView); await flushPromises()
    expect(wrapper.get('[role="progressbar"]').attributes('aria-valuenow')).toBe('4')
    expect(wrapper.text()).toContain('120 token'); expect(wrapper.text()).toContain('$0.123000 USD')
    expect(wrapper.text()).toContain('admin.accounts.healthMonitor.missingUsage')
    wrapper.unmount()
  })
  it('confirms account deletion then refreshes the current cards', async () => {
    const report = { id: 1, name: 'Group', total: 1, healthy: 0, accounts: [{ id: 8, name: 'Broken', state: 'unhealthy', schedulable: false, models: [] }] }
    mocks.get.mockResolvedValueOnce({ ...initial, state: { ...initial.state, groups: [report] } }).mockResolvedValue({ ...initial, state: { ...initial.state, groups: [{ ...report, total: 0, accounts: [] }] } })
    mocks.delete.mockResolvedValue({ message: 'Deleted' })
    const wrapper = mount(HealthMonitorView); await flushPromises()
    await wrapper.get('[data-testid="monitor-delete-8"]').trigger('click'); await flushPromises()
    expect(mocks.delete).not.toHaveBeenCalled()
    await wrapper.get('[data-testid="confirm-account"]').trigger('click'); await flushPromises()
    expect(mocks.delete).toHaveBeenCalledWith(8); expect(wrapper.text()).not.toContain('Broken')
    wrapper.unmount()
  })
})
