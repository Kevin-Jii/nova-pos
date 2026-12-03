import { onBeforeUnmount, toValue, watchEffect, type MaybeRefOrGetter } from 'vue'
import { useAppShell } from './useAppShell'

/**
 * 覆盖顶栏当前页标题。
 * 传入空值时恢复为该视图的默认标题（页面标题配置或菜单名）。
 * 组件卸载时自动清除覆盖，避免残留到下一页。
 */
export function usePageTitle(title: MaybeRefOrGetter<string | undefined>) {
  const shell = useAppShell()

  watchEffect(() => {
    const value = toValue(title)?.trim() ?? ''
    shell.setPageTitle(value)
  })

  onBeforeUnmount(() => {
    shell.setPageTitle('')
  })
}
