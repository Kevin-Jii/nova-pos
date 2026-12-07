package model

import (
	"encoding/json"
	"time"
)

// 商品目录模型中的金额始终以最小货币单位表示（例如 CNY 的分），按设计不使用浮点金额。
type CatalogCategory struct {
	ID          string `json:"id"`
	TenantID    string `json:"-"`
	ParentID    string `json:"parentId,omitempty"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	SortOrder   int    `json:"sortOrder"`
	Status      uint8  `json:"status"`
}

type CatalogProduct struct {
	ID          string `json:"id"`
	TenantID    string `json:"-"`
	CategoryID  string `json:"categoryId"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	ImageURL    string `json:"imageUrl"`
	ProductType string `json:"productType"`
	UnitName    string `json:"unitName"`
	UnitID      string `json:"unitId,omitempty"`
	SortOrder   int    `json:"sortOrder"`
	Status      uint8  `json:"status"`
}

// CatalogUnit 是租户维护的销售单位主数据（克/瓶/杯/份等）。
type CatalogUnit struct {
	ID        string `json:"id"`
	TenantID  string `json:"-"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
	Status    uint8  `json:"status"`
}

type CatalogSKU struct {
	ID            string   `json:"id"`
	TenantID      string   `json:"-"`
	ProductID     string   `json:"productId"`
	Code          string   `json:"code"`
	Name          string   `json:"name"`
	Barcode       string   `json:"barcode,omitempty"`
	QuantityValue *float64 `json:"quantityValue,omitempty"`
	UnitID        string   `json:"unitId,omitempty"`
	UnitName      string   `json:"unitName,omitempty"`
	PriceAmount   int64    `json:"priceAmount"`
	CostAmount    *int64   `json:"costAmount,omitempty"`
	IsDefault     bool     `json:"isDefault"`
	SortOrder     int      `json:"sortOrder"`
	Status        uint8    `json:"status"`
}

type CatalogSpecGroup struct {
	ID            string `json:"id"`
	TenantID      string `json:"-"`
	Code          string `json:"code"`
	Name          string `json:"name"`
	SelectionMode string `json:"selectionMode"`
	MinSelect     uint   `json:"minSelect"`
	MaxSelect     uint   `json:"maxSelect"`
	SortOrder     int    `json:"sortOrder"`
	Status        uint8  `json:"status"`
}

type CatalogSpecValue struct {
	ID          string `json:"id"`
	TenantID    string `json:"-"`
	SpecGroupID string `json:"specGroupId"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	SortOrder   int    `json:"sortOrder"`
	Status      uint8  `json:"status"`
}

type CatalogProductSpecGroup struct {
	TenantID    string `json:"-"`
	ProductID   string `json:"productId"`
	SpecGroupID string `json:"specGroupId"`
	SortOrder   int    `json:"sortOrder"`
}

type CatalogSKUSpecValue struct {
	TenantID    string `json:"-"`
	SKUID       string `json:"skuId"`
	SpecValueID string `json:"specValueId"`
}

type CatalogModifierGroup struct {
	ID          string `json:"id"`
	TenantID    string `json:"-"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	MinSelect   uint   `json:"minSelect"`
	MaxSelect   uint   `json:"maxSelect"`
	AllowRepeat bool   `json:"allowRepeat"`
	SortOrder   int    `json:"sortOrder"`
	Status      uint8  `json:"status"`
}

type CatalogModifier struct {
	ID              string `json:"id"`
	TenantID        string `json:"-"`
	ModifierGroupID string `json:"modifierGroupId"`
	Code            string `json:"code"`
	Name            string `json:"name"`
	PriceAmount     int64  `json:"priceAmount"`
	SortOrder       int    `json:"sortOrder"`
	Status          uint8  `json:"status"`
}

type CatalogProductModifierGroup struct {
	TenantID        string `json:"-"`
	ProductID       string `json:"productId"`
	ModifierGroupID string `json:"modifierGroupId"`
	MinSelect       *uint  `json:"minSelect,omitempty"`
	MaxSelect       *uint  `json:"maxSelect,omitempty"`
	SortOrder       int    `json:"sortOrder"`
}

type CatalogCombo struct {
	ID          string `json:"id"`
	TenantID    string `json:"-"`
	ProductID   string `json:"productId"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	PriceAmount int64  `json:"priceAmount"`
	Status      uint8  `json:"status"`
}

