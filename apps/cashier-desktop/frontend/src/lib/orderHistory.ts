/** 与云端门店默认时区一致。收银员读不到门店设置时用它计算营业日。 */
export const DEFAULT_STORE_TIMEZONE = 'Asia/Shanghai'

/** 与云端门店默认营业日切换时间一致。切换点本身属于新的一天。 */
export const DEFAULT_BUSINESS_DAY_CUTOFF = '04:00:00'

export interface StoreCalendar {
  timezone?: string
  cutoff?: string
}

export type OrderHistoryPreset = 'today' | 'week' | 'custom'

export interface OrderHistoryRangeInput {
  preset: OrderHistoryPreset
  from?: string
  to?: string
  now?: Date
  calendar?: StoreCalendar
}

export interface OrderHistoryRange {
  businessDay?: string
  createdFrom?: string
  createdTo?: string
  label: string
  /** 自定义日期还没选全，此时不应发请求。 */
  pending?: boolean
  error?: string
}

interface Clock {
  hour: number
  minute: number
  second: number
}

interface CalendarDate {
  year: number
  month: number
  day: number
}

interface ResolvedCalendar {
  timezone: string
  cutoff: Clock
}

const statusLabels: Record<string, string> = {
  draft: '草稿',
  confirmed: '已确认',
  preparing: '制作中',
  ready: '已出餐',
  completed: '已完成',
  canceled: '已取消',
}

const sourceLabels: Record<string, string> = {
  pos: '收银',
  waiter: '服务员',
  qr_order: '扫码点餐',
  delivery: '外卖',
  open_api: '开放接口',
}

const paymentLabels: Record<string, string> = {
  unpaid: '未支付',
  partial: '部分支付',
  paid: '已付清',
  refunded: '已退款',
}

const refundLabels: Record<string, string> = {
  pending: '待审批',
  approved: '已批准',
  rejected: '已拒绝',
  completed: '已完成',
}

const eventLabels: Record<string, string> = {
  'order.created': '创建订单',
  'order.items_added': '加菜',
  'order.item_returned': '退菜',
  'order.status_changed': '状态变更',
  'order.held': '挂单',
  'order.resumed': '取回挂单',
  'order.accepted': '接单',
  'order.rejected': '拒单',
}

const typeLabels: Record<string, string> = {
  dine_in: '堂食',
  takeaway: '外带',
  quick_sale: '快速收银',
}

export type StatusTone = 'success' | 'warning' | 'danger' | 'info' | 'neutral'

/** 返回订单状态的中文标签。收银台出餐仍显示已出餐。 */
export function orderStatusLabel(status: string): string {
  return statusLabels[status] || '未知状态'
}

/** 返回扫码订单的接单进度。待接单优先于履约状态；已上菜只用于扫码来源。 */
export function scanProgressLabel(status: string, acceptance?: string, source?: string): string {
  if (acceptance === 'rejected' || (status === 'canceled' && acceptance === 'rejected')) return '已拒单'
  if (acceptance === 'pending') return '等待接单'
  if (source === 'qr_order' && status === 'ready') return '已上菜'
  if (status === 'preparing') return '制作中'
  if ((source === 'qr_order' || acceptance === 'accepted') && (status === 'confirmed' || status === 'draft') && acceptance === 'accepted') return '已接单'
  return ''
}

const acceptanceLabels: Record<string, string> = {
  pending: '等待接单',
  accepted: '已接单',
  rejected: '已拒单',
}

/** 返回接单状态的中文标签。none 或空表示这张订单不走接单。 */
export function orderAcceptanceLabel(status?: string): string {
  return status ? acceptanceLabels[status] || '' : ''
}

/** 返回订单状态标签的颜色。 */
export function orderStatusTone(status: string): StatusTone {
  switch (status) {
    case 'completed': return 'success'
    case 'preparing': return 'warning'
    case 'canceled': return 'danger'
    case 'confirmed':
    case 'ready': return 'info'
    default: return 'neutral'
  }
}

/** 返回订单来源的中文标签。 */
export function orderSourceLabel(source: string): string {
  return sourceLabels[source] || '未知来源'
}

/** 返回支付状态的中文标签。 */
export function paymentStatusLabel(status: string): string {
  return paymentLabels[status] || '未知支付'
}

