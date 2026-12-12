import type {
  AdminPermissionTreeDTO, AdminRoleDTO, AdminRoleDetailDTO, AdminRoleMemberPageDTO, AdminRolePageDTO,
  AdminDepartmentDTO, AdminDepartmentListDTO, AdminDictionaryItemDTO, AdminDictionaryItemPageDTO, AdminDictionaryTypeDTO, AdminDictionaryTypePageDTO, AdminStoreDTO, AdminUserDTO, AdminUserPageDTO, CashierDataDTO, AuthMenuNode, CreateAdminDepartmentInput, CreateAdminDictionaryItemInput, CreateAdminDictionaryTypeInput, CreateAdminRoleInput, CreateAdminUserInput, DictionaryLookupDTO, DictionaryLookupMapDTO,
  ListAdminRolesInput, ListAdminUsersInput, ListTenantsInput, MeDTO, QuickSaleResultDTO, QuoteOrderDTO, SaleComboSelection, SaleModifierSelection, SessionDTO, ShiftDTO, ShiftDetailDTO,
  ShiftPageDTO, ListShiftsInput, CashMovementDTO, CreateShiftCashMovementInput, CloseShiftInput, HandoverCandidateDTO, HandoverShiftInput, HandoverShiftResultDTO, StoreDTO,
  TenantDTO, TenantPageDTO, ListAdminDictionaryItemsInput, ListAdminDictionaryTypesInput, UpdateAdminDepartmentInput, UpdateAdminDictionaryItemInput, UpdateAdminDictionaryTypeInput, UpdateAdminRoleInput, UpdateAdminUserInput, CreatePlatformMenuInput, UpdatePlatformMenuInput, PlatformMenuDTO, PlatformPermissionOptionDTO, CreateRestaurantInput, CreateRestaurantStoreInput,
  RestaurantStoreDTO, UpdateRestaurantInput, StoreSettingsDTO, UpdateStoreSettingsInput,
  CashDrawerDTO, CreateCashDrawerInput, UpdateCashDrawerInput, LoginPreferencesDTO,
  DiningAreaDTO, DiningTableDTO, DiningSessionDTO, OpenDiningSessionInput, CreateDiningAreaInput, CreateDiningTableInput, UpdateDiningAreaInput, ReorderDiningAreasInput, UpdateDiningTableInput, TableSaleInput, OrderDetailDTO, OrderAcceptanceDTO, ReturnOrderItemResultDTO, ListOrdersInput, OrderPageDTO,
  TableMiniCodeDTO, TableQRBatchItem, TableQRBatchResult,
  StorePrinterDTO, PrinterListDTO, CreatePrinterInput, UpdatePrinterInput, StorePrintSettingsDTO, PrinterTemplateDTO, SavePrinterTemplateInput,
  TenantPayConfigDTO, SavePayConfigInput, QuickOrderDTO, CreateQuickOrderInput, WechatMicropayResultDTO,
  HeldOrderDTO, HoldTicketInput, OrderHeldDTO, PayRecalledOrderInput, CreateCashPaymentInput, CashPaymentResultDTO, AuditEventPageDTO, ListAuditEventsInput, UpdateCheckDTO, AppReleaseDTO, SaleChannel,
  OrderCashRefundContextDTO, CashRefundPageDTO, ListCashRefundsInput, RequestCashRefundInput, CashRefundResultDTO, DecideCashRefundInput, CompleteCashRefundInput, CashRefundCompletionDTO,
  OrderRefundContextDTO, RequestOrderRefundInput, WechatRefundResultDTO,
  CatalogListInput, CatalogCategoryDTO, CatalogCategoryPageDTO, CatalogCategoryInput, CatalogProductPageDTO, CatalogProductDTO, CatalogProductInput, CatalogProductDetailDTO,
  CatalogSKUDTO, CatalogSKUInput, CatalogSpecGroupPageDTO, CatalogSpecGroupDTO, CatalogSpecGroupInput, CatalogSpecValueDTO, CatalogSpecValueInput,
  CatalogModifierGroupPageDTO, CatalogModifierGroupDTO, CatalogModifierGroupInput, CatalogModifierDTO, CatalogModifierInput,
  CatalogComboPageDTO, CatalogComboDTO, CatalogComboInput, CatalogComboGroupDTO, CatalogComboGroupInput, CatalogComboOptionDTO, CatalogComboOptionInput,
  CatalogComboItemDTO, CatalogComboItemInput, CatalogComboItemsDTO, CatalogSKUStockDTO, CatalogSKUStockInput, CatalogStockMovementPageDTO,
  CatalogUnitDTO, CatalogUnitsDTO, CatalogUnitInput,
  StoreSKUOverrideDTO, StoreSKUOverrideInput, DraftMenuDTO, MenuPublicationDTO, MenuPublicationPageDTO,
} from '../types/desktop'

import * as appBindings from '../../bindings/cashier-desktop/app'

