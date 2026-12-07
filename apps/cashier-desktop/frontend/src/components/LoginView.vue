<script setup lang="ts">
import { nextTick, onMounted, onUnmounted, ref } from 'vue'
import { AlertTriangle, Check, ChefHat, ChevronRight, Eye, EyeOff, LoaderCircle, Lock, ScanLine, Wifi } from '@lucide/vue'
import gsap from 'gsap'
import AppLogo from './AppLogo.vue'
import AppWordmark from './AppWordmark.vue'
import { desktop } from '../api/desktop'
import { useCashierStore } from '../stores/cashier'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Checkbox } from '@/components/ui/checkbox'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { DsButton } from '@/design-system/components'

const emit = defineEmits<{ completed: [] }>()
const cashier = useCashierStore()
const root = ref<HTMLElement | null>(null)
const baseURL = ref('http://127.0.0.1:12048')
const username = ref('')
const password = ref('')
const passwordVisible = ref(false)
const rememberCredentials = ref(false)

/** 登录授权序列的状态：空闲、处理中、成功、失败。 */
type AuthPhase = 'idle' | 'processing' | 'success' | 'failed'
const authPhase = ref<AuthPhase>('idle')
/** 当前进行到的授权步骤下标（0 连接、1 验证、2 同步）。 */
const authStep = ref(0)
/** 授权进度 0-100，驱动进度条与圆环。 */
const authProgress = ref(0)
const authSteps = [
  { label: '建立安全连接', desc: 'TLS 加密通道' },
  { label: '验证账号身份', desc: '核对账号与门店权限' },
  { label: '同步门店数据', desc: '加载菜单与营业配置' },
]
const RING_CIRCUMFERENCE = 2 * Math.PI * 32
const CHECK_LENGTH = 44
const ringOffset = ref(RING_CIRCUMFERENCE)
const checkOffset = ref(CHECK_LENGTH)

let media: gsap.MatchMedia | undefined
let exitTimeline: gsap.core.Timeline | undefined
let progressTween: gsap.core.Tween | undefined
let stepTimers: ReturnType<typeof setTimeout>[] = []

/** 判断系统是否开启了减少动态效果。 */
function prefersReducedMotion() {
  return window.matchMedia('(prefers-reduced-motion: reduce)').matches
}

/** 恢复本地保存的登录偏好。 */
async function restoreLoginPreferences() {
  try {
    const saved = await desktop.loadLoginPreferences()
    if (!saved?.remember) return
    rememberCredentials.value = true
    if (saved.baseURL) baseURL.value = saved.baseURL
    if (saved.username) username.value = saved.username
    if (saved.password) password.value = saved.password
  } catch {
    rememberCredentials.value = false
  }
}

/** 把当前登录偏好保存到本地。 */
async function persistLoginPreferences() {
  try {
    if (rememberCredentials.value) {
      await desktop.saveLoginPreferences({
        remember: true,
        baseURL: baseURL.value.trim(),
        username: username.value.trim(),
        password: password.value,
      })
    } else {
      await desktop.saveLoginPreferences({ remember: false, baseURL: '', username: '', password: '' })
    }
  } catch {
    // 本地保存失败不阻断登录。
  }
}

/** 在记住登录选项变化时更新本地偏好。 */
async function onRememberChange() {
  if (!rememberCredentials.value) await persistLoginPreferences()
}

/** 播放登录成功后的离场动画。 */
function playExit() {
  const shell = root.value
  if (!shell || prefersReducedMotion()) return Promise.resolve()
  exitTimeline?.kill()
  return new Promise<void>((resolve) => {
    exitTimeline = gsap.timeline({
      defaults: { duration: 0.32, ease: 'power2.in' },
      onComplete: resolve,
    })
    exitTimeline
      .to(shell.querySelectorAll('.login-card, .login-brand-content, .login-scene'), { autoAlpha: 0, y: -16, stagger: 0.05 })
      .to(shell.querySelectorAll('.login-orb'), { autoAlpha: 0, duration: 0.24, ease: 'power1.in' }, '<')
  })
}

/** 简单延时工具。 */
function wait(ms: number) {
  return new Promise<void>((resolve) => setTimeout(resolve, ms))
}

/** 把授权进度动画到目标值，并同步圆环偏移。 */
function tweenProgress(to: number, duration: number) {
  progressTween?.kill()
  const state = { value: authProgress.value }
  progressTween = gsap.to(state, {
    value: to,
    duration,
    ease: 'power1.out',
    onUpdate: () => {
      authProgress.value = state.value
      ringOffset.value = RING_CIRCUMFERENCE * (1 - state.value / 100)
    },
  })
}

