package order

import (
	"context"
	"strings"
	"testing"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

// TestClassifyPaymentStatusCoversRefundBeforePartial 验证已完成退款优先于部分支付和已付清。
func TestClassifyPaymentStatusCoversRefundBeforePartial(t *testing.T) {
	if got := ClassifyPaymentStatus(1000, 0, 0); got != model.OrderPaymentUnpaid {
		t.Fatalf("未支付=%s", got)
	}
	if got := ClassifyPaymentStatus(1000, 400, 0); got != model.OrderPaymentPartial {
		t.Fatalf("部分支付=%s", got)
	}
	if got := ClassifyPaymentStatus(1000, 1000, 0); got != model.OrderPaymentPaid {
		t.Fatalf("已付清=%s", got)
	}
	if got := ClassifyPaymentStatus(1000, 1000, 200); got != model.OrderPaymentRefunded {
		t.Fatalf("已退款=%s", got)
	}
}

// TestBusinessDayUsesStoreCutoff 验证切换点之前属于前一营业日，切换点本身属于新的一天。
func TestBusinessDayUsesStoreCutoff(t *testing.T) {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		t.Fatal(err)
	}
	before := time.Date(2026, 12, 3, 3, 59, 0, 0, loc)
	atCutoff := time.Date(2026, 12, 3, 4, 0, 0, 0, loc)
	day, err := BusinessDay(before, "Asia/Shanghai", "04:00:00")
	if err != nil || day != "2026-12-02" {
		t.Fatalf("切换前=%s %v", day, err)
	}
	day, err = BusinessDay(atCutoff, "Asia/Shanghai", "04:00:00")
	if err != nil || day != "2026-12-03" {
		t.Fatalf("切换点=%s %v", day, err)
	}
	start, end, err := BusinessDayRange("2026-12-03", "Asia/Shanghai", "04:00:00")
	if err != nil || !start.Equal(atCutoff) || !end.Equal(atCutoff.AddDate(0, 0, 1)) {
		t.Fatalf("区间=%s %s %v", start, end, err)
	}
	if _, _, err = BusinessDayRange("2026-13-01", "Asia/Shanghai", "04:00:00"); err == nil {
		t.Fatal("非法营业日应被拒绝")
	}
	if _, err = BusinessDay(before, "Not/AZone", "04:00:00"); err == nil {
		t.Fatal("非法时区应被拒绝")
	}
}

// TestListOrdersIsolatesTenantAndStore 验证列表只使用已认证租户和当前门店，跨门店不会查询仓储。
func TestListOrdersIsolatesTenantAndStore(t *testing.T) {
	service, auth, repo := newTestService(t)
	auth.result.Permissions = []string{PermissionRead}
	repo.listPage = model.OrderPage{Items: []model.OrderSummary{{
		ID: "order-1", OrderNo: "A1", TotalAmount: 1000, PaidAmount: 1000,
		CreatedAt: time.Date(2026, 12, 3, 2, 0, 0, 0, time.UTC),
	}}, Total: 1}
	page, err := service.ListOrders(context.Background(), testActor(), "store-1", ListOrdersInput{Page: 1, PageSize: 20, BusinessDay: "2026-12-03", OrderNo: " A1 "})
	if err != nil || page.Total != 1 || page.Items[0].BusinessDay != "2026-12-03" || page.Items[0].PaymentStatus != model.OrderPaymentPaid || page.Items[0].Source != model.OrderSourcePOS {
		t.Fatalf("列表=%#v %v", page, err)
	}
	if len(repo.listCalls) != 1 || repo.listCalls[0].TenantID != "tenant-1" || repo.listCalls[0].StoreID != "store-1" || repo.listCalls[0].Query.OrderNoPrefix != "A1" {
		t.Fatalf("查询范围=%#v", repo.listCalls)
	}
	start, end, err := BusinessDayRange("2026-12-03", "Asia/Shanghai", "04:00:00")
	if err != nil || repo.listCalls[0].Query.CreatedFrom == nil || !repo.listCalls[0].Query.CreatedFrom.Equal(start) || repo.listCalls[0].Query.CreatedToExclusive == nil || !repo.listCalls[0].Query.CreatedToExclusive.Equal(end) {
		t.Fatalf("营业日区间=%#v %v", repo.listCalls[0].Query, err)
	}
	if _, err = service.ListOrders(context.Background(), testActor(), "store-2", ListOrdersInput{Page: 1, PageSize: 20}); gerror.Code(err).Code() != consts.CodeForbidden.Code() || len(repo.listCalls) != 1 {
		t.Fatalf("跨门店=%v 调用=%d", err, len(repo.listCalls))
	}
	auth.result.Permissions = nil
	if _, err = service.ListOrders(context.Background(), testActor(), "store-1", ListOrdersInput{Page: 1, PageSize: 20}); gerror.Code(err).Code() != consts.CodeForbidden.Code() || len(repo.listCalls) != 1 {
		t.Fatalf("无读权限=%v", err)
	}
	auth.result.Permissions = []string{PermissionRead}
	other := Actor{TenantID: "tenant-2", UserID: "user-2", StoreID: "store-9"}
	auth.result.Stores = []model.StoreScope{{StoreID: "store-9"}}
	if _, err = service.ListOrders(context.Background(), other, "store-9", ListOrdersInput{Page: 1, PageSize: 20}); err != nil {
		t.Fatal(err)
	}
	if repo.listCalls[1].TenantID != "tenant-2" || repo.listCalls[1].StoreID != "store-9" {
		t.Fatalf("其他租户=%#v", repo.listCalls[1])
	}
}