interface DesktopApp {
  Configure(baseURL: string): Promise<void>
  Login(input: { username: string; password: string; deviceId?: string }): Promise<SessionDTO>
  ListStores(): Promise<StoreDTO[]>
  GetMyCurrentShift(): Promise<ShiftDTO>
  SelectStore(storeID: string): Promise<SessionDTO>
  ListTenants(input: ListTenantsInput): Promise<TenantPageDTO>
  SelectTenant(tenantID: string): Promise<SessionDTO>
  GetSession(): Promise<SessionDTO>
  GetMe(): Promise<MeDTO>
  GetPermissions(): Promise<string[]>
  GetMyMenus(): Promise<AuthMenuNode[]>
  ListPlatformMenus(): Promise<PlatformMenuDTO[]>
  ListPlatformMenuPermissionOptions(): Promise<PlatformPermissionOptionDTO[]>
  CreatePlatformMenu(input: CreatePlatformMenuInput): Promise<PlatformMenuDTO>
  UpdatePlatformMenu(menuID: string, input: UpdatePlatformMenuInput): Promise<PlatformMenuDTO>
  DeletePlatformMenu(menuID: string): Promise<void>
  ClearSession(): Promise<void>
  Logout(): Promise<void>
  LoadCashierData(): Promise<CashierDataDTO>
  OpenShift(input: { drawerId: string; openingFloatAmount: number; note?: string }): Promise<ShiftDTO>
  ListShifts(input: ListShiftsInput): Promise<ShiftPageDTO>
  GetShift(shiftID: string): Promise<ShiftDetailDTO>
  CreateShiftCashMovement(shiftID: string, input: CreateShiftCashMovementInput): Promise<CashMovementDTO>
  CloseShift(shiftID: string, input: CloseShiftInput): Promise<ShiftDTO>
  ListHandoverCandidates(shiftID: string): Promise<HandoverCandidateDTO[]>
  HandoverShift(shiftID: string, input: HandoverShiftInput): Promise<HandoverShiftResultDTO>
  CheckoutQuickSale(input: { orderType?: SaleChannel; publicationId: string; items: Array<{ skuId: string; quantity: number; note?: string; modifiers?: SaleModifierSelection[]; combo?: SaleComboSelection[] }>; guestCount: number; note?: string; shiftId: string; expectedAmount: number; receivedAmount: number }): Promise<QuickSaleResultDTO>
  ListHeldOrders(): Promise<{ items: HeldOrderDTO[] }>
  HoldTicket(input: HoldTicketInput): Promise<HeldOrderDTO>
  RecallTicket(orderID: string): Promise<OrderDetailDTO>
  SetOrderHeld(orderID: string, held: boolean): Promise<OrderHeldDTO>
  PayRecalledOrder(input: PayRecalledOrderInput): Promise<QuickSaleResultDTO>
  AddOrderItems(input: { orderId: string; items: Array<{ skuId: string; quantity: number; note?: string; modifiers?: SaleModifierSelection[]; combo?: SaleComboSelection[] }> }): Promise<OrderDetailDTO>
  ReturnOrderItem(input: { orderId: string; itemId: string; quantity: number; reason: string }): Promise<ReturnOrderItemResultDTO>
  GetOrderCashRefund(orderID: string): Promise<OrderCashRefundContextDTO>
  ListCashRefunds(input: ListCashRefundsInput): Promise<CashRefundPageDTO>
  RequestCashRefund(input: RequestCashRefundInput): Promise<CashRefundResultDTO>
  DecideCashRefund(input: DecideCashRefundInput): Promise<CashRefundResultDTO>
  CompleteCashRefund(input: CompleteCashRefundInput): Promise<CashRefundCompletionDTO>
  GetOrderRefundContext(orderID: string): Promise<OrderRefundContextDTO>
  RequestOrderRefund(input: RequestOrderRefundInput): Promise<CashRefundResultDTO>
  CompleteWechatRefund(refundID: string): Promise<WechatRefundResultDTO>
  OpenSessionOrdersWindow(sessionID: string, tableLabel: string, baseURL: string, openedAt: string, tableID: string): Promise<void>
  CreateQuickOrder(input: CreateQuickOrderInput): Promise<QuickOrderDTO>
  CreateWechatMicropayPayment(orderID: string, authCode: string, amount: number): Promise<WechatMicropayResultDTO>
  CreateCashPayment(input: CreateCashPaymentInput): Promise<CashPaymentResultDTO>
  IsOnline(): Promise<boolean>
  HasUnconfirmedPending(): Promise<boolean>
  ListAuditEvents(input: ListAuditEventsInput): Promise<AuditEventPageDTO>
  PrintOrderReceipt(orderID: string): Promise<void>
  ListPrinterTemplates(printerID: string): Promise<PrinterTemplateDTO[]>
  SavePrinterTemplate(input: SavePrinterTemplateInput): Promise<PrinterTemplateDTO[]>
  DeletePrinterTemplate(printerID: string, templateID: string): Promise<PrinterTemplateDTO[]>
  GetAppVersion(): Promise<string>
  CheckForUpdate(): Promise<UpdateCheckDTO>
  DownloadUpdate(downloadURL: string): Promise<string>
  ListAppReleases(): Promise<AppReleaseDTO[]>
  UploadDesktopRelease(releaseNotes: string): Promise<AppReleaseDTO>
  QueryWechatMicropayPayment(orderID: string): Promise<WechatMicropayResultDTO>
  TransitionOrder(orderID: string, status: string): Promise<OrderDetailDTO>
  DecideOrderAcceptance(orderID: string, decision: string, reason: string): Promise<OrderAcceptanceDTO>
  QuoteOrder(input: { orderType?: string; publicationId?: string; orderId?: string; items: Array<{ skuId: string; quantity: number; note?: string; modifiers?: SaleModifierSelection[]; combo?: SaleComboSelection[] }> }): Promise<QuoteOrderDTO>
  ListDiningAreas(): Promise<{ items: DiningAreaDTO[] }>
  ListDiningTables(): Promise<{ items: DiningTableDTO[] }>
  CreateDiningArea(input: CreateDiningAreaInput): Promise<DiningAreaDTO>
  UpdateDiningArea(areaID: string, input: UpdateDiningAreaInput): Promise<DiningAreaDTO>
  ReorderDiningAreas(input: ReorderDiningAreasInput): Promise<{ items: DiningAreaDTO[] }>
  SetDiningAreaStatus(areaID: string, status: number): Promise<DiningAreaDTO>
  CreateDiningTable(input: CreateDiningTableInput): Promise<DiningTableDTO>
  UpdateDiningTable(tableID: string, input: UpdateDiningTableInput): Promise<DiningTableDTO>
  SetDiningTableStatus(tableID: string, status: number): Promise<DiningTableDTO>
  SetTableQRStatus(tableID: string, status: number): Promise<DiningTableDTO>
  ResetTableQR(tableID: string): Promise<DiningTableDTO>
  GetTableMiniCode(tableID: string, version: string): Promise<TableMiniCodeDTO>
  ListPrinters(): Promise<PrinterListDTO>
  CreatePrinter(input: CreatePrinterInput): Promise<StorePrinterDTO>
  UpdatePrinter(printerID: string, input: UpdatePrinterInput): Promise<StorePrinterDTO>
  DeletePrinter(printerID: string): Promise<void>
  TestPrint(printerID: string): Promise<void>
  UpdatePrintSettings(input: StorePrintSettingsDTO): Promise<StorePrintSettingsDTO>
  GetWechatPayConfig(): Promise<TenantPayConfigDTO>
  SaveWechatPayConfig(input: SavePayConfigInput): Promise<TenantPayConfigDTO>
  SaveTableQRBatch(items: TableQRBatchItem[]): Promise<TableQRBatchResult>
  OpenDiningSession(tableID: string, input: OpenDiningSessionInput): Promise<DiningSessionDTO>
  CloseDiningSession(sessionID: string): Promise<DiningSessionDTO>
  TransferDiningSession(sessionID: string, targetTableID: string): Promise<DiningSessionDTO>
  MergeDiningSession(sessionID: string, targetTableID: string): Promise<DiningSessionDTO>
  GetOrder(orderID: string): Promise<OrderDetailDTO>
  ListOrders(input: ListOrdersInput): Promise<OrderPageDTO>
  SubmitTableOrder(input: TableSaleInput): Promise<QuickSaleResultDTO>
  ListAdminDepartments(): Promise<AdminDepartmentListDTO>
  GetAdminDepartment(departmentID: string): Promise<AdminDepartmentDTO>
  CreateAdminDepartment(input: CreateAdminDepartmentInput): Promise<AdminDepartmentDTO>
  UpdateAdminDepartment(departmentID: string, input: UpdateAdminDepartmentInput): Promise<AdminDepartmentDTO>
  SetAdminDepartmentStatus(departmentID: string, status: number): Promise<AdminDepartmentDTO>
  DeleteAdminDepartment(departmentID: string): Promise<void>
  ListAdminDictionaryTypes(input: ListAdminDictionaryTypesInput): Promise<AdminDictionaryTypePageDTO>
  GetAdminDictionaryType(typeID: string): Promise<AdminDictionaryTypeDTO>
  CreateAdminDictionaryType(input: CreateAdminDictionaryTypeInput): Promise<AdminDictionaryTypeDTO>
  UpdateAdminDictionaryType(typeID: string, input: UpdateAdminDictionaryTypeInput): Promise<AdminDictionaryTypeDTO>
  SetAdminDictionaryTypeStatus(typeID: string, status: number): Promise<AdminDictionaryTypeDTO>
  DeleteAdminDictionaryType(typeID: string): Promise<void>
  ListAdminDictionaryItems(typeID: string, input: ListAdminDictionaryItemsInput): Promise<AdminDictionaryItemPageDTO>
  GetAdminDictionaryItem(itemID: string): Promise<AdminDictionaryItemDTO>
  CreateAdminDictionaryItem(typeID: string, input: CreateAdminDictionaryItemInput): Promise<AdminDictionaryItemDTO>
  UpdateAdminDictionaryItem(itemID: string, input: UpdateAdminDictionaryItemInput): Promise<AdminDictionaryItemDTO>
  SetAdminDictionaryItemStatus(itemID: string, status: number): Promise<AdminDictionaryItemDTO>
  DeleteAdminDictionaryItem(itemID: string): Promise<void>
  GetDictionary(typeCode: string): Promise<DictionaryLookupDTO>
  QueryDictionaries(codes: string[]): Promise<DictionaryLookupMapDTO>
  ListAdminUsers(input: ListAdminUsersInput): Promise<AdminUserPageDTO>
  GetAdminUser(userID: string): Promise<AdminUserDTO>
  CreateAdminUser(input: CreateAdminUserInput): Promise<AdminUserDTO>
  UpdateAdminUser(userID: string, input: UpdateAdminUserInput): Promise<AdminUserDTO>
  SetAdminUserStatus(userID: string, status: number): Promise<AdminUserDTO>
  ResetAdminUserPassword(userID: string, password: string): Promise<void>
  ReplaceAdminUserRoles(userID: string, roleIDs: string[]): Promise<AdminUserDTO>
  ReplaceAdminUserStores(userID: string, storeIDs: string[]): Promise<AdminUserDTO>
  ListAdminRoleOptions(): Promise<AdminRoleDTO[]>
  ListAdminStoreOptions(): Promise<AdminStoreDTO[]>
  ListAdminRoles(input: ListAdminRolesInput): Promise<AdminRolePageDTO>
  GetAdminRole(roleID: string): Promise<AdminRoleDetailDTO>
  CreateAdminRole(input: CreateAdminRoleInput): Promise<AdminRoleDetailDTO>
  UpdateAdminRole(roleID: string, input: UpdateAdminRoleInput): Promise<AdminRoleDetailDTO>
  SetAdminRoleStatus(roleID: string, status: number): Promise<AdminRoleDetailDTO>
  ReplaceAdminRolePermissions(roleID: string, permissionIds: string[], menuIds: string[]): Promise<AdminRoleDetailDTO>
  ListAdminRoleMembers(roleID: string, input: { keyword: string; page: number; pageSize: number }): Promise<AdminRoleMemberPageDTO>
  ListAdminRoleMemberCandidates(roleID: string, input: { keyword: string; page: number; pageSize: number }): Promise<AdminRoleMemberPageDTO>
  AddAdminRoleMember(roleID: string, userID: string): Promise<AdminRoleDetailDTO>
  RemoveAdminRoleMember(roleID: string, userID: string): Promise<AdminRoleDetailDTO>
  GetAdminPermissionTree(): Promise<AdminPermissionTreeDTO>
  CreateRestaurant(input: CreateRestaurantInput): Promise<TenantDTO>
  UpdateRestaurant(tenantID: string, input: UpdateRestaurantInput): Promise<TenantDTO>
  SetRestaurantStatus(tenantID: string, status: number): Promise<TenantDTO>
  ListRestaurantStores(tenantID: string): Promise<RestaurantStoreDTO[]>
  CreateRestaurantStore(tenantID: string, input: CreateRestaurantStoreInput): Promise<RestaurantStoreDTO>
  UpdateRestaurantStore(tenantID: string, storeID: string, input: CreateRestaurantStoreInput): Promise<RestaurantStoreDTO>
  SetRestaurantStoreStatus(tenantID: string, storeID: string, status: number): Promise<RestaurantStoreDTO>
  GetStoreSettings(): Promise<StoreSettingsDTO>
  UpdateStoreSettings(input: UpdateStoreSettingsInput): Promise<StoreSettingsDTO>
  SetStoreStatus(status: number): Promise<StoreSettingsDTO>
  ListCashDrawers(): Promise<CashDrawerDTO[]>
  CreateCashDrawer(input: CreateCashDrawerInput): Promise<CashDrawerDTO>
  UpdateCashDrawer(drawerID: string, input: UpdateCashDrawerInput): Promise<CashDrawerDTO>
  SetCashDrawerStatus(drawerID: string, status: number): Promise<CashDrawerDTO>
  SetDefaultCashDrawer(drawerID: string): Promise<CashDrawerDTO>
  LoadLoginPreferences(): Promise<LoginPreferencesDTO>
  SaveLoginPreferences(input: LoginPreferencesDTO): Promise<void>
  SaveTableQR(filename: string, dataURL: string): Promise<string>

