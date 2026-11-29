import { computed, ref } from 'vue'

interface LoadingTask {
  id: number
  text: string
  block: boolean
}

export interface LoadingOptions {
  /** 盖住整个页面，直到这次 show 返回的关闭函数被调用。 */
  block?: boolean
}

const tasks = ref<LoadingTask[]>([])
let nextId = 0

/** 显示全局加载提示。 */
function show(text = '', options: LoadingOptions = {}) {
  const id = ++nextId
  tasks.value = [...tasks.value, { id, text, block: options.block === true }]
  return () => {
    tasks.value = tasks.value.filter((task) => task.id !== id)
  }
}

/** 显示加载提示并执行异步任务，结束后关闭本次提示。 */
async function run<T>(task: () => Promise<T>, text = '', options: LoadingOptions = {}): Promise<T> {
  const close = show(text, options)
  try {
    return await task()
  } finally {
    close()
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

/** 全局加载。多次 show 互不影响，各自的关闭函数只结束自己那一次。 */
export function useLoading() {
  return { show, run, visible, blocking, message }
}
