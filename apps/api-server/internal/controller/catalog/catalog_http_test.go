package catalog

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"api-server/internal/model"
	catalogService "api-server/internal/service/catalog"
	"api-server/internal/service/identity"
	appMiddleware "api-server/internal/service/middleware"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/net/ghttp"
	"github.com/gogf/gf/v2/net/gtcp"
	"github.com/gogf/gf/v2/util/guid"
)

// apiBase 是测试服务器挂载的接口根路径，与生产路由分组（.env 的 NOVA_API_PREFIX + NOVA_API_VERSION）保持一致。
const apiBase = "/nova/pos/v1"

type catalogHTTPAuthenticator struct{}

// Authenticate 测试用认证：token 为 selected 时带上门店 store-1，否则表示未选门店。
func (catalogHTTPAuthenticator) Authenticate(_ context.Context, token string) (*identity.AccessClaims, error) {
	claims := &identity.AccessClaims{TenantID: "tenant-1", UserID: "user-1", SessionID: "session-1", TokenVersion: 1}
	if token == "selected" {
		claims.StoreID = "store-1"
	}
	return claims, nil
}

type catalogHTTPAuthorization struct{}

// GetAuthorization 测试用授权：返回目录读取、写入和发布权限以及 store-1 范围。
func (catalogHTTPAuthorization) GetAuthorization(context.Context, string, string) (identity.Authorization, error) {
	return identity.Authorization{Permissions: []string{catalogService.PermissionRead, catalogService.PermissionWrite, catalogService.PermissionPublish}, Stores: []model.StoreScope{{StoreID: "store-1"}}}, nil
}

type catalogHTTPRepository struct {
	categories            map[string]model.CatalogCategory
	products              map[string]model.CatalogProduct
	skus                  map[string]model.CatalogSKU
	specGroups            map[string]model.CatalogSpecGroup
	specValues            map[string]model.CatalogSpecValue
	productSpecGroups     []model.CatalogProductSpecGroup
	skuSpecValues         []model.CatalogSKUSpecValue
	modifierGroups        map[string]model.CatalogModifierGroup
	modifiers             map[string]model.CatalogModifier
	productModifierGroups []model.CatalogProductModifierGroup
	combos                map[string]model.CatalogCombo
	comboGroups           map[string]model.CatalogComboGroup
	comboOptions          map[string]model.CatalogComboOption
	storeSKUOverrides     map[string]model.StoreSKUOverride
	overrideWrites        int
	draft                 model.DraftMenu
	version               uint64
	publications          []model.MenuPublication
	orderItemSKUs         map[string]int
}

// newCatalogHTTPRepository 构造内存版目录测试仓储，初始化各实体映射。
func newCatalogHTTPRepository() *catalogHTTPRepository {
	return &catalogHTTPRepository{
		categories:        map[string]model.CatalogCategory{},
		products:          map[string]model.CatalogProduct{},
		skus:              map[string]model.CatalogSKU{},
		specGroups:        map[string]model.CatalogSpecGroup{},
		specValues:        map[string]model.CatalogSpecValue{},
		modifierGroups:    map[string]model.CatalogModifierGroup{},
		modifiers:         map[string]model.CatalogModifier{},
		combos:            map[string]model.CatalogCombo{},
		comboGroups:       map[string]model.CatalogComboGroup{},
		comboOptions:      map[string]model.CatalogComboOption{},
		storeSKUOverrides: map[string]model.StoreSKUOverride{},
		orderItemSKUs:     map[string]int{},
		draft:             model.DraftMenu{StoreID: "store-1", Categories: []model.DraftMenuCategory{}},
	}
}

// CreateCategory 测试仓储：将分类写入内存映射。
func (r *catalogHTTPRepository) CreateCategory(_ context.Context, v model.CatalogCategory) error {
	r.categories[v.TenantID+v.ID] = v
	return nil
}

// GetCategory 测试仓储：从内存映射读取分类，没有则返回空。
func (r *catalogHTTPRepository) GetCategory(_ context.Context, tenantID, id string) (*model.CatalogCategory, error) {
	v, ok := r.categories[tenantID+id]
	if !ok {
		return nil, nil
	}
	return &v, nil
}

// CreateProduct 测试仓储：将商品写入内存映射。
func (r *catalogHTTPRepository) CreateProduct(_ context.Context, v model.CatalogProduct) error {
	r.products[v.TenantID+v.ID] = v
	return nil
}

