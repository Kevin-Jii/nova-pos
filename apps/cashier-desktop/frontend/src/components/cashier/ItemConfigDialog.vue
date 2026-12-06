<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Minus, Plus } from '@lucide/vue'
import { DsButton } from '@/design-system/components'
import { money } from '@/lib/money'
import { selectionError, skuForSpecValues } from '@/lib/menuSelection'
import type { ItemSelection, MenuProduct, SaleProduct } from '@/types/desktop'

const props = defineProps<{ product: SaleProduct | null }>()
const open = defineModel<boolean>('open', { default: false })
const emit = defineEmits<{ confirm: [selection: ItemSelection] }>()

const skuId = ref('')
const specValues = ref<Record<string, string>>({})
const modifierQty = ref<Record<string, number>>({})
const comboQty = ref<Record<string, number>>({})

const menuProduct = computed(() => props.product?.menuProduct)
const available = computed(() => (menuProduct.value?.skus ?? []).filter((sku) => sku.available))
const useSpecs = computed(() => (menuProduct.value?.specGroups ?? []).some((group) => (group.values ?? []).length > 0))

watch(() => [open.value, props.product?.id] as const, () => {
  if (!open.value || !menuProduct.value) return
  const product = menuProduct.value
  const initial = available.value.find((sku) => sku.isDefault) ?? available.value[0]
  skuId.value = initial?.id ?? ''
  const nextSpecs: Record<string, string> = {}
  for (const group of product.specGroups ?? []) {
    const matched = (group.values ?? []).find((value) => (initial?.specValueIds ?? []).includes(value.id))
    if (matched) nextSpecs[group.id] = matched.id
  }
  specValues.value = nextSpecs
  modifierQty.value = {}
  const nextCombo: Record<string, number> = {}
  for (const group of product.combo?.groups ?? []) {
    for (const option of group.options ?? []) {
      if (option.available && option.isDefault) nextCombo[`${group.id}\0${option.id}`] = 1
    }
  }
  comboQty.value = nextCombo
}, { immediate: true })

const selection = computed<ItemSelection>(() => ({
  skuId: skuId.value,
  modifiers: Object.entries(modifierQty.value).flatMap(([key, quantity]) => {
    if (quantity < 1) return []
    const [groupId, modifierId] = key.split('\0')
    return [{ groupId, modifierId, quantity }]
  }),
  combo: Object.entries(comboQty.value).flatMap(([key, quantity]) => {
    if (quantity < 1) return []
    const [groupId, optionId] = key.split('\0')
    return [{ groupId, optionId, quantity }]
  }),
}))
const errorText = computed(() => menuProduct.value ? selectionError(menuProduct.value, selection.value) : '请选择商品')
const selectedSku = computed(() => available.value.find((sku) => sku.id === skuId.value) ?? null)

/** 返回 SKU 的数量展示，如「80克」，与商品单位组合。 */
function quantityLabel(sku: { name?: string; quantityValue?: number | null; unitName?: string }) {
  if (sku.quantityValue == null) return ''
  const unit = sku.unitName || menuProduct.value?.unitName || ''
  const qty = String(Math.round(sku.quantityValue * 1000) / 1000)
  const text = unit ? `${unit} * ${qty}` : qty
  // 规格名本身已是「单位 * 数量」时不重复展示。
  return text === sku.name ? '' : text
}
/** 选择一个规格值，并匹配对应的可售 SKU。 */
function chooseSpec(product: MenuProduct, groupId: string, valueId: string) {
  specValues.value = { ...specValues.value, [groupId]: valueId }
  const sku = skuForSpecValues(product, Object.values(specValues.value))
  skuId.value = sku?.id ?? ''
}

