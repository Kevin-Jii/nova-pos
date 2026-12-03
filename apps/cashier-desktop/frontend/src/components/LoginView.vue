<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { AlertTriangle, ChevronRight, Eye, EyeOff, LoaderCircle, Wifi } from '@lucide/vue'
import gsap from 'gsap'
import AppLogo from './AppLogo.vue'
import { desktop } from '../api/desktop'
import { useCashierStore } from '../stores/cashier'
import { useLoading } from '@/composables/useLoading'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Checkbox } from '@/components/ui/checkbox'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { DsButton } from '@/design-system/components'

const emit = defineEmits<{ completed: [] }>()
const cashier = useCashierStore()
const { run: runLoading, visible: globalLoading } = useLoading()
const root = ref<HTMLElement | null>(null)
const baseURL = ref('http://127.0.0.1:8000')
const username = ref('')
const password = ref('')
const passwordVisible = ref(false)
const rememberCredentials = ref(false)

let media: gsap.MatchMedia | undefined
let exitTimeline: gsap.core.Timeline | undefined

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
      .to(shell.querySelectorAll('.login-card, .login-brand-content'), { autoAlpha: 0, y: -16, stagger: 0.05 })
      .to(shell.querySelectorAll('.login-orb'), { autoAlpha: 0, duration: 0.24, ease: 'power1.in' }, '<')
  })
}

/** 提交登录表单。请求期间打开全页加载，成功后再播放离场动画。 */
async function submitLogin() {
  if (!baseURL.value.trim() || !username.value.trim() || !password.value) return
  const ok = await runLoading(async () => {
    const loggedIn = await cashier.login({
      baseURL: baseURL.value.trim(),
      username: username.value,
      password: password.value,
    })
    if (!loggedIn) return false
    await persistLoginPreferences()
    return true
  }, '正在登录…', { block: true })
  if (!ok) return
  if (!rememberCredentials.value) password.value = ''
  await playExit()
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

      if (reduceMotion) {
        gsap.set([brand, fields, card, submit, orbs], { autoAlpha: 1, x: 0, y: 0, scale: 1 })
        return
      }

      gsap.set(brand, { autoAlpha: 0, y: 18, scale: 1 })
      gsap.set(shell.querySelector('.login-brand-mark'), { scale: 0.94 })
      gsap.set(card, { autoAlpha: 0, y: 16, x: isWide ? 20 : 0 })
      gsap.set(fields, { autoAlpha: 0, y: 12 })
      gsap.set(submit, { autoAlpha: 0, y: 10 })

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
      logo?.addEventListener('mouseenter', onLogoEnter)
      logo?.addEventListener('mouseleave', onLogoLeave)
      submit?.addEventListener('mouseenter', onSubmitEnter)
      submit?.addEventListener('mouseleave', onSubmitLeave)

      return () => {
        shell.removeEventListener('pointermove', onPointerMove)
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
    if (shell) gsap.set(shell.querySelectorAll('.login-brand-mark, .login-kicker, .login-title, .login-copy, .login-badge, .login-card, .login-field, .login-submit, .login-orb'), { autoAlpha: 1, x: 0, y: 0, scale: 1 })
  }
})

onUnmounted(() => {
  exitTimeline?.kill()
  exitTimeline = undefined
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
        <p class="login-kicker opacity-0 text-xs font-semibold uppercase tracking-[0.16em] text-fg-muted">Nova POS</p>
        <h1 class="login-title opacity-0 mt-3 mb-5 text-[clamp(36px,4.6vw,64px)] font-semibold leading-[1.08] tracking-tight text-fg">
          专注每一次<br><span class="text-primary">快速结账</span>
        </h1>
        <p class="login-copy opacity-0 mb-8 max-w-xl text-body leading-7 text-fg-secondary">连接 Nova 云端服务，读取门店已发布菜单并完成真实现金收款。</p>
        <Badge variant="secondary" class="login-badge opacity-0 w-max gap-2 bg-success-subtle text-success">
          <Wifi :size="15" /> 在线模式
        </Badge>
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
            <Input id="login-base-url" v-model="baseURL" type="url" required autocomplete="url" placeholder="http://127.0.0.1:8000" />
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
                class="absolute inset-y-0 right-0 flex w-10 items-center justify-center text-muted-foreground hover:text-foreground focus-visible:outline-none focus-visible:text-foreground"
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
          <DsButton type="submit" class="login-submit opacity-0 mt-2 will-change-transform" :disabled="cashier.loading || globalLoading" size="emphasis" block>
            <LoaderCircle v-if="cashier.loading || globalLoading" class="animate-spin motion-reduce:animate-none" :size="18" />
            <span>{{ cashier.loading || globalLoading ? '正在连接…' : '登录并连接' }}</span>
            <ChevronRight v-if="!cashier.loading && !globalLoading" :size="18" />
          </DsButton>
        </CardContent>
      </Card>
    </form>
  </section>
</template>
