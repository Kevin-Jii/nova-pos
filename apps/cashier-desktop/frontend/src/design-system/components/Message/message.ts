import { createVNode, isVNode, render, ref, type App, type VNode } from 'vue'
import MessageHost from './MessageHost.vue'
import type {
  MessageHandler,
  MessageInstance,
  MessageOptions,
  MessageParams,
  MessageShortcut,
  MessageType,
} from './types'

/** 两条消息之间的垂直间距。 */
const STACK_GAP = 16
/** 离开动画时长，需与样式中的 transition 保持一致。 */
const LEAVE_DURATION = 200
/** 减少动态效果时的淡出时长。 */
const REDUCED_LEAVE_DURATION = 80

const TYPES: MessageType[] = ['success', 'warning', 'info', 'error']

/** 队列中的一条消息，供宿主组件渲染。 */
export interface MessageQueueItem {
  id: number
  message: string | VNode
  type: MessageType
  iconClass: string
  dangerouslyUseHTMLString: boolean
  customClass: string
  showClose: boolean
  center: boolean
  offset: number
  top: number
  height: number
  visible: boolean
}

export const messageQueue = ref<MessageQueueItem[]>([])

let nextId = 0
let hostEl: HTMLElement | null = null
let hostVNode: VNode | null = null
let pageHideBound = false

const timers = new Map<number, ReturnType<typeof setTimeout>>()
const leaveTimers = new Map<number, ReturnType<typeof setTimeout>>()
const instances = new Map<number, MessageInstance>()
const onCloseMap = new Map<number, (instance: MessageInstance) => void>()
const closedIds = new Set<number>()

