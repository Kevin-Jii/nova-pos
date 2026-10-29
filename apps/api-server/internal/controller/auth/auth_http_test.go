package auth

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

func (f *httpTestRepository) FindUserByTenantUsername(context.Context, string, string) (*model.UserIdentity, error) {
	return f.user, nil
}
func (f *httpTestRepository) FindUserByID(context.Context, string, string) (*model.UserIdentity, error) {
	return f.user, nil
}
func (f *httpTestRepository) CreateLoginSession(_ context.Context, session model.AuthSession, loginAt time.Time) error {
	f.sessions[session.RefreshTokenHash] = session
	return nil
}
func (f *httpTestRepository) FindSessionByRefreshHash(_ context.Context, hash string) (*model.AuthSession, error) {
	session, ok := f.sessions[hash]
	if !ok {
		return nil, nil
	}
	return &session, nil
}
func (f *httpTestRepository) FindSessionByID(_ context.Context, sessionID string) (*model.AuthSession, error) {
	for _, session := range f.sessions {
		if session.ID == sessionID {
			return &session, nil
		}
	}
	return nil, nil
}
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
func (f *httpTestRepository) RevokeSession(_ context.Context, sessionID string, revokedAt time.Time) error {
	for hash, session := range f.sessions {
		if session.ID == sessionID {
			session.RevokedAt = &revokedAt
			f.sessions[hash] = session
		}
	}
	return nil
}
func (f *httpTestRepository) FindActiveRoleGrants(context.Context, string, string) ([]model.RoleGrant, error) {
	return f.roles, nil
}
func (f *httpTestRepository) FindAllMenuDefinitions(context.Context) ([]model.MenuDefinition, error) {
	return f.menus, nil
}
func (f *httpTestRepository) FindAccessibleStores(context.Context, string, string, string) ([]model.StoreScope, error) {
	return f.stores, nil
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
	server.Group("/", func(group *ghttp.RouterGroup) {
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

	invalid := postJSON(t, baseURL+"/api/v1/auth/login", "", `{}`)
	if invalid.StatusCode != http.StatusBadRequest || invalid.Envelope.Code != 10001 {
		t.Fatalf("invalid login response: status=%d envelope=%+v", invalid.StatusCode, invalid.Envelope)
	}
	wrongPassword := postJSON(t, baseURL+"/api/v1/auth/login", "", `{
		"tenantCode":"demo","username":"cashier","password":"wrong-password"
	}`)
	if wrongPassword.StatusCode != http.StatusUnauthorized || wrongPassword.Envelope.Code != 10002 {
		t.Fatalf("wrong password response: status=%d envelope=%+v", wrongPassword.StatusCode, wrongPassword.Envelope)
	}

	login := postJSON(t, baseURL+"/api/v1/auth/login", "", `{
		"tenantCode":"demo","username":"cashier","password":"correct-horse-battery","deviceId":"pos-1"
	}`)
	if login.StatusCode != http.StatusOK || login.Envelope.Code != 0 {
		t.Fatalf("login response: status=%d envelope=%+v", login.StatusCode, login.Envelope)
	}
	var first tokenResponse
	if err = json.Unmarshal(login.Envelope.Data, &first); err != nil {
		t.Fatal(err)
	}

	refresh := postJSON(t, baseURL+"/api/v1/auth/refresh", "", fmt.Sprintf(
		`{"refreshToken":%q,"storeId":"client-controlled"}`, first.Tokens.RefreshToken,
	))
	if refresh.StatusCode != http.StatusOK || refresh.Envelope.Code != 0 {
		t.Fatalf("refresh response: status=%d envelope=%+v", refresh.StatusCode, refresh.Envelope)
	}
	var second tokenResponse
	if err = json.Unmarshal(refresh.Envelope.Data, &second); err != nil {
		t.Fatal(err)
	}
	claims, err := tokenManager.ParseAccessToken(second.Tokens.AccessToken, time.Now())
	if err != nil || claims.StoreID != "" {
		t.Fatalf("refresh accepted client store: claims=%#v err=%v", claims, err)
	}

	me := getJSON(t, baseURL+"/api/v1/me", second.Tokens.AccessToken)
	if me.StatusCode != http.StatusOK || me.Envelope.Code != 0 || !bytes.Contains(me.Envelope.Data, []byte(`"dataScope":"assigned_stores"`)) {
		t.Fatalf("me response: status=%d envelope=%+v data=%s", me.StatusCode, me.Envelope, me.Envelope.Data)
	}
	stores := getJSON(t, baseURL+"/api/v1/me/stores", second.Tokens.AccessToken)
	if stores.StatusCode != http.StatusOK || !bytes.Contains(stores.Envelope.Data, []byte(`"storeId":"store-1"`)) {
		t.Fatalf("stores response: status=%d data=%s", stores.StatusCode, stores.Envelope.Data)
	}
	permissions := getJSON(t, baseURL+"/api/v1/me/permissions", second.Tokens.AccessToken)
	if permissions.StatusCode != http.StatusOK || !bytes.Contains(permissions.Envelope.Data, []byte(`"order.read"`)) {
		t.Fatalf("permissions response: status=%d data=%s", permissions.StatusCode, permissions.Envelope.Data)
	}
	menus := getJSON(t, baseURL+"/api/v1/me/menus", second.Tokens.AccessToken)
	if menus.StatusCode != http.StatusOK || !bytes.Contains(menus.Envelope.Data, []byte(`"code":"workbench"`)) ||
		!bytes.Contains(menus.Envelope.Data, []byte(`"code":"orders"`)) {
		t.Fatalf("menus response: status=%d data=%s", menus.StatusCode, menus.Envelope.Data)
	}

	forbiddenStore := postJSON(t, baseURL+"/api/v1/auth/select-store", second.Tokens.AccessToken, `{"storeId":"foreign-store"}`)
	if forbiddenStore.StatusCode != http.StatusForbidden || forbiddenStore.Envelope.Code != 10003 {
		t.Fatalf("unauthorized store response: status=%d envelope=%+v", forbiddenStore.StatusCode, forbiddenStore.Envelope)
	}
	selectedStore := postJSON(t, baseURL+"/api/v1/auth/select-store", second.Tokens.AccessToken, `{"storeId":"store-1"}`)
	if selectedStore.StatusCode != http.StatusOK || selectedStore.Envelope.Code != 0 || bytes.Contains(selectedStore.Envelope.Data, []byte("refreshToken")) {
		t.Fatalf("select store response: status=%d data=%s", selectedStore.StatusCode, selectedStore.Envelope.Data)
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
		t.Fatalf("selected store claims=%#v response=%#v err=%v", selectedClaims, selected, err)
	}
	selectedMe := getJSON(t, baseURL+"/api/v1/me", selected.AccessToken)
	if selectedMe.StatusCode != http.StatusOK || !bytes.Contains(selectedMe.Envelope.Data, []byte(`"storeId":"store-1"`)) {
		t.Fatalf("selected-store me response: status=%d data=%s", selectedMe.StatusCode, selectedMe.Envelope.Data)
	}

	withoutBearer := postJSON(t, baseURL+"/api/v1/auth/logout", "", `{}`)
	if withoutBearer.StatusCode != http.StatusUnauthorized || withoutBearer.Envelope.Code != 10002 {
		t.Fatalf("missing bearer response: status=%d envelope=%+v", withoutBearer.StatusCode, withoutBearer.Envelope)
	}
	logout := postJSON(t, baseURL+"/api/v1/auth/logout", second.Tokens.AccessToken, `{}`)
	if logout.StatusCode != http.StatusOK || logout.Envelope.Code != 0 {
		t.Fatalf("logout response: status=%d envelope=%+v", logout.StatusCode, logout.Envelope)
	}
	reuse := postJSON(t, baseURL+"/api/v1/auth/logout", second.Tokens.AccessToken, `{}`)
	if reuse.StatusCode != http.StatusUnauthorized || reuse.Envelope.Code != 10002 {
		t.Fatalf("revoked access response: status=%d envelope=%+v", reuse.StatusCode, reuse.Envelope)
	}
}

type httpResult struct {
	StatusCode int
	Envelope   httpEnvelope
}

func getJSON(t *testing.T, url, token string) httpResult {
	t.Helper()
	return requestJSON(t, http.MethodGet, url, token, "")
}

func postJSON(t *testing.T, url, token, body string) httpResult {
	t.Helper()
	return requestJSON(t, http.MethodPost, url, token, body)
}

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
