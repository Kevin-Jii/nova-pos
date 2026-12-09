/**
 * 错误文案提取（全前端唯一实现，页面不要再各写一份）：
 * 桥接/接口抛出的异常统一在这里转成可展示文案。
 */

/** 从异常中提取展示文案：优先 Error 的 message，其次字符串原文，都没有时用兜底文案。 */
export function messageOf(cause: unknown, fallback = '操作失败，请稍后重试。'): string {
  if (cause instanceof Error && cause.message) return cause.message
  if (typeof cause === 'string' && cause) return cause
  return fallback
}
