package order

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/identity"
	"github.com/gogf/gf/v2/errors/gerror"
)

type fakeAuth struct {
	result identity.Authorization
	calls  int
}

// GetAuthorization 测试用授权：记录调用次数并返回预设授权。
func (f *fakeAuth) GetAuthorization(context.Context, string, string) (identity.Authorization, error) {
	f.calls++
	return f.result, nil
}

type fakeRepo struct {
	publication        *model.MenuPublication
	rules              model.StorePricingRules
	modification       *model.OrderModificationContext
	commands           []model.OrderCreateCommand
	heldCommands       []model.OrderHeldCommand
	transitionCommands []model.OrderTransitionCommand
	addCommands        []model.OrderAddItemsCommand
	returnCommands     []model.OrderReturnItemCommand
	sessions           map[string]*model.DiningSession
	heldOrders         []model.HeldOrder
	listCalls          []listCall
	listPage           model.OrderPage
	calendar           *StoreCalendar
	calendarMissing    bool
	detail             *model.OrderDetail
	getScopes          []scopeCall
}

type listCall struct {
	TenantID string
	StoreID  string
	Query    ListOrdersQuery
}

type scopeCall struct {
	TenantID string
	StoreID  string
	OrderID  string
}

// LoadPublication 测试仓储：返回预设的菜单发布快照。
func (f *fakeRepo) LoadPublication(context.Context, string, string, string) (*model.MenuPublication, error) {
	return f.publication, nil
}

// LoadStorePricingRules 测试仓储：返回预设的门店计价规则，未设置时不收费、不抹零。
func (f *fakeRepo) LoadStorePricingRules(context.Context, string, string) (model.StorePricingRules, error) {
	rules := f.rules
	if rules.RoundingMode == "" {
		rules.RoundingMode = model.StoreRoundingModeNone
	}
	return rules, nil
}

// LoadDiningSession 测试仓储：返回预设会话；未预设时视为已开台的堂食桌。
func (f *fakeRepo) LoadDiningSession(_ context.Context, _, _, sessionID string) (*model.DiningSession, error) {
	if f.sessions != nil {
		session, ok := f.sessions[sessionID]
		if !ok || session == nil {
			return nil, nil
		}
		copy := *session
		return &copy, nil
	}
	return &model.DiningSession{ID: sessionID, TableID: "table-1", Status: model.DiningSessionOpen, ServiceMode: model.DiningServiceDineIn}, nil
}

// ListHeldOrders 测试仓储：返回预设挂单。
func (f *fakeRepo) ListHeldOrders(context.Context, string, string) ([]model.HeldOrder, error) {
	if f.heldOrders == nil {
		return []model.HeldOrder{}, nil
	}
	return f.heldOrders, nil
}

// GetOrder 测试仓储：返回固定的已确认订单详情，并记录租户和门店。
func (f *fakeRepo) GetOrder(_ context.Context, tenantID, storeID, orderID string) (*model.OrderDetail, error) {
	f.getScopes = append(f.getScopes, scopeCall{TenantID: tenantID, StoreID: storeID, OrderID: orderID})
	if f.detail != nil {
		copy := *f.detail
		return &copy, nil
	}
	return &model.OrderDetail{ID: "order-1", OrderNo: "O1", Status: model.OrderStatusConfirmed, TotalAmount: 2800, Items: []model.OrderLine{{ID: "item-1", ProductName: "番茄牛腩", SKUName: "标准", Quantity: 1, Amount: 2800}}}, nil
}

// ListOrders 测试仓储：记录查询范围并返回预设分页。
func (f *fakeRepo) ListOrders(_ context.Context, tenantID, storeID string, query ListOrdersQuery) (model.OrderPage, error) {
	f.listCalls = append(f.listCalls, listCall{TenantID: tenantID, StoreID: storeID, Query: query})
	page := f.listPage
	if page.Items == nil {
		page.Items = []model.OrderSummary{}
	}
	page.Page, page.PageSize = query.Page, query.PageSize
	return page, nil
}

// LoadStoreCalendar 测试仓储：返回预设营业日，未预设时使用上海时区和 04:00 切换。
func (f *fakeRepo) LoadStoreCalendar(context.Context, string, string) (*StoreCalendar, error) {
	if f.calendarMissing {
		return nil, nil
	}
	if f.calendar != nil {
		copy := *f.calendar
		return &copy, nil
	}
	return &StoreCalendar{Timezone: "Asia/Shanghai", Cutoff: "04:00:00"}, nil
}

