import type { App, DirectiveBinding, ObjectDirective } from 'vue'
import { watch } from 'vue'
import { usePermission } from '../composables/usePermission'
import { useMenu } from '../composables/useMenu'
import { useCashierStore } from '../stores/cashier'

/**
 * 权限指令约定：
 * - v-menu="'catalog'" 或 v-menu="{ code: 'menu.catalog' }"：无菜单权限时默认从 DOM 移除。
 * - v-permission="'catalog.write'"：无按钮权限时默认从 DOM 移除（v-if 语义，避免仅禁用仍可点击）。
 * - 需要保留元素并禁用时使用修饰符：v-permission.disable / v-menu.disable。
 * - 指令会监听 cashier store 的 permissions / menus，登录、切角色或 refreshAuthorization 后自动更新。
 */
type DirectiveValue = string | { code?: string; route?: string } | null | undefined

type BindingMeta = {
  stop?: () => void
  placeholder?: Comment
  disabled?: boolean
}

const META = '__novaAuthDirective' as const

function resolveKey(value: DirectiveValue): string {
  if (!value) return ''
  if (typeof value === 'string') return value.trim()
  return (value.code || value.route || '').trim()
}

function isAllowed(kind: 'permission' | 'menu', key: string): boolean {
  if (!key) return false
  if (kind === 'permission') return usePermission().hasPermission(key)
  return useMenu().hasMenu(key)
}

function applyState(el: HTMLElement, allowed: boolean, disable: boolean) {
  const meta = (el as HTMLElement & { [META]?: BindingMeta })[META] ?? {}
  ;(el as HTMLElement & { [META]?: BindingMeta })[META] = meta
  if (disable) {
    restore(el, meta)
    el.toggleAttribute('disabled', !allowed)
    el.classList.toggle('pointer-events-none', !allowed)
    el.classList.toggle('opacity-50', !allowed)
    if (!allowed) el.setAttribute('aria-disabled', 'true')
    else el.removeAttribute('aria-disabled')
    meta.disabled = !allowed
    return
  }
  el.removeAttribute('disabled')
  el.classList.remove('pointer-events-none', 'opacity-50')
  el.removeAttribute('aria-disabled')
  const parent = el.parentNode
  if (!allowed) {
    if (parent) {
      if (!meta.placeholder) meta.placeholder = document.createComment('v-auth')
      parent.replaceChild(meta.placeholder, el)
    }
    return
  }
  restore(el, meta)
}

function restore(el: HTMLElement, meta: BindingMeta) {
  if (meta.placeholder?.parentNode) {
    meta.placeholder.parentNode.replaceChild(el, meta.placeholder)
  }
}

function bind(kind: 'permission' | 'menu'): ObjectDirective<HTMLElement, DirectiveValue> {
  const run = (el: HTMLElement, binding: DirectiveBinding<DirectiveValue>) => {
    const cashier = useCashierStore()
    const meta = (el as HTMLElement & { [META]?: BindingMeta })[META] ?? {}
    meta.stop?.()
    const update = () => {
      applyState(el, isAllowed(kind, resolveKey(binding.value)), Boolean(binding.modifiers.disable))
    }
    update()
    meta.stop = watch(
      () => [cashier.permissions, cashier.menus] as const,
      update,
      { deep: true },
    )
    ;(el as HTMLElement & { [META]?: BindingMeta })[META] = meta
  }
  return {
    mounted: run,
    updated: run,
    unmounted(el) {
      const meta = (el as HTMLElement & { [META]?: BindingMeta })[META]
      meta?.stop?.()
      if (meta) restore(el, meta)
    },
  }
}

export function registerPermissionDirectives(app: App) {
  app.directive('permission', bind('permission'))
  app.directive('menu', bind('menu'))
}
