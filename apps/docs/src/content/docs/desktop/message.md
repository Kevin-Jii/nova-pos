---
title: Message 消息提示
description: 全局 Message 与 $message 的选项、实例方法和调用示例，支持成功、警告、消息和错误反馈。
---

用来显示成功、警告、消息、错误等操作反馈。实现位于 `src/design-system/components/Message/`，已在 `main.ts` 中通过 `registerMessage(app)` 挂载宿主，并注册全局方法 `$message`（`app.config.globalProperties.$message`）。`<script setup>` 里没有 `this`，请直接导入 `Message`；选项式 API（Options API）或模板中可以使用 `this.$message`。

可从以下路径引入：

```ts
import { Message, useMessage } from '@/design-system/components'
// 或
import { Message, useMessage } from '@/design-system'
// 或
import { Message, useMessage } from '@/composables/useMessage'
```

`Message` 与 `this.$message` 是同一个对象，调用后会返回当前消息实例；需要手动关闭时调用它的 `close` 方法。

## 选项

| 参数 | 说明 | 类型 | 可选值 | 默认值 |
| --- | --- | --- | --- | --- |
| message | 消息文字 | string / VNode | — | — |
| type | 主题 | string | success / warning / info / error | info |
| iconClass | 自定义图标的类名，会覆盖 type 对应的默认图标 | string | — | — |
| dangerouslyUseHTMLString | 是否将 message 属性作为 HTML 片段处理 | boolean | — | false |
| customClass | 自定义类名 | string | — | — |
| duration | 显示时间，毫秒。设为 0 则不会自动关闭 | number | — | 3000 |
| showClose | 是否显示关闭按钮 | boolean | — | false |
| center | 文字是否居中 | boolean | — | false |
| onClose | 关闭时的回调函数，参数为被关闭的 message 实例 | function | — | — |
| offset | 第一条 Message 距离窗口顶部的偏移量，后续消息依次向下排列 | number | — | 20 |

## 实例方法

| 方法名 | 说明 |
| --- | --- |
| close | 关闭当前的 Message。会先清除自动关闭计时器，再调用 `onClose`。 |

另外提供与 Element UI 兼容的快捷方法：`Message.success`、`Message.warning`、`Message.info`、`Message.error`（`$message` 上同样可用）。参数可以是字符串、VNode 或配置对象；传入字符串时视为 `message`。也提供 `Message.closeAll()`，用于一次关闭全部提示。

## 调用示例

```ts
import { Message } from '@/design-system/components'

Message.success('保存成功')

const inst = Message({ type: 'error', message: '提交失败', showClose: true, duration: 0 })
inst.close()

Message({
  dangerouslyUseHTMLString: true,
  message: '<strong>已发布</strong> 到线上',
})
```

在选项式 API 中：

```ts
this.$message.success('保存成功')
this.$message({ type: 'warning', message: '库存不足', duration: 5000 })
```

`dangerouslyUseHTMLString` 默认是 `false`。只有同时满足「该标志为 true」且 `message` 是字符串时，才会使用 `v-html` 渲染 HTML 片段；VNode 不会走 `v-html`。请只对受信任的内容开启该选项，把不受信任的用户输入当作 HTML 插入会造成 XSS 风险。
