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
  it('selects notification groups before any scan and preserves unsaved selection during polling', async () => {
    const wrapper = mount(HealthMonitorView); await flushPromises()
    await wrapper.get('[data-testid="monitor-notify-group-2"]').setValue(true)
    await vi.advanceTimersByTimeAsync(5000); await flushPromises()
    expect((wrapper.get('[data-testid="monitor-notify-group-2"]').element as HTMLInputElement).checked).toBe(true)
    await wrapper.get('form').trigger('submit'); await flushPromises()
    expect(mocks.configure).toHaveBeenLastCalledWith({ ...initial.config, notification_group_ids: [2] })
    await wrapper.get('[data-testid="monitor-select-all-groups"]').trigger('click')
    await wrapper.get('form').trigger('submit'); await flushPromises()
    expect(mocks.configure).toHaveBeenLastCalledWith({ ...initial.config, notification_group_ids: [1, 2] })
    await wrapper.get('[data-testid="monitor-clear-groups"]').trigger('click')
    await wrapper.get('form').trigger('submit'); await flushPromises()
    expect(mocks.configure).toHaveBeenLastCalledWith(initial.config)
    wrapper.unmount()
  })
  it('saves the administrator switch, passive thresholds and email', async () => {
    const wrapper = mount(HealthMonitorView); await flushPromises()
    await wrapper.get('[data-testid="monitor-enabled"]').setValue(false)
    await wrapper.get('[data-testid="monitor-passive-floor"]').setValue(45000)
    await wrapper.get('[data-testid="monitor-passive-streak"]').setValue(4)
    await wrapper.get('[data-testid="monitor-recipient"]').setValue('alerts@example.com')
    await wrapper.get('form').trigger('submit'); await flushPromises()
    expect(mocks.configure).toHaveBeenCalledWith({
      ...initial.config,
      enabled: false,
      recipient: 'alerts@example.com',
      passive: { ...initial.config.passive, min_floor_ms: 45000, breach_streak: 4 }
    })
    expect(wrapper.get('[data-testid="monitor-run"]').attributes('disabled')).toBeDefined()
    wrapper.unmount()
  })
  it('no longer exposes scheduled intervals or a next-run time', async () => {
    const wrapper = mount(HealthMonitorView); await flushPromises()
    expect(wrapper.find('[data-testid="monitor-interval"]').exists()).toBe(false)
    expect(wrapper.find('[data-testid="monitor-night-interval"]').exists()).toBe(false)
    expect(wrapper.text()).not.toContain('admin.accounts.healthMonitor.nextRun')
    // 被动监控说明必须可见，让管理员明白判定依据来自真实流量。
    expect(wrapper.get('[data-testid="monitor-passive-summary"]').text()).toContain('admin.accounts.healthMonitor.passiveHint')
    wrapper.unmount()
  })
  it('retains unsaved edits when polling and starts a run only once', async () => {
    const wrapper = mount(HealthMonitorView); await flushPromises()
    await wrapper.get('[data-testid="monitor-recipient"]').setValue('new@example.com')
    await vi.advanceTimersByTimeAsync(5000); await flushPromises()
    expect((wrapper.get('[data-testid="monitor-recipient"]').element as HTMLInputElement).value).toBe('new@example.com')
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
    mocks.get.mockResolvedValue({ ...initial, usage: { input_tokens: 100, output_tokens: 20, cached_tokens: 10, requests: 3, reported_requests: 2, cost_usd: 0.123, priced_requests: 2 }, state: { ...initial.state, running: true, progress: { total: 10, completed: 4 } } })
    const wrapper = mount(HealthMonitorView); await flushPromises()
    expect(wrapper.get('[role="progressbar"]').attributes('aria-valuenow')).toBe('4')
    expect(wrapper.text()).toContain('120 token'); expect(wrapper.text()).toContain('$0.123000 USD')
    expect(wrapper.text()).toContain('admin.accounts.healthMonitor.missingUsage')
    wrapper.unmount()
  })
  it('sends custom test email only after the button click and displays SMTP errors', async () => {
    mocks.send.mockRejectedValue(new Error('SMTP auth 535'))
    const wrapper = mount(HealthMonitorView); await flushPromises()
    await wrapper.get('[data-testid="monitor-email-subject"]').setValue('Custom subject')
    await wrapper.get('[data-testid="monitor-email-body"]').setValue('Custom body')
    expect(mocks.send).not.toHaveBeenCalled()
    await wrapper.get('[data-testid="monitor-test-email"]').trigger('click'); await flushPromises()
    expect(mocks.send).toHaveBeenCalledWith({ recipient: initial.config.recipient, subject: 'Custom subject', body: 'Custom body' })
    expect(wrapper.text()).toContain('SMTP auth 535')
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