  ListCatalogCategories(input: CatalogListInput): Promise<CatalogCategoryPageDTO>
  CreateCatalogCategory(input: CatalogCategoryInput): Promise<CatalogCategoryDTO>
  UpdateCatalogCategory(categoryID: string, input: CatalogCategoryInput): Promise<CatalogCategoryDTO>
  SetCatalogCategoryStatus(categoryID: string, status: number): Promise<CatalogCategoryDTO>
  DeleteCatalogCategory(categoryID: string): Promise<CatalogCategoryDTO>
  ListCatalogUnits(): Promise<CatalogUnitsDTO>
  CreateCatalogUnit(input: CatalogUnitInput): Promise<CatalogUnitDTO>
  UpdateCatalogUnit(unitID: string, input: CatalogUnitInput): Promise<CatalogUnitDTO>
  SetCatalogUnitStatus(unitID: string, status: number): Promise<CatalogUnitDTO>
  DeleteCatalogUnit(unitID: string): Promise<CatalogUnitDTO>
  ListCatalogProducts(input: CatalogListInput): Promise<CatalogProductPageDTO>
  GetCatalogProductDetail(productID: string): Promise<CatalogProductDetailDTO>
  CreateCatalogProduct(input: CatalogProductInput): Promise<CatalogProductDTO>
  UpdateCatalogProduct(productID: string, input: CatalogProductInput): Promise<CatalogProductDTO>
  SetCatalogProductStatus(productID: string, status: number): Promise<CatalogProductDTO>
  DeleteCatalogProduct(productID: string): Promise<CatalogProductDTO>
  CreateCatalogSKU(input: CatalogSKUInput): Promise<CatalogSKUDTO>
  UpdateCatalogSKU(skuID: string, input: CatalogSKUInput): Promise<CatalogSKUDTO>
  SetCatalogSKUStatus(skuID: string, status: number): Promise<CatalogSKUDTO>
  ListCatalogSpecGroups(input: CatalogListInput): Promise<CatalogSpecGroupPageDTO>
  CreateCatalogSpecGroup(input: CatalogSpecGroupInput): Promise<CatalogSpecGroupDTO>
  UpdateCatalogSpecGroup(groupID: string, input: CatalogSpecGroupInput): Promise<CatalogSpecGroupDTO>
  SetCatalogSpecGroupStatus(groupID: string, status: number): Promise<CatalogSpecGroupDTO>
  CreateCatalogSpecValue(input: CatalogSpecValueInput): Promise<CatalogSpecValueDTO>
  UpdateCatalogSpecValue(valueID: string, input: CatalogSpecValueInput): Promise<CatalogSpecValueDTO>
  SetCatalogSpecValueStatus(valueID: string, status: number): Promise<CatalogSpecValueDTO>
  BindProductSpecGroup(productID: string, specGroupID: string, sortOrder: number): Promise<void>
  BindSKUSpecValue(skuID: string, specValueID: string): Promise<void>
  ListCatalogModifierGroups(input: CatalogListInput): Promise<CatalogModifierGroupPageDTO>
  CreateCatalogModifierGroup(input: CatalogModifierGroupInput): Promise<CatalogModifierGroupDTO>
  UpdateCatalogModifierGroup(groupID: string, input: CatalogModifierGroupInput): Promise<CatalogModifierGroupDTO>
  SetCatalogModifierGroupStatus(groupID: string, status: number): Promise<CatalogModifierGroupDTO>
  CreateCatalogModifier(input: CatalogModifierInput): Promise<CatalogModifierDTO>
  UpdateCatalogModifier(modifierID: string, input: CatalogModifierInput): Promise<CatalogModifierDTO>
  SetCatalogModifierStatus(modifierID: string, status: number): Promise<CatalogModifierDTO>
  BindProductModifierGroup(productID: string, modifierGroupID: string, minSelect: number | undefined, maxSelect: number | undefined, sortOrder: number): Promise<void>
  ListCatalogCombos(input: CatalogListInput): Promise<CatalogComboPageDTO>
  GetCatalogComboDetail(comboID: string): Promise<CatalogComboDTO>
  CreateCatalogCombo(input: CatalogComboInput): Promise<CatalogComboDTO>
  UpdateCatalogCombo(comboID: string, input: CatalogComboInput): Promise<CatalogComboDTO>
  SetCatalogComboStatus(comboID: string, status: number): Promise<CatalogComboDTO>
  CreateCatalogComboGroup(comboID: string, input: CatalogComboGroupInput): Promise<CatalogComboGroupDTO>
  UpdateCatalogComboGroup(groupID: string, input: CatalogComboGroupInput): Promise<CatalogComboGroupDTO>
  CreateCatalogComboOption(groupID: string, input: CatalogComboOptionInput): Promise<CatalogComboOptionDTO>
  UpdateCatalogComboOption(optionID: string, input: CatalogComboOptionInput): Promise<CatalogComboOptionDTO>
  SetCatalogComboOptionStatus(optionID: string, status: number): Promise<CatalogComboOptionDTO>
  CreateCatalogComboItem(comboID: string, input: CatalogComboItemInput): Promise<CatalogComboItemDTO>
  ListCatalogComboItems(comboID: string): Promise<CatalogComboItemsDTO>
  UpdateCatalogComboItem(itemID: string, input: CatalogComboItemInput): Promise<CatalogComboItemDTO>
  DeleteCatalogComboItem(itemID: string): Promise<CatalogComboItemDTO>
  GetCatalogSKUStock(skuID: string): Promise<CatalogSKUStockDTO>
  SetCatalogSKUStock(skuID: string, input: CatalogSKUStockInput): Promise<CatalogSKUStockDTO>
  ListCatalogStockMovements(skuID: string, page: number, pageSize: number): Promise<CatalogStockMovementPageDTO>
  PutStoreSKUOverride(skuID: string, input: StoreSKUOverrideInput): Promise<StoreSKUOverrideDTO>
  MarkStoreSKUSoldOut(skuID: string): Promise<StoreSKUOverrideDTO>
  RestoreStoreSKUAvailability(skuID: string): Promise<StoreSKUOverrideDTO>
  GetDraftMenu(): Promise<DraftMenuDTO>
  PublishMenu(): Promise<MenuPublicationDTO>
  ListMenuPublications(page: number, pageSize: number): Promise<MenuPublicationPageDTO>
  GetPublishedMenuVersion(version: number): Promise<MenuPublicationDTO>
}




