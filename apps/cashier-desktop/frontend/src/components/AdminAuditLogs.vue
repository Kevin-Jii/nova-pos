<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { AlertTriangle, RefreshCw, ScrollText } from '@lucide/vue'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { DsButton, DsDataTable, DsDialog, DsPagination } from '@/design-system/components'
import type { DsTableColumn } from '@/design-system/components'
import { desktop } from '../api/desktop'
import { messageOf } from '../lib/errors'
import { formatDateTime } from '../lib/datetime'
import type { AuditEventDTO, AuditEventPageDTO } from '../types/desktop'

const props = defineProps<{
  permissions: string[]
  storeName?: string
  isPlatform?: boolean
  storeReady?: boolean
}>()

const loading = ref(false)
const error = ref('')
const page = ref<AuditEventPageDTO>({ items: [], page: 1, pageSize: 20, total: 0 })
const detail = ref<AuditEventDTO | null>(null)
const filters = reactive({ action: '', resourceType: '', resourceId: '', actorUserId: '', requestId: '' })

const canRead = computed(() => !props.isPlatform && props.permissions.includes('audit.read'))

const columns: DsTableColumn[] = [
  { key: 'createdAt', label: '时间' },
  { key: 'action', label: '操作' },
  { key: 'resource', label: '资源' },
  { key: 'actor', label: '操作人' },
  { key: 'requestId', label: '请求号' },
  { key: 'ipAddress', label: 'IP' },
]

/** 常见审计动作中文标签，未收录的显示原文。 */
const actionLabels: Record<string, string> = {
  'order.create': '创建订单',
  'order.confirm': '确认订单',
  'order.cancel': '取消订单',
  'order.complete': '完成订单',
  'order.return_item': '退菜',
  'order.items_added': '加菜',
  'payment.cash.create': '现金收款',
  'payment.wechat.settled': '微信支付入账',
  'payment.wechat.settled_overpaid': '微信超额入账',
  'refund.request': '申请退款',
  'refund.approve': '审批退款',
  'refund.complete': '完成退款',
  'shift.open': '开班',
  'shift.close': '关班',
  'cash_drawer.create': '新建钱箱',
  'cash_drawer.update': '修改钱箱',
  'cash_drawer.disable': '停用钱箱',
  'dining.session.open': '开台',
  'dining.session.close': '关台',
  'dining.session.transfer': '转台',
  'dining.session.merge': '并台',
  'dining.table.qr_reset': '重置桌码',
  'dining.table.qr_status': '桌码启停',
  'catalog.product.create': '新建商品',
  'catalog.product.update': '修改商品',
  'catalog.stock.set': '调整库存',
  'user.create': '新建员工',
  'user.update': '修改员工',
  'user.disable': '停用员工',
  'role.create': '新建角色',
  'role.update': '修改角色',
  'role.permission.assign': '分配角色权限',
  'store.settings.update': '修改门店设置',
  'printer.config.update': '修改打印机配置',
  'payment.config.update': '修改支付配置',
}

function actionLabel(action: string) {
  return actionLabels[action] || action
}

function actorLabel(row: AuditEventDTO) {
  if (row.actorUserId) return row.actorUserId
  if (row.platformActorId) return `平台 ${row.platformActorId}`
  return '系统'
}

/** 变更前后值格式化为可读 JSON。 */
function prettyData(value: unknown) {
  if (value === undefined || value === null || value === '') return '（无）'
  try {
    return JSON.stringify(value, null, 2)
  } catch {
    return String(value)
  }
}

async function load(nextPage = page.value.page) {
  if (!canRead.value || !props.storeReady) {
    page.value = { items: [], page: 1, pageSize: 20, total: 0 }
    return
  }
  loading.value = true
  error.value = ''
  try {
    page.value = await desktop.listAuditEvents({
      action: filters.action.trim() || undefined,
      resourceType: filters.resourceType.trim() || undefined,
      resourceId: filters.resourceId.trim() || undefined,
      actorUserId: filters.actorUserId.trim() || undefined,
      requestId: filters.requestId.trim() || undefined,
      page: nextPage,
      pageSize: page.value.pageSize || 20,
    })
  } catch (cause) {
    error.value = messageOf(cause, '操作日志没有加载出来，请稍后重试。')
  } finally {
    loading.value = false
  }
}

function resetFilters() {
  filters.action = ''
  filters.resourceType = ''
  filters.resourceId = ''
  filters.actorUserId = ''
  filters.requestId = ''
  void load(1)
}

onMounted(() => { void load(1) })
</script>