/** 判断当前是否开启了系统级「减少动态效果」。 */
function prefersReducedMotion(): boolean {
  if (typeof window === 'undefined' || typeof window.matchMedia !== 'function') return false
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

/** 把 type 规范化为支持的主题，无法识别时回退到 info。 */
function resolveType(type: string | undefined): MessageType {
  if (type && (TYPES as string[]).includes(type)) return type as MessageType
  return 'info'
}

/** 判断入参是否为配置对象（而不是纯文案或 VNode）。 */
function isOptions(params: MessageParams | undefined): params is MessageOptions {
  return typeof params === 'object' && params !== null && !isVNode(params)
}

/** 把字符串、VNode 或配置对象整理成完整选项，并填入默认值。 */
function normalize(params?: MessageParams): Required<Omit<MessageOptions, 'message' | 'iconClass' | 'customClass' | 'onClose'>> & Pick<MessageOptions, 'message' | 'iconClass' | 'customClass' | 'onClose'> {
  const options: MessageOptions = isOptions(params)
    ? params
    : { message: params }
  const duration = options.duration
  return {
    message: options.message,
    type: resolveType(options.type),
    iconClass: options.iconClass,
    dangerouslyUseHTMLString: options.dangerouslyUseHTMLString === true,
    customClass: options.customClass,
    duration: typeof duration === 'number' && duration >= 0 ? duration : 3000,
    showClose: options.showClose === true,
    center: options.center === true,
    onClose: options.onClose,
    offset: typeof options.offset === 'number' ? options.offset : 20,
  }
}

/** 按各自的 offset 与已测高度重新计算每条消息的顶部位置，避免重叠。 */
function recalcTops() {
  let occupied = 0
  for (const item of messageQueue.value) {
    if (!item.visible) continue
    item.top = item.offset + occupied
    occupied += item.height + STACK_GAP
  }
}

/** 清除指定消息的自动关闭计时器。 */
function clearTimer(id: number) {
  const timer = timers.get(id)
  if (timer !== undefined) {
    clearTimeout(timer)
    timers.delete(id)
  }
}

/** 从队列中移除消息并触发 onClose。close 会先清计时器，再调用回调。 */
function removeItem(id: number) {
  const leaveTimer = leaveTimers.get(id)
  if (leaveTimer !== undefined) {
    clearTimeout(leaveTimer)
    leaveTimers.delete(id)
  }
  const index = messageQueue.value.findIndex((item) => item.id === id)
  if (index !== -1) {
    messageQueue.value = messageQueue.value.filter((item) => item.id !== id)
    recalcTops()
  }
  const instance = instances.get(id)
  const onClose = onCloseMap.get(id)
  instances.delete(id)
  onCloseMap.delete(id)
  if (instance && onClose) onClose(instance)
}

/** 开始关闭一条消息：先清自动关闭计时器，再播放离开动画，最后调用 onClose。 */
function dismiss(id: number) {
  if (closedIds.has(id)) return
  closedIds.add(id)
  clearTimer(id)
  const item = messageQueue.value.find((entry) => entry.id === id)
  if (!item) {
    const instance = instances.get(id)
    const onClose = onCloseMap.get(id)
    instances.delete(id)
    onCloseMap.delete(id)
    if (instance && onClose) onClose(instance)
    return
  }
  item.visible = false
  recalcTops()
  const delay = prefersReducedMotion() ? REDUCED_LEAVE_DURATION : LEAVE_DURATION
  const leaveTimer = setTimeout(() => {
    removeItem(id)
  }, delay)
  leaveTimers.set(id, leaveTimer)
}

/** 根据条目最新渲染高度更新堆叠位置。 */
export function updateMessageHeight(id: number, height: number) {
  const item = messageQueue.value.find((entry) => entry.id === id)
  if (!item || item.height === height) {
    if (item) recalcTops()
    return
  }
  item.height = height
  recalcTops()
}

/** 页面卸载或离开窗口时清掉全部计时器并关闭消息，避免残留。 */
function handlePageHide() {
  closeAll()
}

/** 把消息宿主挂到 document.body，只挂载一次。 */
function mountHost(app?: App) {
  if (typeof document === 'undefined') return
  if (hostEl) {
    if (app && hostVNode) hostVNode.appContext = app._context
    return
  }
  hostEl = document.createElement('div')
  hostEl.id = 'nova-pos-message-host'
  document.body.appendChild(hostEl)
  hostVNode = createVNode(MessageHost)
  if (app) hostVNode.appContext = app._context
  render(hostVNode, hostEl)
  if (!pageHideBound && typeof window !== 'undefined') {
    window.addEventListener('pagehide', handlePageHide)
    pageHideBound = true
  }
}

/** 按编号关闭一条消息，供宿主关闭按钮调用。 */
export function closeMessage(id: number) {
  dismiss(id)
}

/** 关闭当前所有 Message。 */
export function closeAll() {
  for (const id of instances.keys()) clearTimer(id)
  for (const timer of leaveTimers.values()) clearTimeout(timer)
  leaveTimers.clear()
  const pending = [...instances.entries()]
  messageQueue.value = []
  for (const [id, instance] of pending) {
    closedIds.add(id)
    const onClose = onCloseMap.get(id)
    instances.delete(id)
    onCloseMap.delete(id)
    if (onClose) onClose(instance)
  }
}

/** 创建一条消息提示，返回带 close 方法的实例。 */
function show(params?: MessageParams): MessageInstance {
  mountHost()
  const options = normalize(params)
  const id = ++nextId
  // 先按默认高度占位，挂载后由宿主回写真实高度并重新堆叠。
  const item: MessageQueueItem = {
    id,
    message: options.message ?? '',
    type: options.type,
    iconClass: (options.iconClass ?? '').trim(),
    dangerouslyUseHTMLString: options.dangerouslyUseHTMLString,
    customClass: options.customClass ?? '',
    showClose: options.showClose,
    center: options.center,
    offset: options.offset,
    top: options.offset,
    height: 48,
    visible: false,
  }

  const instance: MessageInstance = {
    close() {
      dismiss(id)
    },
  }

  instances.set(id, instance)
  if (options.onClose) onCloseMap.set(id, options.onClose)
  messageQueue.value = [...messageQueue.value, item]
  recalcTops()

  if (typeof requestAnimationFrame === 'function') {
    requestAnimationFrame(() => {
      const current = messageQueue.value.find((entry) => entry.id === id)
      if (current && !closedIds.has(id)) current.visible = true
    })
  } else {
    item.visible = true
  }

  if (options.duration > 0) {
    const timer = setTimeout(() => {
      dismiss(id)
    }, options.duration)
    timers.set(id, timer)
  }

  return instance
}

/** 生成指定主题的快捷方法；传入字符串时视为 message。 */
function createShortcut(type: MessageType): MessageShortcut {
  return (params: MessageParams) => {
    if (isOptions(params)) return show({ ...params, type })
    return show({ message: params, type })
  }
}

/** 可在任意 JS/TS 中直接调用的全局消息服务；与 this.$message 是同一对象。 */
export const Message: MessageHandler = Object.assign(show, {
  success: createShortcut('success'),
  warning: createShortcut('warning'),
  info: createShortcut('info'),
  error: createShortcut('error'),
  closeAll,
})

/** 与 useLoading 类似的 hook，返回同一份 Message 服务。 */
export function useMessage(): MessageHandler {
  return Message
}

/** 向 Vue 应用注册全局方法 $message，并挂载消息宿主。 */
export function registerMessage(app: App) {
  app.config.globalProperties.$message = Message
  mountHost(app)
}

declare module 'vue' {
  interface ComponentCustomProperties {
    /** 全局消息提示，用法与 Message 相同。 */
    $message: MessageHandler
  }
}
