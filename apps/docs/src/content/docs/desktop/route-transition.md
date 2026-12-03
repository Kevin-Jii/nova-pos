---
title: 路由切换过渡
description: 管理端左侧菜单切换时的 GSAP 过渡方法 useRouteTransition 与使用方式。
---

点击左侧菜单切换管理页时，主内容区会使用 GSAP 做一次短促的淡入淡出与轻微位移。实现位于 `src/composables/useRouteTransition.ts`，已在 `AdminLayout` 中通过 Vue `<Transition>` 接入。侧栏和顶栏保持不动，只过渡右侧内容区。登录页、对话框不会使用这套过渡。收银台和选店页是顶栏菜单，不是左侧栏，因此没有套用。

系统开启「减少动态效果」时，会直接切换到新页面，不做位移和淡入淡出。快速连续点击菜单时会先停掉未完成的补间动画，避免透明度或位移残留。首次进入管理布局时不会播放入场动画。

组件里用 `useRouteTransition()`（会在卸载时自动 `kill`）；在非 `<script setup>` 的脚本里用 `createRouteTransition()`。把返回的 `hooks` 绑到 Vue 的 `<Transition>` 即可，也适合以后接到 Vue Router 的 `<RouterView>`。也可直接调用 `enter` / `leave`，或用 `transition(el, from, to)` 播一段自定义过渡。

默认入场 360ms、`power3.out`，离场 320ms、`power2.in`，位移 12px，缓动与登录页的 GSAP 保持一致。

```ts
import { createRouteTransition, useRouteTransition } from '@/composables/useRouteTransition'

// 组件中：配合 Vue Transition（当前管理端左侧菜单已这样使用）
const { hooks } = useRouteTransition()

// 非 script setup 环境，命令式调用
const motion = createRouteTransition()
motion.enter(el, () => { /* 入场结束 */ })
motion.leave(el, () => { /* 离场结束 */ })
const inst = motion.transition(el, { autoAlpha: 0, y: 12 }, { autoAlpha: 1, y: 0 })
inst.close()
motion.kill()
```

```vue
<Transition mode="out-in" v-bind="hooks">
  <div :key="activeView" class="h-full overflow-auto">
    <!-- 当前视图 -->
  </div>
</Transition>
```

如果布局以后为页面加上 `KeepAlive`，继续把 `<Transition>` 包在内容区外层，并给每个视图稳定的 `key` 即可。
