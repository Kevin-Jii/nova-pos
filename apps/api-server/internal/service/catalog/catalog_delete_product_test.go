package catalog

import (
	"context"
	"testing"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

// TestDeleteProductRemovesUnreferencedProduct 验证删除未被订单或套餐引用的商品可以成功。
func TestDeleteProductRemovesUnreferencedProduct(t *testing.T) {
	service, repository, _ := newAuthorizedService(t, PermissionWrite, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	repository.categories["tenant-1cat-1"] = model.CatalogCategory{ID: "cat-1", TenantID: "tenant-1", Code: "drink", Name: "饮品", Status: 1}
	repository.products["tenant-1prod-1"] = model.CatalogProduct{ID: "prod-1", TenantID: "tenant-1", CategoryID: "cat-1", Code: "tea", Name: "茶", ProductType: "standard", Status: 1}
	repository.skus["tenant-1sku-1"] = model.CatalogSKU{ID: "sku-1", TenantID: "tenant-1", ProductID: "prod-1", Code: "tea-hot", Name: "热茶", PriceAmount: 1200, Status: 1}

	deleted, err := service.DeleteProduct(context.Background(), actor, "store-1", "prod-1")
	if err != nil || deleted == nil || deleted.ID != "prod-1" {
		t.Fatalf("应删除未被引用的商品：err=%v deleted=%+v", err, deleted)
	}
	if _, ok := repository.products["tenant-1prod-1"]; ok {
		t.Fatal("删除后商品记录应不存在")
	}
	if _, ok := repository.skus["tenant-1sku-1"]; ok {
		t.Fatal("删除后 SKU 记录应不存在")
	}
}

// TestDeleteProductRejectsOrderReference 验证商品仍被订单引用时拒绝删除。
func TestDeleteProductRejectsOrderReference(t *testing.T) {
	service, repository, _ := newAuthorizedService(t, PermissionWrite, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	repository.products["tenant-1prod-1"] = model.CatalogProduct{ID: "prod-1", TenantID: "tenant-1", CategoryID: "cat-1", Code: "tea", Name: "茶", ProductType: "standard", Status: 1}
	repository.skus["tenant-1sku-1"] = model.CatalogSKU{ID: "sku-1", TenantID: "tenant-1", ProductID: "prod-1", Code: "tea-hot", Name: "热茶", Status: 1}
	repository.orderItemSKUs["tenant-1sku-1"] = 1

	_, err := service.DeleteProduct(context.Background(), actor, "store-1", "prod-1")
	if gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("被订单引用时应拒绝删除：%v", err)
	}
	if err == nil || err.Error() == "" || !containsKeyword("无法删除", err.Error()) {
		t.Fatalf("应返回明确的中文错误：%v", err)
	}
	if _, ok := repository.products["tenant-1prod-1"]; !ok {
		t.Fatal("拒绝删除后商品应仍然存在")
	}
}

// TestDeleteProductRejectsOtherComboReference 验证商品仍被其他套餐引用时拒绝删除。
func TestDeleteProductRejectsOtherComboReference(t *testing.T) {
	service, repository, _ := newAuthorizedService(t, PermissionWrite, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	repository.products["tenant-1prod-1"] = model.CatalogProduct{ID: "prod-1", TenantID: "tenant-1", Code: "tea", Name: "茶", ProductType: "standard", Status: 1}
	repository.products["tenant-1combo-prod"] = model.CatalogProduct{ID: "combo-prod", TenantID: "tenant-1", Code: "set", Name: "套餐", ProductType: "combo", Status: 1}
	repository.skus["tenant-1sku-1"] = model.CatalogSKU{ID: "sku-1", TenantID: "tenant-1", ProductID: "prod-1", Code: "tea-hot", Name: "热茶", Status: 1}
	repository.combos["tenant-1combo-1"] = model.CatalogCombo{ID: "combo-1", TenantID: "tenant-1", ProductID: "combo-prod", Code: "set-1", Name: "午市套餐", Status: 1}
	repository.comboGroups["tenant-1group-1"] = model.CatalogComboGroup{ID: "group-1", TenantID: "tenant-1", ComboID: "combo-1", Name: "主食", MinSelect: 1, MaxSelect: 1}
	repository.comboOptions["tenant-1opt-1"] = model.CatalogComboOption{ID: "opt-1", TenantID: "tenant-1", ComboGroupID: "group-1", SKUID: "sku-1", Status: 1}

	_, err := service.DeleteProduct(context.Background(), actor, "store-1", "prod-1")
	if gerror.Code(err).Code() != consts.CodeConflict.Code() {
		t.Fatalf("被其他套餐引用时应拒绝删除：%v", err)
	}
}

// TestDeleteProductRequiresWrite 验证删除商品必须具备写权限。
func TestDeleteProductRequiresWrite(t *testing.T) {
	service, repository, _ := newAuthorizedService(t, PermissionRead)
	actor := Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	repository.products["tenant-1prod-1"] = model.CatalogProduct{ID: "prod-1", TenantID: "tenant-1", Code: "tea", Name: "茶", ProductType: "standard", Status: 1}
	_, err := service.DeleteProduct(context.Background(), actor, "store-1", "prod-1")
	if gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("只读权限不得删除商品：%v", err)
	}
}
