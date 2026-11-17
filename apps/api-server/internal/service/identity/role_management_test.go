package identity

import (
	"context"
	"testing"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

const (
	testRoleID    = "01J00000000000000000000000"
	testOwnedPerm = "01J00000000000000000000001"
	testOtherPerm = "01J00000000000000000000002"
	testOwnedMenu = "01J00000000000000000000003"
	testOtherMenu = "01J00000000000000000000004"
)

type roleManagementRepositoryStub struct {
	createCalls       int
	created           model.ManagedRole
	permissionIDs     []string
	menuIDs           []string
	autoMenus         bool
	setStatusCalls    int
	replaceCalls      int
	addMemberCalls    int
	removeMemberCalls int
	role              *model.ManagedRoleDetail
	tree              model.PermissionTree
}

func (s *roleManagementRepositoryStub) ListManagedRoleDetails(context.Context, string, ListManagedRolesInput) (model.ManagedRolePage, error) {
	return model.ManagedRolePage{}, nil
}
func (s *roleManagementRepositoryStub) GetManagedRole(context.Context, string, string) (*model.ManagedRoleDetail, error) {
	if s.role == nil {
		return nil, nil
	}
	copy := *s.role
	copy.Permissions = append([]model.ManagedPermission(nil), s.role.Permissions...)
	copy.Menus = append([]model.ManagedMenu(nil), s.role.Menus...)
	return &copy, nil
}
func (s *roleManagementRepositoryStub) CreateManagedRole(_ context.Context, _ ManagementActor, role model.ManagedRole, permissionIDs, menuIDs []string, autoMenus bool, _ string) (*model.ManagedRoleDetail, error) {
	s.createCalls++
	s.created = role
	s.permissionIDs = permissionIDs
	s.menuIDs = menuIDs
	s.autoMenus = autoMenus
	return &model.ManagedRoleDetail{ManagedRole: role}, nil
}
func (s *roleManagementRepositoryStub) UpdateManagedRole(context.Context, ManagementActor, string, string, string, string) (*model.ManagedRoleDetail, error) {
	if s.role == nil {
		return nil, nil
	}
	copy := *s.role
	return &copy, nil
}
func (s *roleManagementRepositoryStub) SetManagedRoleStatus(context.Context, ManagementActor, string, uint, string) (*model.ManagedRoleDetail, error) {
	s.setStatusCalls++
	if s.role == nil {
		return nil, nil
	}
	copy := *s.role
	return &copy, nil
}
func (s *roleManagementRepositoryStub) ReplaceManagedRoleGrants(_ context.Context, _ ManagementActor, _ string, permissionIDs, menuIDs []string, autoMenus bool, _ string) (*model.ManagedRoleDetail, error) {
	s.replaceCalls++
	s.permissionIDs = permissionIDs
	s.menuIDs = menuIDs
	s.autoMenus = autoMenus
	if s.role == nil {
		return &model.ManagedRoleDetail{}, nil
	}
	copy := *s.role
	return &copy, nil
}
func (s *roleManagementRepositoryStub) ListManagedRoleMembers(context.Context, string, string, ListRoleMembersInput) (model.ManagedRoleMemberPage, error) {
	return model.ManagedRoleMemberPage{}, nil
}
func (s *roleManagementRepositoryStub) ListManagedRoleMemberCandidates(context.Context, string, string, ListRoleMembersInput) (model.ManagedRoleMemberPage, error) {
	return model.ManagedRoleMemberPage{}, nil
}
func (s *roleManagementRepositoryStub) AddManagedRoleMember(context.Context, ManagementActor, string, string, string) (*model.ManagedRoleDetail, error) {
	s.addMemberCalls++
	return &model.ManagedRoleDetail{}, nil
}
func (s *roleManagementRepositoryStub) RemoveManagedRoleMember(context.Context, ManagementActor, string, string, string) (*model.ManagedRoleDetail, error) {
	s.removeMemberCalls++
	return &model.ManagedRoleDetail{}, nil
}
func (s *roleManagementRepositoryStub) GetPermissionTree(context.Context) (model.PermissionTree, error) {
	return s.tree, nil
}

func samplePermissionTree() model.PermissionTree {
	return model.PermissionTree{
		Modules: []model.PermissionModule{{
			Module: "ops",
			Name:   "运营",
			Permissions: []model.ManagedPermission{
				{ID: testOwnedPerm, Code: "catalog.read", Name: "查看商品"},
				{ID: testOtherPerm, Code: "user.create", Name: "创建用户"},
			},
		}},
		Menus: []model.ManagedMenu{
			{ID: testOwnedMenu, Code: "catalog", Name: "商品", PermissionCode: "catalog.read"},
			{ID: testOtherMenu, Code: "users", Name: "员工", PermissionCode: "user.create"},
		},
	}
}

func builtInRole(code, dataScope string, permissions ...model.ManagedPermission) *model.ManagedRoleDetail {
	return &model.ManagedRoleDetail{
		ManagedRole: model.ManagedRole{ID: testRoleID, Code: code, Name: code, DataScope: dataScope, BuiltIn: true, Status: 1},
		Permissions: permissions,
	}
}

func TestRoleManagementAllowsStoreScopeAndRequiresPermission(t *testing.T) {
	repository := &roleManagementRepositoryStub{}
	service, err := NewRoleManagementService(repository, &managementAuthorizationStub{authorization: Authorization{DataScope: DataScopeAssignedStores, Permissions: []string{PermissionRoleRead}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = service.ListRoles(context.Background(), ManagementActor{TenantID: "tenant", UserID: "actor"}, ListManagedRolesInput{}); err != nil {
		t.Fatalf("门店管理员在拥有 role.read 时应能打开角色页：%v", err)
	}

	service, err = NewRoleManagementService(repository, &managementAuthorizationStub{authorization: Authorization{DataScope: DataScopeSelf, Permissions: []string{PermissionRoleRead}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = service.ListRoles(context.Background(), ManagementActor{TenantID: "tenant", UserID: "actor"}, ListManagedRolesInput{}); gerror.Code(err) != consts.CodeForbidden {
		t.Fatalf("本人范围不得管理角色：%v", err)
	}

	service, err = NewRoleManagementService(repository, &managementAuthorizationStub{authorization: Authorization{DataScope: DataScopeTenant}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = service.ListRoles(context.Background(), ManagementActor{TenantID: "tenant", UserID: "actor"}, ListManagedRolesInput{}); gerror.Code(err) != consts.CodeForbidden {
		t.Fatalf("缺少权限应拒绝：%v", err)
	}
}

func TestRoleManagementCreateRequiresPermissionAssignWhenGrantsPresent(t *testing.T) {
	cases := []struct {
		name          string
		permissionIDs []string
		permissions   []string
		wantAllowed   bool
	}{
		{name: "仅创建权限", permissions: []string{PermissionRoleCreate}, wantAllowed: true},
		{name: "授权需要权限分配", permissionIDs: []string{testOwnedPerm}, permissions: []string{PermissionRoleCreate}},
		{name: "允许授权", permissionIDs: []string{testOwnedPerm}, permissions: []string{PermissionRoleCreate, PermissionRolePermissionAssign}, wantAllowed: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repository := &roleManagementRepositoryStub{tree: samplePermissionTree()}
			authorization := &managementAuthorizationStub{authorization: Authorization{DataScope: DataScopeTenant, Permissions: tc.permissions}}
			service, err := NewRoleManagementService(repository, authorization)
			if err != nil {
				t.Fatal(err)
			}
			service.newID = func() string { return testRoleID }
			_, err = service.CreateRole(context.Background(), ManagementActor{TenantID: "tenant", UserID: "actor"}, CreateManagedRoleInput{
				Code: "crew", Name: "店员", DataScope: DataScopeAssignedStores, RequestID: "request", PermissionIDs: tc.permissionIDs,
			})
			if (err == nil) != tc.wantAllowed {
				t.Fatalf("测试未通过：参数1=%v，参数2=%v", err, tc.wantAllowed)
			}
			if authorization.calls != 1 {
				t.Fatalf("测试未通过：参数1=%d", authorization.calls)
			}
			if (repository.createCalls == 1) != tc.wantAllowed {
				t.Fatalf("测试未通过：参数1=%d", repository.createCalls)
			}
		})
	}
}

func TestRoleManagementRejectsReservedCodeAndInvalidScope(t *testing.T) {
	repository := &roleManagementRepositoryStub{}
	service, err := NewRoleManagementService(repository, &managementAuthorizationStub{authorization: Authorization{DataScope: DataScopeTenant, Permissions: []string{PermissionRoleCreate}}})
	if err != nil {
		t.Fatal(err)
	}
	for _, code := range []string{"super_admin", "store_admin", "cashier"} {
		_, err = service.CreateRole(context.Background(), ManagementActor{TenantID: "tenant", UserID: "actor"}, CreateManagedRoleInput{Code: code, Name: "管理员", DataScope: DataScopeAssignedStores, RequestID: "request"})
		if gerror.Code(err) != consts.CodeInvalidRequest || repository.createCalls != 0 {
			t.Fatalf("保留编码 %s 应被拒绝：%v，calls=%d", code, err, repository.createCalls)
		}
	}
	_, err = service.CreateRole(context.Background(), ManagementActor{TenantID: "tenant", UserID: "actor"}, CreateManagedRoleInput{Code: "crew", Name: "店员", DataScope: "all_stores", RequestID: "request"})
	if gerror.Code(err) != consts.CodeInvalidRequest || repository.createCalls != 0 {
		t.Fatalf("测试未通过：参数1=%v，参数2=%d", err, repository.createCalls)
	}
}

func TestRoleManagementCreateNormalizesAndStoresDataScope(t *testing.T) {
	repository := &roleManagementRepositoryStub{}
	service, err := NewRoleManagementService(repository, &managementAuthorizationStub{authorization: Authorization{DataScope: DataScopeTenant, Permissions: []string{PermissionRoleCreate}}})
	if err != nil {
		t.Fatal(err)
	}
	service.newID = func() string { return testRoleID }
	_, err = service.CreateRole(context.Background(), ManagementActor{TenantID: "tenant", UserID: "actor"}, CreateManagedRoleInput{Code: " cashier.one ", Name: " 收银员 ", DataScope: DataScopeSelf, RequestID: "request"})
	if err != nil {
		t.Fatal(err)
	}
	if repository.created.Code != "cashier.one" || repository.created.Name != "收银员" || repository.created.DataScope != DataScopeSelf || repository.created.Status != activeStatus {
		t.Fatalf("测试未通过：参数1=%#v", repository.created)
	}
}

func TestValidRoleCode(t *testing.T) {
	if validRoleCode("super_admin") || validRoleCode("SUPER_ADMIN") || validRoleCode("store_admin") || validRoleCode("cashier") || validRoleCode("has space") || !validRoleCode("store-manager") {
		t.Fatal("测试未通过")
	}
}

func TestStoreAdminCannotAssignTenantScopeOrForeignPermissions(t *testing.T) {
	repository := &roleManagementRepositoryStub{tree: samplePermissionTree()}
	auth := &managementAuthorizationStub{authorization: Authorization{
		DataScope:   DataScopeAssignedStores,
		Permissions: []string{PermissionRoleCreate, PermissionRolePermissionAssign, "catalog.read"},
	}}
	service, err := NewRoleManagementService(repository, auth)
	if err != nil {
		t.Fatal(err)
	}
	service.newID = func() string { return testRoleID }
	actor := ManagementActor{TenantID: "tenant", UserID: "actor"}
	_, err = service.CreateRole(context.Background(), actor, CreateManagedRoleInput{Code: "crew", Name: "店员", DataScope: DataScopeTenant, RequestID: "request"})
	if gerror.Code(err) != consts.CodeForbidden || repository.createCalls != 0 {
		t.Fatalf("门店管理员不得创建全租户角色：%v", err)
	}
	_, err = service.CreateRole(context.Background(), actor, CreateManagedRoleInput{Code: "crew", Name: "店员", DataScope: DataScopeAssignedStores, RequestID: "request", PermissionIDs: []string{testOtherPerm}})
	if gerror.Code(err) != consts.CodeForbidden || repository.createCalls != 0 {
		t.Fatalf("不得把未拥有的权限分给下级：%v", err)
	}
	_, err = service.CreateRole(context.Background(), actor, CreateManagedRoleInput{Code: "crew", Name: "店员", DataScope: DataScopeAssignedStores, RequestID: "request", PermissionIDs: []string{testOwnedPerm}})
	if err != nil || repository.createCalls != 1 {
		t.Fatalf("应允许分配已拥有的权限：%v", err)
	}
}

func TestStoreAdminCannotMutatePrivilegedBuiltInRoles(t *testing.T) {
	for _, code := range []string{builtInSuperAdminCode, builtInStoreAdminCode} {
		scope := DataScopeAssignedStores
		if code == builtInSuperAdminCode {
			scope = DataScopeTenant
		}
		repository := &roleManagementRepositoryStub{role: builtInRole(code, scope), tree: samplePermissionTree()}
		service, err := NewRoleManagementService(repository, &managementAuthorizationStub{authorization: Authorization{
			DataScope:   DataScopeAssignedStores,
			Permissions: []string{PermissionRoleUpdate, PermissionRoleDisable, PermissionRolePermissionAssign, PermissionRoleMemberAssign, "catalog.read"},
		}})
		if err != nil {
			t.Fatal(err)
		}
		actor := ManagementActor{TenantID: "tenant", UserID: "actor"}
		if _, err = service.UpdateRole(context.Background(), actor, testRoleID, UpdateManagedRoleInput{Name: "改名", DataScope: DataScopeAssignedStores, RequestID: "request"}); gerror.Code(err) != consts.CodeForbidden {
			t.Fatalf("门店管理员不得修改 %s：%v", code, err)
		}
		if _, err = service.SetStatus(context.Background(), actor, testRoleID, 2, "request"); gerror.Code(err) != consts.CodeForbidden || repository.setStatusCalls != 0 {
			t.Fatalf("门店管理员不得停用 %s：%v", code, err)
		}
		if _, err = service.ReplaceGrants(context.Background(), actor, testRoleID, ReplaceRoleGrantsInput{PermissionIDs: []string{testOwnedPerm}, RequestID: "request"}); gerror.Code(err) != consts.CodeForbidden || repository.replaceCalls != 0 {
			t.Fatalf("门店管理员不得改 %s 权限：%v", code, err)
		}
		if _, err = service.AddMember(context.Background(), actor, testRoleID, testOwnedPerm, "request"); gerror.Code(err) != consts.CodeForbidden || repository.addMemberCalls != 0 {
			t.Fatalf("门店管理员不得改 %s 成员：%v", code, err)
		}
	}
}

func TestTenantAdminCanGrantStoreAdminPermissionsButNotDisable(t *testing.T) {
	repository := &roleManagementRepositoryStub{
		role: builtInRole(builtInStoreAdminCode, DataScopeAssignedStores),
		tree: samplePermissionTree(),
	}
	service, err := NewRoleManagementService(repository, &managementAuthorizationStub{authorization: Authorization{
		DataScope:   DataScopeTenant,
		Permissions: []string{PermissionRoleUpdate, PermissionRoleDisable, PermissionRolePermissionAssign},
	}})
	if err != nil {
		t.Fatal(err)
	}
	actor := ManagementActor{TenantID: "tenant", UserID: "actor"}
	if _, err = service.ReplaceGrants(context.Background(), actor, testRoleID, ReplaceRoleGrantsInput{PermissionIDs: []string{testOwnedPerm, testOtherPerm}, RequestID: "request"}); err != nil || repository.replaceCalls != 1 {
		t.Fatalf("超级管理员应能为门店管理员授权：%v", err)
	}
	if _, err = service.SetStatus(context.Background(), actor, testRoleID, 2, "request"); gerror.Code(err) != consts.CodeForbidden || repository.setStatusCalls != 0 {
		t.Fatalf("不能停用内置门店管理员：%v", err)
	}
	if _, err = service.UpdateRole(context.Background(), actor, testRoleID, UpdateManagedRoleInput{Name: "门店管理员", DataScope: DataScopeTenant, RequestID: "request"}); gerror.Code(err) != consts.CodeForbidden {
		t.Fatalf("不能把门店管理员改为全租户：%v", err)
	}
}

func TestStoreAdminReplaceGrantsKeepsUnownedPermissions(t *testing.T) {
	repository := &roleManagementRepositoryStub{
		role: builtInRole("crew", DataScopeAssignedStores,
			model.ManagedPermission{ID: testOwnedPerm, Code: "catalog.read"},
			model.ManagedPermission{ID: testOtherPerm, Code: "user.create"},
		),
		tree: samplePermissionTree(),
	}
	repository.role.BuiltIn = false
	service, err := NewRoleManagementService(repository, &managementAuthorizationStub{authorization: Authorization{
		DataScope:   DataScopeAssignedStores,
		Permissions: []string{PermissionRolePermissionAssign, "catalog.read"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = service.ReplaceGrants(context.Background(), ManagementActor{TenantID: "tenant", UserID: "actor"}, testRoleID, ReplaceRoleGrantsInput{RequestID: "request"}); err != nil {
		t.Fatal(err)
	}
	if len(repository.permissionIDs) != 1 || repository.permissionIDs[0] != testOtherPerm {
		t.Fatalf("应保留门店管理员没有的既有权限：%v", repository.permissionIDs)
	}
}

func TestPermissionTreeIsFilteredForStoreAdmin(t *testing.T) {
	repository := &roleManagementRepositoryStub{tree: samplePermissionTree()}
	service, err := NewRoleManagementService(repository, &managementAuthorizationStub{authorization: Authorization{
		DataScope:   DataScopeAssignedStores,
		Permissions: []string{PermissionRoleRead, "catalog.read"},
	}})
	if err != nil {
		t.Fatal(err)
	}
	tree, err := service.PermissionTree(context.Background(), ManagementActor{TenantID: "tenant", UserID: "actor"})
	if err != nil {
		t.Fatal(err)
	}
	if len(tree.Modules) != 1 || len(tree.Modules[0].Permissions) != 1 || tree.Modules[0].Permissions[0].ID != testOwnedPerm {
		t.Fatalf("权限树应按已有权限过滤：%#v", tree.Modules)
	}
	if len(tree.Menus) != 1 || tree.Menus[0].ID != testOwnedMenu {
		t.Fatalf("菜单应按已有权限过滤：%#v", tree.Menus)
	}
}

func TestPermissionModuleNameCoversKnownModules(t *testing.T) {
	cases := map[string]string{
		"identity": "身份与权限",
		"catalog":  "菜单商品",
		"dining":   "桌台",
		"order":    "订单",
		"shift":    "班次",
		"payment":  "支付",
		"refund":   "退款",
		"audit":    "审计",
		"store":    "门店设置",
	}
	for module, want := range cases {
		if got := permissionModuleName(module); got != want {
			t.Fatalf("%s 模块名称应为 %s，实际是 %s", module, want, got)
		}
	}
}

func TestPlatformActorCanManageRolesWithoutTenantUserAuthorization(t *testing.T) {
	repository := &roleManagementRepositoryStub{}
	authorization := &managementAuthorizationStub{authorization: Authorization{DataScope: DataScopeSelf}}
	service, err := NewRoleManagementService(repository, authorization)
	if err != nil {
		t.Fatal(err)
	}
	actor := ManagementActor{TenantID: "tenant", UserID: "platform-admin", Platform: true}
	if _, err = service.ListRoles(context.Background(), actor, ListManagedRolesInput{}); err != nil {
		t.Fatalf("平台管理员应能查看目标租户角色：%v", err)
	}
	if authorization.calls != 0 {
		t.Fatalf("平台管理员不应按租户用户加载授权，实际调用 %d 次", authorization.calls)
	}
	if _, err = service.CreateRole(context.Background(), actor, CreateManagedRoleInput{Code: "crew", Name: "店员", DataScope: DataScopeTenant, RequestID: "request"}); err != nil {
		t.Fatalf("平台管理员应能创建角色：%v", err)
	}
	if authorization.calls != 0 {
		t.Fatalf("创建角色时也不应加载租户用户授权，实际调用 %d 次", authorization.calls)
	}
}
