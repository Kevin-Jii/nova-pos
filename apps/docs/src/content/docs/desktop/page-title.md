---
title: 顶栏页面标题
description: 管理端顶栏如何随左侧菜单动态更新页面标题，以及如何用 usePageTitle 临时覆盖。
---

管理端顶栏会根据当前视图动态显示页面标题（例如「员工管理」），切换左侧菜单时自动更新。标题优先使用 `src/composables/useMenu.ts` 中的 `VIEW_PAGE_TITLES`，没有配置时回退到菜单名。各业务页不再单独渲染页级 `<h1>`，避免重复占高。收银台楼面标题是「桌台」，区域和桌台维护页标题是「区域与桌台」。

个别页面如果需要临时覆盖标题（例如门店设置显示当前门店名、收银台点餐中显示桌台名），在页面里调用 `usePageTitle`：

```ts
import { usePageTitle } from '@/composables/usePageTitle'

const title = computed(() => settings.value?.name || '')
usePageTitle(title)
```

传入空值，或在组件卸载、切到其他视图时，会自动恢复为该视图的默认标题。也可以直接调用应用壳上的 `shell.setPageTitle('自定义标题')`。