/** 清理授权序列的计时器与进度动画。 */
function stopAuthChoreography() {
  stepTimers.forEach((timer) => clearTimeout(timer))
  stepTimers = []
  progressTween?.kill()
  progressTween = undefined
}

/**
 * 提交登录：请求真实登录的同时播放支付授权式序列动画——
 * 进度只推进到 82% 等待服务端结果，成功才补满并画出对勾，失败则抖动回退到表单。
 */
async function submitLogin() {
  if (!baseURL.value.trim() || !username.value.trim() || !password.value) return
  if (authPhase.value === 'processing' || authPhase.value === 'success') return
  const reduce = prefersReducedMotion()
  const startedAt = Date.now()
  authPhase.value = 'processing'
  authStep.value = 0
  authProgress.value = 0
  ringOffset.value = RING_CIRCUMFERENCE
  checkOffset.value = CHECK_LENGTH

  const shell = root.value
  await nextTick()
  if (shell && !reduce) {
    gsap.fromTo(shell.querySelector('.auth-overlay'), { autoAlpha: 0 }, { autoAlpha: 1, duration: 0.25, ease: 'power1.out' })
    gsap.fromTo(
      shell.querySelector('.auth-panel'),
      { autoAlpha: 0, y: 14, scale: 0.96 },
      { autoAlpha: 1, y: 0, scale: 1, duration: 0.38, ease: 'power3.out', delay: 0.05 },
    )
  }
  // 步骤按节奏推进，进度先行到 82% 后停住等待真实结果，不假装完成。
  tweenProgress(82, reduce ? 0.2 : 2.4)
  stepTimers.push(setTimeout(() => { if (authPhase.value === 'processing') authStep.value = 1 }, reduce ? 60 : 520))
  stepTimers.push(setTimeout(() => { if (authPhase.value === 'processing') authStep.value = 2 }, reduce ? 120 : 1150))

  const loggedIn = await cashier.login({
    baseURL: baseURL.value.trim(),
    username: username.value,
    password: password.value,
  })
  // 序列至少完整展示一轮步骤，避免本地服务太快时一闪而过。
  const elapsed = Date.now() - startedAt
  const minHold = reduce ? 0 : 1350
  if (elapsed < minHold) await wait(minHold - elapsed)
  stopAuthChoreography()

  if (!loggedIn) {
    authPhase.value = 'failed'
    if (shell && !reduce) {
      gsap.fromTo(shell.querySelector('.auth-panel'), { x: 0 }, { keyframes: [{ x: -9 }, { x: 8 }, { x: -5 }, { x: 3 }, { x: 0 }], duration: 0.4, ease: 'power1.inOut' })
    }
    await wait(reduce ? 150 : 850)
    if (shell && !reduce) {
      await gsap.to(shell.querySelector('.auth-overlay'), { autoAlpha: 0, duration: 0.25, ease: 'power1.in' })
    }
    authPhase.value = 'idle'
    return
  }

  await persistLoginPreferences()
  if (!rememberCredentials.value) password.value = ''
  authStep.value = authSteps.length
  authPhase.value = 'success'
  tweenProgress(100, reduce ? 0.1 : 0.3)
  if (!reduce) {
    const checkState = { value: CHECK_LENGTH }
    gsap.to(checkState, {
      value: 0,
      duration: 0.45,
      ease: 'power2.inOut',
      delay: 0.08,
      onUpdate: () => { checkOffset.value = checkState.value },
    })
  } else {
    checkOffset.value = 0
  }
  await wait(reduce ? 60 : 620)
  const fadePanel = shell && !reduce
    ? gsap.to(shell.querySelectorAll('.auth-overlay'), { autoAlpha: 0, duration: 0.3, ease: 'power1.in' })
    : Promise.resolve()
  await Promise.all([fadePanel, playExit()])
  authPhase.value = 'idle'
  emit('completed')
}