// GetProduct 测试仓储：从内存映射读取商品，没有则返回空。
func (r *catalogHTTPRepository) GetProduct(_ context.Context, tenantID, id string) (*model.CatalogProduct, error) {
	v, ok := r.products[tenantID+id]
	if !ok {
		return nil, nil
	}
	return &v, nil
}

// CreateSKU 测试仓储：将SKU写入内存映射。
func (r *catalogHTTPRepository) CreateSKU(_ context.Context, v model.CatalogSKU) error {
	r.skus[v.TenantID+v.ID] = v
	return nil
}

// GetSKU 测试仓储：从内存映射读取SKU，没有则返回空。
func (r *catalogHTTPRepository) GetSKU(_ context.Context, tenantID, id string) (*model.CatalogSKU, error) {
	v, ok := r.skus[tenantID+id]
	if !ok {
		return nil, nil
	}
	return &v, nil
}

// CreateSpecGroup 测试仓储：将规格组写入内存映射。
func (r *catalogHTTPRepository) CreateSpecGroup(_ context.Context, v model.CatalogSpecGroup) error {
	r.specGroups[v.TenantID+v.ID] = v
	return nil
}

// GetSpecGroup 测试仓储：从内存映射读取规格组，没有则返回空。
func (r *catalogHTTPRepository) GetSpecGroup(_ context.Context, tenantID, id string) (*model.CatalogSpecGroup, error) {
	v, ok := r.specGroups[tenantID+id]
	if !ok {
		return nil, nil
	}
	return &v, nil
}

// CreateSpecValue 测试仓储：将规格值写入内存映射。
func (r *catalogHTTPRepository) CreateSpecValue(_ context.Context, v model.CatalogSpecValue) error {
	r.specValues[v.TenantID+v.ID] = v
	return nil
}

// GetSpecValue 测试仓储：从内存映射读取规格值，没有则返回空。
func (r *catalogHTTPRepository) GetSpecValue(_ context.Context, tenantID, id string) (*model.CatalogSpecValue, error) {
	v, ok := r.specValues[tenantID+id]
	if !ok {
		return nil, nil
	}
	return &v, nil
}

// BindProductSpecGroup 测试仓储：将商品规格组写入内存映射。
func (r *catalogHTTPRepository) BindProductSpecGroup(_ context.Context, v model.CatalogProductSpecGroup) error {
	r.productSpecGroups = append(r.productSpecGroups, v)
	return nil
}

// BindSKUSpecValue 测试仓储：将SKU 规格值写入内存映射。
func (r *catalogHTTPRepository) BindSKUSpecValue(_ context.Context, v model.CatalogSKUSpecValue) error {
	r.skuSpecValues = append(r.skuSpecValues, v)
	return nil
}

// CreateModifierGroup 测试仓储：将加料组写入内存映射。
func (r *catalogHTTPRepository) CreateModifierGroup(_ context.Context, v model.CatalogModifierGroup) error {
	r.modifierGroups[v.TenantID+v.ID] = v
	return nil
}

// GetModifierGroup 测试仓储：从内存映射读取加料组，没有则返回空。
func (r *catalogHTTPRepository) GetModifierGroup(_ context.Context, tenantID, id string) (*model.CatalogModifierGroup, error) {
	v, ok := r.modifierGroups[tenantID+id]
	if !ok {
		return nil, nil
	}
	return &v, nil
}

// CreateModifier 测试仓储：将加料项写入内存映射。
func (r *catalogHTTPRepository) CreateModifier(_ context.Context, v model.CatalogModifier) error {
	r.modifiers[v.TenantID+v.ID] = v
	return nil
}

// GetModifier 测试仓储：从内存映射读取加料项，没有则返回空。
func (r *catalogHTTPRepository) GetModifier(_ context.Context, tenantID, id string) (*model.CatalogModifier, error) {
	v, ok := r.modifiers[tenantID+id]
	if !ok {
		return nil, nil
	}
	return &v, nil
}

// BindProductModifierGroup 测试仓储：将商品加料组写入内存映射。
func (r *catalogHTTPRepository) BindProductModifierGroup(_ context.Context, v model.CatalogProductModifierGroup) error {
	r.productModifierGroups = append(r.productModifierGroups, v)
	return nil
}

// CreateCombo 测试仓储：将套餐写入内存映射。
func (r *catalogHTTPRepository) CreateCombo(_ context.Context, v model.CatalogCombo) error {
	r.combos[v.TenantID+v.ID] = v
	return nil
}