// CreateOrder 测试仓储：记录创建命令并原样返回订单。
func (f *fakeRepo) CreateOrder(_ context.Context, command model.OrderCreateCommand) (model.OrderCreateResult, error) {
	f.commands = append(f.commands, command)
	return model.OrderCreateResult{Order: command.Order}, nil
}

// SetOrderHeld 测试仓储：记录挂单命令并返回挂单结果。
func (f *fakeRepo) SetOrderHeld(_ context.Context, command model.OrderHeldCommand) (model.OrderHeldResult, error) {
	f.heldCommands = append(f.heldCommands, command)
	return model.OrderHeldResult{OrderID: command.OrderID, Held: command.Held}, nil
}

// TransitionOrder 测试仓储：记录状态迁移命令并返回迁移结果。
func (f *fakeRepo) TransitionOrder(_ context.Context, command model.OrderTransitionCommand) (model.OrderTransitionResult, error) {
	f.transitionCommands = append(f.transitionCommands, command)
	return model.OrderTransitionResult{OrderID: command.OrderID, FromStatus: model.OrderStatusDraft, ToStatus: command.ToStatus}, nil
}

// LoadOrderModificationContext 测试仓储：返回固定的改单上下文。
func (f *fakeRepo) LoadOrderModificationContext(context.Context, string, string, string) (*model.OrderModificationContext, error) {
	if f.modification != nil {
		copy := *f.modification
		return &copy, nil
	}
	return &model.OrderModificationContext{OrderID: "order-1", MenuPublicationID: "publication-1", Status: model.OrderStatusDraft}, nil
}

// AddOrderItems 测试仓储：记录加菜命令并返回服务层按同一公式算出的金额。
func (f *fakeRepo) AddOrderItems(_ context.Context, command model.OrderAddItemsCommand) (model.OrderAddItemsResult, error) {
	f.addCommands = append(f.addCommands, command)
	return model.OrderAddItemsResult{OrderID: command.OrderID, BatchNo: 2, AddedItems: command.Items, SubtotalAmount: command.SubtotalAmount, DiscountAmount: command.DiscountAmount, ServiceChargeAmount: command.ServiceChargeAmount, PackagingFeeAmount: command.PackagingFeeAmount, TaxAmount: command.TaxAmount, RoundingAmount: command.RoundingAmount, TotalAmount: command.TotalAmount}, nil
}

// ReturnOrderItem 测试仓储：记录退菜命令并返回固定退菜金额。
func (f *fakeRepo) ReturnOrderItem(_ context.Context, command model.OrderReturnItemCommand) (model.OrderReturnItemResult, error) {
	f.returnCommands = append(f.returnCommands, command)
	return model.OrderReturnItemResult{OrderID: command.OrderID, OrderItemID: command.OrderItemID, Quantity: command.Quantity, ReturnAmount: 100}, nil
}

// testSnapshot 测试辅助：构造含规格、加料和套餐的菜单快照。
func testSnapshot(t *testing.T) *model.MenuPublication {
	t.Helper()
	snapshot := model.MenuSnapshot{SchemaVersion: 2, StoreID: "store-1", Version: 1, Categories: []model.DraftMenuCategory{{Products: []model.DraftMenuProduct{{
		ID: "product-1", Code: "burger", Name: "Burger", ProductType: "combo",
		SKUs:           []model.DraftMenuSKU{{ID: "sku-1", Code: "large", Name: "Large", FinalPriceAmount: 1000, Available: true, SpecValueIDs: []string{"value-1"}}},
		SpecGroups:     []model.DraftMenuSpecGroup{{ID: "spec-1", Code: "size", Name: "Size", Values: []model.DraftMenuSpecValue{{ID: "value-1", Code: "large", Name: "Large"}}}},
		ModifierGroups: []model.DraftMenuModifierGroup{{ID: "mg-1", Code: "sauce", Name: "Sauce", MinSelect: 1, MaxSelect: 2, AllowRepeat: true, Modifiers: []model.DraftMenuModifier{{ID: "mod-1", Code: "hot", Name: "Hot", PriceAmount: 50}}}},
		Combo:          &model.DraftMenuCombo{ID: "combo-1", Groups: []model.DraftMenuComboGroup{{ID: "cg-1", Name: "Drink", MinSelect: 1, MaxSelect: 1, Options: []model.DraftMenuComboOption{{ID: "opt-1", SKUID: "drink-1", Code: "cola", Name: "Cola", ProductCode: "drink", ProductName: "Drink", Available: true, PriceDeltaAmount: 100}}}}},
	}}}}}
	encoded, err := jsonMarshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	return &model.MenuPublication{ID: "publication-1", TenantID: "tenant-1", StoreID: "store-1", Snapshot: encoded}
}

