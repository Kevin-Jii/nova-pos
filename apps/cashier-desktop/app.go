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
