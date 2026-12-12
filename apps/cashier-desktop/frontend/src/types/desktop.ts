export interface UserDTO {
  id: string
  tenantId: string
  username: string
  displayName: string
}

export interface SessionDTO {
  user: UserDTO
  storeId?: string
  tenantId?: string
  kind?: 'tenant' | 'platform' | string
  authenticated: boolean
}

export interface TenantDTO {
  id: string
  code: string
  name: string
  status: number
}

export interface TenantPageDTO {
  items: TenantDTO[]
  page: number
  pageSize: number
  total: number
}

export interface ListTenantsInput {
  keyword: string
  status: number
  page: number
  pageSize: number
}

export interface StoreDTO {
  storeId: string
  code: string
  name: string
}

export interface CashDrawerDTO {
  id: string
  storeId: string
  code: string
  name: string
  deviceId: string
  isDefault?: boolean
  status: number
}

export interface StoreSettingsDTO {
  id: string
  tenantId: string
  code: string
  name: string
  timezone: string
  businessDayCutoff: string
  businessHoursStart: string
  businessHoursEnd: string
  serviceChargeRateBasisPoints: number
  packagingFeeAmount: number
  roundingMode: string
  refundApprovalRequired: boolean
  status: number
  updatedAt?: string
}

export interface UpdateStoreSettingsInput {
  name: string
  timezone: string
  businessDayCutoff: string
  businessHoursStart: string
  businessHoursEnd: string
  serviceChargeRateBasisPoints: number
  packagingFeeAmount: number
  roundingMode: string
  refundApprovalRequired: boolean
}

export interface CreateCashDrawerInput {
  name: string
  deviceId?: string
}

export interface UpdateCashDrawerInput {
  name: string
  deviceId: string
}

export interface MenuSku {
  id: string
  code: string
  name: string
  finalPriceAmount: number
  available: boolean
  isDefault: boolean
  sortOrder: number
  specValueIds: string[]
  trackStock?: boolean
  stockQty?: number | null
  quantityValue?: number | null
  unitName?: string
}

export interface MenuSpecValue {
  id: string
  code: string
  name: string
  sortOrder: number
}

export interface MenuSpecGroup {
  id: string
  code: string
  name: string
  sortOrder?: number
  values: MenuSpecValue[]
}

export interface MenuModifier {
  id: string
  code: string
  name: string
  priceAmount: number
  sortOrder: number
}

export interface MenuModifierGroup {
  id: string
  code?: string
  name: string
  minSelect: number
  maxSelect: number
  allowRepeat?: boolean
  sortOrder?: number
  modifiers?: MenuModifier[]
}

export interface MenuComboOption {
  id: string
  skuId: string
  code?: string
  name: string
  productName?: string
  available: boolean
  priceDeltaAmount: number
  isDefault?: boolean
  sortOrder?: number
}

export interface MenuComboGroup {
  id: string
  name: string
  minSelect: number
  maxSelect: number
  sortOrder?: number
  options: MenuComboOption[]
}

export interface MenuComboItem {
  id: string
  skuId: string
  code?: string
  name: string
  productId?: string
  productCode?: string
  productName?: string
  unitName?: string
  quantity: number
  available: boolean
  sortOrder?: number
}

export interface MenuProduct {
  id: string
  code: string
  name: string
  productType: 'standard' | 'combo' | string
  unitName?: string
  sortOrder: number
  skus: MenuSku[]
  specGroups: MenuSpecGroup[]
  modifierGroups: MenuModifierGroup[]
  combo?: { id: string; code?: string; name: string; priceAmount?: number; items?: MenuComboItem[]; groups: MenuComboGroup[] }
}

export interface MenuCategory {
  id: string
  code: string
  name: string
  sortOrder: number
  products: MenuProduct[]
}

export interface MenuSnapshotV2 {
  schemaVersion: 2
  storeId: string
  version?: number
  publishedAt?: string
  categories: MenuCategory[]
}

export interface MeDTO {
  tenantId: string
  userId: string
  storeId?: string
  username: string
  displayName: string
  dataScope: string
}

export interface CashierDataDTO {
  me: MeDTO
  permissions: string[]
  menu: {
    id: string
    storeId: string
    version: number
    snapshot: MenuSnapshotV2 | string
    snapshotSha256: string
    publishedAt: string
  }
  cashDrawers: CashDrawerDTO[]
  currentShift?: ShiftDTO
}

