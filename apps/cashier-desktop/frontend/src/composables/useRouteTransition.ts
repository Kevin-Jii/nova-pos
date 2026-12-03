import gsap from 'gsap'
import { onScopeDispose } from 'vue'
import type { TransitionProps } from 'vue'

/** 与登录页入场动画一致的缓动。 */
export const ROUTE_TRANSITION_EASE = 'power3.out'
/** 与登录页离场动画一致的缓动。 */
export const ROUTE_TRANSITION_LEAVE_EASE = 'power2.in'
/** 入场时长（秒），约 360ms。 */
export const ROUTE_TRANSITION_DURATION = 0.36
/** 离场时长（秒），约 320ms，接近登录页离场。 */
export const ROUTE_TRANSITION_LEAVE_DURATION = 0.32
/** 内容区垂直位移（像素），保持克制。 */
export const ROUTE_TRANSITION_OFFSET = 12

export interface RouteTransitionOptions {
  /** 入场时长，单位秒。默认 0.36。 */
  duration?: number
  /** 离场时长，单位秒。默认 0.32。 */
  leaveDuration?: number
  /** 入场缓动。默认 power3.out，与登录页入场一致。 */
  ease?: string
  /** 离场缓动。默认 power2.in，与登录页离场一致。 */
  leaveEase?: string
  /** 垂直位移，单位像素。默认 12。 */
  offset?: number
}

export interface RouteElementTransitionOptions {
  /** 过渡时长，单位秒。 */
  duration?: number
  /** GSAP 缓动名。 */
  ease?: string
  /** 动画完成（或减少动态效果下立即完成）时的回调。 */
  onComplete?: () => void
}

export interface RouteElementTransitionHandle {
  /** 中断这次过渡并停止该元素上的 tween。 */
  close: () => void
}

export interface RouteTransitionApi {
  /** 可直接 v-bind 到 Vue `<Transition>` 上的钩子；已关闭 CSS 过渡。 */
  hooks: TransitionProps
  /** 对单个元素播放自定义 from / to 动画，可在非 Vue Transition 场景下复用。 */
  transition: (
    el: Element,
    from: gsap.TweenVars,
    to: gsap.TweenVars,
    options?: RouteElementTransitionOptions,
  ) => RouteElementTransitionHandle
  /** 播放内容区入场动画。 */
  enter: (el: Element, done?: () => void) => void
  /** 播放内容区离场动画。 */
  leave: (el: Element, done?: () => void) => void
  /** 停止指定或全部正在进行的过渡，避免快速切换残留透明度或位移。 */
  kill: (el?: Element) => void
}