// 封装在这个小型辅助函数中，使夹具体现为领域数据，而不是 JSON 操作细节。
func jsonMarshal(v any) ([]byte, error) { return json.Marshal(v) }

// newTestService 测试辅助：构造带内存仓储和固定授权的订单服务。
func newTestService(t *testing.T) (*Service, *fakeAuth, *fakeRepo) {
	t.Helper()
	auth := &fakeAuth{result: identity.Authorization{Permissions: []string{PermissionCreate}, Stores: []model.StoreScope{{StoreID: "store-1"}}}}
	repo := &fakeRepo{publication: testSnapshot(t)}
	service, err := NewService(repo, auth)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	service.newID = func() string { n++; return "id-" + strconv.Itoa(n) }
	service.now = func() time.Time { return time.Unix(123, 0) }
	return service, auth, repo
}

// validInput 测试辅助：返回一份合法的创建订单入参。
func validInput() CreateOrderInput {
	return CreateOrderInput{OrderType: model.OrderTypeDineIn, SessionID: "session-1", PublicationID: "publication-1", GuestCount: 2, Note: " kitchen ", Items: []CreateOrderItemInput{{SKUID: "sku-1", Quantity: 2, Note: "line", Modifiers: []ModifierSelectionInput{{GroupID: "mg-1", ModifierID: "mod-1", Quantity: 2}}, Combo: []ComboSelectionInput{{GroupID: "cg-1", OptionID: "opt-1", Quantity: 1}}}}}
}