export interface ShiftDTO {
  id: string
  tenantId?: string
  storeId: string
  drawerId: string
  shiftNo: string
  status: string
  openedBy?: string
  platformOpenedBy?: string
  openedAt?: string
  openingFloatAmount: number
  closedBy?: string
  platformClosedBy?: string
  closedAt?: string
  expectedCashAmount?: number
  actualCashAmount?: number
  varianceAmount?: number
  note?: string
}

export interface ShiftPageDTO {
  items: ShiftDTO[]
  page: number
  pageSize: number
  total: number
}

export interface ListShiftsInput {
  status?: string
  page: number
  pageSize: number
}

export interface CashMovementDTO {
  id: string
  tenantId?: string
  storeId?: string
  shiftId: string
  sequenceNo: number
  movementType: string
  amount: number
  paymentTransactionId?: string
  refundTransactionId?: string
  reason: string
  actorUserId?: string
  platformActorId?: string
  requestId?: string
  occurredAt: string
}

export interface ShiftCashSummaryDTO {
  openingFloatAmount: number
  cashSalesAmount: number
  cashRefundAmount: number
  cashInAmount: number
  cashOutAmount: number
  cashDropAmount: number
  expectedCashAmount: number
}

export interface ShiftDetailDTO extends ShiftDTO {
  summary: ShiftCashSummaryDTO
  movements: CashMovementDTO[]
}

export interface CreateShiftCashMovementInput {
  movementType: 'cash_out' | 'cash_drop'
  amount: number
  reason: string
}

export interface CloseShiftInput {
  actualCashAmount: number
  note?: string
}

export interface HandoverCandidateDTO {
  id: string
  username: string
  displayName: string
}

export interface HandoverShiftInput {
  successorUserId: string
  actualCashAmount: number
  note?: string
}

export interface HandoverShiftResultDTO {
  closedShift: ShiftDTO
  openedShift: ShiftDTO
}

export interface QuickSaleResultDTO {
  order: { id: string; totalAmount: number; status: string }
  payment: {
    id: string
    orderId: string
    amount: number
    receivedAmount: number
    changeAmount: number
    status: string
  }
  idempotencyKey: string
}

export interface PaidTicket {
  orderId: string
  paymentId: string
  amount: number
  paidAt: string
}

export interface CashRefundDTO {
  id: string
  orderId: string
  paymentTransactionId: string
  refundNo: string
  requestedAmount: number
  reason: string
  status: string
  requestedAt?: string
  rejectionReason?: string
  completedAt?: string
  channelStatus?: string
  wxRefundId?: string
}

export interface CashRefundablePaymentDTO {
  paymentTransactionId: string
  channel: string
  amount: number
  reservedAmount: number
  refundableAmount: number
  refunds: CashRefundDTO[]
}

export interface OrderRefundItemDTO {
  id: string
  productName: string
  skuName: string
  status: string
  quantity: number
  totalAmount: number
  refundedQuantity: number
  refundedAmount: number
  refundableQuantity: number
}

export interface AutoRefundDTO {
  status: string
  amount: number
  channel?: string
  message?: string
}

export interface ReturnOrderItemResultDTO {
  order: OrderDetailDTO
  autoRefund?: AutoRefundDTO
}

export interface OrderRefundContextDTO {
  orderId: string
  orderNo: string
  status: string
  refundApprovalRequired: boolean
  payments: CashRefundablePaymentDTO[]
  items: OrderRefundItemDTO[]
}

export interface RefundItemSelectionInput {
  orderItemId: string
  quantity: number
}

export interface RequestOrderRefundInput {
  orderId: string
  paymentTransactionId: string
  fullRefund: boolean
  items: RefundItemSelectionInput[]
  reason: string
}

export interface WechatRefundResultDTO {
  refund: CashRefundDTO
  outRefundNo: string
  wxRefundId?: string
  channelStatus: string
  idempotent: boolean
}

export interface OrderCashRefundContextDTO {
  orderId: string
  orderNo: string
  status: string
  refundApprovalRequired: boolean
  payments: CashRefundablePaymentDTO[]
}

export interface CashRefundPageDTO {
  items: CashRefundDTO[]
  page: number
  pageSize: number
  total: number
}

export interface ListCashRefundsInput {
  status?: string
  page: number
  pageSize: number
}

export interface RequestCashRefundInput {
  orderId: string
  paymentTransactionId: string
  amount: number
  reason: string
}

