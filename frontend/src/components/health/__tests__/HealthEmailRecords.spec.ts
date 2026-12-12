import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount, type VueWrapper } from '@vue/test-utils'
import HealthEmailRecords from '../HealthEmailRecords.vue'
import type { HealthEmailRecord } from '@/api/admin/healthMonitor'

const mocks = vi.hoisted(() => ({ get: vi.fn(), remove: vi.fn() }))
vi.mock('@/api/admin/healthMonitor', () => ({ getHealthEmailRecords: mocks.get, deleteHealthEmailRecords: mocks.remove }))
vi.mock('@/components/common/ConfirmDialog.vue', () => ({ default: {
  props: ['show', 'message'],
  template: '<div v-if="show" data-testid="delete-dialog">{{ message }}<button data-testid="confirm-delete" @click="$emit(\'confirm\')">确认删除</button><button data-testid="cancel-delete" @click="$emit(\'cancel\')">取消</button></div>'
} }))

const records: HealthEmailRecord[] = ['failed', 'success', 'sending'].map((status, index) => ({
  id: String(index + 1).repeat(32), recipient: 'admin@example.com', subject: `邮件 ${index + 1}`, kind: 'test',
  status: status as HealthEmailRecord['status'], created_at: '2026-12-12T15:00:00Z'
}))
let wrapper: VueWrapper
const select = (index: number) => `[data-testid="email-record-select-${records[index].id}"]`

beforeEach(() => {
  vi.clearAllMocks()
  mocks.get.mockResolvedValue(structuredClone(records))
  mocks.remove.mockResolvedValue({ deleted: 1 })
})
afterEach(() => { wrapper?.unmount() })

describe('HealthEmailRecords batch deletion', () => {
  it('requires selection and confirmation, preserving unselected records after refreshing', async () => {
    wrapper = mount(HealthEmailRecords)
    await flushPromises()
    expect(wrapper.get('[data-testid="email-records-batch-delete"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get(select(2)).attributes('disabled')).toBeDefined()
    await wrapper.get(select(0)).setValue(true)
    expect(wrapper.text()).toContain('已选择 1 条')
    await wrapper.get('[data-testid="email-records-batch-delete"]').trigger('click')
    expect(wrapper.get('[data-testid="delete-dialog"]').text()).toContain('选中的 1 条')
    expect(mocks.remove).not.toHaveBeenCalled()
    mocks.get.mockResolvedValue(records.slice(1))
    await wrapper.get('[data-testid="confirm-delete"]').trigger('click')
    await flushPromises()
    expect(mocks.remove).toHaveBeenCalledWith([records[0].id], expect.any(AbortSignal))
    expect(mocks.get).toHaveBeenCalledTimes(2)
    expect(wrapper.find(select(0)).exists()).toBe(false)
    expect(wrapper.find(select(1)).exists()).toBe(true)
    expect(wrapper.get('[role="status"]').text()).toContain('已删除 1 条')
    expect(wrapper.get('[data-testid="email-records-batch-delete"]').attributes('disabled')).toBeDefined()
  })

  it('selects all completed records, deselects all, and supports cancellation', async () => {
    wrapper = mount(HealthEmailRecords)
    await flushPromises()
    const all = wrapper.get('[data-testid="email-records-select-all"]')
    await all.setValue(true)
    expect(wrapper.text()).toContain('已选择 2 条')
    expect((wrapper.get(select(2)).element as HTMLInputElement).checked).toBe(false)
    await all.setValue(false)
    expect(wrapper.text()).not.toContain('已选择')
    await wrapper.get(select(0)).setValue(true)
    expect((all.element as HTMLInputElement).indeterminate).toBe(true)
    await wrapper.get('[data-testid="email-records-batch-delete"]').trigger('click')
    await wrapper.get('[data-testid="cancel-delete"]').trigger('click')
    expect(mocks.remove).not.toHaveBeenCalled()
    expect(wrapper.find('[data-testid="delete-dialog"]').exists()).toBe(false)
  })

  it('shows deletion errors and refreshes the actual remaining selection', async () => {
    wrapper = mount(HealthEmailRecords)
    await flushPromises()
    await wrapper.get('[data-testid="email-records-select-all"]').setValue(true)
    await wrapper.get('[data-testid="email-records-batch-delete"]').trigger('click')
    mocks.remove.mockRejectedValue(new Error('删除失败'))
    mocks.get.mockResolvedValue(records.slice(1))
    await wrapper.get('[data-testid="confirm-delete"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[role="alert"]').text()).toContain('删除失败')
    expect(wrapper.text()).toContain('已选择 1 条')
    expect(wrapper.find('[role="status"]').exists()).toBe(false)
  })

  it('prevents duplicate deletion while the request is pending', async () => {
    let finish!: (value: { deleted: number }) => void
    mocks.remove.mockImplementationOnce(() => new Promise(resolve => { finish = resolve }))
    wrapper = mount(HealthEmailRecords)
    await flushPromises()
    await wrapper.get(select(0)).setValue(true)
    await wrapper.get('[data-testid="email-records-batch-delete"]').trigger('click')
    await wrapper.get('[data-testid="confirm-delete"]').trigger('click')
    expect(wrapper.get('[data-testid="email-records-batch-delete"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-testid="email-records-refresh"]').attributes('disabled')).toBeDefined()
    expect(wrapper.find('[data-testid="delete-dialog"]').exists()).toBe(false)
    expect(mocks.remove).toHaveBeenCalledTimes(1)
    mocks.get.mockResolvedValue(records.slice(1))
    finish({ deleted: 1 })
    await flushPromises()
    expect(wrapper.text()).toContain('已删除 1 条')
  })
})