// testActor 返回测试用的租户门店操作者。
func testActor() Actor { return Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"} }

// TestGetOrderRequiresReadPermission 验证查询订单必须具备读权限，缺少权限时拒绝。
func TestGetOrderRequiresReadPermission(t *testing.T) {
	service, auth, _ := newTestService(t)
	auth.result.Permissions = []string{PermissionRead}
	result, err := service.GetOrder(context.Background(), testActor(), "store-1", "order-1")
	if err != nil || result.ID != "order-1" || len(result.Items) != 1 || result.Items[0].ProductName != "番茄牛腩" {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", result, err)
	}
	if _, err = service.GetOrder(context.Background(), testActor(), "store-1", " "); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	auth.result.Permissions = []string{PermissionCreate}
	if _, err = service.GetOrder(context.Background(), testActor(), "store-1", "order-1"); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
}

// TestPayableOrderLinesOmitReturnedDishes 验证计费行会排除已退菜或已取消的明细。
func TestPayableOrderLinesOmitReturnedDishes(t *testing.T) {
	lines, err := payableOrderLines([]orderItemRow{
		{ID: "keep", ProductName: "番茄牛腩", SKUName: "标准", Quantity: 2, TotalAmount: 2000, Status: "partially_returned"},
		{ID: "gone", ProductName: "米饭", SKUName: "标准", Quantity: 1, TotalAmount: 300, Status: "returned"},
	}, []returnedLine{{OrderItemID: "keep", Quantity: 1, Amount: 1000}})
	if err != nil || len(lines) != 1 || lines[0].Quantity != 1 || lines[0].Amount != 1000 || lines[0].ProductName != "番茄牛腩" {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", lines, err)
	}
	if _, err = payableOrderLines([]orderItemRow{{ID: "bad", Quantity: 1, TotalAmount: 100, Status: "active"}}, []returnedLine{{OrderItemID: "bad", Quantity: 2, Amount: 0}}); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
}

// TestReturnOrderItemRequiresPermissionAndValidReason 验证退菜需要相应权限，且必须提供合法原因。
func TestReturnOrderItemRequiresPermissionAndValidReason(t *testing.T) {
	service, auth, _ := newTestService(t)
	auth.result.Permissions = []string{PermissionReturn}
	result, err := service.ReturnOrderItem(context.Background(), testActor(), "store-1", "order-1", "item-1", 1, "wrong dish", "return-1")
	if err != nil || result.Quantity != 1 || result.ReturnAmount != 100 {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", result, err)
	}
	if _, err = service.ReturnOrderItem(context.Background(), testActor(), "store-1", "order-1", "item-1", 1, " ", "return-2"); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	auth.result.Permissions = []string{PermissionModify}
	if _, err = service.ReturnOrderItem(context.Background(), testActor(), "store-1", "order-1", "item-1", 1, "wrong dish", "return-3"); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
}

// TestAddOrderItemsPricesFromOriginalPublicationAndRequiresModify 验证加菜按原发布菜单计价，且必须具备改单权限。
func TestAddOrderItemsPricesFromOriginalPublicationAndRequiresModify(t *testing.T) {
	service, auth, _ := newTestService(t)
	auth.result.Permissions = []string{PermissionModify}
	result, err := service.AddOrderItems(context.Background(), testActor(), "store-1", "order-1", "add-1", validInput().Items)
	if err != nil || result.BatchNo != 2 || len(result.AddedItems) != 1 || result.AddedItems[0].TotalAmount != 2400 {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", result, err)
	}
	auth.result.Permissions = []string{PermissionCreate}
	if _, err = service.AddOrderItems(context.Background(), testActor(), "store-1", "order-1", "add-2", validInput().Items); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
}

// TestTransitionOrderSelectsPermissionAndRejectsInvalidTarget 验证状态迁移会按目标状态选择权限，并拒绝非法目标状态。
func TestTransitionOrderSelectsPermissionAndRejectsInvalidTarget(t *testing.T) {
	service, auth, _ := newTestService(t)
	cases := []struct {
		status, permission string
	}{
		{model.OrderStatusConfirmed, PermissionConfirm},
		{model.OrderStatusPreparing, PermissionConfirm},
		{model.OrderStatusReady, PermissionConfirm},
		{model.OrderStatusCompleted, PermissionComplete},
		{model.OrderStatusCanceled, PermissionCancel},
	}
	for _, tc := range cases {
		t.Run(tc.status, func(t *testing.T) {
			auth.result.Permissions = []string{tc.permission}
			result, err := service.TransitionOrder(context.Background(), testActor(), "store-1", "order-1", tc.status)
			if err != nil || result.ToStatus != tc.status {
				t.Fatalf("测试未通过：参数1=%#v，参数2=%v", result, err)
			}
		})
	}
	auth.result.Permissions = []string{PermissionConfirm}
	if _, err := service.TransitionOrder(context.Background(), testActor(), "store-1", "order-1", model.OrderStatusCompleted); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	if _, err := service.TransitionOrder(context.Background(), testActor(), "store-1", "order-1", "draft"); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
}

// TestSetOrderHeldRequiresModifyPermissionAndSelectedStore 验证挂单必须具备改单权限且绑定当前选择的门店。
func TestSetOrderHeldRequiresModifyPermissionAndSelectedStore(t *testing.T) {
	service, auth, _ := newTestService(t)
	auth.result.Permissions = []string{PermissionModify}
	result, err := service.SetOrderHeld(context.Background(), testActor(), "store-1", "order-1", true)
	if err != nil || result.OrderID != "order-1" || !result.Held {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", result, err)
	}
	if _, err = service.SetOrderHeld(context.Background(), testActor(), "store-other", "order-1", false); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	auth.result.Permissions = []string{PermissionCreate}
	if _, err = service.SetOrderHeld(context.Background(), testActor(), "store-1", "order-1", false); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
}

// TestCreateOrderPricesAndSnapshotsFromPublication 验证创建订单会按发布菜单计价并生成商品快照。
func TestCreateOrderPricesAndSnapshotsFromPublication(t *testing.T) {
	service, _, repo := newTestService(t)
	result, err := service.CreateOrder(context.Background(), testActor(), "store-1", "request-1", validInput())
	if err != nil {
		t.Fatal(err)
	}
	item := result.Order.Items[0]
	// 每个订购单位：1000 + 2*50 + 100；行项目数量为 2。
	if item.UnitPriceAmount != 1000 || item.ModifierAmount != 200 || item.ComboDeltaAmount != 200 || item.TotalAmount != 2400 || result.Order.SubtotalAmount != 2400 || result.Order.TotalAmount != 2400 {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%#v", item, result.Order)
	}
	if len(item.SpecSnapshot) != 1 || item.SpecSnapshot[0].ValueID != "value-1" || item.DiscountAmount != 0 || result.Order.DiscountAmount != 0 {
		t.Fatalf("测试未通过：参数1=%#v", item)
	}
	if len(repo.commands) != 1 || len(repo.commands[0].RequestSHA256) != 64 || repo.commands[0].RequestID != "request-1" {
		t.Fatalf("测试未通过：参数1=%#v", repo.commands)
	}
}

// TestCreateOrderRejectsIllegalSelections 验证非法规格、加料或套餐选择在创建订单时会被拒绝。
func TestCreateOrderRejectsIllegalSelections(t *testing.T) {
	service, _, repo := newTestService(t)
	cases := []struct {
		name   string
		mutate func(*CreateOrderInput)
	}{
		{"unknown modifier", func(in *CreateOrderInput) { in.Items[0].Modifiers[0].ModifierID = "bad" }},
		{"modifier over max", func(in *CreateOrderInput) { in.Items[0].Modifiers[0].Quantity = 3 }},
		{"unknown combo option", func(in *CreateOrderInput) { in.Items[0].Combo[0].OptionID = "bad" }},
		{"unavailable combo option", func(in *CreateOrderInput) {
			var snapshot model.MenuSnapshot
			_ = json.Unmarshal(repo.publication.Snapshot, &snapshot)
			snapshot.Categories[0].Products[0].Combo.Groups[0].Options[0].Available = false
			repo.publication.Snapshot, _ = json.Marshal(snapshot)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := validInput()
			tc.mutate(&in)
			_, err := service.CreateOrder(context.Background(), testActor(), "store-1", "request-1", in)
			if gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
				t.Fatalf("测试未通过：参数1=%v", err)
			}
			repo.publication = testSnapshot(t)
		})
	}
}

