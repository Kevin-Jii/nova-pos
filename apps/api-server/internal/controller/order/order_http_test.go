package order

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"testing"
	"time"

	"api-server/internal/model"
	"api-server/internal/service/identity"
	appMiddleware "api-server/internal/service/middleware"
	orderService "api-server/internal/service/order"

	"github.com/gogf/gf/v2/net/ghttp"
)

// apiBase 是测试服务器挂载的接口根路径，与生产路由分组（.env 的 NOVA_API_PREFIX + NOVA_API_VERSION）保持一致。
const apiBase = "/nova/pos/v1"

type orderHTTPAuthenticator struct{}

// Authenticate 测试用认证：有效令牌返回固定用户；token 为 unselected 时表示未选门店。
func (orderHTTPAuthenticator) Authenticate(_ context.Context, token string) (*identity.AccessClaims, error) {
	claims := &identity.AccessClaims{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	if token == "unselected" {
		claims.StoreID = ""
	}
	return claims, nil
}

type orderHTTPAuthorization struct {
	allowed     bool
	read        bool
	modify      bool
	transitions bool
	returns     bool
}

// GetAuthorization 测试用授权：按开关返回下单、改单、流转和退货等权限。
func (a *orderHTTPAuthorization) GetAuthorization(context.Context, string, string) (identity.Authorization, error) {
	permissions := []string{}
	if a.allowed {
		permissions = append(permissions, orderService.PermissionCreate)
	}
	if a.read {
		permissions = append(permissions, orderService.PermissionRead)
	}
	if a.modify {
		permissions = append(permissions, orderService.PermissionModify)
	}
	if a.transitions {
		permissions = append(permissions, orderService.PermissionConfirm, orderService.PermissionComplete, orderService.PermissionCancel)
	}
	if a.returns {
		permissions = append(permissions, orderService.PermissionReturn)
	}
	return identity.Authorization{Permissions: permissions, Stores: []model.StoreScope{{StoreID: "store-1"}}}, nil
}

type orderHTTPRepository struct {
	publication *model.MenuPublication
	commands    []model.OrderCreateCommand
	listCalls   []orderService.ListOrdersQuery
	listTenant  string
	listStore   string
}

// LoadPublication 测试仓储：返回内存中的菜单发布版本。
func (r *orderHTTPRepository) LoadPublication(context.Context, string, string, string) (*model.MenuPublication, error) {
	return r.publication, nil
}

// LoadStorePricingRules 测试仓储：默认不收服务费和打包费，也不抹零。
func (r *orderHTTPRepository) LoadStorePricingRules(context.Context, string, string) (model.StorePricingRules, error) {
	return model.StorePricingRules{RoundingMode: model.StoreRoundingModeNone}, nil
}

// LoadDiningSession 测试仓储：把任意会话视为已开台堂食桌。
func (r *orderHTTPRepository) LoadDiningSession(_ context.Context, _, _, sessionID string) (*model.DiningSession, error) {
	if sessionID == "" || sessionID == "missing" {
		return nil, nil
	}
	if sessionID == "closed" {
		return &model.DiningSession{ID: sessionID, TableID: "table-1", Status: model.DiningSessionClosed, ServiceMode: model.DiningServiceDineIn}, nil
	}
	if sessionID == "pack" {
		return &model.DiningSession{ID: sessionID, TableID: "table-pack", Status: model.DiningSessionOpen, ServiceMode: model.DiningServiceTakeaway}, nil
	}
	return &model.DiningSession{ID: sessionID, TableID: "table-1", Status: model.DiningSessionOpen, ServiceMode: model.DiningServiceDineIn}, nil
}

// ListHeldOrders 测试仓储：返回一张固定挂单。
func (r *orderHTTPRepository) ListHeldOrders(context.Context, string, string) ([]model.HeldOrder, error) {
	return []model.HeldOrder{{ID: "order-held", OrderNo: "H-1", OrderType: model.OrderTypeTakeaway, TotalAmount: 500, ItemCount: 1}}, nil
}

// GetOrder 测试仓储：返回固定的空订单详情。
func (r *orderHTTPRepository) GetOrder(context.Context, string, string, string) (*model.OrderDetail, error) {
	return &model.OrderDetail{ID: "order-1", OrderNo: "A-1", Status: model.OrderStatusConfirmed, TotalAmount: 1800, Items: []model.OrderLine{}}, nil
}

// ListOrders 测试仓储：记录查询范围并返回一张订单。
func (r *orderHTTPRepository) ListOrders(_ context.Context, tenantID, storeID string, query orderService.ListOrdersQuery) (model.OrderPage, error) {
	r.listCalls = append(r.listCalls, query)
	r.listTenant, r.listStore = tenantID, storeID
	return model.OrderPage{Items: []model.OrderSummary{{ID: "order-1", OrderNo: "A-1", OrderType: model.OrderTypeTakeaway, Source: model.OrderSourcePOS, Status: model.OrderStatusConfirmed, TotalAmount: 1800, CreatedAt: time.Date(2026, 12, 3, 2, 0, 0, 0, time.UTC)}}, Page: query.Page, PageSize: query.PageSize, Total: 1}, nil
}

// LoadStoreCalendar 测试仓储：返回上海时区和凌晨 4 点切换。
func (r *orderHTTPRepository) LoadStoreCalendar(context.Context, string, string) (*orderService.StoreCalendar, error) {
	return &orderService.StoreCalendar{Timezone: "Asia/Shanghai", Cutoff: "04:00:00"}, nil
}

// CreateOrder 测试仓储：记录建单命令并回填订单号。
func (r *orderHTTPRepository) CreateOrder(_ context.Context, command model.OrderCreateCommand) (model.OrderCreateResult, error) {
	r.commands = append(r.commands, command)
	command.Order.OrderNo = "O-" + command.Order.ID
	return model.OrderCreateResult{Order: command.Order}, nil
}

// SetOrderHeld 测试仓储：按命令返回挂单或取消挂单结果。
func (r *orderHTTPRepository) SetOrderHeld(_ context.Context, command model.OrderHeldCommand) (model.OrderHeldResult, error) {
	return model.OrderHeldResult{OrderID: command.OrderID, Held: command.Held}, nil
}

// TransitionOrder 测试仓储：按命令返回从草稿转到目标状态的结果。
func (r *orderHTTPRepository) TransitionOrder(_ context.Context, command model.OrderTransitionCommand) (model.OrderTransitionResult, error) {
	return model.OrderTransitionResult{OrderID: command.OrderID, FromStatus: model.OrderStatusDraft, ToStatus: command.ToStatus}, nil
}

// LoadOrderModificationContext 测试仓储：返回固定的草稿订单改单上下文。
func (r *orderHTTPRepository) LoadOrderModificationContext(context.Context, string, string, string) (*model.OrderModificationContext, error) {
	return &model.OrderModificationContext{OrderID: "order-1", MenuPublicationID: "publication-1", Status: model.OrderStatusDraft}, nil
}

// AddOrderItems 测试仓储：按命令返回加菜结果，批次号固定为 2。
func (r *orderHTTPRepository) AddOrderItems(_ context.Context, command model.OrderAddItemsCommand) (model.OrderAddItemsResult, error) {
	return model.OrderAddItemsResult{OrderID: command.OrderID, BatchNo: 2, AddedItems: command.Items}, nil
}

// ReturnOrderItem 测试仓储：按命令返回退菜结果及固定金额。
func (r *orderHTTPRepository) ReturnOrderItem(_ context.Context, command model.OrderReturnItemCommand) (model.OrderReturnItemResult, error) {
	return model.OrderReturnItemResult{ReturnID: "return-1", OrderID: command.OrderID, OrderItemID: command.OrderItemID, Quantity: command.Quantity, CumulativeQuantity: command.Quantity, ReturnAmount: 250, ItemStatus: "returned"}, nil
}

type orderHTTPEnvelope struct {
	Code int             `json:"code"`
	Data json.RawMessage `json:"data"`
}

// TestOrderHTTPCreateAuthenticationHeaderAndMapping 验证创建订单接口的认证、请求头映射和入参转换。
func TestOrderHTTPCreateAuthenticationHeaderAndMapping(t *testing.T) {
	snapshot := model.MenuSnapshot{SchemaVersion: 2, StoreID: "store-1", Version: 1, Categories: []model.DraftMenuCategory{{Products: []model.DraftMenuProduct{{
		ID: "product-1", Code: "coffee", Name: "Coffee", ProductType: "standard",
		SKUs:       []model.DraftMenuSKU{{ID: "sku-1", Code: "hot", Name: "Hot", FinalPriceAmount: 250, Available: true, SpecValueIDs: []string{}}},
		SpecGroups: []model.DraftMenuSpecGroup{}, ModifierGroups: []model.DraftMenuModifierGroup{},
	}}}}}
	snapshotJSON, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	repository := &orderHTTPRepository{publication: &model.MenuPublication{ID: "publication-1", TenantID: "tenant-1", StoreID: "store-1", Snapshot: snapshotJSON}}
	authorization := &orderHTTPAuthorization{allowed: true}
	service, err := orderService.NewService(repository, authorization)
	if err != nil {
		t.Fatal(err)
	}
	authorization.modify = true
	authorization.transitions = true
	authorization.returns = true
	server := ghttp.GetServer("order-http-test")
	server.SetPort(0)
	server.SetDumpRouterMap(false)
	server.Use(appMiddleware.RequestContext, appMiddleware.HandlerResponse)
	server.Group(apiBase, func(group *ghttp.RouterGroup) {
		group.Group("/", func(protected *ghttp.RouterGroup) {
			protected.Middleware(appMiddleware.Authenticator(orderHTTPAuthenticator{}))
			protected.Bind(NewV1(service, nil))
		})
	})
	if err = server.Start(); err != nil {
		t.Fatal(err)
	}
	defer server.Shutdown()
	base := "http://127.0.0.1:" + strconv.Itoa(server.GetListenedPort())
	body := `{"orderType":"takeaway","publicationId":"publication-1","guestCount":1,"note":"counter","items":[{"skuId":"sku-1","quantity":2,"note":"hot","modifiers":[],"combo":[]}]}`

	if status, out := orderHTTPCall(t, base, "", "key-unauth", body); status != http.StatusUnauthorized || out.Code != 10002 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	if status, out := orderHTTPCall(t, base, "unselected", "key-unselected", body); status != http.StatusForbidden || out.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	if status, out := orderHTTPCallAt(t, base, "store-2", "selected", "key-cross", body); status != http.StatusForbidden || out.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	if status, out := orderHTTPCall(t, base, "selected", "", body); status != http.StatusBadRequest || out.Code != 10001 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}

	held := []byte(`{"held":true}`)
	status, out := orderHTTPPatch(t, base, "store-1", "order-1", "selected", held)
	if status != http.StatusOK || out.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	var heldResult model.OrderHeldResult
	if err := json.Unmarshal(out.Data, &heldResult); err != nil || heldResult.OrderID != "order-1" || !heldResult.Held {
		t.Fatalf("测试未通过：参数1=%s，参数2=%v", out.Data, err)
	}
	addBody := `{"items":[{"skuId":"sku-1","quantity":1,"note":"extra","modifiers":[],"combo":[]}]}`
	status, out = orderHTTPAddItems(t, base, "store-1", "order-1", "selected", "add-1", addBody)
	if status != http.StatusOK || out.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	var added model.OrderAddItemsResult
	if err := json.Unmarshal(out.Data, &added); err != nil || added.OrderID != "order-1" || added.BatchNo != 2 || len(added.AddedItems) != 1 || added.AddedItems[0].TotalAmount != 250 {
		t.Fatalf("测试未通过：参数1=%s，参数2=%v", out.Data, err)
	}
	if status, out := orderHTTPAddItems(t, base, "store-1", "order-1", "selected", "", addBody); status != http.StatusBadRequest || out.Code != 10001 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	returnBody := `{"quantity":1,"reason":"customer request"}`
	status, out = orderHTTPReturnItem(t, base, "store-1", "order-1", "item-1", "selected", "return-1", returnBody)
	if status != http.StatusOK || out.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	var returned model.OrderReturnItemResult
	if err := json.Unmarshal(out.Data, &returned); err != nil || returned.ReturnID != "return-1" || returned.ReturnAmount != 250 || returned.ItemStatus != "returned" {
		t.Fatalf("测试未通过：参数1=%s，参数2=%v", out.Data, err)
	}
	if status, out := orderHTTPReturnItem(t, base, "store-1", "order-1", "item-1", "selected", "", returnBody); status != http.StatusBadRequest || out.Code != 10001 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	authorization.returns = false
	if status, out := orderHTTPReturnItem(t, base, "store-1", "order-1", "item-1", "selected", "return-denied", returnBody); status != http.StatusForbidden || out.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	authorization.modify = false
	if status, out := orderHTTPPatch(t, base, "store-1", "order-1", "selected", []byte(`{"held":false}`)); status != http.StatusForbidden || out.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	status, out = orderHTTPStatusPatch(t, base, "store-1", "order-1", "selected", []byte(`{"status":"confirmed"}`))
	if status != http.StatusOK || out.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	var transitioned model.OrderTransitionResult
	if err := json.Unmarshal(out.Data, &transitioned); err != nil || transitioned.OrderID != "order-1" || transitioned.FromStatus != model.OrderStatusDraft || transitioned.ToStatus != model.OrderStatusConfirmed {
		t.Fatalf("测试未通过：参数1=%s，参数2=%v", out.Data, err)
	}
	authorization.transitions = false
	if status, out := orderHTTPStatusPatch(t, base, "store-1", "order-1", "selected", []byte(`{"status":"completed"}`)); status != http.StatusForbidden || out.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	if status, out := orderHTTPCall(t, base, "selected", "key-empty", `{"orderType":"takeaway","publicationId":"publication-1","guestCount":1,"items":[]}`); status != http.StatusBadRequest || out.Code != 10001 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}

	status, out = orderHTTPCall(t, base, "selected", "create-1", body)
	if status != http.StatusOK || out.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	var result model.OrderCreateResult
	if err = json.Unmarshal(out.Data, &result); err != nil {
		t.Fatal(err)
	}
	if result.Order.StoreID != "store-1" || result.Order.OrderType != model.OrderTypeTakeaway || result.Order.FulfillmentType != model.OrderTypeTakeaway || result.Order.TotalAmount != 500 || len(result.Order.Items) != 1 {
		t.Fatalf("测试未通过：参数1=%#v", result)
	}
	if len(repository.commands) != 1 || repository.commands[0].RequestID != "create-1" || repository.commands[0].Order.Note != "counter" || repository.commands[0].Order.Items[0].Note != "hot" || len(repository.commands[0].RequestSHA256) != 64 {
		t.Fatalf("测试未通过：参数1=%#v", repository.commands)
	}

	authorization.allowed = false
	if status, out = orderHTTPCall(t, base, "selected", "key-revoked", body); status != http.StatusForbidden || out.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	if len(repository.commands) != 1 {
		t.Fatalf("测试未通过：参数1=%d", len(repository.commands))
	}
	authorization.allowed = true
	dineIn := `{"orderType":"dine_in","publicationId":"publication-1","guestCount":1,"items":[{"skuId":"sku-1","quantity":1}]}`
	if status, out := orderHTTPCall(t, base, "selected", "dine-missing", dineIn); status != http.StatusBadRequest || out.Code != 10001 {
		t.Fatalf("堂食缺少桌台：%d %#v", status, out)
	}
	closed := `{"orderType":"dine_in","sessionId":"closed","publicationId":"publication-1","guestCount":1,"items":[{"skuId":"sku-1","quantity":1}]}`
	if status, out := orderHTTPCall(t, base, "selected", "dine-closed", closed); status != http.StatusConflict || out.Code != 10005 {
		t.Fatalf("堂食未开台：%d %#v", status, out)
	}
	packed := `{"orderType":"dine_in","sessionId":"pack","publicationId":"publication-1","guestCount":1,"items":[{"skuId":"sku-1","quantity":1}]}`
	if status, out := orderHTTPCall(t, base, "selected", "dine-pack", packed); status != http.StatusConflict || out.Code != 10005 {
		t.Fatalf("外带桌不能堂食：%d %#v", status, out)
	}
	if status, out := orderHTTPGet(t, base, "store-1", "orders/held", "selected"); status != http.StatusForbidden || out.Code != 10003 {
		t.Fatalf("挂单列表未授权：%d %#v", status, out)
	}
	authorization.read = true
	status, out = orderHTTPGet(t, base, "store-1", "orders/held", "selected")
	if status != http.StatusOK || out.Code != 0 {
		t.Fatalf("挂单列表：%d %#v", status, out)
	}
	var heldList model.HeldOrderList
	if err = json.Unmarshal(out.Data, &heldList); err != nil || len(heldList.Items) != 1 || heldList.Items[0].ID != "order-held" || heldList.Items[0].OrderType != model.OrderTypeTakeaway {
		t.Fatalf("挂单列表数据：%s %v", out.Data, err)
	}
}

