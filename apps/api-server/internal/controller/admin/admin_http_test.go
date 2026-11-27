package admin

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/identity"
	appMiddleware "api-server/internal/service/middleware"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/net/gtcp"
	"github.com/gogf/gf/v2/util/guid"
)

const (
	adminHTTPActorTenant = "tenant-from-access-token"
	adminHTTPActorUser   = "actor-from-access-token"
	adminHTTPAssignment  = "01J00000000000000000000000"
)

type adminHTTPAuthenticator struct {
	calls  int
	tokens []string
}

func (a *adminHTTPAuthenticator) Authenticate(_ context.Context, token string) (*identity.AccessClaims, error) {
	a.calls++
	a.tokens = append(a.tokens, token)
	if token != "valid-admin-token" {
		return nil, gerror.NewCode(consts.CodeUnauthenticated)
	}
	return &identity.AccessClaims{TenantID: adminHTTPActorTenant, UserID: adminHTTPActorUser, SessionID: "session-1", TokenVersion: 1}, nil
}

type adminHTTPAuthorization struct {
	permissions []string
	calls       int
	tenantID    string
	userID      string
}

func (a *adminHTTPAuthorization) GetAuthorization(_ context.Context, tenantID, userID string) (identity.Authorization, error) {
	a.calls++
	a.tenantID = tenantID
	a.userID = userID
	return identity.Authorization{DataScope: identity.DataScopeTenant, Permissions: append([]string(nil), a.permissions...)}, nil
}

type adminHTTPRepository struct {
	listCalls       int
	listTenantID    string
	createCalls     int
	createTenantID  string
	createActorID   string
	created         model.ManagedUser
	createdRoleIDs  []string
	createdStoreIDs []string
	createRequestID string
}

func (r *adminHTTPRepository) ListManagedUsers(_ context.Context, tenantID string, in identity.ListManagedUsersInput) (model.ManagedUserPage, error) {
	r.listCalls++
	r.listTenantID = tenantID
	return model.ManagedUserPage{Items: []model.ManagedUser{}, Page: in.Page, PageSize: in.PageSize}, nil
}

func (*adminHTTPRepository) GetManagedUser(context.Context, string, string) (*model.ManagedUser, error) {
	return nil, nil
}

func (r *adminHTTPRepository) CreateManagedUser(_ context.Context, tenantID, actorID string, user model.ManagedUser, _ string, roleIDs, storeIDs []string, requestID string) (*model.ManagedUser, error) {
	r.createCalls++
	r.createTenantID = tenantID
	r.createActorID = actorID
	r.created = user
	r.createdRoleIDs = append([]string(nil), roleIDs...)
	r.createdStoreIDs = append([]string(nil), storeIDs...)
	r.createRequestID = requestID
	return &user, nil
}

func (*adminHTTPRepository) UpdateManagedUser(context.Context, string, string, string, string, string, string, string) (*model.ManagedUser, error) {
	return nil, nil
}

func (*adminHTTPRepository) SetManagedUserStatus(context.Context, string, string, string, uint, string) (*model.ManagedUser, error) {
	return nil, nil
}

func (*adminHTTPRepository) ResetManagedUserPassword(context.Context, string, string, string, string, string) error {
	return nil
}

func (*adminHTTPRepository) ReplaceManagedUserRoles(context.Context, string, string, string, []string, string) (*model.ManagedUser, error) {
	return nil, nil
}

func (*adminHTTPRepository) ReplaceManagedUserStores(context.Context, string, string, string, []string, string) (*model.ManagedUser, error) {
	return nil, nil
}

func (*adminHTTPRepository) ListManagedRoles(context.Context, string) ([]model.ManagedRole, error) {
	return nil, nil
}

func (*adminHTTPRepository) ListManagedStores(context.Context, string) ([]model.ManagedStore, error) {
	return nil, nil
}

type adminHTTPEnvelope struct {
	Code      int             `json:"code"`
	Data      json.RawMessage `json:"data"`
	RequestID string          `json:"requestId"`
}

type adminHTTPResult struct {
	status          int
	responseRequest string
	envelope        adminHTTPEnvelope
}

