package order

import (
	"context"
	"encoding/json"
	"testing"

	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/identity"

	"github.com/gogf/gf/v2/errors/gerror"
)

type scanMark struct {
	OrderID string
	Batch   uint
	Source  bool
}

type scanFake struct {
	fakeRepo
	replayID string
	appendID string
	session  *model.DiningSession
	marks    []scanMark
	sources  []string
	decision model.OrderAcceptanceResult
	decErr   error
	decCalls []model.OrderAcceptanceCommand
}

func (f *scanFake) LoadLatestPublication(context.Context, string, string) (*model.MenuPublication, error) {
	return f.publication, nil
}

func (f *scanFake) EnsureGuestDiningSession(_ context.Context, session model.DiningSession) (*model.DiningSession, error) {
	if f.session != nil {
		copy := *f.session
		return &copy, nil
	}
	session.ID = "session-1"
	session.TableID = "table-1"
	f.session = &session
	copy := session
	return &copy, nil
}

func (f *scanFake) MarkOrderSource(_ context.Context, _, _, orderID string) error {
	f.sources = append(f.sources, orderID)
	return nil
}

func (f *scanFake) LookupCompletedOrderID(context.Context, string, string, string) (string, error) {
	return f.replayID, nil
}

func (f *scanFake) FindAppendableScanOrder(context.Context, string, string, string) (string, error) {
	return f.appendID, nil
}

func (f *scanFake) MarkScanAcceptancePending(_ context.Context, _, _, orderID string, batch uint, markSource bool) error {
	f.marks = append(f.marks, scanMark{OrderID: orderID, Batch: batch, Source: markSource})
	return nil
}

func (f *scanFake) DecideOrderAcceptance(_ context.Context, command model.OrderAcceptanceCommand) (model.OrderAcceptanceResult, error) {
	f.decCalls = append(f.decCalls, command)
	if f.decErr != nil {
		return model.OrderAcceptanceResult{}, f.decErr
	}
	if f.decision.OrderID == "" {
		f.decision = model.OrderAcceptanceResult{OrderID: command.OrderID, AcceptanceStatus: model.OrderAcceptanceAccepted, Status: model.OrderStatusConfirmed}
	}
	return f.decision, nil
}

func (f *scanFake) GetOrder(ctx context.Context, tenantID, storeID, orderID string) (*model.OrderDetail, error) {
	f.getScopes = append(f.getScopes, scopeCall{TenantID: tenantID, StoreID: storeID, OrderID: orderID})
	if f.detail != nil && (f.detail.ID == orderID || f.detail.ID == "") {
		copy := *f.detail
		copy.ID = orderID
		return &copy, nil
	}
	if len(f.commands) == 0 {
		return nil, nil
	}
	order := f.commands[len(f.commands)-1].Order
	status := model.OrderStatusDraft
	if len(f.transitionCommands) > 0 {
		status = model.OrderStatusConfirmed
	}
	acceptance := model.OrderAcceptanceNone
	var pending uint
	for _, mark := range f.marks {
		if mark.OrderID == order.ID {
			acceptance = model.OrderAcceptancePending
			pending = mark.Batch
		}
	}
	lines := make([]model.OrderLine, 0, len(order.Items))
	for _, item := range order.Items {
		lines = append(lines, model.OrderLine{ID: item.ID, BatchNo: pending, ProductName: item.ProductName, SKUName: item.SKUName, Quantity: item.Quantity, Amount: item.TotalAmount})
	}
	return &model.OrderDetail{
		ID: order.ID, OrderNo: order.OrderNo, Status: status, Source: model.OrderSourceQROrder,
		AcceptanceStatus: acceptance, PendingBatchNo: pending, TableID: "table-1",
		SubtotalAmount: order.SubtotalAmount, TotalAmount: order.TotalAmount, Items: lines, Note: order.Note,
	}, nil
}

func scanMenu() *model.MenuPublication {
	snapshot := model.MenuSnapshot{SchemaVersion: 2, StoreID: "store-1", Version: 1, Categories: []model.DraftMenuCategory{{Products: []model.DraftMenuProduct{{
		ID: "product-1", Code: "tea", Name: "茉莉绿茶", ProductType: "standard",
		SKUs: []model.DraftMenuSKU{{ID: "sku-1", Code: "cup", Name: "标准", FinalPriceAmount: 1000, Available: true}},
	}}}}}
	encoded, _ := json.Marshal(snapshot)
	return &model.MenuPublication{ID: "publication-1", TenantID: "tenant-1", StoreID: "store-1", Snapshot: encoded}
}

