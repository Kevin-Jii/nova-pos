import { useCashierStore } from '../stores/cashier'

/** 按钮 / 接口权限：从登录后写入 cashier store 的权限码判断，不要在页面里自行扫描数组。 */
export function usePermission() {
  const cashier = useCashierStore()

  /** 判断当前用户是否具备指定权限。 */
  function hasPermission(code: string): boolean {
    const key = code.trim()
    if (!key) return false
    return cashier.permissions.includes(key)
  }

  /** 与 hasPermission 相同，便于替换历史 can(...) 调用。 */
  const can = hasPermission

  return { hasPermission, can }
}