export interface CashRefundResultDTO {
  refund: CashRefundDTO
  idempotent: boolean
}

export interface DecideCashRefundInput {
  refundId: string
  approve: boolean
  rejectionReason?: string
}

export interface CompleteCashRefundInput {
  refundId: string
  shiftId: string
}

export interface CashRefundCompletionDTO {
  refund: CashRefundDTO
  transaction: { id: string; shiftId: string; amount: number; status: string }
  idempotent: boolean
}

export interface SaleModifierSelection {
  groupId: string
  modifierId: string
  quantity: number
}

export interface SaleComboSelection {
  groupId: string
  optionId: string
  quantity: number
}

export interface ItemSelection {
  skuId: string
  modifiers: SaleModifierSelection[]
  combo: SaleComboSelection[]
}

export interface SaleProduct {
  id: string
  categoryId: string
  categoryName: string
  name: string
  code: string
  menuProduct: MenuProduct
  sku: MenuSku | null
  enabled: boolean
  needsConfiguration: boolean
  unavailableReason?: string
}

export interface CartItem {
  key: string
  product: SaleProduct
  skuId: string
  skuName: string
  summary: string
  quantity: number
  modifiers: SaleModifierSelection[]
  combo: SaleComboSelection[]
}

export interface QuoteLineDTO {
  skuId: string
  productName: string
  skuName: string
  quantity: number
  unitPriceAmount: number
  modifierAmount: number
  comboDeltaAmount: number
  totalAmount: number
  selectionSummary?: string
}

export interface QuoteOrderDTO {
  lines: QuoteLineDTO[]
  subtotalAmount: number
  discountAmount: number
  serviceChargeAmount: number
  packagingFeeAmount: number
  taxAmount: number
  roundingAmount: number
  totalAmount: number
}

export interface AdminRoleDTO { id: string; code: string; name: string; dataScope: string; builtIn: boolean; status: number }
export interface AdminStoreDTO { id: string; code: string; name: string; status: number }
export interface AdminUserDTO {
  id: string; username: string; displayName: string; phone?: string; status: number
  departmentId?: string; departmentName?: string
  roles: AdminRoleDTO[]; stores: AdminStoreDTO[]; lastLoginAt?: string; createdAt: string; updatedAt: string
}
export interface AdminUserPageDTO { items: AdminUserDTO[]; page: number; pageSize: number; total: number }
export interface ListAdminUsersInput { keyword: string; status: number; page: number; pageSize: number }
export interface CreateAdminUserInput {
  username: string; displayName: string; phone: string; password: string; roleIds: string[]; storeIds: string[]
  departmentId?: string
}
export interface UpdateAdminUserInput { displayName: string; phone: string; departmentId?: string }
export interface AdminDepartmentDTO {
  id: string; parentId?: string; code: string; name: string; sortOrder: number; status: number
  remark?: string; children: AdminDepartmentDTO[]; createdAt: string; updatedAt: string
}
export interface AdminDepartmentListDTO { items: AdminDepartmentDTO[] }
export interface CreateAdminDepartmentInput { name: string; parentId: string; sortOrder: number; remark: string }
export interface UpdateAdminDepartmentInput { name: string; parentId: string; sortOrder: number; remark: string }
export interface AdminDictionaryTypeDTO {
  id: string; code: string; name: string; sortOrder: number; status: number; remark?: string; itemCount: number; createdAt: string; updatedAt: string
}
export interface AdminDictionaryTypePageDTO { items: AdminDictionaryTypeDTO[]; page: number; pageSize: number; total: number }
export interface CreateAdminDictionaryTypeInput { code: string; name: string; sortOrder: number; remark: string }
export interface UpdateAdminDictionaryTypeInput { name: string; sortOrder: number; remark: string }
export interface ListAdminDictionaryTypesInput { keyword: string; status: number; page: number; pageSize: number }
export interface AdminDictionaryItemDTO {
  id: string; typeId: string; code: string; name: string; value?: string; sortOrder: number; status: number; remark?: string; createdAt: string; updatedAt: string
}
export interface AdminDictionaryItemPageDTO { items: AdminDictionaryItemDTO[]; page: number; pageSize: number; total: number }
export interface CreateAdminDictionaryItemInput { code: string; name: string; value: string; sortOrder: number; remark: string }
export interface UpdateAdminDictionaryItemInput { name: string; value: string; sortOrder: number; remark: string }
export interface ListAdminDictionaryItemsInput { keyword: string; status: number; page: number; pageSize: number }
export interface DictionaryLookupDTO { type: AdminDictionaryTypeDTO; items: AdminDictionaryItemDTO[] }
export interface DictionaryLookupMapDTO { items: Record<string, DictionaryLookupDTO> }