// TestOrderHistoryHTTPFiltersAndStoreIsolation 验证历史订单列表和详情走已选门店，跨门店被拒绝。
func TestOrderHistoryHTTPFiltersAndStoreIsolation(t *testing.T) {
	repository := &orderHTTPRepository{}
	authorization := &orderHTTPAuthorization{read: true}
	service, err := orderService.NewService(repository, authorization)
	if err != nil {
		t.Fatal(err)
	}
	server := ghttp.GetServer("order-history-http-test")
	server.SetPort(0)
	server.SetDumpRouterMap(false)
	server.Use(appMiddleware.RequestContext, appMiddleware.HandlerResponse)
	server.Group(apiBase, func(group *ghttp.RouterGroup) {
		group.Group("/", func(protected *ghttp.RouterGroup) {
			protected.Middleware(appMiddleware.Authenticator(orderHTTPAuthenticator{}))
			protected.Bind(NewV1(service, nil))
		})
	})
	if err = server.Start(); err != nil {
		t.Fatal(err)
	}
	defer server.Shutdown()
	base := "http://127.0.0.1:" + strconv.Itoa(server.GetListenedPort())
	query := "orders?orderNo=A1&createdFrom=2026-12-03T00:00:00Z&createdTo=2026-12-03T12:00:00Z&businessDay=2026-12-03&status=confirmed&payment=unpaid&cashierId=user-1&tableId=table-1&source=pos&incomplete=true&held=false&page=2&pageSize=10"
	if status, out := orderHTTPGet(t, base, "store-1", query, ""); status != http.StatusUnauthorized || out.Code != 10002 {
		t.Fatalf("未登录=%d %#v", status, out)
	}
	if status, out := orderHTTPGet(t, base, "store-2", "orders", "selected"); status != http.StatusForbidden || out.Code != 10003 || len(repository.listCalls) != 0 {
		t.Fatalf("跨门店=%d %#v 调用=%d", status, out, len(repository.listCalls))
	}
	status, out := orderHTTPGet(t, base, "store-1", query, "selected")
	if status != http.StatusOK || out.Code != 0 {
		t.Fatalf("列表=%d %#v", status, out)
	}
	var page model.OrderPage
	if err = json.Unmarshal(out.Data, &page); err != nil || page.Page != 2 || page.PageSize != 10 || page.Total != 1 || page.Items[0].ID != "order-1" || page.Items[0].BusinessDay != "2026-12-03" || page.Items[0].PaymentStatus != model.OrderPaymentUnpaid {
		t.Fatalf("列表数据=%s %v", out.Data, err)
	}
	if repository.listTenant != "tenant-1" || repository.listStore != "store-1" || len(repository.listCalls) != 1 {
		t.Fatalf("查询身份=%s %s %#v", repository.listTenant, repository.listStore, repository.listCalls)
	}
	got := repository.listCalls[0]
	if got.OrderNoPrefix != "A1" || got.Status != model.OrderStatusConfirmed || got.PaymentStatus != model.OrderPaymentUnpaid || got.CashierID != "user-1" || got.TableID != "table-1" || got.Source != model.OrderSourcePOS || !got.Incomplete || got.Held == nil || *got.Held || got.Page != 2 || got.PageSize != 10 {
		t.Fatalf("筛选=%#v", got)
	}
	if status, out = orderHTTPGet(t, base, "store-1", "orders?payment=wire", "selected"); status != http.StatusBadRequest || out.Code != 10001 {
		t.Fatalf("非法支付筛选=%d %#v", status, out)
	}
	status, out = orderHTTPGet(t, base, "store-1", "orders/order-1", "selected")
	if status != http.StatusOK || out.Code != 0 {
		t.Fatalf("详情=%d %#v", status, out)
	}
	var detail model.OrderDetail
	if err = json.Unmarshal(out.Data, &detail); err != nil || detail.ID != "order-1" || detail.Payment.Status != model.OrderPaymentUnpaid || detail.Events == nil || detail.Returns == nil || detail.Refund.Refunds == nil {
		t.Fatalf("详情数据=%s %v", out.Data, err)
	}
	authorization.read = false
	if status, out = orderHTTPGet(t, base, "store-1", "orders", "selected"); status != http.StatusForbidden || out.Code != 10003 {
		t.Fatalf("无读权限=%d %#v", status, out)
	}
}

