import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import PaidProbeHistory from '../PaidProbeHistory.vue'

const history = vi.hoisted(() => vi.fn())
vi.mock('@/api/healthMonitor', () => ({ getPaidProbeHistory: history }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
const result = { items: [{ id: 'receipt', group_id: 7, group_name: 'Group A', status: 'completed', tokens: 11, reserved: 1, charged: .21, refunded: .79, created_at: '2026-12-11T00:00:00Z' }], total: 21, page: 1, page_size: 20, total_charged: .21, total_tokens: 11 }
function render() { return mount(PaidProbeHistory, { props: { startDate: '2026-12-11', endDate: '2026-12-11', groups: [{ id: 7, name: 'Group A' }] }, global: { stubs: { Pagination: { props: ['page', 'total'], template: '<button data-testid="next" @click="$emit(\'update:page\', 2)">next</button>' } } } }) }
beforeEach(() => { history.mockReset(); history.mockResolvedValue(result) })
describe('paid group probe usage records', () => {
  it('shows the settled charge, refund, and token total with date and group pagination', async () => {
    const wrapper = render(); await flushPromises()
    expect(wrapper.get('[data-testid="probe-history-receipt"]').text()).toContain('Group A')
    expect(wrapper.text()).toContain('0.21'); expect(wrapper.text()).toContain('0.79')
    expect(wrapper.text()).not.toContain('cost_usd')
    expect(history.mock.calls[0]?.[0]).toMatchObject({ page: 1, page_size: 20 })
    const params = history.mock.calls[0]?.[0]
    expect(+new Date(params.end_time) - +new Date(params.start_time)).toBe(86400000)
    await wrapper.get('[data-testid="next"]').trigger('click'); await flushPromises()
    expect(history.mock.lastCall?.[0].page).toBe(2)
    await wrapper.get('[data-testid="probe-history-group"]').setValue(7); await flushPromises()
    expect(history.mock.lastCall?.[0]).toMatchObject({ page: 1, group_id: 7 })
    wrapper.unmount()
  })
  it('does not claim a reserved payment has been charged or refunded', async () => {
    history.mockResolvedValue({ ...result, items: [{ ...result.items[0], status: 'reserved', charged: 0, refunded: 0 }] })
    const wrapper = render(); await flushPromises()
    expect(wrapper.get('[data-testid="probe-history-receipt"]').text()).toContain('paidReserved')
    expect(wrapper.get('[data-testid="probe-history-receipt"]').text()).not.toContain('0.79')
    wrapper.unmount()
  })
  it('clears stale history when the new filter request fails', async () => {
    const wrapper = render(); await flushPromises()
    history.mockRejectedValueOnce(new Error('lookup failed'))
    await wrapper.get('[data-testid="probe-history-group"]').setValue(7); await flushPromises()
    expect(wrapper.find('[data-testid="probe-history-receipt"]').exists()).toBe(false)
    expect(wrapper.get('[role="alert"]').text()).toBe('lookup failed')
    wrapper.unmount()
  })
})
