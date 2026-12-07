package catalog

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"api-server/internal/model"
	catalogService "api-server/internal/service/catalog"
	appMiddleware "api-server/internal/service/middleware"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/net/gtcp"
	"github.com/gogf/gf/v2/util/guid"
)

// startCatalogHTTPServer 测试辅助：启动绑定内存目录仓储的 HTTP 服务，并返回基址。
func startCatalogHTTPServer(t *testing.T, repository *catalogHTTPRepository, auth catalogHTTPAuthorization) string {
	t.Helper()
	service, err := catalogService.NewService(repository, auth)
	if err != nil {
		t.Fatal(err)
	}
	server := g.Server(guid.S())
	server.SetPort(gtcp.MustGetFreePort())
	server.SetDumpRouterMap(false)
	server.SetAccessLogEnabled(false)
	server.SetErrorLogEnabled(false)
	server.Use(appMiddleware.RequestContext, appMiddleware.HandlerResponse)
	server.Group(apiBase, func(group *ghttp.RouterGroup) {
		group.Group("/", func(protected *ghttp.RouterGroup) {
			protected.Middleware(appMiddleware.Authenticator(catalogHTTPAuthenticator{}))
			protected.Bind(NewV1(service))
		})
	})
	if err = server.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = server.Shutdown() })
	return fmt.Sprintf("http://127.0.0.1:%d", server.GetListenedPort())
}

