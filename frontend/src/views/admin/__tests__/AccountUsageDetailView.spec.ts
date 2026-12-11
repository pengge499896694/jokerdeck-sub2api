import { beforeEach, describe, expect, it, vi } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import AccountUsageDetailView from '../AccountUsageDetailView.vue'

const mocks = vi.hoisted(() => ({ detail: vi.fn(), users: vi.fn(), keys: vi.fn(), error: vi.fn(), auth: { isAdmin: false, user: { id: 42, email: 'hry@163.com' } } }))
vi.mock('@/stores/auth', () => ({ useAuthStore: () => mocks.auth }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: mocks.error, showSuccess: vi.fn() }) }))
vi.mock('@/api/admin/accountUsage', () => ({ getAccountUsageDetail: mocks.detail }))
vi.mock('@/api/admin/usage', () => ({ adminUsageAPI: { searchUsers: mocks.users, searchApiKeys: mocks.keys } }))
vi.mock('file-saver', () => ({ saveAs: vi.fn() }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))
vi.mock('@/components/layout/AppLayout.vue', () => ({ default: { template: '<main><slot /></main>' } }))
vi.mock('@/components/common/DateRangePicker.vue', () => ({ default: { template: '<div />' } }))
vi.mock('@/components/icons/Icon.vue', () => ({ default: { template: '<span />' } }))
vi.mock('@/components/common/Select.vue', () => ({ default: { props: ['options', 'modelValue'], emits: ['update:modelValue', 'change'], template: `<select :value="modelValue" @change="$emit('update:modelValue', $event.target.value); $emit('change', $event.target.value)"><option value="">All</option><option v-for="option in options" :key="option.value" :value="option.value">{{ option.label }}</option></select>` } }))
beforeEach(() => {
  vi.clearAllMocks(); mocks.auth.isAdmin = false
  mocks.detail.mockResolvedValue({ rows: [], models: ['model-a', 'model-b'], api_keys: [{ value: 7, label: 'My key' }] })
  mocks.users.mockResolvedValue([{ id: 42, email: 'hry@163.com' }]); mocks.keys.mockResolvedValue([])
})
describe('AccountUsageDetailView', () => {
  it('loads enterprise consumption from the personal endpoint without admin searches', async () => {
    const wrapper = mount(AccountUsageDetailView); await flushPromises()
    expect(mocks.detail).toHaveBeenCalledWith(expect.objectContaining({ user_id: 42 }), true)
    expect(mocks.users).not.toHaveBeenCalled(); expect(mocks.keys).not.toHaveBeenCalled()
    expect(wrapper.text()).not.toContain('admin.accountUsage.accountCost')
    expect(wrapper.text()).toContain('My key')
    const model = wrapper.get('[data-testid="account-usage-model"]')
    expect(model.findAll('option').map(option => option.text())).toEqual(['All', 'model-a', 'model-b'])
    await model.setValue('model-b'); await flushPromises()
    expect(mocks.detail).toHaveBeenLastCalledWith(expect.objectContaining({ user_id: 42, model: 'model-b' }), true)
    expect(model.findAll('option')).toHaveLength(3)
    wrapper.unmount()
  })
  it('keeps administrator account search and upstream cost columns', async () => {
    mocks.auth.isAdmin = true
    const wrapper = mount(AccountUsageDetailView); await flushPromises()
    expect(mocks.users).toHaveBeenCalledWith('hry@163.com')
    expect(mocks.detail).toHaveBeenCalledWith(expect.objectContaining({ user_id: 42 }), false)
    expect(wrapper.text()).toContain('admin.accountUsage.accountCost')
    wrapper.unmount()
  })
  it('ignores an older response when the selected model changes quickly', async () => {
    const wrapper = mount(AccountUsageDetailView); await flushPromises()
    let finishOld!: (value: unknown) => void
    mocks.detail.mockImplementationOnce(() => new Promise(resolve => { finishOld = resolve }))
      .mockResolvedValueOnce({ rows: [], models: ['latest-model'], api_keys: [] })
    const model = wrapper.get('[data-testid="account-usage-model"]')
    await model.setValue('model-a')
    await model.setValue('model-b'); await flushPromises()
    finishOld({ rows: [], models: ['stale-model'], api_keys: [] }); await flushPromises()
    expect(wrapper.text()).toContain('latest-model')
    expect(wrapper.text()).not.toContain('stale-model')
    wrapper.unmount()
  })
})
