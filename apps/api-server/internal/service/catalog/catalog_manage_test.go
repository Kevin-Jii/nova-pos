package catalog

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

// TestListAndUpdateCatalogRequiresWriteAndRead 验证列出目录只需读权限，而更新分类等操作必须具备写权限。
func TestListAndUpdateCatalogRequiresWriteAndRead(t *testing.T) {
	readService, repository, _ := newAuthorizedService(t, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	repository.categories["tenant-1cat-1"] = model.CatalogCategory{ID: "cat-1", TenantID: "tenant-1", Code: "drink", Name: "饮品", Status: 1}
	repository.products["tenant-1prod-1"] = model.CatalogProduct{ID: "prod-1", TenantID: "tenant-1", CategoryID: "cat-1", Code: "tea", Name: "茶", ProductType: "standard", Status: 1}
	repository.skus["tenant-1sku-1"] = model.CatalogSKU{ID: "sku-1", TenantID: "tenant-1", ProductID: "prod-1", Code: "tea-hot", Name: "热茶", Barcode: "123456", PriceAmount: 1200, Status: 1}

	page, err := readService.ListProducts(context.Background(), actor, "store-1", model.CatalogListQuery{Keyword: "123456", Page: 1, PageSize: 20})
	if err != nil || page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != "prod-1" || len(page.Items[0].SKUs) != 1 {
		t.Fatalf("测试未通过：参数1=%v，参数2=%+v", err, page)
	}
	if _, err = readService.UpdateProduct(context.Background(), actor, "store-1", "prod-1", UpdateProductInput{CategoryID: "cat-1", Code: "tea", Name: "红茶", ProductType: "standard"}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("只读权限不得改商品：%v", err)
	}

	writeService, repository, _ := newAuthorizedService(t, PermissionWrite, PermissionRead)
	repository.categories["tenant-1cat-1"] = model.CatalogCategory{ID: "cat-1", TenantID: "tenant-1", Code: "drink", Name: "饮品", Status: 1}
	repository.products["tenant-1prod-1"] = model.CatalogProduct{ID: "prod-1", TenantID: "tenant-1", CategoryID: "cat-1", Code: "tea", Name: "茶", ProductType: "standard", Status: 1}
	updated, err := writeService.UpdateCategory(context.Background(), actor, "store-1", "cat-1", UpdateCategoryInput{Code: "drink", Name: "饮料", SortOrder: 2})
	if err != nil || updated.Name != "饮料" {
		t.Fatalf("测试未通过：参数1=%v，参数2=%+v", err, updated)
	}
	if _, err = writeService.PublishMenu(context.Background(), actor, "store-1", "publish-1"); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("写入权限不得发布菜单：%v", err)
	}
}

// TestDisableSKUConflictsWhenRequiredByCombo 验证当 SKU 仍被套餐选项必需引用时，停用会返回冲突。
func TestDisableSKUConflictsWhenRequiredByCombo(t *testing.T) {
	service, repository, _ := newAuthorizedService(t, PermissionWrite, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	repository.products["tenant-1combo-prod"] = model.CatalogProduct{ID: "combo-prod", TenantID: "tenant-1", Code: "set", Name: "套餐", ProductType: "combo", Status: 1}
	repository.products["tenant-1item-prod"] = model.CatalogProduct{ID: "item-prod", TenantID: "tenant-1", Code: "item", Name: "单品", ProductType: "standard", Status: 1}
	repository.skus["tenant-1sku-1"] = model.CatalogSKU{ID: "sku-1", TenantID: "tenant-1", ProductID: "item-prod", Code: "item-1", Name: "单品1", Status: 1}
	repository.combos["tenant-1combo-1"] = model.CatalogCombo{ID: "combo-1", TenantID: "tenant-1", ProductID: "combo-prod", Code: "set-1", Name: "午市套餐", Status: 1}
	repository.comboGroups["tenant-1group-1"] = model.CatalogComboGroup{ID: "group-1", TenantID: "tenant-1", ComboID: "combo-1", Name: "主食", MinSelect: 1, MaxSelect: 1}
	repository.comboOptions["tenant-1opt-1"] = model.CatalogComboOption{ID: "opt-1", TenantID: "tenant-1", ComboGroupID: "group-1", SKUID: "sku-1", IsDefault: true, Status: 1}

	_, err := service.SetSKUStatus(context.Background(), actor, "store-1", "sku-1", 2)
	if gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("停用被套餐依赖的 SKU 应冲突：%v", err)
	}
	if repository.skus["tenant-1sku-1"].Status != 1 {
		t.Fatal("冲突后不得改写 SKU 状态")
	}
}

