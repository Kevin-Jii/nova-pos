/**
 * 时间展示格式化（全前端唯一实现，页面不要再各写一份）：
 * 后端时间字符串统一在这里转成本地展示文本。
 */

/** 把后端时间字符串格式化为本地日期时间文本；空值、非法值与零时（0001 年）统一显示为「—」。 */
export function formatDateTime(value?: string): string {
  if (!value) return '—'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) || date.getFullYear() <= 1 ? '—' : date.toLocaleString('zh-CN', { hour12: false })
}

/** 把开台时间格式化为用餐时长文本；不足 1 分钟显示「刚刚开台」，无有效开台时间返回空串。 */
export function formatElapsedDuration(openedAt: string, nowMs: number): string {
  if (!openedAt) return ''
  const start = new Date(openedAt).getTime()
  if (Number.isNaN(start)) return ''
  const minutes = Math.floor((nowMs - start) / 60000)
  if (minutes < 1) return '刚刚开台'
  const hours = Math.floor(minutes / 60)
  const rest = minutes % 60
  return hours > 0 ? `已用餐 ${hours} 小时 ${rest} 分钟` : `已用餐 ${rest} 分钟`
}
