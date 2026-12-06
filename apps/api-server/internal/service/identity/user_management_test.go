package identity

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

type managementAuthorizationStub struct {
	authorization Authorization
	calls         int
}

// GetAuthorization 测试用授权：返回预设的授权结果。
func (s *managementAuthorizationStub) GetAuthorization(context.Context, string, string) (Authorization, error) {
	s.calls++
	return s.authorization, nil
}

type managementRepositoryStub struct {
	created        model.ManagedUser
	passwordHash   string
	roleIDs        []string
	storeIDs       []string
	createCalls    int
	setStatusCalls int
}

// ListManagedUsers 测试仓储：返回内存中的用户分页。
func (s *managementRepositoryStub) ListManagedUsers(context.Context, string, ListManagedUsersInput) (model.ManagedUserPage, error) {
	return model.ManagedUserPage{}, nil
}

// GetManagedUser 测试仓储：按 ID 从内存中查询用户。
func (s *managementRepositoryStub) GetManagedUser(context.Context, string, string) (*model.ManagedUser, error) {
	return nil, nil
}

// CreateManagedUser 测试仓储：把用户保存到内存。
func (s *managementRepositoryStub) CreateManagedUser(_ context.Context, _ string, _ string, user model.ManagedUser, hash string, roleIDs, storeIDs []string, _ string) (*model.ManagedUser, error) {
	s.createCalls++
	s.created = user
	s.passwordHash = hash
	s.roleIDs = roleIDs
	s.storeIDs = storeIDs
	return &user, nil
}

// UpdateManagedUser 测试仓储：更新内存中的用户记录。
func (s *managementRepositoryStub) UpdateManagedUser(context.Context, string, string, string, string, string, string, string) (*model.ManagedUser, error) {
	return nil, nil
}

// SetManagedUserStatus 测试仓储：更新内存中用户的启用状态。
func (s *managementRepositoryStub) SetManagedUserStatus(context.Context, string, string, string, uint, string) (*model.ManagedUser, error) {
	s.setStatusCalls++
	return nil, nil
}

// ResetManagedUserPassword 测试仓储：记录重置密码请求。
func (s *managementRepositoryStub) ResetManagedUserPassword(context.Context, string, string, string, string, string) error {
	return nil
}

// ReplaceManagedUserRoles 测试仓储：替换内存中用户的角色绑定。
func (s *managementRepositoryStub) ReplaceManagedUserRoles(context.Context, string, string, string, []string, string) (*model.ManagedUser, error) {
	return nil, nil
}

// ReplaceManagedUserStores 测试仓储：替换内存中用户的门店绑定。
func (s *managementRepositoryStub) ReplaceManagedUserStores(context.Context, string, string, string, []string, string) (*model.ManagedUser, error) {
	return nil, nil
}

// ListManagedRoles 测试仓储：返回内存中可供分配的角色。
func (s *managementRepositoryStub) ListManagedRoles(context.Context, string) ([]model.ManagedRole, error) {
	return nil, nil
}

// ListManagedStores 测试仓储：返回内存中可供分配的门店。
func (s *managementRepositoryStub) ListManagedStores(context.Context, string) ([]model.ManagedStore, error) {
	return nil, nil
}

