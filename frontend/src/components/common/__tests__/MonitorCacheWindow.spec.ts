import { defineComponent } from 'vue'
import { flushPromises, mount } from '@vue/test-utils'
import { beforeEach, describe, expect, it, vi } from 'vitest'
import MonitorCacheWindow from '../MonitorCacheWindow.vue'
import MonitorHero from '@/components/user/monitor/MonitorHero.vue'

const mocks = vi.hoisted(() => ({ get: vi.fn(), update: vi.fn(), showError: vi.fn() }))
vi.mock('@/api/admin/settings', () => ({ getSettings: mocks.get, updateSettings: mocks.update }))
vi.mock('@/stores/app', () => ({ useAppStore: () => ({ showError: mocks.showError }) }))
vi.mock('vue-i18n', () => ({ useI18n: () => ({ t: (key: string) => key }) }))

const Host = defineComponent({
  components: { MonitorCacheWindow },
  data: () => ({ selected: '1h' as '1h' | '24h' }),
  template: '<MonitorCacheWindow v-model="selected" />',
})

beforeEach(() => {
  vi.resetAllMocks()
  mocks.get.mockResolvedValue({ channel_monitor_cache_window: '1h' })
  mocks.update.mockImplementation(async (value) => value)
})

describe('admin monitor cache window', () => {
  it('loads the site setting and persists only this field before updating selection', async () => {
    mocks.get.mockResolvedValue({ channel_monitor_cache_window: '24h' })
    const wrapper = mount(Host)
    expect(wrapper.get('[data-testid="monitor-cache-window-1h"]').attributes('disabled')).toBeDefined()
    await flushPromises()
    expect(wrapper.get('[data-testid="monitor-cache-window-24h"]').attributes('aria-pressed')).toBe('true')
    await wrapper.get('[data-testid="monitor-cache-window-1h"]').trigger('click')
    await flushPromises()
    expect(mocks.update).toHaveBeenCalledWith({ channel_monitor_cache_window: '1h' })
    expect(wrapper.get('[data-testid="monitor-cache-window-1h"]').attributes('aria-pressed')).toBe('true')
    wrapper.unmount()
  })

  it('keeps the saved selection on failure and prevents overlapping writes', async () => {
    let reject!: (err: Error) => void
    mocks.update.mockImplementation(() => new Promise((_, fail) => { reject = fail }))
    const wrapper = mount(Host)
    await flushPromises()
    await wrapper.get('[data-testid="monitor-cache-window-24h"]').trigger('click')
    await wrapper.get('[data-testid="monitor-cache-window-24h"]').trigger('click')
    expect(mocks.update).toHaveBeenCalledTimes(1)
    expect(wrapper.get('[data-testid="monitor-cache-window-1h"]').attributes('aria-pressed')).toBe('true')
    reject(new Error('save failed'))
    await flushPromises()
    expect(mocks.showError).toHaveBeenCalled()
    expect(wrapper.get('[data-testid="monitor-cache-window-1h"]').attributes('aria-pressed')).toBe('true')
    wrapper.unmount()
  })

  it('does not expose the setting in the user toolbar', () => {
    const wrapper = mount(MonitorHero, {
      props: { overallStatus: 'operational', intervalSeconds: 60, window: '7d', loading: false },
      global: { stubs: { Icon: true, AutoRefreshButton: true } },
    })
    expect(wrapper.find('[data-testid="monitor-cache-window"]').exists()).toBe(false)
    wrapper.unmount()
  })
})
