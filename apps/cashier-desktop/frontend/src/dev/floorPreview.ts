import type { DiningAreaDTO, DiningTableDTO, MenuSnapshotV2 } from '../types/desktop'

const openedAt = new Date(Date.now() - 8 * 60 * 1000).toISOString()
const areas: DiningAreaDTO[] = [
  { id: 'a1', code: 'hall', name: '大厅', sortOrder: 1, status: 1 },
  { id: 'a2', code: 'room', name: '包厢', sortOrder: 2, status: 1 },
  { id: 'a3', code: 'pack', name: '外带', sortOrder: 3, status: 1 },
]
const tables: DiningTableDTO[] = [
  { id: 't1', areaId: 'a1', code: 'A01', name: '靠窗一桌', capacity: 4, sortOrder: 1, status: 1, qrStatus: 1, qrScanCount: 0, occupied: true, floorStatus: 'opened', openSession: { id: 's1', tableId: 't1', guestCount: 3, serviceMode: 'dine_in', status: 'open', openedAt, note: '', cookingOrderCount: 0, readyOrderCount: 0, orderTotal: 0, paidAmount: 0, unpaidAmount: 0 } },
  { id: 't2', areaId: 'a1', code: 'A02', name: '卡座', capacity: 2, sortOrder: 2, status: 1, qrStatus: 1, qrScanCount: 0, occupied: true, floorStatus: 'dining', openSession: { id: 's2', tableId: 't2', guestCount: 1, serviceMode: 'takeaway', status: 'open', openedAt, note: '', cookingOrderCount: 1, readyOrderCount: 0, activeOrderId: 'o2', activeOrderTotal: 2800, activeOrderStatus: 'confirmed', orderTotal: 2800, paidAmount: 0, unpaidAmount: 2800 } },
  { id: 't5', areaId: 'a1', code: 'A03', name: '扫码桌', capacity: 4, sortOrder: 3, status: 1, qrStatus: 1, qrScanCount: 1, occupied: true, floorStatus: 'pending_accept', openSession: { id: 's5', tableId: 't5', guestCount: 2, serviceMode: 'dine_in', status: 'open', openedAt, note: '', cookingOrderCount: 1, readyOrderCount: 0, pendingAcceptCount: 1, activeOrderId: 'scan-1', activeOrderTotal: 1800, activeOrderStatus: 'confirmed', orderTotal: 1800, paidAmount: 0, unpaidAmount: 1800 } },
  { id: 't3', areaId: 'a2', code: 'B01', name: '包厢1', capacity: 8, sortOrder: 1, status: 1, qrStatus: 1, qrScanCount: 0, occupied: false, floorStatus: 'idle' },
  { id: 't4', areaId: 'a3', code: '外带-1', name: '外带-1', capacity: 1, sortOrder: 1, status: 1, qrStatus: 1, qrScanCount: 0, occupied: false, floorStatus: 'idle' },
]

/** 楼面预览辅助：直接返回成功结果。 */
function ok(data: unknown) {
  return Promise.resolve(data)
}

const previewMenu: MenuSnapshotV2 = {
  schemaVersion: 2 as const,
  storeId: 'store-1',
  categories: [{
    id: 'c1', code: 'hot', name: '热菜', sortOrder: 1,
    products: [
      { id: 'p1', code: 'P001', name: '番茄牛腩', productType: 'standard', sortOrder: 1, specGroups: [], modifierGroups: [], skus: [{ id: 'sku1', code: 'P001', name: '标准', finalPriceAmount: 4800, available: true, isDefault: true, sortOrder: 1, specValueIds: [] }] },
      {
        id: 'p2', code: 'P002', name: '美式咖啡', productType: 'standard', sortOrder: 2,
        specGroups: [{ id: 'spec-size', code: 'size', name: '杯型', values: [{ id: 'size-m', code: 'm', name: '中杯', sortOrder: 1 }, { id: 'size-l', code: 'l', name: '大杯', sortOrder: 2 }] }],
        modifierGroups: [{ id: 'mg-opt', code: 'extra', name: '可选加料', minSelect: 0, maxSelect: 2, allowRepeat: true, modifiers: [{ id: 'mod-shot', code: 'shot', name: '浓缩', priceAmount: 300, sortOrder: 1 }] }],
        skus: [
          { id: 'sku-m', code: 'P002-M', name: '中杯', finalPriceAmount: 1800, available: true, isDefault: true, sortOrder: 1, specValueIds: ['size-m'] },
          { id: 'sku-l', code: 'P002-L', name: '大杯', finalPriceAmount: 2200, available: true, isDefault: false, sortOrder: 2, specValueIds: ['size-l'] },
        ],
      },
      {
        id: 'p3', code: 'P003', name: '奶茶', productType: 'standard', sortOrder: 3, specGroups: [],
        modifierGroups: [{ id: 'mg-sugar', code: 'sugar', name: '糖度', minSelect: 1, maxSelect: 1, allowRepeat: false, modifiers: [{ id: 'sugar-0', code: 'none', name: '无糖', priceAmount: 0, sortOrder: 1 }, { id: 'sugar-50', code: 'half', name: '半糖', priceAmount: 0, sortOrder: 2 }] }],
        skus: [{ id: 'sku-tea', code: 'P003', name: '标准', finalPriceAmount: 1600, available: true, isDefault: true, sortOrder: 1, specValueIds: [] }],
      },
      {
        id: 'p4', code: 'P004', name: '商务套餐', productType: 'combo', sortOrder: 4, specGroups: [], modifierGroups: [],
        combo: { id: 'combo-1', name: '商务套餐', groups: [{ id: 'cg-drink', name: '饮品', minSelect: 1, maxSelect: 1, options: [{ id: 'opt-cola', skuId: 'sku-cola', name: '可乐', available: true, priceDeltaAmount: 0, isDefault: true, sortOrder: 1 }, { id: 'opt-lemon', skuId: 'sku-lemon', name: '柠檬茶', available: true, priceDeltaAmount: 200, isDefault: false, sortOrder: 2 }] }] },
        skus: [{ id: 'sku-set', code: 'P004', name: '套餐', finalPriceAmount: 3900, available: true, isDefault: true, sortOrder: 1, specValueIds: [] }],
      },
    ],
  }],
}

