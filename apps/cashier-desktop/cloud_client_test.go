package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"
)

// envelope 测试辅助：构造云端统一响应信封。
func envelope(data any) string {
	b, _ := json.Marshal(data)
	return fmt.Sprintf(`{"code":0,"message":"ok","data":%s,"requestId":"req-1"}`, b)
}

// TestLoginAndSelectStoreReplaceAccessToken 验证登录和选择门店后会替换为新的访问令牌。
func TestLoginAndSelectStoreReplaceAccessToken(t *testing.T) {
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/nova/pos/v1/auth/login":
			fmt.Fprint(w, envelope(map[string]any{"user": UserDTO{ID: "u1"}, "tokens": TokenPairDTO{AccessToken: "access-1", RefreshToken: "refresh-1"}}))
		case "/nova/pos/v1/auth/select-store":
			if r.Header.Get("Authorization") != "Bearer access-1" {
				t.Errorf("select auth=%q", r.Header.Get("Authorization"))
			}
			fmt.Fprint(w, envelope(map[string]string{"accessToken": "store-access", "storeId": "s1"}))
		case "/nova/pos/v1/me":
			if r.Header.Get("Authorization") != "Bearer store-access" {
				t.Errorf("me auth=%q", r.Header.Get("Authorization"))
			}
			fmt.Fprint(w, envelope(MeDTO{StoreID: "s1"}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	if err := c.Configure(srv.URL); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Login(context.Background(), LoginInput{Username: "u", Password: "p"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SelectStore(context.Background(), "s1"); err != nil {
		t.Fatal(err)
	}
	var me MeDTO
	if err := c.request(context.Background(), http.MethodGet, "/nova/pos/v1/me", nil, "", &me); err != nil {
		t.Fatal(err)
	}
	if me.StoreID != "s1" || !reflect.DeepEqual(seen, []string{"", "Bearer access-1", "Bearer store-access"}) {
		t.Fatalf("me=%+v authorization=%v", me, seen)
	}
}

// TestGetMeBeforeStoreSelectionUsesSessionToken 验证选择门店前查询当前用户使用的是会话令牌。
func TestGetMeBeforeStoreSelectionUsesSessionToken(t *testing.T) {
	var requests int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Method != http.MethodGet || r.URL.Path != "/nova/pos/v1/me" {
			t.Errorf("request=%s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer account-token" {
			t.Errorf("authorization=%q", got)
		}
		fmt.Fprint(w, envelope(MeDTO{TenantID: "tenant", UserID: "user", DataScope: "tenant"}))
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("account-token", "refresh")
	me, err := c.GetMe(context.Background())
	if err != nil || me.DataScope != "tenant" || me.StoreID != "" {
		t.Fatalf("me=%+v err=%v", me, err)
	}
	if requests != 1 {
		t.Fatalf("requests=%d", requests)
	}
}

// TestClearSessionIsPureLocalAndPreservesConfiguration 验证清空会话只清理本地凭证，并保留 API 配置。
func TestClearSessionIsPureLocalAndPreservesConfiguration(t *testing.T) {
	requests := 0
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { requests++ }))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("access", "refresh")
	c.mu.Lock()
	c.storeID = "store"
	c.user = UserDTO{ID: "user"}
	c.pendingCheckout = &pendingCheckout{fingerprint: "pending"}
	client, base := c.httpClient, c.baseURL
	c.mu.Unlock()
	c.ClearSession()
	if c.GetSession().Authenticated || c.GetSession().StoreID != "" || c.GetSession().User.ID != "" {
		t.Fatalf("session not cleared: %+v", c.GetSession())
	}
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.refreshToken != "" || c.pendingCheckout != nil {
		t.Fatal("sensitive local state not cleared")
	}
	if c.httpClient != client || c.baseURL != base {
		t.Fatal("configuration changed while clearing session")
	}
	if requests != 0 {
		t.Fatalf("ClearSession performed %d HTTP requests", requests)
	}
}

// TestRejectErrorEnvelopeAndNon2xx 验证非 2xx 或错误信封会被解析为接口错误。
func TestRejectErrorEnvelopeAndNon2xx(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{{"envelope", http.StatusUnauthorized, `{"code":10002,"message":"unauthenticated","data":null,"requestId":"trace"}`}, {"missing envelope", http.StatusBadGateway, `upstream failure`}} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(tc.status); fmt.Fprint(w, tc.body) }))
			defer srv.Close()
			c := NewCloudClient()
			_ = c.Configure(srv.URL)
			err := c.request(context.Background(), http.MethodGet, "/x", nil, "", nil)
			if err == nil || !strings.Contains(err.Error(), "HTTP") {
				t.Fatalf("expected informative error, got %v", err)
			}
		})
	}
}

// TestConfigureRejectsRemotePlaintextAndClearsSessionOnOriginChange 验证拒绝不安全的明文远程地址，且源地址变更时会清空会话。
func TestConfigureRejectsRemotePlaintextAndClearsSessionOnOriginChange(t *testing.T) {
	c := NewCloudClient()
	c.setTokens("access", "refresh")
	if err := c.Configure("http://example.com"); err == nil {
		t.Fatal("expected remote plaintext URL to be rejected")
	}
	if err := c.Configure("https://example.com"); err != nil {
		t.Fatal(err)
	}
	if c.GetSession().Authenticated {
		t.Fatal("origin change must clear the existing session")
	}
}

// TestCloudClientDoesNotFollowRedirects 验证云端客户端不会自动跟随重定向。
func TestCloudClientDoesNotFollowRedirects(t *testing.T) {
	var reachedTarget bool
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		reachedTarget = true
		fmt.Fprint(w, envelope(map[string]bool{"ok": true}))
	}))
	defer target.Close()
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL, http.StatusTemporaryRedirect)
	}))
	defer redirect.Close()
	c := NewCloudClient()
	if err := c.Configure(redirect.URL); err != nil {
		t.Fatal(err)
	}
	err := c.request(context.Background(), http.MethodPost, "/login", map[string]string{"password": "secret"}, "", nil)
	if err == nil || reachedTarget {
		t.Fatalf("expected redirect to be rejected, err=%v reachedTarget=%v", err, reachedTarget)
	}
}

