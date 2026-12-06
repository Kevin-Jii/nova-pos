import type { Component } from 'vue'

/** DsSegmented 的单个选项。 */
export interface DsSegmentedOption {
  /** 选项值，与 modelValue 对应。 */
  value: string
  /** 显示文案。 */
  label: string
  /** 可选的左侧图标组件。 */
  icon?: Component
  /** 是否禁用。 */
  disabled?: boolean
}

/** DsSegmented 对外暴露的属性：分段按钮组，选中项的白色滑块带滑动过渡动画。 */
export interface DsSegmentedProps {
  /** 当前选中值。 */
  modelValue: string
  /** 选项列表。 */
  options: DsSegmentedOption[]
  /** 尺寸，默认 md。 */
  size?: 'sm' | 'md'
}

/** DsSegmented 对外暴露的事件。 */
export interface DsSegmentedEmits {
  'update:modelValue': [value: string]
  change: [value: string]
}
