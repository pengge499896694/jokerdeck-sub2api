import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import UserPassiveRecords from '../UserPassiveRecords.vue'
const mocks = vi.hoisted(() => ({ get: vi.fn() }))
vi.mock('@/api/healthMonitor', () => ({ getUserPassiveRecords: mocks.get }))
beforeEach(() => { vi.useFakeTimers(); mocks.get.mockReset() })
afterEach(() => { vi.useRealTimers() })
describe('user passive records', () => {
  it('shows user key and metrics and switches filters without account details', async () => {
    mocks.get.mockResolvedValue({ items: [{ id: '1', key_name: '我的密钥', kind: 'ttft', event: '首字超阈值', ttft_ms: 40000, threshold_ms: 30000, breach_streak: 2, detail: '继续观察', created_at: '2026-12-12T07:00:00Z', account_name: 'private-source' }], total: 1, page: 1, page_size: 20 })
    const wrapper = mount(UserPassiveRecords); await flushPromises()
    expect(wrapper.text()).toContain('我的密钥'); expect(wrapper.text()).toContain('40.00 秒 / 30.00 秒')
    expect(wrapper.text()).not.toContain('private-source')
    mocks.get.mockResolvedValue({ items: [], total: 0, page: 1, page_size: 20 })
    await wrapper.findAll('[role="tab"]')[2].trigger('click'); await flushPromises()
    expect(mocks.get).toHaveBeenLastCalledWith('503', 1, expect.any(AbortSignal))
    expect(wrapper.text()).not.toContain('我的密钥')
    wrapper.unmount(); await vi.advanceTimersByTimeAsync(15000); expect(mocks.get).toHaveBeenCalledTimes(2)
  })
  it('displays a Chinese network failure and allows refresh', async () => {
    mocks.get.mockRejectedValue({ code: 'ERR_NETWORK' })
    const wrapper = mount(UserPassiveRecords); await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain('连接中断')
    mocks.get.mockResolvedValue({ items: [], total: 0, page: 1, page_size: 20 })
    await wrapper.find('button').trigger('click'); await flushPromises()
    expect(wrapper.find('[role="alert"]').exists()).toBe(false)
    wrapper.unmount()
  })
})