// TestAdminUserMethodsUseSessionTokenAndContract 验证用户管理接口使用会话令牌，并符合约定路径。
func TestAdminUserMethodsUseSessionTokenAndContract(t *testing.T) {
	const userID = "01ARZ3NDEKTSV4RRFFQ69G5FAV"
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer admin-token" {
			t.Errorf("authorization=%q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		seen = append(seen, r.Method+" "+r.URL.RequestURI())
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/nova/pos/v1/admin/users":
			fmt.Fprint(w, envelope(AdminUserPageDTO{Items: []AdminUserDTO{}, Page: 2, PageSize: 12}))
		case r.Method == http.MethodPut && r.URL.Path == "/nova/pos/v1/admin/users/"+userID+"/roles":
			var body struct {
				RoleIDs []string `json:"roleIds"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if !reflect.DeepEqual(body.RoleIDs, []string{"role-1"}) {
				t.Errorf("roleIds=%v", body.RoleIDs)
			}
			fmt.Fprint(w, envelope(AdminUserDTO{ID: userID}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("admin-token", "refresh")
	if _, err := c.ListAdminUsers(context.Background(), ListAdminUsersInput{Keyword: " Lin ", Status: 1, Page: 2, PageSize: 12}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ReplaceAdminUserRoles(context.Background(), userID, []string{"role-1"}); err != nil {
		t.Fatal(err)
	}
	want := []string{"GET /nova/pos/v1/admin/users?keyword=Lin&page=2&pageSize=12&status=1", "PUT /nova/pos/v1/admin/users/" + userID + "/roles"}
	if !reflect.DeepEqual(seen, want) {
		t.Fatalf("requests=%v", seen)
	}
}

// TestAdminRoleMethodsUseSessionTokenAndContract 验证角色管理接口使用会话令牌，并符合约定路径。
func TestAdminRoleMethodsUseSessionTokenAndContract(t *testing.T) {
	const roleID = "01ARZ3NDEKTSV4RRFFQ69G5FAV"
	const userID = "01ARZ3NDEKTSV4RRFFQ69G5FB0"
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer admin-token" {
			t.Errorf("authorization=%q", got)
		}
		w.Header().Set("Content-Type", "application/json")
		seen = append(seen, r.Method+" "+r.URL.RequestURI())
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/nova/pos/v1/admin/roles":
			fmt.Fprint(w, envelope(AdminRolePageDTO{Items: []AdminRoleDetailDTO{}, Page: 2, PageSize: 12}))
		case r.Method == http.MethodPut && r.URL.Path == "/nova/pos/v1/admin/roles/"+roleID+"/permissions":
			var body struct {
				PermissionIDs []string `json:"permissionIds"`
				MenuIDs       []string `json:"menuIds"`
			}
			_ = json.NewDecoder(r.Body).Decode(&body)
			if !reflect.DeepEqual(body.PermissionIDs, []string{"perm-1"}) {
				t.Errorf("permissionIds=%v", body.PermissionIDs)
			}
			if !reflect.DeepEqual(body.MenuIDs, []string{"menu-1"}) {
				t.Errorf("menuIds=%v", body.MenuIDs)
			}
			fmt.Fprint(w, envelope(AdminRoleDetailDTO{AdminRoleDTO: AdminRoleDTO{ID: roleID}}))
		case r.Method == http.MethodDelete && r.URL.Path == "/nova/pos/v1/admin/roles/"+roleID+"/members/"+userID:
			fmt.Fprint(w, envelope(AdminRoleDetailDTO{AdminRoleDTO: AdminRoleDTO{ID: roleID}}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("admin-token", "refresh")
	if _, err := c.ListAdminRoles(context.Background(), ListAdminRolesInput{Keyword: " 收银 ", Status: 1, Page: 2, PageSize: 12}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ReplaceAdminRolePermissions(context.Background(), roleID, []string{"perm-1"}, []string{"menu-1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.RemoveAdminRoleMember(context.Background(), roleID, userID); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"GET /nova/pos/v1/admin/roles?keyword=%E6%94%B6%E9%93%B6&page=2&pageSize=12&status=1",
		"PUT /nova/pos/v1/admin/roles/" + roleID + "/permissions",
		"DELETE /nova/pos/v1/admin/roles/" + roleID + "/members/" + userID,
	}
	if !reflect.DeepEqual(seen, want) {
		t.Fatalf("requests=%v", seen)
	}
}

// TestPlatformAdminRoleMethodsUseTenantScopedRoutes 验证平台管理员的角色管理会走到租户作用域路径。
func TestPlatformAdminRoleMethodsUseTenantScopedRoutes(t *testing.T) {
	const tenantID = "01ARZ3NDEKTSV4RRFFQ69G5FAV"
	const roleID = "01ARZ3NDEKTSV4RRFFQ69G5FB1"
	const userID = "01ARZ3NDEKTSV4RRFFQ69G5FB0"
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer platform-access" && r.URL.Path != "/nova/pos/v1/auth/login" && r.URL.Path != "/nova/pos/v1/platform/auth/login" {
			t.Errorf("authorization=%q path=%s", got, r.URL.Path)
		}
		w.Header().Set("Content-Type", "application/json")
		seen = append(seen, r.Method+" "+r.URL.RequestURI())
		switch {
		case r.URL.Path == "/nova/pos/v1/auth/login":
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, `{"code":10002,"message":"请先登录","data":null,"requestId":"t"}`)
		case r.URL.Path == "/nova/pos/v1/platform/auth/login":
			fmt.Fprint(w, envelope(map[string]any{"admin": UserDTO{ID: "pa1", Username: "admin"}, "tokens": TokenPairDTO{AccessToken: "platform-access", RefreshToken: "pr"}}))
		case r.URL.Path == "/nova/pos/v1/platform/tenants" && r.URL.Query().Get("status") == "1":
			fmt.Fprint(w, envelope(TenantPageDTO{Items: []TenantDTO{
				{ID: tenantID, Code: "demo", Name: "演示餐厅", Status: 1},
				{ID: "01ARZ3NDEKTSV4RRFFQ69G5FB2", Code: "other", Name: "另一家", Status: 1},
			}, Page: 1, PageSize: 100, Total: 2}))
		case r.URL.Path == "/nova/pos/v1/platform/tenants/"+tenantID:
			fmt.Fprint(w, envelope(TenantDTO{ID: tenantID, Code: "demo", Name: "演示餐厅", Status: 1}))
		case r.Method == http.MethodGet && r.URL.Path == "/nova/pos/v1/platform/tenants/"+tenantID+"/roles":
			fmt.Fprint(w, envelope(AdminRolePageDTO{Items: []AdminRoleDetailDTO{}, Page: 2, PageSize: 12}))
		case r.Method == http.MethodPut && r.URL.Path == "/nova/pos/v1/platform/tenants/"+tenantID+"/roles/"+roleID+"/permissions":
			fmt.Fprint(w, envelope(AdminRoleDetailDTO{AdminRoleDTO: AdminRoleDTO{ID: roleID}}))
		case r.Method == http.MethodDelete && r.URL.Path == "/nova/pos/v1/platform/tenants/"+tenantID+"/roles/"+roleID+"/members/"+userID:
			fmt.Fprint(w, envelope(AdminRoleDetailDTO{AdminRoleDTO: AdminRoleDTO{ID: roleID}}))
		case r.Method == http.MethodGet && r.URL.Path == "/nova/pos/v1/platform/tenants/"+tenantID+"/role-options/permissions":
			fmt.Fprint(w, envelope(AdminPermissionTreeDTO{Modules: []AdminPermissionModuleDTO{}, Menus: []AdminMenuDTO{}}))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.RequestURI())
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	if _, err := c.Login(context.Background(), LoginInput{Username: "admin", Password: "secret"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ListAdminRoles(context.Background(), ListAdminRolesInput{Page: 1, PageSize: 12}); err == nil || !strings.Contains(err.Error(), "请先选择要管理的租户") {
		t.Fatalf("unselected tenant err=%v", err)
	}
	if _, err := c.SelectTenant(context.Background(), tenantID); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ListAdminRoles(context.Background(), ListAdminRolesInput{Keyword: " 收银 ", Status: 1, Page: 2, PageSize: 12}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ReplaceAdminRolePermissions(context.Background(), roleID, []string{"perm-1"}, []string{"menu-1"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.RemoveAdminRoleMember(context.Background(), roleID, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := c.GetAdminPermissionTree(context.Background()); err != nil {
		t.Fatal(err)
	}
	want := []string{
		"POST /nova/pos/v1/auth/login",
		"POST /nova/pos/v1/platform/auth/login",
		"GET /nova/pos/v1/platform/tenants?page=1&pageSize=100&status=1",
		"GET /nova/pos/v1/platform/tenants/" + tenantID,
		"GET /nova/pos/v1/platform/tenants/" + tenantID + "/roles?keyword=%E6%94%B6%E9%93%B6&page=2&pageSize=12&status=1",
		"PUT /nova/pos/v1/platform/tenants/" + tenantID + "/roles/" + roleID + "/permissions",
		"DELETE /nova/pos/v1/platform/tenants/" + tenantID + "/roles/" + roleID + "/members/" + userID,
		"GET /nova/pos/v1/platform/tenants/" + tenantID + "/role-options/permissions",
	}
	if !reflect.DeepEqual(seen, want) {
		t.Fatalf("requests=%v want=%v", seen, want)
	}
}

// TestCheckoutQuickSaleSequenceAndIdempotencyHeaders 验证快餐结账的请求顺序和幂等头。
func TestCheckoutQuickSaleSequenceAndIdempotencyHeaders(t *testing.T) {
	var methodsPaths []string
	var orderKey, paymentKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Header.Get("Authorization") != "Bearer selected-token" {
			t.Errorf("authorization=%q", r.Header.Get("Authorization"))
		}
		methodsPaths = append(methodsPaths, r.Method+" "+r.URL.Path)
		switch r.URL.Path {
		case "/nova/pos/v1/stores/s1/orders":
			orderKey = r.Header.Get("Idempotency-Key")
			fmt.Fprint(w, envelope(OrderCreateDTO{Order: OrderDTO{ID: "o1", TotalAmount: 525, Status: "draft"}}))
		case "/nova/pos/v1/stores/s1/orders/o1/status":
			fmt.Fprint(w, envelope(TransitionDTO{OrderID: "o1", ToStatus: "confirmed"}))
		case "/nova/pos/v1/stores/s1/orders/o1/payments/cash":
			paymentKey = r.Header.Get("Idempotency-Key")
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["amount"] != float64(525) {
				t.Errorf("payment amount=%v", body["amount"])
			}
			fmt.Fprint(w, envelope(PaymentResultDTO{Payment: PaymentDTO{ID: "p1", Amount: 525, ReceivedAmount: 600, ChangeAmount: 75}}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("selected-token", "refresh")
	c.mu.Lock()
	c.storeID = "s1"
	c.mu.Unlock()
	out, err := c.CheckoutQuickSale(context.Background(), QuickSaleInput{PublicationID: "pub1", Items: []QuickSaleItem{{SKUID: "sku1", Quantity: 1}}, ShiftID: "shift1", ExpectedAmount: 525, ReceivedAmount: 600})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"POST /nova/pos/v1/stores/s1/orders", "PATCH /nova/pos/v1/stores/s1/orders/o1/status", "POST /nova/pos/v1/stores/s1/orders/o1/payments/cash"}
	if !reflect.DeepEqual(methodsPaths, want) {
		t.Fatalf("sequence=%v", methodsPaths)
	}
	if orderKey == "" || paymentKey == "" || orderKey == paymentKey || out.IdempotencyKey != paymentKey {
		t.Fatalf("expected distinct non-empty operation keys, order=%q payment=%q result=%q", orderKey, paymentKey, out.IdempotencyKey)
	}
	if out.Payment.ChangeAmount != 75 || out.Order.Status != "confirmed" {
		t.Fatalf("result=%+v", out)
	}
}

// TestSubmitTableOrderUsesOneCheckoutRequest 验证提交桌台订单只会发出一次结账请求。
func TestSubmitTableOrderUsesOneCheckoutRequest(t *testing.T) {
	var methods []string
	var created map[string]any
	var key string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		methods = append(methods, r.Method+" "+r.URL.Path)
		key = r.Header.Get("Idempotency-Key")
		_ = json.NewDecoder(r.Body).Decode(&created)
		fmt.Fprint(w, envelope(QuickSaleResultDTO{Order: OrderDTO{ID: "o1", TotalAmount: 1800, Status: "completed"}, Payment: PaymentDTO{ID: "p1", Amount: 1800, ReceivedAmount: 2000, ChangeAmount: 200}}))
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("selected-token", "refresh")
	c.mu.Lock()
	c.storeID = "s1"
	c.mu.Unlock()
	input := TableSaleInput{OrderType: "takeaway", SessionID: "sess-1", PublicationID: "pub1", Items: []QuickSaleItem{{SKUID: "sku1", Quantity: 1}}, GuestCount: 1, ExpectedAmount: 1800, ShiftID: "shift1", ReceivedAmount: 2000, Pay: true}
	out, err := c.SubmitTableOrder(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}
	if created["orderType"] != "takeaway" || created["sessionId"] != "sess-1" || created["pay"] != true {
		t.Fatalf("结账请求=%v", created)
	}
	if !reflect.DeepEqual(methods, []string{"POST /nova/pos/v1/stores/s1/orders/checkout"}) || key == "" || out.IdempotencyKey != key {
		t.Fatalf("sequence=%v key=%q result=%q", methods, key, out.IdempotencyKey)
	}
	if out.Order.Status != "completed" || out.Payment.ChangeAmount != 200 {
		t.Fatalf("result=%+v", out)
	}
}

// TestSubmitTableOrderReplaysTheSameKeyAfterInternalError 验证桌台结账在内部错误后会使用同一幂等键重试。
func TestSubmitTableOrderReplaysTheSameKeyAfterInternalError(t *testing.T) {
	var keys []string
	calls := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		keys = append(keys, r.Header.Get("Idempotency-Key"))
		calls++
		if calls == 1 {
			w.WriteHeader(http.StatusInternalServerError)
			fmt.Fprint(w, `{"code":10500,"message":"系统暂时不可用","data":null,"requestId":"req-failed"}`)
			return
		}
		fmt.Fprint(w, envelope(QuickSaleResultDTO{Order: OrderDTO{ID: "o1", TotalAmount: 1800, Status: "completed"}, Payment: PaymentDTO{ID: "p1", Amount: 1800, ReceivedAmount: 2000, ChangeAmount: 200}}))
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("selected-token", "refresh")
	c.mu.Lock()
	c.storeID = "s1"
	c.mu.Unlock()
	input := TableSaleInput{OrderType: "dine_in", SessionID: "sess-1", PublicationID: "pub1", Items: []QuickSaleItem{{SKUID: "sku1", Quantity: 1}}, GuestCount: 1, ExpectedAmount: 1800, ShiftID: "shift1", ReceivedAmount: 2000, Pay: true}
	out, err := c.SubmitTableOrder(context.Background(), input)
	if err != nil {
		t.Fatal(err)
	}
	if calls != 2 || keys[0] == "" || keys[0] != keys[1] || out.IdempotencyKey != keys[0] || out.Payment.ID != "p1" {
		t.Fatalf("calls=%d keys=%v result=%+v", calls, keys, out)
	}
}

// TestCheckoutRetryReusesPaymentKeyWithoutCreatingAnotherOrder 验证结账重试会复用支付幂等键，而不会再创建新订单。
func TestCheckoutRetryReusesPaymentKeyWithoutCreatingAnotherOrder(t *testing.T) {
	var orderCalls, transitionCalls, paymentCalls int
	var firstPaymentKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/nova/pos/v1/stores/s1/orders":
			orderCalls++
			fmt.Fprint(w, envelope(OrderCreateDTO{Order: OrderDTO{ID: "o1", TotalAmount: 525, Status: "draft"}}))
		case "/nova/pos/v1/stores/s1/orders/o1/status":
			transitionCalls++
			fmt.Fprint(w, envelope(TransitionDTO{OrderID: "o1", ToStatus: "confirmed"}))
		case "/nova/pos/v1/stores/s1/orders/o1/payments/cash":
			paymentCalls++
			if firstPaymentKey == "" {
				firstPaymentKey = r.Header.Get("Idempotency-Key")
				w.WriteHeader(http.StatusBadGateway)
				fmt.Fprint(w, `{"code":10500,"message":"ambiguous upstream failure","data":null,"requestId":"req-failed"}`)
				return
			}
			if got := r.Header.Get("Idempotency-Key"); got != firstPaymentKey {
				t.Errorf("payment retry key=%q, want %q", got, firstPaymentKey)
			}
			fmt.Fprint(w, envelope(PaymentResultDTO{Payment: PaymentDTO{ID: "p1", Amount: 525, ReceivedAmount: 600, ChangeAmount: 75}}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("selected-token", "refresh")
	c.mu.Lock()
	c.storeID = "s1"
	c.mu.Unlock()
	input := QuickSaleInput{PublicationID: "pub1", Items: []QuickSaleItem{{SKUID: "sku1", Quantity: 1}}, ShiftID: "shift1", ExpectedAmount: 525, ReceivedAmount: 600}
	if _, err := c.CheckoutQuickSale(context.Background(), input); err == nil {
		t.Fatal("expected first payment result to be ambiguous")
	}
	if _, err := c.CheckoutQuickSale(context.Background(), input); err != nil {
		t.Fatal(err)
	}
	if orderCalls != 1 || transitionCalls != 1 || paymentCalls != 2 {
		t.Fatalf("calls order=%d transition=%d payment=%d", orderCalls, transitionCalls, paymentCalls)
	}
}

// TestQuoteOrderSendsSelectionsWithoutClientTotal 验证试算请求带上规格加料和套餐，且不提交成交价。
func TestQuoteOrderSendsSelectionsWithoutClientTotal(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/nova/pos/v1/stores/s1/orders/quote" || r.Method != http.MethodPost {
			t.Errorf("path=%s %s", r.Method, r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		fmt.Fprint(w, envelope(QuoteOrderDTO{Lines: []QuoteLineDTO{{SKUID: "sku1", TotalAmount: 2600, SelectionSummary: "大杯 · 珍珠×2 · 可乐"}}, SubtotalAmount: 2400, ServiceChargeAmount: 240, RoundingAmount: -40, TotalAmount: 2600}))
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("selected-token", "refresh")
	c.mu.Lock()
	c.storeID = "s1"
	c.mu.Unlock()
	out, err := c.QuoteOrder(context.Background(), QuoteOrderInput{OrderType: "dine_in", PublicationID: "pub1", Items: []QuickSaleItem{{SKUID: "sku1", Quantity: 1, Modifiers: []SaleModifierSelection{{GroupID: "mg", ModifierID: "mod", Quantity: 2}}, Combo: []SaleComboSelection{{GroupID: "cg", OptionID: "opt", Quantity: 1}}}}})
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(body)
	if strings.Contains(string(encoded), "totalAmount") || strings.Contains(string(encoded), "unitPrice") || strings.Contains(string(encoded), "expectedAmount") {
		t.Fatalf("试算请求不应包含金额：%s", encoded)
	}
	items, _ := body["items"].([]any)
	if len(items) != 1 || out.TotalAmount != 2600 || out.ServiceChargeAmount != 240 || out.Lines[0].SelectionSummary == "" {
		t.Fatalf("body=%v result=%+v", body, out)
	}
}

// TestCheckoutQuickSalePaysServerTotalIgnoringClientExpected 验证快餐收款金额使用服务端成交价，而不是客户端预计金额。
func TestCheckoutQuickSalePaysServerTotalIgnoringClientExpected(t *testing.T) {
	var paid int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/nova/pos/v1/stores/s1/orders":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			items, _ := body["items"].([]any)
			item, _ := items[0].(map[string]any)
			if _, ok := item["modifiers"]; !ok {
				t.Errorf("下单明细缺少加料：%v", body)
			}
			fmt.Fprint(w, envelope(OrderCreateDTO{Order: OrderDTO{ID: "o1", TotalAmount: 2600, Status: "draft"}}))
		case "/nova/pos/v1/stores/s1/orders/o1/status":
			fmt.Fprint(w, envelope(TransitionDTO{OrderID: "o1", ToStatus: "confirmed"}))
		case "/nova/pos/v1/stores/s1/orders/o1/payments/cash":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			paid = int64(body["amount"].(float64))
			fmt.Fprint(w, envelope(PaymentResultDTO{Payment: PaymentDTO{ID: "p1", Amount: paid, ReceivedAmount: 3000, ChangeAmount: 400}}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("selected-token", "refresh")
	c.mu.Lock()
	c.storeID = "s1"
	c.mu.Unlock()
	out, err := c.CheckoutQuickSale(context.Background(), QuickSaleInput{PublicationID: "pub1", Items: []QuickSaleItem{{SKUID: "sku1", Quantity: 1, Modifiers: []SaleModifierSelection{{GroupID: "mg", ModifierID: "mod", Quantity: 1}}}}, ShiftID: "shift1", ExpectedAmount: 100, ReceivedAmount: 3000})
	if err != nil {
		t.Fatal(err)
	}
	if paid != 2600 || out.Payment.Amount != 2600 {
		t.Fatalf("paid=%d result=%+v", paid, out)
	}
}

// TestCheckoutQuickSaleKeepsOrderWhenTenderIsShort 验证实收不足时保留已创建订单，修正实收后不再新建订单。
func TestCheckoutQuickSaleKeepsOrderWhenTenderIsShort(t *testing.T) {
	var orderCalls, paymentCalls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/nova/pos/v1/stores/s1/orders":
			orderCalls++
			fmt.Fprint(w, envelope(OrderCreateDTO{Order: OrderDTO{ID: "o1", TotalAmount: 2600, Status: "draft"}}))
		case "/nova/pos/v1/stores/s1/orders/o1/status":
			fmt.Fprint(w, envelope(TransitionDTO{OrderID: "o1", ToStatus: "confirmed"}))
		case "/nova/pos/v1/stores/s1/orders/o1/payments/cash":
			paymentCalls++
			fmt.Fprint(w, envelope(PaymentResultDTO{Payment: PaymentDTO{ID: "p1", Amount: 2600, ReceivedAmount: 2600}}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("selected-token", "refresh")
	c.mu.Lock()
	c.storeID = "s1"
	c.mu.Unlock()
	input := QuickSaleInput{PublicationID: "pub1", Items: []QuickSaleItem{{SKUID: "sku1", Quantity: 1}}, ShiftID: "shift1", ExpectedAmount: 100, ReceivedAmount: 100}
	if _, err := c.CheckoutQuickSale(context.Background(), input); err == nil || !strings.Contains(err.Error(), "成交价") {
		t.Fatalf("实收不足应拒绝：%v", err)
	}
	input.ReceivedAmount = 2600
	if _, err := c.CheckoutQuickSale(context.Background(), input); err != nil {
		t.Fatal(err)
	}
	if orderCalls != 1 || paymentCalls != 1 {
		t.Fatalf("order=%d payment=%d", orderCalls, paymentCalls)
	}
}

// TestCheckoutQuickSaleRejectsWhenShiftMissing 验证未开班时快餐收款不会向云端下单。
func TestCheckoutQuickSaleRejectsWhenShiftMissing(t *testing.T) {
	called := false
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		http.NotFound(w, r)
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("selected-token", "refresh")
	c.mu.Lock()
	c.storeID = "s1"
	c.mu.Unlock()
	_, err := c.CheckoutQuickSale(context.Background(), QuickSaleInput{PublicationID: "pub1", Items: []QuickSaleItem{{SKUID: "sku1", Quantity: 1}}, ReceivedAmount: 100})
	if err == nil || called {
		t.Fatalf("err=%v called=%v", err, called)
	}
}

// TestLoginFallsBackToPlatformWhenTenantUnauthorized 验证租户登录返回未授权时会回退到平台登录。
func TestLoginFallsBackToPlatformWhenTenantUnauthorized(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/nova/pos/v1/auth/login":
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, `{"code":10002,"message":"请先登录","data":null,"requestId":"t"}`)
		case "/nova/pos/v1/platform/auth/login":
			var body LoginInput
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body.Username != "admin" || r.Header.Get("Authorization") != "" {
				t.Errorf("platform login username=%q auth=%q", body.Username, r.Header.Get("Authorization"))
			}
			fmt.Fprint(w, envelope(map[string]any{
				"admin":  UserDTO{ID: "pa1", Username: "admin", DisplayName: "平台超级管理员"},
				"tokens": TokenPairDTO{AccessToken: "platform-access", RefreshToken: "platform-refresh"},
			}))
		case "/nova/pos/v1/platform/tenants":
			fmt.Fprint(w, envelope(TenantPageDTO{Items: []TenantDTO{}, Page: 1, PageSize: 100, Total: 0}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	session, err := c.Login(context.Background(), LoginInput{Username: "admin", Password: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	if session.Kind != string(sessionKindPlatform) || !session.Authenticated || session.User.Username != "admin" || session.User.TenantID != "" || session.TenantID != "" {
		t.Fatalf("session=%+v", session)
	}
	if !reflect.DeepEqual(paths, []string{"POST /nova/pos/v1/auth/login", "POST /nova/pos/v1/platform/auth/login", "GET /nova/pos/v1/platform/tenants"}) {
		t.Fatalf("paths=%v", paths)
	}
	got := c.GetSession()
	if got.Kind != string(sessionKindPlatform) || got.TenantID != "" {
		t.Fatalf("stored session=%+v", got)
	}
}

// TestLoginDoesNotFallBackWhenTenantLoginFailsForOtherReasons 验证租户登录因其他原因失败时不会回退到平台登录。
func TestLoginDoesNotFallBackWhenTenantLoginFailsForOtherReasons(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		w.WriteHeader(http.StatusBadGateway)
		fmt.Fprint(w, `{"code":10001,"message":"upstream","data":null,"requestId":"t"}`)
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	if _, err := c.Login(context.Background(), LoginInput{Username: "admin", Password: "secret"}); err == nil {
		t.Fatal("expected tenant login failure to be returned")
	}
	if !reflect.DeepEqual(paths, []string{"/nova/pos/v1/auth/login"}) {
		t.Fatalf("paths=%v", paths)
	}
}

// TestLoginSucceedsOnTenantWithoutCallingPlatform 验证租户登录成功时不会再请求平台登录。
func TestLoginSucceedsOnTenantWithoutCallingPlatform(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		fmt.Fprint(w, envelope(map[string]any{"user": UserDTO{ID: "u1", TenantID: "t1", Username: "10001"}, "tokens": TokenPairDTO{AccessToken: "tenant-access", RefreshToken: "r"}}))
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	session, err := c.Login(context.Background(), LoginInput{Username: "10001", Password: "secret"})
	if err != nil || session.Kind != string(sessionKindTenant) || session.User.Username != "10001" {
		t.Fatalf("session=%+v err=%v", session, err)
	}
	if !reflect.DeepEqual(paths, []string{"/nova/pos/v1/auth/login"}) {
		t.Fatalf("paths=%v", paths)
	}
}

// TestPlatformSessionUsesPlatformAPIsAndRejectsTenantRoutes 验证平台会话只走平台接口，并拒绝租户前台路径。
func TestPlatformSessionUsesPlatformAPIsAndRejectsTenantRoutes(t *testing.T) {
	const tenantID = "01ARZ3NDEKTSV4RRFFQ69G5FAV"
	const userID = "01ARZ3NDEKTSV4RRFFQ69G5FB0"
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer platform-access" && r.URL.Path != "/nova/pos/v1/platform/auth/login" && r.URL.Path != "/nova/pos/v1/auth/login" {
			t.Errorf("authorization=%q path=%s", got, r.URL.Path)
		}
		paths = append(paths, r.Method+" "+r.URL.RequestURI())
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/nova/pos/v1/auth/login":
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, `{"code":10002,"message":"请先登录","data":null,"requestId":"t"}`)
		case r.URL.Path == "/nova/pos/v1/platform/auth/login":
			fmt.Fprint(w, envelope(map[string]any{"admin": UserDTO{ID: "pa1", Username: "admin"}, "tokens": TokenPairDTO{AccessToken: "platform-access", RefreshToken: "pr"}}))
		case r.URL.Path == "/nova/pos/v1/platform/me":
			fmt.Fprint(w, envelope(map[string]string{"id": "pa1", "username": "admin", "displayName": "平台超级管理员"}))
		case r.URL.Path == "/nova/pos/v1/platform/me/menus":
			fmt.Fprint(w, envelope(map[string]any{"menus": []AuthMenuNode{
				{Code: "menu.restaurants", Name: "餐厅", Route: "restaurants", Type: "page"},
				{Code: "menu.menus", Name: "菜单", Route: "menus", Type: "page"},
			}}))
		case r.URL.Path == "/nova/pos/v1/platform/tenants":
			fmt.Fprint(w, envelope(TenantPageDTO{Items: []TenantDTO{{ID: tenantID, Code: "demo", Name: "演示餐厅", Status: 1}}, Page: 1, PageSize: 100, Total: 1}))
		case r.URL.Path == "/nova/pos/v1/platform/tenants/"+tenantID:
			fmt.Fprint(w, envelope(TenantDTO{ID: tenantID, Code: "demo", Name: "演示餐厅", Status: 1}))
		case r.Method == http.MethodGet && r.URL.Path == "/nova/pos/v1/platform/tenants/"+tenantID+"/users":
			fmt.Fprint(w, envelope(AdminUserPageDTO{Items: []AdminUserDTO{}, Page: 1, PageSize: 12}))
		case r.Method == http.MethodPost && r.URL.Path == "/nova/pos/v1/platform/tenants/"+tenantID+"/users":
			fmt.Fprint(w, envelope(AdminUserDTO{ID: userID, Username: "10002"}))
		case r.URL.Path == "/nova/pos/v1/platform/auth/logout":
			fmt.Fprint(w, envelope(map[string]bool{"loggedOut": true}))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.RequestURI())
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	session, err := c.Login(context.Background(), LoginInput{Username: "admin", Password: "secret"})
	if err != nil || session.TenantID != tenantID || session.Kind != string(sessionKindPlatform) {
		t.Fatalf("login session=%+v err=%v", session, err)
	}
	me, err := c.GetMe(context.Background())
	if err != nil || me.DataScope != "platform" || me.Username != "admin" || me.TenantID != tenantID {
		t.Fatalf("me=%+v err=%v", me, err)
	}
	grants, err := c.GetPermissions(context.Background())
	if err != nil || !reflect.DeepEqual(grants, platformAdminPermissions) {
		t.Fatalf("permissions=%v err=%v", grants, err)
	}
	menus, err := c.GetMyMenus(context.Background())
	if err != nil || len(menus) != 2 || menus[0].Route != "restaurants" || menus[1].Route != "menus" {
		t.Fatalf("menus=%v err=%v", menus, err)
	}
	stores, err := c.ListStores(context.Background())
	if err != nil || stores == nil || len(stores) != 0 {
		t.Fatalf("stores=%v err=%v", stores, err)
	}
	if _, err = c.SelectStore(context.Background(), "s1"); err == nil || !strings.Contains(err.Error(), "不能进入收银台") {
		t.Fatalf("select store err=%v", err)
	}
	if _, err = c.ListAdminUsers(context.Background(), ListAdminUsersInput{Page: 1, PageSize: 12}); err != nil {
		t.Fatalf("users after auto-selected tenant err=%v", err)
	}
	tenants, err := c.ListTenants(context.Background(), ListTenantsInput{})
	if err != nil || len(tenants.Items) != 1 || tenants.Items[0].Code != "demo" {
		t.Fatalf("tenants=%+v err=%v", tenants, err)
	}
	session, err = c.SelectTenant(context.Background(), tenantID)
	if err != nil || session.TenantID != tenantID || session.Kind != string(sessionKindPlatform) {
		t.Fatalf("select tenant session=%+v err=%v", session, err)
	}
	if me, err = c.GetMe(context.Background()); err != nil || me.TenantID != tenantID {
		t.Fatalf("me after tenant=%+v err=%v", me, err)
	}
	if _, err = c.ListAdminUsers(context.Background(), ListAdminUsersInput{Page: 1, PageSize: 12}); err != nil {
		t.Fatal(err)
	}
	if _, err = c.CreateAdminUser(context.Background(), CreateAdminUserInput{Username: "10002", DisplayName: "收银员", Password: "correct-horse"}); err != nil {
		t.Fatal(err)
	}
	if err = c.Logout(context.Background()); err != nil {
		t.Fatal(err)
	}
	if c.GetSession().Authenticated || c.GetSession().Kind != "" {
		t.Fatalf("session not cleared: %+v", c.GetSession())
	}
	wantSuffix := []string{
		"POST /nova/pos/v1/auth/login",
		"POST /nova/pos/v1/platform/auth/login",
		"GET /nova/pos/v1/platform/tenants?page=1&pageSize=100&status=1",
		"GET /nova/pos/v1/platform/tenants/" + tenantID,
		"GET /nova/pos/v1/platform/me",
		"GET /nova/pos/v1/platform/me/menus",
		"GET /nova/pos/v1/platform/tenants/" + tenantID + "/users?page=1&pageSize=12",
		"GET /nova/pos/v1/platform/tenants?page=1&pageSize=100",
		"GET /nova/pos/v1/platform/tenants/" + tenantID,
		"GET /nova/pos/v1/platform/me",
		"GET /nova/pos/v1/platform/tenants/" + tenantID + "/users?page=1&pageSize=12",
		"POST /nova/pos/v1/platform/tenants/" + tenantID + "/users",
		"POST /nova/pos/v1/platform/auth/logout",
	}
	if !reflect.DeepEqual(paths, wantSuffix) {
		t.Fatalf("paths=%v", paths)
	}
}

// TestPlatformLoginDoesNotAutoSelectWhenMultipleTenants 验证存在多个租户时平台登录不会自动选择租户。
func TestPlatformLoginDoesNotAutoSelectWhenMultipleTenants(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/nova/pos/v1/auth/login":
			w.WriteHeader(http.StatusUnauthorized)
			fmt.Fprint(w, `{"code":10002,"message":"请先登录","data":null,"requestId":"t"}`)
		case "/nova/pos/v1/platform/auth/login":
			fmt.Fprint(w, envelope(map[string]any{"admin": UserDTO{ID: "pa1", Username: "admin"}, "tokens": TokenPairDTO{AccessToken: "platform-access", RefreshToken: "pr"}}))
		case "/nova/pos/v1/platform/tenants":
			fmt.Fprint(w, envelope(TenantPageDTO{Items: []TenantDTO{
				{ID: "t1", Code: "a", Name: "餐厅A", Status: 1},
				{ID: "t2", Code: "b", Name: "餐厅B", Status: 1},
			}, Page: 1, PageSize: 100, Total: 2}))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.RequestURI())
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	session, err := c.Login(context.Background(), LoginInput{Username: "admin", Password: "secret"})
	if err != nil || session.Kind != string(sessionKindPlatform) || session.TenantID != "" {
		t.Fatalf("session=%+v err=%v", session, err)
	}
	if _, err = c.ListAdminUsers(context.Background(), ListAdminUsersInput{Page: 1, PageSize: 12}); err == nil || !strings.Contains(err.Error(), "请先选择要管理的租户") {
		t.Fatalf("users without tenant err=%v", err)
	}
}

// TestTenantSessionCannotCallPlatformTenantAPIs 验证租户会话不能调用平台租户管理接口。
func TestTenantSessionCannotCallPlatformTenantAPIs(t *testing.T) {
	var requests int
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { requests++ }))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("tenant-access", "refresh")
	c.mu.Lock()
	c.kind = sessionKindTenant
	c.mu.Unlock()
	if _, err := c.ListTenants(context.Background(), ListTenantsInput{}); err == nil || !strings.Contains(err.Error(), "只有平台管理员") {
		t.Fatalf("err=%v", err)
	}
	if requests != 0 {
		t.Fatalf("tenant session issued %d platform HTTP requests", requests)
	}
}

// TestLoadCashierDataAllowsMissingPublishedMenu 验证加载收银台数据时允许尚未发布菜单。
func TestLoadCashierDataAllowsMissingPublishedMenu(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/nova/pos/v1/me":
			fmt.Fprint(w, envelope(MeDTO{TenantID: "t1", UserID: "u1", StoreID: "s1", DataScope: "assigned_stores"}))
		case "/nova/pos/v1/me/permissions":
			fmt.Fprint(w, envelope(PermissionsDTO{Permissions: []string{"catalog.read", "shift.read"}}))
		case "/nova/pos/v1/stores/s1/menu/published/latest":
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"code":10004,"message":"资源不存在","data":null,"requestId":"t"}`)
		case "/nova/pos/v1/stores/s1/cash-drawers":
			fmt.Fprint(w, envelope(map[string]any{"items": []CashDrawerDTO{}}))
		case "/nova/pos/v1/stores/s1/shifts/current":
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"code":10004,"message":"当前没有开放班次","data":null,"requestId":"t"}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("tenant-access", "refresh")
	c.mu.Lock()
	c.kind = sessionKindTenant
	c.storeID = "s1"
	c.mu.Unlock()
	data, err := c.LoadCashierData(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if data.Menu.ID != "" || data.Menu.StoreID != "s1" || data.CashDrawers == nil || data.CurrentShift != nil {
		t.Fatalf("data=%+v", data)
	}
}

// TestLoadCashierDataRestoresCurrentOpenShift 验证加载收银台数据会恢复当前开放班次。
func TestLoadCashierDataRestoresCurrentOpenShift(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/nova/pos/v1/me":
			fmt.Fprint(w, envelope(MeDTO{TenantID: "t1", UserID: "u1", StoreID: "s1", DataScope: "assigned_stores"}))
		case "/nova/pos/v1/me/permissions":
			fmt.Fprint(w, envelope(PermissionsDTO{Permissions: []string{"catalog.read", "shift.read", "shift.open"}}))
		case "/nova/pos/v1/stores/s1/menu/published/latest":
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"code":10004,"message":"资源不存在","data":null,"requestId":"t"}`)
		case "/nova/pos/v1/stores/s1/cash-drawers":
			fmt.Fprint(w, envelope(map[string]any{"items": []CashDrawerDTO{}}))
		case "/nova/pos/v1/stores/s1/shifts/current":
			fmt.Fprint(w, envelope(ShiftDTO{ID: "shift-1", StoreID: "s1", DrawerID: "drawer-1", ShiftNo: "S-1", Status: "open", OpeningFloatAmount: 1000}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("tenant-access", "refresh")
	c.mu.Lock()
	c.kind = sessionKindTenant
	c.storeID = "s1"
	c.mu.Unlock()
	data, err := c.LoadCashierData(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if data.CurrentShift == nil || data.CurrentShift.ID != "shift-1" || data.CurrentShift.ShiftNo != "S-1" {
		t.Fatalf("应恢复当前开放班次：%+v", data.CurrentShift)
	}
}

// TestRestaurantAPIsUseExplicitTenantWithoutSelection 验证餐厅接口使用显式租户 ID，而不依赖已选租户。
func TestRestaurantAPIsUseExplicitTenantWithoutSelection(t *testing.T) {
	const tenantID = "01ARZ3NDEKTSV4RRFFQ69G5FAV"
	const storeID = "01ARZ3NDEKTSV4RRFFQ69G5FB1"
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Authorization"); got != "Bearer platform-access" {
			t.Errorf("authorization=%q path=%s", got, r.URL.Path)
		}
		paths = append(paths, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/nova/pos/v1/platform/tenants":
			fmt.Fprint(w, envelope(TenantDTO{ID: tenantID, Code: "demo-2", Name: "新餐厅", Status: 1}))
		case r.Method == http.MethodPut && r.URL.Path == "/nova/pos/v1/platform/tenants/"+tenantID:
			fmt.Fprint(w, envelope(TenantDTO{ID: tenantID, Code: "demo-2", Name: "旗舰餐厅", Status: 1}))
		case r.Method == http.MethodPut && r.URL.Path == "/nova/pos/v1/platform/tenants/"+tenantID+"/status":
			fmt.Fprint(w, envelope(TenantDTO{ID: tenantID, Code: "demo-2", Name: "旗舰餐厅", Status: 2}))
		case r.Method == http.MethodGet && r.URL.Path == "/nova/pos/v1/platform/tenants/"+tenantID+"/stores":
			fmt.Fprint(w, envelope(map[string]any{"items": []RestaurantStoreDTO{{ID: storeID, Code: "main", Name: "默认门店", Timezone: "Asia/Shanghai", BusinessDayCutoff: "04:00:00", Status: 1}}}))
		case r.Method == http.MethodPost && r.URL.Path == "/nova/pos/v1/platform/tenants/"+tenantID+"/stores":
			fmt.Fprint(w, envelope(RestaurantStoreDTO{ID: storeID, Code: "branch", Name: "分店", Timezone: "Asia/Shanghai", BusinessDayCutoff: "04:00:00", Status: 1}))
		case r.Method == http.MethodPut && r.URL.Path == "/nova/pos/v1/platform/tenants/"+tenantID+"/stores/"+storeID:
			fmt.Fprint(w, envelope(RestaurantStoreDTO{ID: storeID, Code: "branch", Name: "分店A", Status: 1}))
		case r.Method == http.MethodPut && r.URL.Path == "/nova/pos/v1/platform/tenants/"+tenantID+"/stores/"+storeID+"/status":
			fmt.Fprint(w, envelope(RestaurantStoreDTO{ID: storeID, Code: "branch", Name: "分店A", Status: 2}))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.RequestURI())
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("platform-access", "refresh")
	c.mu.Lock()
	c.kind = sessionKindPlatform
	c.tenantID = ""
	c.user = UserDTO{ID: "pa1", Username: "admin"}
	c.mu.Unlock()
	tenant, err := c.CreateRestaurant(context.Background(), CreateRestaurantInput{Name: "新餐厅", Store: CreateRestaurantStoreInput{Name: "默认门店"}})
	if err != nil || tenant.ID != tenantID {
		t.Fatalf("create restaurant=%+v err=%v", tenant, err)
	}
	if _, err = c.UpdateRestaurant(context.Background(), tenantID, UpdateRestaurantInput{Name: "旗舰餐厅"}); err != nil {
		t.Fatal(err)
	}
	if _, err = c.SetRestaurantStatus(context.Background(), tenantID, 2); err != nil {
		t.Fatal(err)
	}
	stores, err := c.ListRestaurantStores(context.Background(), tenantID)
	if err != nil || len(stores) != 1 || stores[0].ID != storeID {
		t.Fatalf("stores=%+v err=%v", stores, err)
	}
	if _, err = c.CreateRestaurantStore(context.Background(), tenantID, CreateRestaurantStoreInput{Name: "分店"}); err != nil {
		t.Fatal(err)
	}
	if _, err = c.UpdateRestaurantStore(context.Background(), tenantID, storeID, CreateRestaurantStoreInput{Name: "分店A"}); err != nil {
		t.Fatal(err)
	}
	if _, err = c.SetRestaurantStoreStatus(context.Background(), tenantID, storeID, 2); err != nil {
		t.Fatal(err)
	}
	if c.selectedTenantID() != "" {
		t.Fatalf("restaurant APIs must not require or change the selected tenant, got %s", c.selectedTenantID())
	}
	want := []string{
		"POST /nova/pos/v1/platform/tenants",
		"PUT /nova/pos/v1/platform/tenants/" + tenantID,
		"PUT /nova/pos/v1/platform/tenants/" + tenantID + "/status",
		"GET /nova/pos/v1/platform/tenants/" + tenantID + "/stores",
		"POST /nova/pos/v1/platform/tenants/" + tenantID + "/stores",
		"PUT /nova/pos/v1/platform/tenants/" + tenantID + "/stores/" + storeID,
		"PUT /nova/pos/v1/platform/tenants/" + tenantID + "/stores/" + storeID + "/status",
	}
	if !reflect.DeepEqual(paths, want) {
		t.Fatalf("paths=%v want=%v", paths, want)
	}
}

// TestTenantSessionCannotManageRestaurants 验证租户会话不能管理餐厅和门店。
func TestTenantSessionCannotManageRestaurants(t *testing.T) {
	c := NewCloudClient()
	c.setTokens("tenant-access", "refresh")
	c.mu.Lock()
	c.kind = sessionKindTenant
	c.mu.Unlock()
	if _, err := c.CreateRestaurant(context.Background(), CreateRestaurantInput{Name: "餐厅", Store: CreateRestaurantStoreInput{Name: "默认门店"}}); err == nil || !strings.Contains(err.Error(), "只有平台管理员") {
		t.Fatalf("tenant create restaurant err=%v", err)
	}
	if _, err := c.ListRestaurantStores(context.Background(), "01ARZ3NDEKTSV4RRFFQ69G5FAV"); err == nil || !strings.Contains(err.Error(), "只有平台管理员") {
		t.Fatalf("tenant list stores err=%v", err)
	}
}

// TestShiftHistoryAndCloseUsesStoreRoutes 验证班次历史和交班走门店资金接口路径。
func TestShiftHistoryAndCloseUsesStoreRoutes(t *testing.T) {
	expected, actual, variance := int64(700), int64(680), int64(-20)
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.RequestURI())
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/nova/pos/v1/stores/s1/shifts" && r.URL.Query().Get("status") == "open":
			fmt.Fprint(w, envelope(ShiftPageDTO{Items: []ShiftDTO{{ID: "shift-1", StoreID: "s1", ShiftNo: "S-1", Status: "open", OpeningFloatAmount: 1000, ExpectedCashAmount: &expected}}, Page: 1, PageSize: 20, Total: 1}))
		case r.Method == http.MethodGet && r.URL.Path == "/nova/pos/v1/stores/s1/shifts/shift-1":
			fmt.Fprint(w, envelope(ShiftDetailDTO{ShiftDTO: ShiftDTO{ID: "shift-1", StoreID: "s1", ShiftNo: "S-1", Status: "open", OpeningFloatAmount: 1000, ExpectedCashAmount: &expected}, Summary: ShiftCashSummaryDTO{OpeningFloatAmount: 1000, CashSalesAmount: 0, CashOutAmount: 100, CashDropAmount: 200, ExpectedCashAmount: 700}, Movements: []CashMovementDTO{{ID: "m1", ShiftID: "shift-1", MovementType: "opening_float", Amount: 1000}}}))
		case r.Method == http.MethodPost && r.URL.Path == "/nova/pos/v1/stores/s1/shifts/shift-1/movements":
			fmt.Fprint(w, envelope(CashMovementDTO{ID: "m2", ShiftID: "shift-1", MovementType: "cash_out", Amount: -80, Reason: "购买零钱", SequenceNo: 2}))
		case r.Method == http.MethodPost && r.URL.Path == "/nova/pos/v1/stores/s1/shifts/shift-1/close":
			fmt.Fprint(w, envelope(ShiftDTO{ID: "shift-1", StoreID: "s1", ShiftNo: "S-1", Status: "closed", OpeningFloatAmount: 1000, ExpectedCashAmount: &expected, ActualCashAmount: &actual, VarianceAmount: &variance}))
		case r.Method == http.MethodGet && r.URL.Path == "/nova/pos/v1/stores/s1/shifts/shift-1/handover-candidates":
			fmt.Fprint(w, envelope(map[string]any{"items": []HandoverCandidateDTO{{ID: "user-2", Username: "cashier.b", DisplayName: "李四"}}}))
		case r.Method == http.MethodPost && r.URL.Path == "/nova/pos/v1/stores/s1/shifts/shift-1/handover":
			fmt.Fprint(w, envelope(HandoverShiftResultDTO{
				ClosedShift: ShiftDTO{ID: "shift-1", StoreID: "s1", ShiftNo: "S-1", Status: "closed", OpeningFloatAmount: 1000, ExpectedCashAmount: &expected, ActualCashAmount: &actual, VarianceAmount: &variance},
				OpenedShift: ShiftDTO{ID: "shift-2", StoreID: "s1", DrawerID: "drawer-1", ShiftNo: "S-2", Status: "open", OpenedBy: "user-2", OpeningFloatAmount: 680},
			}))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.RequestURI())
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("tenant-access", "refresh")
	c.mu.Lock()
	c.kind = sessionKindTenant
	c.storeID = "s1"
	c.mu.Unlock()
	page, err := c.ListShifts(context.Background(), ListShiftsInput{Status: "open", Page: 1, PageSize: 20})
	if err != nil || page.Total != 1 || page.Items[0].ID != "shift-1" || page.Items[0].ExpectedCashAmount == nil || *page.Items[0].ExpectedCashAmount != 700 {
		t.Fatalf("list=%+v err=%v", page, err)
	}
	detail, err := c.GetShift(context.Background(), "shift-1")
	if err != nil || detail.ID != "shift-1" || detail.Summary.ExpectedCashAmount != 700 || len(detail.Movements) != 1 {
		t.Fatalf("detail=%+v err=%v", detail, err)
	}
	movement, err := c.CreateShiftCashMovement(context.Background(), "shift-1", CreateShiftCashMovementInput{MovementType: "cash_out", Amount: 80, Reason: "购买零钱"})
	if err != nil || movement.Amount != -80 || movement.MovementType != "cash_out" {
		t.Fatalf("movement=%+v err=%v", movement, err)
	}
	closed, err := c.CloseShift(context.Background(), "shift-1", CloseShiftInput{ActualCashAmount: 680, Note: "短款"})
	if err != nil || closed.Status != "closed" || closed.VarianceAmount == nil || *closed.VarianceAmount != -20 {
		t.Fatalf("close=%+v err=%v", closed, err)
	}
	candidates, err := c.ListHandoverCandidates(context.Background(), "shift-1")
	if err != nil || len(candidates) != 1 || candidates[0].ID != "user-2" {
		t.Fatalf("candidates=%+v err=%v", candidates, err)
	}
	handed, err := c.HandoverShift(context.Background(), "shift-1", HandoverShiftInput{SuccessorUserID: "user-2", ActualCashAmount: 680, Note: "短款"})
	if err != nil || handed.ClosedShift.Status != "closed" || handed.OpenedShift.OpenedBy != "user-2" || handed.OpenedShift.OpeningFloatAmount != 680 {
		t.Fatalf("handover=%+v err=%v", handed, err)
	}
	want := []string{
		"GET /nova/pos/v1/stores/s1/shifts?page=1&pageSize=20&status=open",
		"GET /nova/pos/v1/stores/s1/shifts/shift-1",
		"POST /nova/pos/v1/stores/s1/shifts/shift-1/movements",
		"POST /nova/pos/v1/stores/s1/shifts/shift-1/close",
		"GET /nova/pos/v1/stores/s1/shifts/shift-1/handover-candidates",
		"POST /nova/pos/v1/stores/s1/shifts/shift-1/handover",
	}
	if !reflect.DeepEqual(paths, want) {
		t.Fatalf("paths=%v want=%v", paths, want)
	}
}

// TestPlatformSessionCannotWriteShiftFinance 验证平台会话不能写入班次资金数据。
func TestPlatformSessionCannotWriteShiftFinance(t *testing.T) {
	c := NewCloudClient()
	c.setTokens("platform-access", "refresh")
	c.mu.Lock()
	c.kind = sessionKindPlatform
	c.storeID = "s1"
	c.mu.Unlock()
	if _, err := c.ListShifts(context.Background(), ListShiftsInput{Page: 1, PageSize: 20}); err == nil || !strings.Contains(err.Error(), "平台账号") {
		t.Fatalf("platform list err=%v", err)
	}
	if _, err := c.CreateShiftCashMovement(context.Background(), "shift-1", CreateShiftCashMovementInput{MovementType: "cash_out", Amount: 1, Reason: "x"}); err == nil || !strings.Contains(err.Error(), "平台账号不能登记或核对门店资金") {
		t.Fatalf("platform movement err=%v", err)
	}
	if _, err := c.CloseShift(context.Background(), "shift-1", CloseShiftInput{ActualCashAmount: 1}); err == nil || !strings.Contains(err.Error(), "平台账号不能登记或核对门店资金") {
		t.Fatalf("platform close err=%v", err)
	}
	if _, err := c.ListHandoverCandidates(context.Background(), "shift-1"); err == nil || !strings.Contains(err.Error(), "平台账号不能登记或核对门店资金") {
		t.Fatalf("platform candidates err=%v", err)
	}
	if _, err := c.HandoverShift(context.Background(), "shift-1", HandoverShiftInput{SuccessorUserID: "user-2", ActualCashAmount: 1}); err == nil || !strings.Contains(err.Error(), "平台账号不能登记或核对门店资金") {
		t.Fatalf("platform handover err=%v", err)
	}
}

// TestGetMyCurrentShiftUsesMeRouteAndTreatsMissingShiftAsEmpty 验证查询我的当前班次走 me 路径，且没有班次时返回空。
func TestGetMyCurrentShiftUsesMeRouteAndTreatsMissingShiftAsEmpty(t *testing.T) {
	var paths []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/nova/pos/v1/auth/login":
			fmt.Fprint(w, envelope(map[string]any{"user": UserDTO{ID: "u1", Username: "cashier"}, "tokens": TokenPairDTO{AccessToken: "access-1", RefreshToken: "r1"}}))
		case "/nova/pos/v1/me/shifts/current":
			if r.Header.Get("Authorization") != "Bearer access-1" {
				t.Errorf("missing session token: %s", r.Header.Get("Authorization"))
			}
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprint(w, `{"code":10004,"message":"当前没有开放班次","data":null,"requestId":"t"}`)
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.RequestURI())
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	if _, err := c.Login(context.Background(), LoginInput{Username: "cashier", Password: "secret"}); err != nil {
		t.Fatal(err)
	}
	current, err := c.GetMyCurrentShift(context.Background())
	if err != nil || current.StoreID != "" || current.ID != "" {
		t.Fatalf("missing shift should be empty: %+v %v", current, err)
	}

	paths = nil
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		paths = append(paths, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/nova/pos/v1/me/shifts/current":
			fmt.Fprint(w, envelope(ShiftDTO{ID: "shift-1", StoreID: "s2", ShiftNo: "S-1", Status: "open"}))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL.RequestURI())
			http.NotFound(w, r)
		}
	})
	current, err = c.GetMyCurrentShift(context.Background())
	if err != nil || current.ID != "shift-1" || current.StoreID != "s2" {
		t.Fatalf("current=%+v err=%v", current, err)
	}
	if !reflect.DeepEqual(paths, []string{"GET /nova/pos/v1/me/shifts/current"}) {
		t.Fatalf("paths=%v", paths)
	}
}

// TestPlatformSessionCannotMaintainTenantCatalog 验证平台会话不能维护租户商品目录。
func TestPlatformSessionCannotMaintainTenantCatalog(t *testing.T) {
	c := NewCloudClient()
	c.setTokens("platform-access", "refresh")
	c.mu.Lock()
	c.kind = sessionKindPlatform
	c.storeID = "s1"
	c.mu.Unlock()
	want := "平台管理员不能在收银桌面维护租户商品目录"
	if _, err := c.ListCatalogProducts(context.Background(), CatalogListInput{Page: 1, PageSize: 20}); err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("platform list err=%v", err)
	}
	if _, err := c.PublishMenu(context.Background()); err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("platform publish err=%v", err)
	}
	if _, err := c.MarkStoreSKUSoldOut(context.Background(), "sku-1"); err == nil || !strings.Contains(err.Error(), want) {
		t.Fatalf("platform sold-out err=%v", err)
	}
}

// TestCatalogManageMethodsUseTenantRoutesAndIdempotency 验证目录管理方法使用租户路径并携带幂等键。
func TestCatalogManageMethodsUseTenantRoutesAndIdempotency(t *testing.T) {
	var methods, paths, keys []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		methods = append(methods, r.Method)
		paths = append(paths, r.URL.Path)
		keys = append(keys, r.Header.Get("Idempotency-Key"))
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/nova/pos/v1/catalog/products":
			if r.URL.Query().Get("keyword") != "奶茶" || r.URL.Query().Get("page") != "1" {
				t.Errorf("unexpected query %s", r.URL.RawQuery)
			}
			fmt.Fprint(w, envelope(CatalogProductPageDTO{Items: []CatalogProductListItemDTO{}, Page: 1, PageSize: 20, Total: 0}))
		case r.Method == http.MethodPost && r.URL.Path == "/nova/pos/v1/stores/s1/skus/sku-1/sold-out":
			fmt.Fprint(w, envelope(StoreSKUOverrideDTO{StoreID: "s1", SKUID: "sku-1", IsAvailable: boolPtr(false)}))
		case r.Method == http.MethodPost && r.URL.Path == "/nova/pos/v1/stores/s1/menu/publish":
			fmt.Fprint(w, envelope(MenuPublicationDTO{ID: "pub-1", StoreID: "s1", Version: 2, SnapshotSHA256: "abc"}))
		case r.Method == http.MethodGet && r.URL.Path == "/nova/pos/v1/stores/s1/menu/publications":
			fmt.Fprint(w, envelope(MenuPublicationPageDTO{Items: []MenuPublicationSummaryDTO{{ID: "pub-1", StoreID: "s1", Version: 2, SnapshotSHA256: "abc"}}, Page: 1, PageSize: 20, Total: 1}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("tenant-access", "refresh")
	c.mu.Lock()
	c.kind = sessionKindTenant
	c.storeID = "s1"
	c.mu.Unlock()
	if _, err := c.ListCatalogProducts(context.Background(), CatalogListInput{Keyword: "奶茶", Page: 1, PageSize: 20}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.MarkStoreSKUSoldOut(context.Background(), "sku-1"); err != nil {
		t.Fatal(err)
	}
	published, err := c.PublishMenu(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if published.Version != 2 {
		t.Fatalf("published=%+v", published)
	}
	if _, err := c.ListMenuPublications(context.Background(), 1, 20); err != nil {
		t.Fatal(err)
	}
	if len(keys) < 3 || keys[2] == "" {
		t.Fatalf("publish should send idempotency key, keys=%v", keys)
	}
	if !reflect.DeepEqual(paths, []string{
		"/nova/pos/v1/catalog/products",
		"/nova/pos/v1/stores/s1/skus/sku-1/sold-out",
		"/nova/pos/v1/stores/s1/menu/publish",
		"/nova/pos/v1/stores/s1/menu/publications",
	}) {
		t.Fatalf("paths=%v", paths)
	}
}

// TestHoldTicketRejectsDineInWithoutOpenTableAndQuickSaleWithSession 验证挂单在发请求前拒绝未绑定桌台的堂食，以及绑定桌台的快速收银。
func TestHoldTicketRejectsDineInWithoutOpenTableAndQuickSaleWithSession(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Errorf("不应请求 %s", r.URL.Path)
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("selected-token", "refresh")
	c.mu.Lock()
	c.storeID = "s1"
	c.mu.Unlock()
	input := HoldTicketInput{OrderType: "dine_in", PublicationID: "pub1", Items: []QuickSaleItem{{SKUID: "sku1", Quantity: 1}}, GuestCount: 2}
	if _, err := c.HoldTicket(context.Background(), input); err == nil || !strings.Contains(err.Error(), "堂食必须绑定已开台桌台") {
		t.Fatalf("堂食未绑定桌台：%v", err)
	}
	input.OrderType = "quick_sale"
	input.SessionID = "session-1"
	if _, err := c.HoldTicket(context.Background(), input); err == nil || !strings.Contains(err.Error(), "快速收银") {
		t.Fatalf("快速收银不应绑定桌台：%v", err)
	}
	if _, err := c.CheckoutQuickSale(context.Background(), QuickSaleInput{OrderType: "dine_in", PublicationID: "pub1", Items: []QuickSaleItem{{SKUID: "sku1", Quantity: 1}}, ShiftID: "shift1", ReceivedAmount: 100}); err == nil || !strings.Contains(err.Error(), "堂食必须绑定已开台桌台") {
		t.Fatalf("柜台结账不应接受堂食：%v", err)
	}
}

// TestHoldAndRecallTicketUsesCreateThenHeld 验证挂单先创建草稿再挂起，取单时取消挂起并读取详情。
func TestHoldAndRecallTicketUsesCreateThenHeld(t *testing.T) {
	var seen []string
	var created map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		seen = append(seen, r.Method+" "+r.URL.Path)
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/nova/pos/v1/stores/s1/orders":
			if r.Header.Get("Idempotency-Key") == "" {
				t.Errorf("创建挂单缺少幂等键")
			}
			_ = json.NewDecoder(r.Body).Decode(&created)
			fmt.Fprint(w, envelope(map[string]any{"order": map[string]any{"id": "o-hold", "orderNo": "H-1", "orderType": "takeaway", "totalAmount": 2700, "guestCount": 1, "note": "少冰", "items": []any{map[string]any{"id": "line-1"}}}}))
		case r.Method == http.MethodPatch && strings.HasSuffix(r.URL.Path, "/held"):
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			fmt.Fprint(w, envelope(map[string]any{"orderId": "o-hold", "held": body["held"]}))
		case r.Method == http.MethodGet && r.URL.Path == "/nova/pos/v1/stores/s1/orders/held":
			fmt.Fprint(w, envelope(HeldOrderListDTO{Items: []HeldOrderDTO{{ID: "o-hold", OrderNo: "H-1", OrderType: "takeaway", TotalAmount: 2700, ItemCount: 1}}}))
		case r.Method == http.MethodGet && r.URL.Path == "/nova/pos/v1/stores/s1/orders/o-hold":
			fmt.Fprint(w, envelope(OrderDetailDTO{ID: "o-hold", OrderNo: "H-1", Status: "draft", TotalAmount: 2700, Items: []OrderLineDTO{{ID: "line-1", ProductName: "番茄牛腩", Quantity: 1, Amount: 2700}}}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("selected-token", "refresh")
	c.mu.Lock()
	c.storeID = "s1"
	c.mu.Unlock()
	held, err := c.HoldTicket(context.Background(), HoldTicketInput{OrderType: "takeaway", PublicationID: "pub1", Items: []QuickSaleItem{{SKUID: "sku1", Quantity: 1}}, GuestCount: 1, Note: "少冰"})
	if err != nil {
		t.Fatal(err)
	}
	if held.ID != "o-hold" || held.TotalAmount != 2700 || held.ItemCount != 1 || created["orderType"] != "takeaway" || created["sessionId"] != nil {
		t.Fatalf("挂单=%+v 请求=%v", held, created)
	}
	listed, err := c.ListHeldOrders(context.Background())
	if err != nil || len(listed.Items) != 1 || listed.Items[0].OrderNo != "H-1" {
		t.Fatalf("取单列表：%v %+v", err, listed)
	}
	detail, err := c.RecallTicket(context.Background(), "o-hold")
	if err != nil || detail.ID != "o-hold" || detail.TotalAmount != 2700 || len(detail.Items) != 1 {
		t.Fatalf("取单：%v %+v", err, detail)
	}
	want := []string{
		"POST /nova/pos/v1/stores/s1/orders",
		"PATCH /nova/pos/v1/stores/s1/orders/o-hold/held",
		"GET /nova/pos/v1/stores/s1/orders/held",
		"PATCH /nova/pos/v1/stores/s1/orders/o-hold/held",
		"GET /nova/pos/v1/stores/s1/orders/o-hold",
	}
	if !reflect.DeepEqual(seen, want) {
		t.Fatalf("sequence=%v", seen)
	}
}

// TestPayRecalledOrderUsesServerTotal 验证取回后的收款确认原订单，并按服务端成交价收款。
func TestPayRecalledOrderUsesServerTotal(t *testing.T) {
	var paid map[string]any
	var paymentKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/nova/pos/v1/stores/s1/orders/o-hold":
			fmt.Fprint(w, envelope(OrderDetailDTO{ID: "o-hold", OrderNo: "H-1", Status: "draft", TotalAmount: 2700, Items: []OrderLineDTO{{ID: "line-1", ProductName: "番茄牛腩", Quantity: 1, Amount: 2500}}}))
		case "/nova/pos/v1/stores/s1/orders/o-hold/status":
			fmt.Fprint(w, envelope(TransitionDTO{OrderID: "o-hold", FromStatus: "draft", ToStatus: "confirmed"}))
		case "/nova/pos/v1/stores/s1/orders/o-hold/payments/cash":
			paymentKey = r.Header.Get("Idempotency-Key")
			_ = json.NewDecoder(r.Body).Decode(&paid)
			fmt.Fprint(w, envelope(PaymentResultDTO{Payment: PaymentDTO{ID: "p1", Amount: 2700, ReceivedAmount: 3000, ChangeAmount: 300}}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("selected-token", "refresh")
	c.mu.Lock()
	c.storeID = "s1"
	c.mu.Unlock()
	if _, err := c.PayRecalledOrder(context.Background(), PayRecalledOrderInput{OrderID: "o-hold", ShiftID: "shift1", ReceivedAmount: 100}); err == nil || !strings.Contains(err.Error(), "成交价") {
		t.Fatalf("实收不足应拒绝：%v", err)
	}
	out, err := c.PayRecalledOrder(context.Background(), PayRecalledOrderInput{OrderID: "o-hold", ShiftID: "shift1", ReceivedAmount: 3000})
	if err != nil {
		t.Fatal(err)
	}
	if paid["amount"] != float64(2700) || paid["shiftId"] != "shift1" || paymentKey == "" || out.Payment.ChangeAmount != 300 || out.Order.ID != "o-hold" {
		t.Fatalf("收款=%v 结果=%+v key=%s", paid, out, paymentKey)
	}
}

// TestCheckoutCounterTakeawaySendsTakeawayOrderType 验证柜台外带下单使用外带类型，不绑定桌台。
func TestCheckoutCounterTakeawaySendsTakeawayOrderType(t *testing.T) {
	var created map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/nova/pos/v1/stores/s1/orders":
			_ = json.NewDecoder(r.Body).Decode(&created)
			fmt.Fprint(w, envelope(OrderCreateDTO{Order: OrderDTO{ID: "o1", TotalAmount: 2700, Status: "draft"}}))
		case "/nova/pos/v1/stores/s1/orders/o1/status":
			fmt.Fprint(w, envelope(TransitionDTO{OrderID: "o1", ToStatus: "confirmed"}))
		case "/nova/pos/v1/stores/s1/orders/o1/payments/cash":
			fmt.Fprint(w, envelope(PaymentResultDTO{Payment: PaymentDTO{ID: "p1", Amount: 2700, ReceivedAmount: 2700, ChangeAmount: 0}}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("selected-token", "refresh")
	c.mu.Lock()
	c.storeID = "s1"
	c.mu.Unlock()
	out, err := c.CheckoutQuickSale(context.Background(), QuickSaleInput{OrderType: "takeaway", PublicationID: "pub1", Items: []QuickSaleItem{{SKUID: "sku1", Quantity: 1}}, ShiftID: "shift1", ReceivedAmount: 2700})
	if err != nil {
		t.Fatal(err)
	}
	if created["orderType"] != "takeaway" || created["sessionId"] != nil || out.Order.TotalAmount != 2700 {
		t.Fatalf("外带请求=%v 结果=%+v", created, out)
	}
}

// TestAddAndReturnItemsUseIdempotencyAndIgnoreClientTotals 验证加菜和退菜带幂等键，请求中不包含客户端金额，失败后重试同一把键。
func TestAddAndReturnItemsUseIdempotencyAndIgnoreClientTotals(t *testing.T) {
	var addBody, returnBody map[string]any
	var addKey, returnKey string
	var addCalls, returnCalls int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPost && r.URL.Path == "/nova/pos/v1/stores/s1/orders/o1/items":
			addCalls++
			addKey = r.Header.Get("Idempotency-Key")
			_ = json.NewDecoder(r.Body).Decode(&addBody)
			if addCalls == 1 {
				w.WriteHeader(http.StatusBadGateway)
				fmt.Fprint(w, `{"code":10500,"message":"暂时不可用","data":null,"requestId":"req-add"}`)
				return
			}
			fmt.Fprint(w, envelope(map[string]any{"orderId": "o1", "totalAmount": 5200}))
		case r.Method == http.MethodGet && r.URL.Path == "/nova/pos/v1/stores/s1/orders/o1":
			fmt.Fprint(w, envelope(OrderDetailDTO{ID: "o1", OrderNo: "A-1", Status: "confirmed", TotalAmount: 5200, Items: []OrderLineDTO{{ID: "line-1", ProductName: "番茄牛腩", Quantity: 2, Amount: 5200}}}))
		case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, "/nova/pos/v1/stores/s1/orders/o1/items/") && strings.HasSuffix(r.URL.Path, "/returns"):
			returnCalls++
			returnKey = r.Header.Get("Idempotency-Key")
			_ = json.NewDecoder(r.Body).Decode(&returnBody)
			if returnBody["reason"] == "卡住" {
				w.WriteHeader(http.StatusBadGateway)
				fmt.Fprint(w, `{"code":10500,"message":"暂时不可用","data":null,"requestId":"req-return"}`)
				return
			}
			fmt.Fprint(w, envelope(map[string]any{"returnId": "r1", "returnAmount": 2600}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("selected-token", "refresh")
	c.mu.Lock()
	c.storeID = "s1"
	c.mu.Unlock()
	added, err := c.AddOrderItems(context.Background(), AddOrderItemsInput{OrderID: "o1", Items: []QuickSaleItem{{SKUID: "sku1", Quantity: 1, Modifiers: []SaleModifierSelection{{GroupID: "mg", ModifierID: "mod", Quantity: 1}}}}})
	if err != nil {
		t.Fatal(err)
	}
	encoded, _ := json.Marshal(addBody)
	if addCalls != 2 || addKey == "" || strings.Contains(string(encoded), "totalAmount") || strings.Contains(string(encoded), "unitPrice") || added.TotalAmount != 5200 || added.Items[0].Quantity != 2 {
		t.Fatalf("加菜 calls=%d key=%s body=%s result=%+v", addCalls, addKey, encoded, added)
	}
	returned, err := c.ReturnOrderItem(context.Background(), ReturnOrderItemInput{OrderID: "o1", ItemID: "line-1", Quantity: 1, Reason: "客人不要了"})
	if err != nil {
		t.Fatal(err)
	}
	if returnCalls != 1 || returnKey == "" || returnBody["reason"] != "客人不要了" || returnBody["quantity"] != float64(1) || returned.Status != "confirmed" {
		t.Fatalf("退菜 calls=%d key=%s body=%v result=%+v", returnCalls, returnKey, returnBody, returned)
	}
	if _, err = c.ReturnOrderItem(context.Background(), ReturnOrderItemInput{OrderID: "o1", ItemID: "line-1", Quantity: 1, Reason: "卡住"}); err == nil {
		t.Fatal("瞬时失败应保留幂等键")
	}
	if _, err = c.ReturnOrderItem(context.Background(), ReturnOrderItemInput{OrderID: "o1", ItemID: "line-2", Quantity: 1, Reason: "另一笔"}); err == nil || !strings.Contains(err.Error(), "上一笔退菜尚未确认") {
		t.Fatal(err)
	}
}

// TestTransitionOrderReadsServerStatus 验证确认、制作、出餐、完成和取消都把目标状态交给服务端，并读取重算后的订单。
func TestTransitionOrderReadsServerStatus(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/nova/pos/v1/stores/s1/orders/o1/status":
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			got = body["status"]
			fmt.Fprint(w, envelope(TransitionDTO{OrderID: "o1", FromStatus: "confirmed", ToStatus: got}))
		case "/nova/pos/v1/stores/s1/orders/o1":
			fmt.Fprint(w, envelope(OrderDetailDTO{ID: "o1", OrderNo: "A-1", Status: got, TotalAmount: 1800, Items: []OrderLineDTO{{ID: "line-1", ProductName: "番茄牛腩", Quantity: 1, Amount: 1800}}}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("selected-token", "refresh")
	c.mu.Lock()
	c.storeID = "s1"
	c.mu.Unlock()
	for _, status := range []string{"confirmed", "preparing", "ready", "completed", "canceled"} {
		detail, err := c.TransitionOrder(context.Background(), "o1", status)
		if err != nil || detail.Status != status || detail.TotalAmount != 1800 {
			t.Fatalf("状态 %s：%v %+v", status, err, detail)
		}
	}
	if _, err := c.TransitionOrder(context.Background(), "o1", "draft"); err == nil {
		t.Fatal("草稿不是合法的目标状态")
	}
}

// TestPayRecalledConfirmedOrderSkipsSecondConfirm 验证已经确认的订单收款时不再重复确认，金额仍以服务端成交价为准。
func TestPayRecalledConfirmedOrderSkipsSecondConfirm(t *testing.T) {
	var statusCalls int
	var paid int64
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/nova/pos/v1/stores/s1/orders/o-open":
			fmt.Fprint(w, envelope(OrderDetailDTO{ID: "o-open", OrderNo: "A-9", Status: "preparing", TotalAmount: 1800, Items: []OrderLineDTO{{ID: "line-1", ProductName: "番茄牛腩", Quantity: 1, Amount: 1800}}}))
		case "/nova/pos/v1/stores/s1/orders/o-open/status":
			statusCalls++
			http.NotFound(w, r)
		case "/nova/pos/v1/stores/s1/orders/o-open/payments/cash":
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			paid = int64(body["amount"].(float64))
			fmt.Fprint(w, envelope(PaymentResultDTO{Payment: PaymentDTO{ID: "p1", Amount: paid, ReceivedAmount: 2000, ChangeAmount: 200}}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("selected-token", "refresh")
	c.mu.Lock()
	c.storeID = "s1"
	c.mu.Unlock()
	out, err := c.PayRecalledOrder(context.Background(), PayRecalledOrderInput{OrderID: "o-open", ShiftID: "shift1", ReceivedAmount: 2000})
	if err != nil {
		t.Fatal(err)
	}
	if statusCalls != 0 || paid != 1800 || out.Order.Status != "preparing" || out.Payment.Amount != 1800 {
		t.Fatalf("statusCalls=%d paid=%d result=%+v", statusCalls, paid, out)
	}
}

// TestCashRefundUsesIdempotencyAndServerAmounts 验证退款申请、审批和完成各自带幂等键，且请求体只有本次金额。
func TestCashRefundUsesIdempotencyAndServerAmounts(t *testing.T) {
	var requestKeys []string
	var requestBodies []map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/nova/pos/v1/stores/s1/orders/order-1/cash-refunds":
			fmt.Fprint(w, envelope(OrderCashRefundContextDTO{OrderID: "order-1", OrderNo: "A-1", Status: "completed", RefundApprovalRequired: true, Payments: []CashRefundablePaymentDTO{{PaymentTransactionID: "pay-1", Amount: 600, ReservedAmount: 0, RefundableAmount: 600, Refunds: []CashRefundDTO{}}}}))
		case r.Method == http.MethodGet && r.URL.Path == "/nova/pos/v1/stores/s1/refunds":
			if r.URL.Query().Get("status") != "" || r.URL.Query().Get("page") != "1" {
				t.Errorf("query=%s", r.URL.RawQuery)
			}
			fmt.Fprint(w, envelope(CashRefundPageDTO{Items: []CashRefundDTO{{ID: "refund-1", Status: "pending", RequestedAmount: 200}}, Page: 1, PageSize: 20, Total: 1}))
		case r.Method == http.MethodPost && r.URL.Path == "/nova/pos/v1/stores/s1/orders/order-1/refunds/cash":
			requestKeys = append(requestKeys, r.Header.Get("Idempotency-Key"))
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			requestBodies = append(requestBodies, body)
			if _, ok := body["refundableAmount"]; ok {
				t.Errorf("客户端不应提交可退合计：%v", body)
			}
			if len(requestKeys) == 1 {
				w.WriteHeader(http.StatusInternalServerError)
				fmt.Fprint(w, `{"code":10500,"message":"系统暂时不可用","data":{},"requestId":"req-retry"}`)
				return
			}
			fmt.Fprint(w, envelope(CashRefundResultDTO{Refund: CashRefundDTO{ID: "refund-1", OrderID: "order-1", Status: "pending", RequestedAmount: 200}}))
		case r.Method == http.MethodPost && r.URL.Path == "/nova/pos/v1/stores/s1/refunds/refund-1/decision":
			if r.Header.Get("Idempotency-Key") == "" {
				t.Error("审批缺少幂等键")
			}
			fmt.Fprint(w, envelope(CashRefundResultDTO{Refund: CashRefundDTO{ID: "refund-1", Status: "approved", RequestedAmount: 200}}))
		case r.Method == http.MethodPost && r.URL.Path == "/nova/pos/v1/stores/s1/refunds/refund-1/complete":
			if r.Header.Get("Idempotency-Key") == "" {
				t.Error("完成缺少幂等键")
			}
			var body map[string]any
			_ = json.NewDecoder(r.Body).Decode(&body)
			if body["shiftId"] != "shift-1" {
				t.Errorf("shift=%v", body["shiftId"])
			}
			fmt.Fprint(w, envelope(CashRefundCompletionDTO{Refund: CashRefundDTO{ID: "refund-1", Status: "completed"}, Transaction: CashRefundTransactionDTO{ID: "rt-1", ShiftID: "shift-1", Amount: 200, Status: "succeeded"}}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("token", "refresh")
	c.mu.Lock()
	c.storeID = "s1"
	c.kind = sessionKindTenant
	c.mu.Unlock()
	contextResult, err := c.GetOrderCashRefund(context.Background(), "order-1")
	if err != nil || contextResult.Payments[0].RefundableAmount != 600 || !contextResult.RefundApprovalRequired {
		t.Fatalf("context=%+v err=%v", contextResult, err)
	}
	page, err := c.ListCashRefunds(context.Background(), ListCashRefundsInput{Page: 1, PageSize: 20})
	if err != nil || page.Total != 1 || page.Items[0].ID != "refund-1" {
		t.Fatalf("page=%+v err=%v", page, err)
	}
	requested, err := c.RequestCashRefund(context.Background(), RequestCashRefundInput{OrderID: "order-1", PaymentTransactionID: "pay-1", Amount: 200, Reason: "客人不想要了"})
	if err != nil || requested.Refund.Status != "pending" || requested.Refund.RequestedAmount != 200 {
		t.Fatalf("requested=%+v err=%v", requested, err)
	}
	if len(requestKeys) != 2 || requestKeys[0] == "" || requestKeys[0] != requestKeys[1] || len(requestBodies) != 2 || requestBodies[0]["amount"] != float64(200) || requestBodies[1]["reason"] != "客人不想要了" {
		t.Fatalf("瞬时失败应沿用同一幂等键：keys=%v bodies=%v", requestKeys, requestBodies)
	}
	decided, err := c.DecideCashRefund(context.Background(), DecideCashRefundInput{RefundID: "refund-1", Approve: true})
	if err != nil || decided.Refund.Status != "approved" {
		t.Fatalf("decided=%+v err=%v", decided, err)
	}
	completed, err := c.CompleteCashRefund(context.Background(), CompleteCashRefundInput{RefundID: "refund-1", ShiftID: "shift-1"})
	if err != nil || completed.Refund.Status != "completed" || completed.Transaction.Amount != 200 {
		t.Fatalf("completed=%+v err=%v", completed, err)
	}
	if _, err = c.DecideCashRefund(context.Background(), DecideCashRefundInput{RefundID: "refund-1", Approve: false}); err == nil {
		t.Fatal("拒绝时缺少原因应在客户端被拦住")
	}
}

// TestListOrdersUsesHistoryQueryAndKeepsReturnsApart 验证历史订单走已有列表和详情接口，退菜不混进支付退款。
func TestListOrdersUsesHistoryQueryAndKeepsReturnsApart(t *testing.T) {
	var listQuery url.Values
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/nova/pos/v1/stores/s1/orders":
			listQuery = r.URL.Query()
			fmt.Fprint(w, envelope(OrderPageDTO{
				Items: []OrderSummaryDTO{{
					ID: "o1", OrderNo: "A-1", OrderType: "dine_in", Source: "pos", Status: "completed",
					PaymentStatus: "refunded", BusinessDay: "2026-12-03", TableCode: "A12",
					TotalAmount: 5200, PaidAmount: 5200, RefundedAmount: 1000, CreatedAt: time.Date(2026, 12, 3, 4, 0, 0, 0, time.FixedZone("CST", 8*3600)),
				}},
				Page: 2, PageSize: 20, Total: 21,
			}))
		case r.Method == http.MethodGet && r.URL.Path == "/nova/pos/v1/stores/s1/orders/o1":
			fmt.Fprint(w, envelope(map[string]any{
				"id": "o1", "orderNo": "A-1", "orderType": "dine_in", "source": "pos", "status": "completed",
				"businessDay": "2026-12-03", "tableCode": "A12", "totalAmount": 5200,
				"items":   []map[string]any{{"id": "line-1", "productName": "番茄牛腩", "skuName": "大份", "quantity": 1, "amount": 5200}},
				"payment": map[string]any{"status": "refunded", "paidAmount": 5200, "refundedAmount": 1000, "payments": []map[string]any{{"id": "pay-1", "channel": "cash", "amount": 5200, "receivedAmount": 6000, "changeAmount": 800, "status": "succeeded"}}},
				"refund":  map[string]any{"completedAmount": 1000, "reservedAmount": 1000, "refundableAmount": 4200, "refunds": []map[string]any{{"id": "refund-1", "refundNo": "R-1", "requestedAmount": 1000, "reason": "客人不想要了", "status": "completed"}}},
				"events":  []map[string]any{{"id": "event-1", "sequenceNo": 1, "eventType": "order.created"}, {"id": "event-2", "sequenceNo": 2, "eventType": "order.item_returned"}},
				"returns": []map[string]any{{"id": "return-1", "orderItemId": "line-1", "productName": "番茄牛腩", "quantity": 1, "returnAmount": 2600, "reason": "上错菜"}},
			}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := readyStoreClient(t, srv.URL)
	if _, err := c.ListOrders(context.Background(), ListOrdersInput{PageSize: 101}); err == nil || !strings.Contains(err.Error(), "100") {
		t.Fatal(err)
	}
	page, err := c.ListOrders(context.Background(), ListOrdersInput{
		OrderNo: "A", BusinessDay: "2026-12-03", Status: "completed", Source: "pos", Page: 2, PageSize: 20,
	})
	if err != nil || page.Total != 21 || page.Items[0].PaymentStatus != "refunded" || page.Items[0].BusinessDay != "2026-12-03" {
		t.Fatalf("page=%+v err=%v", page, err)
	}
	if listQuery.Get("businessDay") != "2026-12-03" || listQuery.Get("orderNo") != "A" || listQuery.Get("status") != "completed" || listQuery.Get("source") != "pos" || listQuery.Get("page") != "2" || listQuery.Get("pageSize") != "20" || listQuery.Get("createdFrom") != "" {
		t.Fatalf("query=%v", listQuery)
	}
	week, err := c.ListOrders(context.Background(), ListOrdersInput{
		CreatedFrom: "2026-11-30T20:00:00.000Z", CreatedTo: "2026-12-07T19:59:59.999Z", Page: 1, PageSize: 20,
	})
	if err != nil || week.Page != 2 {
		t.Fatal(err)
	}
	if listQuery.Get("createdFrom") != "2026-11-30T20:00:00.000Z" || listQuery.Get("createdTo") != "2026-12-07T19:59:59.999Z" || listQuery.Get("businessDay") != "" {
		t.Fatalf("week query=%v", listQuery)
	}
	detail, err := c.GetOrder(context.Background(), "o1")
	if err != nil {
		t.Fatal(err)
	}
	if detail.Payment.Status != "refunded" || len(detail.Payment.Payments) != 1 || detail.Payment.Payments[0].Amount != 5200 || detail.Payment.Payments[0].Channel != "cash" {
		t.Fatalf("payment=%+v", detail.Payment)
	}
	if detail.Refund.CompletedAmount != 1000 || len(detail.Refund.Refunds) != 1 || detail.Refund.Refunds[0].Reason != "客人不想要了" {
		t.Fatalf("refund=%+v", detail.Refund)
	}
	if len(detail.Returns) != 1 || detail.Returns[0].Reason != "上错菜" || detail.Returns[0].ReturnAmount != 2600 {
		t.Fatalf("returns=%+v", detail.Returns)
	}
	if len(detail.Events) != 2 || detail.Events[1].EventType != "order.item_returned" || detail.Items[0].ProductName != "番茄牛腩" {
		t.Fatalf("events=%+v items=%+v", detail.Events, detail.Items)
	}
	bare := NewCloudClient()
	_ = bare.Configure(srv.URL)
	if _, err = bare.ListOrders(context.Background(), ListOrdersInput{}); err == nil || !strings.Contains(err.Error(), "门店") {
		t.Fatal(err)
	}
}

// TestDiningMaintenanceUpdatesSortsAndDisablesAreasAndTables 验证区域和桌台的编辑、排序、停用请求发到对应接口。
func TestDiningMaintenanceUpdatesSortsAndDisablesAreasAndTables(t *testing.T) {
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Method+" "+r.URL.Path)
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPut && r.URL.Path == "/nova/pos/v1/stores/s1/dining/areas/a1":
			fmt.Fprint(w, envelope(DiningAreaDTO{ID: "a1", Code: "hall", Name: "大厅", SortOrder: 2, Status: 1}))
		case r.Method == http.MethodPut && r.URL.Path == "/nova/pos/v1/stores/s1/dining/area-order":
			fmt.Fprint(w, envelope(DiningAreaListDTO{Items: []DiningAreaDTO{{ID: "a2", SortOrder: 1}, {ID: "a1", SortOrder: 2}}}))
		case r.Method == http.MethodPut && r.URL.Path == "/nova/pos/v1/stores/s1/dining/areas/a1/status":
			fmt.Fprint(w, envelope(DiningAreaDTO{ID: "a1", Status: 2}))
		case r.Method == http.MethodPut && r.URL.Path == "/nova/pos/v1/stores/s1/dining/tables/t1":
			fmt.Fprint(w, envelope(DiningTableDTO{ID: "t1", AreaID: "a1", Code: "A01", Name: "靠窗", Capacity: 4, Status: 1, FloorStatus: "idle"}))
		case r.Method == http.MethodPut && r.URL.Path == "/nova/pos/v1/stores/s1/dining/tables/t1/status":
			fmt.Fprint(w, envelope(DiningTableDTO{ID: "t1", Status: 2, FloorStatus: "disabled"}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := readyStoreClient(t, srv.URL)
	if _, err := c.UpdateDiningArea(context.Background(), " a1 ", UpdateDiningAreaInput{Code: " hall ", Name: " 大厅 ", SortOrder: 2}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.ReorderDiningAreas(context.Background(), ReorderDiningAreasInput{AreaIDs: []string{"a2", "a1"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SetDiningAreaStatus(context.Background(), "a1", 2); err != nil {
		t.Fatal(err)
	}
	if _, err := c.UpdateDiningTable(context.Background(), "t1", UpdateDiningTableInput{AreaID: "a1", Code: "A01", Name: "靠窗", Capacity: 4}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SetDiningTableStatus(context.Background(), "t1", 2); err != nil {
		t.Fatal(err)
	}
	if _, err := c.UpdateDiningTable(context.Background(), "t1", UpdateDiningTableInput{AreaID: "a1", Code: "A01", Name: "靠窗"}); err == nil || !strings.Contains(err.Error(), "容纳人数") {
		t.Fatalf("缺少容纳人数应在本地拒绝：%v", err)
	}
	if _, err := c.ReorderDiningAreas(context.Background(), ReorderDiningAreasInput{}); err == nil || !strings.Contains(err.Error(), "完整排序") {
		t.Fatalf("空排序应在本地拒绝：%v", err)
	}
	want := []string{
		"PUT /nova/pos/v1/stores/s1/dining/areas/a1",
		"PUT /nova/pos/v1/stores/s1/dining/area-order",
		"PUT /nova/pos/v1/stores/s1/dining/areas/a1/status",
		"PUT /nova/pos/v1/stores/s1/dining/tables/t1",
		"PUT /nova/pos/v1/stores/s1/dining/tables/t1/status",
	}
	if !reflect.DeepEqual(seen, want) {
		t.Fatalf("请求路径=%v", seen)
	}
}

func TestDecideOrderAcceptancePostsDecisionAndReason(t *testing.T) {
	var seenPath, seenKey, seenDecision, seenReason, listAcceptance string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/nova/pos/v1/stores/s1/orders":
			listAcceptance = r.URL.Query().Get("acceptance")
			fmt.Fprint(w, envelope(OrderPageDTO{Items: []OrderSummaryDTO{}, Page: 1, PageSize: 20, Total: 0}))
		case r.Method == http.MethodPost && r.URL.Path == "/nova/pos/v1/stores/s1/orders/o1/acceptance":
			seenPath = r.URL.Path
			seenKey = r.Header.Get("Idempotency-Key")
			var body map[string]string
			_ = json.NewDecoder(r.Body).Decode(&body)
			seenDecision, seenReason = body["decision"], body["reason"]
			fmt.Fprint(w, envelope(OrderAcceptanceDTO{OrderID: "o1", AcceptanceStatus: "rejected", Status: "canceled", RejectReason: body["reason"]}))
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	c := readyStoreClient(t, srv.URL)
	if _, err := c.DecideOrderAcceptance(context.Background(), "o1", "reject", "  "); err == nil || !strings.Contains(err.Error(), "拒单原因") {
		t.Fatalf("空原因应在本地拒绝：%v", err)
	}
	out, err := c.DecideOrderAcceptance(context.Background(), "o1", "reject", "卖完了")
	if err != nil {
		t.Fatal(err)
	}
	if seenPath != "/nova/pos/v1/stores/s1/orders/o1/acceptance" || seenDecision != "reject" || seenReason != "卖完了" || len(seenKey) < 16 || out.AcceptanceStatus != "rejected" {
		t.Fatalf("path=%s decision=%s reason=%s key=%s out=%+v", seenPath, seenDecision, seenReason, seenKey, out)
	}
	if _, err = c.ListOrders(context.Background(), ListOrdersInput{Acceptance: "pending", Page: 1, PageSize: 20}); err != nil || listAcceptance != "pending" {
		t.Fatalf("acceptance=%s err=%v", listAcceptance, err)
	}
}

func readyStoreClient(t *testing.T, baseURL string) *CloudClient {
	t.Helper()
	c := NewCloudClient()
	if err := c.Configure(baseURL); err != nil {
		t.Fatal(err)
	}
	c.setTokens("token", "refresh")
	c.mu.Lock()
	c.storeID = "s1"
	c.kind = sessionKindTenant
	c.mu.Unlock()
	return c
}

// boolPtr 测试辅助：返回布尔值的指针。
func boolPtr(v bool) *bool { return &v }
