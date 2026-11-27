package platformorder

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"testing"

	"api-server/internal/model"
	"api-server/internal/service/identity"
	appMiddleware "api-server/internal/service/middleware"
	orderService "api-server/internal/service/order"

	"github.com/gogf/gf/v2/net/ghttp"
)

const (
	testTenantID = "01J00000000000000000000001"
	testStoreID  = "01J00000000000000000000002"
	testAdminID  = "01J00000000000000000000003"
)

type platformOrderAuth struct{}

func (platformOrderAuth) Authenticate(context.Context, string) (*identity.PlatformAccessClaims, error) {
	return &identity.PlatformAccessClaims{IdentityType: identity.IdentityTypePlatformAdmin, PlatformAdminID: testAdminID}, nil
}

type platformOrderTenantResolver struct{ tenant *model.ManagedTenant }

func (r platformOrderTenantResolver) GetTenant(context.Context, string) (*model.ManagedTenant, error) {
	return r.tenant, nil
}

type platformOrderManagementRepo struct{ resolvedTenant string }

func (*platformOrderManagementRepo) ListManagedTenants(context.Context, identity.ListManagedTenantsInput) (model.ManagedTenantPage, error) {
	return model.ManagedTenantPage{}, nil
}
func (*platformOrderManagementRepo) GetManagedTenant(context.Context, string) (*model.ManagedTenant, error) {
	return &model.ManagedTenant{ID: testTenantID, Status: 1}, nil
}
func (*platformOrderManagementRepo) ListManagedUsers(context.Context, string, identity.ListManagedUsersInput) (model.ManagedUserPage, error) {
	return model.ManagedUserPage{}, nil
}
func (*platformOrderManagementRepo) GetManagedUser(context.Context, string, string) (*model.ManagedUser, error) {
	return nil, nil
}
func (*platformOrderManagementRepo) ListManagedRoles(context.Context, string) ([]model.ManagedRole, error) {
	return nil, nil
}
func (*platformOrderManagementRepo) ListManagedStores(context.Context, string) ([]model.ManagedStore, error) {
	return nil, nil
}
func (r *platformOrderManagementRepo) GetManagedStore(_ context.Context, tenantID, storeID string) (*model.ManagedStore, error) {
	r.resolvedTenant = tenantID
	return &model.ManagedStore{ID: storeID, Status: 1}, nil
}
func (*platformOrderManagementRepo) CreatePlatformManagedUser(context.Context, string, string, model.ManagedUser, string, []string, []string, string) (*model.ManagedUser, error) {
	return nil, nil
}
func (*platformOrderManagementRepo) UpdatePlatformManagedUser(context.Context, string, string, string, string, string, string, string) (*model.ManagedUser, error) {
	return nil, nil
}
func (*platformOrderManagementRepo) SetPlatformManagedUserStatus(context.Context, string, string, string, uint, string) (*model.ManagedUser, error) {
	return nil, nil
}
func (*platformOrderManagementRepo) ResetPlatformManagedUserPassword(context.Context, string, string, string, string, string) error {
	return nil
}
func (*platformOrderManagementRepo) ReplacePlatformManagedUserRoles(context.Context, string, string, string, []string, string) (*model.ManagedUser, error) {
	return nil, nil
}
func (*platformOrderManagementRepo) ReplacePlatformManagedUserStores(context.Context, string, string, string, []string, string) (*model.ManagedUser, error) {
	return nil, nil
}

type platformOrderPort struct{ actors []orderService.Actor }

