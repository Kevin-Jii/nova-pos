import type { StatusTone } from './orderHistory'

/**
 * 楼面桌台状态的单表驱动映射：同一状态的标签、色调、图标块、统计圆点与卡片
 * 边框全部维护在这一张表里，页面只查表不各写一份平行映射。
 */
export interface FloorStatusMeta {
  label: string
  tone: StatusTone
  iconClass: string
  dotClass: string
  cardClass: string
}

const defaultCardClass = 'cursor-pointer border-border hover:border-primary/60'

export const floorStatusMeta: Record<string, FloorStatusMeta> = {
  idle: { label: '空闲', tone: 'success', iconClass: 'bg-success-subtle text-success', dotClass: 'bg-success', cardClass: defaultCardClass },
  opened: { label: '已开台', tone: 'info', iconClass: 'bg-primary-subtle text-primary', dotClass: 'bg-primary', cardClass: 'cursor-pointer border-primary/40 hover:border-primary' },
  pending_accept: { label: '待接单', tone: 'warning', iconClass: 'bg-warning-subtle text-warning', dotClass: 'bg-warning', cardClass: 'cursor-pointer border-warning/40 hover:border-warning' },
  dining: { label: '用餐中', tone: 'warning', iconClass: 'bg-warning-subtle text-warning', dotClass: 'bg-warning', cardClass: 'cursor-pointer border-warning/40 hover:border-warning' },
  checkout: { label: '待结账', tone: 'danger', iconClass: 'bg-danger-subtle text-danger', dotClass: 'bg-danger', cardClass: 'cursor-pointer border-danger/40 hover:border-danger' },
  paid: { label: '已结账', tone: 'success', iconClass: 'bg-success-subtle text-success', dotClass: 'bg-success', cardClass: 'cursor-pointer border-success/40 hover:border-success' },
  disabled: { label: '已停用', tone: 'neutral', iconClass: 'bg-surface-secondary text-fg-muted', dotClass: 'bg-fg-placeholder', cardClass: 'cursor-not-allowed border-border opacity-50' },
}

/** 查桌台状态的展示元数据；未知状态回退为中性样式、标签用状态原文。 */
export function floorStatusOf(status: string): FloorStatusMeta {
  const meta = floorStatusMeta[status]
  if (meta) return meta
  return { label: status, tone: 'neutral', iconClass: 'bg-surface-secondary text-fg-muted', dotClass: 'bg-fg-placeholder', cardClass: defaultCardClass }
}
