<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { AlertTriangle, LoaderCircle, Package, Plus, RefreshCw, Search } from '@lucide/vue'
import { desktop } from '../api/desktop'
import type {
  CatalogCategoryDTO, CatalogComboDTO, CatalogListInput, CatalogModifierGroupDTO,
  CatalogProductDetailDTO, CatalogProductListItemDTO, CatalogSKUDTO, CatalogSpecGroupDTO,
  DraftMenuDTO, MenuPublicationSummaryDTO,
} from '../types/desktop'

const props = defineProps<{
  permissions: string[]
  storeName?: string
}>()
const emit = defineEmits<{ (event: 'catalog-changed'): void }>()

type Tab = 'products' | 'specs' | 'modifiers' | 'combos' | 'menu'
const tab = ref<Tab>('products')
const loading = ref(false)
const saving = ref(false)
const error = ref('')
const notice = ref('')
const keyword = ref('')
const statusFilter = ref(0)
const categoryFilter = ref('')
const page = ref(1)
const pageSize = 20

const categories = ref<CatalogCategoryDTO[]>([])
const products = ref<CatalogProductListItemDTO[]>([])
const productTotal = ref(0)
const specGroups = ref<CatalogSpecGroupDTO[]>([])
const modifierGroups = ref<CatalogModifierGroupDTO[]>([])
const combos = ref<CatalogComboDTO[]>([])
const comboTotal = ref(0)
const draft = ref<DraftMenuDTO | null>(null)
const publications = ref<MenuPublicationSummaryDTO[]>([])
const publicationTotal = ref(0)
const publicationPage = ref(1)
const historical = ref<{ version: number; snapshot: unknown } | null>(null)
const bindProduct = ref<CatalogProductDetailDTO | null>(null)

const dialog = ref<'category' | 'product' | 'sku' | 'override' | 'spec' | 'specValue' | 'modifierGroup' | 'modifier' | 'combo' | 'comboGroup' | 'comboOption' | 'bind' | null>(null)
const editingId = ref('')
const productForm = reactive({ categoryId: '', code: '', name: '', description: '', productType: 'standard', sortOrder: '0' })
const categoryForm = reactive({ parentId: '', code: '', name: '', description: '', sortOrder: '0' })
const skuForm = reactive({ productId: '', code: '', name: '', barcode: '', price: '', cost: '', isDefault: false, sortOrder: '0' })
const overrideForm = reactive({ skuId: '', price: '', inheritPrice: true })
const specForm = reactive({ code: '', name: '', selectionMode: 'single', minSelect: '1', maxSelect: '1', sortOrder: '0' })
const specValueForm = reactive({ specGroupId: '', code: '', name: '', sortOrder: '0' })
const modifierGroupForm = reactive({ code: '', name: '', minSelect: '0', maxSelect: '1', allowRepeat: false, sortOrder: '0' })
const modifierForm = reactive({ modifierGroupId: '', code: '', name: '', price: '0.00', sortOrder: '0' })
const comboForm = reactive({ productId: '', code: '', name: '' })
const comboGroupForm = reactive({ comboId: '', name: '', minSelect: '1', maxSelect: '1', sortOrder: '0' })
const comboOptionForm = reactive({ groupId: '', skuId: '', priceDelta: '0.00', isDefault: false, sortOrder: '0' })

const can = (permission: string) => props.permissions.includes(permission)
const canWrite = computed(() => can('catalog.write'))
const canPublish = computed(() => can('catalog.publish'))
const productPages = computed(() => Math.max(1, Math.ceil(productTotal.value / pageSize) || 1))
const comboPages = computed(() => Math.max(1, Math.ceil(comboTotal.value / pageSize) || 1))
const publicationPages = computed(() => Math.max(1, Math.ceil(publicationTotal.value / pageSize) || 1))
const draftCategories = computed(() => {
  const categories = (draft.value?.categories ?? []) as Array<Record<string, any>>
  return Array.isArray(categories) ? categories : []
})

function messageOf(value: unknown) {
  return value instanceof Error ? value.message : typeof value === 'string' ? value : '操作失败，请稍后重试。'
}
function money(cents: number | undefined | null) {
  return `¥${((cents ?? 0) / 100).toFixed(2)}`
}
function parseYuan(value: string): number | null {
  const normalized = value.trim()
  if (!normalized) return null
  const match = normalized.match(/^(\d+)(?:\.(\d{0,2}))?$/)
  if (!match) return null
  const [, yuan, fraction = ''] = match
  const cents = Number(yuan) * 100 + Number(fraction.padEnd(2, '0'))
  return Number.isSafeInteger(cents) ? cents : null
}
function fenToYuan(value?: number | null) {
  return ((value ?? 0) / 100).toFixed(2)
}
function statusLabel(status: number) {
  return status === 1 ? '启用中' : '已停用'
}
function typeLabel(type: string) {
  return type === 'combo' ? '套餐' : '普通商品'
}
function formatTime(value?: string) {
  if (!value) return '—'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? '—' : date.toLocaleString('zh-CN', { hour12: false })
}
function skuAvailable(sku: CatalogSKUDTO) {
  if (sku.storeOverride?.isAvailable === false) return false
  if (sku.storeOverride?.isAvailable === true) return true
  return sku.status === 1
}
function skuFinalPrice(sku: CatalogSKUDTO) {
  return sku.storeOverride?.priceAmount ?? sku.priceAmount
}
function listInput(extra: Partial<CatalogListInput> = {}): CatalogListInput {
  return { keyword: keyword.value, status: statusFilter.value, page: page.value, pageSize, ...extra }
}
function categoryName(id: string) {
  return categories.value.find((item) => item.id === id)?.name || '未分类'
}