type PreviewOrder = {
  id: string
  orderNo: string
  status: string
  orderType: string
  source?: string
  acceptanceStatus?: string
  rejectReason?: string
  pendingBatchNo?: number
  tableCode?: string
  totalAmount: number
  items: Array<{ id: string; batchNo?: number; productName: string; skuName: string; quantity: number; amount: number; note: string; selectionSummary?: string }>
}
const previewOrders = new Map<string, PreviewOrder>()
previewOrders.set('o2', {
  id: 'o2',
  orderNo: 'A-2',
  status: 'confirmed',
  orderType: 'takeaway',
  source: 'pos',
  totalAmount: 2800,
  items: [{ id: 'line-1', productName: '番茄牛腩', skuName: '标准', quantity: 1, amount: 2800, note: '' }],
})
const scanOrders: PreviewOrder[] = [{
  id: 'scan-1',
  orderNo: 'S-1',
  status: 'confirmed',
  orderType: 'dine_in',
  source: 'qr_order',
  acceptanceStatus: 'pending',
  pendingBatchNo: 1,
  tableCode: 'A03',
  totalAmount: 1800,
  items: [
    { id: 'scan-line-1', batchNo: 1, productName: '茉莉绿茶', skuName: '标准', quantity: 1, amount: 1000, note: '' },
    { id: 'scan-line-2', batchNo: 1, productName: '番茄牛腩', skuName: '标准', quantity: 1, amount: 800, note: '' },
  ],
}]
window.setTimeout(() => {
  scanOrders.push({
    id: 'scan-2',
    orderNo: 'S-2',
    status: 'confirmed',
    orderType: 'dine_in',
    source: 'qr_order',
    acceptanceStatus: 'pending',
    pendingBatchNo: 1,
    tableCode: 'A03',
    totalAmount: 1600,
    items: [{ id: 'scan-line-3', batchNo: 1, productName: '美式咖啡', skuName: '中杯', quantity: 1, amount: 1600, note: '' }],
  })
}, 2500)

/** 把预览订单复制成收银台读取的详情。 */
function previewDetail(order: PreviewOrder) {
  return {
    id: order.id, orderNo: order.orderNo, status: order.status, orderType: order.orderType, source: order.source || 'pos',
    acceptanceStatus: order.acceptanceStatus || '', rejectReason: order.rejectReason || '', pendingBatchNo: order.pendingBatchNo || 0,
    tableCode: order.tableCode || '', totalAmount: order.totalAmount, items: order.items.map((item) => ({ ...item })),
    payment: { status: 'unpaid', paidAmount: 0, refundedAmount: 0, payments: [] },
  }
}

/** 开发预览里的试算桩，只服务这页演示菜单，正式成交价仍由云端计算。 */
function quotePreview(input: { orderId?: string; orderType?: string; items: Array<{ skuId: string; quantity: number; modifiers?: Array<{ modifierId: string; quantity: number }>; combo?: Array<{ optionId: string; quantity: number }> }> }) {
  const products = previewMenu.categories.flatMap((category) => category.products)
  const lines = input.items.map((item) => {
    const product = products.find((entry) => entry.skus.some((sku) => sku.id === item.skuId))
    const sku = product?.skus.find((entry) => entry.id === item.skuId)
    const unit = sku?.finalPriceAmount ?? 0
    const modifierPerUnit = (item.modifiers ?? []).reduce((total, pick) => {
      const modifier = (product?.modifierGroups ?? []).flatMap((group) => group.modifiers ?? []).find((entry) => entry.id === pick.modifierId)
      return total + (modifier?.priceAmount ?? 0) * pick.quantity
    }, 0)
    const comboPerUnit = (item.combo ?? []).reduce((total, pick) => {
      const option = (product?.combo?.groups ?? []).flatMap((group) => group.options).find((entry) => entry.id === pick.optionId)
      return total + (option?.priceDeltaAmount ?? 0) * pick.quantity
    }, 0)
    return { skuId: item.skuId, productName: product?.name ?? '', skuName: sku?.name ?? '', quantity: item.quantity, unitPriceAmount: unit, modifierAmount: modifierPerUnit * item.quantity, comboDeltaAmount: comboPerUnit * item.quantity, totalAmount: (unit + modifierPerUnit + comboPerUnit) * item.quantity, selectionSummary: '' }
  })
  const added = lines.reduce((total, line) => total + line.totalAmount, 0)
  const existingOrder = input.orderId ? previewOrders.get(input.orderId) : undefined
  const existing = existingOrder?.items.reduce((sum, item) => sum + item.amount, 0) ?? 0
  const subtotal = existing + added
  const orderType = existingOrder?.orderType || input.orderType || ''
  const charges = previewCharges(subtotal, orderType)
  return { lines, subtotalAmount: subtotal, discountAmount: 0, ...charges }
}

