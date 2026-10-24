package identity

import (
	"context"
	"reflect"
	"testing"

	"api-server/internal/model"
)

func TestResolveAuthorizationMergesRolesAndBuildsMenuTree(t *testing.T) {
	roles := []model.RoleGrant{
		{DataScope: DataScopeSelf, PermissionCodes: []string{"order.read"}, MenuCodes: []string{"workbench", "orders"}},
		{DataScope: DataScopeAssignedStores, PermissionCodes: []string{"order.create"}, MenuCodes: []string{"cashier"}},
	}
	menus := []model.MenuDefinition{
		{ID: "root", Code: "workbench", Name: "工作台", Type: "directory", Visible: true, SortOrder: 1},
		{ID: "cashier", ParentID: "root", Code: "cashier", Name: "收银台", Route: "/cashier", Type: "page", PermissionCode: "order.create", Visible: true, SortOrder: 1},
		{ID: "orders", ParentID: "root", Code: "orders", Name: "订单", Route: "/orders", Type: "page", PermissionCode: "order.read", Visible: true, SortOrder: 2},
		{ID: "hidden", Code: "finance", Name: "财务", Route: "/finance", Type: "page", PermissionCode: "finance.read", Visible: true},
	}
	stores := []model.StoreScope{{StoreID: "2", Code: "B", Name: "二店"}, {StoreID: "1", Code: "A", Name: "一店"}}

	got := ResolveAuthorization(roles, menus, stores)
	if got.DataScope != DataScopeAssignedStores {
		t.Fatalf("data scope = %s", got.DataScope)
	}
	if !reflect.DeepEqual(got.Permissions, []string{"order.create", "order.read"}) {
		t.Fatalf("permissions = %#v", got.Permissions)
	}
	if len(got.Menus) != 1 || got.Menus[0].Code != "workbench" || len(got.Menus[0].Children) != 2 {
		t.Fatalf("menu tree = %#v", got.Menus)
	}
	if got.Stores[0].Code != "A" {
		t.Fatalf("stores not sorted: %#v", got.Stores)
	}
}

func TestResolveAuthorizationIncludesAncestorWithoutExplicitGrant(t *testing.T) {
	roles := []model.RoleGrant{{PermissionCodes: []string{"order.read"}, MenuCodes: []string{"orders"}}}
	menus := []model.MenuDefinition{
		{ID: "root", Code: "workbench", Name: "工作台", Type: "directory", Visible: true},
		{ID: "orders", ParentID: "root", Code: "orders", Name: "订单", Type: "page", PermissionCode: "order.read", Visible: true},
	}
	got := ResolveAuthorization(roles, menus, nil)
	if len(got.Menus) != 1 || len(got.Menus[0].Children) != 1 {
		t.Fatalf("authorized page ancestor missing: %#v", got.Menus)
	}
}

type fakeAuthorizationRepository struct {
	roles              []model.RoleGrant
	menus              []model.MenuDefinition
	assignedStores     []model.StoreScope
	tenantStores       []model.StoreScope
	lastTenantID       string
	lastUserID         string
	lastStoreDataScope string
}

func (f *fakeAuthorizationRepository) FindActiveRoleGrants(_ context.Context, tenantID, userID string) ([]model.RoleGrant, error) {
	f.lastTenantID, f.lastUserID = tenantID, userID
	return f.roles, nil
}

func (f *fakeAuthorizationRepository) FindAllMenuDefinitions(context.Context) ([]model.MenuDefinition, error) {
	return f.menus, nil
}

func (f *fakeAuthorizationRepository) FindAccessibleStores(_ context.Context, tenantID, userID, dataScope string) ([]model.StoreScope, error) {
	f.lastTenantID, f.lastUserID, f.lastStoreDataScope = tenantID, userID, dataScope
	if dataScope == DataScopeTenant {
		return f.tenantStores, nil
	}
	return f.assignedStores, nil
}

func TestAuthorizationServiceReloadsAndAppliesEffectiveScope(t *testing.T) {
	repository := &fakeAuthorizationRepository{
		roles: []model.RoleGrant{
			{DataScope: DataScopeAssignedStores, PermissionCodes: []string{"order.read", "shared"}},
			{DataScope: DataScopeTenant, PermissionCodes: []string{"shared", "order.create"}},
		},
		tenantStores: []model.StoreScope{{StoreID: "store-b", Code: "B"}, {StoreID: "store-a", Code: "A"}},
	}
	service, err := NewAuthorizationService(repository)
	if err != nil {
		t.Fatal(err)
	}
	authorization, err := service.GetAuthorization(context.Background(), "tenant-1", "user-1")
	if err != nil {
		t.Fatal(err)
	}
	if authorization.DataScope != DataScopeTenant || repository.lastStoreDataScope != DataScopeTenant {
		t.Fatalf("effective scope = %q, repository scope = %q", authorization.DataScope, repository.lastStoreDataScope)
	}
	if !reflect.DeepEqual(authorization.Permissions, []string{"order.create", "order.read", "shared"}) {
		t.Fatalf("deduplicated permissions = %#v", authorization.Permissions)
	}
	if len(authorization.Stores) != 2 || authorization.Stores[0].StoreID != "store-a" {
		t.Fatalf("tenant stores = %#v", authorization.Stores)
	}
	allowed, err := service.CanAccessStore(context.Background(), "tenant-1", "user-1", "store-b")
	if err != nil || !allowed {
		t.Fatalf("authorized store rejected: allowed=%v err=%v", allowed, err)
	}
	allowed, err = service.CanAccessStore(context.Background(), "tenant-1", "user-1", "foreign-store")
	if err != nil || allowed {
		t.Fatalf("unauthorized store accepted: allowed=%v err=%v", allowed, err)
	}
}
