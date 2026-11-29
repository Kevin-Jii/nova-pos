import type { DiningTableDTO } from '../types/desktop'

const openedAt = new Date(Date.now() - 8 * 60 * 1000).toISOString()
const tables: DiningTableDTO[] = [
  { id: 't1', areaId: 'a1', code: 'A01', name: '靠窗一桌', capacity: 4, sortOrder: 1, status: 1, occupied: true, floorStatus: 'opened', openSession: { id: 's1', tableId: 't1', guestCount: 3, serviceMode: 'dine_in', status: 'open', openedAt, note: '', cookingOrderCount: 0, readyOrderCount: 0 } },
  { id: 't2', areaId: 'a1', code: 'A02', name: '卡座', capacity: 2, sortOrder: 2, status: 1, occupied: true, floorStatus: 'dining', openSession: { id: 's2', tableId: 't2', guestCount: 1, serviceMode: 'takeaway', status: 'open', openedAt, note: '', cookingOrderCount: 1, readyOrderCount: 0, activeOrderId: 'o2', activeOrderTotal: 2800, activeOrderStatus: 'confirmed' } },
  { id: 't3', areaId: 'a2', code: 'B01', name: '包厢1', capacity: 8, sortOrder: 1, status: 1, occupied: false, floorStatus: 'idle' },
  { id: 't4', areaId: 'a3', code: '打包-1', name: '打包-1', capacity: 1, sortOrder: 1, status: 1, occupied: false, floorStatus: 'idle' },
]

/** 楼面预览辅助：直接返回成功结果。 */
function ok(data: unknown) {
  return Promise.resolve(data)
}

