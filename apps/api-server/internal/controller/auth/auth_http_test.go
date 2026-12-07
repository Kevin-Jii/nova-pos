package auth

// apiBase 是测试服务器挂载的接口根路径，与生产路由分组（.env 的 NOVA_API_PREFIX + NOVA_API_VERSION）保持一致。
const apiBase = "/nova/pos/v1"

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"api-server/internal/model"
	"api-server/internal/service/identity"
	appMiddleware "api-server/internal/service/middleware"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/net/gtcp"
	"github.com/gogf/gf/v2/util/guid"
)

type httpTestRepository struct {
	user     *model.UserIdentity
	sessions map[string]model.AuthSession
	roles    []model.RoleGrant
	menus    []model.MenuDefinition
	stores   []model.StoreScope
}

// FindUsersByUsername 测试仓储：按用户名返回内存中的用户；没有则返回空列表。
func (f *httpTestRepository) FindUsersByUsername(context.Context, string) ([]model.UserIdentity, error) {
	if f.user == nil {
		return []model.UserIdentity{}, nil
	}
	return []model.UserIdentity{*f.user}, nil
}

// FindUserByID 测试仓储：返回内存中的当前用户。
func (f *httpTestRepository) FindUserByID(context.Context, string, string) (*model.UserIdentity, error) {
	return f.user, nil
}

// CreateLoginSession 测试仓储：按刷新令牌哈希保存登录会话。
func (f *httpTestRepository) CreateLoginSession(_ context.Context, session model.AuthSession, loginAt time.Time) error {
	f.sessions[session.RefreshTokenHash] = session
	return nil
}

// FindSessionByRefreshHash 测试仓储：按刷新令牌哈希查找会话。
func (f *httpTestRepository) FindSessionByRefreshHash(_ context.Context, hash string) (*model.AuthSession, error) {
	session, ok := f.sessions[hash]
	if !ok {
		return nil, nil
	}
	return &session, nil
}

// FindSessionByID 测试仓储：按会话 ID 查找会话。
func (f *httpTestRepository) FindSessionByID(_ context.Context, sessionID string) (*model.AuthSession, error) {
	for _, session := range f.sessions {
		if session.ID == sessionID {
			return &session, nil
		}
	}
	return nil, nil
}

// RotateRefreshToken 测试仓储：校验旧刷新令牌后轮换为新哈希并更新过期时间。
func (f *httpTestRepository) RotateRefreshToken(_ context.Context, sessionID, oldHash, newHash string, _, expiresAt time.Time) (bool, error) {
	session, ok := f.sessions[oldHash]
	if !ok || session.ID != sessionID || session.RevokedAt != nil {
		return false, nil
	}
	delete(f.sessions, oldHash)
	session.RefreshTokenHash = newHash
	session.ExpiresAt = expiresAt
	f.sessions[newHash] = session
	return true, nil
}

// RevokeSession 测试仓储：将会话标记为已撤销。
func (f *httpTestRepository) RevokeSession(_ context.Context, sessionID string, revokedAt time.Time) error {
	for hash, session := range f.sessions {
		if session.ID == sessionID {
			session.RevokedAt = &revokedAt
			f.sessions[hash] = session
		}
	}
	return nil
}

// FindActiveRoleGrants 测试仓储：返回内存中的有效角色授权。
func (f *httpTestRepository) FindActiveRoleGrants(context.Context, string, string) ([]model.RoleGrant, error) {
	return f.roles, nil
}

// FindAllMenuDefinitions 测试仓储：返回内存中的菜单定义。
func (f *httpTestRepository) FindAllMenuDefinitions(context.Context) ([]model.MenuDefinition, error) {
	return f.menus, nil
}

// FindAccessibleStores 测试仓储：返回内存中可访问的门店范围。
func (f *httpTestRepository) FindAccessibleStores(context.Context, string, string, string) ([]model.StoreScope, error) {
	return f.stores, nil
}

// ListActiveUsers 测试仓储：登录 HTTP 测试不覆盖用户列表，返回空。
func (f *httpTestRepository) ListActiveUsers(context.Context, string) ([]identity.ActiveUser, error) {
	return []identity.ActiveUser{}, nil
}

// FindActiveUser 测试仓储：按 ID 返回内存中状态为启用的用户。
func (f *httpTestRepository) FindActiveUser(_ context.Context, tenantID, userID string) (*identity.ActiveUser, error) {
	if f.user == nil || f.user.TenantID != tenantID || f.user.ID != userID || f.user.Status != 1 {
		return nil, nil
	}
	return &identity.ActiveUser{ID: f.user.ID, Username: f.user.Username, DisplayName: f.user.DisplayName}, nil
}

