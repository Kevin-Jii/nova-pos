<script setup lang="ts">
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Checkbox } from '@/components/ui/checkbox'
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from '@/components/ui/dialog'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { DsStatusTag } from '@/design-system/components'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { AlertTriangle, LoaderCircle, MoreHorizontal, Package, Plus, RefreshCw, Search } from '@lucide/vue'
import { desktop } from '../api/desktop'
import { usePermission } from '../composables/usePermission'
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
const pendingCreateProduct = ref(false)
const deletingProduct = ref<CatalogProductListItemDTO | null>(null)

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

const { can } = usePermission()
const canWrite = computed(() => can('catalog.write'))
const canPublish = computed(() => can('catalog.publish'))
const productPages = computed(() => Math.max(1, Math.ceil(productTotal.value / pageSize) || 1))
const comboPages = computed(() => Math.max(1, Math.ceil(comboTotal.value / pageSize) || 1))
const publicationPages = computed(() => Math.max(1, Math.ceil(publicationTotal.value / pageSize) || 1))
const draftCategories = computed(() => {
  const categories = (draft.value?.categories ?? []) as Array<Record<string, any>>
  return Array.isArray(categories) ? categories : []
})

/** 把错误对象转换为可展示的提示文案。 */
function messageOf(value: unknown) {
  return value instanceof Error ? value.message : typeof value === 'string' ? value : '操作失败，请稍后重试。'
}
/** 把以分为单位的金额格式化为展示文本。 */
function money(cents: number | undefined | null) {
  return `¥${((cents ?? 0) / 100).toFixed(2)}`
}
/** 把元为单位的输入解析为分。 */
function parseYuan(value: string): number | null {
  const normalized = value.trim()
  if (!normalized) return null
  const match = normalized.match(/^(\d+)(?:\.(\d{0,2}))?$/)
  if (!match) return null
  const [, yuan, fraction = ''] = match
  const cents = Number(yuan) * 100 + Number(fraction.padEnd(2, '0'))
  return Number.isSafeInteger(cents) ? cents : null
}
/** 把分转换为元的输入值。 */
function fenToYuan(value?: number | null) {
  return ((value ?? 0) / 100).toFixed(2)
}
/** 返回状态对应的中文标签。 */
function statusLabel(status: number) {
  return status === 1 ? '启用中' : '已停用'
}
/** 返回商品类型的中文标签。 */
function typeLabel(type: string) {
  return type === 'combo' ? '套餐' : '普通商品'
}
/** 格式化日期时间为展示文本。 */
function formatTime(value?: string) {
  if (!value) return '—'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? '—' : date.toLocaleString('zh-CN', { hour12: false })
}
/** 判断 SKU 当前是否可售。 */
function skuAvailable(sku: CatalogSKUDTO) {
  if (sku.storeOverride?.isAvailable === false) return false
  if (sku.storeOverride?.isAvailable === true) return true
  return sku.status === 1
}
/** 计算 SKU 的最终售价。 */
function skuFinalPrice(sku: CatalogSKUDTO) {
  return sku.storeOverride?.priceAmount ?? sku.priceAmount
}
/** 组装目录列表查询参数。 */
function listInput(extra: Partial<CatalogListInput> = {}): CatalogListInput {
  return { keyword: keyword.value, status: statusFilter.value, page: page.value, pageSize, ...extra }
}
/** 返回分类的显示名称。 */
function categoryName(id: string) {
  return categories.value.find((item) => item.id === id)?.name || '未分类'
}

/** 加载商品分类列表。 */
async function loadCategories() {
  const result = await desktop.listCatalogCategories({ keyword: '', status: 0, page: 1, pageSize: 100 })
  categories.value = result.items ?? []
}
/** 加载商品列表。 */
async function loadProducts() {
  const result = await desktop.listCatalogProducts(listInput({ categoryId: categoryFilter.value || undefined, page: page.value }))
  products.value = result.items ?? []
  productTotal.value = result.total
  page.value = result.page || 1
}
/** 加载规格组列表。 */
async function loadSpecs() {
  const result = await desktop.listCatalogSpecGroups(listInput({ page: 1, pageSize: 100 }))
  specGroups.value = result.items ?? []
}
/** 加载加料分组列表。 */
async function loadModifiers() {
  const result = await desktop.listCatalogModifierGroups(listInput({ page: 1, pageSize: 100 }))
  modifierGroups.value = result.items ?? []
}
/** 加载套餐列表。 */
async function loadCombos() {
  const result = await desktop.listCatalogCombos(listInput({ page: page.value }))
  combos.value = result.items ?? []
  comboTotal.value = result.total
}
/** 加载草稿或已发布菜单。 */
async function loadMenu() {
  draft.value = await desktop.getDraftMenu()
  const result = await desktop.listMenuPublications(publicationPage.value, pageSize)
  publications.value = result.items ?? []
  publicationTotal.value = result.total
}

/** 加载分类、商品、规格、加料、套餐和菜单等目录数据。 */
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


/** 加载供绑定使用的商品或 SKU 选项。 */
async function loadProductOptions() {
  const result = await desktop.listCatalogProducts({ keyword: '', status: 1, page: 1, pageSize: 100 })
  if (result.items?.length) products.value = result.items
}
/** 打开规格或加料绑定对话框。 */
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
/** 把规格组绑定到商品。 */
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
/** 把加料分组绑定到商品。 */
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

/** 打开分类编辑对话框。 */
function openCategory(item?: CatalogCategoryDTO) {
  editingId.value = item?.id || ''
  categoryForm.parentId = item?.parentId || ''
  categoryForm.code = item?.code || ''
  categoryForm.name = item?.name || ''
  categoryForm.description = item?.description || ''
  categoryForm.sortOrder = String(item?.sortOrder ?? 0)
  dialog.value = 'category'
}
/** 打开商品编辑对话框。 */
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

