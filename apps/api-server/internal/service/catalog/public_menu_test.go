package catalog

import (
	"context"
	"encoding/json"
	"testing"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gcode"
	"github.com/gogf/gf/v2/errors/gerror"
)

type publicStoreFakeRepository struct {
	*fakeRepository
	storeName string
}

func (f publicStoreFakeRepository) FindPublicStoreBrief(context.Context, string, string) (string, error) {
	return f.storeName, nil
}

// TestGetPublicMenu 验证公开菜单：无发布报未找到；有发布时快照被正确映射为顾客端契约
// （分类/商品平铺、版本字符串、套餐组成、售罄按可用 SKU 推导）。
func TestGetPublicMenu(t *testing.T) {
	repository := newFakeRepository()
	service, err := NewService(publicStoreFakeRepository{fakeRepository: repository, storeName: "测试门店"}, &fakeAuthorization{})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if _, err := service.GetPublicMenu(ctx, "tenant-1", "store-1"); gerror.Code(err) != gcode.Code(consts.CodeNotFound) {
		t.Fatalf("无发布菜单时期望未找到，实际 %v", err)
	}
	stock := 0.0
	snapshot := model.MenuSnapshot{
		SchemaVersion: 2, StoreID: "store-1", Version: 7,
		Categories: []model.DraftMenuCategory{{
			ID: "cat-1", Name: "酒水", SortOrder: 1,
			Products: []model.DraftMenuProduct{
				{
					ID: "prod-1", Name: "原浆啤酒", ProductType: "standard", UnitName: "杯",
					SKUs: []model.DraftMenuSKU{
						{ID: "sku-1", Name: "360g * 1", FinalPriceAmount: 1800, Available: true, IsDefault: true, QuantityValue: float64Pointer(1)},
						{ID: "sku-2", Name: "360g * 2", FinalPriceAmount: 3400, Available: true, TrackStock: true, StockQty: &stock},
					},
					SpecGroups:     []model.DraftMenuSpecGroup{{ID: "sg-1", Name: "温度", MinSelect: 1, Values: []model.DraftMenuSpecValue{{ID: "sv-1", Name: "冰镇"}}}},
					ModifierGroups: []model.DraftMenuModifierGroup{{ID: "mg-1", Name: "加料", MaxSelect: 2, Modifiers: []model.DraftMenuModifier{{ID: "m-1", Name: "加冰块", PriceAmount: 0}}}},
				},
				{
					ID: "prod-2", Name: "双人套餐", ProductType: "combo",
					SKUs:  []model.DraftMenuSKU{{ID: "sku-set", Name: "套餐", FinalPriceAmount: 9900, Available: true, IsDefault: true}},
					Combo: &model.DraftMenuCombo{Items: []model.DraftMenuComboItem{{ProductName: "原浆啤酒", Name: "360g * 1", Quantity: 2}}},
				},
			},
		}},
	}
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	repository.publications = []model.MenuPublication{{ID: "pub-1", StoreID: "store-1", Version: 7, Snapshot: encoded}}
	menu, err := service.GetPublicMenu(ctx, "tenant-1", "store-1")
	if err != nil {
		t.Fatal(err)
	}
	if menu.Store.Name != "测试门店" || menu.Version != "7" || len(menu.Categories) != 1 || len(menu.Products) != 2 {
		t.Fatalf("菜单头信息不正确：%+v", menu)
	}
	beer := menu.Products[0]
	if beer.CategoryID != "cat-1" || beer.Type != "single" || beer.SoldOut {
		t.Fatalf("啤酒商品映射不正确：%+v", beer)
	}
	if len(beer.SKUs) != 2 || beer.SKUs[0].Price != 1800 || beer.SKUs[0].UnitName != "杯" {
		t.Fatalf("啤酒 SKU 映射不正确：%+v", beer.SKUs)
	}
	if beer.SKUs[1].Available || beer.SKUs[1].Stock == nil || *beer.SKUs[1].Stock != 0 {
		t.Fatalf("库存为 0 的 SKU 应不可用并带库存：%+v", beer.SKUs[1])
	}
	if len(beer.SpecGroups) != 1 || !beer.SpecGroups[0].Required || len(beer.ModifierGroups) != 1 || beer.ModifierGroups[0].MaxSelect != 2 {
		t.Fatalf("规格/加料组映射不正确：%+v", beer)
	}
	combo := menu.Products[1]
	if combo.Type != "combo" || len(combo.ComboItems) != 1 || combo.ComboItems[0].Qty != 2 || combo.SKUs[0].Price != 9900 {
		t.Fatalf("套餐映射不正确：%+v", combo)
	}
}

func float64Pointer(value float64) *float64 { return &value }
