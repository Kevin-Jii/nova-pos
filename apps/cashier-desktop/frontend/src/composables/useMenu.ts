import { computed } from 'vue'
import { storeToRefs } from 'pinia'
import { useCashierStore } from '../stores/cashier'
import type { AuthMenuNode } from '../types/desktop'

export type AppView = string

/** 把菜单树展平为一维列表。 */
export function flattenMenus(nodes: AuthMenuNode[] | undefined | null): AuthMenuNode[] {
  const out: AuthMenuNode[] = []
  /** 递归遍历菜单树并执行回调。 */
  const walk = (items: AuthMenuNode[]) => {
    for (const node of items) {
      out.push(node)
      if (node.children?.length) walk(node.children)
    }
  }
  walk(nodes ?? [])
  return out
}

/** 判断菜单是否匹配指定编码或路由。 */
function matchesMenu(node: AuthMenuNode, key: string): boolean {
  return node.code === key || node.route === key
}

/** 判断菜单是否为目录类型。 */
export function isDirectoryMenu(node: AuthMenuNode): boolean {
  return node.type === 'directory'
}

/** 判断菜单是否为页面类型。 */
export function isPageMenu(node: AuthMenuNode): boolean {
  return node.type !== 'directory' && node.type !== 'action' && Boolean((node.route || '').trim() || node.code)
}

/** 根据菜单定义得到对应的界面视图标识。 */
export function menuViewOf(node: AuthMenuNode): string {
  return (node.route || node.code || '').trim()
}

/** 菜单 / 路由权限：用登录后拉取的 /me/menus 树判断，含子页面。 */
export function useMenu() {
  const cashier = useCashierStore()
  const { menus } = storeToRefs(cashier)
  const flatMenus = computed(() => flattenMenus(menus.value))
  const pageMenus = computed(() => flatMenus.value.filter(isPageMenu))

  /** 判断当前用户是否拥有指定菜单。 */
  function hasMenu(codeOrRoute: string): boolean {
    const key = codeOrRoute.trim()
    if (!key) return false
    return flatMenus.value.some((node) => matchesMenu(node, key))
  }

  /** 判断当前用户是否可以进入指定视图。 */
  function canAccessView(view: AppView): boolean {
    const key = String(view || '').trim()
    if (!key) return false
    return hasMenu(key)
  }

  /** 返回当前用户可访问的第一个视图。 */
  function firstAccessibleView(fallback: AppView): AppView {
    const page = pageMenus.value.find((node) => menuViewOf(node))
    return page ? menuViewOf(page) : fallback
  }

  /** 返回指定菜单的显示名称。 */
  function menuNameOf(view: AppView): string {
    const key = String(view || '').trim()
    if (!key) return ''
    const page = pageMenus.value.find((node) => menuViewOf(node) === key || node.code === key || node.route === key)
    return page?.name || ''
  }

  return { menus, flatMenus, pageMenus, hasMenu, canAccessView, firstAccessibleView, menuNameOf }
}
