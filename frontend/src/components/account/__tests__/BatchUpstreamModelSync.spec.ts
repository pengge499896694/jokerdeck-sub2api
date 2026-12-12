import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import BatchUpstreamModelSync from '../BatchUpstreamModelSync.vue'
const mocks = vi.hoisted(() => ({ apply: vi.fn() }))
vi.mock('@/api/admin/accountPool', () => ({ applyUpstreamModels: mocks.apply }))
vi.mock('@/components/common/BaseDialog.vue', () => ({ default: { props: ['show'], template: '<main v-if="show"><slot /><slot name="footer" /></main>' } }))
beforeEach(() => { vi.clearAllMocks() })
describe('batch upstream model synchronization', () => {
  it('shows independent outcomes and retries only unsuccessful accounts', async () => {
    mocks.apply.mockImplementation(async id => { if (id === 2) throw { message: 'Upstream timeout' }; return { account_id: id, name: 'Account ' + id, added: 2, removed: 1, total_models: 7 } })
    const wrapper = mount(BatchUpstreamModelSync, { props: { show: true, accountIds: [1, 2, 3, 1] } })
    await wrapper.get('[data-testid="batch-sync-start"]').trigger('click'); await flushPromises()
    expect(mocks.apply).toHaveBeenCalledTimes(3); expect(wrapper.text()).toContain('成功 2'); expect(wrapper.text()).toContain('Upstream timeout')
    mocks.apply.mockResolvedValue({ account_id: 2, name: 'Account 2', added: 1, removed: 0, total_models: 6 })
    await wrapper.get('[data-testid="batch-sync-start"]').trigger('click'); await flushPromises()
    expect(mocks.apply).toHaveBeenCalledTimes(4); expect(mocks.apply).toHaveBeenLastCalledWith(2, 'replace', expect.any(AbortSignal)); expect(wrapper.emitted('completed')).toHaveLength(2)
    wrapper.unmount()
  })
  it('uses the selected merge mode and prevents duplicate batch starts', async () => {
    let resolve!: (value: unknown) => void
    mocks.apply.mockReturnValue(new Promise(done => { resolve = done }))
    const wrapper = mount(BatchUpstreamModelSync, { props: { show: true, accountIds: [1] } })
    await wrapper.get('[data-testid="batch-sync-mode"]').setValue('merge')
    await wrapper.get('[data-testid="batch-sync-start"]').trigger('click'); await wrapper.get('[data-testid="batch-sync-start"]').trigger('click')
    expect(mocks.apply).toHaveBeenCalledTimes(1); expect(mocks.apply).toHaveBeenCalledWith(1, 'merge', expect.any(AbortSignal))
    resolve({ account_id: 1, name: 'Account', added: 1, removed: 0, total_models: 2 }); await flushPromises(); wrapper.unmount()
  })
})
