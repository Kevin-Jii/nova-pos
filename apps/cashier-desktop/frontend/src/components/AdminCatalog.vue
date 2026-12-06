<script setup lang="ts">
import { Input } from '@/components/ui/input'
import { Label } from '@/components/ui/label'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Badge } from '@/components/ui/badge'
import { Checkbox } from '@/components/ui/checkbox'
import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator, DropdownMenuTrigger } from '@/components/ui/dropdown-menu'
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { Table, TableBody, TableCell, TableHead, TableHeader, TableRow } from '@/components/ui/table'
import { DsButton, DsDataTable, DsDialog, DsPagination, DsSegmented, DsStatusTag } from '@/design-system/components'
import type { DsTableColumn } from '@/design-system/components'
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { AlertTriangle, LoaderCircle, MoreHorizontal, Package, Pencil, Plus, Power, RefreshCw, Search, Trash2 } from '@lucide/vue'
import { desktop } from '../api/desktop'
import { usePermission } from '../composables/usePermission'
import type {
  CatalogCategoryDTO, CatalogComboDTO, CatalogComboItemDTO, CatalogListInput, CatalogModifierGroupDTO, CatalogUnitDTO,
  CatalogProductDetailDTO, CatalogProductListItemDTO, CatalogSKUDTO, CatalogSKUStockDTO,
  CatalogSpecGroupDTO, CatalogStockMovementDTO,
  DraftMenuDTO, MenuPublicationSummaryDTO,
} from '../types/desktop'

const props = defineProps<{
  permissions: string[]
  storeName?: string
}>()
const emit = defineEmits<{ (event: 'catalog-changed'): void }>()

type Tab = 'products' | 'specs' | 'modifiers' | 'combos' | 'units' | 'menu'
const tab = ref<Tab>('products')
const tabOptions = [
  { value: 'products', label: '商品' },
  { value: 'specs', label: '规格' },
  { value: 'modifiers', label: '加料' },
  { value: 'combos', label: '套餐' },
  { value: 'units', label: '单位' },
  { value: 'menu', label: '菜单发布' },
]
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
const units = ref<CatalogUnitDTO[]>([])
const unitDialogOpen = ref(false)
const deletingUnit = ref<CatalogUnitDTO | null>(null)
const deletingCategory = ref<CatalogCategoryDTO | null>(null)
const draft = ref<DraftMenuDTO | null>(null)
const publications = ref<MenuPublicationSummaryDTO[]>([])
const publicationTotal = ref(0)
const publicationPage = ref(1)
const historical = ref<{ version: number; snapshot: unknown } | null>(null)
const bindProduct = ref<CatalogProductDetailDTO | null>(null)
const pendingCreateProduct = ref(false)
const deletingProduct = ref<CatalogProductListItemDTO | null>(null)

/** 商品编辑抽屉：一次打开商品详情、SKU、库存与套餐构成。 */
const editor = ref<CatalogProductDetailDTO | null>(null)
const editorSkuId = ref('')
const editorSkuFormVisible = ref(false)
const stockMap = ref<Record<string, CatalogSKUStockDTO>>({})
const stockSku = ref<CatalogSKUDTO | null>(null)
const stockForm = reactive({ trackStock: false, qty: '0', warn: '', remark: '' })
const movements = ref<CatalogStockMovementDTO[]>([])
const comboItemForm = reactive({ skuId: '', quantity: '1' })
const comboPriceForm = reactive({ price: '' })
const unitForm = reactive({ name: '', sortOrder: '0' })

const dialog = ref<'product' | 'sku' | 'override' | 'spec' | 'specValue' | 'modifierGroup' | 'modifier' | 'combo' | 'comboGroup' | 'comboOption' | 'bind' | null>(null)
const categoryDialogOpen = ref(false)
const editingId = ref('')
const productForm = reactive({ categoryId: '', code: '', name: '', description: '', productType: 'standard', unitId: '', sortOrder: '0' })
const categoryForm = reactive({ parentId: '', code: '', name: '', description: '', sortOrder: '0' })
const skuForm = reactive({ productId: '', code: '', name: '', barcode: '', quantity: '', unitId: '', price: '', cost: '', isDefault: false, sortOrder: '0' })
const overrideForm = reactive({ skuId: '', price: '', inheritPrice: true })
const specForm = reactive({ code: '', name: '', selectionMode: 'single', minSelect: '1', maxSelect: '1', sortOrder: '0' })
const specValueForm = reactive({ specGroupId: '', code: '', name: '', sortOrder: '0' })
const modifierGroupForm = reactive({ code: '', name: '', minSelect: '0', maxSelect: '1', allowRepeat: false, sortOrder: '0' })
const modifierForm = reactive({ modifierGroupId: '', code: '', name: '', price: '0.00', sortOrder: '0' })
const comboForm = reactive({ productId: '', code: '', name: '', price: '', categoryId: '' })
const comboGroupForm = reactive({ comboId: '', name: '', minSelect: '1', maxSelect: '1', sortOrder: '0' })
const comboOptionForm = reactive({ groupId: '', skuId: '', priceDelta: '0.00', isDefault: false, sortOrder: '0' })

const { can } = usePermission()
const canWrite = computed(() => can('catalog.write'))
const productColumns = computed<DsTableColumn[]>(() => {
  const columns: DsTableColumn[] = [
    { key: 'name', label: '商品' },
    { key: 'skus', label: 'SKU / 售价' },
    { key: 'stock', label: '库存', class: 'w-[150px]' },
    { key: 'status', label: '状态', class: 'w-[92px]' },
  ]
  if (canWrite.value) columns.push({ key: 'actions', label: '操作', class: 'w-[150px]' })
  return columns
})
const comboColumns = computed<DsTableColumn[]>(() => {
  const columns: DsTableColumn[] = [
    { key: 'name', label: '套餐' },
    { key: 'price', label: '套餐价', class: 'w-[110px]' },
    { key: 'groups', label: '打包组成' },
    { key: 'status', label: '状态', class: 'w-[92px]' },
  ]
  if (canWrite.value) columns.push({ key: 'actions', label: '操作', class: 'w-[130px]' })
  return columns
})
const unitColumns = computed<DsTableColumn[]>(() => {
  const columns: DsTableColumn[] = [
    { key: 'name', label: '单位' },
    { key: 'status', label: '状态', class: 'w-[92px]' },
  ]
  if (canWrite.value) columns.push({ key: 'actions', label: '操作', class: 'w-[150px]' })
  return columns
})
const publicationColumns: DsTableColumn[] = [
  { key: 'version', label: '版本' },
  { key: 'publishedAt', label: '发布时间' },
  { key: 'publishedBy', label: '发布人' },
  { key: 'snapshotSha256', label: '快照校验' },
  { key: 'actions', label: '', class: 'w-[1%]' },
]
/** 切换商品或套餐列表页码并重新加载。 */
function goToListPage(next: number) {
  page.value = next
  return load()
}
/** 切换发布记录页码并重新加载。 */
function goToPublicationPage(next: number) {
  publicationPage.value = next
  return load()
}