export interface AdminPermissionDTO { id: string; code: string; name: string; module: string; description: string }
export interface AdminMenuDTO {
  id: string; parentId?: string; code: string; name: string; route?: string; icon?: string
  permissionCode?: string; type: string; sortOrder: number; visible: boolean
}
export interface AdminRoleDetailDTO extends AdminRoleDTO {
  permissions: AdminPermissionDTO[]; menus: AdminMenuDTO[]; memberCount: number; createdAt: string; updatedAt: string
}
export interface AdminRolePageDTO { items: AdminRoleDetailDTO[]; page: number; pageSize: number; total: number }
export interface AdminRoleMemberDTO {
  id: string; username: string; displayName: string; phone?: string; status: number; lastLoginAt?: string; createdAt: string
}
export interface AdminRoleMemberPageDTO { items: AdminRoleMemberDTO[]; page: number; pageSize: number; total: number }
export interface AdminPermissionModuleDTO { module: string; name: string; permissions: AdminPermissionDTO[] }
export interface AdminPermissionTreeDTO { modules: AdminPermissionModuleDTO[]; menus: AdminMenuDTO[] }
export interface ListAdminRolesInput { keyword: string; status: number; page: number; pageSize: number }
export interface AuthMenuNode {
  code: string
  name: string
  route?: string
  icon?: string
  type: string
  children?: AuthMenuNode[]
}
export interface CreateAdminRoleInput { code: string; name: string; dataScope: string; permissionIds: string[]; menuIds: string[] }
export interface UpdateAdminRoleInput { name: string; dataScope: string }



export interface PlatformMenuDTO {
  id: string
  parentId?: string
  code: string
  name: string
  route?: string
  icon?: string
  permissionCode?: string
  type: string
  sortOrder: number
  visible: boolean
  audience?: string
  children?: PlatformMenuDTO[]
}
export interface CreatePlatformMenuInput {
  name: string
  route?: string
  icon?: string
  parentId?: string
  menuType: string
  sortOrder: number
  visible: boolean
  permissionCode?: string
  audience: string
}
export interface UpdatePlatformMenuInput {
  name: string
  route?: string
  icon?: string
  parentId?: string
  menuType: string
  sortOrder: number
  visible: boolean
  permissionCode?: string
  audience: string
}
export interface PlatformPermissionOptionDTO {
  id: string
  code: string
  name: string
  module: string
  description: string
}

export interface RestaurantStoreDTO {
  id: string
  code: string
  name: string
  timezone?: string
  businessDayCutoff?: string
  status: number
}
export interface CreateRestaurantStoreInput {
  name: string
  businessDayCutoff?: string
}
export interface CreateRestaurantInput {
  name: string
  store: CreateRestaurantStoreInput
}
export interface UpdateRestaurantInput {
  name: string
}

export interface DiningSessionDTO {
  id: string
  tableId: string
  guestCount: number
  serviceMode: 'dine_in' | 'takeaway' | string
  status: string
  openedAt: string
  note: string
  cookingOrderCount: number
  readyOrderCount: number
  pendingAcceptCount?: number
  activeOrderId?: string
  activeOrderTotal?: number
  activeOrderStatus?: string
  orderTotal: number
  paidAmount: number
  unpaidAmount: number
}
export interface DiningTableDTO {
  id: string
  areaId: string
  code: string
  name: string
  capacity: number
  sortOrder: number
  status: number
  qrToken?: string
  qrStatus: number
  qrScanCount: number
  qrLastScannedAt?: string
  occupied: boolean
  floorStatus: 'idle' | 'opened' | 'pending_accept' | 'dining' | 'checkout' | 'paid' | 'disabled' | string
  openSession?: DiningSessionDTO | null
}
export interface TableQRBatchItem {
  filename: string
  dataUrl: string
}
export interface TableQRBatchResult {
  directory: string
  count: number
}
export interface TableMiniCodeDTO {
  contentType: string
  imageBase64: string
}
export interface DiningAreaDTO {
  id: string
  code: string
  name: string
  sortOrder: number
  status: number
}
export interface OpenDiningSessionInput {
  guestCount: number
  serviceMode: 'dine_in' | 'takeaway'
  note?: string
}
export interface CreateDiningAreaInput {
  code: string
  name: string
  sortOrder?: number
}
export interface CreateDiningTableInput {
  areaId?: string
  code?: string
  name?: string
  kind?: 'hall' | 'room' | 'pack'
  capacity: number
  sortOrder?: number
}
export interface UpdateDiningAreaInput {
  code: string
  name: string
  sortOrder: number
}
export interface ReorderDiningAreasInput {
  areaIds: string[]
}
export interface UpdateDiningTableInput {
  areaId: string
  code: string
  name: string
  capacity: number
  sortOrder: number
}
/** 收款成功弹窗的展示信息（现金/微信共用，前端本地组装，不走桥接）。 */
export interface SaleSuccessInfo {
  orderId: string
  orderNo?: string
  totalAmount: number
  methodLabel: string
  receivedAmount?: number
  changeAmount?: number
}

