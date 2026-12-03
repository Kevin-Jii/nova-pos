---
title: 表格与分页
description: 设计系统 DsDataTable 与 DsPagination 的用法，以及如何通过插槽把分页和表格一起使用。
---

管理列表优先使用设计系统里的 `DsDataTable` 与 `DsPagination`（从 `@/design-system/components` 引入）。`DsPagination` 封装了 `src/components/ui/pagination` 中的 shadcn-vue Pagination，不要在业务页再手写上一页/下一页。表格提供 `pagination` 插槽，用来把分页器和表格放在一起；如果同时传入 `page`、`pageSize`、`total`，表格会在该插槽里默认渲染 `DsPagination`，仍可用插槽覆盖。

`DsPagination` 主要属性：`page` / `pageSize` / `total`（`v-model:page`、`v-model:pageSize` 或监听 `update:page`、`update:pageSize`）、`itemLabel`、`disabled`、`pageSizeOptions`（传入后才显示每页条数选择）、`showTotal`、`hideWhenSinglePage`、`hideWhenEmpty`。事件：`update:page`、`update:pageSize`。插槽：`summary`。

`DsDataTable` 主要属性：`columns`、`rows`（或别名 `data`）、`loading`、`emptyTitle` / `emptyDescription`、`rowKey`、`rowClass`、`variant`（`default` 或用于对话框的 `plain`），以及可选的分页参数。事件：`row-click`、`update:page`、`update:pageSize`。插槽：`cell-${key}`、`empty`、`loading`、`pagination`。

```vue
<script setup lang="ts">
import { DsDataTable, DsPagination } from '@/design-system/components'
import type { DsTableColumn } from '@/design-system/components'
</script>

<template>
  <DsDataTable
    :columns="columns"
    :rows="items"
    :loading="loading"
    empty-title="暂无数据"
  >
    <template #cell-name="{ row }">
      {{ row.name }}
    </template>
    <template #pagination>
      <DsPagination
        v-model:page="page"
        :total="total"
        :page-size="pageSize"
        item-label="条记录"
        @update:page-size="onPageSizeChange"
      />
    </template>
  </DsDataTable>
</template>
```

也可以把分页参数直接传给表格，由默认插槽渲染分页器：

```vue
<DsDataTable
  :columns="columns"
  :data="items"
  :page="page"
  :page-size="pageSize"
  :total="total"
  item-label="条记录"
  @update:page="page = $event"
  @update:page-size="onPageSizeChange"
/>
```

现有管理列表（员工、餐厅、角色、字典、班次、商品目录）已改用这套组件。需要每页条数选择时，再传入 `pageSizeOptions`。