/** 预览里按就餐方式套用与正式公式相同的服务费、打包费和抹零。金额单位为分。 */
function previewCharges(subtotal: number, orderType: string) {
  let serviceChargeAmount = 0
  let packagingFeeAmount = 0
  let roundingAmount = 0
  if (orderType === 'dine_in') {
    serviceChargeAmount = Math.floor(subtotal * 0.1)
    roundingAmount = -((subtotal + serviceChargeAmount) % 100)
  } else if (orderType === 'takeaway' || orderType === 'quick_sale') {
    packagingFeeAmount = 200
  }
  return { serviceChargeAmount, packagingFeeAmount, taxAmount: 0, roundingAmount, totalAmount: subtotal + serviceChargeAmount + packagingFeeAmount + roundingAmount }
}

type PreviewItem = { skuId: string; quantity: number; modifiers?: Array<{ modifierId: string; quantity: number }>; combo?: Array<{ optionId: string; quantity: number }> }
type PreviewHeld = { id: string; orderNo: string; orderType: string; diningSessionId?: string; tableId?: string; tableCode?: string; guestCount: number; itemCount: number; totalAmount: number; note: string; lines: Array<{ skuId: string; productName: string; skuName: string; quantity: number; totalAmount: number }> }
const heldTickets: PreviewHeld[] = []
const recalledTickets = new Map<string, PreviewHeld>()
let heldSerial = 1
let saleSerial = 1
let refundSerial = 1
type PreviewPayment = { id: string; orderId: string; amount: number }
type PreviewRefund = { id: string; orderId: string; paymentTransactionId: string; refundNo: string; requestedAmount: number; reason: string; status: 'pending' | 'approved' | 'rejected' | 'completed'; rejectionReason?: string }
const previewPayments: PreviewPayment[] = []
const previewRefunds: PreviewRefund[] = []

/** 记住预览里的一笔现金收款，供退款申请读取可退余额。 */
function rememberPreviewPayment(orderId: string, amount: number) {
  const existing = previewPayments.find((item) => item.orderId === orderId)
  if (existing) return existing.id
  const id = `pay-${orderId}`
  previewPayments.push({ id, orderId, amount })
  return id
}

/** 待审批、已批准和已完成占用可退余额，已拒绝不占用。 */
function reservedOf(paymentId: string) {
  return previewRefunds.filter((item) => item.paymentTransactionId === paymentId && item.status !== 'rejected').reduce((sum, item) => sum + item.requestedAmount, 0)
}