export interface OrderLineDTO {
  id: string
  batchNo?: number
  productName: string
  skuName: string
  quantity: number
  amount: number
  note?: string
  selectionSummary?: string
}
export interface OrderDetailDTO {
  id: string
  orderNo: string
  orderType?: string
  source?: string
  status: string
  acceptanceStatus?: string
  rejectReason?: string
  pendingBatchNo?: number
  held?: boolean
  businessDay?: string
  guestCount?: number
  tableCode?: string
  createdAt?: string
  subtotalAmount?: number
  discountAmount?: number
  serviceChargeAmount?: number
  packagingFeeAmount?: number
  taxAmount?: number
  roundingAmount?: number
  totalAmount: number
  note?: string
  items: OrderLineDTO[]
  payment?: OrderPaymentSummaryDTO
  refund?: OrderRefundSummaryDTO
  events?: OrderTimelineEventDTO[]
  returns?: OrderItemReturnDTO[]
}
export interface OrderPaymentViewDTO {
  id: string
  transactionNo?: string
  channel: string
  amount: number
  receivedAmount: number
  changeAmount: number
  status: string
  paidAt?: string
}
export interface OrderPaymentSummaryDTO {
  status: string
  paidAmount: number
  refundedAmount: number
  payments: OrderPaymentViewDTO[]
}
export interface OrderRefundSummaryDTO {
  completedAmount: number
  reservedAmount: number
  refundableAmount: number
  refunds: CashRefundDTO[]
}
export interface OrderTimelineEventDTO {
  id: string
  sequenceNo: number
  eventType: string
  fromStatus?: string
  toStatus?: string
  actorUserId?: string
  createdAt?: string
}
export interface OrderItemReturnDTO {
  id: string
  orderItemId: string
  productName: string
  quantity: number
  returnAmount: number
  reason: string
  returnedBy?: string
  returnedAt?: string
}
export interface OrderSummaryDTO {
  id: string
  orderNo: string
  orderType: string
  source: string
  status: string
  acceptanceStatus?: string
  rejectReason?: string
  pendingBatchNo?: number
  held: boolean
  paymentStatus: string
  refundStatus?: string
  businessDay?: string
  createdBy?: string
  tableId?: string
  tableCode?: string
  guestCount: number
  totalAmount: number
  paidAmount: number
  refundedAmount: number
  createdAt: string
}
export interface OrderAcceptanceDTO {
  orderId: string
  acceptanceStatus: string
  status: string
  rejectReason?: string
  idempotent: boolean
}
export interface OrderPageDTO {
  items: OrderSummaryDTO[]
  page: number
  pageSize: number
  total: number
}
export interface ListOrdersInput {
  orderNo?: string
  createdFrom?: string
  createdTo?: string
  businessDay?: string
  status?: string
  payment?: string
  cashierId?: string
  tableId?: string
  sessionId?: string
  source?: string
  acceptance?: string
  incomplete?: boolean
  held?: string
  page: number
  pageSize: number
}
export type SaleChannel = 'dine_in' | 'takeaway' | 'quick_sale'
export interface HeldOrderDTO {
  id: string
  orderNo: string
  orderType: SaleChannel | string
  diningSessionId?: string
  tableId?: string
  tableCode?: string
  guestCount: number
  itemCount: number
  totalAmount: number
  note: string
  createdAt?: string
}
export interface HoldTicketInput {
  orderType: SaleChannel
  sessionId?: string
  publicationId: string
  items: Array<{ skuId: string; quantity: number; note?: string; modifiers?: SaleModifierSelection[]; combo?: SaleComboSelection[] }>
  guestCount: number
  note?: string
}
export interface OrderHeldDTO {
  orderId: string
  held: boolean
}
export interface PayRecalledOrderInput {
  orderId: string
  shiftId: string
  receivedAmount: number
}
/** 对已有订单登记一笔现金收款：amount 为计入订单的金额（分），receivedAmount 为实付现金（分）。混合支付时 amount 小于待付。 */
export interface CreateCashPaymentInput {
  orderId: string
  shiftId: string
  amount: number
  receivedAmount: number
}
export interface CashPaymentResultDTO {
  payment: {
    id: string
    orderId: string
    amount: number
    receivedAmount: number
    changeAmount: number
    status: string
  }
  idempotent: boolean
}
export interface TableSaleInput {
  orderType: 'dine_in' | 'takeaway'
  sessionId: string
  publicationId: string
  items: Array<{ skuId: string; quantity: number; note?: string; modifiers?: SaleModifierSelection[]; combo?: SaleComboSelection[] }>
  guestCount: number
  note?: string
  expectedAmount: number
  activeOrderId?: string
  activeOrderTotal: number
  shiftId?: string
  receivedAmount: number
  pay: boolean
}

