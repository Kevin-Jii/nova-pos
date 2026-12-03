import type { App, DirectiveBinding, ObjectDirective } from 'vue'
import { createVNode, render } from 'vue'
import TypewriterLoader from '@/components/ui/loading/TypewriterLoader.vue'
import './loading.css'

/** v-loading 的绑定值：布尔开关、提示文案，或同时包含显示状态与文案的对象。 */
export type LoadingDirectiveValue =
  | boolean
  | string
  | {
      /** 是否显示局部加载，与 show 二选一即可。 */
      visible?: boolean
      /** 是否显示局部加载，与 visible 同义。 */
      show?: boolean
      /** 遮罩上的提示文案。 */
      text?: string
      /** 打字机机身与滑杆的主色，不传时使用默认绿色。 */
      color?: string
      /** 打字机渐变深色端；不传且已指定 color 时，由主色自动加深。 */
      colorDark?: string
    }
  | null
  | undefined

type OverlayMode = 'typewriter' | 'typewriter-sm' | 'bar'

type OverlayMeta = {
  overlay: HTMLElement
  typewriterHost: HTMLElement
  textNode: HTMLElement
  positioned: boolean
  previousPosition: string
  previousAriaBusy: string | null
  mode: OverlayMode | ''
  typewriterMounted: boolean
  color: string
  colorDark: string
  resize?: ResizeObserver
}

const META = '__novaLoadingDirective' as const
const POSITIONED = /^(relative|absolute|fixed|sticky)$/

type HostElement = HTMLElement & { [META]?: OverlayMeta }

/** 把指令绑定值解析成是否显示、提示文案以及可选的打字机颜色。 */
function resolveBinding(value: LoadingDirectiveValue): { visible: boolean; text: string; color: string; colorDark: string } {
  if (value == null || value === false) return { visible: false, text: '', color: '', colorDark: '' }
  if (value === true) return { visible: true, text: '', color: '', colorDark: '' }
  if (typeof value === 'string') {
    const text = value.trim()
    return { visible: text.length > 0, text, color: '', colorDark: '' }
  }
  if (typeof value === 'object') {
    const visible = value.visible ?? value.show ?? false
    return {
      visible: Boolean(visible),
      text: (value.text ?? '').trim(),
      color: (value.color ?? '').trim(),
      colorDark: (value.colorDark ?? '').trim(),
    }
  }
  return { visible: Boolean(value), text: '', color: '', colorDark: '' }
}

/** 根据宿主尺寸选择打字机、缩小打字机或细条加载样式。 */
function pickMode(width: number, height: number, hasText: boolean): OverlayMode {
  const textExtra = hasText ? 40 : 0
  if (width >= 160 && height >= 120 + textExtra) return 'typewriter'
  if (width >= 110 && height >= 88 + textExtra) return 'typewriter-sm'
  return 'bar'
}

/** 把打字机组件挂到局部遮罩里，并传入可选颜色。 */
function mountTypewriter(host: HTMLElement, color = '', colorDark = '') {
  render(createVNode(TypewriterLoader, {
    color: color || undefined,
    colorDark: colorDark || undefined,
  }), host)
}

/** 卸载局部遮罩里的打字机组件。 */
function unmountTypewriter(host: HTMLElement) {
  render(null, host)
}

/** 必要时把宿主改成定位容器，并记下原来的 position 以便还原。 */
function ensureHostPosition(el: HTMLElement, meta: OverlayMeta) {
  if (meta.positioned) return
  const current = getComputedStyle(el).position
  if (!POSITIONED.test(current)) {
    meta.previousPosition = el.style.position
    el.style.position = 'relative'
    meta.positioned = true
  }
}

/** 还原指令写入的宿主定位样式。 */
function restoreHostPosition(el: HTMLElement, meta: OverlayMeta) {
  if (!meta.positioned) return
  el.style.position = meta.previousPosition
  meta.positioned = false
}