/** 初始化登录页的指针和悬停动效。 */
function setupMotion() {
  const shell = root.value
  if (!shell) return
  media?.revert()
  media = gsap.matchMedia()
  media.add(
    {
      isWide: '(min-width: 1024px)',
      reduceMotion: '(prefers-reduced-motion: reduce)',
    },
    (context) => {
      const reduceMotion = Boolean(context.conditions?.reduceMotion)
      const isWide = Boolean(context.conditions?.isWide)
      const brand = shell.querySelectorAll('.login-brand-mark, .login-kicker, .login-title, .login-copy, .login-badge')
      const fields = shell.querySelectorAll('.login-field')
      const card = shell.querySelector('.login-card')
      const orbs = shell.querySelectorAll('.login-orb')
      const logo = shell.querySelector('.login-brand-mark')
      const submit = shell.querySelector('.login-submit')
      const scene = shell.querySelector('.login-scene')
      const sceneCard = shell.querySelector('.scene-card') as HTMLElement | null
      const sceneCardFloat = shell.querySelector('.scene-card-float')
      const chips = shell.querySelectorAll('.float-tag')

      if (reduceMotion) {
        gsap.set([brand, fields, card, submit, orbs, scene], { autoAlpha: 1, x: 0, y: 0, scale: 1 })
        return
      }

      gsap.set(brand, { autoAlpha: 0, y: 18, scale: 1 })
      gsap.set(shell.querySelector('.login-brand-mark'), { scale: 0.94 })
      gsap.set(card, { autoAlpha: 0, y: 16, x: isWide ? 20 : 0 })
      gsap.set(fields, { autoAlpha: 0, y: 12 })
      gsap.set(submit, { autoAlpha: 0, y: 10 })
      if (scene) gsap.set(scene, { autoAlpha: 0, y: 24 })

      const intro = gsap.timeline({ defaults: { ease: 'power3.out' } })
      intro.addLabel('start', 0)
      intro.fromTo(
        '.login-brand-mark',
        { autoAlpha: 0, y: 16, scale: 0.94 },
        { autoAlpha: 1, y: 0, scale: 1, duration: 0.7 },
        'start',
      )
      intro.fromTo(
        '.login-kicker',
        { autoAlpha: 0, y: 14 },
        { autoAlpha: 1, y: 0, duration: 0.55 },
        'start+=0.12',
      )
      intro.fromTo(
        '.login-title',
        { autoAlpha: 0, y: 18 },
        { autoAlpha: 1, y: 0, duration: 0.7 },
        'start+=0.2',
      )
      intro.fromTo(
        '.login-copy',
        { autoAlpha: 0, y: 14 },
        { autoAlpha: 1, y: 0, duration: 0.55 },
        'start+=0.32',
      )
      intro.fromTo(
        '.login-badge',
        { autoAlpha: 0, y: 10 },
        { autoAlpha: 1, y: 0, duration: 0.45 },
        'start+=0.42',
      )
      if (scene) {
        intro.fromTo(
          scene,
          { autoAlpha: 0, y: 24 },
          { autoAlpha: 1, y: 0, duration: 0.7 },
          'start+=0.5',
        )
      }
      intro.fromTo(
        '.login-card',
        { autoAlpha: 0, y: 16, x: isWide ? 20 : 0 },
        { autoAlpha: 1, y: 0, x: 0, duration: 0.7 },
        'start+=0.18',
      )
      intro.fromTo(
        '.login-field',
        { autoAlpha: 0, y: 12 },
        { autoAlpha: 1, y: 0, duration: 0.45, stagger: 0.07 },
        'start+=0.36',
      )
      intro.fromTo(
        '.login-submit',
        { autoAlpha: 0, y: 10 },
        { autoAlpha: 1, y: 0, duration: 0.4 },
        'start+=0.62',
      )

      gsap.to('.login-orb-a', {
        x: 28,
        y: -18,
        scale: 1.08,
        duration: 14,
        repeat: -1,
        yoyo: true,
        ease: 'sine.inOut',
      })
      gsap.to('.login-orb-b', {
        x: -22,
        y: 16,
        scale: 1.06,
        duration: 18,
        repeat: -1,
        yoyo: true,
        ease: 'sine.inOut',
      })
      gsap.to('.login-orb-c', {
        x: 16,
        y: 22,
        scale: 0.94,
        duration: 16,
        repeat: -1,
        yoyo: true,
        ease: 'sine.inOut',
      })

      // 桌码牌待机时轻轻浮动，浮动作用在外层，3D 倾斜作用在牌面本体，互不干扰。
      if (sceneCardFloat) {
        gsap.to(sceneCardFloat, { y: -9, duration: 3.4, repeat: -1, yoyo: true, ease: 'sine.inOut' })
      }
      chips.forEach((chip, index) => {
        const inner = chip.querySelector('.float-tag-inner')
        if (inner) {
          gsap.to(inner, { y: index % 2 === 0 ? -7 : 7, duration: 2.8 + index * 0.5, repeat: -1, yoyo: true, ease: 'sine.inOut' })
        }
      })

      const layerA = shell.querySelector('.login-orb-layer-a') as HTMLElement | null
      const layerB = shell.querySelector('.login-orb-layer-b') as HTMLElement | null
      const mapX = gsap.utils.mapRange(0, 1, -14, 14)
      const mapY = gsap.utils.mapRange(0, 1, -10, 10)
      const clampX = gsap.utils.clamp(-16, 16)
      const clampY = gsap.utils.clamp(-12, 12)
      const axTo = layerA ? gsap.quickTo(layerA, 'x', { duration: 1.15, ease: 'power3.out' }) : null
      const ayTo = layerA ? gsap.quickTo(layerA, 'y', { duration: 1.15, ease: 'power3.out' }) : null
      const bxTo = layerB ? gsap.quickTo(layerB, 'x', { duration: 1.4, ease: 'power3.out' }) : null
      const byTo = layerB ? gsap.quickTo(layerB, 'y', { duration: 1.4, ease: 'power3.out' }) : null

      // 桌码牌的 3D 倾斜与高光跟随指针；状态浮签按各自深度反向漂移，形成景深。
      let cardRXTo: ((value: number) => void) | null = null
      let cardRYTo: ((value: number) => void) | null = null
      const chipMovers: { xTo: (value: number) => void; yTo: (value: number) => void; depth: number }[] = []
      if (sceneCard && isWide) {
        gsap.set(sceneCard, { transformPerspective: 1100, transformStyle: 'preserve-3d' })
        cardRXTo = gsap.quickTo(sceneCard, 'rotationX', { duration: 0.9, ease: 'power3.out' }) as (value: number) => void
        cardRYTo = gsap.quickTo(sceneCard, 'rotationY', { duration: 0.9, ease: 'power3.out' }) as (value: number) => void
        chips.forEach((chip) => {
          const depth = Number((chip as HTMLElement).dataset.depth || 10)
          chipMovers.push({
            xTo: gsap.quickTo(chip, 'x', { duration: 1.1, ease: 'power3.out' }) as (value: number) => void,
            yTo: gsap.quickTo(chip, 'y', { duration: 1.1, ease: 'power3.out' }) as (value: number) => void,
            depth,
          })
        })
      }

      /** 根据指针位置更新登录页动效。 */
      const onPointerMove = (event: PointerEvent) => {
        const rect = shell.getBoundingClientRect()
        if (!rect.width || !rect.height) return
        const nx = gsap.utils.normalize(rect.left, rect.right, event.clientX)
        const ny = gsap.utils.normalize(rect.top, rect.bottom, event.clientY)
        const x = clampX(mapX(nx))
        const y = clampY(mapY(ny))
        axTo?.(x)
        ayTo?.(y)
        bxTo?.(-x * 0.6)
        byTo?.(-y * 0.6)
        if (sceneCard && isWide) {
          cardRYTo?.((nx - 0.5) * 17)
          cardRXTo?.((0.5 - ny) * 13)
          sceneCard.style.setProperty('--shine-x', `${(nx * 100).toFixed(1)}%`)
          sceneCard.style.setProperty('--shine-y', `${(ny * 100).toFixed(1)}%`)
          chipMovers.forEach((mover) => {
            mover.xTo((nx - 0.5) * mover.depth)
            mover.yTo((ny - 0.5) * mover.depth * 0.7)
          })
        }
      }

      /** 指针离开页面时让桌码牌平滑回正。 */
      const onPointerLeave = () => {
        cardRXTo?.(0)
        cardRYTo?.(0)
        if (sceneCard) {
          sceneCard.style.setProperty('--shine-x', '50%')
          sceneCard.style.setProperty('--shine-y', '50%')
        }
        chipMovers.forEach((mover) => {
          mover.xTo(0)
          mover.yTo(0)
        })
      }

      /** 鼠标进入标志时启动悬停动效。 */
      const onLogoEnter = () => {
        if (!logo) return
        gsap.to(logo, { scale: 1.04, duration: 0.35, ease: 'power2.out', overwrite: 'auto' })
      }
      /** 鼠标离开标志时结束悬停动效。 */
      const onLogoLeave = () => {
        if (!logo) return
        gsap.to(logo, { scale: 1, duration: 0.4, ease: 'power2.out', overwrite: 'auto' })
      }
      /** 鼠标进入提交按钮时启动悬停动效。 */
      const onSubmitEnter = () => {
        if (!submit) return
        gsap.to(submit, { y: -2, duration: 0.25, ease: 'power2.out', overwrite: 'auto' })
      }
      /** 鼠标离开提交按钮时结束悬停动效。 */
      const onSubmitLeave = () => {
        if (!submit) return
        gsap.to(submit, { y: 0, duration: 0.3, ease: 'power2.out', overwrite: 'auto' })
      }

      shell.addEventListener('pointermove', onPointerMove)
      shell.addEventListener('pointerleave', onPointerLeave)
      logo?.addEventListener('mouseenter', onLogoEnter)
      logo?.addEventListener('mouseleave', onLogoLeave)
      submit?.addEventListener('mouseenter', onSubmitEnter)
      submit?.addEventListener('mouseleave', onSubmitLeave)

      return () => {
        shell.removeEventListener('pointermove', onPointerMove)
        shell.removeEventListener('pointerleave', onPointerLeave)
        logo?.removeEventListener('mouseenter', onLogoEnter)
        logo?.removeEventListener('mouseleave', onLogoLeave)
        submit?.removeEventListener('mouseenter', onSubmitEnter)
        submit?.removeEventListener('mouseleave', onSubmitLeave)
      }
    },
    shell,
  )
}

