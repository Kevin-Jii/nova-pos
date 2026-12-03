package order

import (
	"context"
	"reflect"
	"strings"
	"testing"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

// TestQuoteOrderMatchesCreateOrderAndStoreCharges 验证试算与创建订单使用同一菜单成交价和门店费用公式，且请求不能携带金额。
func TestQuoteOrderMatchesCreateOrderAndStoreCharges(t *testing.T) {
	assertNoClientAmountFields(t, reflect.TypeOf(QuoteOrderInput{}), reflect.TypeOf(CreateOrderItemInput{}))
	service, _, repo := newTestService(t)
	repo.rules = model.StorePricingRules{ServiceChargeRateBasisPoints: 1000, PackagingFeeAmount: 300, RoundingMode: model.StoreRoundingModeRoundDownToYuan}
	input := validInput()
	quote, err := service.QuoteOrder(context.Background(), testActor(), "store-1", QuoteOrderInput{OrderType: input.OrderType, PublicationID: input.PublicationID, Items: input.Items})
	if err != nil {
		t.Fatal(err)
	}
	created, err := service.CreateOrder(context.Background(), testActor(), "store-1", "request-quote", input)
	if err != nil {
		t.Fatal(err)
	}
	if quote.SubtotalAmount != created.Order.SubtotalAmount || quote.ServiceChargeAmount != created.Order.ServiceChargeAmount || quote.PackagingFeeAmount != created.Order.PackagingFeeAmount || quote.RoundingAmount != created.Order.RoundingAmount || quote.TotalAmount != created.Order.TotalAmount {
		t.Fatalf("试算与下单不一致 quote=%#v order=%#v", quote, created.Order)
	}
	if quote.SubtotalAmount != 2400 || quote.ServiceChargeAmount != 240 || quote.PackagingFeeAmount != 0 || quote.RoundingAmount != -40 || quote.TotalAmount != 2600 {
		t.Fatalf("堂食试算：%#v", quote)
	}
	if len(quote.Lines) != 1 || quote.Lines[0].UnitPriceAmount != 1000 || quote.Lines[0].ModifierAmount != 200 || quote.Lines[0].ComboDeltaAmount != 200 || quote.Lines[0].TotalAmount != 2400 || quote.Lines[0].SelectionSummary == "" {
		t.Fatalf("明细成交价：%#v", quote.Lines)
	}
	if len(repo.commands) != 1 {
		t.Fatalf("试算不应写订单：%d", len(repo.commands))
	}
	takeaway, err := service.QuoteOrder(context.Background(), testActor(), "store-1", QuoteOrderInput{OrderType: model.OrderTypeQuickSale, PublicationID: input.PublicationID, Items: input.Items})
	if err != nil {
		t.Fatal(err)
	}
	if takeaway.ServiceChargeAmount != 0 || takeaway.PackagingFeeAmount != 300 || takeaway.TotalAmount != 2700 {
		t.Fatalf("快餐应走打包费公式：%#v", takeaway)
	}
}

// TestQuoteExistingOrderUsesAddItemsFormula 验证向已有订单试算时，服务费按整单小计重算，与加菜相同。
func TestQuoteExistingOrderUsesAddItemsFormula(t *testing.T) {
	service, auth, repo := newTestService(t)
	auth.result.Permissions = []string{PermissionModify}
	repo.rules = model.StorePricingRules{ServiceChargeRateBasisPoints: 1000, PackagingFeeAmount: 300, RoundingMode: model.StoreRoundingModeRoundDownToYuan}
	repo.modification = &model.OrderModificationContext{OrderID: "order-1", MenuPublicationID: "publication-1", Status: model.OrderStatusDraft, FulfillmentType: model.OrderTypeDineIn, SubtotalAmount: 2400}
	quote, err := service.QuoteOrder(context.Background(), testActor(), "store-1", QuoteOrderInput{OrderID: "order-1", PublicationID: "publication-1", Items: validInput().Items})
	if err != nil {
		t.Fatal(err)
	}
	if quote.SubtotalAmount != 4800 || quote.ServiceChargeAmount != 480 || quote.PackagingFeeAmount != 0 || quote.RoundingAmount != -80 || quote.TotalAmount != 5200 || len(repo.addCommands) != 0 {
		t.Fatalf("加菜试算：%#v 写入=%d", quote, len(repo.addCommands))
	}
	if _, err = service.QuoteOrder(context.Background(), testActor(), "store-1", QuoteOrderInput{OrderID: "order-1", PublicationID: "other", Items: validInput().Items}); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("菜单版本不一致应拒绝：%v", err)
	}
}

// TestQuoteOrderRejectsMissingRequiredModifier 验证必选加料未选时试算失败，且不采用客户端价格。
func TestQuoteOrderRejectsMissingRequiredModifier(t *testing.T) {
	service, _, repo := newTestService(t)
	input := validInput()
	input.Items[0].Modifiers = nil
	if _, err := service.QuoteOrder(context.Background(), testActor(), "store-1", QuoteOrderInput{OrderType: input.OrderType, PublicationID: input.PublicationID, Items: input.Items}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() || len(repo.commands) != 0 {
		t.Fatalf("缺少必选加料应拒绝：%v", err)
	}
}

func assertNoClientAmountFields(t *testing.T, types ...reflect.Type) {
	t.Helper()
	for _, typ := range types {
		for i := 0; i < typ.NumField(); i++ {
			name := strings.ToLower(typ.Field(i).Name)
			if strings.Contains(name, "price") || strings.Contains(name, "amount") || strings.Contains(name, "total") {
				t.Fatalf("%s 不应包含客户端金额字段 %s", typ.Name(), typ.Field(i).Name)
			}
		}
	}
}
