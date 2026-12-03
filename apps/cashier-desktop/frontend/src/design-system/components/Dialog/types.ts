import type { Component } from 'vue'

/** DsDialog 对外暴露的属性。 */
export interface DsDialogProps {
  /** 是否显示对话框。 */
  modelValue: boolean
  /** 标题文案，也可通过 header-title 插槽覆盖。 */
  title?: string
  /** 头部左侧图标组件，也可通过 header-icon 插槽覆盖。 */
  icon?: Component
  /** 受控的全屏状态；不传时由组件内部管理。 */
  fullscreen?: boolean
  /** 是否显示对话框内的全屏按钮，默认不显示。需要整页全屏时使用桌面窗口全屏。 */
  showFullscreen?: boolean
  /** 是否显示关闭按钮。 */
  showClose?: boolean
  /** 取消按钮文字。 */
  cancelText?: string
  /** 确认按钮文字。 */
  confirmText?: string
  /** 是否显示取消按钮。 */
  showCancel?: boolean
  /** 是否显示确认按钮。 */
  showConfirm?: boolean
  /** 确认按钮加载中，期间会阻止重复提交和关闭。 */
  confirmLoading?: boolean
  /** 确认按钮是否禁用。 */
  confirmDisabled?: boolean
  /**
   * 确认按钮样式。
   * 兼容旧 API，删除确认等场景可传入 danger。
   */
  confirmVariant?: 'primary' | 'secondary' | 'ghost' | 'danger'
  /** 兼容旧 API：为 true 时隐藏整个页脚。 */
  hideFooter?: boolean
  /** 对话框宽度，数字按 px 处理。 */
  width?: string | number
  /** 对话框最大高度，超出后仅 Body 滚动。 */
  maxHeight?: string | number
  /** 是否允许按 ESC 关闭。 */
  closeOnEsc?: boolean
  /** 是否允许点击遮罩关闭。 */
  closeOnOverlay?: boolean
  /** 关联的表单 id，设置后确认按钮以 submit 方式提交该表单。 */
  form?: string
}

/** DsDialog 对外暴露的事件。 */
export interface DsDialogEmits {
  'update:modelValue': [value: boolean]
  'update:fullscreen': [value: boolean]
  confirm: []
  cancel: []
  close: []
  'fullscreen-change': [value: boolean]
}
