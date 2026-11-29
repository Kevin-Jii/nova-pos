/** 判断当前会话是否为平台管理员。 */
export function isPlatformSession(
  session?: { kind?: string } | null,
  identity?: { dataScope?: string } | null,
): boolean {
  return readText(session, 'kind', 'Kind') === 'platform' || readText(identity, 'dataScope', 'DataScope') === 'platform'
}

/** 安全地读取文本值，空值时返回空串。 */
function readText(value: unknown, ...keys: string[]): string {
  if (!value || typeof value !== 'object') return ''
  const record = value as Record<string, unknown>
  for (const key of keys) {
    const current = record[key]
    if (typeof current === 'string' && current.trim()) return current.trim()
  }
  return ''
}

/** 判断当前会话是否可以管理用户。 */
export function canManageUsers(
  permissions: string[],
  identity?: { dataScope?: string } | null,
  session?: { kind?: string } | null,
): boolean {
  if (!permissions.includes('user.read')) return false
  return isPlatformSession(session, identity) || readText(identity, 'dataScope', 'DataScope') === 'tenant'
}

/** 判断当前会话是否可以管理角色。 */
export function canManageRoles(
  permissions: string[],
  identity?: { dataScope?: string } | null,
  session?: { kind?: string } | null,
): boolean {
  if (!permissions.includes('role.read')) return false
  if (isPlatformSession(session, identity)) return true
  const scope = readText(identity, 'dataScope', 'DataScope')
  return scope === 'tenant' || scope === 'assigned_stores'
}

/** 返回一份空的菜单快照。 */
export function emptyMenuSnapshot(storeId = ''): { schemaVersion: 2; storeId: string; categories: [] } {
  return { schemaVersion: 2, storeId, categories: [] }
}

/** 判断当前会话是否可以管理门店设置。 */
export function canManageStoreSettings(
  permissions: string[],
  identity?: { dataScope?: string } | null,
  session?: { kind?: string } | null,
): boolean {
  if (isPlatformSession(session, identity)) return false
  return permissions.includes('store.read')
}

