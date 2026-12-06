package identity

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"api-server/internal/model"
)

// TestResolveAuthorizationMergesRolesAndBuildsMenuTree 验证解析授权会合并多个角色的权限并组装菜单树。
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
		t.Fatalf("测试未通过：参数1=%s", got.DataScope)
	}
	if !reflect.DeepEqual(got.Permissions, []string{"order.create", "order.read"}) {
		t.Fatalf("测试未通过：参数1=%#v", got.Permissions)
	}
	if len(got.Menus) != 1 || got.Menus[0].Code != "workbench" || len(got.Menus[0].Children) != 2 {
		t.Fatalf("测试未通过：参数1=%#v", got.Menus)
	}
	if got.Stores[0].Code != "A" {
		t.Fatalf("测试未通过：参数1=%#v", got.Stores)
	}
}

// TestResolveAuthorizationIncludesAncestorWithoutExplicitGrant 验证授权菜单树会包含未显式授权的祖先节点。
func TestResolveAuthorizationIncludesAncestorWithoutExplicitGrant(t *testing.T) {
	roles := []model.RoleGrant{{PermissionCodes: []string{"order.read"}, MenuCodes: []string{"orders"}}}
	menus := []model.MenuDefinition{
		{ID: "root", Code: "workbench", Name: "工作台", Type: "directory", Visible: true},
		{ID: "orders", ParentID: "root", Code: "orders", Name: "订单", Type: "page", PermissionCode: "order.read", Visible: true},
	}
	got := ResolveAuthorization(roles, menus, nil)
	if len(got.Menus) != 1 || len(got.Menus[0].Children) != 1 {
		t.Fatalf("测试未通过：参数1=%#v", got.Menus)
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
	grantsCalls        int
}

// FindActiveRoleGrants 测试仓储：返回预设的有效角色授权。
func (f *fakeAuthorizationRepository) FindActiveRoleGrants(_ context.Context, tenantID, userID string) ([]model.RoleGrant, error) {
	f.grantsCalls++
	f.lastTenantID, f.lastUserID = tenantID, userID
	return f.roles, nil
}

// FindAllMenuDefinitions 测试仓储：返回预设的菜单定义。
func (f *fakeAuthorizationRepository) FindAllMenuDefinitions(context.Context) ([]model.MenuDefinition, error) {
	return f.menus, nil
}

// FindAccessibleStores 测试仓储：返回预设的可访问门店。
func (f *fakeAuthorizationRepository) FindAccessibleStores(_ context.Context, tenantID, userID, dataScope string) ([]model.StoreScope, error) {
	f.lastTenantID, f.lastUserID, f.lastStoreDataScope = tenantID, userID, dataScope
	if dataScope == DataScopeTenant {
		return f.tenantStores, nil
	}
	return f.assignedStores, nil
}

// ListActiveUsers 测试仓储：返回预设的在职用户列表。
func (f *fakeAuthorizationRepository) ListActiveUsers(context.Context, string) ([]ActiveUser, error) {
	return []ActiveUser{}, nil
}

// FindActiveUser 测试仓储：按 ID 返回预设的在职用户。
func (f *fakeAuthorizationRepository) FindActiveUser(context.Context, string, string) (*ActiveUser, error) {
	return nil, nil
}

// TestAuthorizationServiceReloadsAndAppliesEffectiveScope 验证授权服务会重新加载并应用生效的数据范围。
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
		t.Fatalf("测试未通过：参数1=%q，参数2=%q", authorization.DataScope, repository.lastStoreDataScope)
	}
	if !reflect.DeepEqual(authorization.Permissions, []string{"order.create", "order.read", "shared"}) {
		t.Fatalf("测试未通过：参数1=%#v", authorization.Permissions)
	}
	if len(authorization.Stores) != 2 || authorization.Stores[0].StoreID != "store-a" {
		t.Fatalf("测试未通过：参数1=%#v", authorization.Stores)
	}
	allowed, err := service.CanAccessStore(context.Background(), "tenant-1", "user-1", "store-b")
	if err != nil || !allowed {
		t.Fatalf("测试未通过：参数1=%v，参数2=%v", allowed, err)
	}
	allowed, err = service.CanAccessStore(context.Background(), "tenant-1", "user-1", "foreign-store")
	if err != nil || allowed {
		t.Fatalf("测试未通过：参数1=%v，参数2=%v", allowed, err)
	}
}