const canPublish = computed(() => can('catalog.publish'))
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
/** 当前列表中各分类的商品数（按已加载的商品行统计）。 */
const categoryCounts = computed(() => {
  const counts = new Map<string, number>()
  for (const product of products.value) counts.set(product.categoryId, (counts.get(product.categoryId) ?? 0) + 1)
  return counts
})
/** 格式化库存数量，最多 3 位小数并去掉尾随零。 */
function qtyText(value: number | undefined | null) {
  if (value == null || Number.isNaN(value)) return '—'
  return String(Math.round(value * 1000) / 1000)
}
/** 返回 SKU 的数量展示，如「80克」；未设置数量时为空字符串。 */
function skuQuantityText(sku: { quantityValue?: number | null; unitName?: string }, unitName?: string) {
  if (sku.quantityValue == null) return ''
  const unit = sku.unitName || unitName || ''
  return unit ? `${unit} * ${qtyText(sku.quantityValue)}` : qtyText(sku.quantityValue)
}
/** SKU 规格名预览：与服务端一致的「单位 * 数量」拼法，如 360g * 1。 */
function skuNamePreview(quantity: string, unitName: string) {
  const qty = quantity.trim()
  if (qty && unitName) return `${unitName} * ${qty}`
  if (unitName) return unitName
  if (qty) return qty
  return '默认规格'
}
/** 按商品 ID 查单位名（SKU 表单的数量单位提示用）。 */
function productUnitName(productId: string) {
  return products.value.find((product) => product.id === productId)?.unitName || editor.value?.unitName || ''
}
/** 按商品 ID 查单位 ID（SKU 表单打开时默认继承商品单位用）。 */
function productUnitId(productId: string) {
  return products.value.find((product) => product.id === productId)?.unitId || editor.value?.unitId || ''
}
/** 按单位 ID 查单位名（SKU 表单的规格预览用）。 */
function unitNameById(unitId: string) {
  return units.value.find((unit) => unit.id === unitId)?.name || ''
}
/** 返回 SKU 的库存摘要：未跟踪时为空字符串。 */
function skuStockText(sku: CatalogSKUDTO) {
  const stock = stockMap.value[sku.id]
  if (!stock?.trackStock) return ''
  if (stock.stockQty <= 0) return '已售罄'
  const warn = stock.warnQty != null && stock.stockQty <= stock.warnQty ? ' · 偏低' : ''
  return `剩 ${qtyText(stock.stockQty)}${warn}`
}
/** 返回商品行的库存摘要。 */
function productStockText(row: CatalogProductListItemDTO) {
  const tracked = (row.skus || []).map((sku) => ({ sku, stock: stockMap.value[sku.id] })).filter((entry) => entry.stock?.trackStock)
  if (!tracked.length) return '不跟踪'
  if (tracked.every((entry) => (entry.stock?.stockQty ?? 0) <= 0)) return '全部售罄'
  const min = Math.min(...tracked.map((entry) => entry.stock?.stockQty ?? 0))
  return `最低剩 ${qtyText(min)}`
}
/** 批量加载一组 SKU 的门店库存到本地缓存。 */
async function loadStocks(skus: CatalogSKUDTO[]) {
  const missing = skus.filter((sku) => !(sku.id in stockMap.value))
  if (!missing.length) return
  const results = await Promise.all(missing.map(async (sku) => {
    try {
      return [sku.id, await desktop.getCatalogSKUStock(sku.id)] as const
    } catch {
      return null
    }
  }))
  const next = { ...stockMap.value }
  for (const entry of results) if (entry) next[entry[0]] = entry[1]
  stockMap.value = next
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
  void loadStocks(products.value.flatMap((item) => item.skus || []))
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
/** 加载商品单位主数据。 */
async function loadUnits() {
  const result = await desktop.listCatalogUnits()
  units.value = result.items ?? []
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
      await Promise.all([loadCategories(), loadProducts(), loadUnits()])
    } else if (tab.value === 'units') {
      await loadUnits()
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
  categoryDialogOpen.value = true
}
/** 打开商品编辑对话框。新建商品恒为普通商品，编码由服务端生成，不在前端维护。 */
function openProduct(item?: CatalogProductListItemDTO | CatalogProductDetailDTO) {
  editingId.value = item?.id || ''
  productForm.categoryId = item?.categoryId || categoryFilter.value || categories.value[0]?.id || ''
  productForm.code = item?.code || ''
  productForm.name = item?.name || ''
  productForm.description = item?.description || ''
  productForm.productType = item?.productType || 'standard'
  productForm.unitId = item?.unitId || ''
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
  skuForm.quantity = item?.quantityValue == null ? '' : qtyText(item.quantityValue)
  skuForm.unitId = item?.unitId || productUnitId(productId)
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
/** 打开套餐对话框。新建时只问名称、所属分类与套餐价，组成在创建后进入编辑抽屉添加。 */
function openCombo(item?: CatalogComboDTO) {
  editingId.value = item?.id || ''
  comboForm.productId = item?.productId || ''
  comboForm.code = item?.code || ''
  comboForm.name = item?.name || ''
  comboForm.price = item ? fenToYuan(item.priceAmount) : ''
  comboForm.categoryId = item ? '' : (categoryFilter.value || categories.value[0]?.id || '')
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

/** 保存商品分类。新建时不传编码，由服务端自动生成。 */
async function saveCategory() {
  const sortOrder = Number(categoryForm.sortOrder || 0)
  const input = { parentId: categoryForm.parentId || undefined, code: categoryForm.code.trim(), name: categoryForm.name.trim(), description: categoryForm.description, sortOrder }
  const creating = !editingId.value
  const continueToProduct = creating && pendingCreateProduct.value
  saving.value = true
  error.value = ''
  notice.value = ''
  try {
    if (editingId.value) await desktop.updateCatalogCategory(editingId.value, input)
    else await desktop.createCatalogCategory(input)
    categoryDialogOpen.value = false
    notice.value = creating ? '分类已创建' : '分类已更新'
    await load()
    if (continueToProduct) {
      pendingCreateProduct.value = false
      openProduct()
    }
  } catch (err) {
    error.value = messageOf(err)
  } finally {
    saving.value = false
  }
}
/** 保存商品。编码由服务端生成；单位按 unitId 引用主数据。 */
async function saveProduct() {
  const input = { categoryId: productForm.categoryId, code: productForm.code.trim(), name: productForm.name.trim(), description: productForm.description, productType: editingId.value ? productForm.productType : 'standard', unitName: '', unitId: productForm.unitId || undefined, sortOrder: Number(productForm.sortOrder || 0) }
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
    notice.value = '商品已创建，请维护 SKU 的数量与售价'
    openSKU(created.id)
  } catch (err) {
    error.value = messageOf(err)
  } finally {
    saving.value = false
  }
}
/** 解析 SKU 数量输入：空表示未设置，非法时写入 error 并返回 undefined。 */
function parseSkuQuantity(): number | null | undefined {
  const raw = skuForm.quantity.trim()
  if (raw === '') return null
  const value = Number(raw)
  if (Number.isNaN(value) || value <= 0) {
    error.value = '数量必须是大于 0 的数字，最多 3 位小数'
    return undefined
  }
  return value
}
/** 保存 SKU。 */
function saveSKU() {
  const priceAmount = parseYuan(skuForm.price)
  const costAmount = skuForm.cost.trim() === '' ? null : parseYuan(skuForm.cost)
  if (priceAmount == null || (skuForm.cost.trim() !== '' && costAmount == null)) {
    error.value = '请输入有效的金额，最多两位小数'
    return
  }
  const quantityValue = parseSkuQuantity()
  if (quantityValue === undefined) return
  // 编码、条码、名称由服务端自动生成/派生，前端只维护数量、单位、售价和成本价。
  const input = { productId: skuForm.productId, code: '', name: '', barcode: '', quantityValue, unitId: skuForm.unitId, priceAmount, costAmount, isDefault: skuForm.isDefault, sortOrder: Number(skuForm.sortOrder || 0) }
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
/** 保存套餐。新建时先建套餐商品（类型 combo）再建套餐记录，成功后打开编辑抽屉添加打包组成。 */
async function saveCombo() {
  let priceAmount: number | null = null
  if (comboForm.price.trim() !== '') {
    priceAmount = parseYuan(comboForm.price)
    if (priceAmount == null) {
      error.value = '请输入有效的套餐价，最多两位小数'
      return
    }
  }
  if (editingId.value) {
    const input = { productId: comboForm.productId, code: comboForm.code.trim(), name: comboForm.name.trim(), priceAmount }
    return run(async () => {
      await desktop.updateCatalogCombo(editingId.value, input)
    }, '套餐已保存')
  }
  if (!comboForm.categoryId) {
    error.value = '请先选择套餐所属分类'
    return
  }
  saving.value = true
  error.value = ''
  notice.value = ''
  try {
    const product = await desktop.createCatalogProduct({ categoryId: comboForm.categoryId, code: '', name: comboForm.name.trim(), description: '', productType: 'combo', unitName: '', sortOrder: 0 })
    await desktop.createCatalogCombo({ productId: product.id, code: '', name: comboForm.name.trim(), priceAmount })
    dialog.value = null
    notice.value = '套餐已创建，请添加打包组成'
    await load()
    await openEditor(product.id)
  } catch (err) {
    error.value = messageOf(err)
  } finally {
    saving.value = false
  }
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

/** 打开单位编辑对话框。 */
function openUnit(item?: CatalogUnitDTO) {
  editingId.value = item?.id || ''
  unitForm.name = item?.name || ''
  unitForm.sortOrder = String(item?.sortOrder ?? 0)
  unitDialogOpen.value = true
}
/** 保存单位。编码由服务端自动生成。 */
async function saveUnit() {
  const input = { name: unitForm.name.trim(), sortOrder: Number(unitForm.sortOrder || 0) }
  saving.value = true
  error.value = ''
  notice.value = ''
  try {
    if (editingId.value) await desktop.updateCatalogUnit(editingId.value, input)
    else await desktop.createCatalogUnit(input)
    unitDialogOpen.value = false
    notice.value = editingId.value ? '单位已更新' : '单位已创建'
    await load()
  } catch (err) {
    error.value = messageOf(err)
  } finally {
    saving.value = false
  }
}
/** 打开删除单位确认。 */
function askDeleteUnit(unit: CatalogUnitDTO) {
  error.value = ''
  deletingUnit.value = unit
}
/** 确认删除单位。被商品引用的单位由服务端拒绝。 */
async function confirmDeleteUnit() {
  if (!deletingUnit.value) return
  const target = deletingUnit.value
  saving.value = true
  error.value = ''
  try {
    await desktop.deleteCatalogUnit(target.id)
    deletingUnit.value = null
    notice.value = `单位「${target.name}」已删除`
    await load()
  } catch (err) {
    error.value = messageOf(err)
  } finally {
    saving.value = false
  }
}
/** 打开删除分类确认。 */
function askDeleteCategory(category: CatalogCategoryDTO) {
  error.value = ''
  deletingCategory.value = category
}
/** 确认删除分类。分类下有子分类或商品时由服务端拒绝。 */
async function confirmDeleteCategory() {
  if (!deletingCategory.value) return
  const target = deletingCategory.value
  saving.value = true
  error.value = ''
  try {
    await desktop.deleteCatalogCategory(target.id)
    deletingCategory.value = null
    if (categoryFilter.value === target.id) categoryFilter.value = ''
    notice.value = `分类「${target.name}」已删除`
    await load()
  } catch (err) {
    error.value = messageOf(err)
  } finally {
    saving.value = false
  }
}

/** 切换当前记录的启用或停用状态。 */
function toggleStatus(kind: 'category' | 'product' | 'sku' | 'spec' | 'specValue' | 'modifierGroup' | 'modifier' | 'combo' | 'comboOption' | 'unit', id: string, status: number) {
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
    unit: desktop.setCatalogUnitStatus,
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
/** 打开商品编辑抽屉并加载详情、库存与套餐构成。 */
async function openEditor(productId: string) {
  error.value = ''
  try {
    editor.value = await desktop.getCatalogProductDetail(productId)
    productForm.categoryId = editor.value.categoryId
    productForm.code = editor.value.code
    productForm.name = editor.value.name
    productForm.description = editor.value.description
    productForm.productType = editor.value.productType
    productForm.unitId = editor.value.unitId || ''
    productForm.sortOrder = String(editor.value.sortOrder ?? 0)
    editorSkuId.value = ''
    editorSkuFormVisible.value = false
    stockSku.value = null
    movements.value = []
    comboItemForm.skuId = ''
    comboItemForm.quantity = '1'
    comboPriceForm.price = editor.value.combo ? fenToYuan(editor.value.combo.priceAmount) : ''
    await loadStocks(editor.value.skus || [])
    void loadUnits().catch(() => undefined)
    if (editor.value.productType === 'combo') void loadProductOptions()
  } catch (err) {
    error.value = messageOf(err)
  }
}
/** 重新加载抽屉中的商品详情。 */
async function refreshEditor() {
  if (!editor.value) return
  const id = editor.value.id
  editor.value = await desktop.getCatalogProductDetail(id)
  comboPriceForm.price = editor.value.combo ? fenToYuan(editor.value.combo.priceAmount) : ''
  await loadStocks(editor.value.skus || [])
  await load()
}
/** 在抽屉内保存商品基本信息。 */
async function saveEditorProduct() {
  if (!editor.value) return
  saving.value = true
  error.value = ''
  try {
    await desktop.updateCatalogProduct(editor.value.id, {
      categoryId: productForm.categoryId || editor.value.categoryId,
      code: productForm.code.trim(),
      name: productForm.name.trim(),
      description: productForm.description,
      productType: productForm.productType,
      unitName: '',
      unitId: productForm.unitId || undefined,
      sortOrder: Number(productForm.sortOrder || 0),
    })
    notice.value = '商品已更新'
    await refreshEditor()
  } catch (err) {
    error.value = messageOf(err)
  } finally {
    saving.value = false
  }
}
/** 在抽屉内准备新建或编辑 SKU 表单。 */
function editEditorSku(item?: CatalogSKUDTO) {
  if (!editor.value) return
  editorSkuId.value = item?.id || ''
  skuForm.productId = editor.value.id
  skuForm.code = item?.code || ''
  skuForm.name = item?.name || ''
  skuForm.barcode = item?.barcode || ''
  skuForm.quantity = item?.quantityValue == null ? '' : qtyText(item.quantityValue)
  skuForm.unitId = item?.unitId || editor.value.unitId || ''
  skuForm.price = fenToYuan(item?.priceAmount)
  skuForm.cost = item?.costAmount == null ? '' : fenToYuan(item.costAmount)
  skuForm.isDefault = item?.isDefault ?? false
  skuForm.sortOrder = String(item?.sortOrder ?? 0)
  editorSkuFormVisible.value = true
}
/** 在抽屉内保存 SKU 并刷新详情。 */
async function saveEditorSku() {
  const priceAmount = parseYuan(skuForm.price)
  const costAmount = skuForm.cost.trim() === '' ? null : parseYuan(skuForm.cost)
  if (priceAmount == null || (skuForm.cost.trim() !== '' && costAmount == null)) {
    error.value = '请输入有效的金额，最多两位小数'
    return
  }
  const quantityValue = parseSkuQuantity()
  if (quantityValue === undefined) return
  // 编码、条码、名称由服务端自动生成/派生，前端只维护数量、单位、售价和成本价。
  const input = { productId: skuForm.productId, code: '', name: '', barcode: '', quantityValue, unitId: skuForm.unitId, priceAmount, costAmount, isDefault: skuForm.isDefault, sortOrder: Number(skuForm.sortOrder || 0) }
  saving.value = true
  error.value = ''
  try {
    if (editorSkuId.value) await desktop.updateCatalogSKU(editorSkuId.value, input)
    else await desktop.createCatalogSKU(input)
    editorSkuFormVisible.value = false
    notice.value = 'SKU 已保存'
    await refreshEditor()
  } catch (err) {
    error.value = messageOf(err)
  } finally {
    saving.value = false
  }
}
/** 在抽屉内选中一个 SKU 并加载其库存与最近流水。 */
async function selectStockSku(sku: CatalogSKUDTO) {
  stockSku.value = sku
  error.value = ''
  try {
    const stock = await desktop.getCatalogSKUStock(sku.id)
    stockMap.value = { ...stockMap.value, [sku.id]: stock }
    stockForm.trackStock = stock.trackStock
    stockForm.qty = qtyText(stock.stockQty)
    stockForm.warn = stock.warnQty == null ? '' : qtyText(stock.warnQty)
    stockForm.remark = ''
    const page = await desktop.listCatalogStockMovements(sku.id, 1, 10)
    movements.value = page.items ?? []
  } catch (err) {
    error.value = messageOf(err)
  }
}
/** 在抽屉内保存选中 SKU 的库存设置。 */
async function saveStock() {
  if (!stockSku.value) return
  const qty = Number(stockForm.qty)
  const warn = stockForm.warn.trim() === '' ? null : Number(stockForm.warn)
  if (Number.isNaN(qty) || qty < 0 || (warn != null && (Number.isNaN(warn) || warn < 0))) {
    error.value = '库存数量必须是大于等于 0 的数字，最多 3 位小数'
    return
  }
  saving.value = true
  error.value = ''
  try {
    const saved = await desktop.setCatalogSKUStock(stockSku.value.id, { trackStock: stockForm.trackStock, stockQty: qty, warnQty: warn, remark: stockForm.remark.trim() || undefined })
    stockMap.value = { ...stockMap.value, [stockSku.value.id]: saved }
    notice.value = '库存已保存，收银台可售状态将实时更新'
    const page = await desktop.listCatalogStockMovements(stockSku.value.id, 1, 10)
    movements.value = page.items ?? []
    emit('catalog-changed')
  } catch (err) {
    error.value = messageOf(err)
  } finally {
    saving.value = false
  }
}
/** 独立库存弹窗：按商品维护每个 SKU 的默认库存与次日自动补满。 */
const stockDialogProduct = ref<CatalogProductDetailDTO | null>(null)
type StockDialogRow = { sku: CatalogSKUDTO; existed: boolean; trackStock: boolean; currentQty: number; warnQty: number | null; defaultQty: string; autoRefill: boolean }
const stockDialogRows = ref<StockDialogRow[]>([])
/** 打开独立库存弹窗：加载商品详情与各 SKU 的库存设置。 */
async function openStockDialog(product: CatalogProductListItemDTO) {
  error.value = ''
  try {
    const detail = await desktop.getCatalogProductDetail(product.id)
    stockDialogProduct.value = detail
    const skus = detail.skus || []
    await loadStocks(skus)
    stockDialogRows.value = skus.map((sku) => {
      const stock = stockMap.value[sku.id]
      const existed = Boolean(stock?.updatedAt)
      // 从未配置过的 SKU 套用系统默认：默认库存 88、次日自动补满默认勾选、初始库存即 88，不用人工输入。
      const unconfigured = stock?.defaultQty == null && !stock?.autoRefill
      return {
        sku,
        existed,
        trackStock: stock?.trackStock ?? false,
        currentQty: !existed && unconfigured ? 88 : (stock?.stockQty ?? 0),
        warnQty: stock?.warnQty ?? null,
        defaultQty: stock?.defaultQty != null ? qtyText(stock.defaultQty) : (unconfigured ? '88' : ''),
        autoRefill: unconfigured ? true : (stock?.autoRefill ?? false),
      }
    })
  } catch (err) {
    error.value = messageOf(err)
  }
}
/** 保存独立库存弹窗：逐个 SKU 写入默认库存与自动补满；从未建账且未填任何内容的 SKU 跳过，避免误建零库存。 */
async function saveStockDialog() {
  if (!stockDialogProduct.value) return
  const parsedRows = stockDialogRows.value.map((row) => {
    const raw = row.defaultQty.trim()
    // 开着自动补满又清空了默认库存时，按系统默认 88 处理，不用人工再填。
    return { row, parsed: raw === '' ? (row.autoRefill ? 88 : null) : Number(raw) }
  })
  for (const { parsed } of parsedRows) {
    if (parsed != null && (Number.isNaN(parsed) || parsed < 0)) {
      error.value = '默认库存必须是大于等于 0 的数字，最多 3 位小数'
      return
    }
  }
  saving.value = true
  error.value = ''
  try {
    for (const { row, parsed } of parsedRows) {
      if (!row.existed && parsed == null && !row.autoRefill) continue
      const saved = await desktop.setCatalogSKUStock(row.sku.id, {
        trackStock: row.trackStock || parsed != null || row.autoRefill,
        stockQty: row.currentQty,
        warnQty: row.warnQty,
        defaultQty: parsed ?? 0,
        autoRefill: row.autoRefill,
      })
      stockMap.value = { ...stockMap.value, [row.sku.id]: saved }
    }
    stockDialogProduct.value = null
    notice.value = '库存设置已保存'
    emit('catalog-changed')
    await load()
  } catch (err) {
    error.value = messageOf(err)
  } finally {
    saving.value = false
  }
}
/** 库存流水类型的中文标签。 */
function movementLabel(type: string) {
  return type === 'init' ? '建账' : type === 'adjust' ? '盘点调整' : type === 'refill' ? '自动补满' : type === 'deduct' ? '销售扣减' : type === 'return' ? '退货入库' : type
}
/** 在抽屉内保存套餐价（同步写入承载价格的 SKU）。 */
async function saveComboPrice() {
  if (!editor.value?.combo) return
  const priceAmount = parseYuan(comboPriceForm.price)
  if (priceAmount == null) {
    error.value = '请输入有效的套餐价'
    return
  }
  saving.value = true
  error.value = ''
  try {
    await desktop.updateCatalogCombo(editor.value.combo.id, { code: editor.value.combo.code, name: editor.value.combo.name, priceAmount })
    notice.value = '套餐价已保存'
    await refreshEditor()
  } catch (err) {
    error.value = messageOf(err)
  } finally {
    saving.value = false
  }
}
/** 在抽屉内为套餐添加一项打包组成。 */
async function addComboItem() {
  if (!editor.value?.combo) return
  const quantity = Number(comboItemForm.quantity || 0)
  if (!comboItemForm.skuId || !Number.isInteger(quantity) || quantity < 1) {
    error.value = '请选择组成 SKU 并填写大于 0 的数量'
    return
  }
  saving.value = true
  error.value = ''
  try {
    await desktop.createCatalogComboItem(editor.value.combo.id, { skuId: comboItemForm.skuId, quantity, sortOrder: (editor.value.combo.items?.length ?? 0) + 1 })
    comboItemForm.skuId = ''
    comboItemForm.quantity = '1'
    notice.value = '已加入套餐组成'
    await refreshEditor()
  } catch (err) {
    error.value = messageOf(err)
  } finally {
    saving.value = false
  }
}
/** 在抽屉内更新套餐组成项的数量。 */
async function updateComboItemQty(item: CatalogComboItemDTO, raw: string) {
  const quantity = Number(raw || 0)
  if (!Number.isInteger(quantity) || quantity < 1) {
    error.value = '套餐组成数量必须是大于 0 的整数'
    return
  }
  if (quantity === item.quantity) return
  saving.value = true
  error.value = ''
  try {
    await desktop.updateCatalogComboItem(item.id, { skuId: item.skuId, quantity, sortOrder: item.sortOrder })
    await refreshEditor()
  } catch (err) {
    error.value = messageOf(err)
  } finally {
    saving.value = false
  }
}
/** 在抽屉内删除套餐组成项。 */
async function removeComboItem(item: CatalogComboItemDTO) {
  saving.value = true
  error.value = ''
  try {
    await desktop.deleteCatalogComboItem(item.id)
    notice.value = '已移出套餐组成'
    await refreshEditor()
  } catch (err) {
    error.value = messageOf(err)
  } finally {
    saving.value = false
  }
}
/** 可被打包进套餐的 SKU 选项（普通商品的 SKU，排除已加入的）。 */
/** 套餐组成级联选择的状态：分类 → 商品 → 规格（SKU），逐级收窄。 */
const comboPickerCategoryId = ref('')
const comboPickerProductId = ref('')
/** 已加入套餐的 SKU 集合，级联列表里不再出现。 */
const comboUsedSkuIds = computed(() => new Set((editor.value?.combo?.items || []).map((item) => item.skuId)))
/** 级联第一级：含可选商品的分类（普通商品且至少有一个未加入的 SKU）。 */
const comboPickerCategories = computed(() => {
  const ids = new Set(products.value
    .filter((product) => product.productType !== 'combo' && (product.skus || []).some((sku) => !comboUsedSkuIds.value.has(sku.id)))
    .map((product) => product.categoryId))
  return categories.value.filter((category) => ids.has(category.id))
})
/** 级联第二级：所选分类下的可选商品。 */
const comboPickerProducts = computed(() => products.value
  .filter((product) => product.productType !== 'combo' && product.categoryId === comboPickerCategoryId.value
    && (product.skus || []).some((sku) => !comboUsedSkuIds.value.has(sku.id))))
/** 级联第三级：所选商品下未加入套餐的 SKU。 */
const comboPickerSkus = computed(() => {
  const product = products.value.find((item) => item.id === comboPickerProductId.value)
  return (product?.skus || []).filter((sku) => !comboUsedSkuIds.value.has(sku.id))
})
/** 数据变化后把级联选中项修正到第一个可用项，避免停留在已失效的分类/商品上。 */
watch([comboPickerCategories, comboPickerProducts], () => {
  if (!comboPickerCategories.value.some((category) => category.id === comboPickerCategoryId.value))
    comboPickerCategoryId.value = comboPickerCategories.value[0]?.id || ''
  if (!comboPickerProducts.value.some((product) => product.id === comboPickerProductId.value))
    comboPickerProductId.value = comboPickerProducts.value[0]?.id || ''
}, { immediate: true })
/** 级联选择分类时清掉下级的待加入 SKU。 */
function selectComboCategory(categoryId: string) {
  comboPickerCategoryId.value = categoryId
  comboItemForm.skuId = ''
}
/** 级联选择商品时清掉待加入 SKU。 */
function selectComboProduct(productId: string) {
  comboPickerProductId.value = productId
  comboItemForm.skuId = ''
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
    <div class="flex flex-nowrap items-center justify-between gap-3">
      <DsSegmented :model-value="tab" :options="tabOptions" @update:model-value="(v: string) => (tab = v as Tab)" />
      <DsButton v-if="tab === 'menu' && canPublish" :disabled="saving" @click="publish">发布菜单</DsButton>
    </div>
    <div v-if="notice" class="rounded-ds-md border border-success/20 bg-success-subtle px-3 py-2 text-sm text-success">
      {{ notice }}</div>
    <Alert v-if="error" variant="destructive">
      <AlertTriangle :size="16" />
      <AlertDescription>{{ error }}</AlertDescription>
    </Alert>
    <p v-if="!canWrite && tab !== 'menu'" class="m-0 text-sm text-fg-muted">当前账号可以查看商品目录，但不能新建或编辑。</p>
    <p v-else-if="tab === 'menu' && !canPublish" class="m-0 text-sm text-fg-muted">当前账号可以预览草稿和查看版本，但不能发布菜单。</p>
    <div v-if="tab !== 'menu'" class="flex flex-nowrap items-center gap-2">
      <div class="relative w-64 min-w-0 max-w-full shrink">
        <Search :size="16" class="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-fg-placeholder" />
        <Input v-model="keyword" class="pl-9" :placeholder="tab === 'products' ? '搜索名称、编码或条码' : '搜索名称或编码'"
          @keydown.enter.prevent="page = 1; load()" />
      </div>
      <Select :model-value="String(statusFilter)" @update:model-value="(v) => (statusFilter = Number(v))">
        <SelectTrigger class="w-[128px] shrink-0">
          <SelectValue />
        </SelectTrigger>
        <SelectContent>
          <SelectItem value="0">全部状态</SelectItem>
          <SelectItem value="1">已启用</SelectItem>
          <SelectItem value="2">已停用</SelectItem>
        </SelectContent>
      </Select>
      <div class="ml-auto flex shrink-0 items-center gap-2">
        <DsButton variant="secondary" :disabled="loading || saving" @click="load">
          <RefreshCw :size="16" :class="{ 'animate-spin motion-reduce:animate-none': loading }" />刷新
        </DsButton>
        <DsButton v-if="tab === 'products' && canWrite" :disabled="saving || !categoryFilter"
          @click="requestCreateProduct()">
          <Plus :size="16" />新建商品
        </DsButton>
        <DsButton v-else-if="tab === 'specs' && canWrite" :disabled="saving" @click="openSpec()">
          <Plus :size="16" />新建规格组
        </DsButton>
        <DsButton v-else-if="tab === 'modifiers' && canWrite" :disabled="saving" @click="openModifierGroup()">
          <Plus :size="16" />新建加料组
        </DsButton>
        <DsButton v-else-if="tab === 'combos' && canWrite" :disabled="saving" @click="openCombo()">
          <Plus :size="16" />新建套餐
        </DsButton>
        <DsButton v-else-if="tab === 'units' && canWrite" :disabled="saving" @click="openUnit()">
          <Plus :size="16" />新建单位
        </DsButton>
      </div>
    </div>

    <div v-if="tab === 'products'" class="grid min-h-0 flex-1 items-stretch gap-4 xl:grid-cols-[232px_minmax(0,1fr)]">
      <div class="flex min-h-0 flex-col overflow-hidden rounded-ds-lg border border-border bg-surface shadow-card">
        <header class="flex items-center justify-between gap-2 border-b border-border px-3 py-2.5">
          <h2 class="m-0 text-sm font-semibold">商品分类</h2>
          <DsButton v-if="canWrite" variant="ghost" class="h-7 px-2 text-xs" :disabled="saving" @click="openCategory()">
            <Plus :size="14" />新建
          </DsButton>
        </header>
        <nav class="grid min-h-0 flex-1 content-start overflow-y-auto p-1.5">
          <button type="button"
            class="flex h-9 items-center gap-2 rounded-ds-md border-solid px-2.5 text-left text-[13px] transition-colors"
            :class="categoryFilter === '' ? 'border border-primary/30 bg-primary-subtle font-semibold text-primary' : 'border border-transparent text-fg hover:bg-surface-secondary'"
            @click="categoryFilter = ''">
            <span class="h-1.5 w-1.5 shrink-0 rounded-full bg-primary" />
            <span class="min-w-0 flex-1 truncate">全部商品</span>
            <span class="shrink-0 text-xs tabular-nums text-fg-muted">{{ productTotal }}</span>
          </button>
          <div v-for="item in categories" :key="item.id"
            class="group flex h-9 items-center gap-2 rounded-ds-md px-2.5 text-[13px] transition-colors"
            :class="categoryFilter === item.id ? 'bg-primary-subtle font-semibold text-primary' : 'text-fg hover:bg-surface-secondary'">
            <button type="button" class="flex min-w-0 flex-1 items-center gap-2 text-left"
              @click="categoryFilter = item.id">
              <span class="h-1.5 w-1.5 shrink-0 rounded-full"
                :class="item.status === 1 ? 'bg-success' : 'bg-fg-placeholder'" />
              <span class="min-w-0 flex-1 truncate">{{ item.name }}</span>
              <span class="shrink-0 text-xs tabular-nums text-fg-muted">{{ categoryCounts.get(item.id) ?? 0 }}</span>
            </button>
            <span v-if="canWrite" class="hidden shrink-0 items-center gap-0.5 group-hover:flex">
              <button type="button" title="编辑分类"
                class="grid h-6 w-6 place-items-center rounded-ds-sm border border-solid border-transparent text-fg-muted transition-colors hover:bg-surface hover:text-primary"
                @click="openCategory(item)">
                <Pencil :size="13" />
              </button>
              <button type="button" :title="item.status === 1 ? '停用分类' : '启用分类'"
                class="grid h-6 w-6 place-items-center rounded-ds-sm border border-solid border-transparent text-fg-muted transition-colors hover:bg-surface"
                :class="item.status === 1 ? 'hover:text-warning' : 'hover:text-success'"
                @click="toggleStatus('category', item.id, item.status)">
                <Power :size="13" />
              </button>
              <button type="button" title="删除分类"
                class="grid h-6 w-6 place-items-center rounded-ds-sm border border-solid border-transparent text-fg-muted transition-colors hover:bg-surface hover:text-danger"
                @click="askDeleteCategory(item)">
                <Trash2 :size="13" />
              </button>
            </span>
          </div>
        </nav>
        <div v-if="!categories.length && !loading"
          class="flex flex-col items-center gap-3 px-4 py-10 text-center text-sm text-fg-muted">
          <template v-if="canWrite">
            <span>还没有分类，先新建一个分类再添加商品。</span>
            <DsButton :disabled="saving" @click="openCategory()">
              <Plus :size="16" />新建分类
            </DsButton>
          </template>
          <span v-else>还没有分类。当前账号只能查看，不能新建。</span>
        </div>
      </div>
      <DsDataTable fill :columns="productColumns" :rows="products" :loading="loading" loading-title="正在载入商品…"
        :show-pagination="productTotal > 0" empty-description="">
        <template #empty>
          <div class="flex flex-col items-center gap-3 text-sm text-fg-muted">
            <Package :size="18" />
            <span>{{ keyword || statusFilter ? '没有符合条件的商品，试试清除筛选。' : !categoryFilter ? '请先在左侧选择一个分类，再新建商品。' :
              '还没有商品。新建后请继续添加 SKU 和售价。' }}</span>
            <DsButton v-if="canWrite && !keyword && !statusFilter" :disabled="saving || !categoryFilter"
              @click="requestCreateProduct()">
              <Plus :size="16" />新建商品
            </DsButton>
          </div>
        </template>
        <template #cell-name="{ row }">
          <div class="flex items-center gap-2.5">
            <span class="grid h-8 w-8 shrink-0 place-items-center rounded-ds-md bg-primary-subtle text-primary">
              <Package :size="16" />
            </span>
            <div class="min-w-0">
              <strong class="block truncate text-sm text-fg">{{ row.name }}</strong>
              <small class="text-xs text-fg-muted">{{ categoryName(row.categoryId) }}<template
                  v-if="row.productType === 'combo'"> · 套餐</template><template v-if="row.unitName"> · {{ row.unitName
                  }}</template></small>
            </div>
          </div>
        </template>
        <template #cell-skus="{ row }">
          <div v-if="row.skus?.length" class="grid gap-1">
            <div v-for="sku in row.skus" :key="sku.id"
              class="flex flex-nowrap items-center gap-2 rounded-ds-sm bg-surface-secondary px-2 py-1">
              <span class="h-1.5 w-1.5 shrink-0 rounded-full"
                :class="skuAvailable(sku) ? 'bg-success' : 'bg-warning'" />
              <span class="min-w-0 flex-1 truncate text-[13px] text-fg">{{ sku.name }}<small
                  class="ml-1 text-xs text-fg-muted">{{ sku.code }}</small><small
                  v-if="skuQuantityText(sku, row.unitName)" class="ml-1 text-xs font-medium text-primary">{{
                    skuQuantityText(sku, row.unitName) }}</small></span>
              <span v-if="skuStockText(sku)" class="shrink-0 text-xs tabular-nums"
                :class="skuStockText(sku) === '已售罄' ? 'font-semibold text-danger' : 'text-fg-muted'">{{
                  skuStockText(sku)
                }}</span>
              <span class="shrink-0 text-[13px] font-semibold tabular-nums text-fg">{{ money(skuFinalPrice(sku))
              }}</span>
              <DropdownMenu v-if="canWrite">
                <DropdownMenuTrigger
                  class="grid h-7 w-7 shrink-0 place-items-center rounded-ds-sm border border-solid border-transparent text-fg-muted hover:bg-surface hover:text-fg"
                  aria-label="SKU 操作">
                  <MoreHorizontal :size="15" />
                </DropdownMenuTrigger>
                <DropdownMenuContent align="end">
                  <DropdownMenuItem @click="openEditor(row.id)">编辑 / 库存</DropdownMenuItem>
                  <DropdownMenuItem @click="openOverride(sku)">门店价</DropdownMenuItem>
                  <DropdownMenuItem @click="soldOut(sku, !skuAvailable(sku))">{{ skuAvailable(sku) ? '沽清' : '恢复可售' }}
                  </DropdownMenuItem>
                  <DropdownMenuSeparator />
                  <DropdownMenuItem @click="toggleStatus('sku', sku.id, sku.status)">{{ sku.status === 1 ? '停用' : '启用'
                    }}
                  </DropdownMenuItem>
                </DropdownMenuContent>
              </DropdownMenu>
            </div>
          </div>
          <span v-else class="text-xs text-fg-muted">尚未添加 SKU</span>
        </template>
        <template #cell-stock="{ row }">
          <span class="text-[13px]"
            :class="productStockText(row) === '全部售罄' ? 'font-semibold text-danger' : 'text-fg-muted'">{{
              productStockText(row) }}</span>
        </template>
        <template #cell-status="{ row }">
          <DsStatusTag :tone="row.status === 1 ? 'success' : 'neutral'">{{ statusLabel(row.status) }}</DsStatusTag>
        </template>
        <template #cell-actions="{ row }">
          <div class="flex flex-nowrap items-center justify-end gap-1 whitespace-nowrap">
            <DsButton v-if="row.productType !== 'combo'" variant="ghost" @click="openStockDialog(row)">编辑库存</DsButton>
            <DsButton variant="ghost" @click="openEditor(row.id)">编辑商品</DsButton>
            <DsButton variant="ghost" class="text-danger hover:text-danger" @click="askDeleteProduct(row)">删除</DsButton>
            <DropdownMenu>
              <DropdownMenuTrigger
                class="grid h-8 w-8 place-items-center rounded-ds-sm border border-solid border-transparent text-fg-muted hover:bg-surface-secondary hover:text-fg"
                aria-label="更多操作">
                <MoreHorizontal :size="16" />
              </DropdownMenuTrigger>
              <DropdownMenuContent align="end">
                <DropdownMenuItem @click="openBind(row.id)">规格/加料</DropdownMenuItem>
                <DropdownMenuSeparator />
                <DropdownMenuItem @click="toggleStatus('product', row.id, row.status)">{{ row.status === 1 ? '停用' : '启用'
                }}</DropdownMenuItem>
              </DropdownMenuContent>
            </DropdownMenu>
          </div>
        </template>
        <template #pagination>
          <DsPagination :page="page" :page-size="pageSize" :total="productTotal" :disabled="loading" item-label="个商品"
            @update:page="goToListPage" />
        </template>
      </DsDataTable>
    </div>

    <div v-else-if="tab === 'specs'"
      class="min-h-0 flex-1 overflow-y-auto rounded-ds-lg border border-border bg-surface shadow-card">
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
            <TableCell>{{ group.selectionMode === 'multiple' ? '多选' : '单选' }} · {{ group.minSelect }}-{{ group.maxSelect
            }}
            </TableCell>
            <TableCell>
              <div class="flex flex-wrap gap-1">
                <Badge v-for="value in group.values || []" :key="value.id" variant="secondary">{{ value.name }}<template
                    v-if="value.status !== 1">（停用）</template></Badge>
              </div>
              <DsButton v-if="canWrite" variant="ghost" class="mt-1" @click="openSpecValue(group.id)">添加规格值</DsButton>
            </TableCell>
            <TableCell>
              <DsStatusTag :tone="group.status === 1 ? 'success' : 'neutral'">{{ statusLabel(group.status) }}
              </DsStatusTag>
            </TableCell>
            <TableCell v-if="canWrite">
              <div class="flex flex-wrap gap-1">
                <DsButton variant="ghost" @click="openSpec(group)">编辑</DsButton>
                <DsButton variant="ghost" @click="toggleStatus('spec', group.id, group.status)">{{ group.status === 1 ?
                  '停用' :
                  '启用' }}</DsButton>
              </div>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
      <div v-if="loading && !specGroups.length"
        class="flex items-center justify-center gap-2 px-4 py-12 text-sm text-fg-muted">
        <LoaderCircle class="animate-spin motion-reduce:animate-none" />正在载入规格…
      </div>
      <div v-else-if="!specGroups.length"
        class="flex flex-col items-center gap-3 px-4 py-12 text-center text-sm text-fg-muted">
        <span>还没有规格组。</span>
        <DsButton v-if="canWrite" :disabled="saving" @click="openSpec()">
          <Plus :size="16" />新建规格组
        </DsButton>
      </div>
    </div>

    <div v-else-if="tab === 'modifiers'"
      class="min-h-0 flex-1 overflow-y-auto rounded-ds-lg border border-border bg-surface shadow-card">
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
                <div v-for="item in group.modifiers || []" :key="item.id"
                  class="flex flex-wrap items-center justify-between gap-2 rounded-ds-md border border-border bg-surface-secondary px-3 py-2">
                  <div>
                    <strong class="text-sm">{{ item.name }}</strong>
                    <small class="block text-xs text-fg-muted">{{ item.code }}</small>
                  </div>
                  <span class="text-sm tabular-nums">{{ money(item.priceAmount) }}</span>
                  <DsButton v-if="canWrite" variant="ghost" @click="openModifier(group.id, item)">编辑</DsButton>
                  <DsButton v-if="canWrite" variant="ghost" @click="toggleStatus('modifier', item.id, item.status)">{{
                    item.status === 1 ? '停用' : '启用' }}</DsButton>
                </div>
              </div>
              <DsButton v-if="canWrite" variant="ghost" class="mt-1" @click="openModifier(group.id)">添加加料</DsButton>
            </TableCell>
            <TableCell>
              <DsStatusTag :tone="group.status === 1 ? 'success' : 'neutral'">{{ statusLabel(group.status) }}
              </DsStatusTag>
            </TableCell>
            <TableCell v-if="canWrite">
              <div class="flex flex-wrap gap-1">
                <DsButton variant="ghost" @click="openModifierGroup(group)">编辑</DsButton>
                <DsButton variant="ghost" @click="toggleStatus('modifierGroup', group.id, group.status)">{{
                  group.status === 1
                    ? '停用' : '启用' }}</DsButton>
              </div>
            </TableCell>
          </TableRow>
        </TableBody>
      </Table>
      <div v-if="loading && !modifierGroups.length"
        class="flex items-center justify-center gap-2 px-4 py-12 text-sm text-fg-muted">
        <LoaderCircle class="animate-spin motion-reduce:animate-none" />正在载入加料…
      </div>
      <div v-else-if="!modifierGroups.length"
        class="flex flex-col items-center gap-3 px-4 py-12 text-center text-sm text-fg-muted">
        <span>还没有加料组。</span>
        <DsButton v-if="canWrite" :disabled="saving" @click="openModifierGroup()">
          <Plus :size="16" />新建加料组
        </DsButton>
      </div>
    </div>

    <DsDataTable v-else-if="tab === 'combos'" fill class="min-h-0 flex-1" :columns="comboColumns" :rows="combos"
      :loading="loading" loading-title="正在载入套餐…" :show-pagination="comboTotal > 0" empty-description="">
      <template #empty>
        <div class="flex flex-col items-center gap-3 text-sm text-fg-muted">
          <span>还没有套餐。新建套餐后，在「构成」里选择普通商品加入套餐。</span>
          <DsButton v-if="canWrite" :disabled="saving" @click="openCombo()">
            <Plus :size="16" />新建套餐
          </DsButton>
        </div>
      </template>
      <template #cell-name="{ row }">
        <strong class="block text-sm">{{ row.name }}</strong>
      </template>
      <template #cell-price="{ row }">
        <span class="text-sm font-semibold tabular-nums">{{ money(row.priceAmount) }}</span>
      </template>
      <template #cell-groups="{ row }">
        <div v-if="row.items?.length" class="flex flex-wrap gap-1">
          <Badge v-for="item in row.items" :key="item.id" variant="secondary">{{ item.productName || item.skuName }} ·
            {{ item.skuName }} ×{{ item.quantity }}</Badge>
        </div>
        <div v-else-if="row.groups?.length">
          <div v-for="group in row.groups" :key="group.id" class="mb-2 last:mb-0">
            <strong class="text-[13px]">{{ group.name }}</strong>
            <small class="text-xs text-fg-muted"> 任选 {{ group.minSelect }}-{{ group.maxSelect }}（旧模式）</small>
            <div class="mt-1 flex flex-wrap gap-1">
              <Badge v-for="option in group.options || []" :key="option.id" variant="outline">{{ option.skuId }} · {{
                money(option.priceDeltaAmount) }}<template v-if="option.isDefault"> · 默认</template>
              </Badge>
            </div>
          </div>
        </div>
        <span v-else class="text-xs text-fg-muted">尚未设置组成，请在商品页编辑套餐商品添加打包内容</span>
      </template>
      <template #cell-status="{ row }">
        <DsStatusTag :tone="row.status === 1 ? 'success' : 'neutral'">{{ statusLabel(row.status) }}</DsStatusTag>
      </template>
      <template #cell-actions="{ row }">
        <div class="flex flex-nowrap items-center justify-end gap-1 whitespace-nowrap">
          <DsButton variant="ghost" @click="openEditor(row.productId)">构成</DsButton>
          <DsButton variant="ghost" @click="openCombo(row)">编辑</DsButton>
          <DsButton variant="ghost" @click="toggleStatus('combo', row.id, row.status)">{{ row.status === 1 ? '停用' : '启用'
          }}</DsButton>
        </div>
      </template>
      <template #pagination>
        <DsPagination :page="page" :page-size="pageSize" :total="comboTotal" :disabled="loading" item-label="个套餐"
          @update:page="goToListPage" />
      </template>
    </DsDataTable>

    <DsDataTable v-else-if="tab === 'units'" fill class="min-h-0 flex-1" :columns="unitColumns" :rows="units"
      :loading="loading" loading-title="正在载入单位…" empty-description="">
      <template #empty>
        <div class="flex flex-col items-center gap-3 text-sm text-fg-muted">
          <span>还没有单位。先维护克、瓶、杯等单位，商品和 SKU 数量会引用它。</span>
          <DsButton v-if="canWrite" :disabled="saving" @click="openUnit()">
            <Plus :size="16" />新建单位
          </DsButton>
        </div>
      </template>
      <template #cell-name="{ row }">
        <strong class="text-sm">{{ row.name }}</strong>
      </template>
      <template #cell-status="{ row }">
        <DsStatusTag :tone="row.status === 1 ? 'success' : 'neutral'">{{ statusLabel(row.status) }}</DsStatusTag>
      </template>
      <template #cell-actions="{ row }">
        <div class="flex flex-nowrap items-center justify-end gap-1 whitespace-nowrap">
          <DsButton variant="ghost" @click="openUnit(row)">编辑</DsButton>
          <DsButton variant="ghost" @click="toggleStatus('unit', row.id, row.status)">{{ row.status === 1 ? '停用' : '启用'
            }}
          </DsButton>
          <DsButton variant="ghost" class="text-danger hover:text-danger" @click="askDeleteUnit(row)">删除</DsButton>
        </div>
      </template>
    </DsDataTable>

    <div v-else class="grid gap-4 lg:grid-cols-2">
      <section class="rounded-ds-lg border border-border bg-surface p-4 shadow-card">
        <header class="mb-3">
          <h2 class="m-0 text-base font-semibold">草稿预览</h2>
          <p class="m-0 mt-1 text-sm text-fg-muted">以下是当前草稿菜单，发布前不会出现在收银台。</p>
        </header>
        <div v-if="loading && !draft" class="flex items-center justify-center gap-2 py-10 text-sm text-fg-muted">
          <LoaderCircle class="animate-spin motion-reduce:animate-none" />正在载入草稿…
        </div>
        <div v-else-if="!draftCategories.length" class="py-10 text-center text-sm text-fg-muted">草稿中还没有可发布的分类或商品。</div>
        <div v-else class="grid gap-4">
          <article v-for="category in draftCategories" :key="category.id">
            <strong class="text-sm">{{ category.name }}</strong>
            <div v-for="product in category.products || []" :key="product.id"
              class="mt-2 rounded-ds-md bg-surface-secondary px-3 py-2">
              <div class="text-sm">{{ product.name }} · {{ typeLabel(product.productType || 'standard') }}<template
                  v-if="product.unitName"> · {{ product.unitName }}</template></div>
              <div class="mt-1 flex flex-wrap gap-1">
                <Badge v-for="sku in product.skus || []" :key="sku.id" variant="secondary">{{ sku.name }}<template
                    v-if="skuQuantityText(sku, product.unitName)"> · {{ skuQuantityText(sku, product.unitName)
                    }}</template>
                  {{ money(sku.finalPriceAmount) }} · {{ sku.available ? '可售' : '沽清' }}<template v-if="sku.trackStock">
                    · 剩 {{ qtyText(sku.stockQty) }}</template></Badge>
              </div>
              <div v-if="product.combo?.items?.length" class="mt-1 flex flex-wrap gap-1">
                <Badge v-for="item in product.combo.items" :key="item.id" variant="outline">{{ item.productName }} · {{
                  item.name }} ×{{ item.quantity }}</Badge>
              </div>
            </div>
          </article>
        </div>
      </section>
      <DsDataTable :columns="publicationColumns" :rows="publications" :loading="loading" loading-title="正在载入发布记录…"
        :show-pagination="publicationTotal > 0" empty-title="还没有发布记录。" empty-description="">
        <template #header>
          <h2 class="m-0 text-base font-semibold">发布记录</h2>
        </template>
        <template #cell-version="{ row }">
          第 {{ row.version }} 版
        </template>
        <template #cell-publishedAt="{ row }">
          {{ formatTime(row.publishedAt) }}
        </template>
        <template #cell-publishedBy="{ row }">
          {{ row.publishedBy || row.platformPublishedBy || '—' }}
        </template>
        <template #cell-snapshotSha256="{ row }">
          <small class="break-all text-xs text-fg-muted">{{ row.snapshotSha256 }}</small>
        </template>
        <template #cell-actions="{ row }">
          <DsButton variant="ghost" @click="viewVersion(row.version)">查看</DsButton>
        </template>
        <template #pagination>
          <DsPagination :page="publicationPage" :page-size="pageSize" :total="publicationTotal" :disabled="loading"
            item-label="个版本" @update:page="goToPublicationPage" />
        </template>
      </DsDataTable>
    </div>

    <DsDialog :model-value="Boolean(editor)" width="56rem" max-height="92vh" hide-footer
      @update:model-value="(v: boolean) => { if (!v) editor = null }">
      <template #title>
        <span class="flex items-center gap-2">
          <span class="truncate">{{ editor?.name }}</span>
          <DsStatusTag v-if="editor" :tone="editor.status === 1 ? 'success' : 'neutral'">{{ statusLabel(editor.status)
            }}
          </DsStatusTag>
          <Badge v-if="editor?.productType === 'combo'" variant="secondary">套餐</Badge>
        </span>
      </template>
      <p class="m-0 mb-4 text-sm text-fg-muted">{{ editor ? categoryName(editor.categoryId) : '' }}<template
          v-if="editor?.unitName"> · 单位 {{ editor.unitName }}</template>。修改后需重新发布菜单，收银台点单价格才会更新；库存与沽清实时生效。</p>
      <div v-if="editor" class="grid gap-5">
        <section class="grid gap-3">
          <h3 class="m-0 text-sm font-semibold">基本信息</h3>
          <div class="grid grid-cols-2 gap-3">
            <div class="grid gap-1.5">
              <Label>分类</Label>
              <Select :model-value="productForm.categoryId || undefined" :disabled="!canWrite"
                @update:model-value="(v) => (productForm.categoryId = String(v ?? ''))">
                <SelectTrigger class="w-full">
                  <SelectValue placeholder="请选择分类" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem v-for="item in categories" :key="item.id" :value="item.id">{{ item.name }}</SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div class="grid gap-1.5"><Label>名称</Label><Input v-model="productForm.name" maxlength="128"
                :disabled="!canWrite" /></div>
            <div class="grid gap-1.5">
              <Label>单位</Label>
              <Select :model-value="productForm.unitId || 'none'" :disabled="!canWrite"
                @update:model-value="(v) => (productForm.unitId = v === 'none' ? '' : String(v ?? ''))">
                <SelectTrigger class="w-full">
                  <SelectValue placeholder="不设置单位" />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="none">不设置</SelectItem>
                  <SelectItem v-for="unit in units" :key="unit.id" :value="unit.id">{{ unit.name }}<template
                      v-if="unit.status !== 1">（停用）</template></SelectItem>
                </SelectContent>
              </Select>
            </div>
            <div class="grid gap-1.5"><Label>排序</Label><Input v-model="productForm.sortOrder" inputmode="numeric"
                :disabled="!canWrite" /></div>
            <div class="grid gap-1.5"><Label>说明</Label><Input v-model="productForm.description" maxlength="1000"
                :disabled="!canWrite" /></div>
          </div>
          <div v-if="canWrite" class="flex justify-end">
            <DsButton :disabled="saving" @click="saveEditorProduct">保存基本信息</DsButton>
          </div>
        </section>

        <section class="grid gap-3 border-t border-border pt-4">
          <div class="flex items-center justify-between">
            <h3 class="m-0 text-sm font-semibold">SKU 与售价</h3>
            <DsButton v-if="canWrite && editor.productType !== 'combo' && !editorSkuFormVisible" variant="secondary"
              class="h-8 px-2.5 text-xs" :disabled="saving" @click="editEditorSku()">
              <Plus :size="14" />添加 SKU
            </DsButton>
          </div>
          <p v-if="editor.productType === 'combo'" class="m-0 text-xs text-fg-muted">套餐售价由下方「套餐价」统一维护，系统会自动同步到承载
            SKU，这里仅供查看。
          </p>
          <div class="grid gap-1.5">
            <div v-for="sku in editor.skus || []" :key="sku.id"
              class="flex flex-nowrap items-center gap-2 rounded-ds-md border border-border px-3 py-2"
              :class="stockSku?.id === sku.id ? 'border-primary/40 bg-primary-subtle/40' : 'bg-surface'">
              <span class="h-1.5 w-1.5 shrink-0 rounded-full"
                :class="skuAvailable(sku) ? 'bg-success' : 'bg-warning'" />
              <div class="min-w-0 flex-1">
                <strong class="text-[13px]">{{ sku.name }}</strong>
                <small class="ml-1.5 text-xs text-fg-muted">{{ sku.code }}<template v-if="sku.isDefault"> ·
                    默认</template><template v-if="skuQuantityText(sku, editor.unitName)"> · {{ skuQuantityText(sku,
                      editor.unitName) }}</template><template v-if="skuStockText(sku)"> · {{ skuStockText(sku)
                    }}</template></small>
              </div>
              <span class="shrink-0 text-[13px] font-semibold tabular-nums">{{ money(skuFinalPrice(sku)) }}</span>
              <template v-if="canWrite">
                <DsButton v-if="editor.productType !== 'combo'" variant="ghost" class="h-7 px-2 text-xs"
                  @click="selectStockSku(sku)">库存</DsButton>
                <DsButton v-if="editor.productType !== 'combo'" variant="ghost" class="h-7 px-2 text-xs"
                  @click="openOverride(sku)">门店价</DsButton>
                <DsButton v-if="editor.productType !== 'combo'" variant="ghost" class="h-7 px-2 text-xs"
                  @click="editEditorSku(sku)">编辑</DsButton>
                <DsButton variant="ghost" class="h-7 px-2 text-xs"
                  @click="toggleStatus('sku', sku.id, sku.status).then(refreshEditor)">{{ sku.status === 1 ? '停用' : '启用'
                  }}</DsButton>
              </template>
            </div>
            <p v-if="!editor.skus?.length" class="m-0 py-2 text-center text-xs text-fg-muted">尚未添加 SKU</p>
          </div>
          <form v-if="editorSkuFormVisible" class="grid gap-3 rounded-ds-md bg-surface-secondary p-3"
            @submit.prevent="saveEditorSku">
            <p class="m-0 text-xs text-fg-muted">维护 SKU：编码与条码由系统自动生成，规格名按「单位 * 数量」自动拼出（如 360g * 1），只需填数量、单位、售价和成本价。</p>
            <div class="grid grid-cols-2 gap-3">
              <div class="grid gap-1.5"><Label>数量（件数）</Label><Input v-model="skuForm.quantity" inputmode="decimal"
                  placeholder="如：1 / 6 / 12，可空" /></div>
              <div class="grid gap-1.5"><Label>单位</Label>
                <Select :model-value="skuForm.unitId || 'none'"
                  @update:model-value="(v) => (skuForm.unitId = v === 'none' ? '' : String(v ?? ''))">
                  <SelectTrigger class="w-full">
                    <SelectValue placeholder="继承商品单位" />
                  </SelectTrigger>
                  <SelectContent>
                    <SelectItem value="none">继承商品单位<template v-if="editor.unitName">（{{ editor.unitName }}）</template>
                    </SelectItem>
                    <SelectItem v-for="unit in units" :key="unit.id" :value="unit.id">{{ unit.name }}<template
                        v-if="unit.status !== 1">（停用）</template></SelectItem>
                  </SelectContent>
                </Select>
              </div>
              <div class="grid gap-1.5"><Label>售价（元）</Label><Input v-model="skuForm.price" inputmode="decimal"
                  required />
              </div>
              <div class="grid gap-1.5"><Label>成本（元，可空）</Label><Input v-model="skuForm.cost" inputmode="decimal" />
              </div>
            </div>
            <p v-if="skuForm.quantity.trim() || skuForm.unitId || editor.unitName" class="m-0 text-xs text-fg-muted">
              规格将显示为：<span class="font-semibold text-primary">{{ skuNamePreview(skuForm.quantity,
                unitNameById(skuForm.unitId) || editor.unitName) }}</span>（按「单位 * 数量」自动拼出，单位就在上方直接选）</p>
            <div class="flex justify-end gap-2">
              <DsButton type="button" variant="secondary" @click="editorSkuFormVisible = false">取消</DsButton>
              <DsButton type="submit" :disabled="saving">{{ editorSkuId ? '保存 SKU' : '添加 SKU' }}</DsButton>
            </div>
          </form>
        </section>

        <section v-if="stockSku" class="grid gap-3 border-t border-border pt-4">
          <h3 class="m-0 text-sm font-semibold">库存 · {{ stockSku.name }}</h3>
          <div class="flex flex-wrap items-end gap-3">
            <label class="flex h-9 items-center gap-2 text-sm">
              <Checkbox :checked="stockForm.trackStock" :disabled="!canWrite"
                @update:checked="(v) => (stockForm.trackStock = v === true)" />跟踪库存
            </label>
            <div class="grid gap-1.5"><Label>当前库存</Label><Input v-model="stockForm.qty" class="w-28" inputmode="decimal"
                :disabled="!canWrite || !stockForm.trackStock" /></div>
            <div class="grid gap-1.5"><Label>预警值（可空）</Label><Input v-model="stockForm.warn" class="w-28"
                inputmode="decimal" :disabled="!canWrite || !stockForm.trackStock" /></div>
            <div class="grid flex-1 gap-1.5"><Label>调整备注</Label><Input v-model="stockForm.remark" maxlength="255"
                :disabled="!canWrite" placeholder="如：盘点修正" /></div>
            <DsButton v-if="canWrite" :disabled="saving" @click="saveStock">保存库存</DsButton>
          </div>
          <p class="m-0 text-xs text-fg-muted">跟踪库存且数量为 0 时，该 SKU 在菜单中自动售罄；本期库存需人工盘点维护，下单暂不自动扣减。</p>
          <div v-if="movements.length" class="grid gap-1">
            <div v-for="movement in movements" :key="movement.id"
              class="flex flex-nowrap items-center gap-2 text-xs text-fg-muted">
              <span class="w-16 shrink-0">{{ movementLabel(movement.movementType) }}</span>
              <span class="w-24 shrink-0 tabular-nums">{{ movement.beforeQty }} → {{ movement.afterQty }}（{{
                movement.changeQty > 0 ? '+' : '' }}{{ movement.changeQty }}）</span>
              <span class="min-w-0 flex-1 truncate">{{ movement.remark || '—' }}</span>
              <span class="shrink-0">{{ formatTime(movement.createdAt) }}</span>
            </div>
          </div>
        </section>

        <section v-if="editor.combo" class="grid gap-3 border-t border-border pt-4">
          <h3 class="m-0 text-sm font-semibold">套餐构成（固定打包）</h3>
          <div class="flex flex-wrap items-end gap-3">
            <div class="grid gap-1.5"><Label>套餐价（元）</Label><Input v-model="comboPriceForm.price" class="w-32"
                inputmode="decimal" :disabled="!canWrite" /></div>
            <DsButton v-if="canWrite" :disabled="saving" @click="saveComboPrice">保存套餐价</DsButton>
            <span class="pb-2 text-xs text-fg-muted">组成商品的单价合计仅供参考，实际按下单时套餐价结算。</span>
          </div>
          <div class="grid gap-1.5">
            <div v-for="item in editor.combo.items || []" :key="item.id"
              class="flex flex-nowrap items-center gap-2 rounded-ds-md border border-border bg-surface px-3 py-2">
              <div class="min-w-0 flex-1">
                <strong class="text-[13px]">{{ item.productName }}</strong>
                <small class="ml-1.5 text-xs text-fg-muted">{{ item.skuName }} · {{ item.skuCode }}<template
                    v-if="item.unitName"> · {{ item.unitName }}</template></small>
              </div>
              <span class="text-xs text-fg-muted">×</span>
              <Input :model-value="String(item.quantity)" class="h-8 w-16 text-center" inputmode="numeric"
                :disabled="!canWrite"
                @change="(e: Event) => updateComboItemQty(item, (e.target as HTMLInputElement).value)" />
              <DsButton v-if="canWrite" variant="ghost" class="h-7 px-2 text-xs text-danger hover:text-danger"
                :disabled="saving" @click="removeComboItem(item)">移除</DsButton>
            </div>
            <p v-if="!editor.combo.items?.length" class="m-0 py-2 text-center text-xs text-fg-muted">
              尚未添加组成商品，套餐至少需要一项组成才能发布。</p>
          </div>
          <div v-if="canWrite" class="grid gap-2">
            <Label>添加组成商品</Label>
            <div
              class="grid grid-cols-[10rem_minmax(0,1fr)_minmax(0,1fr)] overflow-hidden rounded-ds-md border border-border bg-surface">
              <div class="border-r border-border">
                <p
                  class="m-0 border-b border-border bg-surface-secondary px-3 py-1.5 text-xs font-medium text-fg-muted">
                  分类
                </p>
                <div class="max-h-52 overflow-y-auto p-1.5">
                  <button v-for="category in comboPickerCategories" :key="category.id" type="button"
                    class="flex w-full items-center rounded-ds-sm border-none bg-transparent px-2.5 py-2 text-left text-[13px] transition-colors"
                    :class="comboPickerCategoryId === category.id ? 'bg-primary-subtle font-semibold text-primary' : 'text-fg hover:bg-surface-secondary'"
                    @click="selectComboCategory(category.id)">{{ category.name }}</button>
                  <p v-if="!comboPickerCategories.length" class="m-0 px-2.5 py-2 text-xs text-fg-muted">暂无可选分类</p>
                </div>
              </div>
              <div class="border-r border-border">
                <p
                  class="m-0 border-b border-border bg-surface-secondary px-3 py-1.5 text-xs font-medium text-fg-muted">
                  商品
                </p>
                <div class="max-h-52 overflow-y-auto p-1.5">
                  <button v-for="product in comboPickerProducts" :key="product.id" type="button"
                    class="flex w-full items-center rounded-ds-sm border-none bg-transparent px-2.5 py-2 text-left text-[13px] transition-colors"
                    :class="comboPickerProductId === product.id ? 'bg-primary-subtle font-semibold text-primary' : 'text-fg hover:bg-surface-secondary'"
                    @click="selectComboProduct(product.id)">{{ product.name }}</button>
                  <p v-if="!comboPickerProducts.length" class="m-0 px-2.5 py-2 text-xs text-fg-muted">先在左侧选择分类</p>
                </div>
              </div>
              <div>
                <p
                  class="m-0 border-b border-border bg-surface-secondary px-3 py-1.5 text-xs font-medium text-fg-muted">
                  规格
                </p>
                <div class="max-h-52 overflow-y-auto p-1.5">
                  <button v-for="sku in comboPickerSkus" :key="sku.id" type="button"
                    class="flex w-full items-center justify-between gap-2 rounded-ds-sm border-none bg-transparent px-2.5 py-2 text-left text-[13px] transition-colors"
                    :class="comboItemForm.skuId === sku.id ? 'bg-primary-subtle font-semibold text-primary' : 'text-fg hover:bg-surface-secondary'"
                    @click="comboItemForm.skuId = sku.id">
                    <span class="min-w-0 truncate">{{ skuQuantityText(sku, productUnitName(comboPickerProductId)) ||
                      sku.name }}</span>
                    <span class="shrink-0 tabular-nums">{{ money(sku.priceAmount) }}</span>
                  </button>
                  <p v-if="!comboPickerSkus.length" class="m-0 px-2.5 py-2 text-xs text-fg-muted">先选择商品</p>
                </div>
              </div>
            </div>
            <div class="flex items-end gap-2">
              <div class="grid gap-1.5"><Label>数量</Label><Input v-model="comboItemForm.quantity" class="w-20"
                  inputmode="numeric" /></div>
              <DsButton :disabled="saving || !comboItemForm.skuId" @click="addComboItem">加入套餐</DsButton>
              <span v-if="comboItemForm.skuId" class="pb-2 text-xs text-fg-muted">已选规格，填好数量后点「加入套餐」</span>
            </div>
          </div>
        </section>
      </div>
      <Alert v-if="error" variant="destructive">
        <AlertTriangle :size="16" />
        <AlertDescription>{{ error }}</AlertDescription>
      </Alert>
    </DsDialog>

    <DsDialog :model-value="Boolean(deletingProduct)" title="删除商品" confirm-text="确认删除" confirm-variant="danger"
      :confirm-loading="saving" @update:model-value="(v: boolean) => { if (!v) closeDeleteProduct() }"
      @confirm="confirmDeleteProduct">
      <p class="m-0 text-sm text-fg-muted">确认删除「{{ deletingProduct?.name }}」？删除后不可恢复。若该商品已被订单引用，系统将拒绝删除，请改为停用。</p>
      <Alert v-if="error" class="mt-4" variant="destructive">
        <AlertTriangle :size="16" />
        <AlertDescription>{{ error }}</AlertDescription>
      </Alert>
    </DsDialog>

    <DsDialog :model-value="Boolean(deletingCategory)" title="删除分类" confirm-text="确认删除" confirm-variant="danger"
      :confirm-loading="saving" @update:model-value="(v: boolean) => { if (!v) deletingCategory = null }"
      @confirm="confirmDeleteCategory">
      <p class="m-0 text-sm text-fg-muted">确认删除分类「{{ deletingCategory?.name }}」？分类下还有子分类或商品时无法删除，请先移走或删除其中的内容。</p>
      <Alert v-if="error" class="mt-4" variant="destructive">
        <AlertTriangle :size="16" />
        <AlertDescription>{{ error }}</AlertDescription>
      </Alert>
    </DsDialog>

    <DsDialog :model-value="Boolean(deletingUnit)" title="删除单位" confirm-text="确认删除" confirm-variant="danger"
      :confirm-loading="saving" @update:model-value="(v: boolean) => { if (!v) deletingUnit = null }"
      @confirm="confirmDeleteUnit">
      <p class="m-0 text-sm text-fg-muted">确认删除单位「{{ deletingUnit?.name }}」？仍被商品使用的单位无法删除，请先修改商品的单位或停用该单位。</p>
      <Alert v-if="error" class="mt-4" variant="destructive">
        <AlertTriangle :size="16" />
        <AlertDescription>{{ error }}</AlertDescription>
      </Alert>
    </DsDialog>

    <DsDialog :model-value="Boolean(stockDialogProduct)" :title="`编辑库存 · ${stockDialogProduct?.name ?? ''}`"
      width="42rem" confirm-text="保存库存" :confirm-loading="saving"
      @update:model-value="(v: boolean) => { if (!v) stockDialogProduct = null }" @confirm="saveStockDialog">
      <div class="grid gap-3">
        <div v-for="row in stockDialogRows" :key="row.sku.id"
          class="flex flex-wrap items-center gap-3 rounded-ds-md border border-border bg-surface px-3 py-2.5">
          <div class="min-w-36 flex-1">
            <strong class="text-[13px]">{{ skuQuantityText(row.sku, stockDialogProduct?.unitName) || row.sku.name
            }}</strong>
            <small class="ml-1.5 text-xs text-fg-muted">当前库存 {{ qtyText(row.currentQty) }}</small>
          </div>
          <div class="flex items-center gap-1.5">
            <Label class="text-xs">默认库存</Label>
            <Input v-model="row.defaultQty" class="w-24" inputmode="decimal" placeholder="未设置" :disabled="!canWrite" />
            <span class="text-xs text-fg-muted">{{ stockDialogProduct?.unitName || '个' }}</span>
          </div>
          <label class="flex items-center gap-2 text-[13px]">
            <Checkbox :checked="row.autoRefill" :disabled="!canWrite"
              @update:checked="(v) => (row.autoRefill = v === true)" />次日自动补满
          </label>
        </div>
        <p v-if="!stockDialogRows.length" class="m-0 py-2 text-center text-xs text-fg-muted">该商品还没有 SKU，先在编辑商品里维护 SKU。
        </p>
        <p class="m-0 text-xs text-fg-muted">系统默认每个规格的默认库存为
          88、「次日自动补满」默认开启，不用逐个填写；保存后每天自动补到默认库存，补满记录会记入库存流水。个别规格需要不同数量时再改。
        </p>
        <Alert v-if="error" variant="destructive">
          <AlertTriangle :size="16" />
          <AlertDescription>{{ error }}</AlertDescription>
        </Alert>
      </div>
    </DsDialog>

    <DsDialog :model-value="Boolean(historical)" :title="`第 ${historical?.version ?? ''} 版（只读）`" width="42rem"
      max-height="90vh" hide-footer @update:model-value="(v: boolean) => { if (!v) historical = null }">
      <p class="m-0 mb-3 text-sm text-fg-muted">这是发布时冻结的快照，不会叠加之后的临时沽清。</p>
      <pre class="m-0 max-h-[60vh] overflow-auto rounded-ds-md bg-surface-secondary p-3 text-xs text-fg">{{ historical ?
        JSON.stringify(historical.snapshot, null, 2) : '' }}</pre>
    </DsDialog>

    <DsDialog :model-value="dialog === 'bind' && Boolean(bindProduct)" :title="`${bindProduct?.name ?? ''} · 规格与加料`"
      width="32rem" max-height="90vh" hide-footer @update:model-value="(v: boolean) => { if (!v) dialog = null }">
      <p class="m-0 mb-4 text-sm text-fg-muted">绑定后需要重新发布菜单，收银台才会看到最新规格和加料。</p>
      <div class="grid gap-4">
        <h3 class="m-0 text-sm font-semibold">规格组</h3>
        <div class="grid gap-2">
          <div v-for="group in specGroups.filter((item) => item.status === 1)" :key="group.id"
            class="flex items-center justify-between gap-2 rounded-ds-md border border-border px-3 py-2">
            <div>
              <strong class="text-sm">{{ group.name }}</strong>
              <small class="block text-xs text-fg-muted">{{ group.code }}</small>
            </div>
            <DsStatusTag v-if="bindProduct?.specGroups?.some((item) => item.specGroupId === group.id)" tone="success">
              已绑定
            </DsStatusTag>
            <DsButton v-else variant="secondary" :disabled="saving" @click="bindSpec(group.id)">绑定</DsButton>
          </div>
        </div>
        <h3 class="m-0 text-sm font-semibold">加料组</h3>
        <div class="grid gap-2">
          <div v-for="group in modifierGroups.filter((item) => item.status === 1)" :key="group.id"
            class="flex items-center justify-between gap-2 rounded-ds-md border border-border px-3 py-2">
            <div>
              <strong class="text-sm">{{ group.name }}</strong>
              <small class="block text-xs text-fg-muted">{{ group.code }}</small>
            </div>
            <DsStatusTag v-if="bindProduct?.modifierGroups?.some((item) => item.modifierGroupId === group.id)"
              tone="success">
              已绑定</DsStatusTag>
            <DsButton v-else variant="secondary" :disabled="saving" @click="bindModifier(group.id)">绑定</DsButton>
          </div>
        </div>
        <Alert v-if="error" variant="destructive">
          <AlertTriangle :size="16" />
          <AlertDescription>{{ error }}</AlertDescription>
        </Alert>
      </div>
    </DsDialog>

    <DsDialog v-model="categoryDialogOpen" :title="editingId ? '编辑分类' : '新建分类'" confirm-text="保存"
      :confirm-loading="saving" @confirm="saveCategory">
      <div class="grid gap-4">
        <div class="grid gap-2">
          <Label>上级分类</Label>
          <Select :model-value="categoryForm.parentId || 'none'"
            @update:model-value="(v) => (categoryForm.parentId = v === 'none' ? '' : String(v ?? ''))">
            <SelectTrigger class="w-full">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="none">无（顶级分类）</SelectItem>
              <SelectItem v-for="item in categories.filter((category) => category.id !== editingId)" :key="item.id"
                :value="item.id">{{ item.name }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div v-if="editingId" class="grid gap-2">
          <Label>编码</Label>
          <Input v-model="categoryForm.code" disabled />
          <p class="m-0 text-xs text-fg-muted">编码由系统自动生成，不可修改。</p>
        </div>
        <div class="grid gap-2"><Label>名称</Label><Input v-model="categoryForm.name" maxlength="128" /></div>
        <div class="grid gap-2"><Label>说明</Label><Input v-model="categoryForm.description" maxlength="500" /></div>
        <div class="grid gap-2"><Label>排序</Label><Input v-model="categoryForm.sortOrder" inputmode="numeric" /></div>
      </div>
    </DsDialog>

    <DsDialog :model-value="dialog === 'product'" :title="editingId ? '编辑商品' : '新建商品'" confirm-text="保存"
      :confirm-loading="saving" @update:model-value="(v: boolean) => { if (!v) dialog = null }" @confirm="saveProduct">
      <div class="grid gap-4">
        <div class="grid gap-2">
          <Label>分类</Label>
          <Select :model-value="productForm.categoryId || undefined" required
            @update:model-value="(v) => (productForm.categoryId = String(v ?? ''))">
            <SelectTrigger class="w-full">
              <SelectValue placeholder="请选择分类" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-for="item in categories" :key="item.id" :value="item.id">{{ item.name }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="grid gap-2"><Label>名称</Label><Input v-model="productForm.name" maxlength="128" /></div>
        <div class="grid gap-2">
          <Label>单位</Label>
          <Select :model-value="productForm.unitId || 'none'"
            @update:model-value="(v) => (productForm.unitId = v === 'none' ? '' : String(v ?? ''))">
            <SelectTrigger class="w-full">
              <SelectValue placeholder="不设置单位" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="none">不设置</SelectItem>
              <SelectItem v-for="unit in units" :key="unit.id" :value="unit.id">{{ unit.name }}<template
                  v-if="unit.status !== 1">（停用）</template></SelectItem>
            </SelectContent>
          </Select>
          <p class="m-0 text-xs text-fg-muted">单位在「单位」页统一维护，如克、瓶、杯；规格数量在 SKU 里填写。</p>
        </div>
        <div class="grid gap-2"><Label>说明</Label><Input v-model="productForm.description" maxlength="1000" /></div>
        <div class="grid gap-2"><Label>排序</Label><Input v-model="productForm.sortOrder" inputmode="numeric" /></div>
        <Alert v-if="error" variant="destructive">
          <AlertTriangle :size="16" />
          <AlertDescription>{{ error }}</AlertDescription>
        </Alert>
      </div>
    </DsDialog>

    <DsDialog :model-value="dialog === 'sku'" title="维护 SKU" confirm-text="保存" :confirm-loading="saving"
      @update:model-value="(v: boolean) => { if (!v) dialog = null }" @confirm="saveSKU">
      <div class="grid gap-4">
        <p class="m-0 text-sm text-fg-muted">SKU 编码与条码由系统自动生成，规格名按「单位 * 数量」自动拼出（如 360g * 1），你只需维护数量、单位、售价和成本价。</p>
        <div class="grid grid-cols-2 gap-3">
          <div class="grid gap-2"><Label>数量（件数）</Label><Input v-model="skuForm.quantity" inputmode="decimal"
              placeholder="如：1 / 6 / 12，可空" /></div>
          <div class="grid gap-2"><Label>单位</Label>
            <Select :model-value="skuForm.unitId || 'none'"
              @update:model-value="(v) => (skuForm.unitId = v === 'none' ? '' : String(v ?? ''))">
              <SelectTrigger class="w-full">
                <SelectValue placeholder="继承商品单位" />
              </SelectTrigger>
              <SelectContent>
                <SelectItem value="none">继承商品单位<template v-if="productUnitName(skuForm.productId)">（{{
                  productUnitName(skuForm.productId) }}）</template>
                </SelectItem>
                <SelectItem v-for="unit in units" :key="unit.id" :value="unit.id">{{ unit.name }}<template
                    v-if="unit.status !== 1">（停用）</template></SelectItem>
              </SelectContent>
            </Select>
          </div>
        </div>
        <p v-if="skuForm.quantity.trim() || skuForm.unitId || productUnitName(skuForm.productId)"
          class="m-0 text-xs text-fg-muted">规格将显示为：<span class="font-semibold text-primary">{{
            skuNamePreview(skuForm.quantity, unitNameById(skuForm.unitId) || productUnitName(skuForm.productId))
          }}</span>（按「单位 * 数量」自动拼出，单位就在上方直接选）</p>
        <div class="grid gap-2"><Label>售价（元）</Label><Input v-model="skuForm.price" inputmode="decimal" required /></div>
        <div class="grid gap-2"><Label>成本（元，可空）</Label><Input v-model="skuForm.cost" inputmode="decimal" /></div>
        <Alert v-if="error" variant="destructive">
          <AlertTriangle :size="16" />
          <AlertDescription>{{ error }}</AlertDescription>
        </Alert>
      </div>
    </DsDialog>

    <DsDialog :model-value="dialog === 'override'" title="门店售价覆盖" confirm-text="保存" :confirm-loading="saving"
      @update:model-value="(v: boolean) => { if (!v) dialog = null }" @confirm="saveOverride">
      <div class="grid gap-4">
        <p class="m-0 text-sm text-fg-muted">留空并勾选“沿用目录售价”即清除门店售价覆盖。临时沽清请在商品列表中操作，不必重新发布菜单。</p>
        <label class="flex items-center gap-2 text-sm">
          <Checkbox :checked="overrideForm.inheritPrice"
            @update:checked="(v) => (overrideForm.inheritPrice = v === true)" />沿用目录售价
        </label>
        <div class="grid gap-2"><Label>门店售价（元）</Label><Input v-model="overrideForm.price" inputmode="decimal"
            :disabled="overrideForm.inheritPrice" /></div>
        <Alert v-if="error" variant="destructive">
          <AlertTriangle :size="16" />
          <AlertDescription>{{ error }}</AlertDescription>
        </Alert>
      </div>
    </DsDialog>

    <DsDialog :model-value="dialog === 'spec'" :title="editingId ? '编辑规格组' : '新建规格组'" confirm-text="保存"
      :confirm-loading="saving" @update:model-value="(v: boolean) => { if (!v) dialog = null }" @confirm="saveSpec">
      <div class="grid gap-4">
        <div v-if="editingId" class="grid gap-2"><Label>编码</Label><Input v-model="specForm.code" disabled /></div>
        <div class="grid gap-2"><Label>名称</Label><Input v-model="specForm.name" maxlength="128" required /></div>
        <div class="grid gap-2">
          <Label>选择方式</Label>
          <Select :model-value="specForm.selectionMode"
            @update:model-value="(v) => (specForm.selectionMode = String(v) as typeof specForm.selectionMode)">
            <SelectTrigger class="w-full">
              <SelectValue />
            </SelectTrigger>
            <SelectContent>
              <SelectItem value="single">单选</SelectItem>
              <SelectItem value="multiple">多选</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="grid gap-2"><Label>最少选择</Label><Input v-model="specForm.minSelect" inputmode="numeric" /></div>
        <div class="grid gap-2"><Label>最多选择</Label><Input v-model="specForm.maxSelect" inputmode="numeric" /></div>
        <div class="grid gap-2"><Label>排序</Label><Input v-model="specForm.sortOrder" inputmode="numeric" /></div>
        <Alert v-if="error" variant="destructive">
          <AlertTriangle :size="16" />
          <AlertDescription>{{ error }}</AlertDescription>
        </Alert>
      </div>
    </DsDialog>

    <DsDialog :model-value="dialog === 'specValue'" :title="editingId ? '编辑规格值' : '新建规格值'" confirm-text="保存"
      :confirm-loading="saving" @update:model-value="(v: boolean) => { if (!v) dialog = null }"
      @confirm="saveSpecValue">
      <div class="grid gap-4">
        <div class="grid gap-2"><Label>编码</Label><Input v-model="specValueForm.code" maxlength="64" required /></div>
        <div class="grid gap-2"><Label>名称</Label><Input v-model="specValueForm.name" maxlength="128" required /></div>
        <div class="grid gap-2"><Label>排序</Label><Input v-model="specValueForm.sortOrder" inputmode="numeric" /></div>
        <Alert v-if="error" variant="destructive">
          <AlertTriangle :size="16" />
          <AlertDescription>{{ error }}</AlertDescription>
        </Alert>
      </div>
    </DsDialog>

    <DsDialog :model-value="dialog === 'modifierGroup'" :title="editingId ? '编辑加料组' : '新建加料组'" confirm-text="保存"
      :confirm-loading="saving" @update:model-value="(v: boolean) => { if (!v) dialog = null }"
      @confirm="saveModifierGroup">
      <div class="grid gap-4">
        <div v-if="editingId" class="grid gap-2"><Label>编码</Label><Input v-model="modifierGroupForm.code" disabled />
        </div>
        <div class="grid gap-2"><Label>名称</Label><Input v-model="modifierGroupForm.name" maxlength="128" required />
        </div>
        <div class="grid gap-2"><Label>最少选择</Label><Input v-model="modifierGroupForm.minSelect" inputmode="numeric" />
        </div>
        <div class="grid gap-2"><Label>最多选择</Label><Input v-model="modifierGroupForm.maxSelect" inputmode="numeric" />
        </div>
        <label class="flex items-center gap-2 text-sm">
          <Checkbox :checked="modifierGroupForm.allowRepeat"
            @update:checked="(v) => (modifierGroupForm.allowRepeat = v === true)" />允许重复选择
        </label>
        <div class="grid gap-2"><Label>排序</Label><Input v-model="modifierGroupForm.sortOrder" inputmode="numeric" />
        </div>
        <Alert v-if="error" variant="destructive">
          <AlertTriangle :size="16" />
          <AlertDescription>{{ error }}</AlertDescription>
        </Alert>
      </div>
    </DsDialog>

    <DsDialog :model-value="dialog === 'modifier'" :title="editingId ? '编辑加料项' : '新建加料项'" confirm-text="保存"
      :confirm-loading="saving" @update:model-value="(v: boolean) => { if (!v) dialog = null }" @confirm="saveModifier">
      <div class="grid gap-4">
        <div class="grid gap-2"><Label>编码</Label><Input v-model="modifierForm.code" maxlength="64" required /></div>
        <div class="grid gap-2"><Label>名称</Label><Input v-model="modifierForm.name" maxlength="128" required /></div>
        <div class="grid gap-2"><Label>加价（元）</Label><Input v-model="modifierForm.price" inputmode="decimal" required />
        </div>
        <div class="grid gap-2"><Label>排序</Label><Input v-model="modifierForm.sortOrder" inputmode="numeric" /></div>
        <Alert v-if="error" variant="destructive">
          <AlertTriangle :size="16" />
          <AlertDescription>{{ error }}</AlertDescription>
        </Alert>
      </div>
    </DsDialog>

    <DsDialog :model-value="dialog === 'combo'" :title="editingId ? '编辑套餐' : '新建套餐'" confirm-text="保存"
      :confirm-loading="saving" @update:model-value="(v: boolean) => { if (!v) dialog = null }" @confirm="saveCombo">
      <div class="grid gap-4">
        <div v-if="!editingId" class="grid gap-2">
          <Label>所属分类</Label>
          <Select :model-value="comboForm.categoryId || undefined"
            @update:model-value="(v) => (comboForm.categoryId = String(v ?? ''))">
            <SelectTrigger class="w-full">
              <SelectValue placeholder="请选择分类" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem v-for="item in categories" :key="item.id" :value="item.id">{{ item.name }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="grid gap-2"><Label>名称</Label><Input v-model="comboForm.name" maxlength="128" /></div>
        <div class="grid gap-2"><Label>套餐价（元）</Label><Input v-model="comboForm.price" inputmode="decimal"
            placeholder="可留空，创建后可在构成里调整" /></div>
        <p v-if="!editingId" class="m-0 text-xs text-fg-muted">创建后会自动打开构成编辑，在那里选择普通商品加入套餐。</p>
        <Alert v-if="error" variant="destructive">
          <AlertTriangle :size="16" />
          <AlertDescription>{{ error }}</AlertDescription>
        </Alert>
      </div>
    </DsDialog>

    <DsDialog :model-value="dialog === 'comboGroup'" :title="editingId ? '编辑套餐分组' : '新建套餐分组'" confirm-text="保存"
      :confirm-loading="saving" @update:model-value="(v: boolean) => { if (!v) dialog = null }"
      @confirm="saveComboGroup">
      <div class="grid gap-4">
        <div class="grid gap-2"><Label>名称</Label><Input v-model="comboGroupForm.name" maxlength="128" required /></div>
        <div class="grid gap-2"><Label>最少选择</Label><Input v-model="comboGroupForm.minSelect" inputmode="numeric" />
        </div>
        <div class="grid gap-2"><Label>最多选择</Label><Input v-model="comboGroupForm.maxSelect" inputmode="numeric" />
        </div>
        <div class="grid gap-2"><Label>排序</Label><Input v-model="comboGroupForm.sortOrder" inputmode="numeric" /></div>
        <Alert v-if="error" variant="destructive">
          <AlertTriangle :size="16" />
          <AlertDescription>{{ error }}</AlertDescription>
        </Alert>
      </div>
    </DsDialog>

    <DsDialog :model-value="dialog === 'comboOption'" title="套餐选项" confirm-text="保存" :confirm-loading="saving"
      @update:model-value="(v: boolean) => { if (!v) dialog = null }" @confirm="saveComboOption">
      <div class="grid gap-4">
        <div class="grid gap-2">
          <Label>选项 SKU</Label>
          <Select :model-value="comboOptionForm.skuId || undefined" required
            @update:model-value="(v) => (comboOptionForm.skuId = String(v ?? ''))">
            <SelectTrigger class="w-full">
              <SelectValue placeholder="请选择可加入套餐的 SKU" />
            </SelectTrigger>
            <SelectContent>
              <SelectItem
                v-for="sku in products.flatMap((product) => (product.skus || []).map((item) => ({ ...item, productName: product.name })))"
                :key="sku.id" :value="sku.id">{{ sku.productName }} · {{ sku.name }} · {{ sku.code }}</SelectItem>
            </SelectContent>
          </Select>
        </div>
        <div class="grid gap-2"><Label>加价（元）</Label><Input v-model="comboOptionForm.priceDelta" inputmode="decimal"
            required /></div>
        <label class="flex items-center gap-2 text-sm">
          <Checkbox :checked="comboOptionForm.isDefault"
            @update:checked="(v) => (comboOptionForm.isDefault = v === true)" />默认选项
        </label>
        <div class="grid gap-2"><Label>排序</Label><Input v-model="comboOptionForm.sortOrder" inputmode="numeric" /></div>
        <Alert v-if="error" variant="destructive">
          <AlertTriangle :size="16" />
          <AlertDescription>{{ error }}</AlertDescription>
        </Alert>
      </div>
    </DsDialog>

    <DsDialog v-model="unitDialogOpen" :title="editingId ? '编辑单位' : '新建单位'" confirm-text="保存" :confirm-loading="saving"
      @confirm="saveUnit">
      <div class="grid gap-4">
        <div class="grid gap-2"><Label>名称</Label><Input v-model="unitForm.name" maxlength="32"
            placeholder="如：克 / 瓶 / 杯 / 份" /></div>
        <div class="grid gap-2"><Label>排序</Label><Input v-model="unitForm.sortOrder" inputmode="numeric" /></div>
        <p class="m-0 text-xs text-fg-muted">单位填每件的规格，如 360g、500ml、瓶、杯、份；SKU 的数量填件数，规格名自动拼成「单位 * 数量」，如 360g * 1、500ml *
          12。单位改名会同步更新商品展示。</p>
        <Alert v-if="error" variant="destructive">
          <AlertTriangle :size="16" />
          <AlertDescription>{{ error }}</AlertDescription>
        </Alert>
      </div>
    </DsDialog>
  </section>
</template>
