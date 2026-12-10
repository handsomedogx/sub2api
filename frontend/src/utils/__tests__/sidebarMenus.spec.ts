import { describe, expect, it } from 'vitest'
import { filterSidebarMenus } from '../sidebarMenus'
import { SIDEBAR_MENU_GROUPS } from '@/constants/sidebarMenus'

describe('sidebar menu preferences', () => {
  it('removes links and empty containers while keeping the recovery settings entry', () => {
    const menu = [
      { path: '/admin/settings' },
      { path: '/connect' },
      { path: '/admin/channels', children: [{ path: '/admin/channels/pricing' }] },
    ]
    expect(filterSidebarMenus(menu, ['/admin/settings', '/connect', '/admin/channels/pricing'])).toEqual([{ path: '/admin/settings' }])
    expect(menu[2].children).toHaveLength(1)
  })
  it('keeps other order children when hiding the order-list link with the same parent path', () => {
    const orders = { path: '/admin/orders', children: [{ path: '/admin/orders' }, { path: '/admin/orders/plans' }] }
    expect(filterSidebarMenus([orders], ['/admin/orders'])).toEqual([{ ...orders, children: [{ path: '/admin/orders/plans' }] }])
    expect(filterSidebarMenus([{ path: '/admin/orders', children: [] }], [])).toEqual([])
  })
  it('includes connect hub and has no ambiguous repeated menu keys', () => {
    const paths = SIDEBAR_MENU_GROUPS.flatMap(group => group.items.map(item => item.path))
    expect(paths).toContain('/connect')
    expect(new Set(paths).size).toBe(paths.length)
    expect(paths).not.toContain('/admin/settings')
  })
})