onMounted(async () => {
  await restoreLoginPreferences()
  try {
    setupMotion()
  } catch {
    const shell = root.value
    if (shell) gsap.set(shell.querySelectorAll('.login-brand-mark, .login-kicker, .login-title, .login-copy, .login-badge, .login-card, .login-field, .login-submit, .login-orb, .login-scene'), { autoAlpha: 1, x: 0, y: 0, scale: 1 })
  }
})

onUnmounted(() => {
  exitTimeline?.kill()
  exitTimeline = undefined
  stopAuthChoreography()
  media?.revert()
  media = undefined
})
</script>

<template>
  <section
    ref="root"
    class="login-shell relative grid min-h-full grid-cols-1 overflow-hidden lg:grid-cols-[minmax(0,1.1fr)_minmax(420px,0.9fr)]"
  >
    <div class="login-brand relative isolate flex flex-col justify-center overflow-hidden border-r border-border bg-surface-secondary px-[8vw] py-16">
      <div class="pointer-events-none absolute inset-0 overflow-hidden" aria-hidden="true">
        <div class="login-orb-layer login-orb-layer-a absolute -left-16 top-16 h-72 w-72 will-change-transform">
          <div class="login-orb login-orb-a h-full w-full rounded-full bg-primary/15 blur-3xl" />
        </div>
        <div class="login-orb-layer login-orb-layer-b absolute -right-8 bottom-8 h-56 w-56 will-change-transform">
          <div class="login-orb login-orb-b h-full w-full rounded-full bg-primary/10 blur-3xl" />
        </div>
        <div class="login-orb-layer login-orb-layer-c absolute left-1/3 top-1/2 h-40 w-40 will-change-transform">
          <div class="login-orb login-orb-c h-full w-full rounded-full bg-brand-100/70 blur-3xl" />
        </div>
      </div>
      <div class="login-brand-content relative">
        <div class="login-brand-mark mb-8 opacity-0 flex h-16 w-16 items-center justify-center rounded-ds-lg border border-brand-100 bg-primary-subtle text-primary shadow-card will-change-transform">
          <AppLogo :size="32" label="Nova POS" />
        </div>
        <AppWordmark class="login-kicker opacity-0 text-fg" :height="30" label="Nova POS" />
        <h1 class="login-title opacity-0 mt-3 mb-5 text-[clamp(36px,4.6vw,64px)] font-semibold leading-[1.08] tracking-tight text-fg">
          专注每一次<br><span class="text-primary">快速结账</span>
        </h1>
        <p class="login-copy opacity-0 mb-8 max-w-xl text-body leading-7 text-fg-secondary">连接 Nova 云端服务，读取门店已发布菜单并完成真实现金收款。</p>
        <Badge variant="secondary" class="login-badge opacity-0 w-max gap-2 bg-success-subtle text-success">
          <Wifi :size="15" /> 在线模式
        </Badge>

        <!-- 餐饮场景：可倾斜的桌码牌与结账小票，随指针产生景深互动 -->
        <div class="login-scene relative mt-12 hidden w-[min(430px,100%)] opacity-0 lg:block" aria-hidden="true">
          <div class="scene-receipt absolute -top-5 right-2 w-52 rotate-[5deg] rounded-md bg-surface p-4 pb-5 shadow-dropdown">
            <p class="m-0 text-center text-[11px] font-semibold tracking-[0.2em] text-fg-secondary">结账小票</p>
            <div class="my-2.5 border-t border-dashed border-border" />
            <div class="flex flex-col gap-1.5 text-[11px] text-fg-secondary">
              <p class="m-0 flex justify-between"><span>原浆啤酒 360g * 2</span><span class="font-mono">96.00</span></p>
              <p class="m-0 flex justify-between"><span>辣炒花蛤</span><span class="font-mono">58.00</span></p>
              <p class="m-0 flex justify-between"><span>碳烤生蚝 * 4</span><span class="font-mono">72.00</span></p>
              <p class="m-0 flex justify-between"><span>五常米饭 * 2</span><span class="font-mono">30.00</span></p>
            </div>
            <div class="my-2.5 border-t border-dashed border-border" />
            <p class="m-0 flex justify-between text-xs font-semibold text-fg"><span>合计</span><span class="font-mono">¥256.00</span></p>
            <span class="absolute -left-2 bottom-6 -rotate-12 rounded border-2 border-solid border-success px-1.5 py-0.5 text-[11px] font-bold tracking-[0.3em] text-success opacity-80">已支付</span>
          </div>
          <div class="scene-card-float relative w-[240px] will-change-transform">
            <div class="scene-card relative overflow-hidden rounded-[18px] border border-border bg-surface p-5 shadow-dropdown will-change-transform">
              <div class="scene-card-shine" />
              <div class="relative flex flex-col items-center">
                <div class="flex w-full items-center justify-between">
                  <span class="flex items-center gap-1.5 text-xs font-bold tracking-wide text-fg"><AppLogo :size="16" label="Nova POS" />扫码点餐</span>
                  <span class="rounded-full bg-primary-subtle px-2 py-0.5 text-[11px] font-semibold text-primary">A03 桌</span>
                </div>
                <svg class="my-4" viewBox="0 0 120 120" width="148" height="148" aria-hidden="true">
                  <g fill="#1e293b">
                    <rect x="0" y="0" width="42" height="42" /><rect x="6" y="6" width="30" height="30" fill="#ffffff" /><rect x="12" y="12" width="18" height="18" />
                    <rect x="78" y="0" width="42" height="42" /><rect x="84" y="6" width="30" height="30" fill="#ffffff" /><rect x="90" y="12" width="18" height="18" />
                    <rect x="0" y="78" width="42" height="42" /><rect x="6" y="84" width="30" height="30" fill="#ffffff" /><rect x="12" y="90" width="18" height="18" />
                    <rect x="54" y="0" width="6" height="12" /><rect x="66" y="6" width="12" height="6" /><rect x="48" y="18" width="6" height="6" /><rect x="60" y="24" width="6" height="12" /><rect x="72" y="18" width="6" height="6" />
                    <rect x="48" y="42" width="12" height="6" /><rect x="66" y="42" width="6" height="6" /><rect x="78" y="48" width="6" height="12" /><rect x="90" y="42" width="12" height="6" /><rect x="108" y="48" width="6" height="6" />
                    <rect x="0" y="48" width="6" height="12" /><rect x="12" y="54" width="12" height="6" /><rect x="30" y="48" width="6" height="6" /><rect x="36" y="60" width="12" height="6" /><rect x="54" y="54" width="6" height="12" /><rect x="66" y="60" width="12" height="6" />
                    <rect x="90" y="60" width="6" height="12" /><rect x="102" y="66" width="12" height="6" /><rect x="48" y="72" width="6" height="6" /><rect x="60" y="78" width="12" height="6" /><rect x="78" y="78" width="6" height="12" />
                    <rect x="48" y="90" width="6" height="12" /><rect x="60" y="96" width="12" height="6" /><rect x="78" y="102" width="6" height="6" /><rect x="90" y="84" width="12" height="6" /><rect x="96" y="96" width="6" height="12" /><rect x="108" y="84" width="6" height="6" /><rect x="108" y="108" width="12" height="6" /><rect x="84" y="108" width="12" height="6" />
                  </g>
                </svg>
                <p class="m-0 text-xs font-medium text-fg">微信 / 支付宝扫码下单</p>
                <p class="m-0 mt-1 text-[11px] text-fg-muted">大厅 · A03 桌 · 免排队点餐</p>
              </div>
            </div>
          </div>
          <div class="float-tag absolute -left-7 -top-6" data-depth="14">
            <div class="float-tag-inner flex items-center gap-2.5 rounded-ds-md border border-border/70 bg-surface/90 px-3 py-2 shadow-dropdown backdrop-blur">
              <span class="flex h-7 w-7 items-center justify-center rounded-full bg-success-subtle text-success"><Check :size="15" /></span>
              <span class="leading-tight">
                <span class="block text-xs font-semibold text-fg">支付成功</span>
                <span class="block text-[11px] text-fg-muted">¥256.00 · 微信支付</span>
              </span>
            </div>
          </div>
          <div class="float-tag absolute -right-9 top-40" data-depth="-12">
            <div class="float-tag-inner flex items-center gap-2.5 rounded-ds-md border border-border/70 bg-surface/90 px-3 py-2 shadow-dropdown backdrop-blur">
              <span class="flex h-7 w-7 items-center justify-center rounded-full bg-primary-subtle text-primary"><ChefHat :size="15" /></span>
              <span class="leading-tight">
                <span class="block text-xs font-semibold text-fg">后厨已接单</span>
                <span class="block text-[11px] text-fg-muted">A03 桌 · 正在制作</span>
              </span>
            </div>
          </div>
          <div class="float-tag absolute -bottom-7 left-14" data-depth="20">
            <div class="float-tag-inner flex items-center gap-2.5 rounded-ds-md border border-border/70 bg-surface/90 px-3 py-2 shadow-dropdown backdrop-blur">
              <span class="flex h-7 w-7 items-center justify-center rounded-full bg-primary-subtle text-primary"><ScanLine :size="15" /></span>
              <span class="leading-tight">
                <span class="block text-xs font-semibold text-fg">扫码点餐</span>
                <span class="block text-[11px] text-fg-muted">新订单 · 刚刚到达</span>
              </span>
            </div>
          </div>
        </div>
      </div>
    </div>
    <form class="relative z-10 m-auto w-[min(430px,86%)]" @submit.prevent="submitLogin">
      <Card class="login-card opacity-0 rounded-ds-lg border-border shadow-card will-change-transform">
        <CardHeader>
          <CardTitle class="text-2xl tracking-tight">进入工作台</CardTitle>
          <CardDescription>请输入账号密码。收银员进入桌台；平台管理员进入组织管理。</CardDescription>
        </CardHeader>
        <CardContent class="flex flex-col gap-4">
          <div class="login-field opacity-0 grid gap-2">
            <Label for="login-base-url">API 地址</Label>
            <Input id="login-base-url" v-model="baseURL" type="url" required autocomplete="url" placeholder="http://127.0.0.1:12048" />
          </div>
          <div class="login-field grid gap-2">
            <Label for="login-username">用户名</Label>
            <Input id="login-username" v-model="username" required autocomplete="username" placeholder="请输入用户名" />
          </div>
          <div class="login-field grid gap-2">
            <Label for="login-password">密码</Label>
            <div class="relative">
              <Input id="login-password" v-model="password" :type="passwordVisible ? 'text' : 'password'" required autocomplete="current-password" placeholder="请输入密码" class="pr-10" />
              <button
                type="button"
                class="absolute inset-y-0 right-0 flex w-10 items-center justify-center border-none bg-transparent text-muted-foreground hover:text-foreground focus-visible:outline-none focus-visible:text-foreground"
                :aria-label="passwordVisible ? '隐藏密码' : '显示密码'"
                :aria-pressed="passwordVisible"
                @click="passwordVisible = !passwordVisible"
              >
                <EyeOff v-if="passwordVisible" :size="16" />
                <Eye v-else :size="16" />
              </button>
            </div>
          </div>
          <div class="login-field opacity-0 flex items-center gap-2 text-sm text-fg-secondary">
            <Checkbox id="login-remember" :checked="rememberCredentials" @update:checked="(v: boolean | 'indeterminate') => { rememberCredentials = v === true; onRememberChange() }" />
            <Label for="login-remember" class="cursor-pointer font-normal text-fg-secondary">记住账号密码</Label>
          </div>
          <Alert v-if="cashier.error" variant="destructive">
            <AlertTriangle :size="16" />
            <AlertDescription>{{ cashier.error }}</AlertDescription>
          </Alert>
          <DsButton type="submit" class="login-submit opacity-0 mt-2 will-change-transform" :disabled="cashier.loading || authPhase === 'processing' || authPhase === 'success'" size="emphasis" block>
            <LoaderCircle v-if="cashier.loading || authPhase === 'processing'" class="animate-spin motion-reduce:animate-none" :size="18" />
            <span>{{ authPhase === 'processing' ? '正在安全登录…' : authPhase === 'success' ? '登录成功' : '登录并连接' }}</span>
            <ChevronRight v-if="!cashier.loading && authPhase === 'idle'" :size="18" />
          </DsButton>
        </CardContent>
      </Card>
    </form>

    <!-- 点击登录后的授权序列：进度等待真实结果，成功画对勾，失败抖动回退 -->
    <div v-if="authPhase !== 'idle'" class="auth-overlay absolute inset-0 z-20 flex items-center justify-center" role="status" aria-live="polite">
      <div class="absolute inset-0 bg-background/55 backdrop-blur-[6px]" />
      <div class="auth-panel relative w-[min(360px,88%)] rounded-ds-lg border border-border bg-surface p-6 shadow-dropdown">
        <div class="flex flex-col items-center text-center">
          <div class="auth-ring-wrap" :class="{ 'auth-ring-success': authPhase === 'success', 'auth-ring-failed': authPhase === 'failed' }">
            <svg class="auth-ring" viewBox="0 0 72 72" width="76" height="76" aria-hidden="true">
              <circle cx="36" cy="36" r="32" fill="none" stroke-width="4" class="auth-ring-track" />
              <circle cx="36" cy="36" r="32" fill="none" stroke-width="4" stroke-linecap="round" class="auth-ring-progress" :stroke-dasharray="RING_CIRCUMFERENCE" :stroke-dashoffset="ringOffset" transform="rotate(-90 36 36)" />
              <path d="M23 37.5 32.5 46.5 49 28" fill="none" stroke-width="4.5" stroke-linecap="round" stroke-linejoin="round" class="auth-check" :stroke-dasharray="CHECK_LENGTH" :stroke-dashoffset="checkOffset" />
            </svg>
            <Lock v-if="authPhase === 'processing'" :size="24" class="auth-ring-icon text-primary" />
            <AlertTriangle v-else-if="authPhase === 'failed'" :size="24" class="auth-ring-icon text-destructive" />
          </div>
          <h2 class="m-0 mt-4 text-lg font-semibold tracking-tight text-fg">
            {{ authPhase === 'success' ? '验证成功' : authPhase === 'failed' ? '验证失败' : '正在安全登录' }}
          </h2>
          <p class="m-0 mt-1 text-sm text-fg-muted">
            {{ authPhase === 'success' ? '正在进入工作台…' : authPhase === 'failed' ? '请检查账号、密码或网络后重试' : '银行级加密通道 · 请勿关闭窗口' }}
          </p>
        </div>
        <div class="mt-6 flex flex-col gap-3.5">
          <div v-for="(step, index) in authSteps" :key="step.label" class="flex items-center gap-3">
            <span
              class="flex h-6 w-6 shrink-0 items-center justify-center rounded-full border border-solid text-[11px] font-semibold transition-colors duration-300"
              :class="index < authStep || authPhase === 'success'
                ? 'border-success bg-success-subtle text-success'
                : index === authStep && authPhase === 'processing'
                  ? 'auth-step-active border-primary bg-primary-subtle text-primary'
                  : 'border-border bg-surface-secondary text-fg-muted'"
            >
              <Check v-if="index < authStep || authPhase === 'success'" :size="13" />
              <LoaderCircle v-else-if="index === authStep && authPhase === 'processing'" :size="13" class="animate-spin motion-reduce:animate-none" />
              <span v-else>{{ index + 1 }}</span>
            </span>
            <span class="flex-1 leading-tight">
              <span class="block text-sm font-medium" :class="index <= authStep && authPhase !== 'failed' ? 'text-fg' : 'text-fg-muted'">{{ step.label }}</span>
              <span class="block text-xs text-fg-muted">{{ step.desc }}</span>
            </span>
          </div>
        </div>
        <div class="mt-6 h-1.5 overflow-hidden rounded-full bg-surface-secondary">
          <div
            class="h-full rounded-full transition-[width] duration-150 ease-out"
            :class="authPhase === 'failed' ? 'bg-destructive' : authPhase === 'success' ? 'bg-success' : 'bg-primary'"
            :style="{ width: `${authProgress}%` }"
          />
        </div>
      </div>
    </div>
  </section>