/** 调整加料数量，不允许超过分组上限。 */
function setModifier(groupId: string, modifierId: string, quantity: number, allowRepeat: boolean, maxSelect: number) {
  const key = `${groupId}\0${modifierId}`
  const next = { ...modifierQty.value }
  const others = Object.entries(next).reduce((total, [entryKey, entryQty]) => entryKey.startsWith(`${groupId}\0`) && entryKey !== key ? total + entryQty : total, 0)
  const capped = Math.max(0, Math.min(quantity, maxSelect - others))
  if (!allowRepeat) next[key] = capped > 0 ? 1 : 0
  else next[key] = capped
  if (!next[key]) delete next[key]
  modifierQty.value = next
}

/** 调整套餐选项数量，不允许超过分组上限。 */
function setCombo(groupId: string, optionId: string, quantity: number, maxSelect: number) {
  const key = `${groupId}\0${optionId}`
  const next = { ...comboQty.value }
  const others = Object.entries(next).reduce((total, [entryKey, entryQty]) => entryKey.startsWith(`${groupId}\0`) && entryKey !== key ? total + entryQty : total, 0)
  const capped = Math.max(0, Math.min(quantity, maxSelect - others))
  next[key] = capped
  if (!next[key]) delete next[key]
  comboQty.value = next
}

/** 确认当前选择并交给收银台加入点单。 */
function confirm() {
  if (errorText.value) return
  emit('confirm', selection.value)
  open.value = false
}
</script>

