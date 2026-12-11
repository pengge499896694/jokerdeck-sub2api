import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import HealthSweepBatchPanel from '../HealthSweepBatchPanel.vue'

const mocks = vi.hoisted(() => ({ create: vi.fn(), get: vi.fn() }))
vi.mock('@/api/admin/accounts', () => ({ createHealthSweepBatch: mocks.create, getHealthSweepBatch: mocks.get }))
// t() 保持真实插值行为：账单断言依赖 {cost} 等占位符被替换，否则只看到 key。
vi.mock('vue-i18n', () => ({
  useI18n: () => ({
    t: (key: string, params?: Record<string, unknown>) =>
      params ? `${key} ${Object.values(params).join(' ')}` : key
  })
}))
vi.mock('@/components/common/LoadingSpinner.vue', () => ({ default: { template: '<span />' } }))

const groups = [{ id: 1, name: 'First' }, { id: 2, name: 'Second' }, { id: 3, name: 'Third' }]

function batch(status = 'running') {
  return { id: 'b-1', initiator: 'admin', initiator_id: 9, status, budget_usd: 2, requests: 3, cost_usd: 0.001234, created_at: new Date().toISOString(), finished_at: null }
}

function detail(running: boolean) {
  return {
    batch: batch(running ? 'running' : 'completed'),
    groups: [
      { group_id: 1, group_name: 'First', sweep_id: 11, status: running ? 'running' : 'completed', total: 10, completed: running ? 4 : 10, healthy: 8, failed: 1, slow: 1, skipped: 0 },
      { group_id: 2, group_name: 'Second', sweep_id: 12, status: 'completed', total: 5, completed: 5, healthy: 5, failed: 0, slow: 0, skipped: 0 }
    ],
    progress: { groups_total: 2, groups_completed: running ? 1 : 2, accounts_total: 15, accounts_done: running ? 9 : 15, running }
  }
}

beforeEach(() => { vi.useFakeTimers(); vi.clearAllMocks() })
afterEach(() => { vi.useRealTimers() })

describe('HealthSweepBatchPanel', () => {
  it('sends only the checked groups with the shared budget', async () => {
    mocks.create.mockResolvedValue(batch())
    mocks.get.mockResolvedValue(detail(false))
    const wrapper = mount(HealthSweepBatchPanel, { props: { groups } })
    await wrapper.get('[data-testid="batch-group-2"]').setValue(true)
    await wrapper.get('[data-testid="batch-budget"]').setValue(1.5)
    await wrapper.get('[data-testid="batch-start"]').trigger('click')
    await flushPromises()
    expect(mocks.create).toHaveBeenCalledWith({ group_ids: [2], concurrency: 5, budget_usd: 1.5 })
    wrapper.unmount()
  })

  it('select all covers every group', async () => {
    mocks.create.mockResolvedValue(batch())
    mocks.get.mockResolvedValue(detail(false))
    const wrapper = mount(HealthSweepBatchPanel, { props: { groups } })
    await wrapper.get('[data-testid="batch-select-all"]').trigger('click')
    await wrapper.get('[data-testid="batch-start"]').trigger('click')
    await flushPromises()
    expect(mocks.create.mock.calls[0][0].group_ids).toEqual([1, 2, 3])
    wrapper.unmount()
  })

  it('shows progress and the real cost after the batch finishes', async () => {
    mocks.create.mockResolvedValue(batch())
    mocks.get.mockResolvedValueOnce(detail(true)).mockResolvedValue(detail(false))
    const wrapper = mount(HealthSweepBatchPanel, { props: { groups } })
    await wrapper.get('[data-testid="batch-select-all"]').trigger('click')
    await wrapper.get('[data-testid="batch-start"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="batch-progress"]').text()).toContain('admin.accounts.healthSweep.batch.progress')
    await vi.advanceTimersByTimeAsync(2000)
    await flushPromises()
    // 跑完后必须给出美刀账单与请求数。
    expect(wrapper.get('[data-testid="batch-cost"]').text()).toContain('0.001234')
    expect(wrapper.text()).toContain('admin.accounts.healthSweep.batch.costHint')
    wrapper.unmount()
  })

  it('stops polling once the batch completes', async () => {
    mocks.create.mockResolvedValue(batch())
    mocks.get.mockResolvedValue(detail(false))
    const wrapper = mount(HealthSweepBatchPanel, { props: { groups } })
    await wrapper.get('[data-testid="batch-select-all"]').trigger('click')
    await wrapper.get('[data-testid="batch-start"]').trigger('click')
    await flushPromises()
    expect(mocks.get).toHaveBeenCalledTimes(1)
    await vi.advanceTimersByTimeAsync(10000)
    expect(mocks.get).toHaveBeenCalledTimes(1)
    wrapper.unmount()
  })

  it('surfaces a start failure instead of silently doing nothing', async () => {
    mocks.create.mockRejectedValue(new Error('budget invalid'))
    const wrapper = mount(HealthSweepBatchPanel, { props: { groups } })
    await wrapper.get('[data-testid="batch-select-all"]').trigger('click')
    await wrapper.get('[data-testid="batch-start"]').trigger('click')
    await flushPromises()
    expect(wrapper.text()).toContain('budget invalid')
    wrapper.unmount()
  })
})