/** 返回支付状态标签的颜色。 */
export function paymentStatusTone(status: string): StatusTone {
  switch (status) {
    case 'paid': return 'success'
    case 'partial': return 'warning'
    case 'refunded': return 'danger'
    case 'unpaid': return 'neutral'
    default: return 'neutral'
  }
}

/** 返回退款状态的中文标签。 */
export function refundStatusLabel(status: string): string {
  return refundLabels[status] || '未知退款'
}

/** 返回退款状态标签的颜色。 */
export function refundStatusTone(status: string): StatusTone {
  switch (status) {
    case 'completed': return 'success'
    case 'approved': return 'info'
    case 'pending': return 'warning'
    case 'rejected': return 'danger'
    default: return 'neutral'
  }
}

/** 返回列表退款进度派生状态（后端按退款单与微信渠道状态汇总）的中文标签。 */
export function orderRefundStatusLabel(status: string): string {
  switch (status) {
    case 'pending': return '退款待处理'
    case 'processing': return '退款处理中'
    case 'abnormal': return '退款异常'
    case 'failed': return '退款未到账'
    case 'completed': return '已退款'
    default: return ''
  }
}

/** 返回列表退款进度派生状态的标签颜色。 */
export function orderRefundStatusTone(status: string): StatusTone {
  switch (status) {
    case 'abnormal':
    case 'failed': return 'danger'
    case 'processing': return 'info'
    case 'pending': return 'warning'
    case 'completed': return 'success'
    default: return 'neutral'
  }
}

/** 返回微信退款渠道状态的中文标签（逐笔退款展示用）。 */
export function refundChannelLabel(status: string): string {
  switch (status) {
    case 'processing': return '微信处理中'
    case 'success': return '微信已到账'
    case 'abnormal': return '微信退款异常'
    case 'closed': return '微信退款未成功'
    default: return ''
  }
}

/** 返回微信退款渠道状态的标签颜色。 */
export function refundChannelTone(status: string): StatusTone {
  switch (status) {
    case 'success': return 'success'
    case 'processing': return 'info'
    case 'abnormal':
    case 'closed': return 'danger'
    default: return 'neutral'
  }
}

/** 返回订单事件的中文标签。 */
export function orderEventLabel(eventType: string): string {
  return eventLabels[eventType] || '其他事件'
}

/** 返回就餐方式的中文标签。 */
export function orderTypeLabel(orderType: string): string {
  return typeLabels[orderType] || ''
}

/** 返回支付渠道的中文标签。 */
export function paymentChannelLabel(channel: string): string {
  if (channel === 'cash') return '现金'
  if (channel === 'wechat_jsapi' || channel === 'wechat_micropay') return '微信支付'
  return channel ? '其他渠道' : '—'
}

/** 按门店时区和营业日切换时间，生成今日、本周或自定义日期的列表筛选。 */
export function buildOrderHistoryRange(input: OrderHistoryRangeInput): OrderHistoryRange {
  const calendar = resolveCalendar(input.calendar)
  const now = input.now && !Number.isNaN(input.now.getTime()) ? input.now : new Date()
  if (input.preset === 'today') {
    const day = businessDayOf(now, calendar)
    return { businessDay: day, label: `营业日 ${day}` }
  }
  if (input.preset === 'week') {
    const day = businessDayOf(now, calendar)
    const { start, end } = weekOf(day)
    return spanRange(start, end, calendar)
  }
  const from = (input.from || '').trim()
  const to = (input.to || '').trim()
  if (!from || !to) return { label: '请选择开始和结束日期', pending: true }
  if (!isDate(from) || !isDate(to)) return { label: '日期无效', error: '日期无效' }
  if (from > to) return { label: '开始日期不能晚于结束日期', error: '开始日期不能晚于结束日期' }
  if (from === to) return { businessDay: from, label: `营业日 ${from}` }
  return spanRange(parseDate(from), parseDate(to), calendar)
}

/** 把某个时刻归到营业日。切换点之前属于前一天。 */
function businessDayOf(now: Date, calendar: ResolvedCalendar): string {
  const wall = wallClock(now, calendar.timezone)
  const shifted = new Date(Date.UTC(wall.year, wall.month - 1, wall.day, wall.hour, wall.minute, wall.second) - clockMillis(calendar.cutoff))
  return formatDate({ year: shifted.getUTCFullYear(), month: shifted.getUTCMonth() + 1, day: shifted.getUTCDate() })
}

