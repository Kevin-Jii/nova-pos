package order

import (
	"context"
	"testing"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

// TestCreateAndAddItemsUseTheSameStoreChargeFormula 验证创建订单和加菜按同一门店公式计算服务费、打包费和抹零。
func TestCreateAndAddItemsUseTheSameStoreChargeFormula(t *testing.T) {
	service, auth, repo := newTestService(t)
	repo.rules = model.StorePricingRules{ServiceChargeRateBasisPoints: 1000, PackagingFeeAmount: 300, RoundingMode: model.StoreRoundingModeRoundDownToYuan}
	created, err := service.CreateOrder(context.Background(), testActor(), "store-1", "request-fee", validInput())
	if err != nil {
		t.Fatal(err)
	}
	direct, err := applyStoreCharges(created.Order.SubtotalAmount, 0, 0, model.OrderTypeDineIn, repo.rules)
	if err != nil {
		t.Fatal(err)
	}
	if created.Order.SubtotalAmount != 2400 || created.Order.ServiceChargeAmount != direct.ServiceChargeAmount || created.Order.ServiceChargeAmount != 240 || created.Order.PackagingFeeAmount != 0 || created.Order.RoundingAmount != -40 || created.Order.TotalAmount != 2600 {
		t.Fatalf("堂食计价：%#v", created.Order)
	}
	takeaway := validInput()
	takeaway.OrderType = model.OrderTypeTakeaway
	takeaway.SessionID = ""
	packed, err := service.CreateOrder(context.Background(), testActor(), "store-1", "request-pack", takeaway)
	if err != nil {
		t.Fatal(err)
	}
	if packed.Order.ServiceChargeAmount != 0 || packed.Order.PackagingFeeAmount != 300 || packed.Order.RoundingAmount != 0 || packed.Order.TotalAmount != 2700 {
		t.Fatalf("外带计价：%#v", packed.Order)
	}
	quick := validInput()
	quick.OrderType = model.OrderTypeQuickSale
	quick.SessionID = ""
	sold, err := service.CreateOrder(context.Background(), testActor(), "store-1", "request-quick", quick)
	if err != nil {
		t.Fatal(err)
	}
	if sold.Order.FulfillmentType != model.OrderTypeTakeaway || sold.Order.ServiceChargeAmount != 0 || sold.Order.PackagingFeeAmount != 300 || sold.Order.TotalAmount != 2700 {
		t.Fatalf("快速收银应与外带共用打包费：%#v", sold.Order)
	}
	auth.result.Permissions = []string{PermissionModify}
	repo.modification = &model.OrderModificationContext{OrderID: "order-1", MenuPublicationID: "publication-1", Status: model.OrderStatusDraft, FulfillmentType: model.OrderTypeDineIn, SubtotalAmount: 2400}
	added, err := service.AddOrderItems(context.Background(), testActor(), "store-1", "order-1", "add-fee", validInput().Items)
	if err != nil {
		t.Fatal(err)
	}
	again, err := applyStoreCharges(4800, 0, 0, model.OrderTypeDineIn, repo.rules)
	if err != nil {
		t.Fatal(err)
	}
	if added.SubtotalAmount != again.SubtotalAmount || added.ServiceChargeAmount != again.ServiceChargeAmount || added.ServiceChargeAmount != 480 || added.PackagingFeeAmount != 0 || added.RoundingAmount != -80 || added.TotalAmount != 5200 {
		t.Fatalf("加菜重算：%#v", added)
	}
}

// TestCompletedOrderKeepsOriginalAmountWhenRulesChange 验证已完成订单不会因规则变化或加菜被改写金额。
func TestCompletedOrderKeepsOriginalAmountWhenRulesChange(t *testing.T) {
	service, auth, repo := newTestService(t)
	auth.result.Permissions = []string{PermissionModify}
	stored := model.Order{Status: model.OrderStatusCompleted, SubtotalAmount: 2400, ServiceChargeAmount: 0, TotalAmount: 2400}
	repo.rules = model.StorePricingRules{ServiceChargeRateBasisPoints: 2000, PackagingFeeAmount: 500, RoundingMode: model.StoreRoundingModeRoundDownToYuan}
	repo.modification = &model.OrderModificationContext{OrderID: "order-1", MenuPublicationID: "publication-1", Status: model.OrderStatusCompleted, FulfillmentType: model.OrderTypeDineIn, SubtotalAmount: stored.SubtotalAmount, TaxAmount: 0}
	if _, err := service.AddOrderItems(context.Background(), testActor(), "store-1", "order-1", "add-closed", validInput().Items); gerror.Code(err).Code() != consts.CodeConflict.Code() || len(repo.addCommands) != 0 {
		t.Fatalf("已完成订单不应加菜：%v %#v", err, repo.addCommands)
	}
	quote, err := applyStoreCharges(stored.SubtotalAmount, 0, 0, model.OrderTypeDineIn, repo.rules)
	if err != nil || quote.TotalAmount == stored.TotalAmount || stored.TotalAmount != 2400 || stored.ServiceChargeAmount != 0 {
		t.Fatalf("原金额被改写：stored=%#v quote=%#v err=%v", stored, quote, err)
	}
}
