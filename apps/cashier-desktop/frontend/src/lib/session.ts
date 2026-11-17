export function isPlatformSession(
  session?: { kind?: string } | null,
  identity?: { dataScope?: string } | null,
): boolean {
  return readText(session, 'kind', 'Kind') === 'platform' || readText(identity, 'dataScope', 'DataScope') === 'platform'
}

function readText(value: unknown, ...keys: string[]): string {
  if (!value || typeof value !== 'object') return ''
  const record = value as Record<string, unknown>
  for (const key of keys) {
    const current = record[key]
    if (typeof current === 'string' && current.trim()) return current.trim()
  }
  return ''
}

export function canManageUsers(
  permissions: string[],
  identity?: { dataScope?: string } | null,
  session?: { kind?: string } | null,
): boolean {
  if (!permissions.includes('user.read')) return false
  return isPlatformSession(session, identity) || readText(identity, 'dataScope', 'DataScope') === 'tenant'
}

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

export function emptyMenuSnapshot(storeId = ''): { schemaVersion: 2; storeId: string; categories: [] } {
  return { schemaVersion: 2, storeId, categories: [] }
}

export function canManageStoreSettings(
  permissions: string[],
  identity?: { dataScope?: string } | null,
  session?: { kind?: string } | null,
): boolean {
  if (isPlatformSession(session, identity)) return false
  return permissions.includes('store.read')
}