// GetCombo 测试仓储：从内存映射读取套餐，没有则返回空。
func (r *catalogHTTPRepository) GetCombo(_ context.Context, tenantID, id string) (*model.CatalogCombo, error) {
	v, ok := r.combos[tenantID+id]
	if !ok {
		return nil, nil
	}
	return &v, nil
}

// CreateComboGroup 测试仓储：将套餐分组写入内存映射。
func (r *catalogHTTPRepository) CreateComboGroup(_ context.Context, v model.CatalogComboGroup) error {
	r.comboGroups[v.TenantID+v.ID] = v
	return nil
}

// GetComboGroup 测试仓储：从内存映射读取套餐分组，没有则返回空。
func (r *catalogHTTPRepository) GetComboGroup(_ context.Context, tenantID, id string) (*model.CatalogComboGroup, error) {
	v, ok := r.comboGroups[tenantID+id]
	if !ok {
		return nil, nil
	}
	return &v, nil
}

// CreateComboOption 测试仓储：将套餐选项写入内存映射。
func (r *catalogHTTPRepository) CreateComboOption(_ context.Context, v model.CatalogComboOption) error {
	r.comboOptions[v.TenantID+v.ID] = v
	return nil
}

// GetComboOption 测试仓储：从内存映射读取套餐选项，没有则返回空。
func (r *catalogHTTPRepository) GetComboOption(_ context.Context, tenantID, id string) (*model.CatalogComboOption, error) {
	v, ok := r.comboOptions[tenantID+id]
	if !ok {
		return nil, nil
	}
	return &v, nil
}

// GetStoreSKUOverride 测试仓储：从内存映射读取门店 SKU 覆盖，没有则返回空。
func (r *catalogHTTPRepository) GetStoreSKUOverride(_ context.Context, tenantID, storeID, skuID string) (*model.StoreSKUOverride, error) {
	v, ok := r.storeSKUOverrides[tenantID+storeID+skuID]
	if !ok {
		return nil, nil
	}
	return &v, nil
}

// PutStoreSKUOverride 测试仓储：将门店 SKU 覆盖写入内存映射。
func (r *catalogHTTPRepository) PutStoreSKUOverride(_ context.Context, v model.StoreSKUOverride) error {
	r.overrideWrites++
	r.storeSKUOverrides[v.TenantID+v.StoreID+v.SKUID] = v
	return nil
}

// FindDraftMenu 测试仓储：在内存中处理草稿菜单相关操作。
func (r *catalogHTTPRepository) FindDraftMenu(context.Context, string, string) (model.DraftMenu, error) {
	return r.draft, nil
}

// FindLatestPublication 测试仓储：在内存中处理记录相关操作。
func (r *catalogHTTPRepository) FindLatestPublication(context.Context, string, string) (*model.MenuPublication, error) {
	if len(r.publications) == 0 {
		return nil, nil
	}
	v := r.publications[len(r.publications)-1]
	return &v, nil
}

// WithinPublishTransaction 测试仓储：在内存中处理记录相关操作。
func (r *catalogHTTPRepository) WithinPublishTransaction(ctx context.Context, _, _ string, fn func(catalogService.MenuPublishTransaction) error) error {
	return fn((*catalogHTTPPublishTransaction)(r))
}

type catalogHTTPPublishTransaction catalogHTTPRepository

// FindPublicationByIdempotency 测试发布事务：按幂等键查找已保存的菜单发布记录。
func (r *catalogHTTPPublishTransaction) FindPublicationByIdempotency(_ context.Context, key string) (*model.MenuPublication, error) {
	for _, v := range r.publications {
		if v.IdempotencyKey == key {
			x := v
			return &x, nil
		}
	}
	return nil, nil
}

// LockCurrentVersion 测试发布事务：返回当前锁定的菜单版本号。
func (r *catalogHTTPPublishTransaction) LockCurrentVersion(context.Context) (uint64, error) {
	return r.version, nil
}

// FindDraftMenu 测试发布事务：返回内存中的草稿菜单。
func (r *catalogHTTPPublishTransaction) FindDraftMenu(context.Context) (model.DraftMenu, error) {
	return r.draft, nil
}

// InsertPublication 测试发布事务：将新的菜单发布记录追加到内存。
func (r *catalogHTTPPublishTransaction) InsertPublication(_ context.Context, v model.MenuPublication) error {
	r.publications = append(r.publications, v)
	return nil
}

