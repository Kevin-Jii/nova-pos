package order

import (
	"context"
	"testing"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

// fixedComboSnapshot 构造固定打包套餐的菜单快照：承载 SKU 价格即套餐价，组成项不可改选。
func fixedComboSnapshot(t *testing.T, itemAvailable bool) *model.MenuPublication {
	t.Helper()
	snapshot := model.MenuSnapshot{SchemaVersion: 2, StoreID: "store-1", Version: 1, Categories: []model.DraftMenuCategory{{Products: []model.DraftMenuProduct{{
		ID: "combo-prod", Code: "set-a", Name: "双人套餐", ProductType: "combo",
		SKUs: []model.DraftMenuSKU{{ID: "sku-anchor", Code: "set-a-set", Name: "双人套餐", FinalPriceAmount: 3800, Available: true, IsDefault: true}},
		Combo: &model.DraftMenuCombo{ID: "combo-1", Code: "set-a", Name: "双人套餐", PriceAmount: 3800, Items: []model.DraftMenuComboItem{
			{ID: "item-1", SKUID: "sku-rice", Code: "rice-1", Name: "米饭", ProductID: "item-prod", ProductCode: "rice", ProductName: "米饭", Quantity: 2, Available: itemAvailable, Active: true},
			{ID: "item-2", SKUID: "sku-cola", Code: "cola-1", Name: "可乐", ProductID: "drink-prod", ProductCode: "cola", ProductName: "可乐", Quantity: 1, Available: itemAvailable, Active: true},
		}},
	}}}}}
	encoded, err := jsonMarshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	return &model.MenuPublication{ID: "publication-1", TenantID: "tenant-1", StoreID: "store-1", Snapshot: encoded}
}

// TestCreateOrderFixedComboUsesComboPrice 验证固定打包套餐按套餐价计价、差价为 0 且组成写入订单快照。
func TestCreateOrderFixedComboUsesComboPrice(t *testing.T) {
	service, _, repo := newTestService(t)
	repo.publication = fixedComboSnapshot(t, true)
	input := CreateOrderInput{OrderType: model.OrderTypeDineIn, SessionID: "session-1", PublicationID: "publication-1", GuestCount: 2, Items: []CreateOrderItemInput{{SKUID: "sku-anchor", Quantity: 2}}}
	result, err := service.CreateOrder(context.Background(), testActor(), "store-1", "request-fixed", input)
	if err != nil {
		t.Fatal(err)
	}
	item := result.Order.Items[0]
	if item.UnitPriceAmount != 3800 || item.ComboDeltaAmount != 0 || item.TotalAmount != 7600 || result.Order.TotalAmount != 7600 {
		t.Fatalf("固定套餐应按套餐价计价：%#v", item)
	}
	if len(item.ComboSnapshot) != 1 || item.ComboSnapshot[0].GroupName != "套餐内容" || len(item.ComboSnapshot[0].Selections) != 2 {
		t.Fatalf("订单行应带套餐内容快照：%#v", item.ComboSnapshot)
	}
	if item.ComboSnapshot[0].Selections[0].Quantity != 2 || item.ComboSnapshot[0].Selections[0].PriceDeltaAmount != 0 {
		t.Fatalf("套餐组成快照不正确：%#v", item.ComboSnapshot[0].Selections)
	}
}

// TestCreateOrderFixedComboRejectsSelectionsAndSoldOutItems 验证固定套餐不接受改选，组成售罄时整单拒绝。
func TestCreateOrderFixedComboRejectsSelectionsAndSoldOutItems(t *testing.T) {
	service, _, repo := newTestService(t)
	repo.publication = fixedComboSnapshot(t, true)
	withSelection := CreateOrderInput{OrderType: model.OrderTypeDineIn, SessionID: "session-1", PublicationID: "publication-1", GuestCount: 2, Items: []CreateOrderItemInput{{SKUID: "sku-anchor", Quantity: 1, Combo: []ComboSelectionInput{{GroupID: "combo-1", OptionID: "item-1", Quantity: 1}}}}}
	if _, err := service.CreateOrder(context.Background(), testActor(), "store-1", "request-fixed-2", withSelection); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("固定套餐提交改选应被拒绝：%v", err)
	}
	repo.publication = fixedComboSnapshot(t, false)
	plain := CreateOrderInput{OrderType: model.OrderTypeDineIn, SessionID: "session-1", PublicationID: "publication-1", GuestCount: 2, Items: []CreateOrderItemInput{{SKUID: "sku-anchor", Quantity: 1}}}
	if _, err := service.CreateOrder(context.Background(), testActor(), "store-1", "request-fixed-3", plain); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("组成不可售时应拒绝下单：%v", err)
	}
}