// TestPlatformActorBypassesTenantAuthorizationAndPropagatesToEveryMutation 验证平台管理员不走租户授权，且身份会传递到每一次写操作。
func TestPlatformActorBypassesTenantAuthorizationAndPropagatesToEveryMutation(t *testing.T) {
	service, auth, repo := newTestService(t)
	actor := Actor{TenantID: "tenant-1", PlatformAdminID: "01J00000000000000000000000", StoreID: "store-1"}
	if _, err := service.CreateOrder(context.Background(), actor, "store-1", "platform-create", validInput()); err != nil {
		t.Fatal(err)
	}
	if _, err := service.SetOrderHeld(context.Background(), actor, "store-1", "order-1", true); err != nil {
		t.Fatal(err)
	}
	if _, err := service.TransitionOrder(context.Background(), actor, "store-1", "order-1", model.OrderStatusConfirmed); err != nil {
		t.Fatal(err)
	}
	if _, err := service.AddOrderItems(context.Background(), actor, "store-1", "order-1", "platform-add", validInput().Items); err != nil {
		t.Fatal(err)
	}
	if _, err := service.ReturnOrderItem(context.Background(), actor, "store-1", "order-1", "item-1", 1, "平台退菜", "platform-return"); err != nil {
		t.Fatal(err)
	}
	if auth.calls != 0 {
		t.Fatalf("平台 actor 不得查询租户授权：%d", auth.calls)
	}
	created := repo.commands[0]
	if created.PlatformActorID != actor.PlatformAdminID || created.Order.CreatedBy != "" || created.Order.PlatformCreatedBy != actor.PlatformAdminID || created.Order.Items[0].CreatedBy != "" || created.Order.Items[0].PlatformCreatedBy != actor.PlatformAdminID {
		t.Fatalf("平台创建身份传播错误：%+v", created)
	}
	for name, got := range map[string]struct{ tenant, platform string }{
		"hold":       {repo.heldCommands[0].ActorID, repo.heldCommands[0].PlatformActorID},
		"transition": {repo.transitionCommands[0].ActorID, repo.transitionCommands[0].PlatformActorID},
		"add":        {repo.addCommands[0].ActorID, repo.addCommands[0].PlatformActorID},
		"return":     {repo.returnCommands[0].ActorID, repo.returnCommands[0].PlatformActorID},
	} {
		if got.tenant != "" || got.platform != actor.PlatformAdminID {
			t.Fatalf("%s 平台身份传播错误：%+v", name, got)
		}
	}
	if repo.addCommands[0].Items[0].CreatedBy != "" || repo.addCommands[0].Items[0].PlatformCreatedBy != actor.PlatformAdminID {
		t.Fatalf("平台加菜 creator 错误：%+v", repo.addCommands[0].Items[0])
	}
}

