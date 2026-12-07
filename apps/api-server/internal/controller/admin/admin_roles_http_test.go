package admin

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/identity"
	appMiddleware "api-server/internal/service/middleware"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/net/gtcp"
	"github.com/gogf/gf/v2/util/guid"
)

type adminHTTPRoleRepository struct {
	listCalls      int
	listTenantID   string
	createCalls    int
	createTenantID string
	createActorID  string
	createRequest  string
	created        model.ManagedRole
	permissionIDs  []string
}

// ListManagedRoleDetails 测试仓储：记录查询参数并返回空的角色分页。
func (r *adminHTTPRoleRepository) ListManagedRoleDetails(_ context.Context, tenantID string, in identity.ListManagedRolesInput) (model.ManagedRolePage, error) {
	r.listCalls++
	r.listTenantID = tenantID
	return model.ManagedRolePage{Items: []model.ManagedRoleDetail{}, Page: in.Page, PageSize: in.PageSize}, nil
}

// GetManagedRole 测试仓储桩：本用例不查询角色详情，固定返回空。
func (*adminHTTPRoleRepository) GetManagedRole(context.Context, string, string) (*model.ManagedRoleDetail, error) {
	return nil, nil
}

// CreateManagedRole 测试仓储：记录创建角色的租户、操作者和权限 ID，并返回刚创建的角色。
func (r *adminHTTPRoleRepository) CreateManagedRole(_ context.Context, actor identity.ManagementActor, role model.ManagedRole, permissionIDs, _ []string, _ bool, requestID string) (*model.ManagedRoleDetail, error) {
	r.createCalls++
	r.createTenantID = actor.TenantID
	r.createActorID = actor.UserID
	r.createRequest = requestID
	r.created = role
	r.permissionIDs = append([]string(nil), permissionIDs...)
	return &model.ManagedRoleDetail{ManagedRole: role}, nil
}

// UpdateManagedRole 测试仓储桩：本用例不更新角色，固定返回空。
func (*adminHTTPRoleRepository) UpdateManagedRole(context.Context, identity.ManagementActor, string, string, string, string) (*model.ManagedRoleDetail, error) {
	return nil, nil
}

// SetManagedRoleStatus 测试仓储桩：本用例不变更角色状态，固定返回空。
func (*adminHTTPRoleRepository) SetManagedRoleStatus(context.Context, identity.ManagementActor, string, uint, string) (*model.ManagedRoleDetail, error) {
	return nil, nil
}

// ReplaceManagedRoleGrants 测试仓储桩：本用例不替换角色授权，固定返回空。
func (*adminHTTPRoleRepository) ReplaceManagedRoleGrants(context.Context, identity.ManagementActor, string, []string, []string, bool, string) (*model.ManagedRoleDetail, error) {
	return nil, nil
}

// ListManagedRoleMembers 测试仓储桩：返回空的角色成员分页。
func (*adminHTTPRoleRepository) ListManagedRoleMembers(context.Context, string, string, identity.ListRoleMembersInput) (model.ManagedRoleMemberPage, error) {
	return model.ManagedRoleMemberPage{}, nil
}

// ListManagedRoleMemberCandidates 测试仓储桩：返回空的可添加成员分页。
func (*adminHTTPRoleRepository) ListManagedRoleMemberCandidates(context.Context, string, string, identity.ListRoleMembersInput) (model.ManagedRoleMemberPage, error) {
	return model.ManagedRoleMemberPage{}, nil
}

// AddManagedRoleMember 测试仓储桩：本用例不添加角色成员，固定返回空。
func (*adminHTTPRoleRepository) AddManagedRoleMember(context.Context, identity.ManagementActor, string, string, string) (*model.ManagedRoleDetail, error) {
	return nil, nil
}

// RemoveManagedRoleMember 测试仓储桩：本用例不移除角色成员，固定返回空。
func (*adminHTTPRoleRepository) RemoveManagedRoleMember(context.Context, identity.ManagementActor, string, string, string) (*model.ManagedRoleDetail, error) {
	return nil, nil
}

// GetPermissionTree 测试仓储桩：返回空的权限树。
func (*adminHTTPRoleRepository) GetPermissionTree(context.Context) (model.PermissionTree, error) {
	return model.PermissionTree{Modules: []model.PermissionModule{}, Menus: []model.ManagedMenu{}}, nil
}

