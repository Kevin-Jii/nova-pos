# Nova POS 前端

收银桌面端的 Vue 3 + TypeScript + Vite 界面，和 Wails v3 一起运行。视觉令牌与 `Ds*` 封装在 `src/design-system/`，基础控件来自 `src/components/ui/` 的 shadcn-vue。

更多设计约定见 [设计系统说明](src/design-system/README.md)。

## 开发

在仓库根目录：

```bash
cd apps/cashier-desktop && wails3 dev
```

只跑前端时：

```bash
cd apps/cashier-desktop/frontend && pnpm dev
```

默认开发端口是 9245。建议使用 VS Code + [Volar](https://marketplace.visualstudio.com/items?itemName=Vue.volar)。

## 全局 Loading

全页加载、可直接在 JS 里调用的方法，以及绑到指定 DOM 的指令，都走同一套状态。实现位于：

- 服务与 hook：`src/composables/useLoading.ts`
- 全页遮罩与顶部细条：`src/components/ui/loading/Loading.vue`（已在 `App.vue` 中挂载）
- 打字机动画：`src/components/ui/loading/TypewriterLoader.vue`
- 指令：`src/directives/loading.ts`（已在 `main.ts` 注册，模板里无需再导入）

系统开启「减少动态效果」时，循环动画会停住。

### 在 JS / TS 中调用

任意脚本或组件都可以直接导入 `loading`，不必写在 `setup` 里。组件里也可以用 `useLoading()`，两者共用同一份任务队列。

```ts
import { loading, useLoading } from '@/composables/useLoading'

// 默认只显示顶部细条
const stop = loading.show('正在保存…')

// 全页遮罩 + 打字机动画，必须传入 { block: true }
const stopBlock = loading.show('正在登录…', { block: true })

// 自定义打字机颜色；不传 color 时仍是默认绿。也可再传 colorDark 指定渐变深色端
const stopBlue = loading.show('正在同步…', { block: true, color: '#2563EB' })

// 关掉最近一次尚未结束的全局加载
loading.close()

// 执行异步任务，结束（成功或失败）后自动关闭本次加载
await loading.run(async () => {
  // ...
}, '正在提交…', { block: true, color: '#2563EB' })
```

`show()` 返回的函数只关闭这一次加载，和 `close()` 互不影响。多次 `show` 可以叠加，各自的关闭函数只结束自己那一次。

登录页已经使用 `useLoading().run(..., '正在登录…', { block: true })`，提交登录时会打开全页打字机；成功后先关闭遮罩，再播放离场动画。

### 绑到指定 DOM：`v-loading`

指令只覆盖被绑定的那个元素，不会打开全页打字机。宿主若还不是定位元素，指令会临时加上 `position: relative`，关闭或解绑时还原。

```vue
<!-- 布尔开关 -->
<div v-loading="saving">...</div>

<!-- 有文案时显示，空字符串或 false 则关闭 -->
<div v-loading="saving ? '正在保存…' : false">...</div>

<!-- 对象：show 和 visible 都可以作为开关，也可传入 color / colorDark -->
<div v-loading="{ show: saving, text: '正在保存…' }">...</div>
<div v-loading="{ show: saving, text: '正在保存…', color: '#2563EB' }">...</div>
```

较大的容器会显示打字机（高度不够时会略缩小），较小的容器改用顶部细条和可选文案，并挡住该区域内的点击。布尔和字符串写法不能指定颜色，会使用默认绿；要改颜色请用对象形式传入 `color`（可选再传 `colorDark`）。

### 选用哪一种

| 场景 | 用法 |
| --- | --- |
| 登录、提交等需要挡住整个窗口 | `loading.show(文案, { block: true })` 或 `loading.run(..., 文案, { block: true })`；可用 `color` 控制打字机颜色 |
| 只需提示正在请求，不挡操作 | `loading.show(文案)`（默认顶部细条） |
| 只让某个卡片、表格或面板进入加载 | 在该节点上使用 `v-loading` |