/** 判断系统是否开启了减少动态效果。 */
export function prefersReducedMotion(): boolean {
  return typeof window !== 'undefined' && window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

/** 对单个元素播放一次 GSAP 过渡；开启减少动态效果时会立刻落到终态。 */
export function transitionRouteElement(
  el: Element,
  from: gsap.TweenVars,
  to: gsap.TweenVars,
  options: RouteElementTransitionOptions = {},
): RouteElementTransitionHandle {
  gsap.killTweensOf(el)
  if (prefersReducedMotion()) {
    gsap.set(el, to)
    options.onComplete?.()
    return {
      close() {
        gsap.killTweensOf(el)
      },
    }
  }
  gsap.set(el, from)
  const tween = gsap.to(el, {
    ...to,
    duration: options.duration ?? ROUTE_TRANSITION_DURATION,
    ease: options.ease ?? ROUTE_TRANSITION_EASE,
    overwrite: 'auto',
    onComplete: options.onComplete,
  })
  return {
    close() {
      tween.kill()
    },
  }
}

/** 创建一套可复用的路由/视图切换过渡，可供 Vue `<Transition>` 或直接在 JS 中调用。 */
export function createRouteTransition(options: RouteTransitionOptions = {}): RouteTransitionApi {
  const duration = options.duration ?? ROUTE_TRANSITION_DURATION
  const leaveDuration = options.leaveDuration ?? ROUTE_TRANSITION_LEAVE_DURATION
  const ease = options.ease ?? ROUTE_TRANSITION_EASE
  const leaveEase = options.leaveEase ?? ROUTE_TRANSITION_LEAVE_EASE
  const offset = options.offset ?? ROUTE_TRANSITION_OFFSET
  const tracked = new Set<Element>()

  /** 记录正在过渡的元素，便于卸载或打断时统一清理。 */
  function track(el: Element) {
    tracked.add(el)
  }

  /** 从跟踪集合中移除元素。 */
  function untrack(el: Element) {
    tracked.delete(el)
  }

  /** 停掉指定或全部元素上的过渡。 */
  function kill(el?: Element) {
    if (el) {
      gsap.killTweensOf(el)
      untrack(el)
      return
    }
    tracked.forEach((item) => {
      gsap.killTweensOf(item)
    })
    tracked.clear()
  }

  /** 把元素恢复为可见且无位移的静止态，并清掉 transform，避免影响后续布局。 */
  function settle(el: Element) {
    gsap.set(el, { autoAlpha: 1, x: 0, y: 0, clearProps: 'transform' })
  }

  /** 播放内容区入场：默认自下方 12px 淡入；减少动态效果时立即显示。 */
  function enter(el: Element, done?: () => void) {
    gsap.killTweensOf(el)
    track(el)
    if (prefersReducedMotion()) {
      settle(el)
      untrack(el)
      done?.()
      return
    }
    gsap.fromTo(
      el,
      { autoAlpha: 0, y: offset },
      {
        autoAlpha: 1,
        y: 0,
        duration,
        ease,
        overwrite: 'auto',
        onComplete() {
          settle(el)
          untrack(el)
          done?.()
        },
      },
    )
  }

  /** 播放内容区离场：默认轻微上移并淡出；减少动态效果时立即隐藏。 */
  function leave(el: Element, done?: () => void) {
    gsap.killTweensOf(el)
    track(el)
    if (prefersReducedMotion()) {
      gsap.set(el, { autoAlpha: 0, x: 0, y: 0 })
      untrack(el)
      done?.()
      return
    }
    gsap.to(el, {
      autoAlpha: 0,
      y: -offset,
      duration: leaveDuration,
      ease: leaveEase,
      overwrite: 'auto',
      onComplete() {
        untrack(el)
        done?.()
      },
    })
  }

  /** 入场开始前先藏起新视图，避免切换时闪现。 */
  function onBeforeEnter(el: Element) {
    gsap.killTweensOf(el)
    track(el)
    if (prefersReducedMotion()) {
      settle(el)
      return
    }
    gsap.set(el, { autoAlpha: 0, y: offset })
  }

  /** Vue Transition 入场钩子。css 为 false 时必须调用 done。 */
  function onEnter(el: Element, done: () => void) {
    enter(el, done)
  }

  /** 入场结束后保证内容可见，并清掉位移。 */
  function onAfterEnter(el: Element) {
    settle(el)
    untrack(el)
  }

  /** 入场被打断时停掉 tween，保持当前中途状态，交给随后的离场或卸载处理。 */
  function onEnterCancelled(el: Element) {
    gsap.killTweensOf(el)
    untrack(el)
  }

  /** 离场开始前先停掉该元素上未完成的入场。 */
  function onBeforeLeave(el: Element) {
    gsap.killTweensOf(el)
    track(el)
  }

  /** Vue Transition 离场钩子。css 为 false 时必须调用 done。 */
  function onLeave(el: Element, done: () => void) {
    leave(el, done)
  }

  /** 离场结束或被打断时清理 tween。 */
  function onLeaveCancelled(el: Element) {
    gsap.killTweensOf(el)
    untrack(el)
  }

  const hooks: TransitionProps = {
    css: false,
    onBeforeEnter,
    onEnter,
    onAfterEnter,
    onEnterCancelled,
    onBeforeLeave,
    onLeave,
    onAfterLeave: onLeaveCancelled,
    onLeaveCancelled,
  }

  return {
    hooks,
    transition: transitionRouteElement,
    enter,
    leave,
    kill,
  }
}

/** 在组件中使用路由切换过渡；卸载时会自动停掉未完成的 tween。 */
export function useRouteTransition(options: RouteTransitionOptions = {}): RouteTransitionApi {
  const api = createRouteTransition(options)
  onScopeDispose(() => {
    api.kill()
  })
  return api
}
