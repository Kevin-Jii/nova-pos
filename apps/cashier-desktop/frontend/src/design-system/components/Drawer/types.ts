import type { Component } from 'vue'

/** DsDrawer 对外暴露的属性，与 DsDialog 保持同一套页脚/确认语义，仅形态为侧边抽屉。 */
export interface DsDrawerProps {
  /** 是否显示抽屉。 */
  modelValue: boolean
  /** 标题文案，也可通过 header-title 插槽覆盖。 */
  title?: string
  /** 头部左侧图标组件，也可通过 header-icon 插槽覆盖。 */
  icon?: Component
  /** 抽屉滑出方向，默认从右侧滑出。 */
  side?: 'right' | 'left'
  /** 抽屉宽度，数字按 px 处理。 */
  width?: string | number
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
  /** 确认按钮样式，删除确认等场景可传入 danger。 */
  confirmVariant?: 'primary' | 'secondary' | 'ghost' | 'danger'
  /** 为 true 时隐藏整个页脚。 */
  hideFooter?: boolean
  /** 是否允许按 ESC 关闭。 */
  closeOnEsc?: boolean
  /** 是否允许点击遮罩关闭。 */
  closeOnOverlay?: boolean
}

/** DsDrawer 对外暴露的事件。 */
export interface DsDrawerEmits {
  'update:modelValue': [value: boolean]
  confirm: []
  cancel: []
  close: []
}