// InsertPlatformPublishAudit 测试发布事务桩：本用例不写平台发布审计，固定返回成功。
func (r *catalogHTTPPublishTransaction) InsertPlatformPublishAudit(context.Context, model.MenuPublication) error {
	return nil
}

// SetCurrentVersion 测试发布事务：更新内存中的当前菜单版本号。
func (r *catalogHTTPPublishTransaction) SetCurrentVersion(_ context.Context, v uint64) error {
	r.version = v
	return nil
}

type catalogHTTPEnvelope struct {
	Code int             `json:"code"`
	Data json.RawMessage `json:"data"`
}

// TestCatalogHTTPVerticalSlice 验证从创建分类到发布菜单的目录 HTTP 垂直链路。
func TestCatalogHTTPVerticalSlice(t *testing.T) {
	repository := newCatalogHTTPRepository()
	service, err := catalogService.NewService(repository, catalogHTTPAuthorization{})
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
	defer server.Shutdown()
	baseURL := fmt.Sprintf("http://127.0.0.1:%d", server.GetListenedPort())

	withoutBearer := catalogRequest(t, http.MethodGet, baseURL+apiBase+"/stores/store-1/menu/draft", "", "", "")
	if withoutBearer.status != http.StatusUnauthorized || withoutBearer.envelope.Code != 10002 {
		t.Fatalf("测试未通过：参数1=%+v", withoutBearer)
	}
	unselected := catalogRequest(t, http.MethodGet, baseURL+apiBase+"/stores/store-1/menu/draft", "unselected", "", "")
	if unselected.status != http.StatusForbidden || unselected.envelope.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%+v", unselected)
	}
	createdCategory := catalogRequest(t, http.MethodPost, baseURL+apiBase+"/catalog/categories", "selected", "", `{"code":"drink","name":"Drinks","sortOrder":1}`)
	if createdCategory.status != http.StatusOK || createdCategory.envelope.Code != 0 {
		t.Fatalf("测试未通过：参数1=%+v", createdCategory)
	}
	var category model.CatalogCategory
	if err = json.Unmarshal(createdCategory.envelope.Data, &category); err != nil {
		t.Fatal(err)
	}
	getCategory := catalogRequest(t, http.MethodGet, baseURL+apiBase+"/catalog/categories/"+category.ID, "selected", "", "")
	if getCategory.status != http.StatusOK {
		t.Fatalf("测试未通过：参数1=%+v", getCategory)
	}
	productBody := fmt.Sprintf(`{"categoryId":%q,"code":"tea","name":"Tea"}`, category.ID)
	createdProduct := catalogRequest(t, http.MethodPost, baseURL+apiBase+"/catalog/products", "selected", "", productBody)
	if createdProduct.status != http.StatusOK {
		t.Fatalf("测试未通过：参数1=%+v", createdProduct)
	}
	var product model.CatalogProduct
	_ = json.Unmarshal(createdProduct.envelope.Data, &product)
	getProduct := catalogRequest(t, http.MethodGet, baseURL+apiBase+"/catalog/products/"+product.ID, "selected", "", "")
	if getProduct.status != http.StatusOK || !bytes.Contains(getProduct.envelope.Data, []byte(`"code":"tea"`)) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", getProduct.status, getProduct.envelope.Data)
	}
	amount := int64(9_007_199_254_740_991)
	skuBody := fmt.Sprintf(`{"productId":%q,"code":"tea-large","name":"Large","priceAmount":%d}`, product.ID, amount)
	createdSKU := catalogRequest(t, http.MethodPost, baseURL+apiBase+"/catalog/skus", "selected", "", skuBody)
	if createdSKU.status != http.StatusOK {
		t.Fatalf("测试未通过：参数1=%+v", createdSKU)
	}
	var sku model.CatalogSKU
	_ = json.Unmarshal(createdSKU.envelope.Data, &sku)
	if sku.PriceAmount != amount {
		t.Fatalf("测试未通过：参数1=%d", sku.PriceAmount)
	}
	getSKU := catalogRequest(t, http.MethodGet, baseURL+apiBase+"/catalog/skus/"+sku.ID, "selected", "", "")
	if getSKU.status != http.StatusOK || !bytes.Contains(getSKU.envelope.Data, []byte(`"priceAmount":9007199254740991`)) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", getSKU.status, getSKU.envelope.Data)
	}

	createdSpecGroup := catalogRequest(t, http.MethodPost, baseURL+apiBase+"/catalog/spec-groups", "selected", "", `{"code":"size","name":"Size","selectionMode":"single","minSelect":1,"maxSelect":1}`)
	if createdSpecGroup.status != http.StatusOK {
		t.Fatalf("测试未通过：参数1=%+v", createdSpecGroup)
	}
	var specGroup model.CatalogSpecGroup
	if err = json.Unmarshal(createdSpecGroup.envelope.Data, &specGroup); err != nil {
		t.Fatal(err)
	}
	getSpecGroup := catalogRequest(t, http.MethodGet, baseURL+apiBase+"/catalog/spec-groups/"+specGroup.ID, "selected", "", "")
	if getSpecGroup.status != http.StatusOK || !bytes.Contains(getSpecGroup.envelope.Data, []byte(`"selectionMode":"single"`)) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", getSpecGroup.status, getSpecGroup.envelope.Data)
	}
	createdSpecValue := catalogRequest(t, http.MethodPost, baseURL+apiBase+"/catalog/spec-values", "selected", "", fmt.Sprintf(`{"specGroupId":%q,"code":"large","name":"Large"}`, specGroup.ID))
	if createdSpecValue.status != http.StatusOK {
		t.Fatalf("测试未通过：参数1=%+v", createdSpecValue)
	}
	var specValue model.CatalogSpecValue
	if err = json.Unmarshal(createdSpecValue.envelope.Data, &specValue); err != nil {
		t.Fatal(err)
	}
	getSpecValue := catalogRequest(t, http.MethodGet, baseURL+apiBase+"/catalog/spec-values/"+specValue.ID, "selected", "", "")
	if getSpecValue.status != http.StatusOK || !bytes.Contains(getSpecValue.envelope.Data, []byte(`"code":"large"`)) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", getSpecValue.status, getSpecValue.envelope.Data)
	}
	bindProductSpec := catalogRequest(t, http.MethodPost, baseURL+apiBase+"/catalog/products/"+product.ID+"/spec-groups", "selected", "", fmt.Sprintf(`{"specGroupId":%q,"sortOrder":1}`, specGroup.ID))
	if bindProductSpec.status != http.StatusOK || !bytes.Contains(bindProductSpec.envelope.Data, []byte(`"productId":"`+product.ID+`"`)) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", bindProductSpec.status, bindProductSpec.envelope.Data)
	}
	bindSKUSpec := catalogRequest(t, http.MethodPost, baseURL+apiBase+"/catalog/skus/"+sku.ID+"/spec-values", "selected", "", fmt.Sprintf(`{"specValueId":%q}`, specValue.ID))
	if bindSKUSpec.status != http.StatusOK || !bytes.Contains(bindSKUSpec.envelope.Data, []byte(`"specValueId":"`+specValue.ID+`"`)) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", bindSKUSpec.status, bindSKUSpec.envelope.Data)
	}

	createdModifierGroup := catalogRequest(t, http.MethodPost, baseURL+apiBase+"/catalog/modifier-groups", "selected", "", `{"code":"topping","name":"Topping","minSelect":0,"maxSelect":2,"allowRepeat":false}`)
	if createdModifierGroup.status != http.StatusOK {
		t.Fatalf("测试未通过：参数1=%+v", createdModifierGroup)
	}
	var modifierGroup model.CatalogModifierGroup
	if err = json.Unmarshal(createdModifierGroup.envelope.Data, &modifierGroup); err != nil {
		t.Fatal(err)
	}
	getModifierGroup := catalogRequest(t, http.MethodGet, baseURL+apiBase+"/catalog/modifier-groups/"+modifierGroup.ID, "selected", "", "")
	if getModifierGroup.status != http.StatusOK || !bytes.Contains(getModifierGroup.envelope.Data, []byte(`"maxSelect":2`)) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", getModifierGroup.status, getModifierGroup.envelope.Data)
	}
	createdModifier := catalogRequest(t, http.MethodPost, baseURL+apiBase+"/catalog/modifiers", "selected", "", fmt.Sprintf(`{"modifierGroupId":%q,"code":"pearl","name":"Pearl","priceAmount":200}`, modifierGroup.ID))
	if createdModifier.status != http.StatusOK {
		t.Fatalf("测试未通过：参数1=%+v", createdModifier)
	}
	var modifier model.CatalogModifier
	if err = json.Unmarshal(createdModifier.envelope.Data, &modifier); err != nil {
		t.Fatal(err)
	}
	getModifier := catalogRequest(t, http.MethodGet, baseURL+apiBase+"/catalog/modifiers/"+modifier.ID, "selected", "", "")
	if getModifier.status != http.StatusOK || !bytes.Contains(getModifier.envelope.Data, []byte(`"priceAmount":200`)) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", getModifier.status, getModifier.envelope.Data)
	}
	bindModifierGroup := catalogRequest(t, http.MethodPost, baseURL+apiBase+"/catalog/products/"+product.ID+"/modifier-groups", "selected", "", fmt.Sprintf(`{"modifierGroupId":%q,"minSelect":0,"maxSelect":1}`, modifierGroup.ID))
	if bindModifierGroup.status != http.StatusOK || !bytes.Contains(bindModifierGroup.envelope.Data, []byte(`"maxSelect":1`)) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", bindModifierGroup.status, bindModifierGroup.envelope.Data)
	}

	createdCombo := catalogRequest(t, http.MethodPost, baseURL+apiBase+"/catalog/combos", "selected", "", fmt.Sprintf(`{"productId":%q,"code":"lunch","name":"Lunch Combo"}`, product.ID))
	if createdCombo.status != http.StatusOK {
		t.Fatalf("测试未通过：参数1=%+v", createdCombo)
	}
	var combo model.CatalogCombo
	if err = json.Unmarshal(createdCombo.envelope.Data, &combo); err != nil {
		t.Fatal(err)
	}
	getCombo := catalogRequest(t, http.MethodGet, baseURL+apiBase+"/catalog/combos/"+combo.ID, "selected", "", "")
	if getCombo.status != http.StatusOK || !bytes.Contains(getCombo.envelope.Data, []byte(`"code":"lunch"`)) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", getCombo.status, getCombo.envelope.Data)
	}
	createdComboGroup := catalogRequest(t, http.MethodPost, baseURL+apiBase+"/catalog/combos/"+combo.ID+"/groups", "selected", "", `{"name":"Main","minSelect":1,"maxSelect":1}`)
	if createdComboGroup.status != http.StatusOK {
		t.Fatalf("测试未通过：参数1=%+v", createdComboGroup)
	}
	var comboGroup model.CatalogComboGroup
	if err = json.Unmarshal(createdComboGroup.envelope.Data, &comboGroup); err != nil {
		t.Fatal(err)
	}
	getComboGroup := catalogRequest(t, http.MethodGet, baseURL+apiBase+"/catalog/combo-groups/"+comboGroup.ID, "selected", "", "")
	if getComboGroup.status != http.StatusOK || !bytes.Contains(getComboGroup.envelope.Data, []byte(`"comboId":"`+combo.ID+`"`)) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", getComboGroup.status, getComboGroup.envelope.Data)
	}
	createdComboOption := catalogRequest(t, http.MethodPost, baseURL+apiBase+"/catalog/combo-groups/"+comboGroup.ID+"/options", "selected", "", fmt.Sprintf(`{"skuId":%q,"priceDeltaAmount":-250,"isDefault":false}`, sku.ID))
	if createdComboOption.status != http.StatusOK {
		t.Fatalf("测试未通过：参数1=%+v", createdComboOption)
	}
	var comboOption model.CatalogComboOption
	if err = json.Unmarshal(createdComboOption.envelope.Data, &comboOption); err != nil {
		t.Fatal(err)
	}
	getComboOption := catalogRequest(t, http.MethodGet, baseURL+apiBase+"/catalog/combo-options/"+comboOption.ID, "selected", "", "")
	if getComboOption.status != http.StatusOK || !bytes.Contains(getComboOption.envelope.Data, []byte(`"priceDeltaAmount":-250`)) || !bytes.Contains(getComboOption.envelope.Data, []byte(`"isDefault":false`)) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", getComboOption.status, getComboOption.envelope.Data)
	}

	overrideURL := baseURL + apiBase + "/stores/store-1/skus/" + sku.ID + "/override"
	putInheritedOverride := catalogRequest(t, http.MethodPut, overrideURL, "selected", "", `{}`)
	if putInheritedOverride.status != http.StatusOK || !bytes.Contains(putInheritedOverride.envelope.Data, []byte(`"priceAmount":null`)) || !bytes.Contains(putInheritedOverride.envelope.Data, []byte(`"isAvailable":null`)) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", putInheritedOverride.status, putInheritedOverride.envelope.Data)
	}
	getInheritedOverride := catalogRequest(t, http.MethodGet, overrideURL, "selected", "", "")
	if getInheritedOverride.status != http.StatusOK || !bytes.Contains(getInheritedOverride.envelope.Data, []byte(`"priceAmount":null`)) || !bytes.Contains(getInheritedOverride.envelope.Data, []byte(`"isAvailable":null`)) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", getInheritedOverride.status, getInheritedOverride.envelope.Data)
	}
	putZeroFalseOverride := catalogRequest(t, http.MethodPut, overrideURL, "selected", "", `{"priceAmount":0,"isAvailable":false}`)
	if putZeroFalseOverride.status != http.StatusOK || !bytes.Contains(putZeroFalseOverride.envelope.Data, []byte(`"priceAmount":0`)) || !bytes.Contains(putZeroFalseOverride.envelope.Data, []byte(`"isAvailable":false`)) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", putZeroFalseOverride.status, putZeroFalseOverride.envelope.Data)
	}
	getZeroFalseOverride := catalogRequest(t, http.MethodGet, overrideURL, "selected", "", "")
	if getZeroFalseOverride.status != http.StatusOK || !bytes.Contains(getZeroFalseOverride.envelope.Data, []byte(`"priceAmount":0`)) || !bytes.Contains(getZeroFalseOverride.envelope.Data, []byte(`"isAvailable":false`)) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", getZeroFalseOverride.status, getZeroFalseOverride.envelope.Data)
	}
	writesBeforeMismatch := repository.overrideWrites
	mismatchedOverride := catalogRequest(t, http.MethodPut, baseURL+apiBase+"/stores/store-2/skus/"+sku.ID+"/override", "selected", "", `{"priceAmount":0,"isAvailable":false}`)
	if mismatchedOverride.status != http.StatusForbidden || mismatchedOverride.envelope.Code != 10003 || repository.overrideWrites != writesBeforeMismatch {
		t.Fatalf("测试未通过：参数1=%+v，参数2=%d，参数3=%d", mismatchedOverride, repository.overrideWrites, writesBeforeMismatch)
	}

	if len(repository.productSpecGroups) != 1 || len(repository.skuSpecValues) != 1 || len(repository.productModifierGroups) != 1 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%d，参数3=%d", len(repository.productSpecGroups), len(repository.skuSpecValues), len(repository.productModifierGroups))
	}

	repository.draft = model.DraftMenu{StoreID: "store-1", Categories: []model.DraftMenuCategory{{
		ID: category.ID, Code: category.Code, Name: category.Name, Products: []model.DraftMenuProduct{{
			ID: product.ID, Code: product.Code, Name: product.Name, ProductType: product.ProductType,
			SKUs:           []model.DraftMenuSKU{{ID: sku.ID, Code: sku.Code, Name: sku.Name, FinalPriceAmount: sku.PriceAmount, Available: true, SpecValueIDs: []string{specValue.ID}}},
			SpecGroups:     []model.DraftMenuSpecGroup{{ID: specGroup.ID, Code: specGroup.Code, Name: specGroup.Name, SelectionMode: specGroup.SelectionMode, MinSelect: 1, MaxSelect: 1, Values: []model.DraftMenuSpecValue{{ID: specValue.ID, Code: specValue.Code, Name: specValue.Name}}}},
			ModifierGroups: []model.DraftMenuModifierGroup{{ID: modifierGroup.ID, Code: modifierGroup.Code, Name: modifierGroup.Name, MaxSelect: 1, Modifiers: []model.DraftMenuModifier{{ID: modifier.ID, Code: modifier.Code, Name: modifier.Name, PriceAmount: modifier.PriceAmount}}}},
		}, {
			ID: "combo-product", Code: "tea-set", Name: "Tea Set", ProductType: "combo",
			SKUs:  []model.DraftMenuSKU{{ID: "combo-sku", Code: "tea-set-one", Name: "Tea Set", FinalPriceAmount: 1800, Available: true}},
			Combo: &model.DraftMenuCombo{ID: combo.ID, Code: combo.Code, Name: combo.Name, Groups: []model.DraftMenuComboGroup{{ID: comboGroup.ID, Name: comboGroup.Name, MinSelect: 1, MaxSelect: 1, Options: []model.DraftMenuComboOption{{ID: comboOption.ID, SKUID: sku.ID, Code: sku.Code, Name: sku.Name, ProductID: product.ID, ProductCode: product.Code, ProductName: product.Name, Available: true, PriceDeltaAmount: comboOption.PriceDeltaAmount, IsDefault: true}}}}},
		}},
	}}}
	draft := catalogRequest(t, http.MethodGet, baseURL+apiBase+"/stores/store-1/menu/draft", "selected", "", "")
	if draft.status != http.StatusOK {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", draft.status, draft.envelope.Data)
	}
	var draftMenu model.DraftMenu
	if err = json.Unmarshal(draft.envelope.Data, &draftMenu); err != nil {
		t.Fatal(err)
	}
	standardDraft := draftMenu.Categories[0].Products[0]
	comboDraft := draftMenu.Categories[0].Products[1]
	if draftMenu.SchemaVersion != 2 || standardDraft.SKUs[0].FinalPriceAmount != amount || standardDraft.SKUs[0].SpecValueIDs[0] != specValue.ID ||
		standardDraft.SpecGroups[0].Values[0].ID != specValue.ID || standardDraft.ModifierGroups[0].Modifiers[0].ID != modifier.ID ||
		comboDraft.Combo == nil || comboDraft.Combo.Groups[0].Options[0].ID != comboOption.ID {
		t.Fatalf("测试未通过：参数1=%#v", draftMenu)
	}
	wrongStore := catalogRequest(t, http.MethodGet, baseURL+apiBase+"/stores/store-2/menu/draft", "selected", "", "")
	if wrongStore.status != http.StatusForbidden {
		t.Fatalf("测试未通过：参数1=%+v", wrongStore)
	}
	missingKey := catalogRequest(t, http.MethodPost, baseURL+apiBase+"/stores/store-1/menu/publish", "selected", "", `{}`)
	if missingKey.status != http.StatusBadRequest || missingKey.envelope.Code != 10001 {
		t.Fatalf("测试未通过：参数1=%+v", missingKey)
	}
	published := catalogRequest(t, http.MethodPost, baseURL+apiBase+"/stores/store-1/menu/publish", "selected", "publish-1", `{}`)
	if published.status != http.StatusOK {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", published.status, published.envelope.Data)
	}
	var publication model.MenuPublication
	if err = json.Unmarshal(published.envelope.Data, &publication); err != nil {
		t.Fatal(err)
	}
	var snapshot model.MenuSnapshot
	if err = json.Unmarshal(publication.Snapshot, &snapshot); err != nil {
		t.Fatal(err)
	}
	if publication.Version != 1 || snapshot.SchemaVersion != 2 || snapshot.Categories[0].Products[0].SpecGroups[0].Values[0].ID != specValue.ID ||
		snapshot.Categories[0].Products[0].ModifierGroups[0].Modifiers[0].ID != modifier.ID || snapshot.Categories[0].Products[1].Combo.Groups[0].Options[0].ID != comboOption.ID {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%#v", publication, snapshot)
	}
	idempotent := catalogRequest(t, http.MethodPost, baseURL+apiBase+"/stores/store-1/menu/publish", "selected", "publish-1", `{}`)
	if idempotent.status != http.StatusOK || len(repository.publications) != 1 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%d", idempotent.status, len(repository.publications))
	}
	latest := catalogRequest(t, http.MethodGet, baseURL+apiBase+"/stores/store-1/menu/published/latest", "selected", "", "")
	if latest.status != http.StatusOK || !bytes.Contains(latest.envelope.Data, []byte(`"idempotencyKey":"publish-1"`)) {
		t.Fatalf("测试未通过：参数1=%d，参数2=%s", latest.status, latest.envelope.Data)
	}
}

type catalogHTTPResult struct {
	status   int
	envelope catalogHTTPEnvelope
}

// catalogRequest 测试辅助：发起目录 HTTP 请求并解析统一响应信封。
func catalogRequest(t *testing.T, method, url, token, key, body string) catalogHTTPResult {
	t.Helper()
	req, err := http.NewRequest(method, url, bytes.NewBufferString(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	if key != "" {
		req.Header.Set("Idempotency-Key", key)
	}
	response, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	var envelope catalogHTTPEnvelope
	if err = json.NewDecoder(response.Body).Decode(&envelope); err != nil {
		t.Fatal(err)
	}
	return catalogHTTPResult{status: response.StatusCode, envelope: envelope}
}