/** 防误触：相同方法+相同参数的并发调用只真正执行一次，其余共享同一 Promise。
 * 网络卡顿时连点按钮不会发出多次请求；调用结束后下一次点击正常执行。 */
const inFlightCalls = new Map<string, Promise<unknown>>()
const dedupedApps = new WeakMap<object, DesktopApp>()

function dedupeApp(target: DesktopApp): DesktopApp {
  const cached = dedupedApps.get(target)
  if (cached) return cached
  const wrapped = new Proxy(target, {
    get(obj, prop, receiver) {
      const value = Reflect.get(obj, prop, receiver)
      if (typeof value !== 'function' || typeof prop !== 'string') return value
      return (...args: unknown[]) => {
        let key: string
        try {
          key = `${prop}:${JSON.stringify(args)}`
        } catch {
          return (value as (...a: unknown[]) => unknown).apply(obj, args)
        }
        const existing = inFlightCalls.get(key)
        if (existing) return existing
        const result = (value as (...a: unknown[]) => unknown).apply(obj, args)
        if (result instanceof Promise) {
          inFlightCalls.set(key, result)
          const release = () => { if (inFlightCalls.get(key) === result) inFlightCalls.delete(key) }
          void result.then(release, release)
        }
        return result
      }
    },
  }) as DesktopApp
  dedupedApps.set(target, wrapped)
  return wrapped
}