/** 在开发预览模式下安装楼面演示数据。 */
export function installFloorPreview() {
  const app = {
    LoadLoginPreferences: () => ok({ remember: false, baseURL: '', username: '', password: '' }),
    GetSession: () => ok({ authenticated: true, kind: 'tenant', storeId: 'store-1', tenantId: 'tenant-1', user: { id: 'user-1', tenantId: 'tenant-1', username: 'cashier', displayName: '收银员' } }),
    GetMe: () => ok({ tenantId: 'tenant-1', userId: 'user-1', storeId: 'store-1', username: 'cashier', displayName: '收银员', dataScope: 'assigned_stores' }),
    ListStores: () => ok([{ storeId: 'store-1', code: 'S001', name: '示例门店' }]),
    GetPermissions: () => ok(['dining.read', 'dining.manage', 'dining.session.open', 'dining.session.close', 'order.create', 'order.confirm', 'payment.cash.create', 'shift.open', 'shift.read']),
    SelectStore: () => ok({ authenticated: true, kind: 'tenant', storeId: 'store-1', tenantId: 'tenant-1', user: { id: 'user-1', tenantId: 'tenant-1', username: 'cashier', displayName: '收银员' } }),
    LoadCashierData: () => ok({
      me: { tenantId: 'tenant-1', userId: 'user-1', storeId: 'store-1', username: 'cashier', displayName: '收银员', dataScope: 'assigned_stores' },
      permissions: ['dining.read', 'dining.manage', 'dining.session.open', 'dining.session.close', 'order.create', 'order.confirm', 'payment.cash.create', 'shift.open', 'shift.read', 'catalog.read'],
      menu: { id: 'menu-1', storeId: 'store-1', version: 3, snapshotSha256: 'preview', publishedAt: openedAt, snapshot: { schemaVersion: 2, storeId: 'store-1', categories: [{ id: 'c1', code: 'hot', name: '热菜', sortOrder: 1, products: [{ id: 'p1', code: 'P001', name: '番茄牛腩', productType: 'standard', sortOrder: 1, specGroups: [], modifierGroups: [], skus: [{ id: 'sku1', code: 'P001', name: '标准', finalPriceAmount: 4800, available: true, isDefault: true, sortOrder: 1, specValueIds: [] }] }] }] } },
      cashDrawers: [{ id: 'd1', storeId: 'store-1', code: 'D01', name: '默认钱箱', deviceId: '', isDefault: true, status: 1 }],
      currentShift: { id: 'shift-1', storeId: 'store-1', drawerId: 'd1', shiftNo: 'S001', status: 'open', openingFloatAmount: 0 },
    }),
    ListDiningAreas: () => ok({ items: [{ id: 'a1', code: 'hall', name: '大厅', sortOrder: 1, status: 1 }, { id: 'a2', code: 'room', name: '包厢', sortOrder: 2, status: 1 }, { id: 'a3', code: 'pack', name: '打包', sortOrder: 3, status: 1 }] }),
    ListDiningTables: () => ok({ items: tables.map((table) => ({ ...table, openSession: table.openSession ? { ...table.openSession } : undefined })) }),
    OpenDiningSession: (tableID: string, input: { guestCount: number; serviceMode: 'dine_in' | 'takeaway'; note?: string }) => {
      const table = tables.find((item) => item.id === tableID)
      if (!table) return Promise.reject(new Error('未找到桌台'))
      table.occupied = true
      table.floorStatus = 'opened'
      table.openSession = { id: `s-${tableID}`, tableId: tableID, guestCount: input.guestCount, serviceMode: input.serviceMode, status: 'open', openedAt: new Date().toISOString(), note: input.note || '', cookingOrderCount: 0, readyOrderCount: 0 }
      return ok(table.openSession)
    },
    CloseDiningSession: (sessionID: string) => {
      const table = tables.find((item) => item.openSession?.id === sessionID)
      if (!table?.openSession) return Promise.reject(new Error('未找到开台'))
      if (table.openSession.cookingOrderCount || table.openSession.readyOrderCount) return Promise.reject(new Error('还有未完成订单，不能关台'))
      const closed = table.openSession
      table.occupied = false
      table.floorStatus = 'idle'
      table.openSession = undefined
      return ok(closed)
    },
    CreateDiningArea: (input: { code: string; name: string }) => ok({ id: `a-${input.code}`, code: input.code, name: input.name, sortOrder: 9, status: 1 }),
    CreateDiningTable: (input: { areaId: string; code: string; name: string; capacity: number }) => {
      const table: DiningTableDTO = { id: `t-${input.code}`, areaId: input.areaId, code: input.code, name: input.name, capacity: input.capacity, sortOrder: 9, status: 1, occupied: false, floorStatus: 'idle' }
      tables.push(table)
      return ok(table)
    },
    GetOrder: (orderID: string) => ok({
      id: orderID,
      orderNo: 'A-2',
      status: 'confirmed',
      totalAmount: 2800,
      items: [{ id: 'line-1', productName: '番茄牛腩', skuName: '标准', quantity: 1, amount: 2800, note: '' }],
    }),
    SubmitTableOrder: (input: { pay: boolean; sessionId: string; items: Array<{ quantity: number }>; receivedAmount: number; activeOrderTotal: number; expectedAmount: number }) => {
      const table = tables.find((item) => item.openSession?.id === input.sessionId)
      const total = input.activeOrderTotal + input.items.reduce((sum, item) => sum + item.quantity * 4800, 0)
      if (table?.openSession) {
        if (input.pay) {
          table.openSession.cookingOrderCount = 0
          table.openSession.readyOrderCount = 0
          table.openSession.activeOrderId = undefined
          table.openSession.activeOrderTotal = 0
          table.floorStatus = 'opened'
        } else {
          table.openSession.cookingOrderCount = 1
          table.openSession.activeOrderId = 'order-preview'
          table.openSession.activeOrderTotal = total
          table.floorStatus = 'dining'
        }
      }
      return ok({ order: { id: 'order-preview', totalAmount: total, status: input.pay ? 'completed' : 'confirmed' }, payment: input.pay ? { id: 'pay-1', orderId: 'order-preview', amount: total, receivedAmount: input.receivedAmount, changeAmount: input.receivedAmount - total, status: 'succeeded' } : { id: '', orderId: '', amount: 0, receivedAmount: 0, changeAmount: 0, status: '' } })
    },
    ClearSession: () => ok(undefined),
    Logout: () => ok(undefined),
    Configure: () => ok(undefined),
  }
  ;(window as unknown as { go: { main: { App: typeof app } } }).go = { main: { App: app } }
}