export interface LoginPreferencesDTO {
  remember: boolean
  baseURL: string
  username: string
  password: string
}

export interface CatalogListInput {
  categoryId?: string
  keyword: string
  status: number
  page: number
  pageSize: number
}

export interface CatalogCategoryDTO {
  id: string
  parentId?: string
  code: string
  name: string
  description: string
  sortOrder: number
  status: number
}

export interface CatalogCategoryPageDTO {
  items: CatalogCategoryDTO[]
  page: number
  pageSize: number
  total: number
}

export interface CatalogCategoryInput {
  parentId?: string
  code: string
  name: string
  description: string
  sortOrder: number
}

export interface CatalogUnitDTO {
  id: string
  code: string
  name: string
  sortOrder: number
  status: number
}

export interface CatalogUnitsDTO {
  items: CatalogUnitDTO[]
}

export interface CatalogUnitInput {
  name: string
  sortOrder: number
}

export interface StoreSKUOverrideDTO {
  storeId: string
  skuId: string
  priceAmount?: number | null
  isAvailable?: boolean | null
}

export interface CatalogSKUDTO {
  id: string
  productId: string
  code: string
  name: string
  barcode?: string
  quantityValue?: number | null
  unitId?: string
  unitName?: string
  priceAmount: number
  costAmount?: number | null
  isDefault: boolean
  sortOrder: number
  status: number
  storeOverride?: StoreSKUOverrideDTO
}

export interface CatalogSKUInput {
  productId?: string
  code: string
  name: string
  barcode?: string
  quantityValue?: number | null
  unitId?: string
  priceAmount: number
  costAmount?: number | null
  isDefault: boolean
  sortOrder: number
}

export interface CatalogProductDTO {
  id: string
  categoryId: string
  code: string
  name: string
  description: string
  imageUrl: string
  productType: string
  unitName: string
  unitId?: string
  sortOrder: number
  status: number
}

export interface CatalogProductListItemDTO extends CatalogProductDTO {
  skus: CatalogSKUDTO[]
}

export interface CatalogProductPageDTO {
  items: CatalogProductListItemDTO[]
  page: number
  pageSize: number
  total: number
}

export interface CatalogProductInput {
  categoryId: string
  code: string
  name: string
  description: string
  imageUrl?: string
  productType?: string
  unitName: string
  unitId?: string
  sortOrder: number
}

export interface CatalogSpecValueDTO {
  id: string
  specGroupId: string
  code: string
  name: string
  sortOrder: number
  status: number
}

export interface CatalogSpecGroupDTO {
  id: string
  code: string
  name: string
  selectionMode: string
  minSelect: number
  maxSelect: number
  sortOrder: number
  status: number
  values?: CatalogSpecValueDTO[]
}

export interface CatalogSpecGroupPageDTO {
  items: CatalogSpecGroupDTO[]
  page: number
  pageSize: number
  total: number
}

export interface CatalogSpecGroupInput {
  code: string
  name: string
  selectionMode?: string
  minSelect: number
  maxSelect: number
  sortOrder: number
}