</template>

<style scoped>
.scene-card {
  --shine-x: 50%;
  --shine-y: 50%;
}
.scene-card-shine {
  position: absolute;
  inset: 0;
  background: radial-gradient(320px circle at var(--shine-x) var(--shine-y), rgb(37 99 235 / 0.1), transparent 65%);
  transition: opacity 0.3s ease;
  pointer-events: none;
}
.auth-ring-wrap {
  position: relative;
  width: 76px;
  height: 76px;
}
.auth-ring {
  display: block;
}
.auth-ring-track {
  stroke: var(--nova-border, #e2e8f0);
}
.auth-ring-progress {
  stroke: var(--nova-brand-600, #2563eb);
  transition: stroke 0.3s ease;
}
.auth-ring-success .auth-ring-progress {
  stroke: var(--nova-success, #16a34a);
}
.auth-ring-failed .auth-ring-progress {
  stroke: var(--nova-destructive, #dc2626);
}
.auth-check {
  stroke: var(--nova-success, #16a34a);
}
.auth-ring-icon {
  position: absolute;
  inset: 0;
  margin: auto;
}
.auth-step-active {
  animation: auth-step-pulse 1.2s ease-in-out infinite;
}
@keyframes auth-step-pulse {
  0%, 100% { box-shadow: 0 0 0 0 rgb(37 99 235 / 0.35); }
  50% { box-shadow: 0 0 0 5px rgb(37 99 235 / 0); }
}
@media (prefers-reduced-motion: reduce) {
  .auth-step-active {
    animation: none;
  }
  .scene-card-shine {
    display: none;
  }
}
</style>