// TestAuthorizationServiceCachesGrantsWithinTTL 验证短时缓存命中时不重复加载角色授权，主动失效后重新加载。
func TestAuthorizationServiceCachesGrantsWithinTTL(t *testing.T) {
	repository := &fakeAuthorizationRepository{
		roles:        []model.RoleGrant{{DataScope: DataScopeTenant, PermissionCodes: []string{"order.read"}}},
		tenantStores: []model.StoreScope{{StoreID: "store-a", Code: "A"}},
	}
	service, err := NewAuthorizationService(repository)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := service.GetAuthorization(context.Background(), "tenant-1", "user-1"); err != nil {
		t.Fatal(err)
	}
	if _, err := service.GetAuthorization(context.Background(), "tenant-1", "user-1"); err != nil {
		t.Fatal(err)
	}
	if repository.grantsCalls != 1 {
		t.Fatalf("缓存未生效：FindActiveRoleGrants 被调用 %d 次，期望 1 次", repository.grantsCalls)
	}
	service.InvalidateAuthorizationCache()
	if _, err := service.GetAuthorization(context.Background(), "tenant-1", "user-1"); err != nil {
		t.Fatal(err)
	}
	if repository.grantsCalls != 2 {
		t.Fatalf("失效后未重新加载：FindActiveRoleGrants 被调用 %d 次，期望 2 次", repository.grantsCalls)
	}
}

// TestResolveAuthorizationExcludesPlatformAudienceMenus 验证解析租户授权时会排除仅平台可见的菜单。
func TestResolveAuthorizationExcludesPlatformAudienceMenus(t *testing.T) {
	roles := []model.RoleGrant{{PermissionCodes: []string{"user.read", "order.read"}, MenuCodes: []string{"menu.users", "menu.pos", "menu.restaurants"}}}
	menus := []model.MenuDefinition{
		{ID: "org", Code: "menu.org", Name: "组织管理", Type: "directory", Visible: true, Audience: MenuAudienceAll},
		{ID: "users", ParentID: "org", Code: "menu.users", Name: "员工", Route: "users", Type: "page", PermissionCode: "user.read", Visible: true, Audience: MenuAudienceAll},
		{ID: "pos", Code: "menu.pos", Name: "收银", Route: "pos", Type: "page", PermissionCode: "order.read", Visible: true, Audience: MenuAudienceTenant},
		{ID: "restaurants", Code: "menu.restaurants", Name: "餐厅", Route: "restaurants", Type: "page", Visible: true, Audience: MenuAudiencePlatform},
	}
	got := ResolveAuthorization(roles, menus, nil)
	codes := make([]string, 0)
	var walk func(nodes []*model.MenuNode)
	walk = func(nodes []*model.MenuNode) {
		for _, node := range nodes {
			codes = append(codes, node.Code)
			walk(node.Children)
		}
	}
	walk(got.Menus)
	joined := strings.Join(codes, ",")
	if !containsAll(codes, "menu.org", "menu.users", "menu.pos") {
		t.Fatalf("租户菜单缺少条目：%s", joined)
	}
	for _, code := range codes {
		if code == "menu.restaurants" {
			t.Fatalf("租户菜单不应包含平台菜单：%s", joined)
		}
	}
}

// TestBuildAudienceMenuTreeIncludesPlatformMenus 验证按平台受众构建菜单树时会包含平台菜单。
func TestBuildAudienceMenuTreeIncludesPlatformMenus(t *testing.T) {
	menus := []model.MenuDefinition{
		{ID: "restaurants", Code: "menu.restaurants", Name: "餐厅", Route: "restaurants", Type: "page", Visible: true, Audience: MenuAudiencePlatform, SortOrder: 1},
		{ID: "menus", Code: "menu.menus", Name: "菜单", Route: "menus", Type: "page", Visible: true, Audience: MenuAudiencePlatform, SortOrder: 2},
		{ID: "users", Code: "menu.users", Name: "员工", Route: "users", Type: "page", Visible: true, Audience: MenuAudienceAll, SortOrder: 3},
		{ID: "pos", Code: "menu.pos", Name: "收银", Route: "pos", Type: "page", Visible: true, Audience: MenuAudienceTenant, SortOrder: 4},
		{ID: "hidden", Code: "menu.hidden", Name: "隐藏", Route: "hidden", Type: "page", Visible: false, Audience: MenuAudiencePlatform, SortOrder: 5},
	}
	got := BuildAudienceMenuTree(menus, nil, nil, menuTreeOptions{
		Audiences: []string{MenuAudiencePlatform, MenuAudienceAll},
	})
	codes := make([]string, 0, len(got))
	for _, node := range got {
		codes = append(codes, node.Code)
	}
	if !reflect.DeepEqual(codes, []string{"menu.restaurants", "menu.menus", "menu.users"}) {
		t.Fatalf("平台菜单树=%v", codes)
	}
}

// containsAll 测试辅助：判断切片是否包含全部期望值。
func containsAll(values []string, required ...string) bool {
	set := map[string]struct{}{}
	for _, value := range values {
		set[value] = struct{}{}
	}
	for _, item := range required {
		if _, ok := set[item]; !ok {
			return false
		}
	}
	return true
}
