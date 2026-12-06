package v1

import (
	"encoding/json"
	"time"

	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

type CreateCategoryReq struct {
	g.Meta      `path:"/api/v1/catalog/categories" tags:"商品目录" method:"post" summary:"创建商品分类" security:"Bearer"`
	ParentID    string `json:"parentId" v:"length:0,26"`
	Code        string `json:"code" v:"length:0,64"`
	Name        string `json:"name" v:"required|length:1,128"`
	Description string `json:"description" v:"length:0,500"`
	SortOrder   int    `json:"sortOrder"`
}
type CreateCategoryRes model.CatalogCategory

type GetCategoryReq struct {
	g.Meta     `path:"/api/v1/catalog/categories/{categoryId}" tags:"商品目录" method:"get" summary:"获取商品分类" security:"Bearer"`
	CategoryID string `json:"categoryId" in:"path" v:"required|length:1,26"`
}
type GetCategoryRes model.CatalogCategory

type CreateUnitReq struct {
	g.Meta    `path:"/api/v1/catalog/units" tags:"商品目录" method:"post" summary:"创建商品单位" security:"Bearer"`
	Name      string `json:"name" v:"required|length:1,32"`
	SortOrder int    `json:"sortOrder"`
}
type CreateUnitRes model.CatalogUnit

type ListUnitsReq struct {
	g.Meta `path:"/api/v1/catalog/units" tags:"商品目录" method:"get" summary:"查询商品单位列表" security:"Bearer"`
}
type ListUnitsRes struct {
	Items []model.CatalogUnit `json:"items"`
}

type CreateProductReq struct {
	g.Meta      `path:"/api/v1/catalog/products" tags:"商品目录" method:"post" summary:"创建商品" security:"Bearer"`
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
type CreateProductRes model.CatalogProduct

type GetProductReq struct {
	g.Meta    `path:"/api/v1/catalog/products/{productId}" tags:"商品目录" method:"get" summary:"获取商品" security:"Bearer"`
	ProductID string `json:"productId" in:"path" v:"required|length:1,26"`
}
type GetProductRes model.CatalogProduct

type CreateSKUReq struct {
	g.Meta        `path:"/api/v1/catalog/skus" tags:"商品目录" method:"post" summary:"创建 SKU" security:"Bearer"`
	ProductID     string   `json:"productId" v:"required|length:1,26"`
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
type CreateSKURes model.CatalogSKU

type GetSKUReq struct {
	g.Meta `path:"/api/v1/catalog/skus/{skuId}" tags:"商品目录" method:"get" summary:"获取 SKU" security:"Bearer"`
	SKUID  string `json:"skuId" in:"path" v:"required|length:1,26"`
}
type GetSKURes model.CatalogSKU

type CreateSpecGroupReq struct {
	g.Meta        `path:"/api/v1/catalog/spec-groups" tags:"商品目录" method:"post" summary:"创建规格组" security:"Bearer"`
	Code          string `json:"code" v:"length:0,64"`
	Name          string `json:"name" v:"required|length:1,128"`
	SelectionMode string `json:"selectionMode" v:"in:single,multiple"`
	MinSelect     uint   `json:"minSelect" v:"max:65535"`
	MaxSelect     uint   `json:"maxSelect" v:"max:65535"`
	SortOrder     int    `json:"sortOrder"`
}
type CreateSpecGroupRes model.CatalogSpecGroup

type GetSpecGroupReq struct {
	g.Meta      `path:"/api/v1/catalog/spec-groups/{specGroupId}" tags:"商品目录" method:"get" summary:"获取规格组" security:"Bearer"`
	SpecGroupID string `json:"specGroupId" in:"path" v:"required|length:1,26"`
}
type GetSpecGroupRes model.CatalogSpecGroup

type CreateSpecValueReq struct {
	g.Meta      `path:"/api/v1/catalog/spec-values" tags:"商品目录" method:"post" summary:"创建规格值" security:"Bearer"`
	SpecGroupID string `json:"specGroupId" v:"required|length:1,26"`
	Code        string `json:"code" v:"required|length:1,64"`
	Name        string `json:"name" v:"required|length:1,128"`
	SortOrder   int    `json:"sortOrder"`
}
type CreateSpecValueRes model.CatalogSpecValue

type GetSpecValueReq struct {
	g.Meta      `path:"/api/v1/catalog/spec-values/{specValueId}" tags:"商品目录" method:"get" summary:"获取规格值" security:"Bearer"`
	SpecValueID string `json:"specValueId" in:"path" v:"required|length:1,26"`
}
type GetSpecValueRes model.CatalogSpecValue

type BindProductSpecGroupReq struct {
	g.Meta      `path:"/api/v1/catalog/products/{productId}/spec-groups" tags:"商品目录" method:"post" summary:"为商品绑定规格组" security:"Bearer"`
	ProductID   string `json:"productId" in:"path" v:"required|length:1,26"`
	SpecGroupID string `json:"specGroupId" v:"required|length:1,26"`
	SortOrder   int    `json:"sortOrder"`
}
type BindProductSpecGroupRes model.CatalogProductSpecGroup

type BindSKUSpecValueReq struct {
	g.Meta      `path:"/api/v1/catalog/skus/{skuId}/spec-values" tags:"商品目录" method:"post" summary:"为 SKU 绑定规格值" security:"Bearer"`
	SKUID       string `json:"skuId" in:"path" v:"required|length:1,26"`
	SpecValueID string `json:"specValueId" v:"required|length:1,26"`
}
type BindSKUSpecValueRes model.CatalogSKUSpecValue

type CreateModifierGroupReq struct {
	g.Meta      `path:"/api/v1/catalog/modifier-groups" tags:"商品目录" method:"post" summary:"创建加料组" security:"Bearer"`
	Code        string `json:"code" v:"length:0,64"`
	Name        string `json:"name" v:"required|length:1,128"`
	MinSelect   uint   `json:"minSelect" v:"max:65535"`
	MaxSelect   uint   `json:"maxSelect" v:"max:65535"`
	AllowRepeat bool   `json:"allowRepeat"`
	SortOrder   int    `json:"sortOrder"`
}
type CreateModifierGroupRes model.CatalogModifierGroup

type GetModifierGroupReq struct {
	g.Meta          `path:"/api/v1/catalog/modifier-groups/{modifierGroupId}" tags:"商品目录" method:"get" summary:"获取加料组" security:"Bearer"`
	ModifierGroupID string `json:"modifierGroupId" in:"path" v:"required|length:1,26"`
}
type GetModifierGroupRes model.CatalogModifierGroup

type CreateModifierReq struct {
	g.Meta          `path:"/api/v1/catalog/modifiers" tags:"商品目录" method:"post" summary:"创建加料项" security:"Bearer"`
	ModifierGroupID string `json:"modifierGroupId" v:"required|length:1,26"`
	Code            string `json:"code" v:"required|length:1,64"`
	Name            string `json:"name" v:"required|length:1,128"`
	PriceAmount     int64  `json:"priceAmount" v:"min:0"`
	SortOrder       int    `json:"sortOrder"`
}
type CreateModifierRes model.CatalogModifier

type GetModifierReq struct {
	g.Meta     `path:"/api/v1/catalog/modifiers/{modifierId}" tags:"商品目录" method:"get" summary:"获取加料项" security:"Bearer"`
	ModifierID string `json:"modifierId" in:"path" v:"required|length:1,26"`
}
type GetModifierRes model.CatalogModifier

type BindProductModifierGroupReq struct {
	g.Meta          `path:"/api/v1/catalog/products/{productId}/modifier-groups" tags:"商品目录" method:"post" summary:"为商品绑定加料组" security:"Bearer"`
	ProductID       string `json:"productId" in:"path" v:"required|length:1,26"`
	ModifierGroupID string `json:"modifierGroupId" v:"required|length:1,26"`
	MinSelect       *uint  `json:"minSelect" v:"max:65535"`
	MaxSelect       *uint  `json:"maxSelect" v:"max:65535"`
	SortOrder       int    `json:"sortOrder"`
}
type BindProductModifierGroupRes model.CatalogProductModifierGroup

type CreateComboReq struct {
	g.Meta      `path:"/api/v1/catalog/combos" tags:"商品目录" method:"post" summary:"创建套餐" security:"Bearer"`
	ProductID   string `json:"productId" v:"required|length:1,26"`
	Code        string `json:"code" v:"length:0,64"`
	Name        string `json:"name" v:"required|length:1,128"`
	PriceAmount int64  `json:"priceAmount" v:"min:0"`
}
type CreateComboRes model.CatalogCombo

type CreateComboItemReq struct {
	g.Meta    `path:"/api/v1/catalog/combos/{comboId}/items" tags:"商品目录" method:"post" summary:"为套餐添加打包组成" security:"Bearer"`
	ComboID   string `json:"comboId" in:"path" v:"required|length:1,26"`
	SKUID     string `json:"skuId" v:"required|length:1,26"`
	Quantity  uint   `json:"quantity" v:"required|min:1|max:9999"`
	SortOrder int    `json:"sortOrder"`
}
type CreateComboItemRes model.CatalogComboItem

type ListComboItemsReq struct {
	g.Meta  `path:"/api/v1/catalog/combos/{comboId}/items" tags:"商品目录" method:"get" summary:"查询套餐打包组成" security:"Bearer"`
	ComboID string `json:"comboId" in:"path" v:"required|length:1,26"`
}
type ListComboItemsRes struct {
	Items []model.CatalogComboItemDetail `json:"items"`
}

type GetComboReq struct {
	g.Meta  `path:"/api/v1/catalog/combos/{comboId}" tags:"商品目录" method:"get" summary:"获取套餐" security:"Bearer"`
	ComboID string `json:"comboId" in:"path" v:"required|length:1,26"`
}
type GetComboRes model.CatalogCombo

type CreateComboGroupReq struct {
	g.Meta    `path:"/api/v1/catalog/combos/{comboId}/groups" tags:"商品目录" method:"post" summary:"创建套餐选项组" security:"Bearer"`
	ComboID   string `json:"comboId" in:"path" v:"required|length:1,26"`
	Name      string `json:"name" v:"required|length:1,128"`
	MinSelect uint   `json:"minSelect" v:"max:65535"`
	MaxSelect uint   `json:"maxSelect" v:"max:65535"`
	SortOrder int    `json:"sortOrder"`
}
type CreateComboGroupRes model.CatalogComboGroup

type GetComboGroupReq struct {
	g.Meta       `path:"/api/v1/catalog/combo-groups/{comboGroupId}" tags:"商品目录" method:"get" summary:"获取套餐选项组" security:"Bearer"`
	ComboGroupID string `json:"comboGroupId" in:"path" v:"required|length:1,26"`
}
type GetComboGroupRes model.CatalogComboGroup

type CreateComboOptionReq struct {
	g.Meta           `path:"/api/v1/catalog/combo-groups/{comboGroupId}/options" tags:"商品目录" method:"post" summary:"创建套餐选项" security:"Bearer"`
	ComboGroupID     string `json:"comboGroupId" in:"path" v:"required|length:1,26"`
	SKUID            string `json:"skuId" v:"required|length:1,26"`
	PriceDeltaAmount int64  `json:"priceDeltaAmount"`
	IsDefault        bool   `json:"isDefault"`
	SortOrder        int    `json:"sortOrder"`
}
type CreateComboOptionRes model.CatalogComboOption

type GetComboOptionReq struct {
	g.Meta        `path:"/api/v1/catalog/combo-options/{comboOptionId}" tags:"商品目录" method:"get" summary:"获取套餐选项" security:"Bearer"`
	ComboOptionID string `json:"comboOptionId" in:"path" v:"required|length:1,26"`
}
type GetComboOptionRes model.CatalogComboOption

type GetStoreSKUOverrideReq struct {
	g.Meta  `path:"/api/v1/stores/{storeId}/skus/{skuId}/override" tags:"门店商品目录" method:"get" summary:"获取门店 SKU 覆盖配置" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
	SKUID   string `json:"skuId" in:"path" v:"required|length:1,26"`
}
type GetStoreSKUOverrideRes model.StoreSKUOverride

type PutStoreSKUOverrideReq struct {
	g.Meta      `path:"/api/v1/stores/{storeId}/skus/{skuId}/override" tags:"门店商品目录" method:"put" summary:"设置门店 SKU 覆盖配置" security:"Bearer"`
	StoreID     string `json:"storeId" in:"path" v:"required|length:1,26"`
	SKUID       string `json:"skuId" in:"path" v:"required|length:1,26"`
	PriceAmount *int64 `json:"priceAmount" v:"min:0"`
	IsAvailable *bool  `json:"isAvailable"`
}
type PutStoreSKUOverrideRes model.StoreSKUOverride

type GetDraftMenuReq struct {
	g.Meta  `path:"/api/v1/stores/{storeId}/menu/draft" tags:"门店菜单" method:"get" summary:"获取门店草稿菜单" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
}
type GetDraftMenuRes model.DraftMenu

type PublishMenuReq struct {
	g.Meta  `path:"/api/v1/stores/{storeId}/menu/publish" tags:"门店菜单" method:"post" summary:"发布门店菜单" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
}
type PublishMenuRes MenuPublication

type GetLatestPublishedMenuReq struct {
	g.Meta  `path:"/api/v1/stores/{storeId}/menu/published/latest" tags:"门店菜单" method:"get" summary:"获取门店最新已发布菜单" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
}
type GetLatestPublishedMenuRes MenuPublication

type MenuPublication struct {
	ID                  string          `json:"id"`
	StoreID             string          `json:"storeId"`
	Version             uint64          `json:"version"`
	IdempotencyKey      string          `json:"idempotencyKey"`
	Snapshot            json.RawMessage `json:"snapshot"`
	SnapshotSHA256      string          `json:"snapshotSha256"`
	PublishedBy         string          `json:"publishedBy,omitempty"`
	PlatformPublishedBy string          `json:"platformPublishedBy,omitempty"`
	PublishedAt         time.Time       `json:"publishedAt"`
}