async function loadCategories() {
  const result = await desktop.listCatalogCategories({ keyword: '', status: 0, page: 1, pageSize: 100 })
  categories.value = result.items ?? []
}
async function loadProducts() {
  const result = await desktop.listCatalogProducts(listInput({ categoryId: categoryFilter.value || undefined, page: page.value }))
  products.value = result.items ?? []
  productTotal.value = result.total
  page.value = result.page || 1
}
async function loadSpecs() {
  const result = await desktop.listCatalogSpecGroups(listInput({ page: 1, pageSize: 100 }))
  specGroups.value = result.items ?? []
}
async function loadModifiers() {
  const result = await desktop.listCatalogModifierGroups(listInput({ page: 1, pageSize: 100 }))
  modifierGroups.value = result.items ?? []
}
async function loadCombos() {
  const result = await desktop.listCatalogCombos(listInput({ page: page.value }))
  combos.value = result.items ?? []
  comboTotal.value = result.total
}
async function loadMenu() {
  draft.value = await desktop.getDraftMenu()
  const result = await desktop.listMenuPublications(publicationPage.value, pageSize)
  publications.value = result.items ?? []
  publicationTotal.value = result.total
}

async function load() {
  loading.value = true
  error.value = ''
  try {
    if (tab.value === 'products') {
      await Promise.all([loadCategories(), loadProducts()])
    } else if (tab.value === 'specs') {
      await loadSpecs()
    } else if (tab.value === 'modifiers') {
      await loadModifiers()
    } else if (tab.value === 'combos') {
      await Promise.all([loadCombos(), loadProducts().catch(() => undefined), loadCategories().catch(() => undefined)])
    } else {
      await loadMenu()
    }
  } catch (err) {
    error.value = messageOf(err)
  } finally {
    loading.value = false
  }
}

watch([tab, statusFilter, categoryFilter], () => {
  page.value = 1
  void load()
})
onMounted(() => { void load() })


async function loadProductOptions() {
  const result = await desktop.listCatalogProducts({ keyword: '', status: 1, page: 1, pageSize: 100 })
  if (result.items?.length) products.value = result.items
}
async function openBind(productId: string) {
  error.value = ''
  try {
    await Promise.all([loadSpecs(), loadModifiers()])
    bindProduct.value = await desktop.getCatalogProductDetail(productId)
    dialog.value = 'bind'
  } catch (err) {
    error.value = messageOf(err)
  }
}
async function bindSpec(groupId: string) {
  if (!bindProduct.value) return
  saving.value = true
  error.value = ''
  try {
    await desktop.bindProductSpecGroup(bindProduct.value.id, groupId, 0)
    bindProduct.value = await desktop.getCatalogProductDetail(bindProduct.value.id)
    notice.value = '规格组已绑定到商品'
  } catch (err) {
    error.value = messageOf(err)
  } finally {
    saving.value = false
  }
}
async function bindModifier(groupId: string) {
  if (!bindProduct.value) return
  saving.value = true
  error.value = ''
  try {
    await desktop.bindProductModifierGroup(bindProduct.value.id, groupId, undefined, undefined, 0)
    bindProduct.value = await desktop.getCatalogProductDetail(bindProduct.value.id)
    notice.value = '加料组已绑定到商品'
  } catch (err) {
    error.value = messageOf(err)
  } finally {
    saving.value = false
  }
}

function openCategory(item?: CatalogCategoryDTO) {
  editingId.value = item?.id || ''
  categoryForm.parentId = item?.parentId || ''
  categoryForm.code = item?.code || ''
  categoryForm.name = item?.name || ''
  categoryForm.description = item?.description || ''
  categoryForm.sortOrder = String(item?.sortOrder ?? 0)
  dialog.value = 'category'
}
function openProduct(item?: CatalogProductListItemDTO | CatalogProductDetailDTO) {
  editingId.value = item?.id || ''
  productForm.categoryId = item?.categoryId || categoryFilter.value || categories.value[0]?.id || ''
  productForm.code = item?.code || ''
  productForm.name = item?.name || ''
  productForm.description = item?.description || ''
  productForm.productType = item?.productType || 'standard'
  productForm.sortOrder = String(item?.sortOrder ?? 0)
  dialog.value = 'product'
}
function openSKU(productId: string, item?: CatalogSKUDTO) {
  editingId.value = item?.id || ''
  skuForm.productId = productId
  skuForm.code = item?.code || ''
  skuForm.name = item?.name || ''
  skuForm.barcode = item?.barcode || ''
  skuForm.price = fenToYuan(item?.priceAmount)
  skuForm.cost = item?.costAmount == null ? '' : fenToYuan(item.costAmount)
  skuForm.isDefault = item?.isDefault ?? false
  skuForm.sortOrder = String(item?.sortOrder ?? 0)
  dialog.value = 'sku'
}
function openOverride(sku: CatalogSKUDTO) {
  overrideForm.skuId = sku.id
  overrideForm.inheritPrice = sku.storeOverride?.priceAmount == null
  overrideForm.price = sku.storeOverride?.priceAmount == null ? fenToYuan(sku.priceAmount) : fenToYuan(sku.storeOverride.priceAmount)
  dialog.value = 'override'
}
function openSpec(item?: CatalogSpecGroupDTO) {
  editingId.value = item?.id || ''
  specForm.code = item?.code || ''
  specForm.name = item?.name || ''
  specForm.selectionMode = item?.selectionMode || 'single'
  specForm.minSelect = String(item?.minSelect ?? 1)
  specForm.maxSelect = String(item?.maxSelect ?? 1)
  specForm.sortOrder = String(item?.sortOrder ?? 0)
  dialog.value = 'spec'
}
function openSpecValue(groupId: string, item?: { id: string; code: string; name: string; sortOrder: number }) {
  editingId.value = item?.id || ''
  specValueForm.specGroupId = groupId
  specValueForm.code = item?.code || ''
  specValueForm.name = item?.name || ''
  specValueForm.sortOrder = String(item?.sortOrder ?? 0)
  dialog.value = 'specValue'
}
function openModifierGroup(item?: CatalogModifierGroupDTO) {
  editingId.value = item?.id || ''
  modifierGroupForm.code = item?.code || ''
  modifierGroupForm.name = item?.name || ''
  modifierGroupForm.minSelect = String(item?.minSelect ?? 0)
  modifierGroupForm.maxSelect = String(item?.maxSelect ?? 1)
  modifierGroupForm.allowRepeat = item?.allowRepeat ?? false
  modifierGroupForm.sortOrder = String(item?.sortOrder ?? 0)
  dialog.value = 'modifierGroup'
}
function openModifier(groupId: string, item?: { id: string; code: string; name: string; priceAmount: number; sortOrder: number }) {
  editingId.value = item?.id || ''
  modifierForm.modifierGroupId = groupId
  modifierForm.code = item?.code || ''
  modifierForm.name = item?.name || ''
  modifierForm.price = fenToYuan(item?.priceAmount)
  modifierForm.sortOrder = String(item?.sortOrder ?? 0)
  dialog.value = 'modifier'
}
function openCombo(item?: CatalogComboDTO) {
  void loadProductOptions()

  editingId.value = item?.id || ''
  comboForm.productId = item?.productId || ''
  comboForm.code = item?.code || ''
  comboForm.name = item?.name || ''
  dialog.value = 'combo'
}
function openComboGroup(comboId: string, item?: { id: string; name: string; minSelect: number; maxSelect: number; sortOrder: number }) {
  editingId.value = item?.id || ''
  comboGroupForm.comboId = comboId
  comboGroupForm.name = item?.name || ''
  comboGroupForm.minSelect = String(item?.minSelect ?? 1)
  comboGroupForm.maxSelect = String(item?.maxSelect ?? 1)
  comboGroupForm.sortOrder = String(item?.sortOrder ?? 0)
  dialog.value = 'comboGroup'
}
function openComboOption(groupId: string, item?: { id: string; skuId: string; priceDeltaAmount: number; isDefault: boolean; sortOrder: number }) {
  void loadProductOptions()

  editingId.value = item?.id || ''
  comboOptionForm.groupId = groupId
  comboOptionForm.skuId = item?.skuId || ''
  comboOptionForm.priceDelta = fenToYuan(item?.priceDeltaAmount)
  comboOptionForm.isDefault = item?.isDefault ?? false
  comboOptionForm.sortOrder = String(item?.sortOrder ?? 0)
  dialog.value = 'comboOption'
}