function spanRange(startDay: CalendarDate, endDay: CalendarDate, calendar: ResolvedCalendar): OrderHistoryRange {
  const start = businessInstant(startDay, calendar)
  const end = businessInstant(addDays(endDay, 1), calendar)
  const createdTo = new Date(end.getTime() - 1)
  return {
    createdFrom: start.toISOString(),
    createdTo: createdTo.toISOString(),
    label: `营业日 ${formatDate(startDay)} 至 ${formatDate(endDay)}`,
  }
}

function weekOf(day: string): { start: CalendarDate, end: CalendarDate } {
  const current = parseDate(day)
  const monday = addDays(current, -weekdayMonday(current))
  return { start: monday, end: addDays(monday, 6) }
}

function businessInstant(day: CalendarDate, calendar: ResolvedCalendar): Date {
  return zonedTimeToUtc(day, calendar.cutoff, calendar.timezone)
}

function resolveCalendar(input?: StoreCalendar): ResolvedCalendar {
  const timezone = input?.timezone?.trim() || DEFAULT_STORE_TIMEZONE
  const cutoff = parseCutoff(input?.cutoff) || parseCutoff(DEFAULT_BUSINESS_DAY_CUTOFF)!
  if (!timezoneSupported(timezone)) {
    return { timezone: DEFAULT_STORE_TIMEZONE, cutoff: parseCutoff(DEFAULT_BUSINESS_DAY_CUTOFF)! }
  }
  return { timezone, cutoff }
}

function timezoneSupported(timeZone: string): boolean {
  try {
    new Intl.DateTimeFormat('en-US', { timeZone }).format(0)
    return true
  } catch {
    return false
  }
}

function parseCutoff(value?: string): Clock | null {
  const match = (value || '').trim().match(/^(\d{1,2}):(\d{2})(?::(\d{2}))?$/)
  if (!match) return null
  const hour = Number(match[1])
  const minute = Number(match[2])
  const second = Number(match[3] || 0)
  if (hour > 23 || minute > 59 || second > 59) return null
  return { hour, minute, second }
}

function clockMillis(clock: Clock): number {
  return ((clock.hour * 60 + clock.minute) * 60 + clock.second) * 1000
}

function wallClock(date: Date, timeZone: string): CalendarDate & Clock {
  const parts = new Intl.DateTimeFormat('en-US', {
    timeZone,
    hourCycle: 'h23',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  }).formatToParts(date)
  const bag: Record<string, string> = {}
  for (const part of parts) bag[part.type] = part.value
  let hour = Number(bag.hour)
  let day = { year: Number(bag.year), month: Number(bag.month), day: Number(bag.day) }
  if (hour === 24) {
    hour = 0
    day = addDays(day, 1)
  }
  return { ...day, hour, minute: Number(bag.minute), second: Number(bag.second) }
}

function zonedTimeToUtc(day: CalendarDate, clock: Clock, timeZone: string): Date {
  const desired = Date.UTC(day.year, day.month - 1, day.day, clock.hour, clock.minute, clock.second)
  let utc = desired
  for (let attempt = 0; attempt < 3; attempt += 1) {
    const shown = wallClock(new Date(utc), timeZone)
    const shownUtc = Date.UTC(shown.year, shown.month - 1, shown.day, shown.hour, shown.minute, shown.second)
    utc = desired - (shownUtc - utc)
  }
  return new Date(utc)
}

function isDate(value: string): boolean {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return false
  const date = parseDate(value)
  return formatDate(date) === value
}

function parseDate(value: string): CalendarDate {
  const [year, month, day] = value.split('-').map(Number)
  return { year, month, day }
}

function formatDate(date: CalendarDate): string {
  return `${String(date.year).padStart(4, '0')}-${String(date.month).padStart(2, '0')}-${String(date.day).padStart(2, '0')}`
}

function addDays(date: CalendarDate, days: number): CalendarDate {
  const next = new Date(Date.UTC(date.year, date.month - 1, date.day + days))
  return { year: next.getUTCFullYear(), month: next.getUTCMonth() + 1, day: next.getUTCDate() }
}

function weekdayMonday(date: CalendarDate): number {
  const day = new Date(Date.UTC(date.year, date.month - 1, date.day)).getUTCDay()
  return (day + 6) % 7
}