/** 开始创建新商品。 */
function requestCreateProduct() {
  if (!canWrite.value) return
  if (!categories.value.length) {
    pendingCreateProduct.value = true
    notice.value = '请先创建一个分类，再添加商品。'
    openCategory()
    return
  }
  pendingCreateProduct.value = false
  openProduct()
}
/** 打开 SKU 编辑对话框。 */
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
/** 打开门店 SKU 覆盖设置。 */
function openOverride(sku: CatalogSKUDTO) {
  overrideForm.skuId = sku.id
  overrideForm.inheritPrice = sku.storeOverride?.priceAmount == null
  overrideForm.price = sku.storeOverride?.priceAmount == null ? fenToYuan(sku.priceAmount) : fenToYuan(sku.storeOverride.priceAmount)
  dialog.value = 'override'
}
/** 打开规格组编辑对话框。 */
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
/** 打开规格值编辑对话框。 */
function openSpecValue(groupId: string, item?: { id: string; code: string; name: string; sortOrder: number }) {
  editingId.value = item?.id || ''
  specValueForm.specGroupId = groupId
  specValueForm.code = item?.code || ''
  specValueForm.name = item?.name || ''
  specValueForm.sortOrder = String(item?.sortOrder ?? 0)
  dialog.value = 'specValue'
}
/** 打开加料分组编辑对话框。 */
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
/** 打开加料项编辑对话框。 */
function openModifier(groupId: string, item?: { id: string; code: string; name: string; priceAmount: number; sortOrder: number }) {
  editingId.value = item?.id || ''
  modifierForm.modifierGroupId = groupId
  modifierForm.code = item?.code || ''
  modifierForm.name = item?.name || ''
  modifierForm.price = fenToYuan(item?.priceAmount)
  modifierForm.sortOrder = String(item?.sortOrder ?? 0)
  dialog.value = 'modifier'
}
/** 打开套餐编辑对话框。 */
function openCombo(item?: CatalogComboDTO) {
  void loadProductOptions()

  editingId.value = item?.id || ''
  comboForm.productId = item?.productId || ''
  comboForm.code = item?.code || ''
  comboForm.name = item?.name || ''
  dialog.value = 'combo'
}
/** 打开套餐分组编辑对话框。 */
function openComboGroup(comboId: string, item?: { id: string; name: string; minSelect: number; maxSelect: number; sortOrder: number }) {
  editingId.value = item?.id || ''
  comboGroupForm.comboId = comboId
  comboGroupForm.name = item?.name || ''
  comboGroupForm.minSelect = String(item?.minSelect ?? 1)
  comboGroupForm.maxSelect = String(item?.maxSelect ?? 1)
  comboGroupForm.sortOrder = String(item?.sortOrder ?? 0)
  dialog.value = 'comboGroup'
}
/** 打开套餐选项编辑对话框。 */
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

/** 执行指定的目录管理请求并处理结果。 */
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

/** 保存商品分类。 */
function saveCategory() {
  const sortOrder = Number(categoryForm.sortOrder || 0)
  const input = { parentId: categoryForm.parentId || undefined, code: categoryForm.code.trim(), name: categoryForm.name.trim(), description: categoryForm.description, sortOrder }
  const creating = !editingId.value
  const continueToProduct = creating && pendingCreateProduct.value
  return run(async () => {
    if (editingId.value) await desktop.updateCatalogCategory(editingId.value, input)
    else await desktop.createCatalogCategory(input)
  }, creating ? '分类已创建' : '分类已更新').then(() => {
    if (continueToProduct && !error.value) {
      pendingCreateProduct.value = false
      openProduct()
    }
  })
}
/** 保存商品。 */
async function saveProduct() {
  const input = { categoryId: productForm.categoryId, code: productForm.code.trim(), name: productForm.name.trim(), description: productForm.description, productType: productForm.productType, sortOrder: Number(productForm.sortOrder || 0) }
  if (editingId.value) {
    return run(async () => {
      await desktop.updateCatalogProduct(editingId.value, input)
    }, '商品已更新')
  }
  saving.value = true
  error.value = ''
  notice.value = ''
  try {
    const created = await desktop.createCatalogProduct(input)
    await load()
    notice.value = '商品已创建，请继续添加 SKU 和售价'
    openSKU(created.id)
  } catch (err) {
    error.value = messageOf(err)
  } finally {
    saving.value = false
  }
}
/** 保存 SKU。 */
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
/** 保存门店 SKU 覆盖配置。 */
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
/** 保存规格组。 */
function saveSpec() {
  const input = { code: specForm.code.trim(), name: specForm.name.trim(), selectionMode: specForm.selectionMode, minSelect: Number(specForm.minSelect || 0), maxSelect: Number(specForm.maxSelect || 0), sortOrder: Number(specForm.sortOrder || 0) }
  return run(async () => {
    if (editingId.value) await desktop.updateCatalogSpecGroup(editingId.value, input)
    else await desktop.createCatalogSpecGroup(input)
  }, '规格组已保存')
}
/** 保存规格值。 */
function saveSpecValue() {
  const input = { specGroupId: specValueForm.specGroupId, code: specValueForm.code.trim(), name: specValueForm.name.trim(), sortOrder: Number(specValueForm.sortOrder || 0) }
  return run(async () => {
    if (editingId.value) await desktop.updateCatalogSpecValue(editingId.value, input)
    else await desktop.createCatalogSpecValue(input)
  }, '规格值已保存')
}
/** 保存加料分组。 */
function saveModifierGroup() {
  const input = { code: modifierGroupForm.code.trim(), name: modifierGroupForm.name.trim(), minSelect: Number(modifierGroupForm.minSelect || 0), maxSelect: Number(modifierGroupForm.maxSelect || 0), allowRepeat: modifierGroupForm.allowRepeat, sortOrder: Number(modifierGroupForm.sortOrder || 0) }
  return run(async () => {
    if (editingId.value) await desktop.updateCatalogModifierGroup(editingId.value, input)
    else await desktop.createCatalogModifierGroup(input)
  }, '加料组已保存')
}
/** 保存加料项。 */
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
/** 保存套餐。 */
function saveCombo() {
  const input = { productId: comboForm.productId, code: comboForm.code.trim(), name: comboForm.name.trim() }
  return run(async () => {
    if (editingId.value) await desktop.updateCatalogCombo(editingId.value, input)
    else await desktop.createCatalogCombo(input)
  }, '套餐已保存')
}
/** 保存套餐分组。 */
function saveComboGroup() {
  const input = { name: comboGroupForm.name.trim(), minSelect: Number(comboGroupForm.minSelect || 0), maxSelect: Number(comboGroupForm.maxSelect || 0), sortOrder: Number(comboGroupForm.sortOrder || 0) }
  return run(async () => {
    if (editingId.value) await desktop.updateCatalogComboGroup(editingId.value, input)
    else await desktop.createCatalogComboGroup(comboGroupForm.comboId, input)
  }, '套餐分组已保存')
}
/** 保存套餐选项。 */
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

