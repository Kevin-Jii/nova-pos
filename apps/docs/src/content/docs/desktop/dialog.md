---
title: DsDialog 对话框
description: 设计系统通用 Dialog 的 API、插槽、交互约定与典型调用示例。
---

`DsDialog` 是设计系统里的企业级对话框，基于 shadcn-vue Dialog，从 `@/design-system/components` 引入。Header 固定 72px 并使用品牌蓝渐变，Body 独立滚动，Footer 左侧可选操作、右侧默认取消/确认。确认不会自动关闭，由调用方在成功后再关。

仍可以直接使用 `@/components/ui/dialog` 的原语；尚未迁移的页面不受影响。旧的 `title` / `footer` 插槽、`hideFooter`、`confirmVariant`、`confirmDisabled` 仍然可用。

全屏按钮默认不显示。需要整页全屏时，直接把桌面窗口全屏即可。如果某个弹窗确实要在对话框内部全屏，再单独传入 `show-fullscreen`。

```vue
<script setup lang="ts">
import { ref } from 'vue'
import { Store, Trash2, UserPlus, UtensilsCrossed } from '@lucide/vue'
import { DsButton, DsDialog } from '@/design-system/components'

const open = ref(false)
const saving = ref(false)
</script>

<template>
  <!-- 新建餐厅：自定义图标与确认文案，确认按钮提交表单 -->
  <DsDialog
    v-model="open"
    title="新建餐厅"
    :icon="UtensilsCrossed"
    confirm-text="确认创建"
    :confirm-loading="saving"
    form="restaurant-dialog-form"
    width="28rem"
  >
    <form id="restaurant-dialog-form" class="grid gap-4" @submit.prevent="/* 保存后再关闭 */">
      <!-- 表单字段 -->
    </form>
  </DsDialog>

  <!-- 编辑餐厅 -->
  <DsDialog
    v-model="open"
    title="编辑餐厅"
    :icon="Store"
    cancel-text="关闭"
    confirm-text="保存修改"
    :confirm-loading="saving"
    width="28rem"
    @confirm="/* 保存后再关闭 */"
  />

  <!-- 新增员工：页脚左侧可放最多约两个次要按钮 -->
  <DsDialog
    v-model="open"
    title="新建员工"
    :icon="UserPlus"
    confirm-text="创建账号"
    :confirm-loading="saving"
    form="admin-user-dialog-form"
    width="32rem"
  >
    <form id="admin-user-dialog-form" class="grid gap-4" @submit.prevent="/* 创建后再关闭 */">
      <!-- 表单字段 -->
    </form>
  </DsDialog>

  <!-- 确认删除 -->
  <DsDialog
    v-model="open"
    title="删除部门"
    :icon="Trash2"
    confirm-text="确认删除"
    confirm-variant="danger"
    :confirm-loading="saving"
    width="28rem"
    @confirm="/* 删除成功后再关闭 */"
  >
    <p class="m-0 text-sm text-fg-secondary">确定删除该部门吗？</p>
  </DsDialog>
</template>
```

常用属性：`modelValue`（可用 `v-model`）、`title`、`icon`、`showFullscreen`（默认不显示；需要整页全屏时使用桌面窗口全屏）、`showClose`、`fullscreen`（受控的对话框内全屏，也可使用 `v-model:fullscreen`）、`cancelText` / `confirmText`（默认「取消」「确定」）、`showCancel` / `showConfirm`、`confirmLoading` / `confirmDisabled`、`width`、`maxHeight`、`closeOnEsc`、`closeOnOverlay`、`form`。

事件：`update:modelValue`、`confirm`（不自动关闭）、`cancel`（取消或关闭时触发，与旧行为一致）、`close`、`fullscreen-change`。

插槽：`header-icon`、`header-title`（兼容旧的 `title`）、默认插槽为 Body、`footer-left`、`footer-right`（兼容旧的 `footer`，可完全自定义右侧按钮）。
