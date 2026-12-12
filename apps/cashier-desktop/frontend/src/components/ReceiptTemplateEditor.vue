<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { DsButton } from '@/design-system/components'

/**
 * 小票模板编辑器：无限画布（拖空白平移、滚轮缩放），左侧参数点选插入，
 * 元素可拖拽排版、改字号/加粗/对齐，右侧按 58mm 纸宽实时预览。
 * 模板为元素数组 JSON：{ id, kind: 'text'|'field'|'items'|'divider', text?, field?, x, y, size, bold, align }
 * 打印渲染按 y 顺序逐行输出，x 决定对齐区（左/中/右）。
 */
interface TemplateElement {
  id: string
  kind: 'text' | 'field' | 'items' | 'divider'
  text?: string
  field?: string
  x: number
  y: number
  size: number
  bold: boolean
  align: 'left' | 'center' | 'right'
}

const FIELDS = [
  { key: 'storeName', label: '门店名称', sample: '泰山原浆啤酒(浙大紫金港店)' },
  { key: 'orderNo', label: '订单号', sample: '单号：O-01M98PK01080' },
  { key: 'table', label: '桌台/人数', sample: '桌台：A03（4人）' },
  { key: 'time', label: '下单时间', sample: '时间：12-12 20:30' },
  { key: 'items', label: '菜品明细（整块）', sample: '原浆红7 x2  ¥36.00' },
  { key: 'total', label: '应付金额', sample: '应付：¥103.00' },
  { key: 'paid', label: '已付金额', sample: '已付：¥103.00' },
  { key: 'change', label: '找零', sample: '找零：¥0.00' },
  { key: 'discount', label: '优惠', sample: '优惠：-¥5.00' },
  { key: 'note', label: '整单备注', sample: '备注：少辣' },
  { key: 'guestCount', label: '用餐人数', sample: '4人用餐' },
]

const props = defineProps<{ template?: string }>()
const emit = defineEmits<{ save: [template: string] }>()
const elements = ref<TemplateElement[]>([])
const selectedId = ref('')
const pan = ref({ x: 40, y: 20 })
const zoom = ref(1)
const savedTip = ref('')

const selected = computed(() => elements.value.find((e) => e.id === selectedId.value) ?? null)
const sorted = computed(() => [...elements.value].sort((a, b) => a.y - b.y || a.x - b.x))

function uid() { return Math.random().toString(36).slice(2, 10) }
function sampleOf(el: TemplateElement) {
  if (el.kind === 'text') return el.text || '文本'
  if (el.kind === 'divider') return '--------------------------------'
  return FIELDS.find((f) => f.key === el.field)?.sample ?? el.field ?? ''
}

function defaultTemplate(): TemplateElement[] {
  const rows: Array<Partial<TemplateElement>> = [
    { kind: 'field', field: 'storeName', align: 'center', bold: true, size: 18 },
    { kind: 'text', text: '结账小票', align: 'center', size: 14 },
    { kind: 'field', field: 'orderNo' },
    { kind: 'field', field: 'table' },
    { kind: 'field', field: 'time' },
    { kind: 'divider' },
    { kind: 'items', field: 'items' },
    { kind: 'divider' },
    { kind: 'field', field: 'discount' },
    { kind: 'field', field: 'total', bold: true, size: 16 },
    { kind: 'field', field: 'paid' },
    { kind: 'field', field: 'note' },
    { kind: 'text', text: '谢谢惠顾', align: 'center' },
  ]
  return rows.map((r, i) => ({
    id: uid(), kind: r.kind!, text: r.text, field: r.field,
    x: r.align === 'center' ? 110 : 10, y: 10 + i * 34,
    size: r.size ?? 14, bold: r.bold ?? false, align: r.align ?? 'left',
  }))
}

onMounted(() => {
  try {
    elements.value = props.template ? JSON.parse(props.template) : defaultTemplate()
  } catch { elements.value = defaultTemplate() }
})

function addField(key: string) {
  const maxY = elements.value.reduce((m, e) => Math.max(m, e.y), 0)
  const el: TemplateElement = {
    id: uid(), kind: key === 'items' ? 'items' : 'field', field: key,
    x: 10, y: maxY + 34, size: 14, bold: false, align: 'left',
  }
  elements.value.push(el)
  selectedId.value = el.id
}
function addText() {
  const maxY = elements.value.reduce((m, e) => Math.max(m, e.y), 0)
  const el: TemplateElement = { id: uid(), kind: 'text', text: '自定义文本', x: 10, y: maxY + 34, size: 14, bold: false, align: 'left' }
  elements.value.push(el)
  selectedId.value = el.id
}
function addDivider() {
  const maxY = elements.value.reduce((m, e) => Math.max(m, e.y), 0)
  const el: TemplateElement = { id: uid(), kind: 'divider', x: 10, y: maxY + 34, size: 14, bold: false, align: 'left' }
  elements.value.push(el)
  selectedId.value = el.id
}
function removeSelected() {
  elements.value = elements.value.filter((e) => e.id !== selectedId.value)
  selectedId.value = ''
}
function resetTemplate() {
  elements.value = defaultTemplate()
  selectedId.value = ''
}
function saveTemplate() {
  emit('save', JSON.stringify(elements.value))
  savedTip.value = '已保存到服务端'
  window.setTimeout(() => { savedTip.value = '' }, 2000)
}

