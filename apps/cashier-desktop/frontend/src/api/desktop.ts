import type {
  AdminRoleDTO, AdminStoreDTO, AdminUserDTO, AdminUserPageDTO, CashierDataDTO,
  CreateAdminUserInput, ListAdminUsersInput, MeDTO, QuickSaleResultDTO, SessionDTO, ShiftDTO, StoreDTO,
} from '../types/desktop'

interface DesktopApp {
  Configure(baseURL: string): Promise<void>
  Login(input: { tenantCode: string; username: string; password: string; deviceId?: string }): Promise<SessionDTO>
  ListStores(): Promise<StoreDTO[]>
  SelectStore(storeID: string): Promise<SessionDTO>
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
}

declare global { interface Window { go?: { main?: { App?: DesktopApp } } } }
function app(): DesktopApp {
  const binding = window.go?.main?.App
  if (!binding) throw new Error('Wails 桌面桥接尚未就绪，请在 Nova POS 桌面应用中运行。')
  return binding
}
export const desktop = {
  configure: (baseURL: string) => app().Configure(baseURL), login: (input: { tenantCode: string; username: string; password: string; deviceId?: string }) => app().Login(input),
  listStores: () => app().ListStores(), selectStore: (storeID: string) => app().SelectStore(storeID), getSession: () => app().GetSession(),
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
}