// CatalogComboItem 是固定打包套餐的一项组成：某 SKU 打包若干件。
type CatalogComboItem struct {
	ID        string `json:"id"`
	TenantID  string `json:"-"`
	ComboID   string `json:"comboId"`
	SKUID     string `json:"skuId"`
	Quantity  uint   `json:"quantity"`
	SortOrder int    `json:"sortOrder"`
}

type CatalogComboGroup struct {
	ID        string `json:"id"`
	TenantID  string `json:"-"`
	ComboID   string `json:"comboId"`
	Name      string `json:"name"`
	MinSelect uint   `json:"minSelect"`
	MaxSelect uint   `json:"maxSelect"`
	SortOrder int    `json:"sortOrder"`
}

type CatalogComboOption struct {
	ID               string `json:"id"`
	TenantID         string `json:"-"`
	ComboGroupID     string `json:"comboGroupId"`
	SKUID            string `json:"skuId"`
	PriceDeltaAmount int64  `json:"priceDeltaAmount"`
	IsDefault        bool   `json:"isDefault"`
	SortOrder        int    `json:"sortOrder"`
	Status           uint8  `json:"status"`
}

// StoreSKUOverride 是各门店对可空 SKU 属性的完整替换；nil 字段继承商品目录值。
type StoreSKUOverride struct {
	TenantID    string `json:"-"`
	StoreID     string `json:"storeId"`
	SKUID       string `json:"skuId"`
	PriceAmount *int64 `json:"priceAmount"`
	IsAvailable *bool  `json:"isAvailable"`
}

// DraftMenu 是投影到单个门店的可编辑商品目录。仓储返回前必须将门店覆盖值解析到
// FinalPriceAmount 和 Available。
type DraftMenu struct {
	SchemaVersion int                 `json:"schemaVersion"`
	StoreID       string              `json:"storeId"`
	Categories    []DraftMenuCategory `json:"categories"`
}

type DraftMenuCategory struct {
	ID        string             `json:"id"`
	Code      string             `json:"code"`
	Name      string             `json:"name"`
	SortOrder int                `json:"sortOrder"`
	Products  []DraftMenuProduct `json:"products"`
}

type DraftMenuProduct struct {
	ID             string                   `json:"id"`
	Code           string                   `json:"code"`
	Name           string                   `json:"name"`
	ProductType    string                   `json:"productType"`
	UnitName       string                   `json:"unitName,omitempty"`
	SortOrder      int                      `json:"sortOrder"`
	SKUs           []DraftMenuSKU           `json:"skus"`
	SpecGroups     []DraftMenuSpecGroup     `json:"specGroups"`
	ModifierGroups []DraftMenuModifierGroup `json:"modifierGroups"`
	Combo          *DraftMenuCombo          `json:"combo,omitempty"`
}

type DraftMenuSKU struct {
	ID               string   `json:"id"`
	Code             string   `json:"code"`
	Name             string   `json:"name"`
	FinalPriceAmount int64    `json:"finalPriceAmount"`
	Available        bool     `json:"available"`
	IsDefault        bool     `json:"isDefault"`
	SortOrder        int      `json:"sortOrder"`
	SpecValueIDs     []string `json:"specValueIds"`
	TrackStock       bool     `json:"trackStock,omitempty"`
	StockQty         *float64 `json:"stockQty,omitempty"`
	QuantityValue    *float64 `json:"quantityValue,omitempty"`
	UnitName         string   `json:"unitName,omitempty"`
}

type DraftMenuSpecGroup struct {
	ID            string               `json:"id"`
	Code          string               `json:"code"`
	Name          string               `json:"name"`
	SelectionMode string               `json:"selectionMode"`
	MinSelect     uint                 `json:"minSelect"`
	MaxSelect     uint                 `json:"maxSelect"`
	SortOrder     int                  `json:"sortOrder"`
	Values        []DraftMenuSpecValue `json:"values"`
}

type DraftMenuSpecValue struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
}

type DraftMenuModifierGroup struct {
	ID          string              `json:"id"`
	Code        string              `json:"code"`
	Name        string              `json:"name"`
	MinSelect   uint                `json:"minSelect"`
	MaxSelect   uint                `json:"maxSelect"`
	AllowRepeat bool                `json:"allowRepeat"`
	SortOrder   int                 `json:"sortOrder"`
	Modifiers   []DraftMenuModifier `json:"modifiers"`
}

type DraftMenuModifier struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	PriceAmount int64  `json:"priceAmount"`
	SortOrder   int    `json:"sortOrder"`
}

