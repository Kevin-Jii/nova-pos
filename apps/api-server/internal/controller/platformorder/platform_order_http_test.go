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

// apiBase 是测试服务器挂载的接口根路径，与生产路由分组（.env 的 NOVA_API_PREFIX + NOVA_API_VERSION）保持一致。
const apiBase = "/nova/pos/v1"

const (
	testTenantID = "01J00000000000000000000001"
	testStoreID  = "01J00000000000000000000002"
	testAdminID  = "01J00000000000000000000003"
)

type platformOrderAuth struct{}

// Authenticate 测试用认证：返回固定的平台管理员声明。
func (platformOrderAuth) Authenticate(context.Context, string) (*identity.PlatformAccessClaims, error) {
	return &identity.PlatformAccessClaims{IdentityType: identity.IdentityTypePlatformAdmin, PlatformAdminID: testAdminID}, nil
}

type platformOrderTenantResolver struct{ tenant *model.ManagedTenant }

// GetTenant 测试用租户解析：返回预设的目标租户。
func (r platformOrderTenantResolver) GetTenant(context.Context, string) (*model.ManagedTenant, error) {
	return r.tenant, nil
}

type platformOrderManagementRepo struct{ resolvedTenant string }

// ListManagedTenants 测试仓储桩：返回空的租户分页。
func (*platformOrderManagementRepo) ListManagedTenants(context.Context, identity.ListManagedTenantsInput) (model.ManagedTenantPage, error) {
	return model.ManagedTenantPage{}, nil
}

// GetManagedTenant 测试仓储：返回已启用的固定目标租户。
func (*platformOrderManagementRepo) GetManagedTenant(context.Context, string) (*model.ManagedTenant, error) {
	return &model.ManagedTenant{ID: testTenantID, Status: 1}, nil
}

// ListManagedUsers 测试仓储桩：返回空的用户分页。
func (*platformOrderManagementRepo) ListManagedUsers(context.Context, string, identity.ListManagedUsersInput) (model.ManagedUserPage, error) {
	return model.ManagedUserPage{}, nil
}

// GetManagedUser 测试仓储桩：本用例不查询用户，固定返回空。
func (*platformOrderManagementRepo) GetManagedUser(context.Context, string, string) (*model.ManagedUser, error) {
	return nil, nil
}

// ListManagedRoles 测试仓储桩：本用例不列出角色，固定返回空。
func (*platformOrderManagementRepo) ListManagedRoles(context.Context, string) ([]model.ManagedRole, error) {
	return nil, nil
}

// ListManagedStores 测试仓储桩：本用例不列出门店，固定返回空。
func (*platformOrderManagementRepo) ListManagedStores(context.Context, string) ([]model.ManagedStore, error) {
	return nil, nil
}

// GetManagedStore 测试仓储：记录解析到的租户，并返回已启用的对应门店。
func (r *platformOrderManagementRepo) GetManagedStore(_ context.Context, tenantID, storeID string) (*model.ManagedStore, error) {
	r.resolvedTenant = tenantID
	return &model.ManagedStore{ID: storeID, Status: 1}, nil
}

// CreatePlatformStore 测试仓储桩：本用例不创建门店，固定返回空。
func (*platformOrderManagementRepo) CreatePlatformStore(context.Context, string, string, string, model.ManagedStore) (*model.ManagedStore, error) {
	return nil, nil
}

// TenantCodeExists 测试仓储桩：本用例不校验编码占用，固定返回未占用。
func (*platformOrderManagementRepo) TenantCodeExists(context.Context, string) (bool, error) {
	return false, nil
}

// CreatePlatformTenant 测试仓储桩：本用例不创建租户，固定返回空。
func (*platformOrderManagementRepo) CreatePlatformTenant(context.Context, string, string, model.ManagedTenant, string, string, string, *model.ManagedStore) (*model.ManagedTenant, error) {
	return nil, nil
}

// UpdatePlatformTenant 测试仓储桩：本用例不更新租户，固定返回空。
func (*platformOrderManagementRepo) UpdatePlatformTenant(context.Context, string, string, string, string) (*model.ManagedTenant, error) {
	return nil, nil
}

// SetPlatformTenantStatus 测试仓储桩：本用例不变更租户状态，固定返回空。
func (*platformOrderManagementRepo) SetPlatformTenantStatus(context.Context, string, string, uint, string) (*model.ManagedTenant, error) {
	return nil, nil
}

// ListPlatformStores 测试仓储桩：本用例不列出平台门店，固定返回空。
func (*platformOrderManagementRepo) ListPlatformStores(context.Context, string) ([]model.ManagedStore, error) {
	return nil, nil
}

// UpdatePlatformStore 测试仓储桩：本用例不更新门店，固定返回空。
func (*platformOrderManagementRepo) UpdatePlatformStore(context.Context, string, string, string, model.ManagedStore, string) (*model.ManagedStore, error) {
	return nil, nil
}

// SetPlatformStoreStatus 测试仓储桩：本用例不变更门店状态，固定返回空。
func (*platformOrderManagementRepo) SetPlatformStoreStatus(context.Context, string, string, string, uint, string) (*model.ManagedStore, error) {
	return nil, nil
}

// CreatePlatformManagedUser 测试仓储桩：本用例不创建用户，固定返回空。
func (*platformOrderManagementRepo) CreatePlatformManagedUser(context.Context, string, string, model.ManagedUser, string, []string, []string, string) (*model.ManagedUser, error) {
	return nil, nil
}

