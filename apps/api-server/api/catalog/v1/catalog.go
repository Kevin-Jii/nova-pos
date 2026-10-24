package v1

import (
	"encoding/json"
	"time"

	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

type CreateCategoryReq struct {
	g.Meta      `path:"/api/v1/catalog/categories" tags:"Catalog" method:"post" summary:"Create category" security:"Bearer"`
	ParentID    string `json:"parentId" v:"length:0,26"`
	Code        string `json:"code" v:"required|length:1,64"`
	Name        string `json:"name" v:"required|length:1,128"`
	Description string `json:"description" v:"length:0,500"`
	SortOrder   int    `json:"sortOrder"`
}
type CreateCategoryRes model.CatalogCategory

type GetCategoryReq struct {
	g.Meta     `path:"/api/v1/catalog/categories/{categoryId}" tags:"Catalog" method:"get" summary:"Get category" security:"Bearer"`
	CategoryID string `json:"categoryId" in:"path" v:"required|length:1,26"`
}
type GetCategoryRes model.CatalogCategory

type CreateProductReq struct {
	g.Meta      `path:"/api/v1/catalog/products" tags:"Catalog" method:"post" summary:"Create product" security:"Bearer"`
	CategoryID  string `json:"categoryId" v:"required|length:1,26"`
	Code        string `json:"code" v:"required|length:1,64"`
	Name        string `json:"name" v:"required|length:1,128"`
	Description string `json:"description" v:"length:0,1000"`
	ImageURL    string `json:"imageUrl" v:"length:0,500"`
	ProductType string `json:"productType" v:"in:standard,combo"`
	SortOrder   int    `json:"sortOrder"`
}
type CreateProductRes model.CatalogProduct

type GetProductReq struct {
	g.Meta    `path:"/api/v1/catalog/products/{productId}" tags:"Catalog" method:"get" summary:"Get product" security:"Bearer"`
	ProductID string `json:"productId" in:"path" v:"required|length:1,26"`
}
type GetProductRes model.CatalogProduct

type CreateSKUReq struct {
	g.Meta      `path:"/api/v1/catalog/skus" tags:"Catalog" method:"post" summary:"Create SKU" security:"Bearer"`
	ProductID   string `json:"productId" v:"required|length:1,26"`
	Code        string `json:"code" v:"required|length:1,64"`
	Name        string `json:"name" v:"required|length:1,128"`
	Barcode     string `json:"barcode" v:"length:0,64"`
	PriceAmount int64  `json:"priceAmount" v:"min:0"`
	CostAmount  *int64 `json:"costAmount"`
	IsDefault   bool   `json:"isDefault"`
	SortOrder   int    `json:"sortOrder"`
}
type CreateSKURes model.CatalogSKU

type GetSKUReq struct {
	g.Meta `path:"/api/v1/catalog/skus/{skuId}" tags:"Catalog" method:"get" summary:"Get SKU" security:"Bearer"`
	SKUID  string `json:"skuId" in:"path" v:"required|length:1,26"`
}
type GetSKURes model.CatalogSKU

type CreateSpecGroupReq struct {
	g.Meta        `path:"/api/v1/catalog/spec-groups" tags:"Catalog" method:"post" summary:"Create specification group" security:"Bearer"`
	Code          string `json:"code" v:"required|length:1,64"`
	Name          string `json:"name" v:"required|length:1,128"`
	SelectionMode string `json:"selectionMode" v:"in:single,multiple"`
	MinSelect     uint   `json:"minSelect" v:"max:65535"`
	MaxSelect     uint   `json:"maxSelect" v:"max:65535"`
	SortOrder     int    `json:"sortOrder"`
}
type CreateSpecGroupRes model.CatalogSpecGroup

type GetSpecGroupReq struct {
	g.Meta      `path:"/api/v1/catalog/spec-groups/{specGroupId}" tags:"Catalog" method:"get" summary:"Get specification group" security:"Bearer"`
	SpecGroupID string `json:"specGroupId" in:"path" v:"required|length:1,26"`
}
type GetSpecGroupRes model.CatalogSpecGroup

type CreateSpecValueReq struct {
	g.Meta      `path:"/api/v1/catalog/spec-values" tags:"Catalog" method:"post" summary:"Create specification value" security:"Bearer"`
	SpecGroupID string `json:"specGroupId" v:"required|length:1,26"`
	Code        string `json:"code" v:"required|length:1,64"`
	Name        string `json:"name" v:"required|length:1,128"`
	SortOrder   int    `json:"sortOrder"`
}
type CreateSpecValueRes model.CatalogSpecValue

type GetSpecValueReq struct {
	g.Meta      `path:"/api/v1/catalog/spec-values/{specValueId}" tags:"Catalog" method:"get" summary:"Get specification value" security:"Bearer"`
	SpecValueID string `json:"specValueId" in:"path" v:"required|length:1,26"`
}
type GetSpecValueRes model.CatalogSpecValue

type BindProductSpecGroupReq struct {
	g.Meta      `path:"/api/v1/catalog/products/{productId}/spec-groups" tags:"Catalog" method:"post" summary:"Bind specification group to product" security:"Bearer"`
	ProductID   string `json:"productId" in:"path" v:"required|length:1,26"`
	SpecGroupID string `json:"specGroupId" v:"required|length:1,26"`
	SortOrder   int    `json:"sortOrder"`
}
type BindProductSpecGroupRes model.CatalogProductSpecGroup

type BindSKUSpecValueReq struct {
	g.Meta      `path:"/api/v1/catalog/skus/{skuId}/spec-values" tags:"Catalog" method:"post" summary:"Bind specification value to SKU" security:"Bearer"`
	SKUID       string `json:"skuId" in:"path" v:"required|length:1,26"`
	SpecValueID string `json:"specValueId" v:"required|length:1,26"`
}
type BindSKUSpecValueRes model.CatalogSKUSpecValue

type CreateModifierGroupReq struct {
	g.Meta      `path:"/api/v1/catalog/modifier-groups" tags:"Catalog" method:"post" summary:"Create modifier group" security:"Bearer"`
	Code        string `json:"code" v:"required|length:1,64"`
	Name        string `json:"name" v:"required|length:1,128"`
	MinSelect   uint   `json:"minSelect" v:"max:65535"`
	MaxSelect   uint   `json:"maxSelect" v:"max:65535"`
	AllowRepeat bool   `json:"allowRepeat"`
	SortOrder   int    `json:"sortOrder"`
}
type CreateModifierGroupRes model.CatalogModifierGroup

type GetModifierGroupReq struct {
	g.Meta          `path:"/api/v1/catalog/modifier-groups/{modifierGroupId}" tags:"Catalog" method:"get" summary:"Get modifier group" security:"Bearer"`
	ModifierGroupID string `json:"modifierGroupId" in:"path" v:"required|length:1,26"`
}
type GetModifierGroupRes model.CatalogModifierGroup

type CreateModifierReq struct {
	g.Meta          `path:"/api/v1/catalog/modifiers" tags:"Catalog" method:"post" summary:"Create modifier" security:"Bearer"`
	ModifierGroupID string `json:"modifierGroupId" v:"required|length:1,26"`
	Code            string `json:"code" v:"required|length:1,64"`
	Name            string `json:"name" v:"required|length:1,128"`
	PriceAmount     int64  `json:"priceAmount" v:"min:0"`
	SortOrder       int    `json:"sortOrder"`
}
type CreateModifierRes model.CatalogModifier

type GetModifierReq struct {
	g.Meta     `path:"/api/v1/catalog/modifiers/{modifierId}" tags:"Catalog" method:"get" summary:"Get modifier" security:"Bearer"`
	ModifierID string `json:"modifierId" in:"path" v:"required|length:1,26"`
}
type GetModifierRes model.CatalogModifier

type BindProductModifierGroupReq struct {
	g.Meta          `path:"/api/v1/catalog/products/{productId}/modifier-groups" tags:"Catalog" method:"post" summary:"Bind modifier group to product" security:"Bearer"`
	ProductID       string `json:"productId" in:"path" v:"required|length:1,26"`
	ModifierGroupID string `json:"modifierGroupId" v:"required|length:1,26"`
	MinSelect       *uint  `json:"minSelect" v:"max:65535"`
	MaxSelect       *uint  `json:"maxSelect" v:"max:65535"`
	SortOrder       int    `json:"sortOrder"`
}
type BindProductModifierGroupRes model.CatalogProductModifierGroup

type CreateComboReq struct {
	g.Meta    `path:"/api/v1/catalog/combos" tags:"Catalog" method:"post" summary:"Create combo" security:"Bearer"`
	ProductID string `json:"productId" v:"required|length:1,26"`
	Code      string `json:"code" v:"required|length:1,64"`
	Name      string `json:"name" v:"required|length:1,128"`
}
type CreateComboRes model.CatalogCombo

type GetComboReq struct {
	g.Meta  `path:"/api/v1/catalog/combos/{comboId}" tags:"Catalog" method:"get" summary:"Get combo" security:"Bearer"`
	ComboID string `json:"comboId" in:"path" v:"required|length:1,26"`
}
type GetComboRes model.CatalogCombo

type CreateComboGroupReq struct {
	g.Meta    `path:"/api/v1/catalog/combos/{comboId}/groups" tags:"Catalog" method:"post" summary:"Create combo group" security:"Bearer"`
	ComboID   string `json:"comboId" in:"path" v:"required|length:1,26"`
	Name      string `json:"name" v:"required|length:1,128"`
	MinSelect uint   `json:"minSelect" v:"max:65535"`
	MaxSelect uint   `json:"maxSelect" v:"max:65535"`
	SortOrder int    `json:"sortOrder"`
}
type CreateComboGroupRes model.CatalogComboGroup

type GetComboGroupReq struct {
	g.Meta       `path:"/api/v1/catalog/combo-groups/{comboGroupId}" tags:"Catalog" method:"get" summary:"Get combo group" security:"Bearer"`
	ComboGroupID string `json:"comboGroupId" in:"path" v:"required|length:1,26"`
}
type GetComboGroupRes model.CatalogComboGroup

type CreateComboOptionReq struct {
	g.Meta           `path:"/api/v1/catalog/combo-groups/{comboGroupId}/options" tags:"Catalog" method:"post" summary:"Create combo option" security:"Bearer"`
	ComboGroupID     string `json:"comboGroupId" in:"path" v:"required|length:1,26"`
	SKUID            string `json:"skuId" v:"required|length:1,26"`
	PriceDeltaAmount int64  `json:"priceDeltaAmount"`
	IsDefault        bool   `json:"isDefault"`
	SortOrder        int    `json:"sortOrder"`
}
type CreateComboOptionRes model.CatalogComboOption

type GetComboOptionReq struct {
	g.Meta        `path:"/api/v1/catalog/combo-options/{comboOptionId}" tags:"Catalog" method:"get" summary:"Get combo option" security:"Bearer"`
	ComboOptionID string `json:"comboOptionId" in:"path" v:"required|length:1,26"`
}
type GetComboOptionRes model.CatalogComboOption

type GetStoreSKUOverrideReq struct {
	g.Meta  `path:"/api/v1/stores/{storeId}/skus/{skuId}/override" tags:"Store Catalog" method:"get" summary:"Get store SKU override" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
	SKUID   string `json:"skuId" in:"path" v:"required|length:1,26"`
}
type GetStoreSKUOverrideRes model.StoreSKUOverride

type PutStoreSKUOverrideReq struct {
	g.Meta      `path:"/api/v1/stores/{storeId}/skus/{skuId}/override" tags:"Store Catalog" method:"put" summary:"Put store SKU override" security:"Bearer"`
	StoreID     string `json:"storeId" in:"path" v:"required|length:1,26"`
	SKUID       string `json:"skuId" in:"path" v:"required|length:1,26"`
	PriceAmount *int64 `json:"priceAmount" v:"min:0"`
	IsAvailable *bool  `json:"isAvailable"`
}
type PutStoreSKUOverrideRes model.StoreSKUOverride

type GetDraftMenuReq struct {
	g.Meta  `path:"/api/v1/stores/{storeId}/menu/draft" tags:"Store Menu" method:"get" summary:"Get store draft menu" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
}
type GetDraftMenuRes model.DraftMenu

type PublishMenuReq struct {
	g.Meta  `path:"/api/v1/stores/{storeId}/menu/publish" tags:"Store Menu" method:"post" summary:"Publish store menu" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
}
type PublishMenuRes MenuPublication

type GetLatestPublishedMenuReq struct {
	g.Meta  `path:"/api/v1/stores/{storeId}/menu/published/latest" tags:"Store Menu" method:"get" summary:"Get latest published store menu" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
}
type GetLatestPublishedMenuRes MenuPublication

type MenuPublication struct {
	ID             string          `json:"id"`
	StoreID        string          `json:"storeId"`
	Version        uint64          `json:"version"`
	IdempotencyKey string          `json:"idempotencyKey"`
	Snapshot       json.RawMessage `json:"snapshot"`
	SnapshotSHA256 string          `json:"snapshotSha256"`
	PublishedBy    string          `json:"publishedBy"`
	PublishedAt    time.Time       `json:"publishedAt"`
}
