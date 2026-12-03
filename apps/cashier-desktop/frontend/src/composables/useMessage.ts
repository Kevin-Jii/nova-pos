/**
 * 全局 Message 服务的入口，与 useLoading 的用法一致。
 * 实现位于设计系统的 Message 组件，这里再导出一份便于在业务代码中按 composable 路径引入。
 */
export { Message, useMessage } from '@/design-system/components/Message'
export type {
  MessageHandler,
  MessageInstance,
  MessageOptions,
  MessageParams,
  MessageShortcut,
  MessageType,
} from '@/design-system/components/Message'
