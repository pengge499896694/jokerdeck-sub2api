import { describe, expect, it, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import HealthSweepDrawer from '../HealthSweepDrawer.vue'

const createHealthSweep = vi.fn()
const getHealthSweep = vi.fn()
const applyHealthSweep = vi.fn()
const list = vi.fn()
const getAvailableModels = vi.fn()
const getGroupById = vi.fn()
const setSchedulable = vi.fn()
const updateAccount = vi.fn()

vi.mock('@/api/admin/accounts', () => ({
  list: (...args: unknown[]) => list(...args),
  createHealthSweep: (...args: unknown[]) => createHealthSweep(...args),
  getHealthSweep: (...args: unknown[]) => getHealthSweep(...args),
  applyHealthSweep: (...args: unknown[]) => applyHealthSweep(...args),
  getAvailableModels: (...args: unknown[]) => getAvailableModels(...args),
  setSchedulable: (...args: unknown[]) => setSchedulable(...args),
  update: (...args: unknown[]) => updateAccount(...args)
}))

vi.mock('@/api/admin/groups', () => ({
  getById: (...args: unknown[]) => getGroupById(...args)
}))

vi.mock('vue-i18n', async () => {
  const actual = await vi.importActual<typeof import('vue-i18n')>('vue-i18n')
  return {
    ...actual,
    useI18n: () => ({
      t: (key: string, params?: Record<string, unknown>) =>
        params ? `${key}:${JSON.stringify(params)}` : key
    })
  }
})

const completedSweep = {
  sweep: {
    id: 5,
    group_id: 3,
    group_name: 'g',
    status: 'completed',
    concurrency: 5,
    slow_threshold_ms: 20000,
    timeout_ms: 30000,
    model_id: '',
    total: 2,
    succeeded: 1,
    failed_count: 1,
    slow_count: 0,
    healthy_count: 1,
    skipped_count: 0,
    created_by: 0,
    started_at: null,
    finished_at: null,
    created_at: '',
    updated_at: ''
  },
  progress: { total: 2, completed: 2, running: false },
  items: [
    {
      id: 1,
      sweep_id: 5,
      account_id: 11,
      account_name: 'bad',
      platform: 'openai',
      snapshot_schedulable: true,
      snapshot_status: 'active',
      verdict: 'failed',
      http_status: 403,
      latency_ms: 900,
      error_category: 'upstream_forbidden',
      error_message: 'API returned 403',
      probe_model: '',
      finished_at: ''
    },
    {
      id: 2,
      sweep_id: 5,
      account_id: 12,
      account_name: 'ok',
      platform: 'openai',
      snapshot_schedulable: true,
      snapshot_status: 'active',
      verdict: 'healthy',
      http_status: null,
      latency_ms: 800,
      error_category: '',
      error_message: '',
      probe_model: '',
      finished_at: ''
    }
  ]
}

function mountDrawer() {
  return mount(HealthSweepDrawer, {
    props: { show: true, groupId: 3, accountCount: 2 },
    global: {
      stubs: {
        BaseDialog: { template: '<div><slot /></div>' },
        LoadingSpinner: { template: '<span />' }
      }
    }
  })
}

describe('HealthSweepDrawer', () => {
  beforeEach(() => {
    createHealthSweep.mockReset()
    getHealthSweep.mockReset()
    applyHealthSweep.mockReset()
    list.mockReset()
    getAvailableModels.mockReset()
    getGroupById.mockReset()
    setSchedulable.mockReset().mockResolvedValue({})
    updateAccount.mockReset().mockResolvedValue({})
    localStorage.removeItem('sub2api:health-sweep-models:3')
    list.mockResolvedValue({ items: [{ id: 11, name: 'bad', platform: 'openai' }, { id: 12, name: 'ok', platform: 'openai' }], pages: 1 })
    getAvailableModels.mockResolvedValue([{ id: 'gpt-5.5' }, { id: 'gpt-5.4' }])
    getGroupById.mockResolvedValue({ model_allowlist: { enabled: true, models: ['gpt-5.4', 'gpt-5.5'] } })
  })

  it('sends the configured slow threshold in milliseconds', async () => {
    createHealthSweep.mockResolvedValue({ ...completedSweep.sweep })
    getHealthSweep.mockResolvedValue(completedSweep)

    const wrapper = mountDrawer()
    await flushPromises()
    await wrapper.get('[data-testid="sweep-start"]').trigger('click')
    await flushPromises()

    expect(createHealthSweep).toHaveBeenCalledWith(expect.objectContaining({ group_id: 3 }))
    const payload = createHealthSweep.mock.calls[0][0] as { slow_threshold_ms: number }
    // Default 20 s UI field must be forwarded as 20000 ms.
    expect(payload.slow_threshold_ms).toBe(20000)
  })

  it('resolves the common model per account then falls back to an allowed group model', async () => {
    createHealthSweep.mockResolvedValue({ ...completedSweep.sweep })
    getHealthSweep.mockResolvedValue(completedSweep)
    getAvailableModels.mockImplementation((id: number) => Promise.resolve(
      id === 11 ? [{ id: 'gpt-5.5' }, { id: 'gpt-5.4' }] : id === 12 ? [{ id: 'gpt-5.4' }, { id: 'gpt-5.3' }] : [{ id: 'gpt-5.4' }]
    ))
    list.mockResolvedValue({ items: [
      { id: 11, name: 'bad', platform: 'openai' },
      { id: 12, name: 'explicit', platform: 'openai' },
      { id: 13, name: 'fallback', platform: 'openai' }
    ], pages: 1 })

    const wrapper = mountDrawer()
    await flushPromises()
    await wrapper.get('input[list="health-sweep-model-candidates"]').setValue('gpt-5.5')
    await wrapper.get('[data-account-id="12"] select').setValue('gpt-5.3')
    await wrapper.get('[data-testid="sweep-start"]').trigger('click')
    await flushPromises()

    expect(createHealthSweep).toHaveBeenCalledWith(expect.objectContaining({
      model_id: 'gpt-5.5',
      account_model_ids: { '11': 'gpt-5.5', '12': 'gpt-5.3', '13': 'gpt-5.4' }
    }))
    expect(JSON.parse(localStorage.getItem('sub2api:health-sweep-models:3') || '{}')).toMatchObject({
      common_model: 'gpt-5.5',
      account_models: { '12': 'gpt-5.3' }
    })
    wrapper.unmount()
  })

  it('allows deleting a skipped account and accepts null skipped arrays', async () => {
    const confirm = vi.spyOn(window, 'confirm').mockReturnValue(true)
    const skippedDetail = {
      ...completedSweep,
      items: [{
        ...completedSweep.items[0],
        account_id: 11,
        account_name: 'disabled',
        verdict: 'skipped',
        error_category: 'not_schedulable',
        error_message: 'not_schedulable'
      }]
    }
    createHealthSweep.mockResolvedValue({ ...completedSweep.sweep })
    getHealthSweep.mockResolvedValue(skippedDetail)
    list.mockResolvedValueOnce({ items: [{ id: 11, name: 'disabled', platform: 'openai', status: 'disabled', schedulable: false }], pages: 1 })
    list.mockResolvedValueOnce({ items: [], pages: 0 })
    applyHealthSweep
      .mockResolvedValueOnce({ would_affect: [11], skipped_ids: null, skipped_reasons: null })
      .mockResolvedValueOnce({ applied_ids: [11], skipped_ids: null, skipped_reasons: null })

    const wrapper = mountDrawer()
    await flushPromises()
    await wrapper.get('[data-testid="sweep-start"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-account-id="11"]').text()).toContain('skipReasons.notSchedulable')
    await wrapper.get('[data-account-id="11"] input[type="checkbox"]').setValue(true)
    await wrapper.get('[data-testid="sweep-delete"]').trigger('click')
    await flushPromises()

    expect(applyHealthSweep).toHaveBeenCalledTimes(2)
    expect(applyHealthSweep.mock.calls[0][1]).toEqual({
      verdict: 'skipped', action: 'delete', account_ids: [11], dry_run: true
    })
    expect(wrapper.text()).toContain('applyDone')
    expect(wrapper.find('[data-account-id="11"]').exists()).toBe(false)
    expect(list).toHaveBeenCalledTimes(2)
    wrapper.unmount()
    confirm.mockRestore()
  })

  it('enables a disabled skipped account and includes it in the next sweep', async () => {
    const skippedDetail = {
      ...completedSweep,
      sweep: { ...completedSweep.sweep, total: 1, skipped_count: 1 },
      progress: { total: 1, completed: 1, running: false },
      items: [{
        ...completedSweep.items[0],
        account_id: 11,
        account_name: 'disabled',
        verdict: 'skipped',
        snapshot_schedulable: false,
        snapshot_status: 'disabled',
        error_category: 'status_disabled',
        error_message: 'status_disabled'
      }]
    }
    createHealthSweep.mockResolvedValue({ ...completedSweep.sweep })
    getHealthSweep.mockResolvedValueOnce(skippedDetail).mockResolvedValue(completedSweep)
    list.mockResolvedValue({ items: [{ id: 11, name: 'disabled', platform: 'openai', status: 'disabled', schedulable: false }], pages: 1 })

    const wrapper = mountDrawer()
    await flushPromises()
    await wrapper.get('[data-testid="sweep-start"]').trigger('click')
    await flushPromises()
    const enableButton = wrapper.get('[data-account-id="11"]').findAll('button').find(button => button.text().includes('enableForNextSweep'))
    expect(enableButton).toBeDefined()
    await enableButton!.trigger('click')
    await flushPromises()

    expect(updateAccount).toHaveBeenCalledWith(11, { status: 'active' })
    expect(setSchedulable).toHaveBeenCalledWith(11, true)
    expect(wrapper.get('[data-account-id="11"] td:nth-child(3)').text()).toContain('availability.untested')

    await wrapper.get('[data-testid="sweep-start"]').trigger('click')
    await flushPromises()
    expect(createHealthSweep).toHaveBeenLastCalledWith(expect.objectContaining({
      account_model_ids: { '11': 'gpt-5.4' }
    }))
    wrapper.unmount()
  })

  it('restores saved common and per-account models when reopened', async () => {
    localStorage.setItem('sub2api:health-sweep-models:3', JSON.stringify({
      common_model: 'gpt-5.5',
      account_models: { '12': 'gpt-5.4' }
    }))
    const wrapper = mountDrawer()
    await flushPromises()

    expect((wrapper.get('input[list="health-sweep-model-candidates"]').element as HTMLInputElement).value).toBe('gpt-5.5')
    expect((wrapper.get('[data-account-id="12"] select').element as HTMLSelectElement).value).toBe('gpt-5.4')
    wrapper.unmount()
  })

  it('does not act when the preview finds nothing to do', async () => {
    createHealthSweep.mockResolvedValue({ ...completedSweep.sweep })
    getHealthSweep.mockResolvedValue(completedSweep)
    applyHealthSweep.mockResolvedValue({
      sweep_id: 5,
      action: 'delete',
      verdict: 'failed',
      dry_run: true,
      would_affect: [],
      applied_ids: [],
      skipped_ids: [],
      skipped_reasons: []
    })

    const wrapper = mountDrawer()
    await flushPromises()
    await wrapper.get('[data-testid="sweep-start"]').trigger('click')
    await flushPromises()

    // Select the one failing account first; the action bar is disabled otherwise.
    await wrapper.get('[data-account-id="11"] input[type="checkbox"]').setValue(true)
    await flushPromises()

    const deleteButton = wrapper
      .findAll('button')
      .find((button) => button.text().includes('deleteSelected'))!
    await deleteButton.trigger('click')
    await flushPromises()

    // Only the dry run happened; no write call was issued.
    expect(applyHealthSweep).toHaveBeenCalledTimes(1)
    expect((applyHealthSweep.mock.calls[0][1] as { dry_run: boolean }).dry_run).toBe(true)
  })

  it('shows failed accounts under the failing bucket', async () => {
    createHealthSweep.mockResolvedValue({ ...completedSweep.sweep })
    getHealthSweep.mockResolvedValue(completedSweep)

    const wrapper = mountDrawer()
    await flushPromises()
    await wrapper.get('[data-testid="sweep-start"]').trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('bad')
    expect(wrapper.text()).toContain('403')
    expect(wrapper.text()).toContain('API returned 403')
    const healthy = wrapper.get('[data-account-id="12"]')
    expect(healthy.text()).toContain('availability.healthy')
    expect(healthy.text()).not.toContain('noResponse')
    expect(healthy.text()).toContain('800 ms')
    wrapper.unmount()
  })

  it('loads every page before testing, with one row per account and no automatic probe', async () => {
    list.mockResolvedValueOnce({ items: [{ id: 11, name: 'first', platform: 'openai' }], pages: 2 })
    list.mockResolvedValueOnce({ items: [{ id: 12, name: 'second', platform: 'openai' }], pages: 2 })
    const wrapper = mountDrawer()
    await flushPromises()
    expect(list).toHaveBeenCalledWith(2, 100, { group: '3', lite: 'true' }, expect.anything())
    expect(wrapper.findAll('tbody tr')).toHaveLength(2)
    expect(wrapper.text()).toContain('first')
    expect(wrapper.text()).toContain('second')
    expect(wrapper.text()).toContain('availability.untested')
    expect(createHealthSweep).not.toHaveBeenCalled()
    expect(wrapper.findAll('tbody input').every(input => input.attributes('disabled') === undefined)).toBe(true)
    wrapper.unmount()
  })

  it('keeps unfinished accounts visible while polling', async () => {
    createHealthSweep.mockResolvedValue({ ...completedSweep.sweep, status: 'running' })
    getHealthSweep.mockResolvedValue({ ...completedSweep, sweep: { ...completedSweep.sweep, status: 'running' }, progress: { total: 2, completed: 1, running: true }, items: [completedSweep.items[0]] })
    const wrapper = mountDrawer()
    await flushPromises()
    await wrapper.get('[data-testid="sweep-start"]').trigger('click')
    await flushPromises()
    expect(wrapper.findAll('tbody tr')).toHaveLength(2)
    expect(wrapper.get('[data-account-id="12"]').text()).toContain('availability.waiting')
    expect(wrapper.get('[data-account-id="11"] input').attributes('disabled')).toBeDefined()
    wrapper.unmount()
  })

  it('previews mixed failing and slow selections before a single confirmation', async () => {
    const confirm = vi.spyOn(window, 'confirm').mockReturnValue(true)
    createHealthSweep.mockResolvedValue(completedSweep.sweep)
    getHealthSweep.mockResolvedValue({ ...completedSweep, items: [completedSweep.items[0], { ...completedSweep.items[1], verdict: 'slow', latency_ms: 23000 }] })
    applyHealthSweep.mockImplementation((_id: number, request: { account_ids: number[]; dry_run?: boolean }) => Promise.resolve({ would_affect: request.account_ids, applied_ids: request.dry_run ? [] : request.account_ids, skipped_ids: [] }))
    const wrapper = mountDrawer()
    await flushPromises()
    await wrapper.get('[data-testid="sweep-start"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-account-id="11"] input').setValue(true)
    await wrapper.get('[data-account-id="12"] input').setValue(true)
    await wrapper.get('[data-testid="sweep-disable"]').trigger('click')
    await flushPromises()
    expect(applyHealthSweep.mock.calls.map(call => call[1])).toEqual([
      { verdict: 'failed', action: 'disable', account_ids: [11], dry_run: true },
      { verdict: 'slow', action: 'disable', account_ids: [12], dry_run: true },
      { verdict: 'failed', action: 'disable', account_ids: [11], confirm_count: 1 },
      { verdict: 'slow', action: 'disable', account_ids: [12], confirm_count: 1 }
    ])
    expect(confirm).toHaveBeenCalledTimes(1)
    expect(confirm.mock.calls[0][0]).toContain('"count":2')
    expect(wrapper.get('[data-account-id="12"]').text()).toContain('23.00 s')
    expect(wrapper.text()).toContain('actions.disable')
    wrapper.unmount()
    confirm.mockRestore()
  })

  it('ignores account responses from a previously opened group', async () => {
    let resolveOld!: (value: unknown) => void
    list.mockImplementationOnce(() => new Promise(resolve => { resolveOld = resolve }))
    list.mockResolvedValueOnce({ items: [{ id: 99, name: 'new group account', platform: 'openai' }], pages: 1 })
    const wrapper = mountDrawer()
    await wrapper.setProps({ groupId: 4 })
    await flushPromises()
    resolveOld({ items: [{ id: 11, name: 'stale account', platform: 'openai' }], pages: 1 })
    await flushPromises()
    expect(wrapper.text()).toContain('new group account')
    expect(wrapper.text()).not.toContain('stale account')
    wrapper.unmount()
  })

  it('tests a single untested account without including the rest of the group', async () => {
    createHealthSweep.mockResolvedValue(completedSweep.sweep)
    getHealthSweep.mockResolvedValue({ ...completedSweep, items: [completedSweep.items[0]] })
    const wrapper = mountDrawer()
    await flushPromises()
    await wrapper.get('[data-account-id="11"] [data-testid="sweep-test-account"]').trigger('click')
    await flushPromises()
    expect(createHealthSweep).toHaveBeenCalledWith(expect.objectContaining({
      account_ids: [11], account_model_ids: { '11': 'gpt-5.4' }
    }))
    expect(wrapper.get('[data-account-id="12"]').text()).toContain('availability.untested')
    wrapper.unmount()
  })

  it('allows selecting healthy accounts and testing exactly the selection', async () => {
    createHealthSweep.mockResolvedValue(completedSweep.sweep)
    getHealthSweep.mockResolvedValue(completedSweep)
    const wrapper = mountDrawer()
    await flushPromises()
    await wrapper.get('[data-testid="sweep-start"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-account-id="12"] input[type="checkbox"]').setValue(true)
    expect(wrapper.get('[data-testid="sweep-disable"]').attributes('disabled')).toBeDefined()
    expect(wrapper.get('[data-testid="sweep-delete"]').attributes('disabled')).toBeDefined()
    await wrapper.get('[data-testid="sweep-test-selected"]').trigger('click')
    await flushPromises()
    expect(createHealthSweep).toHaveBeenLastCalledWith(expect.objectContaining({
      account_ids: [12], account_model_ids: { '12': 'gpt-5.4' }
    }))
    wrapper.unmount()
  })

  it('retests abnormal accounts and retains healthy results across partial runs and reopening', async () => {
    createHealthSweep.mockResolvedValueOnce(completedSweep.sweep).mockResolvedValue({ ...completedSweep.sweep, id: 6, total: 1 })
    const partial = {
      sweep: { ...completedSweep.sweep, id: 6, total: 1 },
      progress: { total: 1, completed: 1, running: false },
      items: [{ ...completedSweep.items[0], sweep_id: 6, verdict: 'healthy', latency_ms: 600 }]
    }
    getHealthSweep.mockResolvedValueOnce(completedSweep).mockResolvedValue(partial)
    const wrapper = mountDrawer()
    await flushPromises()
    await wrapper.get('[data-testid="sweep-start"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-testid="sweep-start"]').trigger('click')
    await flushPromises()
    expect(createHealthSweep).toHaveBeenLastCalledWith(expect.objectContaining({ account_ids: [11] }))
    expect(wrapper.get('[data-account-id="11"]').text()).toContain('600 ms')
    expect(wrapper.get('[data-account-id="12"]').text()).toContain('800 ms')
    expect(wrapper.get('[data-testid="sweep-start"]').attributes('disabled')).toBeDefined()
    await wrapper.setProps({ show: false })
    await wrapper.setProps({ show: true })
    await flushPromises()
    expect(wrapper.get('[data-account-id="12"]').text()).toContain('availability.healthy')
    expect(wrapper.get('[data-account-id="12"]').text()).toContain('800 ms')
    expect(createHealthSweep).toHaveBeenCalledTimes(2)
    wrapper.unmount()
  })

  it('offers a full retest even when every account is healthy', async () => {
    createHealthSweep.mockResolvedValue(completedSweep.sweep)
    getHealthSweep.mockResolvedValue({ ...completedSweep, items: completedSweep.items.map(item => ({ ...item, verdict: 'healthy' })) })
    const wrapper = mountDrawer()
    await flushPromises()
    await wrapper.get('[data-testid="sweep-start"]').trigger('click')
    await flushPromises()
    expect(wrapper.get('[data-testid="sweep-start"]').attributes('disabled')).toBeDefined()
    await wrapper.get('[data-testid="sweep-start-all"]').trigger('click')
    await flushPromises()
    expect(createHealthSweep).toHaveBeenLastCalledWith(expect.objectContaining({ account_ids: [11, 12] }))
    wrapper.unmount()
  })

  it('sorts latency in both directions while keeping missing latency last', async () => {
    list.mockResolvedValue({ items: [
      { id: 11, name: 'bad', platform: 'openai' },
      { id: 12, name: 'ok', platform: 'openai' },
      { id: 13, name: 'untested', platform: 'openai' }
    ], pages: 1 })
    createHealthSweep.mockResolvedValue(completedSweep.sweep)
    getHealthSweep.mockResolvedValue(completedSweep)
    const wrapper = mountDrawer()
    await flushPromises()
    await wrapper.get('[data-testid="sweep-start"]').trigger('click')
    await flushPromises()
    const order = () => wrapper.findAll('tbody tr[data-account-id]').map(row => row.attributes('data-account-id'))
    expect(order()).toEqual(['12', '11', '13'])
    await wrapper.get('[data-testid="sweep-sort-latency"]').trigger('click')
    expect(order()).toEqual(['11', '12', '13'])
    await wrapper.get('[data-testid="sweep-sort-latency"]').trigger('click')
    expect(order()).toEqual(['12', '11', '13'])
    wrapper.unmount()
  })

  it('saves consecutive priorities for successful results, including slow accounts and stable latency ties', async () => {
    list.mockResolvedValue({ items: [11, 12, 13, 14, 15].map(id => ({ id, name: `account-${id}`, platform: 'openai', priority: 10 })), pages: 1 })
    createHealthSweep.mockResolvedValue(completedSweep.sweep)
    getHealthSweep.mockResolvedValue({ ...completedSweep, items: [
      ...completedSweep.items,
      { ...completedSweep.items[1], account_id: 13, verdict: 'slow', latency_ms: 25000 },
      { ...completedSweep.items[1], account_id: 14, latency_ms: 800 },
      { ...completedSweep.items[1], account_id: 15, latency_ms: 0 }
    ] })
    const wrapper = mountDrawer()
    await flushPromises()
    await wrapper.get('[data-testid="sweep-start"]').trigger('click')
    await flushPromises()
    // Display order has no effect on the priority ranking.
    await wrapper.get('[data-testid="sweep-sort-latency"]').trigger('click')
    await wrapper.get('[data-testid="sweep-auto-priority"]').trigger('click')
    await flushPromises()
    expect(updateAccount.mock.calls).toEqual([[12, { priority: 1 }], [14, { priority: 2 }], [13, { priority: 3 }]])
    expect(wrapper.get('[data-account-id="12"] td:nth-child(8)').text()).toBe('1')
    expect(wrapper.get('[data-account-id="11"] td:nth-child(8)').text()).toBe('10')
    expect(wrapper.get('[data-account-id="15"] td:nth-child(8)').text()).toBe('10')
    expect(wrapper.emitted('changed')).toHaveLength(1)
    wrapper.unmount()
  })

  it('reports priority update failures and continues with the remaining accounts', async () => {
    createHealthSweep.mockResolvedValue(completedSweep.sweep)
    getHealthSweep.mockResolvedValue({ ...completedSweep, items: completedSweep.items.map(item => ({ ...item, verdict: 'healthy' })) })
    updateAccount.mockRejectedValueOnce(new Error('save failed')).mockResolvedValueOnce({})
    const wrapper = mountDrawer()
    await flushPromises()
    await wrapper.get('[data-testid="sweep-start"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-testid="sweep-auto-priority"]').trigger('click')
    await flushPromises()
    expect(updateAccount.mock.calls).toEqual([[12, { priority: 1 }], [11, { priority: 2 }]])
    expect(wrapper.get('[role="alert"]').text()).toContain('save failed')
    expect(wrapper.get('[role="status"]').text()).toContain('"count":1,"failed":1')
    expect(wrapper.emitted('changed')).toHaveLength(1)
    wrapper.unmount()
  })

  it('applies retained results using their original sweep instead of the latest partial sweep', async () => {
    const confirm = vi.spyOn(window, 'confirm').mockReturnValue(true)
    createHealthSweep.mockResolvedValueOnce(completedSweep.sweep).mockResolvedValue({ ...completedSweep.sweep, id: 6 })
    getHealthSweep.mockResolvedValueOnce(completedSweep).mockResolvedValue({
      ...completedSweep,
      sweep: { ...completedSweep.sweep, id: 6 },
      items: [{ ...completedSweep.items[1], sweep_id: 6, verdict: 'slow', latency_ms: 23000 }]
    })
    applyHealthSweep.mockImplementation((_id: number, request: { account_ids: number[]; dry_run?: boolean }) => Promise.resolve({ would_affect: request.account_ids, applied_ids: request.dry_run ? [] : request.account_ids, skipped_ids: [] }))
    const wrapper = mountDrawer()
    await flushPromises()
    await wrapper.get('[data-testid="sweep-start"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-account-id="12"] [data-testid="sweep-test-account"]').trigger('click')
    await flushPromises()
    await wrapper.get('[data-account-id="11"] input[type="checkbox"]').setValue(true)
    await wrapper.get('[data-account-id="12"] input[type="checkbox"]').setValue(true)
    await wrapper.get('[data-testid="sweep-disable"]').trigger('click')
    await flushPromises()
    expect(applyHealthSweep.mock.calls.map(call => [call[0], call[1].account_ids])).toEqual([[5, [11]], [6, [12]], [5, [11]], [6, [12]]])
    expect(confirm).toHaveBeenCalledTimes(1)
    wrapper.unmount()
    confirm.mockRestore()
  })
})