func newScanService(t *testing.T, repo *scanFake) *Service {
	t.Helper()
	auth := &fakeAuth{result: identity.Authorization{Permissions: []string{PermissionCreate, PermissionConfirm, PermissionCancel, PermissionModify}, Stores: []model.StoreScope{{StoreID: "store-1"}}}}
	repo.publication = scanMenu()
	service, err := NewService(repo, auth)
	if err != nil {
		t.Fatal(err)
	}
	return service
}

func TestCreatePublicOrderConfirmsAndMarksPending(t *testing.T) {
	repo := &scanFake{}
	service := newScanService(t, repo)
	order, err := service.CreatePublicOrder(context.Background(), "tenant-1", "store-1", "table-1", "req-1", PublicOrderInput{GuestCount: 2, Items: []PublicOrderItemInput{{SKUID: "sku-1", Quantity: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	if order.Status != "pending_payment" || order.FulfillmentStatus != "pending_accept" || order.AcceptanceStatus != model.OrderAcceptancePending || order.PayStatus != "unpaid" {
		t.Fatalf("顾客状态=%+v", order)
	}
	if len(repo.commands) != 1 || len(repo.transitionCommands) != 1 || repo.transitionCommands[0].ToStatus != model.OrderStatusConfirmed {
		t.Fatalf("创建=%d 确认=%v", len(repo.commands), repo.transitionCommands)
	}
	if len(repo.sources) != 1 || len(repo.marks) != 1 || !repo.marks[0].Source || repo.marks[0].Batch != 1 {
		t.Fatalf("来源=%v 待接单=%+v", repo.sources, repo.marks)
	}
	if order.PayableAmount != 1000 || order.LatestBatchNo != 1 {
		t.Fatalf("金额或批次=%+v", order)
	}
}

func TestCreatePublicOrderAppendsSameTableBatch(t *testing.T) {
	repo := &scanFake{appendID: "order-1", fakeRepo: fakeRepo{modification: &model.OrderModificationContext{OrderID: "order-1", MenuPublicationID: "publication-1", Status: model.OrderStatusConfirmed}}}
	repo.detail = &model.OrderDetail{ID: "order-1", Status: model.OrderStatusConfirmed, TableID: "table-1", AcceptanceStatus: model.OrderAcceptancePending, PendingBatchNo: 2, TotalAmount: 2000, SubtotalAmount: 2000, Items: []model.OrderLine{{ID: "line-1", BatchNo: 1, Quantity: 1, Amount: 1000}, {ID: "line-2", BatchNo: 2, Quantity: 1, Amount: 1000}}}
	service := newScanService(t, repo)
	order, err := service.CreatePublicOrder(context.Background(), "tenant-1", "store-1", "table-1", "req-2", PublicOrderInput{GuestCount: 2, Items: []PublicOrderItemInput{{SKUID: "sku-1", Quantity: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(repo.commands) != 0 || len(repo.addCommands) != 1 || repo.addCommands[0].OrderID != "order-1" {
		t.Fatalf("加菜=%+v 开单=%d", repo.addCommands, len(repo.commands))
	}
	if len(repo.marks) != 1 || repo.marks[0].Source || repo.marks[0].Batch != 2 {
		t.Fatalf("批次标记=%+v", repo.marks)
	}
	if order.FulfillmentStatus != "pending_accept" || order.LatestBatchNo != 2 {
		t.Fatalf("加菜结果=%+v", order)
	}
}

func TestCreatePublicOrderReplaysIdempotencyWithoutNewBatch(t *testing.T) {
	repo := &scanFake{replayID: "order-9"}
	repo.detail = &model.OrderDetail{ID: "order-9", Status: model.OrderStatusConfirmed, TableID: "table-1", AcceptanceStatus: model.OrderAcceptanceAccepted, TotalAmount: 1000, Items: []model.OrderLine{{ID: "line-1", BatchNo: 1, Quantity: 1, Amount: 1000}}}
	service := newScanService(t, repo)
	order, err := service.CreatePublicOrder(context.Background(), "tenant-1", "store-1", "table-1", "req-1", PublicOrderInput{GuestCount: 2, Items: []PublicOrderItemInput{{SKUID: "sku-1", Quantity: 1}}})
	if err != nil {
		t.Fatal(err)
	}
	if len(repo.commands) != 0 || len(repo.addCommands) != 0 || len(repo.marks) != 0 {
		t.Fatalf("重放不应再写单：开单=%d 加菜=%d 标记=%d", len(repo.commands), len(repo.addCommands), len(repo.marks))
	}
	if order.ID != "order-9" || order.FulfillmentStatus != "accepted" || order.Status != "pending_payment" {
		t.Fatalf("重放结果=%+v", order)
	}
}

func TestPublicFulfillmentStatusMapsKitchenAndReject(t *testing.T) {
	cases := []struct {
		detail model.OrderDetail
		want   string
	}{
		{model.OrderDetail{Status: model.OrderStatusConfirmed, AcceptanceStatus: model.OrderAcceptancePending}, "pending_accept"},
		{model.OrderDetail{Status: model.OrderStatusConfirmed, AcceptanceStatus: model.OrderAcceptanceAccepted}, "accepted"},
		{model.OrderDetail{Status: model.OrderStatusPreparing, AcceptanceStatus: model.OrderAcceptanceAccepted}, "preparing"},
		{model.OrderDetail{Status: model.OrderStatusReady, AcceptanceStatus: model.OrderAcceptanceAccepted}, "served"},
		{model.OrderDetail{Status: model.OrderStatusCanceled, AcceptanceStatus: model.OrderAcceptanceRejected}, "rejected"},
		{model.OrderDetail{Status: model.OrderStatusCanceled}, "cancelled"},
	}
	for _, item := range cases {
		if got := publicFulfillmentStatus(&item.detail); got != item.want {
			t.Fatalf("%s/%s => %s，期望 %s", item.detail.Status, item.detail.AcceptanceStatus, got, item.want)
		}
	}
}

func TestAcceptanceBlocksKitchenUntilAccepted(t *testing.T) {
	if !acceptanceBlocksKitchen(model.OrderAcceptancePending, model.OrderStatusPreparing) || !acceptanceBlocksKitchen(model.OrderAcceptancePending, model.OrderStatusReady) || !acceptanceBlocksKitchen(model.OrderAcceptancePending, model.OrderStatusCompleted) {
		t.Fatal("待接单应拦住制作、出餐和完成")
	}
	if acceptanceBlocksKitchen(model.OrderAcceptancePending, model.OrderStatusCanceled) || acceptanceBlocksKitchen(model.OrderAcceptanceAccepted, model.OrderStatusPreparing) || acceptanceBlocksKitchen(model.OrderAcceptanceNone, model.OrderStatusPreparing) {
		t.Fatal("取消、已接单和收银台订单不应被接单拦住")
	}
	repo := &fakeRepo{detail: &model.OrderDetail{ID: "order-1", Status: model.OrderStatusConfirmed, AcceptanceStatus: model.OrderAcceptancePending}}
	auth := &fakeAuth{result: identity.Authorization{Permissions: []string{PermissionConfirm}, Stores: []model.StoreScope{{StoreID: "store-1"}}}}
	service, err := NewService(repo, auth)
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.TransitionOrder(context.Background(), Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}, "store-1", "order-1", model.OrderStatusPreparing)
	if gerror.Code(err).Code() != consts.CodeConflict.Code() || len(repo.transitionCommands) != 0 {
		t.Fatalf("待接单流转=%v 次数=%d", err, len(repo.transitionCommands))
	}
}

func TestDecideOrderAcceptanceRequiresReasonAndPermission(t *testing.T) {
	repo := &scanFake{}
	service := newScanService(t, repo)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	_, err := service.DecideOrderAcceptance(context.Background(), actor, "store-1", "order-1", "reject", "", "idem-1")
	if gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("空原因=%v", err)
	}
	limited := &fakeAuth{result: identity.Authorization{Permissions: []string{PermissionRead}, Stores: []model.StoreScope{{StoreID: "store-1"}}}}
	denied, err := NewService(repo, limited)
	if err != nil {
		t.Fatal(err)
	}
	_, err = denied.DecideOrderAcceptance(context.Background(), actor, "store-1", "order-1", "accept", "", "idem-2")
	if gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("无接单权限=%v", err)
	}
	result, err := service.DecideOrderAcceptance(context.Background(), actor, "store-1", "order-1", "accept", "", "idem-3")
	if err != nil || result.AcceptanceStatus != model.OrderAcceptanceAccepted || len(repo.decCalls) != 1 || repo.decCalls[0].Decision != "accept" {
		t.Fatalf("接单=%+v %v 次数=%d", result, err, len(repo.decCalls))
	}
	repo.decErr = fail(consts.CodeConflict, "订单已收款，不能拒单，请走退款")
	_, err = service.DecideOrderAcceptance(context.Background(), actor, "store-1", "order-1", "reject", "卖完了", "idem-4")
	if gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("已收款拒单=%v", err)
	}
}