// orderHTTPGet 测试辅助：发起已登录的 GET 请求并解析信封。
func orderHTTPGet(t *testing.T, base, storeID, suffix, token string) (int, orderHTTPEnvelope) {
	t.Helper()
	request, err := http.NewRequest(http.MethodGet, base+apiBase+"/stores/"+storeID+"/"+suffix, nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Authorization", "Bearer "+token)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	encoded, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	var envelope orderHTTPEnvelope
	if err = json.Unmarshal(encoded, &envelope); err != nil {
		t.Fatalf("测试未通过：参数1=%s，参数2=%v", encoded, err)
	}
	return response.StatusCode, envelope
}

// orderHTTPReturnItem 测试辅助：发起退菜 HTTP 请求，可选带幂等键。
func orderHTTPReturnItem(t *testing.T, base, storeID, orderID, itemID, token, key, body string) (int, orderHTTPEnvelope) {
	t.Helper()
	request, err := http.NewRequest(http.MethodPost, base+apiBase+"/stores/"+storeID+"/orders/"+orderID+"/items/"+itemID+"/returns", bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+token)
	if key != "" {
		request.Header.Set("Idempotency-Key", key)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	encoded, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	var envelope orderHTTPEnvelope
	if err = json.Unmarshal(encoded, &envelope); err != nil {
		t.Fatalf("测试未通过：参数1=%s，参数2=%v", encoded, err)
	}
	return response.StatusCode, envelope
}

// orderHTTPAddItems 测试辅助：发起加菜 HTTP 请求，可选带幂等键。
func orderHTTPAddItems(t *testing.T, base, storeID, orderID, token, key, body string) (int, orderHTTPEnvelope) {
	t.Helper()
	request, err := http.NewRequest(http.MethodPost, base+apiBase+"/stores/"+storeID+"/orders/"+orderID+"/items", bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set("Authorization", "Bearer "+token)
	if key != "" {
		request.Header.Set("Idempotency-Key", key)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	encoded, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	var envelope orderHTTPEnvelope
	if err = json.Unmarshal(encoded, &envelope); err != nil {
		t.Fatalf("测试未通过：参数1=%s，参数2=%v", encoded, err)
	}
	return response.StatusCode, envelope
}

// orderHTTPStatusPatch 测试辅助：发起订单状态变更的 PATCH 请求。
func orderHTTPStatusPatch(t *testing.T, base, storeID, orderID, token string, body []byte) (int, orderHTTPEnvelope) {
	t.Helper()
	return orderHTTPPatchAt(t, base, storeID, orderID, "status", token, body)
}

// orderHTTPPatch 测试辅助：发起订单挂起状态的 PATCH 请求。
func orderHTTPPatch(t *testing.T, base, storeID, orderID, token string, body []byte) (int, orderHTTPEnvelope) {
	t.Helper()
	return orderHTTPPatchAt(t, base, storeID, orderID, "held", token, body)
}

// orderHTTPPatchAt 测试辅助：对订单指定动作路径发起 PATCH 请求并解析响应。
func orderHTTPPatchAt(t *testing.T, base, storeID, orderID, action, token string, body []byte) (int, orderHTTPEnvelope) {
	t.Helper()
	request, err := http.NewRequest(http.MethodPatch, base+apiBase+"/stores/"+storeID+"/orders/"+orderID+"/"+action, bytes.NewReader(body))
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
	encoded, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	var envelope orderHTTPEnvelope
	if err = json.Unmarshal(encoded, &envelope); err != nil {
		t.Fatalf("测试未通过：参数1=%s，参数2=%v", encoded, err)
	}
	return response.StatusCode, envelope
}

// orderHTTPCall 测试辅助：向默认门店发起创建订单请求。
func orderHTTPCall(t *testing.T, base, token, key, body string) (int, orderHTTPEnvelope) {
	t.Helper()
	return orderHTTPCallAt(t, base, "store-1", token, key, body)
}

// orderHTTPCallAt 测试辅助：向指定门店发起创建订单请求，可选带幂等键。
func orderHTTPCallAt(t *testing.T, base, storeID, token, key, body string) (int, orderHTTPEnvelope) {
	t.Helper()
	request, err := http.NewRequest(http.MethodPost, base+apiBase+"/stores/"+storeID+"/orders", bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	if key != "" {
		request.Header.Set("Idempotency-Key", key)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	encoded, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	var envelope orderHTTPEnvelope
	if err = json.Unmarshal(encoded, &envelope); err != nil {
		t.Fatalf("测试未通过：参数1=%s，参数2=%v", encoded, err)
	}
	return response.StatusCode, envelope
}
