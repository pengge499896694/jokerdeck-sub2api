import { describe, expect, it, vi, beforeEach } from 'vitest'
import { flushPromises, mount } from '@vue/test-utils'
import HealthSweepDrawer from '../HealthSweepDrawer.vue'

const createHealthSweep = vi.fn()
const getHealthSweep = vi.fn()
const applyHealthSweep = vi.fn()

vi.mock('@/api/admin/accounts', () => ({
  createHealthSweep: (...args: unknown[]) => createHealthSweep(...args),
  getHealthSweep: (...args: unknown[]) => getHealthSweep(...args),
  applyHealthSweep: (...args: unknown[]) => applyHealthSweep(...args)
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
  })

  it('sends the configured slow threshold in milliseconds', async () => {
    createHealthSweep.mockResolvedValue({ ...completedSweep.sweep })
    getHealthSweep.mockResolvedValue(completedSweep)

    const wrapper = mountDrawer()
    await wrapper.findAll('button').at(-1)!.trigger('click')
    await flushPromises()

    expect(createHealthSweep).toHaveBeenCalledWith(expect.objectContaining({ group_id: 3 }))
    const payload = createHealthSweep.mock.calls[0][0] as { slow_threshold_ms: number }
    // Default 20 s UI field must be forwarded as 20000 ms.
    expect(payload.slow_threshold_ms).toBe(20000)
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
    await wrapper.findAll('button').at(-1)!.trigger('click')
    await flushPromises()

    // Select the one failing account first; the action bar is disabled otherwise.
    await wrapper.find('tbody input[type="checkbox"]').setValue(true)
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
    await wrapper.findAll('button').at(-1)!.trigger('click')
    await flushPromises()

    expect(wrapper.text()).toContain('bad')
    expect(wrapper.text()).toContain('403')
  })
})