// 画布平移与缩放
let panning: { startX: number; startY: number; panX: number; panY: number } | null = null
function onCanvasDown(ev: PointerEvent) {
  if ((ev.target as HTMLElement).dataset.el) return
  selectedId.value = ''
  panning = { startX: ev.clientX, startY: ev.clientY, panX: pan.value.x, panY: pan.value.y }
}
function onCanvasMove(ev: PointerEvent) {
  if (dragging) {
    const el = elements.value.find((e) => e.id === dragging!.id)
    if (el) {
      el.x = Math.max(0, dragging.elX + (ev.clientX - dragging.startX) / zoom.value)
      el.y = Math.max(0, dragging.elY + (ev.clientY - dragging.startY) / zoom.value)
    }
    return
  }
  if (!panning) return
  pan.value = { x: panning.panX + ev.clientX - panning.startX, y: panning.panY + ev.clientY - panning.startY }
}
function onCanvasUp() { panning = null; dragging = null }
function onWheel(ev: WheelEvent) {
  ev.preventDefault()
  zoom.value = Math.min(2.5, Math.max(0.4, zoom.value * (ev.deltaY < 0 ? 1.1 : 0.9)))
}

let dragging: { id: string; startX: number; startY: number; elX: number; elY: number } | null = null
function onElementDown(ev: PointerEvent, el: TemplateElement) {
  ev.stopPropagation()
  selectedId.value = el.id
  dragging = { id: el.id, startX: ev.clientX, startY: ev.clientY, elX: el.x, elY: el.y }
}
</script>

<template>
  <div class="flex min-h-0 flex-1 gap-4">
    <!-- 参数面板 -->
    <aside class="flex w-52 shrink-0 flex-col gap-2 overflow-y-auto rounded-ds-lg border border-border bg-surface p-3">
      <p class="m-0 text-sm font-medium text-fg">参数（点击插入）</p>
      <button
        v-for="f in FIELDS" :key="f.key" type="button"
        class="rounded-ds-md border border-solid border-border bg-surface-secondary px-3 py-2 text-left text-sm text-fg hover:border-accent"
        @click="addField(f.key)"
      >{{ f.label }}</button>
      <button type="button" class="rounded-ds-md border border-solid border-border bg-surface-secondary px-3 py-2 text-left text-sm text-fg hover:border-accent" @click="addText">自定义文本</button>
      <button type="button" class="rounded-ds-md border border-solid border-border bg-surface-secondary px-3 py-2 text-left text-sm text-fg hover:border-accent" @click="addDivider">分隔线</button>

      <template v-if="selected">
        <p class="m-0 mt-3 text-sm font-medium text-fg">选中元素</p>
        <label v-if="selected.kind === 'text'" class="text-xs text-fg-muted">文本
          <input v-model="selected.text" class="mt-1 w-full rounded-ds-md border border-solid border-border bg-surface px-2 py-1.5 text-sm text-fg" />
        </label>
        <label class="text-xs text-fg-muted">字号 {{ selected.size }}
          <input v-model.number="selected.size" type="range" min="10" max="28" class="w-full" />
        </label>
        <label class="flex items-center gap-2 text-sm text-fg">
          <input v-model="selected.bold" type="checkbox" /> 加粗
        </label>
        <div class="grid grid-cols-3 gap-1">
          <button v-for="a in (['left', 'center', 'right'] as const)" :key="a" type="button"
            class="rounded-ds-md border border-solid px-2 py-1 text-xs"
            :class="selected.align === a ? 'border-accent text-accent' : 'border-border text-fg-muted'"
            @click="selected.align = a">{{ a === 'left' ? '左' : a === 'center' ? '中' : '右' }}</button>
        </div>
        <DsButton variant="danger" @click="removeSelected">删除元素</DsButton>
      </template>
    </aside>

    <!-- 无限画布 -->
    <div class="relative min-w-0 flex-1 overflow-hidden rounded-ds-lg border border-border bg-surface-secondary"
      @pointerdown="onCanvasDown" @pointermove="onCanvasMove" @pointerup="onCanvasUp" @wheel="onWheel">
      <div class="absolute inset-0" :style="{ transform: `translate(${pan.x}px, ${pan.y}px) scale(${zoom})`, transformOrigin: '0 0' }">
        <!-- 纸面参考（58mm ≈ 320px 宽） -->
        <div class="absolute rounded-sm bg-white shadow-card" style="left:0;top:0;width:320px;height:640px"></div>
        <div
          v-for="el in elements" :key="el.id" data-el="1"
          class="absolute cursor-move select-none whitespace-nowrap rounded px-1"
          :class="selectedId === el.id ? 'outline outline-2 outline-accent' : ''"
          :style="{ left: el.x + 'px', top: el.y + 'px', fontSize: el.size + 'px', fontWeight: el.bold ? 700 : 400, color: '#111' }"
          @pointerdown="onElementDown($event, el)"
        >{{ sampleOf(el) }}</div>
      </div>
      <div class="absolute bottom-3 left-3 flex items-center gap-2">
        <span class="rounded bg-surface px-2 py-1 text-xs text-fg-muted">{{ Math.round(zoom * 100) }}% · 拖空白平移 · 滚轮缩放</span>
        <DsButton variant="secondary" @click="resetTemplate">恢复默认</DsButton>
        <DsButton @click="saveTemplate">保存模板</DsButton>
        <span v-if="savedTip" class="text-xs text-success">{{ savedTip }}</span>
      </div>
    </div>

    <!-- 打印预览 -->
    <aside class="w-60 shrink-0 overflow-y-auto rounded-ds-lg border border-border bg-surface p-3">
      <p class="m-0 mb-2 text-sm font-medium text-fg">打印预览</p>
      <div class="rounded-sm bg-white p-3 shadow-card">
        <div v-for="el in sorted" :key="el.id"
          :style="{ fontSize: el.size + 'px', fontWeight: el.bold ? 700 : 400, textAlign: el.align, color: '#111', lineHeight: 1.5 }"
        >{{ sampleOf(el) }}</div>
      </div>
    </aside>
  </div>
</template>