<template>
  <Dialog :open="open" @update:open="open = $event">
    <DialogContent v-if="product && menuProduct" class="max-h-[90vh] overflow-y-auto sm:max-w-lg">
      <DialogHeader>
        <DialogTitle>{{ product.name }}</DialogTitle>
        <DialogDescription>选择规格、加料或套餐。成交价由服务端按已发布菜单计算，这里只提交选择。</DialogDescription>
      </DialogHeader>

      <div class="grid gap-5">
        <section v-if="useSpecs" class="grid gap-3">
          <div v-for="group in menuProduct.specGroups" :key="group.id" class="grid gap-2">
            <h3 class="m-0 text-sm font-semibold text-fg">{{ group.name }}</h3>
            <div class="flex flex-wrap gap-2">
              <DsButton
                v-for="value in group.values"
                :key="value.id"
                type="button"
                :variant="specValues[group.id] === value.id ? 'primary' : 'secondary'"
                @click="chooseSpec(menuProduct, group.id, value.id)"
              >{{ value.name }}</DsButton>
            </div>
          </div>
        </section>
        <section v-else-if="available.length > 1" class="grid gap-2">
          <h3 class="m-0 text-sm font-semibold text-fg">规格</h3>
          <div class="flex flex-wrap gap-2">
            <DsButton v-for="sku in available" :key="sku.id" type="button" :variant="skuId === sku.id ? 'primary' : 'secondary'" @click="skuId = sku.id">
              {{ sku.name }}<template v-if="quantityLabel(sku)"> · {{ quantityLabel(sku) }}</template> · {{ money(sku.finalPriceAmount) }}
            </DsButton>
          </div>
        </section>

        <section v-for="group in menuProduct.modifierGroups" :key="group.id" class="grid gap-2">
          <div class="flex items-baseline justify-between gap-3">
            <h3 class="m-0 text-sm font-semibold text-fg">{{ group.name }}</h3>
            <span class="text-xs text-fg-muted">{{ group.minSelect > 0 ? '必选' : '可选' }} {{ group.minSelect }}–{{ group.maxSelect }}</span>
          </div>
          <div v-for="modifier in group.modifiers ?? []" :key="modifier.id" class="flex items-center justify-between gap-3 rounded-ds-md border border-border px-3 py-2">
            <div>
              <strong class="text-sm text-fg">{{ modifier.name }}</strong>
              <p v-if="modifier.priceAmount" class="m-0 text-xs text-fg-muted">加价 {{ money(modifier.priceAmount) }}</p>
            </div>
            <div class="flex items-center gap-1">
              <DsButton variant="secondary" class="h-7 w-7 p-0" type="button" @click="setModifier(group.id, modifier.id, (modifierQty[`${group.id}\0${modifier.id}`] ?? 0) - 1, Boolean(group.allowRepeat), group.maxSelect)"><Minus :size="14" /></DsButton>
              <b class="w-5 text-center text-sm tabular-nums">{{ modifierQty[`${group.id}\0${modifier.id}`] ?? 0 }}</b>
              <DsButton variant="secondary" class="h-7 w-7 p-0" type="button" @click="setModifier(group.id, modifier.id, (modifierQty[`${group.id}\0${modifier.id}`] ?? 0) + 1, Boolean(group.allowRepeat), group.maxSelect)"><Plus :size="14" /></DsButton>
            </div>
          </div>
        </section>

        <section v-if="menuProduct.combo?.items?.length" class="grid gap-2">
          <h3 class="m-0 text-sm font-semibold text-fg">套餐内容（固定打包）</h3>
          <div v-for="item in menuProduct.combo.items" :key="item.id" class="flex items-center justify-between gap-3 rounded-ds-md border border-border px-3 py-2" :class="item.available ? '' : 'opacity-50'">
            <div>
              <strong class="text-sm text-fg">{{ item.productName || item.name }}</strong>
              <p class="m-0 text-xs text-fg-muted">{{ item.name }}<template v-if="item.unitName"> · {{ item.unitName }}</template></p>
            </div>
            <span class="text-sm tabular-nums text-fg-secondary">×{{ item.quantity }}{{ item.available ? '' : ' · 不可售' }}</span>
          </div>
        </section>

        <section v-for="group in menuProduct.combo?.groups ?? []" :key="group.id" class="grid gap-2">
          <div class="flex items-baseline justify-between gap-3">
            <h3 class="m-0 text-sm font-semibold text-fg">{{ group.name }}</h3>
            <span class="text-xs text-fg-muted">套餐 {{ group.minSelect }}–{{ group.maxSelect }}</span>
          </div>
          <div v-for="option in group.options" :key="option.id" class="flex items-center justify-between gap-3 rounded-ds-md border border-border px-3 py-2" :class="option.available ? '' : 'opacity-50'">
            <div>
              <strong class="text-sm text-fg">{{ option.name }}</strong>
              <p class="m-0 text-xs text-fg-muted">{{ option.available ? (option.priceDeltaAmount ? `加价 ${money(option.priceDeltaAmount)}` : '不加价') : '不可售' }}</p>
            </div>
            <div class="flex items-center gap-1">
              <DsButton variant="secondary" class="h-7 w-7 p-0" type="button" :disabled="!option.available" @click="setCombo(group.id, option.id, (comboQty[`${group.id}\0${option.id}`] ?? 0) - 1, group.maxSelect)"><Minus :size="14" /></DsButton>
              <b class="w-5 text-center text-sm tabular-nums">{{ comboQty[`${group.id}\0${option.id}`] ?? 0 }}</b>
              <DsButton variant="secondary" class="h-7 w-7 p-0" type="button" :disabled="!option.available" @click="setCombo(group.id, option.id, (comboQty[`${group.id}\0${option.id}`] ?? 0) + 1, group.maxSelect)"><Plus :size="14" /></DsButton>
            </div>
          </div>
        </section>

        <p v-if="selectedSku" class="m-0 text-sm text-fg-secondary">菜单基础价 {{ money(selectedSku.finalPriceAmount) }}，加入后以服务端试算为准。</p>
        <p v-if="errorText" class="m-0 text-sm text-danger">{{ errorText }}</p>
      </div>

      <DialogFooter class="mt-2">
        <DsButton variant="secondary" type="button" @click="open = false">取消</DsButton>
        <DsButton type="button" :disabled="Boolean(errorText)" @click="confirm">加入点单</DsButton>
      </DialogFooter>
    </DialogContent>
  </Dialog>
</template>
