package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

func envelope(data any) string {
	b, _ := json.Marshal(data)
	return fmt.Sprintf(`{"code":0,"message":"ok","data":%s,"requestId":"req-1"}`, b)
}

func TestLoginAndSelectStoreReplaceAccessToken(t *testing.T) {
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Header.Get("Authorization"))
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/auth/login":
			fmt.Fprint(w, envelope(map[string]any{"user": UserDTO{ID: "u1"}, "tokens": TokenPairDTO{AccessToken: "access-1", RefreshToken: "refresh-1"}}))
		case "/api/v1/auth/select-store":
			if r.Header.Get("Authorization") != "Bearer access-1" {
				t.Errorf("select auth=%q", r.Header.Get("Authorization"))
			}
			fmt.Fprint(w, envelope(map[string]string{"accessToken": "store-access", "storeId": "s1"}))
		case "/api/v1/me":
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
	if _, err := c.Login(context.Background(), LoginInput{TenantCode: "t", Username: "u", Password: "p"}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.SelectStore(context.Background(), "s1"); err != nil {
		t.Fatal(err)
	}
	var me MeDTO
	if err := c.request(context.Background(), http.MethodGet, "/api/v1/me", nil, "", &me); err != nil {
		t.Fatal(err)
	}
	if me.StoreID != "s1" || !reflect.DeepEqual(seen, []string{"", "Bearer access-1", "Bearer store-access"}) {
		t.Fatalf("me=%+v authorization=%v", me, seen)
	}
}

func TestGetMeBeforeStoreSelectionUsesSessionToken(t *testing.T) {
	var requests int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests++
		if r.Method != http.MethodGet || r.URL.Path != "/api/v1/me" { t.Errorf("request=%s %s", r.Method, r.URL.Path) }
		if got := r.Header.Get("Authorization"); got != "Bearer account-token" { t.Errorf("authorization=%q", got) }
		fmt.Fprint(w, envelope(MeDTO{TenantID: "tenant", UserID: "user", DataScope: "tenant"}))
	}))
	defer srv.Close()
	c := NewCloudClient()
	_ = c.Configure(srv.URL)
	c.setTokens("account-token", "refresh")
	me, err := c.GetMe(context.Background())
	if err != nil || me.DataScope != "tenant" || me.StoreID != "" { t.Fatalf("me=%+v err=%v", me, err) }
	if requests != 1 { t.Fatalf("requests=%d", requests) }
}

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
	if c.GetSession().Authenticated || c.GetSession().StoreID != "" || c.GetSession().User.ID != "" { t.Fatalf("session not cleared: %+v", c.GetSession()) }
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.refreshToken != "" || c.pendingCheckout != nil { t.Fatal("sensitive local state not cleared") }
	if c.httpClient != client || c.baseURL != base { t.Fatal("configuration changed while clearing session") }
	if requests != 0 { t.Fatalf("ClearSession performed %d HTTP requests", requests) }
}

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
		case r.Method == http.MethodGet && r.URL.Path == "/api/v1/admin/users":
			fmt.Fprint(w, envelope(AdminUserPageDTO{Items: []AdminUserDTO{}, Page: 2, PageSize: 12}))
		case r.Method == http.MethodPut && r.URL.Path == "/api/v1/admin/users/"+userID+"/roles":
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
	want := []string{"GET /api/v1/admin/users?keyword=Lin&page=2&pageSize=12&status=1", "PUT /api/v1/admin/users/" + userID + "/roles"}
	if !reflect.DeepEqual(seen, want) {
		t.Fatalf("requests=%v", seen)
	}
}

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
		case "/api/v1/stores/s1/orders":
			orderKey = r.Header.Get("Idempotency-Key")
			fmt.Fprint(w, envelope(OrderCreateDTO{Order: OrderDTO{ID: "o1", TotalAmount: 525, Status: "draft"}}))
		case "/api/v1/stores/s1/orders/o1/status":
			fmt.Fprint(w, envelope(TransitionDTO{OrderID: "o1", ToStatus: "confirmed"}))
		case "/api/v1/stores/s1/orders/o1/payments/cash":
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
	want := []string{"POST /api/v1/stores/s1/orders", "PATCH /api/v1/stores/s1/orders/o1/status", "POST /api/v1/stores/s1/orders/o1/payments/cash"}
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

func TestCheckoutRetryReusesPaymentKeyWithoutCreatingAnotherOrder(t *testing.T) {
	var orderCalls, transitionCalls, paymentCalls int
	var firstPaymentKey string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v1/stores/s1/orders":
			orderCalls++
			fmt.Fprint(w, envelope(OrderCreateDTO{Order: OrderDTO{ID: "o1", TotalAmount: 525, Status: "draft"}}))
		case "/api/v1/stores/s1/orders/o1/status":
			transitionCalls++
			fmt.Fprint(w, envelope(TransitionDTO{OrderID: "o1", ToStatus: "confirmed"}))
		case "/api/v1/stores/s1/orders/o1/payments/cash":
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
