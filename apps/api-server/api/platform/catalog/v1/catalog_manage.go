package v1

import (
	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

type ListCategoriesReq struct {
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/categories" tags:"商品目录" method:"get" summary:"分页查询商品分类" security:"Bearer"`
	Keyword  string `json:"keyword" in:"query" v:"length:0,128"`
	Status   uint   `json:"status" in:"query" v:"in:0,1,2"`
	Page     int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListCategoriesRes model.CatalogCategoryPage

type UpdateCategoryReq struct {
	TenantID    string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID     string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta      `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/categories/{categoryId}" tags:"商品目录" method:"put" summary:"更新商品分类" security:"Bearer"`
	CategoryID  string `json:"categoryId" in:"path" v:"required|length:1,26"`
	ParentID    string `json:"parentId" v:"length:0,26"`
	Code        string `json:"code" v:"required|length:1,64"`
	Name        string `json:"name" v:"required|length:1,128"`
	Description string `json:"description" v:"length:0,500"`
	SortOrder   int    `json:"sortOrder"`
}
type UpdateCategoryRes model.CatalogCategory

type SetCategoryStatusReq struct {
	TenantID   string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID    string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta     `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/categories/{categoryId}/status" tags:"商品目录" method:"put" summary:"启用或停用商品分类" security:"Bearer"`
	CategoryID string `json:"categoryId" in:"path" v:"required|length:1,26"`
	Status     uint8  `json:"status" v:"required|in:1,2"`
}
type SetCategoryStatusRes model.CatalogCategory

type DeleteCategoryReq struct {
	TenantID   string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID    string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta     `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/categories/{categoryId}" tags:"商品目录" method:"delete" summary:"删除商品分类" security:"Bearer"`
	CategoryID string `json:"categoryId" in:"path" v:"required|length:1,26"`
}
type DeleteCategoryRes struct{}

type UpdateUnitReq struct {
	TenantID  string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID   string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta    `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/units/{unitId}" tags:"商品目录" method:"put" summary:"更新商品单位" security:"Bearer"`
	UnitID    string `json:"unitId" in:"path" v:"required|length:1,26"`
	Name      string `json:"name" v:"required|length:1,32"`
	SortOrder int    `json:"sortOrder"`
}
type UpdateUnitRes model.CatalogUnit

type SetUnitStatusReq struct {
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/units/{unitId}/status" tags:"商品目录" method:"put" summary:"启用或停用商品单位" security:"Bearer"`
	UnitID   string `json:"unitId" in:"path" v:"required|length:1,26"`
	Status   uint8  `json:"status" v:"required|in:1,2"`
}
type SetUnitStatusRes model.CatalogUnit

type DeleteUnitReq struct {
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/units/{unitId}" tags:"商品目录" method:"delete" summary:"删除商品单位" security:"Bearer"`
	UnitID   string `json:"unitId" in:"path" v:"required|length:1,26"`
}
type DeleteUnitRes struct{}

type ListProductsReq struct {
	TenantID   string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID    string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta     `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/products" tags:"商品目录" method:"get" summary:"分页查询商品" security:"Bearer"`
	CategoryID string `json:"categoryId" in:"query" v:"length:0,26"`
	Keyword    string `json:"keyword" in:"query" v:"length:0,128"`
	Status     uint   `json:"status" in:"query" v:"in:0,1,2"`
	Page       int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize   int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListProductsRes model.CatalogProductPage

type GetProductDetailReq struct {
	TenantID  string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID   string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta    `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/products/{productId}/detail" tags:"商品目录" method:"get" summary:"获取商品详情" security:"Bearer"`
	ProductID string `json:"productId" in:"path" v:"required|length:1,26"`
}
type GetProductDetailRes model.CatalogProductDetail

type UpdateProductReq struct {
	TenantID    string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID     string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta      `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/products/{productId}" tags:"商品目录" method:"put" summary:"更新商品" security:"Bearer"`
	ProductID   string `json:"productId" in:"path" v:"required|length:1,26"`
	CategoryID  string `json:"categoryId" v:"required|length:1,26"`
	Code        string `json:"code" v:"length:0,64"`
	Name        string `json:"name" v:"required|length:1,128"`
	Description string `json:"description" v:"length:0,1000"`
	ImageURL    string `json:"imageUrl" v:"length:0,500"`
	ProductType string `json:"productType" v:"in:standard,combo"`
	UnitName    string `json:"unitName" v:"length:0,32"`
	UnitID      string `json:"unitId" v:"length:0,26"`
	SortOrder   int    `json:"sortOrder"`
}
type UpdateProductRes model.CatalogProduct

type SetProductStatusReq struct {
	TenantID  string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID   string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta    `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/products/{productId}/status" tags:"商品目录" method:"put" summary:"启用或停用商品" security:"Bearer"`
	ProductID string `json:"productId" in:"path" v:"required|length:1,26"`
	Status    uint8  `json:"status" v:"required|in:1,2"`
}
type SetProductStatusRes model.CatalogProduct

type DeleteProductReq struct {
	TenantID  string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID   string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta    `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/products/{productId}" tags:"商品目录" method:"delete" summary:"删除商品" security:"Bearer"`
	ProductID string `json:"productId" in:"path" v:"required|length:1,26"`
}
type DeleteProductRes model.CatalogProduct

type UpdateSKUReq struct {
	TenantID      string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID       string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta        `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/skus/{skuId}" tags:"商品目录" method:"put" summary:"更新 SKU" security:"Bearer"`
	SKUID         string   `json:"skuId" in:"path" v:"required|length:1,26"`
	Code          string   `json:"code" v:"length:0,64"`
	Name          string   `json:"name" v:"length:0,128"`
	Barcode       string   `json:"barcode" v:"length:0,64"`
	QuantityValue *float64 `json:"quantityValue"`
	UnitID        string   `json:"unitId" v:"length:0,26"`
	PriceAmount   int64    `json:"priceAmount" v:"min:0"`
	CostAmount    *int64   `json:"costAmount"`
	IsDefault     bool     `json:"isDefault"`
	SortOrder     int      `json:"sortOrder"`
}
type UpdateSKURes model.CatalogSKU

type SetSKUStatusReq struct {
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/skus/{skuId}/status" tags:"商品目录" method:"put" summary:"启用或停用 SKU" security:"Bearer"`
	SKUID    string `json:"skuId" in:"path" v:"required|length:1,26"`
	Status   uint8  `json:"status" v:"required|in:1,2"`
}
type SetSKUStatusRes model.CatalogSKU

type ListSpecGroupsReq struct {
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/spec-groups" tags:"商品目录" method:"get" summary:"分页查询规格组" security:"Bearer"`
	Keyword  string `json:"keyword" in:"query" v:"length:0,128"`
	Status   uint   `json:"status" in:"query" v:"in:0,1,2"`
	Page     int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListSpecGroupsRes model.CatalogSpecGroupPage

type UpdateSpecGroupReq struct {
	TenantID      string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID       string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta        `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/spec-groups/{specGroupId}" tags:"商品目录" method:"put" summary:"更新规格组" security:"Bearer"`
	SpecGroupID   string `json:"specGroupId" in:"path" v:"required|length:1,26"`
	Code          string `json:"code" v:"required|length:1,64"`
	Name          string `json:"name" v:"required|length:1,128"`
	SelectionMode string `json:"selectionMode" v:"in:single,multiple"`
	MinSelect     uint   `json:"minSelect" v:"max:65535"`
	MaxSelect     uint   `json:"maxSelect" v:"max:65535"`
	SortOrder     int    `json:"sortOrder"`
}
type UpdateSpecGroupRes model.CatalogSpecGroup

type SetSpecGroupStatusReq struct {
	TenantID    string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID     string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta      `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/spec-groups/{specGroupId}/status" tags:"商品目录" method:"put" summary:"启用或停用规格组" security:"Bearer"`
	SpecGroupID string `json:"specGroupId" in:"path" v:"required|length:1,26"`
	Status      uint8  `json:"status" v:"required|in:1,2"`
}
type SetSpecGroupStatusRes model.CatalogSpecGroup

type UpdateSpecValueReq struct {
	TenantID    string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID     string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta      `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/spec-values/{specValueId}" tags:"商品目录" method:"put" summary:"更新规格值" security:"Bearer"`
	SpecValueID string `json:"specValueId" in:"path" v:"required|length:1,26"`
	Code        string `json:"code" v:"required|length:1,64"`
	Name        string `json:"name" v:"required|length:1,128"`
	SortOrder   int    `json:"sortOrder"`
}
type UpdateSpecValueRes model.CatalogSpecValue

type SetSpecValueStatusReq struct {
	TenantID    string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID     string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta      `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/spec-values/{specValueId}/status" tags:"商品目录" method:"put" summary:"启用或停用规格值" security:"Bearer"`
	SpecValueID string `json:"specValueId" in:"path" v:"required|length:1,26"`
	Status      uint8  `json:"status" v:"required|in:1,2"`
}
type SetSpecValueStatusRes model.CatalogSpecValue

type ListModifierGroupsReq struct {
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/modifier-groups" tags:"商品目录" method:"get" summary:"分页查询加料组" security:"Bearer"`
	Keyword  string `json:"keyword" in:"query" v:"length:0,128"`
	Status   uint   `json:"status" in:"query" v:"in:0,1,2"`
	Page     int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListModifierGroupsRes model.CatalogModifierGroupPage

type UpdateModifierGroupReq struct {
	TenantID        string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID         string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta          `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/modifier-groups/{modifierGroupId}" tags:"商品目录" method:"put" summary:"更新加料组" security:"Bearer"`
	ModifierGroupID string `json:"modifierGroupId" in:"path" v:"required|length:1,26"`
	Code            string `json:"code" v:"required|length:1,64"`
	Name            string `json:"name" v:"required|length:1,128"`
	MinSelect       uint   `json:"minSelect" v:"max:65535"`
	MaxSelect       uint   `json:"maxSelect" v:"max:65535"`
	AllowRepeat     bool   `json:"allowRepeat"`
	SortOrder       int    `json:"sortOrder"`
}
type UpdateModifierGroupRes model.CatalogModifierGroup

type SetModifierGroupStatusReq struct {
	TenantID        string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID         string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta          `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/modifier-groups/{modifierGroupId}/status" tags:"商品目录" method:"put" summary:"启用或停用加料组" security:"Bearer"`
	ModifierGroupID string `json:"modifierGroupId" in:"path" v:"required|length:1,26"`
	Status          uint8  `json:"status" v:"required|in:1,2"`
}
type SetModifierGroupStatusRes model.CatalogModifierGroup

type UpdateModifierReq struct {
	TenantID    string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID     string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta      `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/modifiers/{modifierId}" tags:"商品目录" method:"put" summary:"更新加料项" security:"Bearer"`
	ModifierID  string `json:"modifierId" in:"path" v:"required|length:1,26"`
	Code        string `json:"code" v:"required|length:1,64"`
	Name        string `json:"name" v:"required|length:1,128"`
	PriceAmount int64  `json:"priceAmount" v:"min:0"`
	SortOrder   int    `json:"sortOrder"`
}
type UpdateModifierRes model.CatalogModifier

type SetModifierStatusReq struct {
	TenantID   string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID    string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta     `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/modifiers/{modifierId}/status" tags:"商品目录" method:"put" summary:"启用或停用加料项" security:"Bearer"`
	ModifierID string `json:"modifierId" in:"path" v:"required|length:1,26"`
	Status     uint8  `json:"status" v:"required|in:1,2"`
}
type SetModifierStatusRes model.CatalogModifier

type ListCombosReq struct {
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/combos" tags:"商品目录" method:"get" summary:"分页查询套餐" security:"Bearer"`
	Keyword  string `json:"keyword" in:"query" v:"length:0,128"`
	Status   uint   `json:"status" in:"query" v:"in:0,1,2"`
	Page     int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListCombosRes model.CatalogComboPage

type GetComboDetailReq struct {
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/combos/{comboId}/detail" tags:"商品目录" method:"get" summary:"获取套餐详情" security:"Bearer"`
	ComboID  string `json:"comboId" in:"path" v:"required|length:1,26"`
}
type GetComboDetailRes model.CatalogComboDetail

type UpdateComboReq struct {
	TenantID    string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID     string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta      `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/combos/{comboId}" tags:"商品目录" method:"put" summary:"更新套餐" security:"Bearer"`
	ComboID     string `json:"comboId" in:"path" v:"required|length:1,26"`
	Code        string `json:"code" v:"required|length:1,64"`
	Name        string `json:"name" v:"required|length:1,128"`
	PriceAmount *int64 `json:"priceAmount" v:"min:0"`
}
type UpdateComboRes model.CatalogCombo

type UpdateComboItemReq struct {
	TenantID  string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID   string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta    `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/combo-items/{itemId}" tags:"商品目录" method:"put" summary:"更新套餐打包组成" security:"Bearer"`
	ItemID    string `json:"itemId" in:"path" v:"required|length:1,26"`
	SKUID     string `json:"skuId" v:"required|length:1,26"`
	Quantity  uint   `json:"quantity" v:"required|min:1|max:9999"`
	SortOrder int    `json:"sortOrder"`
}
type UpdateComboItemRes model.CatalogComboItem

type DeleteComboItemReq struct {
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/combo-items/{itemId}" tags:"商品目录" method:"delete" summary:"删除套餐打包组成" security:"Bearer"`
	ItemID   string `json:"itemId" in:"path" v:"required|length:1,26"`
}
type DeleteComboItemRes model.CatalogComboItem

type GetSKUStockReq struct {
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/skus/{skuId}/stock" tags:"门店商品目录" method:"get" summary:"获取门店 SKU 库存" security:"Bearer"`
	SKUID    string `json:"skuId" in:"path" v:"required|length:1,26"`
}
type GetSKUStockRes model.CatalogSKUStock

type SetSKUStockReq struct {
	TenantID   string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID    string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta     `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/skus/{skuId}/stock" tags:"门店商品目录" method:"put" summary:"设置门店 SKU 库存" security:"Bearer"`
	SKUID      string   `json:"skuId" in:"path" v:"required|length:1,26"`
	TrackStock bool     `json:"trackStock"`
	StockQty   float64  `json:"stockQty" v:"min:0"`
	WarnQty    *float64 `json:"warnQty" v:"min:0"`
	Remark     string   `json:"remark" v:"length:0,255"`
	DefaultQty *float64 `json:"defaultQty" v:"min:0"`
	AutoRefill *bool    `json:"autoRefill"`
}
type SetSKUStockRes model.CatalogSKUStock

type ListStockMovementsReq struct {
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/skus/{skuId}/stock/movements" tags:"门店商品目录" method:"get" summary:"分页查询 SKU 库存流水" security:"Bearer"`
	SKUID    string `json:"skuId" in:"path" v:"required|length:1,26"`
	Page     int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListStockMovementsRes model.CatalogStockMovementPage

type SetComboStatusReq struct {
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/combos/{comboId}/status" tags:"商品目录" method:"put" summary:"启用或停用套餐" security:"Bearer"`
	ComboID  string `json:"comboId" in:"path" v:"required|length:1,26"`
	Status   uint8  `json:"status" v:"required|in:1,2"`
}
type SetComboStatusRes model.CatalogCombo

type UpdateComboGroupReq struct {
	TenantID     string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID      string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta       `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/combo-groups/{comboGroupId}" tags:"商品目录" method:"put" summary:"更新套餐选项组" security:"Bearer"`
	ComboGroupID string `json:"comboGroupId" in:"path" v:"required|length:1,26"`
	Name         string `json:"name" v:"required|length:1,128"`
	MinSelect    uint   `json:"minSelect" v:"max:65535"`
	MaxSelect    uint   `json:"maxSelect" v:"max:65535"`
	SortOrder    int    `json:"sortOrder"`
}
type UpdateComboGroupRes model.CatalogComboGroup

type UpdateComboOptionReq struct {
	TenantID         string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID          string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta           `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/combo-options/{comboOptionId}" tags:"商品目录" method:"put" summary:"更新套餐选项" security:"Bearer"`
	ComboOptionID    string `json:"comboOptionId" in:"path" v:"required|length:1,26"`
	SKUID            string `json:"skuId" v:"required|length:1,26"`
	PriceDeltaAmount int64  `json:"priceDeltaAmount"`
	IsDefault        bool   `json:"isDefault"`
	SortOrder        int    `json:"sortOrder"`
}
type UpdateComboOptionRes model.CatalogComboOption

type SetComboOptionStatusReq struct {
	TenantID      string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID       string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta        `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/catalog/combo-options/{comboOptionId}/status" tags:"商品目录" method:"put" summary:"启用或停用套餐选项" security:"Bearer"`
	ComboOptionID string `json:"comboOptionId" in:"path" v:"required|length:1,26"`
	Status        uint8  `json:"status" v:"required|in:1,2"`
}
type SetComboOptionStatusRes model.CatalogComboOption

type MarkStoreSKUSoldOutReq struct {
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/skus/{skuId}/sold-out" tags:"门店商品目录" method:"post" summary:"临时沽清门店 SKU" security:"Bearer"`
	SKUID    string `json:"skuId" in:"path" v:"required|length:1,26"`
}
type MarkStoreSKUSoldOutRes model.StoreSKUOverride

type RestoreStoreSKUAvailabilityReq struct {
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/skus/{skuId}/restore-available" tags:"门店商品目录" method:"post" summary:"恢复门店 SKU 可售" security:"Bearer"`
	SKUID    string `json:"skuId" in:"path" v:"required|length:1,26"`
}
type RestoreStoreSKUAvailabilityRes model.StoreSKUOverride

type ListMenuPublicationsReq struct {
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/menu/publications" tags:"门店菜单" method:"get" summary:"分页查询门店菜单发布记录" security:"Bearer"`
	Page     int `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize int `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListMenuPublicationsRes model.MenuPublicationPage

type GetPublishedMenuVersionReq struct {
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:26,26"`
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/menu/publications/{version}" tags:"门店菜单" method:"get" summary:"获取指定版本的已发布菜单" security:"Bearer"`
	Version  uint64 `json:"version" in:"path" v:"required|min:1"`
}
type GetPublishedMenuVersionRes MenuPublication
