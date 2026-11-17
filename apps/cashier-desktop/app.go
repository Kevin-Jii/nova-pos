package main

import (
	"context"
)

// App struct
type App struct {
	ctx   context.Context
	cloud *CloudClient
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{cloud: NewCloudClient()}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

func (a *App) Configure(baseURL string) error          { return a.cloud.Configure(baseURL) }
func (a *App) Login(in LoginInput) (SessionDTO, error) { return a.cloud.Login(a.ctx, in) }
func (a *App) ListStores() ([]StoreDTO, error)         { return a.cloud.ListStores(a.ctx) }
func (a *App) GetMyCurrentShift() (ShiftDTO, error)    { return a.cloud.GetMyCurrentShift(a.ctx) }
func (a *App) SelectStore(storeID string) (SessionDTO, error) {
	return a.cloud.SelectStore(a.ctx, storeID)
}
func (a *App) GetSession() SessionDTO                   { return a.cloud.GetSession() }
func (a *App) GetMe() (MeDTO, error)                    { return a.cloud.GetMe(a.ctx) }
func (a *App) GetPermissions() ([]string, error)        { return a.cloud.GetPermissions(a.ctx) }
func (a *App) ClearSession()                            { a.cloud.ClearSession() }
func (a *App) Logout() error                            { return a.cloud.Logout(a.ctx) }
func (a *App) LoadCashierData() (CashierDataDTO, error) { return a.cloud.LoadCashierData(a.ctx) }
func (a *App) ListAdminUsers(in ListAdminUsersInput) (AdminUserPageDTO, error) {
	return a.cloud.ListAdminUsers(a.ctx, in)
}
func (a *App) GetAdminUser(userID string) (AdminUserDTO, error) {
	return a.cloud.GetAdminUser(a.ctx, userID)
}
func (a *App) CreateAdminUser(in CreateAdminUserInput) (AdminUserDTO, error) {
	return a.cloud.CreateAdminUser(a.ctx, in)
}
func (a *App) UpdateAdminUser(userID string, in UpdateAdminUserInput) (AdminUserDTO, error) {
	return a.cloud.UpdateAdminUser(a.ctx, userID, in)
}
func (a *App) SetAdminUserStatus(userID string, status uint) (AdminUserDTO, error) {
	return a.cloud.SetAdminUserStatus(a.ctx, userID, status)
}
func (a *App) ResetAdminUserPassword(userID, password string) error {
	return a.cloud.ResetAdminUserPassword(a.ctx, userID, password)
}
func (a *App) ReplaceAdminUserRoles(userID string, roleIDs []string) (AdminUserDTO, error) {
	return a.cloud.ReplaceAdminUserRoles(a.ctx, userID, roleIDs)
}
func (a *App) ReplaceAdminUserStores(userID string, storeIDs []string) (AdminUserDTO, error) {
	return a.cloud.ReplaceAdminUserStores(a.ctx, userID, storeIDs)
}
func (a *App) ListAdminRoleOptions() ([]AdminRoleDTO, error) {
	return a.cloud.ListAdminRoleOptions(a.ctx)
}
func (a *App) ListAdminStoreOptions() ([]AdminStoreDTO, error) {
	return a.cloud.ListAdminStoreOptions(a.ctx)
}
func (a *App) OpenShift(in OpenShiftInput) (ShiftDTO, error) { return a.cloud.OpenShift(a.ctx, in) }
func (a *App) CheckoutQuickSale(in QuickSaleInput) (QuickSaleResultDTO, error) {
	return a.cloud.CheckoutQuickSale(a.ctx, in)
}
func (a *App) ListDiningAreas() (DiningAreaListDTO, error) { return a.cloud.ListDiningAreas(a.ctx) }
func (a *App) ListDiningTables() (DiningTableListDTO, error) {
	return a.cloud.ListDiningTables(a.ctx)
}
func (a *App) CreateDiningArea(in CreateDiningAreaInput) (DiningAreaDTO, error) {
	return a.cloud.CreateDiningArea(a.ctx, in)
}
func (a *App) CreateDiningTable(in CreateDiningTableInput) (DiningTableDTO, error) {
	return a.cloud.CreateDiningTable(a.ctx, in)
}
func (a *App) OpenDiningSession(tableID string, in OpenDiningSessionInput) (DiningSessionDTO, error) {
	return a.cloud.OpenDiningSession(a.ctx, tableID, in)
}
func (a *App) CloseDiningSession(sessionID string) (DiningSessionDTO, error) {
	return a.cloud.CloseDiningSession(a.ctx, sessionID)
}
func (a *App) GetOrder(orderID string) (OrderDetailDTO, error) {
	return a.cloud.GetOrder(a.ctx, orderID)
}
func (a *App) SubmitTableOrder(in TableSaleInput) (QuickSaleResultDTO, error) {
	return a.cloud.SubmitTableOrder(a.ctx, in)
}
func (a *App) ListAdminRoles(in ListAdminRolesInput) (AdminRolePageDTO, error) {
	return a.cloud.ListAdminRoles(a.ctx, in)
}
func (a *App) GetAdminRole(roleID string) (AdminRoleDetailDTO, error) {
	return a.cloud.GetAdminRole(a.ctx, roleID)
}
func (a *App) CreateAdminRole(in CreateAdminRoleInput) (AdminRoleDetailDTO, error) {
	return a.cloud.CreateAdminRole(a.ctx, in)
}
func (a *App) UpdateAdminRole(roleID string, in UpdateAdminRoleInput) (AdminRoleDetailDTO, error) {
	return a.cloud.UpdateAdminRole(a.ctx, roleID, in)
}
func (a *App) SetAdminRoleStatus(roleID string, status uint) (AdminRoleDetailDTO, error) {
	return a.cloud.SetAdminRoleStatus(a.ctx, roleID, status)
}
func (a *App) ReplaceAdminRolePermissions(roleID string, permissionIDs []string) (AdminRoleDetailDTO, error) {
	return a.cloud.ReplaceAdminRolePermissions(a.ctx, roleID, permissionIDs)
}
func (a *App) ListAdminRoleMembers(roleID string, input struct {
	Keyword  string `json:"keyword"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
}) (AdminRoleMemberPageDTO, error) {
	return a.cloud.ListAdminRoleMembers(a.ctx, roleID, input.Keyword, input.Page, input.PageSize)
}
func (a *App) ListAdminRoleMemberCandidates(roleID string, input struct {
	Keyword  string `json:"keyword"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
}) (AdminRoleMemberPageDTO, error) {
	return a.cloud.ListAdminRoleMemberCandidates(a.ctx, roleID, input.Keyword, input.Page, input.PageSize)
}
func (a *App) AddAdminRoleMember(roleID, userID string) (AdminRoleDetailDTO, error) {
	return a.cloud.AddAdminRoleMember(a.ctx, roleID, userID)
}
func (a *App) RemoveAdminRoleMember(roleID, userID string) (AdminRoleDetailDTO, error) {
	return a.cloud.RemoveAdminRoleMember(a.ctx, roleID, userID)
}
func (a *App) GetAdminPermissionTree() (AdminPermissionTreeDTO, error) {
	return a.cloud.GetAdminPermissionTree(a.ctx)
}

func (a *App) ListTenants(in ListTenantsInput) (TenantPageDTO, error) {
	return a.cloud.ListTenants(a.ctx, in)
}
func (a *App) SelectTenant(tenantID string) (SessionDTO, error) {
	return a.cloud.SelectTenant(a.ctx, tenantID)
}

func (a *App) CreateRestaurant(in CreateRestaurantInput) (TenantDTO, error) {
	return a.cloud.CreateRestaurant(a.ctx, in)
}
func (a *App) UpdateRestaurant(tenantID string, in UpdateRestaurantInput) (TenantDTO, error) {
	return a.cloud.UpdateRestaurant(a.ctx, tenantID, in)
}
func (a *App) SetRestaurantStatus(tenantID string, status uint) (TenantDTO, error) {
	return a.cloud.SetRestaurantStatus(a.ctx, tenantID, status)
}
func (a *App) ListRestaurantStores(tenantID string) ([]RestaurantStoreDTO, error) {
	return a.cloud.ListRestaurantStores(a.ctx, tenantID)
}
func (a *App) CreateRestaurantStore(tenantID string, in CreateRestaurantStoreInput) (RestaurantStoreDTO, error) {
	return a.cloud.CreateRestaurantStore(a.ctx, tenantID, in)
}
func (a *App) UpdateRestaurantStore(tenantID, storeID string, in CreateRestaurantStoreInput) (RestaurantStoreDTO, error) {
	return a.cloud.UpdateRestaurantStore(a.ctx, tenantID, storeID, in)
}
func (a *App) SetRestaurantStoreStatus(tenantID, storeID string, status uint) (RestaurantStoreDTO, error) {
	return a.cloud.SetRestaurantStoreStatus(a.ctx, tenantID, storeID, status)
}
func (a *App) GetStoreSettings() (StoreSettingsDTO, error) {
	return a.cloud.GetStoreSettings(a.ctx)
}
func (a *App) UpdateStoreSettings(in UpdateStoreSettingsInput) (StoreSettingsDTO, error) {
	return a.cloud.UpdateStoreSettings(a.ctx, in)
}
func (a *App) SetStoreStatus(status uint) (StoreSettingsDTO, error) {
	return a.cloud.SetStoreStatus(a.ctx, status)
}
func (a *App) ListCashDrawers() ([]CashDrawerDTO, error) {
	return a.cloud.ListCashDrawers(a.ctx)
}
func (a *App) CreateCashDrawer(in CreateCashDrawerInput) (CashDrawerDTO, error) {
	return a.cloud.CreateCashDrawer(a.ctx, in)
}
func (a *App) UpdateCashDrawer(drawerID string, in UpdateCashDrawerInput) (CashDrawerDTO, error) {
	return a.cloud.UpdateCashDrawer(a.ctx, drawerID, in)
}
func (a *App) SetCashDrawerStatus(drawerID string, status uint) (CashDrawerDTO, error) {
	return a.cloud.SetCashDrawerStatus(a.ctx, drawerID, status)
}
func (a *App) SetDefaultCashDrawer(drawerID string) (CashDrawerDTO, error) {
	return a.cloud.SetDefaultCashDrawer(a.ctx, drawerID)
}

func (a *App) ListShifts(in ListShiftsInput) (ShiftPageDTO, error) {
	return a.cloud.ListShifts(a.ctx, in)
}
func (a *App) GetShift(shiftID string) (ShiftDetailDTO, error) {
	return a.cloud.GetShift(a.ctx, shiftID)
}
func (a *App) CreateShiftCashMovement(shiftID string, in CreateShiftCashMovementInput) (CashMovementDTO, error) {
	return a.cloud.CreateShiftCashMovement(a.ctx, shiftID, in)
}
func (a *App) CloseShift(shiftID string, in CloseShiftInput) (ShiftDTO, error) {
	return a.cloud.CloseShift(a.ctx, shiftID, in)
}
func (a *App) ListHandoverCandidates(shiftID string) ([]HandoverCandidateDTO, error) {
	return a.cloud.ListHandoverCandidates(a.ctx, shiftID)
}
func (a *App) HandoverShift(shiftID string, in HandoverShiftInput) (HandoverShiftResultDTO, error) {
	return a.cloud.HandoverShift(a.ctx, shiftID, in)
}