func adminHTTPRequest(t *testing.T, method, url, token, requestID, body string) adminHTTPResult {
	t.Helper()
	request, err := http.NewRequest(method, url, bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	if requestID != "" {
		request.Header.Set("X-Request-ID", requestID)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var envelope adminHTTPEnvelope
	if err = json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	return adminHTTPResult{status: response.StatusCode, responseRequest: response.Header.Get("X-Request-ID"), envelope: envelope}
}

func assertAdminHTTPRequestID(t *testing.T, result adminHTTPResult, expected string) {
	t.Helper()
	if result.responseRequest == "" || result.envelope.RequestID == "" {
		t.Fatalf("测试未通过：参数1=%q，参数2=%q", result.responseRequest, result.envelope.RequestID)
	}
	if result.responseRequest != result.envelope.RequestID {
		t.Fatalf("测试未通过：参数1=%q，参数2=%q", result.responseRequest, result.envelope.RequestID)
	}
	if expected != "" && result.responseRequest != expected {
		t.Fatalf("测试未通过：参数1=%q，参数2=%q", result.responseRequest, expected)
	}
}

func TestAdminHTTPMiddlewareClaimsRequestIDAndRepositoryDenial(t *testing.T) {
	var (
		repository    = &adminHTTPRepository{}
		authorization = &adminHTTPAuthorization{}
		authenticator = &adminHTTPAuthenticator{}
	)
	service, err := identity.NewUserManagementService(repository, authorization)
	if err != nil {
		t.Fatal(err)
	}
	roleService, err := identity.NewRoleManagementService(&adminHTTPRoleRepository{}, authorization)
	if err != nil {
		t.Fatal(err)
	}
	server := g.Server(guid.S())
	server.SetPort(gtcp.MustGetFreePort())
	server.SetDumpRouterMap(false)
	server.SetAccessLogEnabled(false)
	server.SetErrorLogEnabled(false)
	server.Use(appMiddleware.RequestContext, appMiddleware.HandlerResponse)
	server.Group("/", func(group *ghttp.RouterGroup) {
		group.Group("/", func(protected *ghttp.RouterGroup) {
			protected.Middleware(appMiddleware.Authenticator(authenticator))
			protected.Bind(NewV1(service, roleService, nil))
		})
	})
	if err = server.Start(); err != nil {
		t.Fatal(err)
	}
	defer server.Shutdown()
	baseURL := fmt.Sprintf("http://127.0.0.1:%d", server.GetListenedPort())

	unauthenticated := adminHTTPRequest(t, http.MethodGet, baseURL+"/api/v1/admin/users", "", "", "")
	if unauthenticated.status != http.StatusUnauthorized || unauthenticated.envelope.Code != consts.CodeUnauthenticated.Code() {
		t.Fatalf("测试未通过：参数1=%d，参数2=%+v", unauthenticated.status, unauthenticated.envelope)
	}
	assertAdminHTTPRequestID(t, unauthenticated, "")
	if authenticator.calls != 0 || repository.listCalls != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%d", authenticator.calls, repository.listCalls)
	}

	authorization.permissions = nil
	deniedRequestID := "admin-list-denied"
	denied := adminHTTPRequest(t, http.MethodGet, baseURL+"/api/v1/admin/users", "valid-admin-token", deniedRequestID, "")
	if denied.status != http.StatusForbidden || denied.envelope.Code != consts.CodeForbidden.Code() {
		t.Fatalf("测试未通过：参数1=%d，参数2=%+v", denied.status, denied.envelope)
	}
	assertAdminHTTPRequestID(t, denied, deniedRequestID)
	if repository.listCalls != 0 {
		t.Fatalf("测试未通过：参数1=%d", repository.listCalls)
	}
	if authorization.tenantID != adminHTTPActorTenant || authorization.userID != adminHTTPActorUser {
		t.Fatalf("测试未通过：参数1=%q，参数2=%q", authorization.tenantID, authorization.userID)
	}

	authorization.permissions = []string{identity.PermissionUserRead}
	allowedRequestID := "admin-list-allowed"
	allowed := adminHTTPRequest(t, http.MethodGet, baseURL+"/api/v1/admin/users?page=2&pageSize=10", "valid-admin-token", allowedRequestID, "")
	if allowed.status != http.StatusOK || allowed.envelope.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%+v", allowed.status, allowed.envelope)
	}
	assertAdminHTTPRequestID(t, allowed, allowedRequestID)
	if repository.listCalls != 1 || repository.listTenantID != adminHTTPActorTenant {
		t.Fatalf("测试未通过：参数1=%d，参数2=%q", repository.listCalls, repository.listTenantID)
	}
	if authenticator.calls != 2 || len(authenticator.tokens) != 2 || authenticator.tokens[0] != "valid-admin-token" {
		t.Fatalf("测试未通过：参数1=%d，参数2=%v", authenticator.calls, authenticator.tokens)
	}

	cases := []struct {
		name        string
		roleIDs     []string
		storeIDs    []string
		permissions []string
		allowed     bool
	}{
		{name: "仅创建权限", permissions: []string{identity.PermissionUserCreate}, allowed: true},
		{name: "缺少角色分配权限时拒绝角色", roleIDs: []string{adminHTTPAssignment}, permissions: []string{identity.PermissionUserCreate}},
		{name: "允许角色", roleIDs: []string{adminHTTPAssignment}, permissions: []string{identity.PermissionUserCreate, identity.PermissionUserRoleAssign}, allowed: true},
		{name: "缺少门店分配权限时拒绝门店", storeIDs: []string{adminHTTPAssignment}, permissions: []string{identity.PermissionUserCreate}},
		{name: "允许门店", storeIDs: []string{adminHTTPAssignment}, permissions: []string{identity.PermissionUserCreate, identity.PermissionUserStoreAssign}, allowed: true},
		{name: "仅有一种分配权限时拒绝两者", roleIDs: []string{adminHTTPAssignment}, storeIDs: []string{adminHTTPAssignment}, permissions: []string{identity.PermissionUserCreate, identity.PermissionUserRoleAssign}},
		{name: "允许两者", roleIDs: []string{adminHTTPAssignment}, storeIDs: []string{adminHTTPAssignment}, permissions: []string{identity.PermissionUserCreate, identity.PermissionUserRoleAssign, identity.PermissionUserStoreAssign}, allowed: true},
	}
	for i, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			authorization.permissions = tc.permissions
			before := repository.createCalls
			requestID := fmt.Sprintf("admin-create-%d", i)
			body, marshalErr := json.Marshal(map[string]interface{}{
				"username":    fmt.Sprintf("cashier-%d", i),
				"displayName": "Cashier",
				"password":    "strong-password",
				"roleIds":     tc.roleIDs,
				"storeIds":    tc.storeIDs,
			})
			if marshalErr != nil {
				t.Fatal(marshalErr)
			}
			result := adminHTTPRequest(t, http.MethodPost, baseURL+"/api/v1/admin/users", "valid-admin-token", requestID, string(body))
			assertAdminHTTPRequestID(t, result, requestID)
			if tc.allowed {
				if result.status != http.StatusOK || result.envelope.Code != 0 {
					t.Fatalf("测试未通过：参数1=%d，参数2=%+v", result.status, result.envelope)
				}
				if repository.createCalls != before+1 {
					t.Fatalf("测试未通过：参数1=%d，参数2=%d", repository.createCalls, before+1)
				}
				if repository.createTenantID != adminHTTPActorTenant || repository.createActorID != adminHTTPActorUser {
					t.Fatalf("测试未通过：参数1=%q，参数2=%q", repository.createTenantID, repository.createActorID)
				}
				if repository.createRequestID != requestID {
					t.Fatalf("测试未通过：参数1=%q，参数2=%q", repository.createRequestID, requestID)
				}
				if len(repository.createdRoleIDs) != len(tc.roleIDs) || len(repository.createdStoreIDs) != len(tc.storeIDs) {
					t.Fatalf("测试未通过：参数1=%v，参数2=%v", repository.createdRoleIDs, repository.createdStoreIDs)
				}
				return
			}
			if result.status != http.StatusForbidden || result.envelope.Code != consts.CodeForbidden.Code() {
				t.Fatalf("测试未通过：参数1=%d，参数2=%+v", result.status, result.envelope)
			}
			if repository.createCalls != before {
				t.Fatalf("测试未通过：参数1=%d，参数2=%d", before, repository.createCalls)
			}
		})
	}
}
