import { computed } from 'vue'
import { storeToRefs } from 'pinia'
import { useCashierStore } from '../stores/cashier'
import type { AuthMenuNode } from '../types/desktop'

export type AppView = string

export function flattenMenus(nodes: AuthMenuNode[] | undefined | null): AuthMenuNode[] {
  const out: AuthMenuNode[] = []
  const walk = (items: AuthMenuNode[]) => {
    for (const node of items) {
      out.push(node)
      if (node.children?.length) walk(node.children)
    }
  }
  walk(nodes ?? [])
  return out
}

function matchesMenu(node: AuthMenuNode, key: string): boolean {
  return node.code === key || node.route === key
}

export function isDirectoryMenu(node: AuthMenuNode): boolean {
  return node.type === 'directory'
}

export function isPageMenu(node: AuthMenuNode): boolean {
  return node.type !== 'directory' && node.type !== 'action' && Boolean((node.route || '').trim() || node.code)
}

export function menuViewOf(node: AuthMenuNode): string {
  return (node.route || node.code || '').trim()
}

/** 菜单 / 路由权限：用登录后拉取的 /me/menus 树判断，含子页面。 */
export function useMenu() {
  const cashier = useCashierStore()
  const { menus } = storeToRefs(cashier)
  const flatMenus = computed(() => flattenMenus(menus.value))
  const pageMenus = computed(() => flatMenus.value.filter(isPageMenu))

  function hasMenu(codeOrRoute: string): boolean {
    const key = codeOrRoute.trim()
    if (!key) return false
    return flatMenus.value.some((node) => matchesMenu(node, key))
  }

  function canAccessView(view: AppView): boolean {
    const key = String(view || '').trim()
    if (!key) return false
    return hasMenu(key)
  }

  function firstAccessibleView(fallback: AppView): AppView {
    const page = pageMenus.value.find((node) => menuViewOf(node))
    return page ? menuViewOf(page) : fallback
  }

  function menuNameOf(view: AppView): string {
    const key = String(view || '').trim()
    if (!key) return ''
    const page = pageMenus.value.find((node) => menuViewOf(node) === key || node.code === key || node.route === key)
    return page?.name || ''
  }

  return { menus, flatMenus, pageMenus, hasMenu, canAccessView, firstAccessibleView, menuNameOf }
}
