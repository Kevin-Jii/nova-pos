import type {
  AdminPermissionTreeDTO, AdminRoleDTO, AdminRoleDetailDTO, AdminRoleMemberPageDTO, AdminRolePageDTO,
  AdminStoreDTO, AdminUserDTO, AdminUserPageDTO, CashierDataDTO, CreateAdminRoleInput, CreateAdminUserInput,
  ListAdminRolesInput, ListAdminUsersInput, ListTenantsInput, MeDTO, QuickSaleResultDTO, SessionDTO, ShiftDTO, StoreDTO,
  TenantDTO, TenantPageDTO, UpdateAdminRoleInput, CreateRestaurantInput, CreateRestaurantStoreInput,
  RestaurantStoreDTO, UpdateRestaurantInput, StoreSettingsDTO, UpdateStoreSettingsInput,
  CashDrawerDTO, CreateCashDrawerInput, UpdateCashDrawerInput, LoginPreferencesDTO,
} from '../types/desktop'

interface DesktopApp {
  Configure(baseURL: string): Promise<void>
  Login(input: { username: string; password: string; deviceId?: string }): Promise<SessionDTO>
  ListStores(): Promise<StoreDTO[]>
  SelectStore(storeID: string): Promise<SessionDTO>
  ListTenants(input: ListTenantsInput): Promise<TenantPageDTO>
  SelectTenant(tenantID: string): Promise<SessionDTO>
  GetSession(): Promise<SessionDTO>
  GetMe(): Promise<MeDTO>
  GetPermissions(): Promise<string[]>
  ClearSession(): Promise<void>
  Logout(): Promise<void>
  LoadCashierData(): Promise<CashierDataDTO>
  OpenShift(input: { drawerId: string; openingFloatAmount: number; note?: string }): Promise<ShiftDTO>
  CheckoutQuickSale(input: { publicationId: string; items: Array<{ skuId: string; quantity: number; note?: string }>; guestCount: number; note?: string; shiftId: string; expectedAmount: number; receivedAmount: number }): Promise<QuickSaleResultDTO>
  ListAdminUsers(input: ListAdminUsersInput): Promise<AdminUserPageDTO>
  GetAdminUser(userID: string): Promise<AdminUserDTO>
  CreateAdminUser(input: CreateAdminUserInput): Promise<AdminUserDTO>
  UpdateAdminUser(userID: string, input: { displayName: string; phone: string }): Promise<AdminUserDTO>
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
  ReplaceAdminRolePermissions(roleID: string, permissionIds: string[]): Promise<AdminRoleDetailDTO>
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
}



declare global { interface Window { go?: { main?: { App?: DesktopApp } } } }
function app(): DesktopApp {
  const binding = window.go?.main?.App
  if (!binding) throw new Error('Wails 桌面桥接尚未就绪，请在 Nova POS 桌面应用中运行。')
  return binding
}
export const desktop = {
  configure: (baseURL: string) => app().Configure(baseURL), login: (input: { username: string; password: string; deviceId?: string }) => app().Login(input),
  listStores: () => app().ListStores(), selectStore: (storeID: string) => app().SelectStore(storeID),
  listTenants: (input: ListTenantsInput) => app().ListTenants(input), selectTenant: (tenantID: string) => app().SelectTenant(tenantID),
  getSession: () => app().GetSession(),
  getMe: () => app().GetMe(), getPermissions: () => app().GetPermissions(), clearSession: () => app().ClearSession(),
  logout: () => app().Logout(), loadCashierData: () => app().LoadCashierData(),
  openShift: (input: { drawerId: string; openingFloatAmount: number; note?: string }) => app().OpenShift(input),
  checkoutQuickSale: (input: { publicationId: string; items: Array<{ skuId: string; quantity: number; note?: string }>; guestCount: number; note?: string; shiftId: string; expectedAmount: number; receivedAmount: number }) => app().CheckoutQuickSale(input),
  listAdminUsers: (input: ListAdminUsersInput) => app().ListAdminUsers(input), getAdminUser: (id: string) => app().GetAdminUser(id),
  createAdminUser: (input: CreateAdminUserInput) => app().CreateAdminUser(input),
  updateAdminUser: (id: string, input: { displayName: string; phone: string }) => app().UpdateAdminUser(id, input),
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
  replaceAdminRolePermissions: (id: string, permissionIds: string[]) => app().ReplaceAdminRolePermissions(id, permissionIds),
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
}