// TestUserManagementRequiresTenantScopeAndFreshPermission 验证用户管理需要租户数据范围，并且每次都会刷新权限。
func TestUserManagementRequiresTenantScopeAndFreshPermission(t *testing.T) {
	repository := &managementRepositoryStub{}
	service, err := NewUserManagementService(repository, &managementAuthorizationStub{authorization: Authorization{DataScope: DataScopeAssignedStores, Permissions: []string{PermissionUserRead}}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.ListUsers(context.Background(), ManagementActor{TenantID: "tenant", UserID: "actor"}, ListManagedUsersInput{})
	if gerror.Code(err) != consts.CodeForbidden {
		t.Fatalf("测试未通过：参数1=%v", gerror.Code(err))
	}

	service, err = NewUserManagementService(repository, &managementAuthorizationStub{authorization: Authorization{DataScope: DataScopeTenant}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.ListUsers(context.Background(), ManagementActor{TenantID: "tenant", UserID: "actor"}, ListManagedUsersInput{})
	if gerror.Code(err) != consts.CodeForbidden {
		t.Fatalf("测试未通过：参数1=%v", gerror.Code(err))
	}
}

// TestUserManagementRejectsSelfDisableBeforeRepository 验证用户不能停用自己，且会在访问仓储前就被拒绝。
func TestUserManagementRejectsSelfDisableBeforeRepository(t *testing.T) {
	repository := &managementRepositoryStub{}
	service, err := NewUserManagementService(repository, &managementAuthorizationStub{authorization: Authorization{DataScope: DataScopeTenant, Permissions: []string{PermissionUserDisable}}})
	if err != nil {
		t.Fatal(err)
	}
	id := "01J00000000000000000000000"
	_, err = service.SetStatus(context.Background(), ManagementActor{TenantID: "tenant", UserID: id}, id, 2, "request")
	if gerror.Code(err) != consts.CodeConflict {
		t.Fatalf("测试未通过：参数1=%v", gerror.Code(err))
	}
	if repository.setStatusCalls != 0 {
		t.Fatal("测试未通过")
	}
}

// TestUserManagementCreateRequiresConditionalAssignmentPermissions 验证创建用户时若分配角色或门店，还需要对应的分配权限。
func TestUserManagementCreateRequiresConditionalAssignmentPermissions(t *testing.T) {
	validID := "01J00000000000000000000000"
	cases := []struct {
		name              string
		roleIDs, storeIDs []string
		permissions       []string
		wantAllowed       bool
	}{
		{name: "仅创建权限", permissions: []string{PermissionUserCreate}, wantAllowed: true},
		{name: "角色需要角色分配权限", roleIDs: []string{validID}, permissions: []string{PermissionUserCreate}},
		{name: "允许角色", roleIDs: []string{validID}, permissions: []string{PermissionUserCreate, PermissionUserRoleAssign}, wantAllowed: true},
		{name: "门店需要门店分配权限", storeIDs: []string{validID}, permissions: []string{PermissionUserCreate}},
		{name: "允许门店", storeIDs: []string{validID}, permissions: []string{PermissionUserCreate, PermissionUserStoreAssign}, wantAllowed: true},
		{name: "两者均需对应权限", roleIDs: []string{validID}, storeIDs: []string{validID}, permissions: []string{PermissionUserCreate, PermissionUserRoleAssign}},
		{name: "允许两者", roleIDs: []string{validID}, storeIDs: []string{validID}, permissions: []string{PermissionUserCreate, PermissionUserRoleAssign, PermissionUserStoreAssign}, wantAllowed: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repository := &managementRepositoryStub{}
			authorization := &managementAuthorizationStub{authorization: Authorization{DataScope: DataScopeTenant, Permissions: tc.permissions}}
			service, err := NewUserManagementService(repository, authorization)
			if err != nil {
				t.Fatal(err)
			}
			service.newID = func() string { return validID }
			_, err = service.CreateUser(context.Background(), ManagementActor{TenantID: "tenant", UserID: "actor"}, CreateManagedUserInput{
				Username: "cashier", DisplayName: "Cashier", Password: "strong-password", RequestID: "request",
				RoleIDs: tc.roleIDs, StoreIDs: tc.storeIDs,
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
			if tc.wantAllowed && (len(repository.roleIDs) != len(dedupe(tc.roleIDs)) || len(repository.storeIDs) != len(dedupe(tc.storeIDs))) {
				t.Fatalf("测试未通过：参数1=%v，参数2=%v", repository.roleIDs, repository.storeIDs)
			}
		})
	}
}

// TestManagedUserJSONNeverContainsCredentialFields 验证用户管理的 JSON 序列化不包含密码等凭据字段。
func TestManagedUserJSONNeverContainsCredentialFields(t *testing.T) {
	encoded, err := json.Marshal(model.ManagedUser{ID: "01J00000000000000000000000", Username: "cashier", DisplayName: "Cashier"})
	if err != nil {
		t.Fatal(err)
	}
	text := string(encoded)
	for _, forbidden := range []string{"password", "tokenVersion", "passwordHash"} {
		if strings.Contains(strings.ToLower(text), strings.ToLower(forbidden)) {
			t.Fatalf("测试未通过：参数1=%q，参数2=%s", forbidden, text)
		}
	}
}

// TestUserManagementCreateHashesPasswordAndNormalizesPhone 验证创建用户会哈希密码并规范化手机号。
func TestUserManagementCreateHashesPasswordAndNormalizesPhone(t *testing.T) {
	repository := &managementRepositoryStub{}
	service, err := NewUserManagementService(repository, &managementAuthorizationStub{authorization: Authorization{DataScope: DataScopeTenant, Permissions: []string{PermissionUserCreate}}})
	if err != nil {
		t.Fatal(err)
	}
	service.newID = func() string { return "01J00000000000000000000000" }
	password := "strong-password"
	_, err = service.CreateUser(context.Background(), ManagementActor{TenantID: "tenant", UserID: "actor"}, CreateManagedUserInput{Username: "cashier.one", DisplayName: " Cashier One ", Phone: "  ", Password: password, RequestID: "request"})
	if err != nil {
		t.Fatal(err)
	}
	if repository.created.Phone != "" {
		t.Fatalf("测试未通过：参数1=%q", repository.created.Phone)
	}
	if repository.passwordHash == password || repository.passwordHash == "" {
		t.Fatal("测试未通过")
	}
	if !VerifyPassword(repository.passwordHash, password) {
		t.Fatal("测试未通过")
	}
}