// TestOrderRejectsMissingMixedMalformedAndMismatchedPlatformActors 验证缺少身份、身份混用、格式错误或租户不匹配的操作者都会被拒绝。
func TestOrderRejectsMissingMixedMalformedAndMismatchedPlatformActors(t *testing.T) {
	service, auth, repo := newTestService(t)
	actors := []Actor{
		{TenantID: "tenant-1", StoreID: "store-1"},
		{TenantID: "tenant-1", UserID: "user-1", PlatformAdminID: "01J00000000000000000000000", StoreID: "store-1"},
		{TenantID: "tenant-1", PlatformAdminID: "short", StoreID: "store-1"},
		{TenantID: "tenant-1", PlatformAdminID: "01J00000000000000000000000", StoreID: "store-2"},
	}
	for _, actor := range actors {
		if _, err := service.CreateOrder(context.Background(), actor, "store-1", "rejected", validInput()); err == nil {
			t.Fatalf("非法 actor 应拒绝：%+v", actor)
		}
	}
	if auth.calls != 0 || len(repo.commands) != 0 {
		t.Fatalf("非法 actor 不得进入授权或仓储：auth=%d commands=%d", auth.calls, len(repo.commands))
	}
}

// TestCreateOrderAuthorizationIsFreshAndSelectedStoreBound 验证创建订单每次都会刷新授权，并且只能操作当前选择的门店。
func TestCreateOrderAuthorizationIsFreshAndSelectedStoreBound(t *testing.T) {
	service, auth, repo := newTestService(t)
	if _, err := service.CreateOrder(context.Background(), Actor{TenantID: "tenant-1", UserID: "user-1"}, "store-1", "r1", validInput()); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	if _, err := service.CreateOrder(context.Background(), testActor(), "store-2", "r2", validInput()); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	if len(repo.commands) != 0 || auth.calls != 0 {
		t.Fatalf("测试未通过")
	}
	if _, err := service.CreateOrder(context.Background(), testActor(), "store-1", "r3", validInput()); err != nil {
		t.Fatal(err)
	}
	auth.result.Permissions = nil
	if _, err := service.CreateOrder(context.Background(), testActor(), "store-1", "r4", validInput()); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	if auth.calls != 2 {
		t.Fatalf("测试未通过：参数1=%d", auth.calls)
	}
}

// TestTakeawayTableOrderKeepsSessionAndQuickSaleRejectsIt 验证打包桌台订单保留就餐会话，而快餐订单拒绝携带会话。
func TestTakeawayTableOrderKeepsSessionAndQuickSaleRejectsIt(t *testing.T) {
	service, _, repo := newTestService(t)
	in := validInput()
	in.OrderType = model.OrderTypeTakeaway
	in.SessionID = "session-pack"
	repo.sessions = map[string]*model.DiningSession{"session-pack": {ID: "session-pack", TableID: "table-pack", Status: model.DiningSessionOpen, ServiceMode: model.DiningServiceTakeaway}}
	if _, err := service.CreateOrder(context.Background(), testActor(), "store-1", "pack-1", in); err != nil {
		t.Fatal(err)
	}
	if repo.commands[0].Order.OrderType != model.OrderTypeTakeaway || repo.commands[0].Order.DiningSessionID != "session-pack" || repo.commands[0].Order.FulfillmentType != model.OrderTypeTakeaway {
		t.Fatalf("打包订单应保留会话：%+v", repo.commands[0].Order)
	}
	in = validInput()
	in.OrderType = model.OrderTypeQuickSale
	in.SessionID = "session-1"
	if _, err := service.CreateOrder(context.Background(), testActor(), "store-1", "quick-1", in); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("快餐订单不得绑定桌台：%v", err)
	}
}