// TestAdminRoleHTTPMiddlewareClaimsRequestIDAndRepositoryDenial 验证角色管理接口会传递登录声明与请求 ID，并正确处理仓储拒绝。
func TestAdminRoleHTTPMiddlewareClaimsRequestIDAndRepositoryDenial(t *testing.T) {
	var (
		userRepository = &adminHTTPRepository{}
		roleRepository = &adminHTTPRoleRepository{}
		authorization  = &adminHTTPAuthorization{}
		authenticator  = &adminHTTPAuthenticator{}
	)
	userService, err := identity.NewUserManagementService(userRepository, authorization)
	if err != nil {
		t.Fatal(err)
	}
	roleService, err := identity.NewRoleManagementService(roleRepository, authorization)
	if err != nil {
		t.Fatal(err)
	}
	server := g.Server(guid.S())
	server.SetPort(gtcp.MustGetFreePort())
	server.SetDumpRouterMap(false)
	server.SetAccessLogEnabled(false)
	server.SetErrorLogEnabled(false)
	server.Use(appMiddleware.RequestContext, appMiddleware.HandlerResponse)
	server.Group(apiBase, func(group *ghttp.RouterGroup) {
		group.Group("/", func(protected *ghttp.RouterGroup) {
			protected.Middleware(appMiddleware.Authenticator(authenticator))
			protected.Bind(NewV1(userService, roleService, nil, nil))
		})
	})
	if err = server.Start(); err != nil {
		t.Fatal(err)
	}
	defer server.Shutdown()
	baseURL := fmt.Sprintf("http://127.0.0.1:%d", server.GetListenedPort())

	unauthenticated := adminHTTPRequest(t, http.MethodGet, baseURL+apiBase+"/admin/roles", "", "", "")
	if unauthenticated.status != http.StatusUnauthorized || unauthenticated.envelope.Code != consts.CodeUnauthenticated.Code() {
		t.Fatalf("测试未通过：参数1=%d，参数2=%+v", unauthenticated.status, unauthenticated.envelope)
	}
	assertAdminHTTPRequestID(t, unauthenticated, "")
	if authenticator.calls != 0 || roleRepository.listCalls != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%d", authenticator.calls, roleRepository.listCalls)
	}

	authorization.permissions = nil
	deniedRequestID := "admin-role-list-denied"
	denied := adminHTTPRequest(t, http.MethodGet, baseURL+apiBase+"/admin/roles", "valid-admin-token", deniedRequestID, "")
	if denied.status != http.StatusForbidden || denied.envelope.Code != consts.CodeForbidden.Code() {
		t.Fatalf("测试未通过：参数1=%d，参数2=%+v", denied.status, denied.envelope)
	}
	assertAdminHTTPRequestID(t, denied, deniedRequestID)
	if roleRepository.listCalls != 0 {
		t.Fatalf("测试未通过：参数1=%d", roleRepository.listCalls)
	}

	authorization.permissions = []string{identity.PermissionRoleRead}
	allowedRequestID := "admin-role-list-allowed"
	allowed := adminHTTPRequest(t, http.MethodGet, baseURL+apiBase+"/admin/roles?page=2&pageSize=10", "valid-admin-token", allowedRequestID, "")
	if allowed.status != http.StatusOK || allowed.envelope.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%+v", allowed.status, allowed.envelope)
	}
	assertAdminHTTPRequestID(t, allowed, allowedRequestID)
	if roleRepository.listCalls != 1 || roleRepository.listTenantID != adminHTTPActorTenant {
		t.Fatalf("测试未通过：参数1=%d，参数2=%q", roleRepository.listCalls, roleRepository.listTenantID)
	}

	authorization.permissions = []string{identity.PermissionRoleCreate}
	deniedCreate := adminHTTPRequest(t, http.MethodPost, baseURL+apiBase+"/admin/roles", "valid-admin-token", "admin-role-create-denied", `{"code":"crew","name":"店员","dataScope":"self","permissionIds":["01J00000000000000000000000"]}`)
	if deniedCreate.status != http.StatusForbidden || roleRepository.createCalls != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%d，参数3=%+v", deniedCreate.status, roleRepository.createCalls, deniedCreate.envelope)
	}

	authorization.permissions = []string{identity.PermissionRoleCreate, identity.PermissionRolePermissionAssign}
	body, err := json.Marshal(map[string]any{"code": "crew", "name": "店员", "dataScope": "assigned_stores", "permissionIds": []string{adminHTTPAssignment}})
	if err != nil {
		t.Fatal(err)
	}
	created := adminHTTPRequest(t, http.MethodPost, baseURL+apiBase+"/admin/roles", "valid-admin-token", "admin-role-create-allowed", string(body))
	assertAdminHTTPRequestID(t, created, "admin-role-create-allowed")
	if created.status != http.StatusOK || created.envelope.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%+v", created.status, created.envelope)
	}
	if roleRepository.createCalls != 1 || roleRepository.createTenantID != adminHTTPActorTenant || roleRepository.createActorID != adminHTTPActorUser || roleRepository.createRequest != "admin-role-create-allowed" {
		t.Fatalf("测试未通过：参数1=%q，参数2=%q，参数3=%q", roleRepository.createTenantID, roleRepository.createActorID, roleRepository.createRequest)
	}
	if roleRepository.created.Code != "crew" || len(roleRepository.permissionIDs) != 1 || roleRepository.permissionIDs[0] != adminHTTPAssignment {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", roleRepository.created, roleRepository.permissionIDs)
	}
}