/** 返回 Wails v3 生成的收银台绑定；开发预览可注入同形对象。 */
function app(): DesktopApp {
  if (import.meta.env.DEV) {
    const preview = (globalThis as { __novaPreview?: DesktopApp }).__novaPreview
    if (preview) return dedupeApp(preview)
  }
  return dedupeApp(appBindings as unknown as DesktopApp)
}
export const desktop = {
  configure: (baseURL: string) => app().Configure(baseURL), login: (input: { username: string; password: string; deviceId?: string }) => app().Login(input),
  listStores: () => app().ListStores(), getMyCurrentShift: () => app().GetMyCurrentShift(), selectStore: (storeID: string) => app().SelectStore(storeID),
  listTenants: (input: ListTenantsInput) => app().ListTenants(input), selectTenant: (tenantID: string) => app().SelectTenant(tenantID),
  getSession: () => app().GetSession(),
  getMe: () => app().GetMe(), getPermissions: () => app().GetPermissions(), getMyMenus: () => app().GetMyMenus(), listPlatformMenus: () => app().ListPlatformMenus(), listPlatformMenuPermissionOptions: () => app().ListPlatformMenuPermissionOptions(), createPlatformMenu: (input: CreatePlatformMenuInput) => app().CreatePlatformMenu(input), updatePlatformMenu: (id: string, input: UpdatePlatformMenuInput) => app().UpdatePlatformMenu(id, input), deletePlatformMenu: (id: string) => app().DeletePlatformMenu(id), clearSession: () => app().ClearSession(),
  logout: () => app().Logout(), loadCashierData: () => app().LoadCashierData(),
  openShift: (input: { drawerId: string; openingFloatAmount: number; note?: string }) => app().OpenShift(input),
  listShifts: (input: ListShiftsInput) => app().ListShifts(input),
  getShift: (shiftID: string) => app().GetShift(shiftID),
  createShiftCashMovement: (shiftID: string, input: CreateShiftCashMovementInput) => app().CreateShiftCashMovement(shiftID, input),
  closeShift: (shiftID: string, input: CloseShiftInput) => app().CloseShift(shiftID, input),
  listHandoverCandidates: (shiftID: string) => app().ListHandoverCandidates(shiftID),
  handoverShift: (shiftID: string, input: HandoverShiftInput) => app().HandoverShift(shiftID, input),
  checkoutQuickSale: (input: { orderType?: SaleChannel; publicationId: string; items: Array<{ skuId: string; quantity: number; note?: string; modifiers?: SaleModifierSelection[]; combo?: SaleComboSelection[] }>; guestCount: number; note?: string; shiftId: string; expectedAmount: number; receivedAmount: number }) => app().CheckoutQuickSale(input),
  listHeldOrders: () => app().ListHeldOrders(),
  holdTicket: (input: HoldTicketInput) => app().HoldTicket(input),
  recallTicket: (orderID: string) => app().RecallTicket(orderID),
  setOrderHeld: (orderID: string, held: boolean) => app().SetOrderHeld(orderID, held),
  payRecalledOrder: (input: PayRecalledOrderInput) => app().PayRecalledOrder(input),
  addOrderItems: (input: { orderId: string; items: Array<{ skuId: string; quantity: number; note?: string; modifiers?: SaleModifierSelection[]; combo?: SaleComboSelection[] }> }) => app().AddOrderItems(input),
  returnOrderItem: (input: { orderId: string; itemId: string; quantity: number; reason: string }) => app().ReturnOrderItem(input),
  getOrderCashRefund: (orderID: string) => app().GetOrderCashRefund(orderID),
  listCashRefunds: (input: ListCashRefundsInput) => app().ListCashRefunds(input),
  requestCashRefund: (input: RequestCashRefundInput) => app().RequestCashRefund(input),
  decideCashRefund: (input: DecideCashRefundInput) => app().DecideCashRefund(input),
  completeCashRefund: (input: CompleteCashRefundInput) => app().CompleteCashRefund(input),
  getOrderRefundContext: (orderID: string) => app().GetOrderRefundContext(orderID),
  requestOrderRefund: (input: RequestOrderRefundInput) => app().RequestOrderRefund(input),
  completeWechatRefund: (refundID: string) => app().CompleteWechatRefund(refundID),
  openSessionOrdersWindow: (sessionID: string, tableLabel: string, baseURL: string, openedAt: string, tableID: string) => app().OpenSessionOrdersWindow(sessionID, tableLabel, baseURL, openedAt, tableID),
  createQuickOrder: (input: CreateQuickOrderInput) => app().CreateQuickOrder(input),
  createWechatMicropayPayment: (orderID: string, authCode: string, amount = 0) => app().CreateWechatMicropayPayment(orderID, authCode, amount),
  createCashPayment: (input: CreateCashPaymentInput) => app().CreateCashPayment(input),
  isOnline: () => app().IsOnline(),
  hasUnconfirmedPending: () => app().HasUnconfirmedPending(),
  listAuditEvents: (input: ListAuditEventsInput) => app().ListAuditEvents(input),
  printOrderReceipt: (orderID: string) => app().PrintOrderReceipt(orderID),
  listPrinterTemplates: (printerID: string) => app().ListPrinterTemplates(printerID),
  savePrinterTemplate: (input: SavePrinterTemplateInput) => app().SavePrinterTemplate(input),
  deletePrinterTemplate: (printerID: string, templateID: string) => app().DeletePrinterTemplate(printerID, templateID),
  getAppVersion: () => app().GetAppVersion(),
  checkForUpdate: () => app().CheckForUpdate(),
  downloadUpdate: (downloadURL: string) => app().DownloadUpdate(downloadURL),
  listAppReleases: () => app().ListAppReleases(),
  uploadDesktopRelease: (releaseNotes: string) => app().UploadDesktopRelease(releaseNotes),
  queryWechatMicropayPayment: (orderID: string) => app().QueryWechatMicropayPayment(orderID),
  transitionOrder: (orderID: string, status: string) => app().TransitionOrder(orderID, status),
  decideOrderAcceptance: (orderID: string, decision: 'accept' | 'reject', reason?: string) => app().DecideOrderAcceptance(orderID, decision, reason ?? ''),
  quoteOrder: (input: { orderType?: string; publicationId?: string; orderId?: string; items: Array<{ skuId: string; quantity: number; note?: string; modifiers?: SaleModifierSelection[]; combo?: SaleComboSelection[] }> }) => app().QuoteOrder(input),
  listDiningAreas: () => app().ListDiningAreas(),
  listDiningTables: () => app().ListDiningTables(),
  createDiningArea: (input: CreateDiningAreaInput) => app().CreateDiningArea(input),
  updateDiningArea: (areaID: string, input: UpdateDiningAreaInput) => app().UpdateDiningArea(areaID, input),
  reorderDiningAreas: (input: ReorderDiningAreasInput) => app().ReorderDiningAreas(input),
  setDiningAreaStatus: (areaID: string, status: number) => app().SetDiningAreaStatus(areaID, status),
  createDiningTable: (input: CreateDiningTableInput) => app().CreateDiningTable(input),
  updateDiningTable: (tableID: string, input: UpdateDiningTableInput) => app().UpdateDiningTable(tableID, input),
  setDiningTableStatus: (tableID: string, status: number) => app().SetDiningTableStatus(tableID, status),
  getTableMiniCode: (tableID: string, version?: string) => app().GetTableMiniCode(tableID, version ?? ''),
  listPrinters: () => app().ListPrinters(),
  createPrinter: (input: CreatePrinterInput) => app().CreatePrinter(input),
  updatePrinter: (printerID: string, input: UpdatePrinterInput) => app().UpdatePrinter(printerID, input),
  deletePrinter: (printerID: string) => app().DeletePrinter(printerID),
  testPrint: (printerID: string) => app().TestPrint(printerID),
  updatePrintSettings: (input: StorePrintSettingsDTO) => app().UpdatePrintSettings(input),
  getWechatPayConfig: () => app().GetWechatPayConfig(),
  saveWechatPayConfig: (input: SavePayConfigInput) => app().SaveWechatPayConfig(input),
  setTableQRStatus: (tableID: string, status: number) => app().SetTableQRStatus(tableID, status),
  resetTableQR: (tableID: string) => app().ResetTableQR(tableID),
  saveTableQRBatch: (items: TableQRBatchItem[]) => app().SaveTableQRBatch(items),
  openDiningSession: (tableID: string, input: OpenDiningSessionInput) => app().OpenDiningSession(tableID, input),
  closeDiningSession: (sessionID: string) => app().CloseDiningSession(sessionID),
  transferDiningSession: (sessionID: string, targetTableID: string) => app().TransferDiningSession(sessionID, targetTableID),
  mergeDiningSession: (sessionID: string, targetTableID: string) => app().MergeDiningSession(sessionID, targetTableID),
  getOrder: (orderID: string) => app().GetOrder(orderID),
  listOrders: (input: ListOrdersInput) => app().ListOrders(input),
  submitTableOrder: (input: TableSaleInput) => app().SubmitTableOrder(input),
  listAdminDepartments: () => app().ListAdminDepartments(),
  getAdminDepartment: (id: string) => app().GetAdminDepartment(id),
  createAdminDepartment: (input: CreateAdminDepartmentInput) => app().CreateAdminDepartment(input),
  updateAdminDepartment: (id: string, input: UpdateAdminDepartmentInput) => app().UpdateAdminDepartment(id, input),
  setAdminDepartmentStatus: (id: string, status: number) => app().SetAdminDepartmentStatus(id, status),
  deleteAdminDepartment: (id: string) => app().DeleteAdminDepartment(id),
  listAdminDictionaryTypes: (input: ListAdminDictionaryTypesInput) => app().ListAdminDictionaryTypes(input),
  getAdminDictionaryType: (id: string) => app().GetAdminDictionaryType(id),
  createAdminDictionaryType: (input: CreateAdminDictionaryTypeInput) => app().CreateAdminDictionaryType(input),
  updateAdminDictionaryType: (id: string, input: UpdateAdminDictionaryTypeInput) => app().UpdateAdminDictionaryType(id, input),
  setAdminDictionaryTypeStatus: (id: string, status: number) => app().SetAdminDictionaryTypeStatus(id, status),
  deleteAdminDictionaryType: (id: string) => app().DeleteAdminDictionaryType(id),
  listAdminDictionaryItems: (typeID: string, input: ListAdminDictionaryItemsInput) => app().ListAdminDictionaryItems(typeID, input),
  getAdminDictionaryItem: (id: string) => app().GetAdminDictionaryItem(id),
  createAdminDictionaryItem: (typeID: string, input: CreateAdminDictionaryItemInput) => app().CreateAdminDictionaryItem(typeID, input),
  updateAdminDictionaryItem: (id: string, input: UpdateAdminDictionaryItemInput) => app().UpdateAdminDictionaryItem(id, input),
  setAdminDictionaryItemStatus: (id: string, status: number) => app().SetAdminDictionaryItemStatus(id, status),
  deleteAdminDictionaryItem: (id: string) => app().DeleteAdminDictionaryItem(id),
  getDictionary: (typeCode: string) => app().GetDictionary(typeCode),
  queryDictionaries: (codes: string[]) => app().QueryDictionaries(codes),
  listAdminUsers: (input: ListAdminUsersInput) => app().ListAdminUsers(input), getAdminUser: (id: string) => app().GetAdminUser(id),
  createAdminUser: (input: CreateAdminUserInput) => app().CreateAdminUser(input),
  updateAdminUser: (id: string, input: UpdateAdminUserInput) => app().UpdateAdminUser(id, input),
  setAdminUserStatus: (id: string, status: number) => app().SetAdminUserStatus(id, status),
  resetAdminUserPassword: (id: string, password: string) => app().ResetAdminUserPassword(id, password),
  replaceAdminUserRoles: (id: string, roleIds: string[]) => app().ReplaceAdminUserRoles(id, roleIds),
  replaceAdminUserStores: (id: string, storeIds: string[]) => app().ReplaceAdminUserStores(id, storeIds),
  listAdminRoleOptions: () => app().ListAdminRoleOptions(), listAdminStoreOptions: () => app().ListAdminStoreOptions(),
  listAdminRoles: (input: ListAdminRolesInput) => app().ListAdminRoles(input),
  getAdminRole: (id: string) => app().GetAdminRole(id),
  createAdminRole: (input: CreateAdminRoleInput) => app().CreateAdminRole(input),
  updateAdminRole: (id: string, input: UpdateAdminRoleInput) => app().UpdateAdminRole(id, input),
  setAdminRoleStatus: (id: string, status: number) => app().SetAdminRoleStatus(id, status),
  replaceAdminRolePermissions: (id: string, permissionIds: string[], menuIds: string[]) => app().ReplaceAdminRolePermissions(id, permissionIds, menuIds),
  listAdminRoleMembers: (id: string, input: { keyword: string; page: number; pageSize: number }) => app().ListAdminRoleMembers(id, input),
  listAdminRoleMemberCandidates: (id: string, input: { keyword: string; page: number; pageSize: number }) => app().ListAdminRoleMemberCandidates(id, input),
  addAdminRoleMember: (roleId: string, userId: string) => app().AddAdminRoleMember(roleId, userId),
  removeAdminRoleMember: (roleId: string, userId: string) => app().RemoveAdminRoleMember(roleId, userId),
  getAdminPermissionTree: () => app().GetAdminPermissionTree(),
  createRestaurant: (input: CreateRestaurantInput) => app().CreateRestaurant(input),
  updateRestaurant: (tenantID: string, input: UpdateRestaurantInput) => app().UpdateRestaurant(tenantID, input),
  setRestaurantStatus: (tenantID: string, status: number) => app().SetRestaurantStatus(tenantID, status),
  listRestaurantStores: (tenantID: string) => app().ListRestaurantStores(tenantID),
  createRestaurantStore: (tenantID: string, input: CreateRestaurantStoreInput) => app().CreateRestaurantStore(tenantID, input),
  updateRestaurantStore: (tenantID: string, storeID: string, input: CreateRestaurantStoreInput) => app().UpdateRestaurantStore(tenantID, storeID, input),
  setRestaurantStoreStatus: (tenantID: string, storeID: string, status: number) => app().SetRestaurantStoreStatus(tenantID, storeID, status),
  getStoreSettings: () => app().GetStoreSettings(),
  updateStoreSettings: (input: UpdateStoreSettingsInput) => app().UpdateStoreSettings(input),
  setStoreStatus: (status: number) => app().SetStoreStatus(status),
  listCashDrawers: () => app().ListCashDrawers(),
  createCashDrawer: (input: CreateCashDrawerInput) => app().CreateCashDrawer(input),
  updateCashDrawer: (drawerID: string, input: UpdateCashDrawerInput) => app().UpdateCashDrawer(drawerID, input),
  setCashDrawerStatus: (drawerID: string, status: number) => app().SetCashDrawerStatus(drawerID, status),
  setDefaultCashDrawer: (drawerID: string) => app().SetDefaultCashDrawer(drawerID),
  loadLoginPreferences: () => app().LoadLoginPreferences(),
  saveLoginPreferences: (input: LoginPreferencesDTO) => app().SaveLoginPreferences(input),
  saveTableQR: (filename: string, dataURL: string) => app().SaveTableQR(filename, dataURL),

  listCatalogCategories: (input: CatalogListInput) => app().ListCatalogCategories(input),
  createCatalogCategory: (input: CatalogCategoryInput) => app().CreateCatalogCategory(input),
  updateCatalogCategory: (id: string, input: CatalogCategoryInput) => app().UpdateCatalogCategory(id, input),
  setCatalogCategoryStatus: (id: string, status: number) => app().SetCatalogCategoryStatus(id, status),
  deleteCatalogCategory: (id: string) => app().DeleteCatalogCategory(id),
  listCatalogUnits: () => app().ListCatalogUnits(),
  createCatalogUnit: (input: CatalogUnitInput) => app().CreateCatalogUnit(input),
  updateCatalogUnit: (id: string, input: CatalogUnitInput) => app().UpdateCatalogUnit(id, input),
  setCatalogUnitStatus: (id: string, status: number) => app().SetCatalogUnitStatus(id, status),
  deleteCatalogUnit: (id: string) => app().DeleteCatalogUnit(id),
  listCatalogProducts: (input: CatalogListInput) => app().ListCatalogProducts(input),
  getCatalogProductDetail: (id: string) => app().GetCatalogProductDetail(id),
  createCatalogProduct: (input: CatalogProductInput) => app().CreateCatalogProduct(input),
  updateCatalogProduct: (id: string, input: CatalogProductInput) => app().UpdateCatalogProduct(id, input),
  setCatalogProductStatus: (id: string, status: number) => app().SetCatalogProductStatus(id, status),
  deleteCatalogProduct: (id: string) => app().DeleteCatalogProduct(id),
  createCatalogSKU: (input: CatalogSKUInput) => app().CreateCatalogSKU(input),
  updateCatalogSKU: (id: string, input: CatalogSKUInput) => app().UpdateCatalogSKU(id, input),
  setCatalogSKUStatus: (id: string, status: number) => app().SetCatalogSKUStatus(id, status),
  listCatalogSpecGroups: (input: CatalogListInput) => app().ListCatalogSpecGroups(input),
  createCatalogSpecGroup: (input: CatalogSpecGroupInput) => app().CreateCatalogSpecGroup(input),
  updateCatalogSpecGroup: (id: string, input: CatalogSpecGroupInput) => app().UpdateCatalogSpecGroup(id, input),
  setCatalogSpecGroupStatus: (id: string, status: number) => app().SetCatalogSpecGroupStatus(id, status),
  createCatalogSpecValue: (input: CatalogSpecValueInput) => app().CreateCatalogSpecValue(input),
  updateCatalogSpecValue: (id: string, input: CatalogSpecValueInput) => app().UpdateCatalogSpecValue(id, input),
  setCatalogSpecValueStatus: (id: string, status: number) => app().SetCatalogSpecValueStatus(id, status),
  bindProductSpecGroup: (productID: string, specGroupID: string, sortOrder: number) => app().BindProductSpecGroup(productID, specGroupID, sortOrder),
  bindSKUSpecValue: (skuID: string, specValueID: string) => app().BindSKUSpecValue(skuID, specValueID),
  listCatalogModifierGroups: (input: CatalogListInput) => app().ListCatalogModifierGroups(input),
  createCatalogModifierGroup: (input: CatalogModifierGroupInput) => app().CreateCatalogModifierGroup(input),
  updateCatalogModifierGroup: (id: string, input: CatalogModifierGroupInput) => app().UpdateCatalogModifierGroup(id, input),
  setCatalogModifierGroupStatus: (id: string, status: number) => app().SetCatalogModifierGroupStatus(id, status),
  createCatalogModifier: (input: CatalogModifierInput) => app().CreateCatalogModifier(input),
  updateCatalogModifier: (id: string, input: CatalogModifierInput) => app().UpdateCatalogModifier(id, input),
  setCatalogModifierStatus: (id: string, status: number) => app().SetCatalogModifierStatus(id, status),
  bindProductModifierGroup: (productID: string, modifierGroupID: string, minSelect: number | undefined, maxSelect: number | undefined, sortOrder: number) => app().BindProductModifierGroup(productID, modifierGroupID, minSelect, maxSelect, sortOrder),
  listCatalogCombos: (input: CatalogListInput) => app().ListCatalogCombos(input),
  getCatalogComboDetail: (id: string) => app().GetCatalogComboDetail(id),
  createCatalogCombo: (input: CatalogComboInput) => app().CreateCatalogCombo(input),
  updateCatalogCombo: (id: string, input: CatalogComboInput) => app().UpdateCatalogCombo(id, input),
  setCatalogComboStatus: (id: string, status: number) => app().SetCatalogComboStatus(id, status),
  createCatalogComboGroup: (comboID: string, input: CatalogComboGroupInput) => app().CreateCatalogComboGroup(comboID, input),
  updateCatalogComboGroup: (id: string, input: CatalogComboGroupInput) => app().UpdateCatalogComboGroup(id, input),
  createCatalogComboOption: (groupID: string, input: CatalogComboOptionInput) => app().CreateCatalogComboOption(groupID, input),
  updateCatalogComboOption: (id: string, input: CatalogComboOptionInput) => app().UpdateCatalogComboOption(id, input),
  setCatalogComboOptionStatus: (id: string, status: number) => app().SetCatalogComboOptionStatus(id, status),
  createCatalogComboItem: (comboID: string, input: CatalogComboItemInput) => app().CreateCatalogComboItem(comboID, input),
  listCatalogComboItems: (comboID: string) => app().ListCatalogComboItems(comboID),
  updateCatalogComboItem: (id: string, input: CatalogComboItemInput) => app().UpdateCatalogComboItem(id, input),
  deleteCatalogComboItem: (id: string) => app().DeleteCatalogComboItem(id),
  getCatalogSKUStock: (skuID: string) => app().GetCatalogSKUStock(skuID),
  setCatalogSKUStock: (skuID: string, input: CatalogSKUStockInput) => app().SetCatalogSKUStock(skuID, input),
  listCatalogStockMovements: (skuID: string, page: number, pageSize: number) => app().ListCatalogStockMovements(skuID, page, pageSize),
  putStoreSKUOverride: (skuID: string, input: StoreSKUOverrideInput) => app().PutStoreSKUOverride(skuID, input),
  markStoreSKUSoldOut: (skuID: string) => app().MarkStoreSKUSoldOut(skuID),
  restoreStoreSKUAvailability: (skuID: string) => app().RestoreStoreSKUAvailability(skuID),
  getDraftMenu: () => app().GetDraftMenu(),
  publishMenu: () => app().PublishMenu(),
  listMenuPublications: (page: number, pageSize: number) => app().ListMenuPublications(page, pageSize),
  getPublishedMenuVersion: (version: number) => app().GetPublishedMenuVersion(version),
}