/** 在开发预览模式下安装楼面演示数据。 */
export function installFloorPreview() {
  const params = new URLSearchParams(location.search)
  const noShift = params.has('noShift')
  const refundRole = params.get('refundRole') || 'both'
  const refundApprovalRequired = !params.has('refundSkipApproval')
  const permissions = ['dining.read', 'dining.manage', 'dining.session.open', 'dining.session.close', 'order.read', 'order.create', 'order.modify', 'order.confirm', 'order.complete', 'order.cancel', 'order.return', 'payment.cash.create', 'shift.open', 'shift.read', 'catalog.read']
  if (refundRole !== 'approve') permissions.push('refund.cash.create')
  if (refundRole !== 'create') permissions.push('refund.approve')
  const app = {
    LoadLoginPreferences: () => ok({ remember: false, baseURL: '', username: '', password: '' }),
    GetSession: () => ok({ authenticated: true, kind: 'tenant', storeId: 'store-1', tenantId: 'tenant-1', user: { id: 'user-1', tenantId: 'tenant-1', username: 'cashier', displayName: '收银员' } }),
    GetMe: () => ok({ tenantId: 'tenant-1', userId: 'user-1', storeId: 'store-1', username: 'cashier', displayName: '收银员', dataScope: 'assigned_stores' }),
    ListStores: () => ok([{ storeId: 'store-1', code: 'S001', name: '示例门店' }]),
    GetPermissions: () => ok(permissions),
    GetMyMenus: () => ok([
      { id: 'pos', code: 'menu.pos', name: '收银台', route: 'pos', type: 'page', sortOrder: 0, visible: true },
      { id: 'tables', code: 'tables', name: '区域与桌台', route: 'tables', type: 'page', sortOrder: 1, visible: true },
    ]),
    SelectStore: () => ok({ authenticated: true, kind: 'tenant', storeId: 'store-1', tenantId: 'tenant-1', user: { id: 'user-1', tenantId: 'tenant-1', username: 'cashier', displayName: '收银员' } }),
    LoadCashierData: () => ok({
      me: { tenantId: 'tenant-1', userId: 'user-1', storeId: 'store-1', username: 'cashier', displayName: '收银员', dataScope: 'assigned_stores' },
      permissions,
      menu: { id: 'menu-1', storeId: 'store-1', version: 3, snapshotSha256: 'preview', publishedAt: openedAt, snapshot: previewMenu },
      cashDrawers: [{ id: 'd1', storeId: 'store-1', code: 'D01', name: '默认钱箱', deviceId: '', isDefault: true, status: 1 }],
      currentShift: noShift ? undefined : { id: 'shift-1', storeId: 'store-1', drawerId: 'd1', shiftNo: 'S001', status: 'open', openingFloatAmount: 0 },
    }),
    QuoteOrder: (input: { orderId?: string; orderType?: string; items: PreviewItem[] }) => ok(quotePreview(input)),
    OpenShift: () => ok({ id: 'shift-1', storeId: 'store-1', drawerId: 'd1', shiftNo: 'S001', status: 'open', openingFloatAmount: 0 }),
    ListDiningAreas: () => ok({ items: areas.map((area) => ({ ...area })) }),
    ListDiningTables: () => ok({ items: tables.map((table) => ({ ...table, openSession: table.openSession ? { ...table.openSession } : undefined })) }),
    OpenDiningSession: (tableID: string, input: { guestCount: number; serviceMode: 'dine_in' | 'takeaway'; note?: string }) => {
      const table = tables.find((item) => item.id === tableID)
      if (!table) return Promise.reject(new Error('未找到桌台'))
      table.occupied = true
      table.floorStatus = 'opened'
      table.openSession = { id: `s-${tableID}`, tableId: tableID, guestCount: input.guestCount, serviceMode: input.serviceMode, status: 'open', openedAt: new Date().toISOString(), note: input.note || '', cookingOrderCount: 0, readyOrderCount: 0, orderTotal: 0, paidAmount: 0, unpaidAmount: 0 }
      return ok(table.openSession)
    },
    OpenSessionOrdersWindow: () => ok(undefined),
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
    TransferDiningSession: (sessionID: string, targetTableID: string) => {
      const source = tables.find((item) => item.openSession?.id === sessionID)
      const target = tables.find((item) => item.id === targetTableID)
      if (!source?.openSession || !target) return Promise.reject(new Error('未找到桌台'))
      if (target.openSession) return Promise.reject(new Error('目标桌台已有进行中的会话，请改用并台'))
      const session = source.openSession
      session.tableId = targetTableID
      target.occupied = true
      target.floorStatus = source.floorStatus
      target.openSession = session
      source.occupied = false
      source.floorStatus = 'idle'
      source.openSession = undefined
      return ok(session)
    },
    MergeDiningSession: (sessionID: string, targetTableID: string) => {
      const source = tables.find((item) => item.openSession?.id === sessionID)
      const target = tables.find((item) => item.id === targetTableID)
      if (!source?.openSession || !target?.openSession) return Promise.reject(new Error('目标桌台尚未开台，请改用转台'))
      if (source.openSession.serviceMode !== target.openSession.serviceMode) return Promise.reject(new Error('堂食与外带不能并台'))
      target.openSession.guestCount += source.openSession.guestCount
      target.openSession.orderTotal += source.openSession.orderTotal
      target.openSession.paidAmount += source.openSession.paidAmount
      target.openSession.unpaidAmount += source.openSession.unpaidAmount
      target.openSession.cookingOrderCount += source.openSession.cookingOrderCount
      target.openSession.readyOrderCount += source.openSession.readyOrderCount
      target.floorStatus = target.openSession.unpaidAmount > 0 ? 'checkout' : 'dining'
      source.occupied = false
      source.floorStatus = 'idle'
      source.openSession = undefined
      return ok(target.openSession)
    },
    CreateDiningArea: (input: { code: string; name: string; sortOrder?: number }) => {
      const area: DiningAreaDTO = { id: `a-${input.code}`, code: input.code, name: input.name, sortOrder: input.sortOrder ?? areas.length + 1, status: 1 }
      areas.push(area)
      return ok(area)
    },
    UpdateDiningArea: (areaID: string, input: { code: string; name: string; sortOrder: number }) => {
      const area = areas.find((item) => item.id === areaID)
      if (!area) return Promise.reject(new Error('未找到就餐区域'))
      area.code = input.code
      area.name = input.name
      area.sortOrder = input.sortOrder
      return ok({ ...area })
    },
    ReorderDiningAreas: (input: { areaIds: string[] }) => {
      input.areaIds.forEach((id, index) => {
        const area = areas.find((item) => item.id === id)
        if (area) area.sortOrder = index + 1
      })
      return ok({ items: [...areas].sort((left, right) => left.sortOrder - right.sortOrder) })
    },
    SetDiningAreaStatus: (areaID: string, status: number) => {
      const area = areas.find((item) => item.id === areaID)
      if (!area) return Promise.reject(new Error('未找到就餐区域'))
      if (status === 2 && tables.some((table) => table.areaId === areaID && table.occupied)) return Promise.reject(new Error('区域内仍有已开台桌台，不能停用'))
      area.status = status
      tables.filter((table) => table.areaId === areaID && table.status === 1).forEach((table) => {
        table.floorStatus = status === 1 ? (table.occupied ? 'opened' : 'idle') : 'disabled'
      })
      return ok({ ...area })
    },
    CreateDiningTable: (input: { areaId: string; code: string; name: string; capacity: number; sortOrder?: number }) => {
      const table: DiningTableDTO = { id: `t-${input.code}`, areaId: input.areaId, code: input.code, name: input.name, capacity: input.capacity, sortOrder: input.sortOrder ?? 9, status: 1, qrStatus: 1, qrScanCount: 0, occupied: false, floorStatus: 'idle' }
      tables.push(table)
      return ok(table)
    },
    UpdateDiningTable: (tableID: string, input: { areaId: string; code: string; name: string; capacity: number; sortOrder: number }) => {
      const table = tables.find((item) => item.id === tableID)
      if (!table) return Promise.reject(new Error('未找到餐桌'))
      table.areaId = input.areaId
      table.code = input.code
      table.name = input.name
      table.capacity = input.capacity
      table.sortOrder = input.sortOrder
      return ok({ ...table, openSession: table.openSession ? { ...table.openSession } : undefined })
    },
    SetDiningTableStatus: (tableID: string, status: number) => {
      const table = tables.find((item) => item.id === tableID)
      if (!table) return Promise.reject(new Error('未找到餐桌'))
      if (status === 2 && table.occupied) return Promise.reject(new Error('桌台仍在开台，不能停用'))
      const area = areas.find((item) => item.id === table.areaId)
      if (status === 1 && area && area.status !== 1) return Promise.reject(new Error('所属区域已停用，不能启用桌台'))
      table.status = status
      table.floorStatus = status === 1 ? (table.occupied ? table.floorStatus : 'idle') : 'disabled'
      return ok({ ...table, openSession: table.openSession ? { ...table.openSession } : undefined })
    },
    ListOrders: (input: { source?: string; acceptance?: string; sessionId?: string; page?: number; pageSize?: number }) => {
      const items = [...previewOrders.values(), ...scanOrders].filter((order) => {
        if (input.source && order.source !== input.source) return false
        if (input.acceptance && order.acceptanceStatus !== input.acceptance) return false
        if (input.sessionId === 's5') return order.source === 'qr_order'
        if (input.sessionId === 's2') return order.id === 'o2'
        return true
      }).map((order) => ({
        id: order.id, orderNo: order.orderNo, orderType: order.orderType, source: order.source || 'pos', status: order.status,
        acceptanceStatus: order.acceptanceStatus || '', pendingBatchNo: order.pendingBatchNo || 0, held: false, paymentStatus: 'unpaid',
        tableCode: order.tableCode || '', guestCount: 2, totalAmount: order.totalAmount, paidAmount: 0, refundedAmount: 0, createdAt: openedAt,
      }))
      return ok({ items, page: input.page || 1, pageSize: input.pageSize || 20, total: items.length })
    },
    DecideOrderAcceptance: (orderID: string, decision: string, reason: string) => {
      const order = scanOrders.find((item) => item.id === orderID) || previewOrders.get(orderID)
      if (!order || order.acceptanceStatus !== 'pending') return Promise.reject(new Error('订单不在待接单状态'))
      if (decision === 'reject' && !reason.trim()) return Promise.reject(new Error('请填写拒单原因'))
      if (decision !== 'accept' && decision !== 'reject') return Promise.reject(new Error('接单决定无效'))
      if (decision === 'accept') {
        order.acceptanceStatus = 'accepted'
        order.pendingBatchNo = order.pendingBatchNo || 1
      } else {
        order.acceptanceStatus = 'rejected'
        order.rejectReason = reason.trim()
        order.status = 'canceled'
      }
      const table = tables.find((item) => item.id === 't5')
      const pending = scanOrders.some((item) => item.acceptanceStatus === 'pending')
      const active = scanOrders.some((item) => item.status !== 'canceled' && item.status !== 'completed')
      if (table) {
        table.floorStatus = pending ? 'pending_accept' : active ? 'dining' : 'opened'
        if (table.openSession) {
          table.openSession.pendingAcceptCount = pending ? 1 : 0
          table.openSession.cookingOrderCount = active ? 1 : 0
        }
      }
      return ok({ orderId: order.id, acceptanceStatus: order.acceptanceStatus, status: order.status, rejectReason: order.rejectReason || '', idempotent: false })
    },
    GetOrder: (orderID: string) => {
      const scan = scanOrders.find((item) => item.id === orderID)
      if (scan) return ok(previewDetail(scan))
      const existing = previewOrders.get(orderID)
      if (existing) return ok(previewDetail(existing))
      const held = heldTickets.find((ticket) => ticket.id === orderID)
      if (held) return ok({ id: held.id, orderNo: held.orderNo, status: 'draft', totalAmount: held.totalAmount, items: held.lines.map((line, index) => ({ id: `${held.id}-${index}`, productName: line.productName, skuName: line.skuName, quantity: line.quantity, amount: line.totalAmount, note: '' })) })
      return Promise.reject(new Error('未找到订单'))
    },
    AddOrderItems: (input: { orderId: string; items: PreviewItem[] }) => {
      const order = previewOrders.get(input.orderId)
      if (!order) return Promise.reject(new Error('未找到订单'))
      if (order.status !== 'draft' && order.status !== 'confirmed') return Promise.reject(new Error('订单当前不允许加菜'))
      const quoted = quotePreview({ orderId: input.orderId, items: input.items })
      quoted.lines.forEach((line, index) => {
        order.items.push({ id: `${order.id}-add-${order.items.length + index}`, productName: line.productName, skuName: line.skuName, quantity: line.quantity, amount: line.totalAmount, note: '' })
      })
      order.totalAmount = quoted.totalAmount
      return ok(previewDetail(order))
    },
    ReturnOrderItem: (input: { orderId: string; itemId: string; quantity: number; reason: string }) => {
      const order = previewOrders.get(input.orderId)
      if (!order) return Promise.reject(new Error('未找到订单'))
      if (!['confirmed', 'preparing', 'ready'].includes(order.status)) return Promise.reject(new Error('订单当前不允许退菜'))
      if (!input.reason.trim()) return Promise.reject(new Error('请填写退菜原因'))
      const item = order.items.find((line) => line.id === input.itemId)
      if (!item || input.quantity < 1 || input.quantity > item.quantity) return Promise.reject(new Error('退菜数量超过已点数量'))
      const unit = Math.floor(item.amount / item.quantity)
      item.quantity -= input.quantity
      item.amount -= unit * input.quantity
      if (item.quantity <= 0) order.items = order.items.filter((line) => line.id !== item.id)
      order.totalAmount = previewCharges(order.items.reduce((sum, line) => sum + line.amount, 0), order.orderType).totalAmount
      return ok(previewDetail(order))
    },
    TransitionOrder: (orderID: string, status: string) => {
      const order = previewOrders.get(orderID) || scanOrders.find((item) => item.id === orderID)
      if (!order) return Promise.reject(new Error('未找到订单'))
      const allowed: Record<string, string[]> = { draft: ['confirmed', 'canceled'], confirmed: ['preparing', 'canceled'], preparing: ['ready'], ready: ['completed'] }
      if (!allowed[order.status]?.includes(status)) return Promise.reject(new Error('订单状态流转无效'))
      if (order.acceptanceStatus === 'pending' && ['preparing', 'ready', 'completed'].includes(status)) return Promise.reject(new Error('扫码订单需先接单'))
      order.status = status
      const table = tables.find((item) => item.openSession?.activeOrderId === order.id || (order.status !== 'canceled' && order.status !== 'completed' && item.openSession && !item.openSession.activeOrderId && order.id.startsWith('order-')))
      if (table?.openSession && ['confirmed', 'preparing', 'ready'].includes(status)) {
        table.openSession.activeOrderId = order.id
        table.openSession.activeOrderTotal = order.totalAmount
        table.openSession.activeOrderStatus = status
        table.floorStatus = 'dining'
      }
      if (table?.openSession && (status === 'completed' || status === 'canceled') && table.openSession.activeOrderId === order.id) {
        table.openSession.activeOrderId = undefined
        table.openSession.activeOrderTotal = 0
        table.openSession.cookingOrderCount = 0
        table.openSession.readyOrderCount = 0
        table.floorStatus = 'opened'
      }
      return ok(previewDetail(order))
    },
    ListHeldOrders: () => ok({ items: heldTickets.map((ticket) => ({ ...ticket })) }),
    HoldTicket: (input: { orderType: string; sessionId?: string; items: PreviewItem[]; guestCount: number; note?: string }) => {
      if (input.orderType === 'dine_in' && !input.sessionId) return Promise.reject(new Error('堂食必须绑定已开台桌台'))
      if (input.orderType === 'quick_sale' && input.sessionId) return Promise.reject(new Error('快速收银不能绑定桌台'))
      const quoted = quotePreview({ orderType: input.orderType, items: input.items })
      const table = input.sessionId ? tables.find((item) => item.openSession?.id === input.sessionId) : undefined
      const ticket: PreviewHeld = {
        id: `held-${heldSerial}`,
        orderNo: `H-${heldSerial}`,
        orderType: input.orderType,
        diningSessionId: input.sessionId,
        tableId: table?.id,
        tableCode: table?.code,
        guestCount: input.guestCount || 1,
        itemCount: quoted.lines.length,
        totalAmount: quoted.totalAmount,
        note: input.note || '',
        lines: quoted.lines,
      }
      heldSerial += 1
      heldTickets.push(ticket)
      return ok(ticket)
    },
    RecallTicket: (orderID: string) => {
      const index = heldTickets.findIndex((ticket) => ticket.id === orderID)
      if (index < 0) return Promise.reject(new Error('未找到挂单'))
      const [ticket] = heldTickets.splice(index, 1)
      recalledTickets.set(ticket.id, ticket)
      const order: PreviewOrder = {
        id: ticket.id,
        orderNo: ticket.orderNo,
        status: 'draft',
        orderType: ticket.orderType,
        totalAmount: ticket.totalAmount,
        items: ticket.lines.map((line, lineIndex) => ({ id: `${ticket.id}-${lineIndex}`, productName: line.productName, skuName: line.skuName, quantity: line.quantity, amount: line.totalAmount, note: '' })),
      }
      previewOrders.set(order.id, order)
      return ok(previewDetail(order))
    },
    SetOrderHeld: (orderID: string, held: boolean) => {
      if (held) {
        const ticket = recalledTickets.get(orderID)
        if (ticket && !heldTickets.some((item) => item.id === orderID)) heldTickets.push(ticket)
        recalledTickets.delete(orderID)
      }
      return ok({ orderId: orderID, held })
    },
    PayRecalledOrder: (input: { orderId: string; shiftId: string; receivedAmount: number }) => {
      if (!input.shiftId) return Promise.reject(new Error('请先开班'))
      const ticket = recalledTickets.get(input.orderId)
      const order = previewOrders.get(input.orderId)
      const total = order?.totalAmount ?? ticket?.totalAmount ?? input.receivedAmount
      if (input.receivedAmount < total) return Promise.reject(new Error('实收金额不能少于成交价'))
      recalledTickets.delete(input.orderId)
      const paymentId = rememberPreviewPayment(input.orderId, total)
      return ok({ order: { id: input.orderId, totalAmount: total, status: 'confirmed' }, payment: { id: paymentId, orderId: input.orderId, amount: total, receivedAmount: input.receivedAmount, changeAmount: input.receivedAmount - total, status: 'succeeded' } })
    },
    CreateQuickOrder: (input: { amount: number; note: string }) => {
      const orderId = `quick-${saleSerial++}`
      previewOrders.set(orderId, { id: orderId, orderNo: `O-${orderId}`, status: 'confirmed', orderType: 'quick_sale', totalAmount: input.amount, items: [] })
      return ok({ id: orderId, orderNo: `O-${orderId}`, status: 'confirmed', totalAmount: input.amount, createdAt: new Date().toISOString(), idempotent: false })
    },
    CreateWechatMicropayPayment: (orderID: string, authCode: string, amount = 0) => {
      if (!authCode || authCode.length < 10) return Promise.reject(new Error('付款码格式不正确'))
      const order = previewOrders.get(orderID)
      const charge = amount > 0 ? amount : (order?.totalAmount ?? 0)
      rememberPreviewPayment(orderID, charge)
      return ok({ paymentIntentId: `intent-${orderID}`, paymentAttemptId: `attempt-${orderID}`, outTradeNo: `NP${orderID}`, amount: charge, status: 'succeeded', failureReason: '' })
    },
    IsOnline: () => Promise.resolve(true),
    HasUnconfirmedPending: () => Promise.resolve(false),
    ListAuditEvents: () => Promise.resolve({ items: [], page: 1, pageSize: 20, total: 0 }),
    GetAppVersion: () => Promise.resolve('0.1.0'),
    CheckForUpdate: () => Promise.resolve({ currentVersion: '0.1.0', latestVersion: '', hasUpdate: false, downloadUrl: '', releaseNotes: '', serverVersion: 'dev' }),
    DownloadUpdate: () => Promise.resolve(''),
    ListAppReleases: () => Promise.resolve([]),
    UploadDesktopRelease: () => Promise.resolve({ id: '', version: '', objectName: '', downloadUrl: '', fileName: '', fileSize: 0, releaseNotes: '', createdBy: '', createdAt: '' }),
    CreateCashPayment: (input: { orderId: string; shiftId: string; amount: number; receivedAmount: number }) => {
      const paymentId = rememberPreviewPayment(input.orderId, input.amount)
      return ok({ payment: { id: paymentId, orderId: input.orderId, amount: input.amount, receivedAmount: input.receivedAmount, changeAmount: input.receivedAmount - input.amount, status: 'succeeded' }, idempotent: false })
    },
    QueryWechatMicropayPayment: (orderID: string) => ok({ paymentIntentId: `intent-${orderID}`, paymentAttemptId: `attempt-${orderID}`, outTradeNo: `NP${orderID}`, amount: previewOrders.get(orderID)?.totalAmount ?? 0, status: 'succeeded', failureReason: '' }),
    CheckoutQuickSale: (input: { orderType?: string; items: PreviewItem[]; shiftId: string; receivedAmount: number }) => {
      if (input.orderType === 'dine_in') return Promise.reject(new Error('堂食必须绑定已开台桌台'))
      if (!input.shiftId) return Promise.reject(new Error('请先开班'))
      const quoted = quotePreview({ orderType: input.orderType || 'quick_sale', items: input.items })
      if (input.receivedAmount < quoted.totalAmount) return Promise.reject(new Error('实收金额不能少于成交价'))
      const orderId = `quick-${saleSerial++}`
      const paymentId = rememberPreviewPayment(orderId, quoted.totalAmount)
      return ok({ order: { id: orderId, totalAmount: quoted.totalAmount, status: 'confirmed' }, payment: { id: paymentId, orderId, amount: quoted.totalAmount, receivedAmount: input.receivedAmount, changeAmount: input.receivedAmount - quoted.totalAmount, status: 'succeeded' } })
    },
    SubmitTableOrder: (input: { pay: boolean; sessionId: string; orderType?: string; items: PreviewItem[]; receivedAmount: number; activeOrderId?: string; activeOrderTotal: number; expectedAmount: number; shiftId?: string }) => {
      if (input.pay && !input.shiftId) return Promise.reject(new Error('请先开班'))
      const table = tables.find((item) => item.openSession?.id === input.sessionId)
      const recalled = input.activeOrderId ? recalledTickets.get(input.activeOrderId) : undefined
      const existing = input.activeOrderId ? previewOrders.get(input.activeOrderId) : undefined
      const quoted = input.items.length ? quotePreview({ orderId: input.activeOrderId, orderType: input.orderType, items: input.items }) : undefined
      const total = quoted?.totalAmount ?? existing?.totalAmount ?? recalled?.totalAmount ?? 0
      if (input.pay && input.receivedAmount < total) return Promise.reject(new Error('实收金额不能少于成交价'))
      const orderId = input.activeOrderId || `order-${heldSerial}`
      heldSerial += input.activeOrderId ? 0 : 1
      const order = existing ?? {
        id: orderId,
        orderNo: `A-${orderId}`,
        status: 'draft',
        orderType: input.orderType || 'dine_in',
        totalAmount: total,
        items: (quoted?.lines ?? []).map((line, index) => ({ id: `${orderId}-${index}`, productName: line.productName, skuName: line.skuName, quantity: line.quantity, amount: line.totalAmount, note: '' })),
      }
      if (existing && quoted) {
        quoted.lines.forEach((line, index) => {
          order.items.push({ id: `${order.id}-add-${order.items.length + index}`, productName: line.productName, skuName: line.skuName, quantity: line.quantity, amount: line.totalAmount, note: '' })
        })
      }
      order.totalAmount = quoted?.totalAmount ?? order.totalAmount ?? total
      order.status = input.pay ? 'completed' : 'confirmed'
      previewOrders.set(order.id, order)
      if (recalled && input.pay && input.activeOrderId) recalledTickets.delete(input.activeOrderId)
      if (table?.openSession) {
        if (input.pay) {
          table.openSession.cookingOrderCount = 0
          table.openSession.readyOrderCount = 0
          table.openSession.activeOrderId = undefined
          table.openSession.activeOrderTotal = 0
          table.floorStatus = 'opened'
        } else {
          table.openSession.cookingOrderCount = 1
          table.openSession.activeOrderId = order.id
          table.openSession.activeOrderTotal = order.totalAmount
          table.openSession.activeOrderStatus = order.status
          table.floorStatus = 'dining'
        }
      }
      const paymentId = input.pay ? rememberPreviewPayment(order.id, order.totalAmount) : ''
      return ok({ order: { id: order.id, totalAmount: order.totalAmount, status: order.status }, payment: input.pay ? { id: paymentId, orderId: order.id, amount: order.totalAmount, receivedAmount: input.receivedAmount, changeAmount: input.receivedAmount - order.totalAmount, status: 'succeeded' } : { id: '', orderId: '', amount: 0, receivedAmount: 0, changeAmount: 0, status: '' } })
    },
    GetOrderCashRefund: (orderID: string) => {
      const payments = previewPayments.filter((item) => item.orderId === orderID).map((payment) => {
        const reservedAmount = reservedOf(payment.id)
        return { paymentTransactionId: payment.id, amount: payment.amount, reservedAmount, refundableAmount: Math.max(0, payment.amount - reservedAmount), refunds: previewRefunds.filter((item) => item.paymentTransactionId === payment.id) }
      })
      if (!payments.length && !previewOrders.has(orderID) && !orderID.startsWith('quick-')) return Promise.reject(new Error('未找到订单'))
      return ok({ orderId: orderID, orderNo: orderID, status: 'completed', refundApprovalRequired, payments })
    },
    ListCashRefunds: (input: { status?: string }) => {
      const items = previewRefunds.filter((item) => input.status ? item.status === input.status : item.status === 'pending' || item.status === 'approved')
      return ok({ items, page: 1, pageSize: 50, total: items.length })
    },
    RequestCashRefund: (input: { orderId: string; paymentTransactionId: string; amount: number; reason: string }) => {
      const payment = previewPayments.find((item) => item.id === input.paymentTransactionId && item.orderId === input.orderId)
      if (!payment) return Promise.reject(new Error('未找到支付交易'))
      if (!input.reason.trim() || input.amount < 1) return Promise.reject(new Error('现金退款请求无效'))
      const refundable = payment.amount - reservedOf(payment.id)
      if (input.amount > refundable) return Promise.reject(new Error('现金退款金额超过可退支付金额'))
      const refund: PreviewRefund = { id: `refund-${refundSerial++}`, orderId: input.orderId, paymentTransactionId: payment.id, refundNo: `R-${refundSerial}`, requestedAmount: input.amount, reason: input.reason.trim(), status: refundApprovalRequired ? 'pending' : 'approved' }
      previewRefunds.push(refund)
      return ok({ refund, idempotent: false })
    },
    DecideCashRefund: (input: { refundId: string; approve: boolean; rejectionReason?: string }) => {
      const refund = previewRefunds.find((item) => item.id === input.refundId)
      if (!refund || refund.status !== 'pending') return Promise.reject(new Error('退款不处于待审批状态'))
      if (!input.approve && !input.rejectionReason?.trim()) return Promise.reject(new Error('现金退款审批请求无效'))
      refund.status = input.approve ? 'approved' : 'rejected'
      refund.rejectionReason = input.approve ? '' : input.rejectionReason?.trim()
      return ok({ refund, idempotent: false })
    },
    CompleteCashRefund: (input: { refundId: string; shiftId: string }) => {
      if (!input.shiftId) return Promise.reject(new Error('请先开班'))
      const refund = previewRefunds.find((item) => item.id === input.refundId)
      if (!refund || refund.status !== 'approved') return Promise.reject(new Error('退款未获批准'))
      refund.status = 'completed'
      return ok({ refund, transaction: { id: `rt-${refund.id}`, shiftId: input.shiftId, amount: refund.requestedAmount, status: 'succeeded' }, idempotent: false })
    },
    ClearSession: () => ok(undefined),
    Logout: () => ok(undefined),
    Configure: () => ok(undefined),
  }
  ;(globalThis as { __novaPreview?: typeof app }).__novaPreview = app
}