async function run(action: () => Promise<void>, success: string, changed = false) {
  saving.value = true
  error.value = ''
  notice.value = ''
  try {
    await action()
    dialog.value = null
    notice.value = success
    await load()
    if (changed) emit('catalog-changed')
  } catch (err) {
    error.value = messageOf(err)
  } finally {
    saving.value = false
  }
}

function saveCategory() {
  const sortOrder = Number(categoryForm.sortOrder || 0)
  const input = { parentId: categoryForm.parentId || undefined, code: categoryForm.code.trim(), name: categoryForm.name.trim(), description: categoryForm.description, sortOrder }
  return run(async () => {
    if (editingId.value) await desktop.updateCatalogCategory(editingId.value, input)
    else await desktop.createCatalogCategory(input)
  }, editingId.value ? '分类已更新' : '分类已创建')
}
function saveProduct() {
  const input = { categoryId: productForm.categoryId, code: productForm.code.trim(), name: productForm.name.trim(), description: productForm.description, productType: productForm.productType, sortOrder: Number(productForm.sortOrder || 0) }
  return run(async () => {
    if (editingId.value) await desktop.updateCatalogProduct(editingId.value, input)
    else await desktop.createCatalogProduct(input)
  }, editingId.value ? '商品已更新' : '商品已创建')
}
function saveSKU() {
  const priceAmount = parseYuan(skuForm.price)
  const costAmount = skuForm.cost.trim() === '' ? null : parseYuan(skuForm.cost)
  if (priceAmount == null || (skuForm.cost.trim() !== '' && costAmount == null)) {
    error.value = '请输入有效的金额，最多两位小数'
    return
  }
  const input = { productId: skuForm.productId, code: skuForm.code.trim(), name: skuForm.name.trim(), barcode: skuForm.barcode.trim(), priceAmount, costAmount, isDefault: skuForm.isDefault, sortOrder: Number(skuForm.sortOrder || 0) }
  return run(async () => {
    if (editingId.value) await desktop.updateCatalogSKU(editingId.value, input)
    else await desktop.createCatalogSKU(input)
  }, editingId.value ? 'SKU 已更新' : 'SKU 已创建')
}
function saveOverride() {
  let priceAmount: number | null | undefined
  if (!overrideForm.inheritPrice) {
    priceAmount = parseYuan(overrideForm.price)
    if (priceAmount == null) {
      error.value = '请输入有效的门店售价'
      return
    }
  } else {
    priceAmount = null
  }
  return run(async () => {
    await desktop.putStoreSKUOverride(overrideForm.skuId, { priceAmount })
  }, '门店售价已保存', true)
}
function saveSpec() {
  const input = { code: specForm.code.trim(), name: specForm.name.trim(), selectionMode: specForm.selectionMode, minSelect: Number(specForm.minSelect || 0), maxSelect: Number(specForm.maxSelect || 0), sortOrder: Number(specForm.sortOrder || 0) }
  return run(async () => {
    if (editingId.value) await desktop.updateCatalogSpecGroup(editingId.value, input)
    else await desktop.createCatalogSpecGroup(input)
  }, '规格组已保存')
}
function saveSpecValue() {
  const input = { specGroupId: specValueForm.specGroupId, code: specValueForm.code.trim(), name: specValueForm.name.trim(), sortOrder: Number(specValueForm.sortOrder || 0) }
  return run(async () => {
    if (editingId.value) await desktop.updateCatalogSpecValue(editingId.value, input)
    else await desktop.createCatalogSpecValue(input)
  }, '规格值已保存')
}
function saveModifierGroup() {
  const input = { code: modifierGroupForm.code.trim(), name: modifierGroupForm.name.trim(), minSelect: Number(modifierGroupForm.minSelect || 0), maxSelect: Number(modifierGroupForm.maxSelect || 0), allowRepeat: modifierGroupForm.allowRepeat, sortOrder: Number(modifierGroupForm.sortOrder || 0) }
  return run(async () => {
    if (editingId.value) await desktop.updateCatalogModifierGroup(editingId.value, input)
    else await desktop.createCatalogModifierGroup(input)
  }, '加料组已保存')
}
function saveModifier() {
  const priceAmount = parseYuan(modifierForm.price)
  if (priceAmount == null) {
    error.value = '请输入有效的加价金额'
    return
  }
  const input = { modifierGroupId: modifierForm.modifierGroupId, code: modifierForm.code.trim(), name: modifierForm.name.trim(), priceAmount, sortOrder: Number(modifierForm.sortOrder || 0) }
  return run(async () => {
    if (editingId.value) await desktop.updateCatalogModifier(editingId.value, input)
    else await desktop.createCatalogModifier(input)
  }, '加料项已保存')
}
function saveCombo() {
  const input = { productId: comboForm.productId, code: comboForm.code.trim(), name: comboForm.name.trim() }
  return run(async () => {
    if (editingId.value) await desktop.updateCatalogCombo(editingId.value, input)
    else await desktop.createCatalogCombo(input)
  }, '套餐已保存')
}
function saveComboGroup() {
  const input = { name: comboGroupForm.name.trim(), minSelect: Number(comboGroupForm.minSelect || 0), maxSelect: Number(comboGroupForm.maxSelect || 0), sortOrder: Number(comboGroupForm.sortOrder || 0) }
  return run(async () => {
    if (editingId.value) await desktop.updateCatalogComboGroup(editingId.value, input)
    else await desktop.createCatalogComboGroup(comboGroupForm.comboId, input)
  }, '套餐分组已保存')
}
function saveComboOption() {
  const priceDeltaAmount = parseYuan(comboOptionForm.priceDelta)
  if (priceDeltaAmount == null) {
    error.value = '请输入有效的加价金额'
    return
  }
  const input = { skuId: comboOptionForm.skuId, priceDeltaAmount, isDefault: comboOptionForm.isDefault, sortOrder: Number(comboOptionForm.sortOrder || 0) }
  return run(async () => {
    if (editingId.value) await desktop.updateCatalogComboOption(editingId.value, input)
    else await desktop.createCatalogComboOption(comboOptionForm.groupId, input)
  }, '套餐选项已保存')
}