type httpEnvelope struct {
	Code int             `json:"code"`
	Data json.RawMessage `json:"data"`
}

type tokenResponse struct {
	Tokens struct {
		AccessToken  string `json:"accessToken"`
		RefreshToken string `json:"refreshToken"`
	} `json:"tokens"`
}

// TestAuthHTTPLoginRefreshLogout 验证登录、刷新令牌和登出的 HTTP 流程。
func TestAuthHTTPLoginRefreshLogout(t *testing.T) {
	passwordHash, err := identity.HashPassword("correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	repository := &httpTestRepository{
		user: &model.UserIdentity{
			ID: "user-1", TenantID: "tenant-1", Username: "cashier", DisplayName: "Cashier",
			PasswordHash: passwordHash, Status: 1, TokenVersion: 1,
		},
		sessions: make(map[string]model.AuthSession),
		roles: []model.RoleGrant{{
			DataScope:       identity.DataScopeAssignedStores,
			PermissionCodes: []string{"order.read"}, MenuCodes: []string{"orders"},
		}},
		menus: []model.MenuDefinition{
			{ID: "root", Code: "workbench", Name: "Workbench", Type: "directory", Visible: true},
			{ID: "orders", ParentID: "root", Code: "orders", Name: "Orders", Route: "/orders", Type: "page", PermissionCode: "order.read", Visible: true},
		},
		stores: []model.StoreScope{{StoreID: "store-1", Code: "S1", Name: "Store 1"}},
	}
	tokenManager, _ := identity.NewTokenManager("nova-pos", "clients", "0123456789abcdef0123456789abcdef", 15*time.Minute)
	authentication, _ := identity.NewAuthenticationService(repository, tokenManager, 24*time.Hour, repository)
	authorization, _ := identity.NewAuthorizationService(repository)

	server := g.Server(guid.S())
	server.SetPort(gtcp.MustGetFreePort())
	server.SetDumpRouterMap(false)
	server.SetAccessLogEnabled(false)
	server.SetErrorLogEnabled(false)
	server.Use(appMiddleware.RequestContext, appMiddleware.HandlerResponse)
	server.Group(apiBase, func(group *ghttp.RouterGroup) {
		group.Bind(NewPublicV1(authentication))
		group.Group("/", func(protected *ghttp.RouterGroup) {
			protected.Middleware(appMiddleware.Authenticator(authentication))
			protected.Bind(NewProtectedV1(authentication, authorization))
		})
	})
	if err = server.Start(); err != nil {
		t.Fatal(err)
	}
	defer server.Shutdown()
	baseURL := fmt.Sprintf("http://127.0.0.1:%d", server.GetListenedPort())

	invalid := postJSON(t, baseURL+apiBase+"/auth/login", "", `{}`)
	if invalid.StatusCode != http.StatusBadRequest || invalid.Envelope.Code != 10001 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%+v", invalid.StatusCode, invalid.Envelope)
	}
	wrongPassword := postJSON(t, baseURL+apiBase+"/auth/login", "", `{
		"username":"cashier","password":"wrong-password"
	}`)
	if wrongPassword.StatusCode != http.StatusUnauthorized || wrongPassword.Envelope.Code != 10007 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%+v", wrongPassword.StatusCode, wrongPassword.Envelope)
	}

	login := postJSON(t, baseURL+apiBase+"/auth/login", "", `{
		"username":"cashier","password":"correct-horse-battery","deviceId":"pos-1"
	}`)
	if login.StatusCode != http.StatusOK || login.Envelope.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%+v", login.StatusCode, login.Envelope)
	}
	var first tokenResponse
	if err = json.Unmarshal(login.Envelope.Data, &first); err != nil {
		t.Fatal(err)
	}

	refresh := postJSON(t, baseURL+apiBase+"/auth/refresh", "", fmt.Sprintf(
		`{"refreshToken":%q,"storeId":"client-controlled"}`, first.Tokens.RefreshToken,
	))
	if refresh.StatusCode != http.StatusOK || refresh.Envelope.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%+v", refresh.StatusCode, refresh.Envelope)
	}
	var second tokenResponse
	if err = json.Unmarshal(refresh.Envelope.Data, &second); err != nil {
		t.Fatal(err)
	}
	claims, err := tokenManager.ParseAccessToken(second.Tokens.AccessToken, time.Now())
	if err != nil || claims.StoreID != "" {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", claims, err)
	}

	me := getJSON(t, baseURL+apiBase+"/me", second.Tokens.AccessToken)
	if me.StatusCode != http.StatusOK || me.Envelope.Code != 0 || !bytes.Contains(me.Envelope.Data, []byte(`"dataScope":"assigned_stores"`)) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%+v，参数3=%s", me.StatusCode, me.Envelope, me.Envelope.Data)
	}
	stores := getJSON(t, baseURL+apiBase+"/me/stores", second.Tokens.AccessToken)
	if stores.StatusCode != http.StatusOK || !bytes.Contains(stores.Envelope.Data, []byte(`"storeId":"store-1"`)) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", stores.StatusCode, stores.Envelope.Data)
	}
	permissions := getJSON(t, baseURL+apiBase+"/me/permissions", second.Tokens.AccessToken)
	if permissions.StatusCode != http.StatusOK || !bytes.Contains(permissions.Envelope.Data, []byte(`"order.read"`)) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", permissions.StatusCode, permissions.Envelope.Data)
	}
	menus := getJSON(t, baseURL+apiBase+"/me/menus", second.Tokens.AccessToken)
	if menus.StatusCode != http.StatusOK || !bytes.Contains(menus.Envelope.Data, []byte(`"code":"workbench"`)) ||
		!bytes.Contains(menus.Envelope.Data, []byte(`"code":"orders"`)) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", menus.StatusCode, menus.Envelope.Data)
	}

	forbiddenStore := postJSON(t, baseURL+apiBase+"/auth/select-store", second.Tokens.AccessToken, `{"storeId":"foreign-store"}`)
	if forbiddenStore.StatusCode != http.StatusForbidden || forbiddenStore.Envelope.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%+v", forbiddenStore.StatusCode, forbiddenStore.Envelope)
	}
	selectedStore := postJSON(t, baseURL+apiBase+"/auth/select-store", second.Tokens.AccessToken, `{"storeId":"store-1"}`)
	if selectedStore.StatusCode != http.StatusOK || selectedStore.Envelope.Code != 0 || bytes.Contains(selectedStore.Envelope.Data, []byte("refreshToken")) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", selectedStore.StatusCode, selectedStore.Envelope.Data)
	}
	var selected struct {
		AccessToken string `json:"accessToken"`
		StoreID     string `json:"storeId"`
	}
	if err = json.Unmarshal(selectedStore.Envelope.Data, &selected); err != nil {
		t.Fatal(err)
	}
	selectedClaims, err := tokenManager.ParseAccessToken(selected.AccessToken, time.Now())
	if err != nil || selected.StoreID != "store-1" || selectedClaims.StoreID != "store-1" || selectedClaims.SessionID != claims.SessionID {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%#v，参数3=%v", selectedClaims, selected, err)
	}
	selectedMe := getJSON(t, baseURL+apiBase+"/me", selected.AccessToken)
	if selectedMe.StatusCode != http.StatusOK || !bytes.Contains(selectedMe.Envelope.Data, []byte(`"storeId":"store-1"`)) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", selectedMe.StatusCode, selectedMe.Envelope.Data)
	}

	withoutBearer := postJSON(t, baseURL+apiBase+"/auth/logout", "", `{}`)
	if withoutBearer.StatusCode != http.StatusUnauthorized || withoutBearer.Envelope.Code != 10002 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%+v", withoutBearer.StatusCode, withoutBearer.Envelope)
	}
	logout := postJSON(t, baseURL+apiBase+"/auth/logout", second.Tokens.AccessToken, `{}`)
	if logout.StatusCode != http.StatusOK || logout.Envelope.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%+v", logout.StatusCode, logout.Envelope)
	}
	reuse := postJSON(t, baseURL+apiBase+"/auth/logout", second.Tokens.AccessToken, `{}`)
	if reuse.StatusCode != http.StatusUnauthorized || reuse.Envelope.Code != 10008 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%+v", reuse.StatusCode, reuse.Envelope)
	}
}

type httpResult struct {
	StatusCode int
	Envelope   httpEnvelope
}

// getJSON 测试辅助：发起 GET 请求并解析统一 JSON 响应。
func getJSON(t *testing.T, url, token string) httpResult {
	t.Helper()
	return requestJSON(t, http.MethodGet, url, token, "")
}

// postJSON 测试辅助：发起 POST 请求并解析统一 JSON 响应。
func postJSON(t *testing.T, url, token, body string) httpResult {
	t.Helper()
	return requestJSON(t, http.MethodPost, url, token, body)
}

// requestJSON 测试辅助：发起 JSON HTTP 请求，可选带访问令牌，并解析统一响应信封。
func requestJSON(t *testing.T, method, url, token, body string) httpResult {
	t.Helper()
	request, err := http.NewRequest(method, url, bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var envelope httpEnvelope
	if err = json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	return httpResult{StatusCode: response.StatusCode, Envelope: envelope}
}