/** 创建覆盖在宿主内部的局部加载遮罩。 */
function createOverlay(el: HostElement): OverlayMeta {
  const overlay = document.createElement('div')
  overlay.className = 'np-loading-overlay'
  overlay.setAttribute('role', 'status')
  overlay.setAttribute('aria-live', 'polite')

  const content = document.createElement('div')
  content.className = 'np-loading-content'

  const typewriterHost = document.createElement('div')
  typewriterHost.className = 'np-loading-typewriter'
  typewriterHost.setAttribute('aria-hidden', 'true')

  const bar = document.createElement('div')
  bar.className = 'np-loading-bar'
  bar.setAttribute('aria-hidden', 'true')
  bar.appendChild(document.createElement('span'))

  const textNode = document.createElement('p')
  textNode.className = 'np-loading-text'

  content.append(typewriterHost, bar, textNode)
  overlay.append(content)

  const meta: OverlayMeta = {
    overlay,
    typewriterHost,
    textNode,
    positioned: false,
    previousPosition: '',
    previousAriaBusy: el.getAttribute('aria-busy'),
    mode: '',
    typewriterMounted: false,
    color: '',
    colorDark: '',
  }

  /** 宿主尺寸变化时切换打字机或细条样式。 */
  const onResize = () => {
    const text = meta.textNode.textContent?.trim() ?? ''
    updateOverlay(el, meta, text, meta.color, meta.colorDark)
  }
  if (typeof ResizeObserver !== 'undefined') {
    meta.resize = new ResizeObserver(onResize)
    meta.resize.observe(el)
  }

  el[META] = meta
  return meta
}

/** 按当前尺寸、文案和颜色更新局部遮罩外观。 */
function updateOverlay(el: HTMLElement, meta: OverlayMeta, text: string, color = '', colorDark = '') {
  const rect = el.getBoundingClientRect()
  const mode = pickMode(rect.width, rect.height, text.length > 0)
  const label = text || '正在加载'
  meta.overlay.setAttribute('aria-label', label)
  meta.overlay.dataset.mode = mode
  meta.overlay.dataset.hasText = text ? 'true' : 'false'
  meta.textNode.textContent = text

  const needTypewriter = mode !== 'bar'
  const colorChanged = meta.color !== color || meta.colorDark !== colorDark
  if (needTypewriter && (!meta.typewriterMounted || colorChanged)) {
    mountTypewriter(meta.typewriterHost, color, colorDark)
    meta.typewriterMounted = true
  } else if (!needTypewriter && meta.typewriterMounted) {
    unmountTypewriter(meta.typewriterHost)
    meta.typewriterMounted = false
  }
  meta.color = color
  meta.colorDark = colorDark
  meta.mode = mode
}

/** 在宿主上显示局部加载遮罩。 */
function showOverlay(el: HostElement, text: string, color = '', colorDark = '') {
  const meta = el[META] ?? createOverlay(el)
  ensureHostPosition(el, meta)
  if (!meta.overlay.isConnected) {
    el.appendChild(meta.overlay)
  }
  el.setAttribute('aria-busy', 'true')
  updateOverlay(el, meta, text, color, colorDark)
}

/** 移除局部加载遮罩并还原宿主样式。 */
function hideOverlay(el: HostElement) {
  const meta = el[META]
  if (!meta) return
  meta.resize?.disconnect()
  if (meta.typewriterMounted) {
    unmountTypewriter(meta.typewriterHost)
    meta.typewriterMounted = false
  }
  meta.overlay.remove()
  restoreHostPosition(el, meta)
  if (meta.previousAriaBusy == null) el.removeAttribute('aria-busy')
  else el.setAttribute('aria-busy', meta.previousAriaBusy)
  delete el[META]
}

/** 根据最新绑定值同步局部加载状态。 */
function sync(el: HostElement, binding: DirectiveBinding<LoadingDirectiveValue>) {
  const { visible, text, color, colorDark } = resolveBinding(binding.value)
  if (!visible) {
    hideOverlay(el)
    return
  }
  showOverlay(el, text, color, colorDark)
}

/** 绑定到指定 DOM 的局部加载指令，默认只覆盖该元素，不会打开全局全页打字机。 */
export const vLoading: ObjectDirective<HTMLElement, LoadingDirectiveValue> = {
  mounted: sync,
  updated: sync,
  unmounted(el) {
    hideOverlay(el)
  },
}

/** 向 Vue 应用注册 v-loading 指令，模板中可直接使用而无需局部导入。 */
export function registerLoadingDirective(app: App) {
  app.directive('loading', vLoading)
}

declare module 'vue' {
  interface GlobalDirectives {
    vLoading: ObjectDirective<HTMLElement, LoadingDirectiveValue>
  }
}