function toggleStatus(kind: 'category' | 'product' | 'sku' | 'spec' | 'specValue' | 'modifierGroup' | 'modifier' | 'combo' | 'comboOption', id: string, status: number) {
  const next = status === 1 ? 2 : 1
  const label = next === 2 ? '已停用' : '已启用'
  const actions: Record<typeof kind, (id: string, status: number) => Promise<unknown>> = {
    category: desktop.setCatalogCategoryStatus,
    product: desktop.setCatalogProductStatus,
    sku: desktop.setCatalogSKUStatus,
    spec: desktop.setCatalogSpecGroupStatus,
    specValue: desktop.setCatalogSpecValueStatus,
    modifierGroup: desktop.setCatalogModifierGroupStatus,
    modifier: desktop.setCatalogModifierStatus,
    combo: desktop.setCatalogComboStatus,
    comboOption: desktop.setCatalogComboOptionStatus,
  }
  return run(async () => { await actions[kind](id, next) }, label)
}
function soldOut(sku: CatalogSKUDTO, available: boolean) {
  return run(async () => {
    if (available) await desktop.restoreStoreSKUAvailability(sku.id)
    else await desktop.markStoreSKUSoldOut(sku.id)
  }, available ? '已恢复可售，收银台将立即生效' : '已临时沽清，收银台将立即生效', true)
}
function publish() {
  return run(async () => {
    const result = await desktop.publishMenu()
    notice.value = `菜单已发布为第 ${result.version} 版`
  }, '菜单发布成功', true)
}
async function viewVersion(version: number) {
  error.value = ''
  try {
    const result = await desktop.getPublishedMenuVersion(version)
    historical.value = { version, snapshot: result.snapshot }
  } catch (err) {
    error.value = messageOf(err)
  }
}
</script>