type DraftMenuCombo struct {
	ID          string                `json:"id"`
	Code        string                `json:"code"`
	Name        string                `json:"name"`
	PriceAmount int64                 `json:"priceAmount"`
	Items       []DraftMenuComboItem  `json:"items"`
	Groups      []DraftMenuComboGroup `json:"groups"`
}

// DraftMenuComboItem 是固定打包套餐在菜单快照中的一项组成。
type DraftMenuComboItem struct {
	ID          string `json:"id"`
	SKUID       string `json:"skuId"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	ProductID   string `json:"productId"`
	ProductCode string `json:"productCode"`
	ProductName string `json:"productName"`
	UnitName    string `json:"unitName,omitempty"`
	Quantity    uint   `json:"quantity"`
	Available   bool   `json:"available"`
	Active      bool   `json:"active"`
	SortOrder   int    `json:"sortOrder"`
}

type DraftMenuComboGroup struct {
	ID        string                 `json:"id"`
	Name      string                 `json:"name"`
	MinSelect uint                   `json:"minSelect"`
	MaxSelect uint                   `json:"maxSelect"`
	SortOrder int                    `json:"sortOrder"`
	Options   []DraftMenuComboOption `json:"options"`
}

type DraftMenuComboOption struct {
	ID               string `json:"id"`
	SKUID            string `json:"skuId"`
	Code             string `json:"code"`
	Name             string `json:"name"`
	ProductID        string `json:"productId"`
	ProductCode      string `json:"productCode"`
	ProductName      string `json:"productName"`
	Available        bool   `json:"available"`
	PriceDeltaAmount int64  `json:"priceDeltaAmount"`
	IsDefault        bool   `json:"isDefault"`
	SortOrder        int    `json:"sortOrder"`
}

// MenuSnapshot 仅序列化一次并存入 store_menu_publications.snapshot。它按设计仅包含消费端
// 所需的值，后续商品目录编辑无法改变已发布版本。
type MenuSnapshot struct {
	SchemaVersion int                 `json:"schemaVersion"`
	StoreID       string              `json:"storeId"`
	Version       uint64              `json:"version"`
	PublishedAt   time.Time           `json:"publishedAt"`
	Categories    []DraftMenuCategory `json:"categories"`
}

type MenuPublication struct {
	ID                  string          `json:"id"`
	TenantID            string          `json:"-"`
	StoreID             string          `json:"storeId"`
	Version             uint64          `json:"version"`
	IdempotencyKey      string          `json:"idempotencyKey"`
	Snapshot            json.RawMessage `json:"snapshot"`
	SnapshotSHA256      string          `json:"snapshotSha256"`
	PublishedBy         string          `json:"publishedBy,omitempty"`
	PlatformPublishedBy string          `json:"platformPublishedBy,omitempty"`
	PublishedAt         time.Time       `json:"publishedAt"`
}

type CatalogListQuery struct {
	CategoryID string `json:"categoryId,omitempty"`
	Status     uint8  `json:"status,omitempty"`
	Keyword    string `json:"keyword,omitempty"`
	Page       int    `json:"page"`
	PageSize   int    `json:"pageSize"`
}

type CatalogCategoryPage struct {
	Items    []CatalogCategory `json:"items"`
	Page     int               `json:"page"`
	PageSize int               `json:"pageSize"`
	Total    int               `json:"total"`
}

type CatalogSKUView struct {
	CatalogSKU
	StoreOverride *StoreSKUOverride `json:"storeOverride,omitempty"`
}

type CatalogProductListItem struct {
	CatalogProduct
	SKUs []CatalogSKUView `json:"skus"`
}

type CatalogProductPage struct {
	Items    []CatalogProductListItem `json:"items"`
	Page     int                      `json:"page"`
	PageSize int                      `json:"pageSize"`
	Total    int                      `json:"total"`
}

type CatalogProductSpecGroupDetail struct {
	CatalogProductSpecGroup
	Group  CatalogSpecGroup   `json:"group"`
	Values []CatalogSpecValue `json:"values"`
}

type CatalogProductModifierGroupDetail struct {
	CatalogProductModifierGroup
	Group     CatalogModifierGroup `json:"group"`
	Modifiers []CatalogModifier    `json:"modifiers"`
}

type CatalogComboGroupDetail struct {
	CatalogComboGroup
	Options []CatalogComboOption `json:"options"`
}

// CatalogComboItemDetail 是套餐组成项及其 SKU、商品展示信息。
type CatalogComboItemDetail struct {
	CatalogComboItem
	SKUCode     string `json:"skuCode"`
	SKUName     string `json:"skuName"`
	ProductID   string `json:"productId"`
	ProductCode string `json:"productCode"`
	ProductName string `json:"productName"`
	UnitName    string `json:"unitName,omitempty"`
}

type CatalogComboDetail struct {
	CatalogCombo
	Items  []CatalogComboItemDetail  `json:"items"`
	Groups []CatalogComboGroupDetail `json:"groups"`
}

type CatalogProductDetail struct {
	CatalogProduct
	SKUs           []CatalogSKUView                    `json:"skus"`
	SpecGroups     []CatalogProductSpecGroupDetail     `json:"specGroups"`
	ModifierGroups []CatalogProductModifierGroupDetail `json:"modifierGroups"`
	Combo          *CatalogComboDetail                 `json:"combo,omitempty"`
}

type CatalogSpecGroupDetail struct {
	CatalogSpecGroup
	Values []CatalogSpecValue `json:"values"`
}

type CatalogSpecGroupPage struct {
	Items    []CatalogSpecGroupDetail `json:"items"`
	Page     int                      `json:"page"`
	PageSize int                      `json:"pageSize"`
	Total    int                      `json:"total"`
}

type CatalogModifierGroupDetail struct {
	CatalogModifierGroup
	Modifiers []CatalogModifier `json:"modifiers"`
}

type CatalogModifierGroupPage struct {
	Items    []CatalogModifierGroupDetail `json:"items"`
	Page     int                          `json:"page"`
	PageSize int                          `json:"pageSize"`
	Total    int                          `json:"total"`
}

type CatalogComboPage struct {
	Items    []CatalogComboDetail `json:"items"`
	Page     int                  `json:"page"`
	PageSize int                  `json:"pageSize"`
	Total    int                  `json:"total"`
}

type MenuPublicationSummary struct {
	ID                  string    `json:"id"`
	StoreID             string    `json:"storeId"`
	Version             uint64    `json:"version"`
	IdempotencyKey      string    `json:"idempotencyKey"`
	SnapshotSHA256      string    `json:"snapshotSha256"`
	PublishedBy         string    `json:"publishedBy,omitempty"`
	PlatformPublishedBy string    `json:"platformPublishedBy,omitempty"`
	PublishedAt         time.Time `json:"publishedAt"`
}

type MenuPublicationPage struct {
	Items    []MenuPublicationSummary `json:"items"`
	Page     int                      `json:"page"`
	PageSize int                      `json:"pageSize"`
	Total    int                      `json:"total"`
}

// CatalogSKUStock 是某门店某 SKU 的库存设置与当前数量。未跟踪库存的 SKU 没有记录，
// 读取时返回 TrackStock=false 的零值。数量按 SKU 销售单位计，可为小数（如按斤售卖）。
type CatalogSKUStock struct {
	ID             string     `json:"-"`
	TenantID       string     `json:"-"`
	StoreID        string     `json:"storeId"`
	SKUID          string     `json:"skuId"`
	TrackStock     bool       `json:"trackStock"`
	StockQty       float64    `json:"stockQty"`
	WarnQty        *float64   `json:"warnQty,omitempty"`
	DefaultQty     *float64   `json:"defaultQty,omitempty"`
	AutoRefill     bool       `json:"autoRefill"`
	LastRefilledOn string     `json:"lastRefilledOn,omitempty"`
	UpdatedAt      *time.Time `json:"updatedAt,omitempty"`
}

// CatalogStockMovement 是一条库存变动流水。ChangeQty = AfterQty - BeforeQty。
type CatalogStockMovement struct {
	ID                string    `json:"id"`
	TenantID          string    `json:"-"`
	StoreID           string    `json:"storeId"`
	SKUID             string    `json:"skuId"`
	MovementType      string    `json:"movementType"`
	ChangeQty         float64   `json:"changeQty"`
	BeforeQty         float64   `json:"beforeQty"`
	AfterQty          float64   `json:"afterQty"`
	Remark            string    `json:"remark"`
	CreatedBy         string    `json:"createdBy,omitempty"`
	PlatformCreatedBy string    `json:"platformCreatedBy,omitempty"`
	CreatedAt         time.Time `json:"createdAt"`
}

type CatalogStockMovementPage struct {
	Items    []CatalogStockMovement `json:"items"`
	Page     int                    `json:"page"`
	PageSize int                    `json:"pageSize"`
	Total    int                    `json:"total"`
}