export interface CatalogSpecValueInput {
  specGroupId?: string
  code: string
  name: string
  sortOrder: number
}

export interface CatalogModifierDTO {
  id: string
  modifierGroupId: string
  code: string
  name: string
  priceAmount: number
  sortOrder: number
  status: number
}

export interface CatalogModifierGroupDTO {
  id: string
  code: string
  name: string
  minSelect: number
  maxSelect: number
  allowRepeat: boolean
  sortOrder: number
  status: number
  modifiers?: CatalogModifierDTO[]
}

export interface CatalogModifierGroupPageDTO {
  items: CatalogModifierGroupDTO[]
  page: number
  pageSize: number
  total: number
}

export interface CatalogModifierGroupInput {
  code: string
  name: string
  minSelect: number
  maxSelect: number
  allowRepeat: boolean
  sortOrder: number
}

export interface CatalogModifierInput {
  modifierGroupId?: string
  code: string
  name: string
  priceAmount: number
  sortOrder: number
}

export interface CatalogComboOptionDTO {
  id: string
  comboGroupId: string
  skuId: string
  priceDeltaAmount: number
  isDefault: boolean
  sortOrder: number
  status: number
}

export interface CatalogComboGroupDTO {
  id: string
  comboId: string
  name: string
  minSelect: number
  maxSelect: number
  sortOrder: number
  options?: CatalogComboOptionDTO[]
}

export interface CatalogComboItemDTO {
  id: string
  comboId: string
  skuId: string
  quantity: number
  sortOrder: number
  skuCode?: string
  skuName?: string
  productId?: string
  productCode?: string
  productName?: string
  unitName?: string
}

export interface CatalogComboDTO {
  id: string
  productId: string
  code: string
  name: string
  priceAmount: number
  status: number
  items?: CatalogComboItemDTO[]
  groups?: CatalogComboGroupDTO[]
}

export interface CatalogComboPageDTO {
  items: CatalogComboDTO[]
  page: number
  pageSize: number
  total: number
}

export interface CatalogComboInput {
  productId?: string
  code: string
  name: string
  priceAmount?: number | null
}

export interface CatalogComboItemInput {
  skuId: string
  quantity: number
  sortOrder: number
}

export interface CatalogComboItemsDTO {
  items: CatalogComboItemDTO[]
}

export interface CatalogSKUStockDTO {
  storeId: string
  skuId: string
  trackStock: boolean
  stockQty: number
  warnQty?: number | null
  defaultQty?: number | null
  autoRefill: boolean
  updatedAt?: string
}

export interface CatalogSKUStockInput {
  trackStock: boolean
  stockQty: number
  warnQty?: number | null
  remark?: string
  defaultQty?: number | null
  autoRefill?: boolean
}

export interface CatalogStockMovementDTO {
  id: string
  storeId: string
  skuId: string
  movementType: string
  changeQty: number
  beforeQty: number
  afterQty: number
  remark?: string
  createdAt?: string
}

export interface CatalogStockMovementPageDTO {
  items: CatalogStockMovementDTO[]
  page: number
  pageSize: number
  total: number
}

export interface CatalogComboGroupInput {
  name: string
  minSelect: number
  maxSelect: number
  sortOrder: number
}

export interface CatalogComboOptionInput {
  skuId: string
  priceDeltaAmount: number
  isDefault: boolean
  sortOrder: number
}

export interface CatalogProductSpecGroupDetailDTO {
  productId: string
  specGroupId: string
  sortOrder: number
  group: CatalogSpecGroupDTO
  values: CatalogSpecValueDTO[]
}

export interface CatalogProductModifierGroupDetailDTO {
  productId: string
  modifierGroupId: string
  minSelect?: number
  maxSelect?: number
  sortOrder: number
  group: CatalogModifierGroupDTO
  modifiers: CatalogModifierDTO[]
}

export interface CatalogProductDetailDTO extends CatalogProductDTO {
  skus: CatalogSKUDTO[]
  specGroups: CatalogProductSpecGroupDetailDTO[]
  modifierGroups: CatalogProductModifierGroupDetailDTO[]
  combo?: CatalogComboDTO
}

export interface DraftMenuDTO {
  schemaVersion: number
  storeId: string
  categories: unknown
}

export interface MenuPublicationSummaryDTO {
  id: string
  storeId: string
  version: number
  idempotencyKey: string
  snapshotSha256: string
  publishedBy?: string
  platformPublishedBy?: string
  publishedAt: string
}