<template>
  <section class="flex min-h-0 flex-col gap-4 p-6">
    <div class="flex flex-wrap items-end justify-between gap-3">
      <div>
        <h2 class="m-0 text-base font-semibold text-fg">操作日志</h2>
        <p class="m-0 mt-1 text-sm text-fg-muted">{{ storeName ? `${storeName} · ` : '' }}敏感操作审计记录，点击行查看变更前后值。</p>
      </div>
      <DsButton variant="secondary" :disabled="loading || !canRead" @click="load(page.page)">
        <RefreshCw :size="15" />刷新
      </DsButton>
    </div>

    <Alert v-if="!canRead" variant="destructive">
      <AlertTriangle :size="16" />
      <AlertDescription>当前账号没有查看操作日志的权限（audit.read），或平台账号不能直接查看门店日志。</AlertDescription>
    </Alert>
    <Alert v-else-if="error" variant="destructive">
      <AlertTriangle :size="16" />
      <AlertDescription>{{ error }}</AlertDescription>
    </Alert>

    <div class="flex flex-wrap items-end gap-3">
      <div class="grid gap-1.5">
        <Label>操作</Label>
        <Input v-model="filters.action" class="w-[200px]" placeholder="如 payment.cash.create" @keyup.enter="load(1)" />
      </div>
      <div class="grid gap-1.5">
        <Label>资源类型</Label>
        <Input v-model="filters.resourceType" class="w-[160px]" placeholder="如 order" @keyup.enter="load(1)" />
      </div>
      <div class="grid gap-1.5">
        <Label>资源 ID</Label>
        <Input v-model="filters.resourceId" class="w-[200px]" placeholder="订单/班次等 ID" @keyup.enter="load(1)" />
      </div>
      <div class="grid gap-1.5">
        <Label>操作人 ID</Label>
        <Input v-model="filters.actorUserId" class="w-[200px]" placeholder="员工用户 ID" @keyup.enter="load(1)" />
      </div>
      <div class="grid gap-1.5">
        <Label>请求号</Label>
        <Input v-model="filters.requestId" class="w-[200px]" placeholder="requestId" @keyup.enter="load(1)" />
      </div>
      <DsButton :disabled="loading || !canRead" @click="load(1)">查询</DsButton>
      <DsButton variant="secondary" :disabled="loading" @click="resetFilters">重置</DsButton>
    </div>

    <DsDataTable
      :columns="columns"
      :rows="page.items"
      :loading="loading"
      loading-title="正在载入操作日志…"
      :show-pagination="page.total > page.pageSize"
      empty-title="暂无操作日志"
      empty-description="当前筛选条件下没有审计记录。"
      @row-click="(row) => { detail = row }"
    >
      <template #empty>
        <div class="flex items-center justify-center gap-2 text-sm text-fg-muted">
          <ScrollText />
          <span>暂无操作日志</span>
        </div>
      </template>
      <template #cell-createdAt="{ row }">
        <span class="tabular-nums">{{ formatDateTime(row.createdAt) }}</span>
      </template>
      <template #cell-action="{ row }">
        <strong>{{ actionLabel(row.action) }}</strong>
        <small class="block text-xs text-fg-muted">{{ row.action }}</small>
      </template>
      <template #cell-resource="{ row }">
        <span>{{ row.resourceType }}</span>
        <small class="block max-w-[220px] truncate text-xs text-fg-muted">{{ row.resourceId }}</small>
      </template>
      <template #cell-actor="{ row }">
        <span class="block max-w-[180px] truncate">{{ actorLabel(row) }}</span>
      </template>
      <template #cell-requestId="{ row }">
        <span class="block max-w-[180px] truncate text-xs text-fg-muted">{{ row.requestId || '—' }}</span>
      </template>
      <template #cell-ipAddress="{ row }">
        <span class="tabular-nums">{{ row.ipAddress || '—' }}</span>
      </template>
      <template #pagination>
        <DsPagination
          :page="page.page"
          :page-size="page.pageSize"
          :total="page.total"
          :disabled="loading"
          item-label="条日志"
          hide-when-single-page
          @update:page="load"
        />
      </template>
    </DsDataTable>

    <DsDialog
      :model-value="detail !== null"
      title="操作详情"
      width="44rem"
      hide-footer
      @update:model-value="(open) => { if (!open) detail = null }"
    >
      <div v-if="detail" class="grid gap-4">
        <dl class="grid grid-cols-2 gap-x-6 gap-y-2 text-sm">
          <div><dt class="text-fg-muted">操作</dt><dd class="m-0 font-medium text-fg">{{ actionLabel(detail.action) }}（{{ detail.action }}）</dd></div>
          <div><dt class="text-fg-muted">时间</dt><dd class="m-0 tabular-nums text-fg">{{ formatDateTime(detail.createdAt) }}</dd></div>
          <div><dt class="text-fg-muted">资源</dt><dd class="m-0 break-all text-fg">{{ detail.resourceType }} · {{ detail.resourceId }}</dd></div>
          <div><dt class="text-fg-muted">操作人</dt><dd class="m-0 break-all text-fg">{{ actorLabel(detail) }}</dd></div>
          <div><dt class="text-fg-muted">请求号</dt><dd class="m-0 break-all text-fg">{{ detail.requestId || '—' }}</dd></div>
          <div><dt class="text-fg-muted">IP</dt><dd class="m-0 tabular-nums text-fg">{{ detail.ipAddress || '—' }}</dd></div>
        </dl>
        <div class="grid gap-3 lg:grid-cols-2">
          <div>
            <p class="m-0 mb-1.5 text-sm font-medium text-fg">变更前</p>
            <pre class="m-0 max-h-72 overflow-auto rounded-ds-md border border-border bg-surface-secondary p-3 text-xs leading-relaxed text-fg">{{ prettyData(detail.beforeData) }}</pre>
          </div>
          <div>
            <p class="m-0 mb-1.5 text-sm font-medium text-fg">变更后</p>
            <pre class="m-0 max-h-72 overflow-auto rounded-ds-md border border-border bg-surface-secondary p-3 text-xs leading-relaxed text-fg">{{ prettyData(detail.afterData) }}</pre>
          </div>
        </div>
      </div>
    </DsDialog>
  </section>
</template>
