<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { DsButton, DsDrawer } from '@/design-system/components'
import { desktop } from '../api/desktop'
import { messageOf } from '../lib/errors'
import ReceiptTemplateEditor from './ReceiptTemplateEditor.vue'
import type { PrinterTemplateDTO, StorePrinterDTO } from '../types/desktop'

/**
 * 打印机模板抽屉（全屏、右侧滑入）：左侧是当前打印机的模板列表，
 * 右侧是模板编辑器（无限画布 + 参数点选）。设为默认的模板用于实际打印。
 */
const props = defineProps<{ printer: StorePrinterDTO }>()
const emit = defineEmits<{ close: [] }>()

const open = ref(true)
const templates = ref<PrinterTemplateDTO[]>([])
const selectedId = ref('')
const loading = ref(true)
const saving = ref(false)
const error = ref('')
const draftName = ref('')
const draftDefault = ref(false)

const selected = () => templates.value.find((t) => t.id === selectedId.value) ?? null

onMounted(async () => {
  try {
    templates.value = await desktop.listPrinterTemplates(props.printer.id)
    const first = templates.value.find((t) => t.isDefault) ?? templates.value[0]
    if (first) select(first)
  } catch (e) {
    error.value = messageOf(e, '模板加载失败')
  } finally {
    loading.value = false
  }
})

function select(tpl: PrinterTemplateDTO) {
  selectedId.value = tpl.id
  draftName.value = tpl.name
  draftDefault.value = tpl.isDefault
}

function newTemplate() {
  selectedId.value = ''
  draftName.value = '新模板'
  draftDefault.value = templates.value.length === 0
}

async function save(content: string) {
  if (saving.value) return
  saving.value = true
  error.value = ''
  try {
    templates.value = await desktop.savePrinterTemplate({
      printerId: props.printer.id,
      id: selectedId.value,
      name: draftName.value.trim() || '未命名模板',
      content,
      isDefault: draftDefault.value,
    })
    const saved = templates.value.find((t) => t.name === (draftName.value.trim() || '未命名模板'))
    if (saved) select(saved)
  } catch (e) {
    error.value = messageOf(e, '模板保存失败')
  } finally {
    saving.value = false
  }
}

async function remove(tpl: PrinterTemplateDTO) {
  try {
    templates.value = await desktop.deletePrinterTemplate(props.printer.id, tpl.id)
    if (selectedId.value === tpl.id) {
      const first = templates.value[0]
      if (first) select(first)
      else newTemplate()
    }
  } catch (e) {
    error.value = messageOf(e, '模板删除失败')
  }
}

function onClose() {
  open.value = false
  emit('close')
}
</script>

<template>
  <DsDrawer
    :model-value="open"
    :title="`编辑打印机模板 · ${printer.name}`"
    side="right"
    width="100vw"
    hide-footer
    @update:model-value="(v: boolean) => { if (!v) onClose() }"
  >
    <div class="flex h-full min-h-0 gap-4">
      <!-- 左侧模板列表 -->
      <aside class="flex w-64 shrink-0 flex-col gap-2 overflow-y-auto rounded-ds-lg border border-border bg-surface p-3">
        <div class="flex items-center justify-between">
          <p class="m-0 text-sm font-medium text-fg">模板列表</p>
          <DsButton class="h-8 px-3 text-xs" @click="newTemplate">新建模板</DsButton>
        </div>
        <p v-if="loading" class="m-0 text-sm text-fg-muted">加载中…</p>
        <p v-else-if="!templates.length" class="m-0 text-sm text-fg-muted">还没有模板，右侧编辑后点「保存模板」创建第一套。</p>
        <div
          v-for="tpl in templates" :key="tpl.id"
          class="cursor-pointer rounded-ds-md border border-solid p-3"
          :class="selectedId === tpl.id ? 'border-accent bg-surface-secondary' : 'border-border'"
          @click="select(tpl)"
        >
          <div class="flex items-center justify-between gap-2">
            <strong class="truncate text-sm text-fg">{{ tpl.name }}</strong>
            <span v-if="tpl.isDefault" class="shrink-0 rounded bg-success-subtle px-1.5 py-0.5 text-xs text-success">打印中</span>
          </div>
          <button type="button" class="mt-1 border-none bg-transparent p-0 text-xs text-danger" @click.stop="void remove(tpl)">删除</button>
        </div>
        <p v-if="error" class="m-0 text-sm text-danger">{{ error }}</p>
      </aside>

      <!-- 右侧编辑区 -->
      <section class="flex min-w-0 flex-1 flex-col gap-3">
        <div class="flex items-center gap-3 rounded-ds-lg border border-border bg-surface px-4 py-3">
          <label class="flex items-center gap-2 text-sm text-fg">模板名称
            <input v-model="draftName" class="rounded-ds-md border border-solid border-border bg-surface px-2 py-1.5 text-sm text-fg" placeholder="如：结账小票" />
          </label>
          <label class="flex items-center gap-2 text-sm text-fg">
            <input v-model="draftDefault" type="checkbox" /> 设为打印模板
          </label>
          <span class="text-xs text-fg-muted">{{ saving ? '保存中…' : '编辑后点画布左下角「保存模板」' }}</span>
        </div>
        <ReceiptTemplateEditor
          :key="selectedId || 'new'"
          :template="selected()?.content ?? ''"
          @save="(content: string) => void save(content)"
        />
      </section>
    </div>
  </DsDrawer>
</template>
