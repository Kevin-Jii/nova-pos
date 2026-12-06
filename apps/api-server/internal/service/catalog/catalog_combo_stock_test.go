package catalog

import (
	"context"
	"testing"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

// seedComboStockFixture 写入套餐商品、普通商品与 SKU 的内存夹具。
func seedComboStockFixture(repository *fakeRepository) {
	repository.categories["tenant-1cat-1"] = model.CatalogCategory{ID: "cat-1", TenantID: "tenant-1", Code: "food", Name: "主食", Status: 1}
	repository.products["tenant-1combo-prod"] = model.CatalogProduct{ID: "combo-prod", TenantID: "tenant-1", CategoryID: "cat-1", Code: "set-a", Name: "双人套餐", ProductType: "combo", Status: 1}
	repository.products["tenant-1item-prod"] = model.CatalogProduct{ID: "item-prod", TenantID: "tenant-1", CategoryID: "cat-1", Code: "rice", Name: "米饭", ProductType: "standard", UnitName: "碗", Status: 1}
	repository.skus["tenant-1sku-1"] = model.CatalogSKU{ID: "sku-1", TenantID: "tenant-1", ProductID: "item-prod", Code: "rice-1", Name: "米饭", PriceAmount: 300, Status: 1}
	repository.skus["tenant-1sku-anchor"] = model.CatalogSKU{ID: "sku-anchor", TenantID: "tenant-1", ProductID: "combo-prod", Code: "set-a-set", Name: "双人套餐", PriceAmount: 3800, IsDefault: true, Status: 1}
	repository.combos["tenant-1combo-1"] = model.CatalogCombo{ID: "combo-1", TenantID: "tenant-1", ProductID: "combo-prod", Code: "set-a", Name: "双人套餐", PriceAmount: 3800, Status: 1}
}

// TestComboItemLifecycle 验证固定打包组成的增删查、重复冲突与禁止套餐嵌套。
func TestComboItemLifecycle(t *testing.T) {
	service, repository, _ := newAuthorizedService(t, PermissionWrite, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	seedComboStockFixture(repository)
	ctx := context.Background()

	item, err := service.CreateComboItem(ctx, actor, "store-1", CreateComboItemInput{ComboID: "combo-1", SKUID: "sku-1", Quantity: 2})
	if err != nil || item == nil || item.Quantity != 2 {
		t.Fatalf("创建套餐组成失败：%v %+v", err, item)
	}
	if _, err = service.CreateComboItem(ctx, actor, "store-1", CreateComboItemInput{ComboID: "combo-1", SKUID: "sku-1", Quantity: 1}); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("同套餐重复加入同一 SKU 应冲突：%v", err)
	}
	if _, err = service.CreateComboItem(ctx, actor, "store-1", CreateComboItemInput{ComboID: "combo-1", SKUID: "sku-anchor", Quantity: 1}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("套餐不得打包套餐商品的 SKU：%v", err)
	}
	details, err := service.ListComboItems(ctx, actor, "store-1", "combo-1")
	if err != nil || len(details) != 1 || details[0].ProductName != "米饭" || details[0].UnitName != "碗" {
		t.Fatalf("套餐组成详情应带商品与单位：%v %+v", err, details)
	}
	if _, err = service.DeleteComboItem(ctx, actor, "store-1", item.ID); err != nil {
		t.Fatalf("删除套餐组成失败：%v", err)
	}
	details, err = service.ListComboItems(ctx, actor, "store-1", "combo-1")
	if err != nil || len(details) != 0 {
		t.Fatalf("删除后组成应为空：%v %+v", err, details)
	}
}

// TestSKUStockMovements 验证库存建账、盘点调整与仅改设置时的流水规则。
func TestSKUStockMovements(t *testing.T) {
	service, repository, _ := newAuthorizedService(t, PermissionWrite, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	seedComboStockFixture(repository)
	ctx := context.Background()

	stock, err := service.GetSKUStock(ctx, actor, "store-1", "sku-1")
	if err != nil || stock == nil || stock.TrackStock || stock.StockQty != 0 {
		t.Fatalf("未建账库存应为未跟踪零值：%v %+v", err, stock)
	}
	if _, err = service.SetSKUStock(ctx, actor, "store-1", "sku-1", SetSKUStockInput{TrackStock: true, StockQty: 10}); err != nil {
		t.Fatalf("库存建账失败：%v", err)
	}
	if _, err = service.SetSKUStock(ctx, actor, "store-1", "sku-1", SetSKUStockInput{TrackStock: true, StockQty: 7, Remark: "盘点"}); err != nil {
		t.Fatalf("库存调整失败：%v", err)
	}
	warn := 2.0
	if _, err = service.SetSKUStock(ctx, actor, "store-1", "sku-1", SetSKUStockInput{TrackStock: true, StockQty: 7, WarnQty: &warn}); err != nil {
		t.Fatalf("仅改预警值失败：%v", err)
	}
	page, err := service.ListStockMovements(ctx, actor, "store-1", "sku-1", 1, 20)
	if err != nil || page.Total != 2 {
		t.Fatalf("数量变化才记流水，应为 2 条：%v %+v", err, page)
	}
	if page.Items[0].MovementType != "adjust" || page.Items[0].ChangeQty != -3 || page.Items[1].MovementType != "init" || page.Items[1].ChangeQty != 10 {
		t.Fatalf("流水内容不正确：%+v", page.Items)
	}
	if _, err = service.SetSKUStock(ctx, actor, "store-1", "sku-1", SetSKUStockInput{TrackStock: true, StockQty: 1.0001}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("超过 3 位小数的库存数量应被拒绝：%v", err)
	}
}

// TestComboPriceSyncsAnchorSKU 验证更新套餐价会同步到承载价格的默认 SKU。
func TestComboPriceSyncsAnchorSKU(t *testing.T) {
	service, repository, _ := newAuthorizedService(t, PermissionWrite, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	seedComboStockFixture(repository)
	ctx := context.Background()

	price := int64(4200)
	updated, err := service.UpdateCombo(ctx, actor, "store-1", "combo-1", UpdateComboInput{Code: "set-a", Name: "双人套餐", PriceAmount: &price})
	if err != nil || updated.PriceAmount != 4200 {
		t.Fatalf("更新套餐价失败：%v %+v", err, updated)
	}
	anchor := repository.skus["tenant-1sku-anchor"]
	if anchor.PriceAmount != 4200 || !anchor.IsDefault {
		t.Fatalf("套餐价应同步到默认 SKU：%+v", anchor)
	}
}

// TestComboPriceCreatesAnchorSKU 验证套餐商品没有 SKU 时，设置套餐价会自动创建承载 SKU。
func TestComboPriceCreatesAnchorSKU(t *testing.T) {
	service, repository, _ := newAuthorizedService(t, PermissionWrite, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	seedComboStockFixture(repository)
	delete(repository.skus, "tenant-1sku-anchor")
	ctx := context.Background()

	price := int64(3600)
	if _, err := service.UpdateCombo(ctx, actor, "store-1", "combo-1", UpdateComboInput{Code: "set-a", Name: "双人套餐", PriceAmount: &price}); err != nil {
		t.Fatalf("更新套餐价失败：%v", err)
	}
	found := 0
	for _, sku := range repository.skus {
		if sku.ProductID == "combo-prod" {
			found++
			if sku.PriceAmount != 3600 || !sku.IsDefault || sku.Status != 1 {
				t.Fatalf("自动创建的承载 SKU 不正确：%+v", sku)
			}
		}
	}
	if found != 1 {
		t.Fatalf("应恰好创建一个承载 SKU，实际 %d", found)
	}
}

// TestCreateCategoryAutoGeneratesCode 验证创建分类未传编码时由服务端自动生成。
func TestCreateCategoryAutoGeneratesCode(t *testing.T) {
	service, _, _ := newAuthorizedService(t, PermissionWrite, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	category, err := service.CreateCategory(context.Background(), actor, "store-1", CreateCategoryInput{Name: "饮品"})
	if err != nil {
		t.Fatalf("未传编码创建分类失败：%v", err)
	}
	if len(category.Code) < 5 || category.Code[:4] != "cat-" {
		t.Fatalf("自动生成的编码不正确：%q", category.Code)
	}
	second, err := service.CreateCategory(context.Background(), actor, "store-1", CreateCategoryInput{Name: "小吃"})
	if err != nil || second.Code == category.Code {
		t.Fatalf("两次自动生成的编码应不同：%v %q vs %q", err, second.Code, category.Code)
	}
}

// TestSpecAndModifierGroupAutoGenerateCode 验证规格组与加料组不传编码时由服务端自动生成（spec-/mod- 前缀）。
func TestSpecAndModifierGroupAutoGenerateCode(t *testing.T) {
	service, _, _ := newAuthorizedService(t, PermissionWrite, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	ctx := context.Background()

	specGroup, err := service.CreateSpecGroup(ctx, actor, "store-1", CreateSpecGroupInput{Name: "辣度", SelectionMode: "single", MaxSelect: 1})
	if err != nil {
		t.Fatalf("未传编码创建规格组失败：%v", err)
	}
	if len(specGroup.Code) < 6 || specGroup.Code[:5] != "spec-" {
		t.Fatalf("规格组自动编码不正确：%q", specGroup.Code)
	}
	modifierGroup, err := service.CreateModifierGroup(ctx, actor, "store-1", CreateModifierGroupInput{Name: "加料", MaxSelect: 3})
	if err != nil {
		t.Fatalf("未传编码创建加料组失败：%v", err)
	}
	if len(modifierGroup.Code) < 5 || modifierGroup.Code[:4] != "mod-" {
		t.Fatalf("加料组自动编码不正确：%q", modifierGroup.Code)
	}
	second, err := service.CreateSpecGroup(ctx, actor, "store-1", CreateSpecGroupInput{Name: "冰量", SelectionMode: "single", MaxSelect: 1})
	if err != nil || second.Code == specGroup.Code {
		t.Fatalf("两次自动生成的规格组编码应不同：%v %q vs %q", err, second.Code, specGroup.Code)
	}
}

// TestStockDefaultQtyAndAutoRefill 验证默认库存与次日自动补满：无默认库存开补满套用系统默认 88、
// 旧入口不传新字段时设置保留、补满把数量补齐并写 refill 流水、同日不重复补。
func TestStockDefaultQtyAndAutoRefill(t *testing.T) {
	service, repository, _ := newAuthorizedService(t, PermissionWrite, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	seedComboStockFixture(repository)
	ctx := context.Background()
	refill := true

	initial, err := service.SetSKUStock(ctx, actor, "store-1", "sku-1", SetSKUStockInput{TrackStock: true, StockQty: 10, AutoRefill: &refill})
	if err != nil || initial.DefaultQty == nil || *initial.DefaultQty != 88 || !initial.AutoRefill {
		t.Fatalf("未设默认库存开自动补满时应套用系统默认 88：%v %+v", err, initial)
	}
	defaultQty := 20.0
	stock, err := service.SetSKUStock(ctx, actor, "store-1", "sku-1", SetSKUStockInput{TrackStock: true, StockQty: 10, DefaultQty: &defaultQty, AutoRefill: &refill})
	if err != nil || stock.DefaultQty == nil || *stock.DefaultQty != 20 || !stock.AutoRefill {
		t.Fatalf("默认库存与自动补满未保存：%v %+v", err, stock)
	}
	stock, err = service.SetSKUStock(ctx, actor, "store-1", "sku-1", SetSKUStockInput{TrackStock: true, StockQty: 6})
	if err != nil || stock.DefaultQty == nil || *stock.DefaultQty != 20 || !stock.AutoRefill {
		t.Fatalf("不传新字段时默认库存与开关应保留：%v %+v", err, stock)
	}
	count, err := service.RunAutoStockRefill(ctx)
	if err != nil || count != 1 {
		t.Fatalf("应补满 1 条：count=%d err=%v", count, err)
	}
	stock, err = service.GetSKUStock(ctx, actor, "store-1", "sku-1")
	if err != nil || stock.StockQty != 20 || stock.LastRefilledOn != "2026-01-02" {
		t.Fatalf("补满后数量与日期不正确：%v %+v", err, stock)
	}
	page, err := service.ListStockMovements(ctx, actor, "store-1", "sku-1", 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, movement := range page.Items {
		if movement.MovementType == "refill" && movement.ChangeQty == 14 && movement.AfterQty == 20 {
			found = true
		}
	}
	if !found {
		t.Fatalf("应有一条 refill 流水：%+v", page.Items)
	}
	count, err = service.RunAutoStockRefill(ctx)
	if err != nil || count != 0 {
		t.Fatalf("同日不应重复补满：count=%d err=%v", count, err)
	}
}

// TestSKUUnitOverride 验证 SKU 可单独选单位：未传时继承商品单位，传了按 SKU 单位拼规格名，更新时可切换单位。
func TestSKUUnitOverride(t *testing.T) {
	service, repository, _ := newAuthorizedService(t, PermissionWrite, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	seedComboStockFixture(repository)
	ctx := context.Background()

	gram, err := service.CreateUnit(ctx, actor, "store-1", CreateUnitInput{Name: "克"})
	if err != nil {
		t.Fatalf("创建单位克失败：%v", err)
	}
	bottle, err := service.CreateUnit(ctx, actor, "store-1", CreateUnitInput{Name: "瓶"})
	if err != nil {
		t.Fatalf("创建单位瓶失败：%v", err)
	}
	qty2 := 2.0
	sku, err := service.CreateSKU(ctx, actor, "store-1", CreateSKUInput{ProductID: "item-prod", QuantityValue: &qty2, UnitID: bottle.ID, PriceAmount: 500})
	if err != nil || sku.UnitName != "瓶" || sku.Name != "瓶 * 2" {
		t.Fatalf("SKU 指定单位瓶时应拼出 瓶 * 2：%v %+v", err, sku)
	}
	qty1 := 1.0
	inherited, err := service.CreateSKU(ctx, actor, "store-1", CreateSKUInput{ProductID: "item-prod", QuantityValue: &qty1, PriceAmount: 300})
	if err != nil || inherited.UnitName != "碗" || inherited.Name != "碗 * 1" {
		t.Fatalf("SKU 未指定单位时应继承商品单位碗：%v %+v", err, inherited)
	}
	qty500 := 500.0
	updated, err := service.UpdateSKU(ctx, actor, "store-1", sku.ID, UpdateSKUInput{QuantityValue: &qty500, UnitID: gram.ID, PriceAmount: 900})
	if err != nil || updated.UnitName != "克" || updated.Name != "克 * 500" {
		t.Fatalf("更新 SKU 单位为克后应拼出 克 * 500：%v %+v", err, updated)
	}
}

// TestUnitLifecycleAndProductBinding 验证单位主数据增删改、商品按 UnitID 绑定并同步名称快照、被引用时拒绝删除。
func TestUnitLifecycleAndProductBinding(t *testing.T) {
	service, repository, _ := newAuthorizedService(t, PermissionWrite, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	seedComboStockFixture(repository)
	ctx := context.Background()

	unit, err := service.CreateUnit(ctx, actor, "store-1", CreateUnitInput{Name: "克"})
	if err != nil || unit == nil || unit.Code == "" || unit.Status != catalogStatusActive {
		t.Fatalf("创建单位失败：%v %+v", err, unit)
	}
	if _, err = service.CreateUnit(ctx, actor, "store-1", CreateUnitInput{Name: "克"}); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("同租户同名单位应冲突：%v", err)
	}
	product, err := service.CreateProduct(ctx, actor, "store-1", CreateProductInput{CategoryID: "cat-1", Name: "烤羊排", UnitID: unit.ID})
	if err != nil || product == nil {
		t.Fatalf("按单位创建商品失败：%v", err)
	}
	if product.UnitID != unit.ID || product.UnitName != "克" {
		t.Fatalf("商品应绑定单位并同步名称快照：%+v", product)
	}
	if len(product.Code) < 6 || product.Code[:5] != "prod-" {
		t.Fatalf("商品编码应由服务端自动生成：%q", product.Code)
	}
	if _, err = service.CreateProduct(ctx, actor, "store-1", CreateProductInput{CategoryID: "cat-1", Name: "不存在的单位", UnitID: "missing"}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("绑定不存在的单位应拒绝：%v", err)
	}
	if err = service.DeleteUnit(ctx, actor, "store-1", unit.ID); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("单位被商品引用时应拒绝删除：%v", err)
	}
	if _, err = service.UpdateUnit(ctx, actor, "store-1", unit.ID, UpdateUnitInput{Name: "千克"}); err != nil {
		t.Fatalf("更新单位失败：%v", err)
	}
	stored := repository.products["tenant-1"+product.ID]
	if stored.UnitName != "千克" {
		t.Fatalf("单位改名应同步商品展示快照：%+v", stored)
	}
	if _, err = service.SetUnitStatus(ctx, actor, "store-1", unit.ID, catalogStatusDisabled); err != nil {
		t.Fatalf("停用单位失败：%v", err)
	}
	if _, err = service.CreateProduct(ctx, actor, "store-1", CreateProductInput{CategoryID: "cat-1", Name: "停用单位商品", UnitID: unit.ID}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("绑定已停用单位应拒绝：%v", err)
	}
	units, err := service.ListUnits(ctx, actor, "store-1")
	if err != nil || len(units) != 1 {
		t.Fatalf("单位列表不正确：%v %+v", err, units)
	}
}

// TestDeleteCategoryGuards 验证删除分类的守卫：有子分类、有商品时拒绝，空分类可删。
func TestDeleteCategoryGuards(t *testing.T) {
	service, repository, _ := newAuthorizedService(t, PermissionWrite, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	seedComboStockFixture(repository)
	ctx := context.Background()

	if err := service.DeleteCategory(ctx, actor, "store-1", "cat-1"); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("分类下有商品时应拒绝删除：%v", err)
	}
	repository.categories["tenant-1cat-parent"] = model.CatalogCategory{ID: "cat-parent", TenantID: "tenant-1", Code: "parent", Name: "父分类", Status: 1}
	repository.categories["tenant-1cat-child"] = model.CatalogCategory{ID: "cat-child", TenantID: "tenant-1", ParentID: "cat-parent", Code: "child", Name: "子分类", Status: 1}
	if err := service.DeleteCategory(ctx, actor, "store-1", "cat-parent"); gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("分类下有子分类时应拒绝删除：%v", err)
	}
	if err := service.DeleteCategory(ctx, actor, "store-1", "cat-child"); err != nil {
		t.Fatalf("删除空分类失败：%v", err)
	}
	if _, ok := repository.categories["tenant-1cat-child"]; ok {
		t.Fatal("空分类应已被删除")
	}
	if err := service.DeleteCategory(ctx, actor, "store-1", "missing"); gerror.Code(err).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("删除不存在的分类应返回未找到：%v", err)
	}
}

// TestSKUQuantityValue 验证 SKU 数量值的规范化：0 视为未设置，超过 3 位小数拒绝。
func TestSKUQuantityValue(t *testing.T) {
	service, repository, _ := newAuthorizedService(t, PermissionWrite, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	seedComboStockFixture(repository)
	ctx := context.Background()

	quantity := 80.0
	sku, err := service.CreateSKU(ctx, actor, "store-1", CreateSKUInput{ProductID: "item-prod", Code: "rice-80", Name: "小份", QuantityValue: &quantity, PriceAmount: 300})
	if err != nil || sku == nil || sku.QuantityValue == nil || *sku.QuantityValue != 80 {
		t.Fatalf("创建带数量值的 SKU 失败：%v %+v", err, sku)
	}
	invalid := 80.0001
	if _, err = service.CreateSKU(ctx, actor, "store-1", CreateSKUInput{ProductID: "item-prod", Code: "rice-bad", Name: "非法", QuantityValue: &invalid, PriceAmount: 300}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("数量值超过 3 位小数应拒绝：%v", err)
	}
	zero := 0.0
	sku, err = service.CreateSKU(ctx, actor, "store-1", CreateSKUInput{ProductID: "item-prod", Code: "rice-zero", Name: "未设置", QuantityValue: &zero, PriceAmount: 300})
	if err != nil || sku == nil || sku.QuantityValue != nil {
		t.Fatalf("数量值为 0 应规范化为未设置：%v %+v", err, sku)
	}
}

// TestValidatePublishableFixedCombo 验证固定打包套餐的发布校验。
func TestValidatePublishableFixedCombo(t *testing.T) {
	menuWith := func(price int64, active bool, withSKU bool) model.DraftMenu {
		product := model.DraftMenuProduct{
			ID: "combo-prod", Code: "set-a", Name: "双人套餐", ProductType: "combo",
			Combo: &model.DraftMenuCombo{ID: "combo-1", Code: "set-a", Name: "双人套餐", PriceAmount: price, Items: []model.DraftMenuComboItem{{ID: "item-1", SKUID: "sku-1", ProductName: "米饭", Quantity: 2, Available: active, Active: active}}},
		}
		if withSKU {
			product.SKUs = []model.DraftMenuSKU{{ID: "sku-anchor", Code: "set-a-set", Name: "双人套餐", FinalPriceAmount: price, Available: true}}
		}
		return model.DraftMenu{Categories: []model.DraftMenuCategory{{ID: "cat-1", Products: []model.DraftMenuProduct{product}}}}
	}
	if err := validatePublishableMenu(menuWith(3800, true, true)); err != nil {
		t.Fatalf("合法固定套餐应可发布：%v", err)
	}
	if err := validatePublishableMenu(menuWith(0, true, true)); err == nil {
		t.Fatal("套餐价为 0 应拒绝发布")
	}
	if err := validatePublishableMenu(menuWith(3800, false, true)); err == nil {
		t.Fatal("组成商品停用应拒绝发布")
	}
	if err := validatePublishableMenu(menuWith(3800, true, false)); err == nil {
		t.Fatal("缺少承载 SKU 应拒绝发布")
	}
}

// TestSKUAutoCodeBarcodeAndDerivedName 验证 SKU 编码（15 位随机）、条码（13 位 EAN-13）与名称（数量+单位）
// 全部由服务端生成，用户只维护数量、售价和成本价；商品的第一个 SKU 自动成为默认 SKU。
func TestSKUAutoCodeBarcodeAndDerivedName(t *testing.T) {
	service, repository, _ := newAuthorizedService(t, PermissionWrite, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	ctx := context.Background()
	repository.products["tenant-1dish-prod"] = model.CatalogProduct{ID: "dish-prod", TenantID: "tenant-1", CategoryID: "cat-1", Code: "dish", Name: "小炒肉", ProductType: "standard", UnitName: "克", Status: 1}

	qty80 := 80.0
	first, err := service.CreateSKU(ctx, actor, "store-1", CreateSKUInput{ProductID: "dish-prod", QuantityValue: &qty80, PriceAmount: 2500, CostAmount: nil})
	if err != nil {
		t.Fatalf("自动生成 SKU 失败：%v", err)
	}
	if len(first.Code) != 15 {
		t.Fatalf("SKU 编码应为 15 位：%q", first.Code)
	}
	if len(first.Barcode) != 13 {
		t.Fatalf("SKU 条码应为 13 位：%q", first.Barcode)
	}
	for _, r := range first.Barcode {
		if r < '0' || r > '9' {
			t.Fatalf("SKU 条码应为纯数字：%q", first.Barcode)
		}
	}
	if first.Name != "克 * 80" {
		t.Fatalf("SKU 名称应按单位 * 数量生成：%q", first.Name)
	}
	if !first.IsDefault {
		t.Fatal("商品的第一个 SKU 应自动设为默认")
	}

	qty160 := 160.0
	second, err := service.CreateSKU(ctx, actor, "store-1", CreateSKUInput{ProductID: "dish-prod", QuantityValue: &qty160, PriceAmount: 4200})
	if err != nil {
		t.Fatalf("第二个 SKU 创建失败：%v", err)
	}
	if second.Code == first.Code || second.Barcode == first.Barcode {
		t.Fatal("两个 SKU 的编码与条码不应重复")
	}
	if second.Name != "克 * 160" || second.IsDefault {
		t.Fatalf("第二个 SKU 名称与默认标记不正确：%+v", second)
	}

	plain, err := service.CreateSKU(ctx, actor, "store-1", CreateSKUInput{ProductID: "dish-prod", PriceAmount: 1000})
	if err != nil || plain.Name != "克" {
		t.Fatalf("无数量 SKU 名称应为单位本身：%v %+v", err, plain)
	}

	qty500 := 500.0
	updated, err := service.UpdateSKU(ctx, actor, "store-1", first.ID, UpdateSKUInput{QuantityValue: &qty500, PriceAmount: 2600, IsDefault: true})
	if err != nil {
		t.Fatalf("维护 SKU 失败：%v", err)
	}
	if updated.Code != first.Code || updated.Barcode != first.Barcode {
		t.Fatal("维护 SKU 时编码与条码应保持不变")
	}
	if updated.Name != "克 * 500" || updated.PriceAmount != 2600 {
		t.Fatalf("维护 SKU 后名称应随数量更新：%+v", updated)
	}
}
