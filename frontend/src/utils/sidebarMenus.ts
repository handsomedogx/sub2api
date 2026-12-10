interface SidebarEntry {
  path: string
  children?: SidebarEntry[]
}

export function isSidebarMenuVisible(path: string, hidden: readonly string[] = []): boolean {
  return path === '/admin/settings' || !hidden.includes(path)
}

// Run after permission and feature filtering. Empty containers are not links.
// /admin/orders is both a container and a child link: hide only its child link.
export function filterSidebarMenus<T extends SidebarEntry>(items: T[], hidden: readonly string[] = []): T[] {
  return items.flatMap(item => {
    if (item.children) {
      const children = filterSidebarMenus(item.children, hidden)
      return children.length ? [{ ...item, children } as T] : []
    }
    return isSidebarMenuVisible(item.path, hidden) ? [item] : []
  })
}