// TestCreateOrderNormalizesHashAndUsesRuneLimits 验证创建订单会规范化入参并按字符数计算幂等哈希与长度上限。
func TestCreateOrderNormalizesHashAndUsesRuneLimits(t *testing.T) {
	service, _, repo := newTestService(t)
	in := validInput()
	in.Items[0].Modifiers = []ModifierSelectionInput{{GroupID: "mg-1", ModifierID: "mod-1", Quantity: 1}}
	in.Items[0].Combo = []ComboSelectionInput{{GroupID: "cg-1", OptionID: "opt-1", Quantity: 1}}
	if _, err := service.CreateOrder(context.Background(), testActor(), "store-1", "r1", in); err != nil {
		t.Fatal(err)
	}
	first := repo.commands[0].RequestSHA256
	in.Items[0].SKUID = " sku-1 "
	in.PublicationID = " publication-1 "
	in.Items[0].Modifiers[0].GroupID = " mg-1 "
	if _, err := service.CreateOrder(context.Background(), testActor(), "store-1", "r2", in); err != nil {
		t.Fatal(err)
	}
	if repo.commands[1].RequestSHA256 != first {
		t.Fatalf("测试未通过")
	}
	in = validInput()
	in.Note = strings.Repeat("中", 1001)
	if _, err := service.CreateOrder(context.Background(), testActor(), "store-1", "r3", in); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
}

// TestDineInRequiresAnOpenTable 验证堂食拒绝未绑定、未开台、非堂食或没有桌台的会话。
func TestDineInRequiresAnOpenTable(t *testing.T) {
	service, _, repo := newTestService(t)
	repo.sessions = map[string]*model.DiningSession{
		"missing": nil,
		"closed":  {ID: "closed", TableID: "table-1", Status: model.DiningSessionClosed, ServiceMode: model.DiningServiceDineIn},
		"pack":    {ID: "pack", TableID: "table-pack", Status: model.DiningSessionOpen, ServiceMode: model.DiningServiceTakeaway},
		"notable": {ID: "notable", TableID: "", Status: model.DiningSessionOpen, ServiceMode: model.DiningServiceDineIn},
		"open":    {ID: "open", TableID: "table-1", Status: model.DiningSessionOpen, ServiceMode: model.DiningServiceDineIn},
	}
	in := validInput()
	in.SessionID = ""
	if _, err := service.CreateOrder(context.Background(), testActor(), "store-1", "dine-empty", in); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() || len(repo.commands) != 0 {
		t.Fatalf("未绑定桌台应拒绝：%v", err)
	}
	for _, sessionID := range []string{"missing", "closed", "pack", "notable"} {
		in.SessionID = sessionID
		_, err := service.CreateOrder(context.Background(), testActor(), "store-1", "dine-"+sessionID, in)
		if gerror.Code(err).Code() != consts.CodeConflict.Code() || len(repo.commands) != 0 {
			t.Fatalf("会话 %s 应拒绝堂食：%v commands=%d", sessionID, err, len(repo.commands))
		}
	}
	in.SessionID = "open"
	created, err := service.CreateOrder(context.Background(), testActor(), "store-1", "dine-open", in)
	if err != nil || created.Order.OrderType != model.OrderTypeDineIn || created.Order.DiningSessionID != "open" || created.Order.FulfillmentType != model.OrderTypeDineIn {
		t.Fatalf("已开台堂食应成功：%v %+v", err, created.Order)
	}
	counter := validInput()
	counter.OrderType = model.OrderTypeTakeaway
	counter.SessionID = ""
	packed, err := service.CreateOrder(context.Background(), testActor(), "store-1", "counter", counter)
	if err != nil || packed.Order.DiningSessionID != "" || packed.Order.FulfillmentType != model.OrderTypeTakeaway {
		t.Fatalf("柜台外带不应绑定桌台：%v %+v", err, packed.Order)
	}
}

// TestListHeldOrdersRequiresReadPermission 验证挂单列表只返回授权门店的草稿挂单。
func TestListHeldOrdersRequiresReadPermission(t *testing.T) {
	service, auth, repo := newTestService(t)
	repo.heldOrders = []model.HeldOrder{{ID: "held-1", OrderNo: "H-1", OrderType: model.OrderTypeQuickSale, TotalAmount: 1800, ItemCount: 1}}
	if _, err := service.ListHeldOrders(context.Background(), testActor(), "store-1"); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("缺少读权限应拒绝：%v", err)
	}
	auth.result.Permissions = []string{PermissionRead}
	listed, err := service.ListHeldOrders(context.Background(), testActor(), "store-1")
	if err != nil || len(listed.Items) != 1 || listed.Items[0].ID != "held-1" || listed.Items[0].OrderType != model.OrderTypeQuickSale {
		t.Fatalf("挂单列表：%v %+v", err, listed)
	}
	if _, err = service.ListHeldOrders(context.Background(), testActor(), "store-2"); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("其他门店应拒绝：%v", err)
	}
}