// TestSetStoreSKUAvailabilityOverlaysLatestPublishedMenu 验证设置门店 SKU 可售后，会覆盖到最新已发布菜单快照。
func TestSetStoreSKUAvailabilityOverlaysLatestPublishedMenu(t *testing.T) {
	service, repository, _ := newAuthorizedService(t, PermissionRead, PermissionWrite)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	snapshot := model.MenuSnapshot{
		SchemaVersion: 2, StoreID: "store-1", Version: 1, PublishedAt: time.Date(2026, 11, 24, 9, 0, 0, 0, time.UTC),
		Categories: []model.DraftMenuCategory{{
			ID: "cat-1", Code: "drink", Name: "饮品",
			Products: []model.DraftMenuProduct{{
				ID: "prod-1", Code: "tea", Name: "茶", ProductType: "standard",
				SKUs: []model.DraftMenuSKU{{ID: "sku-1", Code: "tea-hot", Name: "热茶", FinalPriceAmount: 1200, Available: true}},
			}},
		}},
	}
	encoded, err := json.Marshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	repository.skus["tenant-1sku-1"] = model.CatalogSKU{ID: "sku-1", TenantID: "tenant-1", ProductID: "prod-1", Code: "tea-hot", Name: "热茶", PriceAmount: 1200, Status: 1}
	repository.publications = []model.MenuPublication{{
		ID: "pub-1", TenantID: "tenant-1", StoreID: "store-1", Version: 1, IdempotencyKey: "publish-1",
		Snapshot: encoded, SnapshotSHA256: "abc", PublishedBy: "user-1", PublishedAt: snapshot.PublishedAt,
	}}

	if _, err = service.SetStoreSKUAvailability(context.Background(), actor, "store-1", "sku-1", false); err != nil {
		t.Fatal(err)
	}
	latest, err := service.GetLatestPublishedMenu(context.Background(), actor, "store-1")
	if err != nil {
		t.Fatal(err)
	}
	if latest.SnapshotSHA256 != "abc" {
		t.Fatalf("沽清不得改写已发布快照哈希：%s", latest.SnapshotSHA256)
	}
	var live model.MenuSnapshot
	if err = json.Unmarshal(latest.Snapshot, &live); err != nil {
		t.Fatal(err)
	}
	if live.Categories[0].Products[0].SKUs[0].Available {
		t.Fatal("收银读取最新发布菜单应立即看到沽清")
	}
	historical, err := service.GetPublishedMenuVersion(context.Background(), actor, "store-1", 1)
	if err != nil {
		t.Fatal(err)
	}
	var frozen model.MenuSnapshot
	if err = json.Unmarshal(historical.Snapshot, &frozen); err != nil {
		t.Fatal(err)
	}
	if !frozen.Categories[0].Products[0].SKUs[0].Available {
		t.Fatal("历史版本应保留发布时的可售状态")
	}
	page, err := service.ListMenuPublications(context.Background(), actor, "store-1", 1, 20)
	if err != nil || page.Total != 1 || page.Items[0].Version != 1 || page.Items[0].SnapshotSHA256 != "abc" {
		t.Fatalf("测试未通过：参数1=%v，参数2=%+v", err, page)
	}
}

// TestLatestPublishedMenuDoesNotIncludeDraftOnlyItems 验证最新已发布菜单不包含仅存在于草稿中的商品。
func TestLatestPublishedMenuDoesNotIncludeDraftOnlyItems(t *testing.T) {
	service, repository, _ := newAuthorizedService(t, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	snapshot := model.MenuSnapshot{
		SchemaVersion: 2, StoreID: "store-1", Version: 1,
		Categories: []model.DraftMenuCategory{{ID: "cat-1", Code: "drink", Name: "饮品", Products: []model.DraftMenuProduct{}}},
	}
	encoded, _ := json.Marshal(snapshot)
	repository.publications = []model.MenuPublication{{
		ID: "pub-1", TenantID: "tenant-1", StoreID: "store-1", Version: 1, Snapshot: encoded, SnapshotSHA256: "sha",
	}}
	repository.draft = model.DraftMenu{SchemaVersion: 2, StoreID: "store-1", Categories: []model.DraftMenuCategory{{
		ID: "cat-1", Code: "drink", Name: "饮品",
		Products: []model.DraftMenuProduct{{ID: "draft-only", Code: "new", Name: "未发布商品", ProductType: "standard"}},
	}}}
	latest, err := service.GetLatestPublishedMenu(context.Background(), actor, "store-1")
	if err != nil {
		t.Fatal(err)
	}
	if string(latest.Snapshot) != string(encoded) {
		t.Fatal("已发布菜单不得包含仅存在于草稿中的商品")
	}
	draft, err := service.GetDraftMenu(context.Background(), actor, "store-1")
	if err != nil || len(draft.Categories[0].Products) != 1 || draft.Categories[0].Products[0].ID != "draft-only" {
		t.Fatalf("草稿仍应包含未发布商品：%v %+v", err, draft)
	}
}

// TestDisableComboConflictsWhenProductStillActive 验证套餐对应商品仍启用时，停用套餐会返回冲突。
func TestDisableComboConflictsWhenProductStillActive(t *testing.T) {
	service, repository, _ := newAuthorizedService(t, PermissionWrite)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	repository.products["tenant-1prod-1"] = model.CatalogProduct{ID: "prod-1", TenantID: "tenant-1", Code: "set", Name: "套餐", ProductType: "combo", Status: 1}
	repository.combos["tenant-1combo-1"] = model.CatalogCombo{ID: "combo-1", TenantID: "tenant-1", ProductID: "prod-1", Code: "set-1", Name: "套餐", Status: 1}
	_, err := service.SetComboStatus(context.Background(), actor, "store-1", "combo-1", 2)
	if gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("启用中的套餐商品不得直接停用套餐：%v", err)
	}
}
