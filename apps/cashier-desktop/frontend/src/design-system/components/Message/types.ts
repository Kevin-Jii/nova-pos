import type { VNode } from 'vue'

/** 消息提示主题。 */
export type MessageType = 'success' | 'warning' | 'info' | 'error'

/** 调用 Message 或 this.$message 返回的实例，用于手动关闭。 */
export interface MessageInstance {
  /** 关闭当前的 Message。 */
  close: () => void
}

/** Message 消息提示的配置项。 */
export interface MessageOptions {
  /** 消息文字，可以是字符串或 VNode。 */
  message?: string | VNode
  /** 主题，可选 success / warning / info / error，默认 info。 */
  type?: MessageType
  /** 自定义图标的类名，会覆盖 type 对应的默认图标。 */
  iconClass?: string
  /**
   * 是否将 message 属性作为 HTML 片段处理，默认 false。
   * 仅在 message 为字符串时生效；切勿对不受信任的内容开启，存在 XSS 风险。
   */
  dangerouslyUseHTMLString?: boolean
  /** 自定义类名。 */
  customClass?: string
  /** 显示时间，毫秒。设为 0 则不会自动关闭。默认 3000。 */
  duration?: number
  /** 是否显示关闭按钮，默认 false。 */
  showClose?: boolean
  /** 文字是否居中，默认 false。 */
  center?: boolean
  /** 关闭时的回调函数，参数为被关闭的 message 实例。 */
  onClose?: (instance: MessageInstance) => void
  /** 第一条 Message 距离窗口顶部的偏移量，默认 20。后续消息依次向下排列，避免重叠。 */
  offset?: number
}

/** 创建消息时可传入配置对象、纯文案或 VNode。 */
export type MessageParams = MessageOptions | string | VNode

/** 指定主题的快捷方法，参数可以是文案、VNode 或配置对象。 */
export type MessageShortcut = (params: MessageParams) => MessageInstance

/** Message 与 $message 的可调用接口，包含主题快捷方法和 closeAll。 */
export interface MessageHandler {
  (params?: MessageParams): MessageInstance
  /** 显示成功提示。 */
  success: MessageShortcut
  /** 显示警告提示。 */
  warning: MessageShortcut
  /** 显示消息提示。 */
  info: MessageShortcut
  /** 显示错误提示。 */
  error: MessageShortcut
  /** 关闭当前所有 Message。 */
  closeAll: () => void
}