<template>
  <section class="admin-page catalog-page">
    <header class="admin-heading">
      <div>
        <div class="eyebrow">{{ storeName || '当前门店' }}</div>
        <h1>商品</h1>
      </div>
      <div class="heading-actions">
        <button class="admin-secondary" :disabled="loading || saving" @click="load"><RefreshCw :size="16" />刷新</button>
        <button v-if="tab==='products' && canWrite" class="admin-primary" :disabled="saving || !categories.length" @click="openProduct()"><Plus :size="16" />新建商品</button>
        <button v-if="tab==='specs' && canWrite" class="admin-primary" :disabled="saving" @click="openSpec()"><Plus :size="16" />新建规格组</button>
        <button v-if="tab==='modifiers' && canWrite" class="admin-primary" :disabled="saving" @click="openModifierGroup()"><Plus :size="16" />新建加料组</button>
        <button v-if="tab==='combos' && canWrite" class="admin-primary" :disabled="saving" @click="openCombo()"><Plus :size="16" />新建套餐</button>
        <button v-if="tab==='menu' && canPublish" class="admin-primary" :disabled="saving" @click="publish">发布菜单</button>
      </div>
    </header>

    <div class="admin-tabs">
      <button :class="{ active: tab==='products' }" @click="tab='products'">商品</button>
      <button :class="{ active: tab==='specs' }" @click="tab='specs'">规格</button>
      <button :class="{ active: tab==='modifiers' }" @click="tab='modifiers'">加料</button>
      <button :class="{ active: tab==='combos' }" @click="tab='combos'">套餐</button>
      <button :class="{ active: tab==='menu' }" @click="tab='menu'">菜单发布</button>
    </div>

    <div v-if="notice" class="admin-notice">{{ notice }}</div>
    <div v-if="error" class="error-box"><AlertTriangle :size="17" />{{ error }}</div>
    <p v-if="!canWrite" class="muted">当前账号可以查看商品目录。新建、编辑、停用、门店覆盖和沽清需要商品维护权限。</p>
    <p v-else-if="tab==='menu' && !canPublish" class="muted">预览草稿和查看版本不需要发布权限。发布菜单需要 catalog.publish。</p>

    <div v-if="tab!=='menu'" class="admin-toolbar catalog-toolbar">
      <div class="search-box"><Search :size="18" /><input v-model="keyword" :placeholder="tab==='products' ? '搜索名称、编码或条码' : '搜索名称或编码'" @keydown.enter.prevent="page=1; load()"></div>
      <select v-if="tab==='products'" v-model="categoryFilter">
        <option value="">全部分类</option>
        <option v-for="item in categories" :key="item.id" :value="item.id">{{ item.name }}</option>
      </select>
      <select v-model.number="statusFilter">
        <option :value="0">全部状态</option>
        <option :value="1">已启用</option>
        <option :value="2">已停用</option>
      </select>
    </div>

    <div v-if="tab==='products'" class="category-board">
      <div class="admin-table-wrap">
        <header class="subhead">
          <h2>分类</h2>
          <button v-if="canWrite" class="admin-secondary" :disabled="saving" @click="openCategory()"><Plus :size="16" />新建分类</button>
        </header>
        <table class="admin-table">
          <thead><tr><th>分类</th><th>编码</th><th>状态</th><th v-if="canWrite">操作</th></tr></thead>
          <tbody>
            <tr v-for="item in categories" :key="item.id">
              <td><strong>{{ item.name }}</strong></td>
              <td>{{ item.code }}</td>
              <td><span class="status-pill" :class="{ off: item.status!==1 }">{{ statusLabel(item.status) }}</span></td>
              <td v-if="canWrite"><div class="row-actions"><button class="admin-secondary" @click="openCategory(item)">编辑</button><button class="admin-secondary" @click="toggleStatus('category', item.id, item.status)">{{ item.status===1 ? '停用' : '启用' }}</button></div></td>
            </tr>
          </tbody>
        </table>
        <div v-if="!categories.length && !loading" class="admin-empty">
          <template v-if="canWrite">
            <span>还没有分类，先创建一个分类再添加商品。</span>
            <button class="admin-primary" :disabled="saving" @click="openCategory()"><Plus :size="16" />新建分类</button>
          </template>
          <span v-else>还没有分类。当前账号没有商品维护权限，请使用店长或管理员账号添加。</span>
        </div>
      </div>
    <div class="admin-table-wrap">
      <table class="admin-table">
        <thead><tr><th>商品</th><th>分类</th><th>类型</th><th>SKU / 售价</th><th>状态</th><th v-if="canWrite">操作</th></tr></thead>
        <tbody>
          <tr v-for="product in products" :key="product.id">
            <td>
              <div class="user-cell">
                <span><Package :size="16" /></span>
                <div><strong>{{ product.name }}</strong><small>{{ product.code }}</small></div>
              </div>
            </td>
            <td>{{ categoryName(product.categoryId) }}</td>
            <td>{{ typeLabel(product.productType) }}</td>
            <td>
              <div v-if="product.skus?.length" class="sku-list">
                <div v-for="sku in product.skus" :key="sku.id" class="sku-row">
                  <div>
                    <strong>{{ sku.name }}</strong>
                    <small>{{ sku.code }}<template v-if="sku.barcode"> · {{ sku.barcode }}</template></small>
                  </div>
                  <span>{{ money(skuFinalPrice(sku)) }}</span>
                  <span class="status-pill" :class="{ off: !skuAvailable(sku) }">{{ skuAvailable(sku) ? '可售' : '沽清' }}</span>
                  <div v-if="canWrite" class="row-actions">
                    <button class="admin-secondary" @click="openSKU(product.id, sku)">编辑</button>
                    <button class="admin-secondary" @click="openOverride(sku)">门店价</button>
                    <button class="admin-secondary" @click="soldOut(sku, !skuAvailable(sku))">{{ skuAvailable(sku) ? '沽清' : '恢复可售' }}</button>
                    <button class="admin-secondary" @click="toggleStatus('sku', sku.id, sku.status)">{{ sku.status===1 ? '停用' : '启用' }}</button>
                  </div>
                </div>
              </div>
              <span v-else class="muted">尚未添加 SKU</span>
            </td>
            <td><span class="status-pill" :class="{ off: product.status!==1 }">{{ statusLabel(product.status) }}</span></td>
            <td v-if="canWrite">
              <div class="row-actions">
                <button class="admin-secondary" @click="openProduct(product)">编辑</button>
                <button class="admin-secondary" @click="openSKU(product.id)">添加 SKU</button>
                <button class="admin-secondary" @click="openBind(product.id)">规格/加料</button>
                <button class="admin-secondary" @click="toggleStatus('product', product.id, product.status)">{{ product.status===1 ? '停用' : '启用' }}</button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
      <div v-if="loading && !products.length" class="admin-empty"><LoaderCircle class="spin" />正在载入商品…</div>
      <div v-else-if="!products.length" class="admin-empty"><Package :size="18" />还没有商品。先创建分类，再添加商品和 SKU。</div>
      <footer v-if="productTotal" class="pagination"><span>共 {{ productTotal }} 个商品 · 第 {{ page }}/{{ productPages }} 页</span><div><button :disabled="loading||page<=1" @click="page--; load()">上一页</button><button :disabled="loading||page>=productPages" @click="page++; load()">下一页</button></div></footer>
    </div>
    </div>

    <div v-else-if="tab==='specs'" class="admin-table-wrap">
      <table class="admin-table">
        <thead><tr><th>规格组</th><th>选择方式</th><th>规格值</th><th>状态</th><th v-if="canWrite">操作</th></tr></thead>
        <tbody>
          <tr v-for="group in specGroups" :key="group.id">
            <td><strong>{{ group.name }}</strong><div class="muted">{{ group.code }}</div></td>
            <td>{{ group.selectionMode === 'multiple' ? '多选' : '单选' }} · {{ group.minSelect }}-{{ group.maxSelect }}</td>
            <td>
              <div class="tag-list">
                <span v-for="value in group.values || []" :key="value.id">{{ value.name }}<template v-if="value.status!==1">（停用）</template></span>
              </div>
              <button v-if="canWrite" class="admin-secondary" @click="openSpecValue(group.id)">添加规格值</button>
            </td>
            <td><span class="status-pill" :class="{ off: group.status!==1 }">{{ statusLabel(group.status) }}</span></td>
            <td v-if="canWrite"><div class="row-actions"><button class="admin-secondary" @click="openSpec(group)">编辑</button><button class="admin-secondary" @click="toggleStatus('spec', group.id, group.status)">{{ group.status===1 ? '停用' : '启用' }}</button></div></td>
          </tr>
        </tbody>
      </table>
      <div v-if="loading && !specGroups.length" class="admin-empty"><LoaderCircle class="spin" />正在载入规格…</div>
      <div v-else-if="!specGroups.length" class="admin-empty">还没有规格组。</div>
    </div>

    <div v-else-if="tab==='modifiers'" class="admin-table-wrap">
      <table class="admin-table">
        <thead><tr><th>加料组</th><th>可选范围</th><th>加料项</th><th>状态</th><th v-if="canWrite">操作</th></tr></thead>
        <tbody>
          <tr v-for="group in modifierGroups" :key="group.id">
            <td><strong>{{ group.name }}</strong><div class="muted">{{ group.code }}</div></td>
            <td>{{ group.minSelect }}-{{ group.maxSelect }}{{ group.allowRepeat ? ' · 可重复' : '' }}</td>
            <td>
              <div class="sku-list">
                <div v-for="item in group.modifiers || []" :key="item.id" class="sku-row">
                  <div><strong>{{ item.name }}</strong><small>{{ item.code }}</small></div>
                  <span>{{ money(item.priceAmount) }}</span>
                  <button v-if="canWrite" class="admin-secondary" @click="openModifier(group.id, item)">编辑</button>
                  <button v-if="canWrite" class="admin-secondary" @click="toggleStatus('modifier', item.id, item.status)">{{ item.status===1 ? '停用' : '启用' }}</button>
                </div>
              </div>
              <button v-if="canWrite" class="admin-secondary" @click="openModifier(group.id)">添加加料</button>
            </td>
            <td><span class="status-pill" :class="{ off: group.status!==1 }">{{ statusLabel(group.status) }}</span></td>
            <td v-if="canWrite"><div class="row-actions"><button class="admin-secondary" @click="openModifierGroup(group)">编辑</button><button class="admin-secondary" @click="toggleStatus('modifierGroup', group.id, group.status)">{{ group.status===1 ? '停用' : '启用' }}</button></div></td>
          </tr>
        </tbody>
      </table>
      <div v-if="loading && !modifierGroups.length" class="admin-empty"><LoaderCircle class="spin" />正在载入加料…</div>
      <div v-else-if="!modifierGroups.length" class="admin-empty">还没有加料组。</div>
    </div>

    <div v-else-if="tab==='combos'" class="admin-table-wrap">
      <table class="admin-table">
        <thead><tr><th>套餐</th><th>分组与选项</th><th>状态</th><th v-if="canWrite">操作</th></tr></thead>
        <tbody>
          <tr v-for="combo in combos" :key="combo.id">
            <td><strong>{{ combo.name }}</strong><div class="muted">{{ combo.code }}</div></td>
            <td>
              <div v-for="group in combo.groups || []" :key="group.id" class="combo-group">
                <strong>{{ group.name }}</strong><small> {{ group.minSelect }}-{{ group.maxSelect }}</small>
                <div class="tag-list">
                  <span v-for="option in group.options || []" :key="option.id">{{ option.skuId }} · {{ money(option.priceDeltaAmount) }}<template v-if="option.isDefault"> · 默认</template></span>
                </div>
                <button v-if="canWrite" class="admin-secondary" @click="openComboOption(group.id)">添加选项</button>
                <button v-if="canWrite" class="admin-secondary" @click="openComboGroup(combo.id, group)">编辑分组</button>
              </div>
              <button v-if="canWrite" class="admin-secondary" @click="openComboGroup(combo.id)">添加分组</button>
            </td>
            <td><span class="status-pill" :class="{ off: combo.status!==1 }">{{ statusLabel(combo.status) }}</span></td>
            <td v-if="canWrite"><div class="row-actions"><button class="admin-secondary" @click="openCombo(combo)">编辑</button><button class="admin-secondary" @click="toggleStatus('combo', combo.id, combo.status)">{{ combo.status===1 ? '停用' : '启用' }}</button></div></td>
          </tr>
        </tbody>
      </table>
      <div v-if="loading && !combos.length" class="admin-empty"><LoaderCircle class="spin" />正在载入套餐…</div>
      <div v-else-if="!combos.length" class="admin-empty">还没有套餐。请先创建类型为套餐的商品，再在这里关联分组和选项。</div>
      <footer v-if="comboTotal" class="pagination"><span>共 {{ comboTotal }} 个套餐 · 第 {{ page }}/{{ comboPages }} 页</span><div><button :disabled="loading||page<=1" @click="page--; load()">上一页</button><button :disabled="loading||page>=comboPages" @click="page++; load()">下一页</button></div></footer>
    </div>

    <div v-else class="menu-board">
      <section class="admin-table-wrap">
        <header class="subhead"><h2>草稿预览</h2><p class="muted">以下是当前草稿菜单，发布前不会出现在收银台。</p></header>
        <div v-if="loading && !draft" class="admin-empty"><LoaderCircle class="spin" />正在载入草稿…</div>
        <div v-else-if="!draftCategories.length" class="admin-empty">草稿中还没有可发布的分类或商品。</div>
        <div v-else class="draft-tree">
          <article v-for="category in draftCategories" :key="category.id">
            <strong>{{ category.name }}</strong>
            <div v-for="product in category.products || []" :key="product.id" class="draft-product">
              <div>{{ product.name }} · {{ typeLabel(product.productType || 'standard') }}</div>
              <div class="tag-list">
                <span v-for="sku in product.skus || []" :key="sku.id">{{ sku.name }} {{ money(sku.finalPriceAmount) }} · {{ sku.available ? '可售' : '沽清' }}</span>
              </div>
            </div>
          </article>
        </div>
      </section>
      <section class="admin-table-wrap">
        <header class="subhead"><h2>发布记录</h2></header>
        <table class="admin-table">
          <thead><tr><th>版本</th><th>发布时间</th><th>发布人</th><th>快照校验</th><th></th></tr></thead>
          <tbody>
            <tr v-for="item in publications" :key="item.id">
              <td>第 {{ item.version }} 版</td>
              <td>{{ formatTime(item.publishedAt) }}</td>
              <td>{{ item.publishedBy || item.platformPublishedBy || '—' }}</td>
              <td><small>{{ item.snapshotSha256 }}</small></td>
              <td><button class="admin-secondary" @click="viewVersion(item.version)">查看</button></td>
            </tr>
          </tbody>
        </table>
        <div v-if="!publications.length && !loading" class="admin-empty">还没有发布记录。</div>
        <footer v-if="publicationTotal" class="pagination"><span>共 {{ publicationTotal }} 个版本 · 第 {{ publicationPage }}/{{ publicationPages }} 页</span><div><button :disabled="loading||publicationPage<=1" @click="publicationPage--; load()">上一页</button><button :disabled="loading||publicationPage>=publicationPages" @click="publicationPage++; load()">下一页</button></div></footer>
      </section>
    </div>

    <div v-if="historical" class="modal-backdrop" @click.self="historical=null">
      <div class="modal catalog-modal">
        <button class="modal-close" type="button" @click="historical=null">×</button>
        <div class="eyebrow">历史菜单</div>
        <h2>第 {{ historical.version }} 版（只读）</h2>
        <p class="muted">这是发布时冻结的快照，不会叠加之后的临时沽清。</p>
        <pre class="snapshot-view">{{ JSON.stringify(historical.snapshot, null, 2) }}</pre>
      </div>
    </div>

    <div v-if="dialog==='bind' && bindProduct" class="modal-backdrop" @click.self="dialog=null">
      <div class="modal catalog-modal">
        <button class="modal-close" type="button" @click="dialog=null">×</button>
        <div class="eyebrow">商品维护</div>
        <h2>{{ bindProduct.name }} · 规格与加料</h2>
        <p class="muted">绑定后需要重新发布菜单，收银台才会看到最新规格和加料。</p>
        <h3>规格组</h3>
        <div class="sku-list">
          <div v-for="group in specGroups.filter((item) => item.status===1)" :key="group.id" class="sku-row">
            <div><strong>{{ group.name }}</strong><small>{{ group.code }}</small></div>
            <span v-if="bindProduct.specGroups?.some((item) => item.specGroupId===group.id)" class="status-pill">已绑定</span>
            <button v-else class="admin-secondary" :disabled="saving" @click="bindSpec(group.id)">绑定</button>
          </div>
        </div>
        <h3>加料组</h3>
        <div class="sku-list">
          <div v-for="group in modifierGroups.filter((item) => item.status===1)" :key="group.id" class="sku-row">
            <div><strong>{{ group.name }}</strong><small>{{ group.code }}</small></div>
            <span v-if="bindProduct.modifierGroups?.some((item) => item.modifierGroupId===group.id)" class="status-pill">已绑定</span>
            <button v-else class="admin-secondary" :disabled="saving" @click="bindModifier(group.id)">绑定</button>
          </div>
        </div>
        <div v-if="error" class="error-box"><AlertTriangle :size="17" />{{ error }}</div>
        <div class="modal-actions"><button type="button" @click="dialog=null">关闭</button></div>
      </div>
    </div>

    <div v-if="dialog && dialog!=='bind'" class="modal-backdrop">
      <form class="modal catalog-modal" @submit.prevent="dialog==='category'?saveCategory():dialog==='product'?saveProduct():dialog==='sku'?saveSKU():dialog==='override'?saveOverride():dialog==='spec'?saveSpec():dialog==='specValue'?saveSpecValue():dialog==='modifierGroup'?saveModifierGroup():dialog==='modifier'?saveModifier():dialog==='combo'?saveCombo():dialog==='comboGroup'?saveComboGroup():saveComboOption()">
        <button class="modal-close" type="button" @click="dialog=null">×</button>
        <div class="eyebrow">商品维护</div>
        <h2>
          <template v-if="dialog==='category'">{{ editingId ? '编辑分类' : '新建分类' }}</template>
          <template v-else-if="dialog==='product'">{{ editingId ? '编辑商品' : '新建商品' }}</template>
          <template v-else-if="dialog==='sku'">{{ editingId ? '编辑 SKU' : '新建 SKU' }}</template>
          <template v-else-if="dialog==='override'">门店售价覆盖</template>
          <template v-else-if="dialog==='spec'">{{ editingId ? '编辑规格组' : '新建规格组' }}</template>
          <template v-else-if="dialog==='specValue'">{{ editingId ? '编辑规格值' : '新建规格值' }}</template>
          <template v-else-if="dialog==='modifierGroup'">{{ editingId ? '编辑加料组' : '新建加料组' }}</template>
          <template v-else-if="dialog==='modifier'">{{ editingId ? '编辑加料项' : '新建加料项' }}</template>
          <template v-else-if="dialog==='combo'">{{ editingId ? '编辑套餐' : '新建套餐' }}</template>
          <template v-else-if="dialog==='comboGroup'">{{ editingId ? '编辑套餐分组' : '新建套餐分组' }}</template>
          <template v-else>套餐选项</template>
        </h2>

        <template v-if="dialog==='category'">
          <label>上级分类
            <select v-model="categoryForm.parentId">
              <option value="">无（顶级分类）</option>
              <option v-for="item in categories.filter((category) => category.id !== editingId)" :key="item.id" :value="item.id">{{ item.name }}</option>
            </select>
          </label>
          <label>编码<input v-model="categoryForm.code" maxlength="64" required></label>
          <label>名称<input v-model="categoryForm.name" maxlength="128" required></label>
          <label>说明<input v-model="categoryForm.description" maxlength="500"></label>
          <label>排序<input v-model="categoryForm.sortOrder" inputmode="numeric"></label>
        </template>
        <template v-else-if="dialog==='product'">
          <label>分类
            <select v-model="productForm.categoryId" required>
              <option disabled value="">请选择分类</option>
              <option v-for="item in categories" :key="item.id" :value="item.id">{{ item.name }}</option>
            </select>
          </label>
          <label>编码<input v-model="productForm.code" maxlength="64" required></label>
          <label>名称<input v-model="productForm.name" maxlength="128" required></label>
          <label>类型
            <select v-model="productForm.productType">
              <option value="standard">普通商品</option>
              <option value="combo">套餐</option>
            </select>
          </label>
          <label>说明<input v-model="productForm.description" maxlength="1000"></label>
          <label>排序<input v-model="productForm.sortOrder" inputmode="numeric"></label>
        </template>
        <template v-else-if="dialog==='sku'">
          <label>编码<input v-model="skuForm.code" maxlength="64" required></label>
          <label>名称<input v-model="skuForm.name" maxlength="128" required></label>
          <label>条码<input v-model="skuForm.barcode" maxlength="64"></label>
          <label>售价（元）<input v-model="skuForm.price" inputmode="decimal" required></label>
          <label>成本（元，可空）<input v-model="skuForm.cost" inputmode="decimal"></label>
          <label class="check"><input v-model="skuForm.isDefault" type="checkbox">默认 SKU</label>
          <label>排序<input v-model="skuForm.sortOrder" inputmode="numeric"></label>
        </template>
        <template v-else-if="dialog==='override'">
          <p class="muted">留空并勾选“沿用目录售价”即清除门店售价覆盖。临时沽清请在商品列表中操作，不必重新发布菜单。</p>
          <label class="check"><input v-model="overrideForm.inheritPrice" type="checkbox">沿用目录售价</label>
          <label>门店售价（元）<input v-model="overrideForm.price" inputmode="decimal" :disabled="overrideForm.inheritPrice"></label>
        </template>
        <template v-else-if="dialog==='spec'">
          <label>编码<input v-model="specForm.code" maxlength="64" required></label>
          <label>名称<input v-model="specForm.name" maxlength="128" required></label>
          <label>选择方式
            <select v-model="specForm.selectionMode">
              <option value="single">单选</option>
              <option value="multiple">多选</option>
            </select>
          </label>
          <label>最少选择<input v-model="specForm.minSelect" inputmode="numeric"></label>
          <label>最多选择<input v-model="specForm.maxSelect" inputmode="numeric"></label>
          <label>排序<input v-model="specForm.sortOrder" inputmode="numeric"></label>
        </template>
        <template v-else-if="dialog==='specValue'">
          <label>编码<input v-model="specValueForm.code" maxlength="64" required></label>
          <label>名称<input v-model="specValueForm.name" maxlength="128" required></label>
          <label>排序<input v-model="specValueForm.sortOrder" inputmode="numeric"></label>
        </template>
        <template v-else-if="dialog==='modifierGroup'">
          <label>编码<input v-model="modifierGroupForm.code" maxlength="64" required></label>
          <label>名称<input v-model="modifierGroupForm.name" maxlength="128" required></label>
          <label>最少选择<input v-model="modifierGroupForm.minSelect" inputmode="numeric"></label>
          <label>最多选择<input v-model="modifierGroupForm.maxSelect" inputmode="numeric"></label>
          <label class="check"><input v-model="modifierGroupForm.allowRepeat" type="checkbox">允许重复选择</label>
          <label>排序<input v-model="modifierGroupForm.sortOrder" inputmode="numeric"></label>
        </template>
        <template v-else-if="dialog==='modifier'">
          <label>编码<input v-model="modifierForm.code" maxlength="64" required></label>
          <label>名称<input v-model="modifierForm.name" maxlength="128" required></label>
          <label>加价（元）<input v-model="modifierForm.price" inputmode="decimal" required></label>
          <label>排序<input v-model="modifierForm.sortOrder" inputmode="numeric"></label>
        </template>
        <template v-else-if="dialog==='combo'">
          <label>套餐商品
            <select v-model="comboForm.productId" :disabled="Boolean(editingId)" required>
              <option disabled value="">请选择类型为套餐的商品</option>
              <option v-for="item in products.filter((product) => product.productType==='combo')" :key="item.id" :value="item.id">{{ item.name }} · {{ item.code }}</option>
            </select>
          </label>
          <label>编码<input v-model="comboForm.code" maxlength="64" required></label>
          <label>名称<input v-model="comboForm.name" maxlength="128" required></label>
        </template>
        <template v-else-if="dialog==='comboGroup'">
          <label>名称<input v-model="comboGroupForm.name" maxlength="128" required></label>
          <label>最少选择<input v-model="comboGroupForm.minSelect" inputmode="numeric"></label>
          <label>最多选择<input v-model="comboGroupForm.maxSelect" inputmode="numeric"></label>
          <label>排序<input v-model="comboGroupForm.sortOrder" inputmode="numeric"></label>
        </template>
        <template v-else>
                    <label>选项 SKU
            <select v-model="comboOptionForm.skuId" required>
              <option disabled value="">请选择可加入套餐的 SKU</option>
              <option v-for="sku in products.flatMap((product) => (product.skus || []).map((item) => ({ ...item, productName: product.name })))" :key="sku.id" :value="sku.id">{{ sku.productName }} · {{ sku.name }} · {{ sku.code }}</option>
            </select>
          </label>
          <label>加价（元）<input v-model="comboOptionForm.priceDelta" inputmode="decimal" required></label>
          <label class="check"><input v-model="comboOptionForm.isDefault" type="checkbox">默认选项</label>
          <label>排序<input v-model="comboOptionForm.sortOrder" inputmode="numeric"></label>
        </template>

        <div v-if="error" class="error-box"><AlertTriangle :size="17" />{{ error }}</div>
        <div class="modal-actions">
          <button type="button" @click="dialog=null">取消</button>
          <button class="admin-primary" :disabled="saving">保存</button>
        </div>
      </form>
    </div>
  </section>
</template>