export interface MenuPublicationPageDTO {
  items: MenuPublicationSummaryDTO[]
  page: number
  pageSize: number
  total: number
}

export interface StoreSKUOverrideInput {
  priceAmount?: number | null
  isAvailable?: boolean | null
}

export type MenuPublicationDTO = CashierDataDTO['menu']

export interface StorePrinterDTO {
  id: string
  sn: string
  name: string
  purpose: string // receipt 前台小票 / kitchen 后厨出单 / label 标签
  copies: number
  status: number // 1 启用 / 2 停用
  onlineStatus: number // 0 离线 / 1 在线正常 / 2 在线异常 / -1 未知
}

export interface StorePrintSettingsDTO {
  autoPrintKitchen: boolean
  autoPrintReceipt: boolean
  receiptTemplate: string
}

export interface PrinterTemplateDTO {
  id: string
  printerId: string
  name: string
  content: string
  isDefault: boolean
}

export interface SavePrinterTemplateInput {
  printerId: string
  id: string
  name: string
  content: string
  isDefault: boolean
}

export interface PrinterListDTO {
  configured: boolean
  printers: StorePrinterDTO[]
  settings: StorePrintSettingsDTO
}

export interface CreatePrinterInput {
  sn: string
  name: string
  purpose: string
  copies: number
}

export interface UpdatePrinterInput {
  name?: string
  purpose?: string
  copies?: number
  status?: number
}

export interface TenantPayConfigDTO {
  id: string
  tenantId: string
  mode: string // direct 直连商户 / service_provider 服务商
  wxAppid: string
  wxMchid: string
  wxSubMchid: string
  certSerialNo: string
  apiV3KeySet: boolean // APIv3 密钥只显示是否已设置，不回显
  apiV2KeySet: boolean // APIv2 密钥（付款码支付签名用）同样只显示是否已设置
  privateKeyPath: string
  wxPayPublicKeyId: string // 微信支付公钥ID（公钥验签模式，与公钥文件路径成对）
  wxPayPublicKeyPath: string
  notifyBaseUrl: string
  status: string // enabled 启用 / disabled 停用
  configured: boolean
  createdAt?: string
  updatedAt?: string
}

// QuickOrderDTO 是快速收银金额单（无菜品明细，金额即总额）。
export interface QuickOrderDTO {
  id: string
  orderNo: string
  status: string
  totalAmount: number // 分
  createdAt?: string
  idempotent: boolean
}

export interface CreateQuickOrderInput {
  amount: number // 分
  note: string
}

// WechatMicropayResultDTO 是付款码收款结果：status 为 processing / succeeded / failed / closed。
export interface WechatMicropayResultDTO {
  paymentIntentId: string
  paymentAttemptId: string
  outTradeNo: string
  amount: number // 分
  status: string
  failureReason?: string
}

export interface SavePayConfigInput {
  mode: string
  wxAppid: string
  wxMchid: string
  wxSubMchid: string
  certSerialNo: string
  apiV3Key: string // 空 = 保留已保存的密钥
  apiV2Key: string // 空 = 保留已保存的密钥（付款码支付签名用）
  privateKeyPath: string
  wxPayPublicKeyId: string
  wxPayPublicKeyPath: string
  notifyBaseUrl: string
  status: string
}

/** 操作审计事件（验收点 13 操作日志）。 */
export interface AuditEventDTO {
  id: string
  storeId: string
  actorUserId?: string
  platformActorId?: string
  action: string
  resourceType: string
  resourceId: string
  requestId: string
  beforeData?: unknown
  afterData?: unknown
  ipAddress: string
  createdAt: string
}

export interface AuditEventPageDTO {
  items: AuditEventDTO[]
  page: number
  pageSize: number
  total: number
}

export interface ListAuditEventsInput {
  action?: string
  resourceType?: string
  resourceId?: string
  requestId?: string
  actorUserId?: string
  page?: number
  pageSize?: number
}

/** 桌面端更新检查结果。 */
export interface UpdateCheckDTO {
  currentVersion: string
  latestVersion: string
  hasUpdate: boolean
  downloadUrl: string
  releaseNotes: string
  serverVersion: string
}

/** 桌面端发布记录。 */
export interface AppReleaseDTO {
  id: string
  version: string
  objectName: string
  downloadUrl: string
  fileName: string
  fileSize: number
  releaseNotes: string
  createdBy: string
  createdAt: string
}