/** 打开删除商品确认。 */
function askDeleteProduct(product: CatalogProductListItemDTO) {
  error.value = ''
  deletingProduct.value = product
}
/** 关闭删除商品确认。 */
function closeDeleteProduct() {
  deletingProduct.value = null
}
/** 确认删除商品。 */
async function confirmDeleteProduct() {
  if (!deletingProduct.value) return
  const target = deletingProduct.value
  saving.value = true
  error.value = ''
  try {
    await desktop.deleteCatalogProduct(target.id)
    deletingProduct.value = null
    notice.value = `商品「${target.name}」已删除`
    await load()
    emit('catalog-changed')
  } catch (err) {
    error.value = messageOf(err)
  } finally {
    saving.value = false
  }
}

/** 切换当前记录的启用或停用状态。 */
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
/** 将指定 SKU 标记为沽清或恢复可售。 */
function soldOut(sku: CatalogSKUDTO, available: boolean) {
  return run(async () => {
    if (available) await desktop.restoreStoreSKUAvailability(sku.id)
    else await desktop.markStoreSKUSoldOut(sku.id)
  }, available ? '已恢复可售，收银台将立即生效' : '已临时沽清，收银台将立即生效', true)
}
/** 发布当前草稿菜单。 */
function publish() {
  return run(async () => {
    const result = await desktop.publishMenu()
    notice.value = `菜单已发布为第 ${result.version} 版`
  }, '菜单发布成功', true)
}
/** 查看指定版本的已发布菜单。 */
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
  <section class="flex min-h-full flex-col gap-5 bg-background p-6 text-fg">
    <header class="flex flex-nowrap items-center justify-between gap-3">
      <h1 class="m-0 text-xl font-semibold tracking-tight">商品</h1>
      <Button v-if="tab==='menu' && canPublish" :disabled="saving" @click="publish">发布菜单</Button>
    </header>
    <Tabs :model-value="tab" @update:model-value="(v) => (tab = String(v) as typeof tab)">
      <TabsList>
        <TabsTrigger value="products">商品</TabsTrigger>
        <TabsTrigger value="specs">规格</TabsTrigger>
        <TabsTrigger value="modifiers">加料</TabsTrigger>
        <TabsTrigger value="combos">套餐</TabsTrigger>
        <TabsTrigger value="menu">菜单发布</TabsTrigger>
      </TabsList>
    </Tabs>
    <div v-if="notice" class="rounded-ds-md border border-success/20 bg-success-subtle px-3 py-2 text-sm text-success">{{ notice }}</div>
    <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
    <p v-if="!canWrite && tab!=='menu'" class="m-0 text-sm text-fg-muted">当前账号可以查看商品目录，但不能新建或编辑。</p>
    <p v-else-if="tab==='menu' && !canPublish" class="m-0 text-sm text-fg-muted">当前账号可以预览草稿和查看版本，但不能发布菜单。</p>
    <div v-if="tab!=='menu'" class="flex flex-nowrap items-center gap-2">
      <div class="relative w-64 min-w-0 max-w-full shrink">
        <Search :size="16" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-fg-placeholder" />
        <Input v-model="keyword" class="pl-9" :placeholder="tab==='products' ? '搜索名称、编码或条码' : '搜索名称或编码'" @keydown.enter.prevent="page=1; load()" />
      </div>
      <Select v-if="tab==='products'" :model-value="categoryFilter || 'all'" @update:model-value="(v) => (categoryFilter = v === 'all' ? '' : String(v ?? ''))">
        <SelectTrigger class="w-[160px] shrink-0"><SelectValue placeholder="全部分类" /></SelectTrigger>
        <SelectContent>
          <SelectItem value="all">全部分类</SelectItem>
          <SelectItem v-for="item in categories" :key="item.id" :value="item.id">{{ item.name }}</SelectItem>
        </SelectContent>
      </Select>
      <Select :model-value="String(statusFilter)" @update:model-value="(v) => (statusFilter = Number(v))">
        <SelectTrigger class="w-[128px] shrink-0"><SelectValue /></SelectTrigger>
        <SelectContent>
          <SelectItem value="0">全部状态</SelectItem>
          <SelectItem value="1">已启用</SelectItem>
          <SelectItem value="2">已停用</SelectItem>
        </SelectContent>
      </Select>
      <div class="ml-auto flex shrink-0 items-center gap-2">
        <Button variant="outline" :disabled="loading || saving" @click="load"><RefreshCw :size="16" :class="{'animate-spin motion-reduce:animate-none': loading}" />刷新</Button>
        <Button v-if="tab==='products' && canWrite" :disabled="saving" @click="requestCreateProduct()"><Plus :size="16" />新建商品</Button>
        <Button v-else-if="tab==='specs' && canWrite" :disabled="saving" @click="openSpec()"><Plus :size="16" />新建规格组</Button>
        <Button v-else-if="tab==='modifiers' && canWrite" :disabled="saving" @click="openModifierGroup()"><Plus :size="16" />新建加料组</Button>
        <Button v-else-if="tab==='combos' && canWrite" :disabled="saving" @click="openCombo()"><Plus :size="16" />新建套餐</Button>
      </div>
    </div>

    <div v-if="tab==='products'" class="grid gap-4 xl:grid-cols-[minmax(280px,0.4fr)_minmax(0,1fr)]">
      <div class="overflow-hidden rounded-ds-lg border border-border bg-surface shadow-card">
        <header class="flex items-center justify-between gap-2 border-b border-border px-4 py-3">
          <h2 class="m-0 text-base font-semibold">分类</h2>
          <Button v-if="canWrite" variant="outline" size="sm" :disabled="saving" @click="openCategory()"><Plus :size="16" />新建分类</Button>
        </header>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>分类</TableHead>
              <TableHead>编码</TableHead>
              <TableHead>状态</TableHead>
              <TableHead v-if="canWrite">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="item in categories" :key="item.id">
              <TableCell><strong>{{ item.name }}</strong></TableCell>
              <TableCell>{{ item.code }}</TableCell>
              <TableCell><DsStatusTag :tone="item.status===1 ? 'success' : 'neutral'">{{ statusLabel(item.status) }}</DsStatusTag></TableCell>
              <TableCell v-if="canWrite">
                <div class="flex flex-nowrap items-center gap-1 whitespace-nowrap">
                  <Button variant="ghost" size="sm" @click="openCategory(item)">编辑</Button>
                  <Button variant="ghost" size="sm" @click="toggleStatus('category', item.id, item.status)">{{ item.status===1 ? '停用' : '启用' }}</Button>
                </div>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
        <div v-if="!categories.length && !loading" class="flex flex-col items-center gap-3 px-4 py-12 text-center text-sm text-fg-muted">
          <template v-if="canWrite">
            <span>还没有分类，先新建一个分类再添加商品。</span>
            <Button :disabled="saving" @click="openCategory()"><Plus :size="16" />新建分类</Button>
          </template>
          <span v-else>还没有分类。当前账号只能查看，不能新建。</span>
        </div>
      </div>
      <div class="overflow-hidden rounded-ds-lg border border-border bg-surface shadow-card">
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>商品</TableHead>
              <TableHead>分类</TableHead>
              <TableHead>类型</TableHead>
              <TableHead>SKU / 售价</TableHead>
              <TableHead>状态</TableHead>
              <TableHead v-if="canWrite">操作</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="product in products" :key="product.id">
              <TableCell>
                <div class="flex items-center gap-2.5">
                  <span class="grid h-8 w-8 shrink-0 place-items-center rounded-ds-md bg-primary-subtle text-primary"><Package :size="16" /></span>
                  <div>
                    <strong class="block text-sm text-fg">{{ product.name }}</strong>
                    <small class="text-xs text-fg-muted">{{ product.code }}</small>
                  </div>
                </div>
              </TableCell>
              <TableCell>{{ categoryName(product.categoryId) }}</TableCell>
              <TableCell>{{ typeLabel(product.productType) }}</TableCell>
              <TableCell>
                <div v-if="product.skus?.length" class="grid gap-2">
                  <div v-for="sku in product.skus" :key="sku.id" class="rounded-ds-md border border-border bg-surface-secondary px-3 py-2">
                    <div class="flex flex-nowrap items-center gap-2">
                      <div class="min-w-0 flex-1">
                        <strong class="text-sm text-fg">{{ sku.name }}</strong>
                        <small class="block truncate text-xs text-fg-muted">{{ sku.code }}<template v-if="sku.barcode"> · {{ sku.barcode }}</template></small>
                      </div>
                      <span class="shrink-0 text-sm font-semibold tabular-nums text-fg">{{ money(skuFinalPrice(sku)) }}</span>
                      <DsStatusTag class="shrink-0" :tone="skuAvailable(sku) ? 'success' : 'warning'">{{ skuAvailable(sku) ? '可售' : '沽清' }}</DsStatusTag>
                      <DropdownMenu v-if="canWrite">
                        <DropdownMenuTrigger as-child>
                          <Button variant="ghost" size="icon" class="h-8 w-8 shrink-0" aria-label="SKU 操作"><MoreHorizontal :size="16" /></Button>
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align="end">
                          <DropdownMenuItem @click="openSKU(product.id, sku)">编辑</DropdownMenuItem>
                          <DropdownMenuItem @click="openOverride(sku)">门店价</DropdownMenuItem>
                          <DropdownMenuItem @click="soldOut(sku, !skuAvailable(sku))">{{ skuAvailable(sku) ? '沽清' : '恢复可售' }}</DropdownMenuItem>
                          <DropdownMenuSeparator />
                          <DropdownMenuItem @click="toggleStatus('sku', sku.id, sku.status)">{{ sku.status===1 ? '停用' : '启用' }}</DropdownMenuItem>
                        </DropdownMenuContent>
                      </DropdownMenu>
                    </div>
                  </div>
                </div>
                <span v-else class="text-xs text-fg-muted">尚未添加 SKU</span>
              </TableCell>
              <TableCell><DsStatusTag :tone="product.status===1 ? 'success' : 'neutral'">{{ statusLabel(product.status) }}</DsStatusTag></TableCell>
              <TableCell v-if="canWrite" class="text-right">
                <div class="flex flex-nowrap items-center justify-end gap-1 whitespace-nowrap">
                  <Button variant="ghost" size="sm" @click="openProduct(product)">编辑</Button>
                  <Button variant="ghost" size="sm" class="text-danger hover:text-danger" @click="askDeleteProduct(product)">删除</Button>
                  <DropdownMenu>
                    <DropdownMenuTrigger as-child>
                      <Button variant="ghost" size="icon" class="h-8 w-8" aria-label="更多操作"><MoreHorizontal :size="16" /></Button>
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="end">
                      <DropdownMenuItem @click="openSKU(product.id)">添加 SKU</DropdownMenuItem>
                      <DropdownMenuItem @click="openBind(product.id)">规格/加料</DropdownMenuItem>
                      <DropdownMenuSeparator />
                      <DropdownMenuItem @click="toggleStatus('product', product.id, product.status)">{{ product.status===1 ? '停用' : '启用' }}</DropdownMenuItem>
                    </DropdownMenuContent>
                  </DropdownMenu>
                </div>
              </TableCell>
            </TableRow>
          </TableBody>
        </Table>
        <div v-if="loading && !products.length" class="flex items-center justify-center gap-2 px-4 py-12 text-sm text-fg-muted"><LoaderCircle class="animate-spin motion-reduce:animate-none" />正在载入商品…</div>
        <div v-else-if="!products.length" class="flex flex-col items-center gap-3 px-4 py-12 text-center text-sm text-fg-muted">
          <Package :size="18" />
          <span>{{ keyword || statusFilter ? '没有符合条件的商品，试试清除筛选。' : '还没有商品。新建后请继续添加 SKU 和售价。' }}</span>
          <Button v-if="canWrite && !keyword && !statusFilter" :disabled="saving" @click="requestCreateProduct()"><Plus :size="16" />新建商品</Button>
        </div>
        <footer v-if="productTotal" class="flex items-center justify-between border-t border-border px-4 py-3 text-sm text-fg-muted">
          <span>共 {{ productTotal }} 个商品 · 第 {{ page }}/{{ productPages }} 页</span>
          <div class="flex gap-2">
            <Button variant="outline" size="sm" :disabled="loading||page<=1" @click="page--; load()">上一页</Button>
            <Button variant="outline" size="sm" :disabled="loading||page>=productPages" @click="page++; load()">下一页</Button>
          </div>
        </footer>
      </div>
    </div>

    <div v-else-if="tab==='specs'" class="overflow-hidden rounded-ds-lg border border-border bg-surface shadow-card">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>规格组</TableHead>
            <TableHead>选择方式</TableHead>
            <TableHead>规格值</TableHead>
            <TableHead>状态</TableHead>
            <TableHead v-if="canWrite">操作</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="group in specGroups" :key="group.id">
            <TableCell>
              <strong class="block text-sm">{{ group.name }}</strong>
              <div class="text-xs text-fg-muted">{{ group.code }}</div>
            </TableCell>
            <TableCell>{{ group.selectionMode === 'multiple' ? '多选' : '单选' }} · {{ group.minSelect }}-{{ group.maxSelect }}</TableCell>
            <TableCell>
              <div class="flex flex-wrap gap-1">
                <Badge v-for="value in group.values || []" :key="value.id" variant="secondary">{{ value.name }}<template v-if="value.status!==1">（停用）</template></Badge>
              </div>
              <Button v-if="canWrite" variant="ghost" size="sm" class="mt-1" @click="openSpecValue(group.id)">添加规格值</Button>
            </TableCell>
            <TableCell><DsStatusTag :tone="group.status===1 ? 'success' : 'neutral'">{{ statusLabel(group.status) }}</DsStatusTag></TableCell>
            <TableCell v-if="canWrite">
              <div class="flex flex-wrap gap-1">
                <Button variant="ghost" size="sm" @click="openSpec(group)">编辑</Button>
                <Button variant="ghost" size="sm" @click="toggleStatus('spec', group.id, group.status)">{{ group.status===1 ? '停用' : '启用' }}</Button>
              </div>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
      <div v-if="loading && !specGroups.length" class="flex items-center justify-center gap-2 px-4 py-12 text-sm text-fg-muted"><LoaderCircle class="animate-spin motion-reduce:animate-none" />正在载入规格…</div>
      <div v-else-if="!specGroups.length" class="flex flex-col items-center gap-3 px-4 py-12 text-center text-sm text-fg-muted">
        <span>还没有规格组。</span>
        <Button v-if="canWrite" :disabled="saving" @click="openSpec()"><Plus :size="16" />新建规格组</Button>
      </div>
    </div>

    <div v-else-if="tab==='modifiers'" class="overflow-hidden rounded-ds-lg border border-border bg-surface shadow-card">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>加料组</TableHead>
            <TableHead>可选范围</TableHead>
            <TableHead>加料项</TableHead>
            <TableHead>状态</TableHead>
            <TableHead v-if="canWrite">操作</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="group in modifierGroups" :key="group.id">
            <TableCell>
              <strong class="block text-sm">{{ group.name }}</strong>
              <div class="text-xs text-fg-muted">{{ group.code }}</div>
            </TableCell>
            <TableCell>{{ group.minSelect }}-{{ group.maxSelect }}{{ group.allowRepeat ? ' · 可重复' : '' }}</TableCell>
            <TableCell>
              <div class="grid gap-2">
                <div v-for="item in group.modifiers || []" :key="item.id" class="flex flex-wrap items-center justify-between gap-2 rounded-ds-md border border-border bg-surface-secondary px-3 py-2">
                  <div>
                    <strong class="text-sm">{{ item.name }}</strong>
                    <small class="block text-xs text-fg-muted">{{ item.code }}</small>
                  </div>
                  <span class="text-sm tabular-nums">{{ money(item.priceAmount) }}</span>
                  <Button v-if="canWrite" variant="ghost" size="sm" @click="openModifier(group.id, item)">编辑</Button>
                  <Button v-if="canWrite" variant="ghost" size="sm" @click="toggleStatus('modifier', item.id, item.status)">{{ item.status===1 ? '停用' : '启用' }}</Button>
                </div>
              </div>
              <Button v-if="canWrite" variant="ghost" size="sm" class="mt-1" @click="openModifier(group.id)">添加加料</Button>
            </TableCell>
            <TableCell><DsStatusTag :tone="group.status===1 ? 'success' : 'neutral'">{{ statusLabel(group.status) }}</DsStatusTag></TableCell>
            <TableCell v-if="canWrite">
              <div class="flex flex-wrap gap-1">
                <Button variant="ghost" size="sm" @click="openModifierGroup(group)">编辑</Button>
                <Button variant="ghost" size="sm" @click="toggleStatus('modifierGroup', group.id, group.status)">{{ group.status===1 ? '停用' : '启用' }}</Button>
              </div>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
      <div v-if="loading && !modifierGroups.length" class="flex items-center justify-center gap-2 px-4 py-12 text-sm text-fg-muted"><LoaderCircle class="animate-spin motion-reduce:animate-none" />正在载入加料…</div>
      <div v-else-if="!modifierGroups.length" class="flex flex-col items-center gap-3 px-4 py-12 text-center text-sm text-fg-muted">
        <span>还没有加料组。</span>
        <Button v-if="canWrite" :disabled="saving" @click="openModifierGroup()"><Plus :size="16" />新建加料组</Button>
      </div>
    </div>

    <div v-else-if="tab==='combos'" class="overflow-hidden rounded-ds-lg border border-border bg-surface shadow-card">
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>套餐</TableHead>
            <TableHead>分组与选项</TableHead>
            <TableHead>状态</TableHead>
            <TableHead v-if="canWrite">操作</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          <TableRow v-for="combo in combos" :key="combo.id">
            <TableCell>
              <strong class="block text-sm">{{ combo.name }}</strong>
              <div class="text-xs text-fg-muted">{{ combo.code }}</div>
            </TableCell>
            <TableCell>
              <div v-for="group in combo.groups || []" :key="group.id" class="mb-3 last:mb-0">
                <strong class="text-sm">{{ group.name }}</strong>
                <small class="text-xs text-fg-muted"> {{ group.minSelect }}-{{ group.maxSelect }}</small>
                <div class="mt-1 flex flex-wrap gap-1">
                  <Badge v-for="option in group.options || []" :key="option.id" variant="outline">{{ option.skuId }} · {{ money(option.priceDeltaAmount) }}<template v-if="option.isDefault"> · 默认</template></Badge>
                </div>
                <div class="mt-1 flex flex-wrap gap-1">
                  <Button v-if="canWrite" variant="ghost" size="sm" @click="openComboOption(group.id)">添加选项</Button>
                  <Button v-if="canWrite" variant="ghost" size="sm" @click="openComboGroup(combo.id, group)">编辑分组</Button>
                </div>
              </div>
              <Button v-if="canWrite" variant="ghost" size="sm" @click="openComboGroup(combo.id)">添加分组</Button>
            </TableCell>
            <TableCell><DsStatusTag :tone="combo.status===1 ? 'success' : 'neutral'">{{ statusLabel(combo.status) }}</DsStatusTag></TableCell>
            <TableCell v-if="canWrite">
              <div class="flex flex-wrap gap-1">
                <Button variant="ghost" size="sm" @click="openCombo(combo)">编辑</Button>
                <Button variant="ghost" size="sm" @click="toggleStatus('combo', combo.id, combo.status)">{{ combo.status===1 ? '停用' : '启用' }}</Button>
              </div>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
      <div v-if="loading && !combos.length" class="flex items-center justify-center gap-2 px-4 py-12 text-sm text-fg-muted"><LoaderCircle class="animate-spin motion-reduce:animate-none" />正在载入套餐…</div>
      <div v-else-if="!combos.length" class="flex flex-col items-center gap-3 px-4 py-12 text-center text-sm text-fg-muted">
        <span>还没有套餐。请先新建类型为套餐的商品，再在这里关联分组和选项。</span>
        <Button v-if="canWrite" :disabled="saving" @click="openCombo()"><Plus :size="16" />新建套餐</Button>
      </div>
      <footer v-if="comboTotal" class="flex items-center justify-between border-t border-border px-4 py-3 text-sm text-fg-muted">
        <span>共 {{ comboTotal }} 个套餐 · 第 {{ page }}/{{ comboPages }} 页</span>
        <div class="flex gap-2">
          <Button variant="outline" size="sm" :disabled="loading||page<=1" @click="page--; load()">上一页</Button>
          <Button variant="outline" size="sm" :disabled="loading||page>=comboPages" @click="page++; load()">下一页</Button>
        </div>
      </footer>
    </div>

    <div v-else class="grid gap-4 lg:grid-cols-2">
      <section class="rounded-ds-lg border border-border bg-surface p-4 shadow-card">
        <header class="mb-3">
          <h2 class="m-0 text-base font-semibold">草稿预览</h2>
          <p class="m-0 mt-1 text-sm text-fg-muted">以下是当前草稿菜单，发布前不会出现在收银台。</p>
        </header>
        <div v-if="loading && !draft" class="flex items-center justify-center gap-2 py-10 text-sm text-fg-muted"><LoaderCircle class="animate-spin motion-reduce:animate-none" />正在载入草稿…</div>
        <div v-else-if="!draftCategories.length" class="py-10 text-center text-sm text-fg-muted">草稿中还没有可发布的分类或商品。</div>
        <div v-else class="grid gap-4">
          <article v-for="category in draftCategories" :key="category.id">
            <strong class="text-sm">{{ category.name }}</strong>
            <div v-for="product in category.products || []" :key="product.id" class="mt-2 rounded-ds-md bg-surface-secondary px-3 py-2">
              <div class="text-sm">{{ product.name }} · {{ typeLabel(product.productType || 'standard') }}</div>
              <div class="mt-1 flex flex-wrap gap-1">
                <Badge v-for="sku in product.skus || []" :key="sku.id" variant="secondary">{{ sku.name }} {{ money(sku.finalPriceAmount) }} · {{ sku.available ? '可售' : '沽清' }}</Badge>
              </div>
            </div>
          </article>
        </div>
      </section>
      <section class="overflow-hidden rounded-ds-lg border border-border bg-surface shadow-card">
        <header class="border-b border-border px-4 py-3">
          <h2 class="m-0 text-base font-semibold">发布记录</h2>
        </header>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>版本</TableHead>
              <TableHead>发布时间</TableHead>
              <TableHead>发布人</TableHead>
              <TableHead>快照校验</TableHead>
              <TableHead class="w-[1%]" />
            </TableRow>
          </TableHeader>
          <TableBody>
            <TableRow v-for="item in publications" :key="item.id">
              <TableCell>第 {{ item.version }} 版</TableCell>
              <TableCell>{{ formatTime(item.publishedAt) }}</TableCell>
              <TableCell>{{ item.publishedBy || item.platformPublishedBy || '—' }}</TableCell>
              <TableCell><small class="break-all text-xs text-fg-muted">{{ item.snapshotSha256 }}</small></TableCell>
              <TableCell><Button variant="ghost" size="sm" @click="viewVersion(item.version)">查看</Button></TableCell>
            </TableRow>
          </TableBody>
        </Table>
        <div v-if="!publications.length && !loading" class="px-4 py-10 text-center text-sm text-fg-muted">还没有发布记录。</div>
        <footer v-if="publicationTotal" class="flex items-center justify-between border-t border-border px-4 py-3 text-sm text-fg-muted">
          <span>共 {{ publicationTotal }} 个版本 · 第 {{ publicationPage }}/{{ publicationPages }} 页</span>
          <div class="flex gap-2">
            <Button variant="outline" size="sm" :disabled="loading||publicationPage<=1" @click="publicationPage--; load()">上一页</Button>
            <Button variant="outline" size="sm" :disabled="loading||publicationPage>=publicationPages" @click="publicationPage++; load()">下一页</Button>
          </div>
        </footer>
      </section>
    </div>

    <Dialog :open="Boolean(deletingProduct)" @update:open="(v: boolean) => { if (!v) closeDeleteProduct() }">
      <DialogContent class="sm:max-w-md">
        <DialogHeader>
          <DialogTitle>删除商品</DialogTitle>
          <DialogDescription>确认删除「{{ deletingProduct?.name }}」？删除后不可恢复。若该商品已被订单引用，系统将拒绝删除，请改为停用。</DialogDescription>
        </DialogHeader>
        <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
        <DialogFooter>
          <Button type="button" variant="outline" :disabled="saving" @click="closeDeleteProduct()">取消</Button>
          <Button type="button" variant="destructive" :disabled="saving" @click="confirmDeleteProduct()">确认删除</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <Dialog :open="Boolean(historical)" @update:open="(v: boolean) => { if (!v) historical=null }">
      <DialogContent class="max-h-[90vh] overflow-y-auto sm:max-w-2xl">
        <DialogHeader>
          <DialogTitle>第 {{ historical?.version }} 版（只读）</DialogTitle>
          <DialogDescription>这是发布时冻结的快照，不会叠加之后的临时沽清。</DialogDescription>
        </DialogHeader>
        <pre class="max-h-[60vh] overflow-auto rounded-ds-md bg-surface-secondary p-3 text-xs text-fg">{{ historical ? JSON.stringify(historical.snapshot, null, 2) : '' }}</pre>
      </DialogContent>
    </Dialog>

    <Dialog :open="dialog==='bind' && Boolean(bindProduct)" @update:open="(v: boolean) => { if (!v) dialog=null }">
      <DialogContent class="max-h-[90vh] overflow-y-auto sm:max-w-lg">
        <DialogHeader>
          <DialogTitle>{{ bindProduct?.name }} · 规格与加料</DialogTitle>
          <DialogDescription>绑定后需要重新发布菜单，收银台才会看到最新规格和加料。</DialogDescription>
        </DialogHeader>
        <h3 class="m-0 text-sm font-semibold">规格组</h3>
        <div class="grid gap-2">
          <div v-for="group in specGroups.filter((item) => item.status===1)" :key="group.id" class="flex items-center justify-between gap-2 rounded-ds-md border border-border px-3 py-2">
            <div>
              <strong class="text-sm">{{ group.name }}</strong>
              <small class="block text-xs text-fg-muted">{{ group.code }}</small>
            </div>
            <DsStatusTag v-if="bindProduct?.specGroups?.some((item) => item.specGroupId===group.id)" tone="success">已绑定</DsStatusTag>
            <Button v-else variant="outline" size="sm" :disabled="saving" @click="bindSpec(group.id)">绑定</Button>
          </div>
        </div>
        <h3 class="m-0 text-sm font-semibold">加料组</h3>
        <div class="grid gap-2">
          <div v-for="group in modifierGroups.filter((item) => item.status===1)" :key="group.id" class="flex items-center justify-between gap-2 rounded-ds-md border border-border px-3 py-2">
            <div>
              <strong class="text-sm">{{ group.name }}</strong>
              <small class="block text-xs text-fg-muted">{{ group.code }}</small>
            </div>
            <DsStatusTag v-if="bindProduct?.modifierGroups?.some((item) => item.modifierGroupId===group.id)" tone="success">已绑定</DsStatusTag>
            <Button v-else variant="outline" size="sm" :disabled="saving" @click="bindModifier(group.id)">绑定</Button>
          </div>
        </div>
        <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
        <DialogFooter>
          <Button type="button" variant="outline" @click="dialog=null">关闭</Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>

    <Dialog :open="Boolean(dialog && dialog!=='bind')" @update:open="(v: boolean) => { if (!v) dialog=null }">
      <DialogContent class="max-h-[90vh] overflow-y-auto sm:max-w-md">
        <form class="grid gap-4" @submit.prevent="dialog==='category'?saveCategory():dialog==='product'?saveProduct():dialog==='sku'?saveSKU():dialog==='override'?saveOverride():dialog==='spec'?saveSpec():dialog==='specValue'?saveSpecValue():dialog==='modifierGroup'?saveModifierGroup():dialog==='modifier'?saveModifier():dialog==='combo'?saveCombo():dialog==='comboGroup'?saveComboGroup():saveComboOption()">
          <DialogHeader>
            <DialogTitle>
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
            </DialogTitle>
          </DialogHeader>
          <template v-if="dialog==='category'">
            <div class="grid gap-2">
              <Label>上级分类</Label>
              <Select :model-value="categoryForm.parentId || 'none'" @update:model-value="(v) => (categoryForm.parentId = v === 'none' ? '' : String(v ?? ''))">
                <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="none">无（顶级分类）</SelectItem>
                  <SelectItem v-for="item in categories.filter((category) => category.id !== editingId)" :key="item.id" :value="item.id">{{ item.name }}</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div class="grid gap-2"><Label>编码</Label><Input v-model="categoryForm.code" maxlength="64" required /></div>
            <div class="grid gap-2"><Label>名称</Label><Input v-model="categoryForm.name" maxlength="128" required /></div>
            <div class="grid gap-2"><Label>说明</Label><Input v-model="categoryForm.description" maxlength="500" /></div>
            <div class="grid gap-2"><Label>排序</Label><Input v-model="categoryForm.sortOrder" inputmode="numeric" /></div>
          </template>
          <template v-else-if="dialog==='product'">
            <div class="grid gap-2">
              <Label>分类</Label>
              <Select :model-value="productForm.categoryId || undefined" required @update:model-value="(v) => (productForm.categoryId = String(v ?? ''))">
                <SelectTrigger class="w-full"><SelectValue placeholder="请选择分类" /></SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="item in categories" :key="item.id" :value="item.id">{{ item.name }}</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div class="grid gap-2"><Label>编码</Label><Input v-model="productForm.code" maxlength="64" required /></div>
            <div class="grid gap-2"><Label>名称</Label><Input v-model="productForm.name" maxlength="128" required /></div>
            <div class="grid gap-2">
              <Label>类型</Label>
              <Select :model-value="productForm.productType" @update:model-value="(v) => (productForm.productType = String(v) as typeof productForm.productType)">
                <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="standard">普通商品</SelectItem>
                  <SelectItem value="combo">套餐</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div class="grid gap-2"><Label>说明</Label><Input v-model="productForm.description" maxlength="1000" /></div>
            <div class="grid gap-2"><Label>排序</Label><Input v-model="productForm.sortOrder" inputmode="numeric" /></div>
          </template>
          <template v-else-if="dialog==='sku'">
            <div class="grid gap-2"><Label>编码</Label><Input v-model="skuForm.code" maxlength="64" required /></div>
            <div class="grid gap-2"><Label>名称</Label><Input v-model="skuForm.name" maxlength="128" required /></div>
            <div class="grid gap-2"><Label>条码</Label><Input v-model="skuForm.barcode" maxlength="64" /></div>
            <div class="grid gap-2"><Label>售价（元）</Label><Input v-model="skuForm.price" inputmode="decimal" required /></div>
            <div class="grid gap-2"><Label>成本（元，可空）</Label><Input v-model="skuForm.cost" inputmode="decimal" /></div>
            <label class="flex items-center gap-2 text-sm">
              <Checkbox :checked="skuForm.isDefault" @update:checked="(v) => (skuForm.isDefault = v === true)" />默认 SKU
            </label>
            <div class="grid gap-2"><Label>排序</Label><Input v-model="skuForm.sortOrder" inputmode="numeric" /></div>
          </template>
          <template v-else-if="dialog==='override'">
            <DialogDescription class="p-0">留空并勾选“沿用目录售价”即清除门店售价覆盖。临时沽清请在商品列表中操作，不必重新发布菜单。</DialogDescription>
            <label class="flex items-center gap-2 text-sm">
              <Checkbox :checked="overrideForm.inheritPrice" @update:checked="(v) => (overrideForm.inheritPrice = v === true)" />沿用目录售价
            </label>
            <div class="grid gap-2"><Label>门店售价（元）</Label><Input v-model="overrideForm.price" inputmode="decimal" :disabled="overrideForm.inheritPrice" /></div>
          </template>
          <template v-else-if="dialog==='spec'">
            <div class="grid gap-2"><Label>编码</Label><Input v-model="specForm.code" maxlength="64" required /></div>
            <div class="grid gap-2"><Label>名称</Label><Input v-model="specForm.name" maxlength="128" required /></div>
            <div class="grid gap-2">
              <Label>选择方式</Label>
              <Select :model-value="specForm.selectionMode" @update:model-value="(v) => (specForm.selectionMode = String(v) as typeof specForm.selectionMode)">
                <SelectTrigger class="w-full"><SelectValue /></SelectTrigger>
                <SelectContent>
                  <SelectItem value="single">单选</SelectItem>
                  <SelectItem value="multiple">多选</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div class="grid gap-2"><Label>最少选择</Label><Input v-model="specForm.minSelect" inputmode="numeric" /></div>
            <div class="grid gap-2"><Label>最多选择</Label><Input v-model="specForm.maxSelect" inputmode="numeric" /></div>
            <div class="grid gap-2"><Label>排序</Label><Input v-model="specForm.sortOrder" inputmode="numeric" /></div>
          </template>
          <template v-else-if="dialog==='specValue'">
            <div class="grid gap-2"><Label>编码</Label><Input v-model="specValueForm.code" maxlength="64" required /></div>
            <div class="grid gap-2"><Label>名称</Label><Input v-model="specValueForm.name" maxlength="128" required /></div>
            <div class="grid gap-2"><Label>排序</Label><Input v-model="specValueForm.sortOrder" inputmode="numeric" /></div>
          </template>
          <template v-else-if="dialog==='modifierGroup'">
            <div class="grid gap-2"><Label>编码</Label><Input v-model="modifierGroupForm.code" maxlength="64" required /></div>
            <div class="grid gap-2"><Label>名称</Label><Input v-model="modifierGroupForm.name" maxlength="128" required /></div>
            <div class="grid gap-2"><Label>最少选择</Label><Input v-model="modifierGroupForm.minSelect" inputmode="numeric" /></div>
            <div class="grid gap-2"><Label>最多选择</Label><Input v-model="modifierGroupForm.maxSelect" inputmode="numeric" /></div>
            <label class="flex items-center gap-2 text-sm">
              <Checkbox :checked="modifierGroupForm.allowRepeat" @update:checked="(v) => (modifierGroupForm.allowRepeat = v === true)" />允许重复选择
            </label>
            <div class="grid gap-2"><Label>排序</Label><Input v-model="modifierGroupForm.sortOrder" inputmode="numeric" /></div>
          </template>
          <template v-else-if="dialog==='modifier'">
            <div class="grid gap-2"><Label>编码</Label><Input v-model="modifierForm.code" maxlength="64" required /></div>
            <div class="grid gap-2"><Label>名称</Label><Input v-model="modifierForm.name" maxlength="128" required /></div>
            <div class="grid gap-2"><Label>加价（元）</Label><Input v-model="modifierForm.price" inputmode="decimal" required /></div>
            <div class="grid gap-2"><Label>排序</Label><Input v-model="modifierForm.sortOrder" inputmode="numeric" /></div>
          </template>
          <template v-else-if="dialog==='combo'">
            <div class="grid gap-2">
              <Label>套餐商品</Label>
              <Select :model-value="comboForm.productId || undefined" :disabled="Boolean(editingId)" required @update:model-value="(v) => (comboForm.productId = String(v ?? ''))">
                <SelectTrigger class="w-full"><SelectValue placeholder="请选择类型为套餐的商品" /></SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="item in products.filter((product) => product.productType==='combo')" :key="item.id" :value="item.id">{{ item.name }} · {{ item.code }}</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div class="grid gap-2"><Label>编码</Label><Input v-model="comboForm.code" maxlength="64" required /></div>
            <div class="grid gap-2"><Label>名称</Label><Input v-model="comboForm.name" maxlength="128" required /></div>
          </template>
          <template v-else-if="dialog==='comboGroup'">
            <div class="grid gap-2"><Label>名称</Label><Input v-model="comboGroupForm.name" maxlength="128" required /></div>
            <div class="grid gap-2"><Label>最少选择</Label><Input v-model="comboGroupForm.minSelect" inputmode="numeric" /></div>
            <div class="grid gap-2"><Label>最多选择</Label><Input v-model="comboGroupForm.maxSelect" inputmode="numeric" /></div>
            <div class="grid gap-2"><Label>排序</Label><Input v-model="comboGroupForm.sortOrder" inputmode="numeric" /></div>
          </template>
          <template v-else>
            <div class="grid gap-2">
              <Label>选项 SKU</Label>
              <Select :model-value="comboOptionForm.skuId || undefined" required @update:model-value="(v) => (comboOptionForm.skuId = String(v ?? ''))">
                <SelectTrigger class="w-full"><SelectValue placeholder="请选择可加入套餐的 SKU" /></SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="sku in products.flatMap((product) => (product.skus || []).map((item) => ({ ...item, productName: product.name })))" :key="sku.id" :value="sku.id">{{ sku.productName }} · {{ sku.name }} · {{ sku.code }}</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div class="grid gap-2"><Label>加价（元）</Label><Input v-model="comboOptionForm.priceDelta" inputmode="decimal" required /></div>
            <label class="flex items-center gap-2 text-sm">
              <Checkbox :checked="comboOptionForm.isDefault" @update:checked="(v) => (comboOptionForm.isDefault = v === true)" />默认选项
            </label>
            <div class="grid gap-2"><Label>排序</Label><Input v-model="comboOptionForm.sortOrder" inputmode="numeric" /></div>
          </template>
          <Alert v-if="error" variant="destructive"><AlertTriangle :size="16" /><AlertDescription>{{ error }}</AlertDescription></Alert>
          <DialogFooter>
            <Button type="button" variant="outline" @click="dialog=null">取消</Button>
            <Button type="submit" :disabled="saving">保存</Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  </section>
</template>