// UpdatePlatformManagedUser 测试仓储桩：本用例不更新用户，固定返回空。
func (*platformOrderManagementRepo) UpdatePlatformManagedUser(context.Context, string, string, string, string, string, string, string) (*model.ManagedUser, error) {
	return nil, nil
}

// SetPlatformManagedUserStatus 测试仓储桩：本用例不变更用户状态，固定返回空。
func (*platformOrderManagementRepo) SetPlatformManagedUserStatus(context.Context, string, string, string, uint, string) (*model.ManagedUser, error) {
	return nil, nil
}

// ResetPlatformManagedUserPassword 测试仓储桩：本用例不重置密码，固定返回成功。
func (*platformOrderManagementRepo) ResetPlatformManagedUserPassword(context.Context, string, string, string, string, string) error {
	return nil
}

// ReplacePlatformManagedUserRoles 测试仓储桩：本用例不替换用户角色，固定返回空。
func (*platformOrderManagementRepo) ReplacePlatformManagedUserRoles(context.Context, string, string, string, []string, string) (*model.ManagedUser, error) {
	return nil, nil
}

// ReplacePlatformManagedUserStores 测试仓储桩：本用例不替换用户门店，固定返回空。
func (*platformOrderManagementRepo) ReplacePlatformManagedUserStores(context.Context, string, string, string, []string, string) (*model.ManagedUser, error) {
	return nil, nil
}

type platformOrderPort struct{ actors []orderService.Actor }

// record 测试辅助：记录服务调用时传入的操作者。
func (p *platformOrderPort) record(actor orderService.Actor) { p.actors = append(p.actors, actor) }

// GetOrder 测试服务桩：记录操作者并返回指定 ID 的空订单。
func (p *platformOrderPort) GetOrder(_ context.Context, actor orderService.Actor, _, orderID string) (model.OrderDetail, error) {
	p.record(actor)
	return model.OrderDetail{ID: orderID, Items: []model.OrderLine{}}, nil
}

// CreateOrder 测试服务桩：记录操作者并返回固定的新建订单结果。
func (p *platformOrderPort) CreateOrder(_ context.Context, actor orderService.Actor, _, _ string, _ orderService.CreateOrderInput) (model.OrderCreateResult, error) {
	p.record(actor)
	return model.OrderCreateResult{Order: model.Order{ID: "order-1"}}, nil
}

// SetOrderHeld 测试服务桩：记录操作者并回传挂单状态。
func (p *platformOrderPort) SetOrderHeld(_ context.Context, actor orderService.Actor, _, orderID string, held bool) (model.OrderHeldResult, error) {
	p.record(actor)
	return model.OrderHeldResult{OrderID: orderID, Held: held}, nil
}

// TransitionOrder 测试服务桩：记录操作者并回传目标状态。
func (p *platformOrderPort) TransitionOrder(_ context.Context, actor orderService.Actor, _, orderID, status string) (model.OrderTransitionResult, error) {
	p.record(actor)
	return model.OrderTransitionResult{OrderID: orderID, ToStatus: status}, nil
}

// AddOrderItems 测试服务桩：记录操作者并返回加菜结果。
func (p *platformOrderPort) AddOrderItems(_ context.Context, actor orderService.Actor, _, orderID, _ string, _ []orderService.CreateOrderItemInput) (model.OrderAddItemsResult, error) {
	p.record(actor)
	return model.OrderAddItemsResult{OrderID: orderID}, nil
}

// QuoteOrder 测试服务桩：记录操作者并返回空试算。
func (p *platformOrderPort) QuoteOrder(_ context.Context, actor orderService.Actor, _ string, _ orderService.QuoteOrderInput) (model.OrderQuote, error) {
	p.record(actor)
	return model.OrderQuote{Lines: []model.OrderQuoteLine{}}, nil
}

// ReturnOrderItem 测试服务桩：记录操作者并返回退菜结果。
func (p *platformOrderPort) ReturnOrderItem(_ context.Context, actor orderService.Actor, _, orderID, itemID string, quantity uint, _, _ string) (model.OrderReturnItemResult, error) {
	p.record(actor)
	return model.OrderReturnItemResult{OrderID: orderID, OrderItemID: itemID, Quantity: quantity}, nil
}

type platformOrderEnvelope struct {
	Code int `json:"code"`
}

// platformOrderCall 测试辅助：发起平台订单 HTTP 请求，可选带幂等键。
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

// TestPlatformOrderRoutesUseOnlyTrustedPlatformActor 验证平台订单路由只使用可信的平台管理员与目标租户操作者。
func TestPlatformOrderRoutesUseOnlyTrustedPlatformActor(t *testing.T) {
	port := &platformOrderPort{}
	managementRepo := &platformOrderManagementRepo{}
	management, _ := identity.NewPlatformManagementService(managementRepo)
	server := ghttp.GetServer("platform-order-http-test")
	server.SetPort(0)
	server.SetDumpRouterMap(false)
	server.Use(appMiddleware.RequestContext, appMiddleware.HandlerResponse)
	server.Group(apiBase, func(group *ghttp.RouterGroup) {
		group.Middleware(appMiddleware.PlatformAuthenticator(platformOrderAuth{}), appMiddleware.TargetTenant(platformOrderTenantResolver{tenant: &model.ManagedTenant{ID: testTenantID, Status: 1}}))
		group.Bind(NewV1(port, management))
	})
	if err := server.Start(); err != nil {
		t.Fatal(err)
	}
	defer server.Shutdown()
	base := "http://127.0.0.1:" + strconv.Itoa(server.GetListenedPort()) + apiBase + "/platform/tenants/" + testTenantID + "/stores/" + testStoreID + "/orders"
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
