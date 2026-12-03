import { computed, ref } from 'vue'

interface LoadingTask {
  id: number
  text: string
  block: boolean
  color?: string
  colorDark?: string
}

export interface LoadingOptions {
  /**
   * 盖住整个页面并展示打字机动画，直到这次 show 返回的关闭函数被调用。
   * 默认 false，只显示顶部细条；全页打字机必须传入 { block: true }。
   */
  block?: boolean
  /** 全页打字机机身与滑杆的主色，不传时使用默认绿色。 */
  color?: string
  /** 打字机渐变深色端；不传且已指定 color 时，由主色自动加深。 */
  colorDark?: string
}

/** show 返回的关闭函数，调用后只结束这一次加载。 */
export type LoadingCloser = () => void

const tasks = ref<LoadingTask[]>([])
let nextId = 0

/** 打开一次全局加载提示，返回只关闭本次提示的函数。默认不遮罩整页；全页打字机需传入 { block: true }。 */
function show(text = '', options: LoadingOptions = {}): LoadingCloser {
  const id = ++nextId
  tasks.value = [...tasks.value, {
    id,
    text,
    block: options.block === true,
    color: options.color,
    colorDark: options.colorDark,
  }]
  return () => {
    tasks.value = tasks.value.filter((task) => task.id !== id)
  }
}

/** 关闭最近一次尚未结束的全局加载；已有的 show 返回值仍只关闭自己那一次。 */
function close() {
  const last = tasks.value[tasks.value.length - 1]
  if (!last) return
  tasks.value = tasks.value.filter((task) => task.id !== last.id)
}

/** 显示加载提示并执行异步任务，结束后关闭本次提示。 */
async function run<T>(task: () => Promise<T>, text = '', options: LoadingOptions = {}): Promise<T> {
  const hide = show(text, options)
  try {
    return await task()
  } finally {
    hide()
  }
}

const visible = computed(() => tasks.value.length > 0)
const blocking = computed(() => tasks.value.some((task) => task.block))
const message = computed(() => {
  for (let index = tasks.value.length - 1; index >= 0; index -= 1) {
    const text = tasks.value[index]?.text.trim() ?? ''
    if (text) return text
  }
  return ''
})

/** 最近一次带颜色的全页遮罩任务，供打字机渐变使用。 */
const colorTask = computed(() => {
  for (let index = tasks.value.length - 1; index >= 0; index -= 1) {
    const task = tasks.value[index]
    if (!task?.block) continue
    if (task.color?.trim() || task.colorDark?.trim()) return task
  }
  return undefined
})

const color = computed(() => colorTask.value?.color?.trim() ?? '')
const colorDark = computed(() => colorTask.value?.colorDark?.trim() ?? '')

/** 可在任意 JS/TS 中直接调用的全局加载服务，与 useLoading() 共用同一份任务队列。 */
export const loading = {
  show,
  close,
  run,
  visible,
  blocking,
  message,
  color,
  colorDark,
}

/** 全局加载服务的类型，便于在业务代码中标注参数或返回值。 */
export type LoadingService = typeof loading

/** 全局加载。多次 show 互不影响，各自的关闭函数只结束自己那一次。 */
export function useLoading(): LoadingService {
  return loading
}