func (p *platformOrderPort) record(actor orderService.Actor) { p.actors = append(p.actors, actor) }
func (p *platformOrderPort) GetOrder(_ context.Context, actor orderService.Actor, _, orderID string) (model.OrderDetail, error) {
	p.record(actor)
	return model.OrderDetail{ID: orderID, Items: []model.OrderLine{}}, nil
}
func (p *platformOrderPort) CreateOrder(_ context.Context, actor orderService.Actor, _, _ string, _ orderService.CreateOrderInput) (model.OrderCreateResult, error) {
	p.record(actor)
	return model.OrderCreateResult{Order: model.Order{ID: "order-1"}}, nil
}
func (p *platformOrderPort) SetOrderHeld(_ context.Context, actor orderService.Actor, _, orderID string, held bool) (model.OrderHeldResult, error) {
	p.record(actor)
	return model.OrderHeldResult{OrderID: orderID, Held: held}, nil
}
func (p *platformOrderPort) TransitionOrder(_ context.Context, actor orderService.Actor, _, orderID, status string) (model.OrderTransitionResult, error) {
	p.record(actor)
	return model.OrderTransitionResult{OrderID: orderID, ToStatus: status}, nil
}
func (p *platformOrderPort) AddOrderItems(_ context.Context, actor orderService.Actor, _, orderID, _ string, _ []orderService.CreateOrderItemInput) (model.OrderAddItemsResult, error) {
	p.record(actor)
	return model.OrderAddItemsResult{OrderID: orderID}, nil
}
func (p *platformOrderPort) ReturnOrderItem(_ context.Context, actor orderService.Actor, _, orderID, itemID string, quantity uint, _, _ string) (model.OrderReturnItemResult, error) {
	p.record(actor)
	return model.OrderReturnItemResult{OrderID: orderID, OrderItemID: itemID, Quantity: quantity}, nil
}

type platformOrderEnvelope struct {
	Code int `json:"code"`
}

func platformOrderCall(t *testing.T, method, url, token, key, body string) (int, platformOrderEnvelope) {
	t.Helper()
	req, _ := http.NewRequest(method, url, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	payload, _ := io.ReadAll(res.Body)
	var out platformOrderEnvelope
	if err = json.Unmarshal(payload, &out); err != nil {
		t.Fatalf("响应无效：%s", payload)
	}
	return res.StatusCode, out
}

func TestPlatformOrderRoutesUseOnlyTrustedPlatformActor(t *testing.T) {
	port := &platformOrderPort{}
	managementRepo := &platformOrderManagementRepo{}
	management, _ := identity.NewPlatformManagementService(managementRepo)
	server := ghttp.GetServer("platform-order-http-test")
	server.SetPort(0)
	server.SetDumpRouterMap(false)
	server.Use(appMiddleware.RequestContext, appMiddleware.HandlerResponse)
	server.Group("/", func(group *ghttp.RouterGroup) {
		group.Middleware(appMiddleware.PlatformAuthenticator(platformOrderAuth{}), appMiddleware.TargetTenant(platformOrderTenantResolver{tenant: &model.ManagedTenant{ID: testTenantID, Status: 1}}))
		group.Bind(NewV1(port, management))
	})
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	defer server.Shutdown()
	base := "http://127.0.0.1:" + strconv.Itoa(server.GetListenedPort()) + "/api/v1/platform/tenants/" + testTenantID + "/stores/" + testStoreID + "/orders"
	create := `{"orderType":"takeaway","publicationId":"publication-1","guestCount":1,"items":[{"skuId":"sku-1","quantity":1}]}`
	calls := []struct{ method, url, key, body string }{
		{http.MethodPost, base, "create-1", create},
		{http.MethodPatch, base + "/order-1/held", "", `{"held":true}`},
		{http.MethodPatch, base + "/order-1/status", "", `{"status":"confirmed"}`},
		{http.MethodPost, base + "/order-1/items", "add-1", `{"items":[{"skuId":"sku-1","quantity":1}]}`},
		{http.MethodPost, base + "/order-1/items/item-1/returns", "return-1", `{"quantity":1,"reason":"测试"}`},
	}
	if status, out := platformOrderCall(t, http.MethodPost, base, "", "unauth", create); status != http.StatusUnauthorized || out.Code != 10002 {
		t.Fatalf("平台路由必须认证：%d %+v", status, out)
	}
	for _, call := range calls {
		if status, out := platformOrderCall(t, call.method, call.url, "platform", call.key, call.body); status != http.StatusOK || out.Code != 0 {
			t.Fatalf("平台订单路由失败：%s %s status=%d out=%+v", call.method, call.url, status, out)
		}
	}
	if len(port.actors) != 5 {
		t.Fatalf("应调用 5 个订单操作：%d", len(port.actors))
	}
	for _, actor := range port.actors {
		if actor.TenantID != testTenantID || actor.StoreID != testStoreID || actor.PlatformAdminID != testAdminID || actor.UserID != "" {
			t.Fatalf("actor 非可信平台身份：%+v", actor)
		}
	}
	if managementRepo.resolvedTenant != testTenantID {
		t.Fatalf("门店必须按可信租户解析：%s", managementRepo.resolvedTenant)
	}
}
