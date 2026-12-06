/**
 * 设计系统组件是对 shadcn-vue 的薄封装，从 `@/design-system/components` 引入。
 * 也可以直接使用 `@/components/ui` 与设计令牌；不要再写一套原生 HTML 控件。
 */
export { DsButton } from './Button'
export { DsInput } from './Input'
export { DsDataTable } from './DataTable'
export type { DsTableAlign, DsTableColumn } from './DataTable'
export { DsPagination } from './Pagination'
export { DsStatusTag } from './StatusTag'
export { DsDialog } from './Dialog'
export { DsDrawer } from './Drawer'
export { DsSegmented } from './Segmented'
export type { DsSegmentedEmits, DsSegmentedOption, DsSegmentedProps } from './Segmented'
export type { DsDrawerEmits, DsDrawerProps } from './Drawer'
export { Message, registerMessage, useMessage } from './Message'
export type { MessageHandler, MessageInstance, MessageOptions, MessageParams, MessageType } from './Message'
