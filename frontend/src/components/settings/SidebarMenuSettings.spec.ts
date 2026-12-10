import { defineComponent } from 'vue'
import { mount } from '@vue/test-utils'
import { createI18n } from 'vue-i18n'
import { describe, expect, it } from 'vitest'
import Panel from './SidebarMenuSettings.vue'
import zh from '@/i18n/locales/zh'

const Host = defineComponent({
  components: { Panel },
  data: () => ({ hidden: ['/connect', '/future-entry'], smart: ['/admin/qqbot/overview'], custom: [{ id: 'fixture', label: 'Custom fixture', icon_svg: '', url: 'https://example.com', visibility: 'user' as const, sort_order: 0 }] }),
  template: '<Panel v-model="hidden" v-model:smart-ops-hidden="smart" :custom-menus="custom" />',
})
const render = () => mount(Host, { global: { plugins: [createI18n({ legacy: false, locale: 'zh', messages: { zh } })], stubs: { HelpTooltip: true } } })

describe('sidebar menu settings', () => {
  it('edits menu and legacy smart-operation choices without clearing unknown preferences', async () => {
    const wrapper = render()
    const connect = wrapper.get('[data-menu-path="/connect"]')
    expect(connect.attributes('aria-checked')).toBe('false')
    await connect.trigger('click')
    expect(wrapper.vm.hidden).toEqual(['/future-entry'])
    await wrapper.get('[data-menu-path="/admin/qqbot/overview"]').trigger('click')
    expect(wrapper.vm.smart).toEqual([])
    await wrapper.get('[data-menu-path="/custom/fixture"]').trigger('click')
    expect(wrapper.vm.hidden).toContain('/custom/fixture')
    expect(wrapper.find('[data-menu-path="/admin/settings"]').exists()).toBe(false)
    wrapper.unmount()
  })
  it('limits bulk changes to search matches and preserves unrelated menu states', async () => {
    const wrapper = render()
    await wrapper.get('input[type=search]').setValue('接入中心')
    expect(wrapper.findAll('[role=switch]')).toHaveLength(1)
    await wrapper.get('button.btn-secondary').trigger('click')
    expect(wrapper.vm.hidden).toEqual(['/future-entry'])
    expect(wrapper.vm.smart).toEqual(['/admin/qqbot/overview'])
    await wrapper.findAll('button.btn-secondary')[1].trigger('click')
    expect(wrapper.vm.hidden).toEqual(['/future-entry', '/connect'])
    wrapper.unmount()
  })
})