// TestListOrdersRejectsBadFiltersAndEmptyRange 验证非法筛选会被拒绝，时间与营业日没有交集时不查询仓储。
func TestListOrdersRejectsBadFiltersAndEmptyRange(t *testing.T) {
	service, auth, repo := newTestService(t)
	auth.result.Permissions = []string{PermissionRead}
	held := true
	page, err := service.ListOrders(context.Background(), testActor(), "store-1", ListOrdersInput{
		Status: model.OrderStatusDraft, Payment: model.OrderPaymentUnpaid, Source: model.OrderSourceQROrder,
		CashierID: "user-1", TableID: "table-1", Incomplete: true, Held: &held, Page: 2, PageSize: 10,
	})
	if err != nil || len(repo.listCalls) != 1 || !repo.listCalls[0].Query.Incomplete || repo.listCalls[0].Query.Held == nil || !*repo.listCalls[0].Query.Held || repo.listCalls[0].Query.Page != 2 {
		t.Fatalf("合法筛选=%#v %v", repo.listCalls, err)
	}
	if page.Page != 2 || page.PageSize != 10 {
		t.Fatalf("分页=%#v", page)
	}
	cases := []ListOrdersInput{
		{Status: "archived", Page: 1, PageSize: 20},
		{Payment: "cash", Page: 1, PageSize: 20},
		{Source: "phone", Page: 1, PageSize: 20},
		{Incomplete: true, Status: model.OrderStatusCompleted, Page: 1, PageSize: 20},
		{OrderNo: strings.Repeat("n", 65), Page: 1, PageSize: 20},
		{Page: 0, PageSize: 101},
		{CreatedFrom: "昨天", Page: 1, PageSize: 20},
		{BusinessDay: "2026/12/03", Page: 1, PageSize: 20},
	}
	for _, input := range cases {
		if _, err = service.ListOrders(context.Background(), testActor(), "store-1", input); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
			t.Fatalf("应拒绝 %#v：%v", input, err)
		}
	}
	if len(repo.listCalls) != 1 {
		t.Fatalf("非法筛选不应查询仓储：%d", len(repo.listCalls))
	}
	empty, err := service.ListOrders(context.Background(), testActor(), "store-1", ListOrdersInput{
		BusinessDay: "2026-12-03", CreatedFrom: "2026-12-04T10:00:00+08:00", Page: 1, PageSize: 20,
	})
	if err != nil || empty.Total != 0 || len(empty.Items) != 0 || len(repo.listCalls) != 1 {
		t.Fatalf("空区间=%#v %v 调用=%d", empty, err, len(repo.listCalls))
	}
	repo.calendarMissing = true
	if _, err = service.ListOrders(context.Background(), testActor(), "store-1", ListOrdersInput{Page: 1, PageSize: 20}); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("缺少门店=%v", err)
	}
}

// TestGetOrderDecoratesHistoryAndKeepsPayableLines 验证详情保留结账行，并补上营业日、支付状态和时间线。
func TestGetOrderDecoratesHistoryAndKeepsPayableLines(t *testing.T) {
	service, auth, repo := newTestService(t)
	auth.result.Permissions = []string{PermissionRead}
	created := time.Date(2026, 12, 3, 2, 30, 0, 0, time.UTC)
	repo.detail = &model.OrderDetail{
		ID: "order-9", OrderNo: "H9", Status: model.OrderStatusCompleted, TotalAmount: 2000, Source: model.OrderSourcePOS,
		CreatedAt: created, Items: []model.OrderLine{{ID: "item-1", ProductName: "番茄牛腩", Quantity: 1, Amount: 2000}},
		Payment: model.OrderPaymentSummary{PaidAmount: 2000, RefundedAmount: 500, Payments: []model.CashPaymentTransaction{}},
		Refund:  model.OrderRefundSummary{CompletedAmount: 500, ReservedAmount: 500, Refunds: []model.CashRefund{}},
		Events:  []model.OrderTimelineEvent{{ID: "event-1", SequenceNo: 1, EventType: "order.created"}},
		Returns: []model.OrderItemReturnView{},
	}
	detail, err := service.GetOrder(context.Background(), testActor(), "store-1", "order-9")
	if err != nil || detail.Items[0].ProductName != "番茄牛腩" || detail.BusinessDay != "2026-12-03" || detail.Payment.Status != model.OrderPaymentRefunded || len(detail.Events) != 1 {
		t.Fatalf("详情=%#v %v", detail, err)
	}
	if len(repo.getScopes) != 1 || repo.getScopes[0].TenantID != "tenant-1" || repo.getScopes[0].StoreID != "store-1" || repo.getScopes[0].OrderID != "order-9" {
		t.Fatalf("查询范围=%#v", repo.getScopes)
	}
	if _, err = service.GetOrder(context.Background(), testActor(), "store-2", "order-9"); gerror.Code(err).Code() != consts.CodeForbidden.Code() || len(repo.getScopes) != 1 {
		t.Fatalf("跨门店详情=%v", err)
	}
}