// TestCatalogHTTPListUpdateDisableSoldOutAndVersions 验证目录列表、更新、停用、售罄和发布版本相关 HTTP 流程。
func TestCatalogHTTPListUpdateDisableSoldOutAndVersions(t *testing.T) {
	repository := newCatalogHTTPRepository()
	baseURL := startCatalogHTTPServer(t, repository, catalogHTTPAuthorization{})

	createdCategory := catalogRequest(t, http.MethodPost, baseURL+apiBase+"/catalog/categories", "selected", "", `{"code":"drink","name":"饮品","sortOrder":1}`)
	if createdCategory.status != http.StatusOK || createdCategory.envelope.Code != 0 {
		t.Fatalf("测试未通过：参数1=%+v", createdCategory)
	}
	var category model.CatalogCategory
	if err := json.Unmarshal(createdCategory.envelope.Data, &category); err != nil {
		t.Fatal(err)
	}
	updatedCategory := catalogRequest(t, http.MethodPut, baseURL+apiBase+"/catalog/categories/"+category.ID, "selected", "", `{"code":"drink","name":"饮料","sortOrder":1}`)
	if updatedCategory.status != http.StatusOK || !containsData(updatedCategory, `"name":"饮料"`) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", updatedCategory.status, updatedCategory.envelope.Data)
	}
	listed := catalogRequest(t, http.MethodGet, baseURL+apiBase+"/catalog/categories?keyword=饮料&page=1&pageSize=20", "selected", "", "")
	if listed.status != http.StatusOK || !containsData(listed, `"total":1`) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", listed.status, listed.envelope.Data)
	}

	createdProduct := catalogRequest(t, http.MethodPost, baseURL+apiBase+"/catalog/products", "selected", "", fmt.Sprintf(`{"categoryId":%q,"code":"tea","name":"茶"}`, category.ID))
	if createdProduct.status != http.StatusOK {
		t.Fatalf("测试未通过：参数1=%+v", createdProduct)
	}
	var product model.CatalogProduct
	_ = json.Unmarshal(createdProduct.envelope.Data, &product)
	createdSKU := catalogRequest(t, http.MethodPost, baseURL+apiBase+"/catalog/skus", "selected", "", fmt.Sprintf(`{"productId":%q,"code":"tea-hot","name":"热茶","barcode":"6900001","priceAmount":1200,"costAmount":400}`, product.ID))
	if createdSKU.status != http.StatusOK {
		t.Fatalf("测试未通过：参数1=%+v", createdSKU)
	}
	var sku model.CatalogSKU
	_ = json.Unmarshal(createdSKU.envelope.Data, &sku)
	listedProducts := catalogRequest(t, http.MethodGet, baseURL+apiBase+"/catalog/products?keyword=6900001", "selected", "", "")
	if listedProducts.status != http.StatusOK || !containsData(listedProducts, `"barcode":"6900001"`) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", listedProducts.status, listedProducts.envelope.Data)
	}
	updatedSKU := catalogRequest(t, http.MethodPut, baseURL+apiBase+"/catalog/skus/"+sku.ID, "selected", "", `{"code":"tea-hot","name":"热茶大杯","barcode":"6900001","priceAmount":1500,"costAmount":500}`)
	if updatedSKU.status != http.StatusOK || !containsData(updatedSKU, `"priceAmount":1500`) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", updatedSKU.status, updatedSKU.envelope.Data)
	}

	disabled := catalogRequest(t, http.MethodPut, baseURL+apiBase+"/catalog/skus/"+sku.ID+"/status", "selected", "", `{"status":2}`)
	if disabled.status != http.StatusOK || !containsData(disabled, `"status":2`) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", disabled.status, disabled.envelope.Data)
	}
	enabled := catalogRequest(t, http.MethodPut, baseURL+apiBase+"/catalog/skus/"+sku.ID+"/status", "selected", "", `{"status":1}`)
	if enabled.status != http.StatusOK || !containsData(enabled, `"status":1`) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", enabled.status, enabled.envelope.Data)
	}

	soldOut := catalogRequest(t, http.MethodPost, baseURL+apiBase+"/stores/store-1/skus/"+sku.ID+"/sold-out", "selected", "", `{}`)
	if soldOut.status != http.StatusOK || !containsData(soldOut, `"isAvailable":false`) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", soldOut.status, soldOut.envelope.Data)
	}
	restored := catalogRequest(t, http.MethodPost, baseURL+apiBase+"/stores/store-1/skus/"+sku.ID+"/restore-available", "selected", "", `{}`)
	if restored.status != http.StatusOK || !containsData(restored, `"isAvailable":true`) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", restored.status, restored.envelope.Data)
	}

	repository.draft = model.DraftMenu{SchemaVersion: 2, StoreID: "store-1", Categories: []model.DraftMenuCategory{{
		ID: category.ID, Code: "drink", Name: "饮料", Products: []model.DraftMenuProduct{{
			ID: product.ID, Code: "tea", Name: "茶", ProductType: "standard",
			SKUs: []model.DraftMenuSKU{{ID: sku.ID, Code: "tea-hot", Name: "热茶大杯", FinalPriceAmount: 1500, Available: true}},
		}},
	}}}
	published := catalogRequest(t, http.MethodPost, baseURL+apiBase+"/stores/store-1/menu/publish", "selected", "publish-manage-1", `{}`)
	if published.status != http.StatusOK || published.envelope.Code != 0 {
		t.Fatalf("测试未通过：参数1=%+v", published)
	}
	versions := catalogRequest(t, http.MethodGet, baseURL+apiBase+"/stores/store-1/menu/publications?page=1&pageSize=20", "selected", "", "")
	if versions.status != http.StatusOK || !containsData(versions, `"version":1`) || !containsData(versions, `"total":1`) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", versions.status, versions.envelope.Data)
	}
	versioned := catalogRequest(t, http.MethodGet, baseURL+apiBase+"/stores/store-1/menu/publications/1", "selected", "", "")
	if versioned.status != http.StatusOK || !containsData(versioned, `"tea-hot"`) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", versioned.status, versioned.envelope.Data)
	}

	repository.draft.Categories[0].Products = append(repository.draft.Categories[0].Products, model.DraftMenuProduct{
		ID: "combo-draft", Code: "set", Name: "套餐", ProductType: "combo",
	})
	invalid := catalogRequest(t, http.MethodPost, baseURL+apiBase+"/stores/store-1/menu/publish", "selected", "publish-invalid", `{}`)
	if invalid.status != http.StatusConflict || invalid.envelope.Code != 10005 {
		t.Fatalf("不完整套餐发布应失败：参数1=%d，参数2=%d，参数3=%s", invalid.status, invalid.envelope.Code, invalid.envelope.Data)
	}
}

// containsData 判断 HTTP 响应数据中是否包含指定字符串。
func containsData(result catalogHTTPResult, needle string) bool {
	return bytes.Contains(result.envelope.Data, []byte(needle))
}
