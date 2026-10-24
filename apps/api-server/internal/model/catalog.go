package model

import (
	"encoding/json"
	"time"
)

// Money amounts in catalog models are always expressed in the minimum currency
// unit (for example, fen for CNY). Floating-point money is intentionally absent.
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
	SortOrder   int    `json:"sortOrder"`
	Status      uint8  `json:"status"`
}

type CatalogSKU struct {
	ID          string `json:"id"`
	TenantID    string `json:"-"`
	ProductID   string `json:"productId"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Barcode     string `json:"barcode,omitempty"`
	PriceAmount int64  `json:"priceAmount"`
	CostAmount  *int64 `json:"costAmount,omitempty"`
	IsDefault   bool   `json:"isDefault"`
	SortOrder   int    `json:"sortOrder"`
	Status      uint8  `json:"status"`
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
	ID        string `json:"id"`
	TenantID  string `json:"-"`
	ProductID string `json:"productId"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Status    uint8  `json:"status"`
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

// StoreSKUOverride is a complete per-store replacement of the nullable SKU
// attributes. A nil field inherits the catalog value.
type StoreSKUOverride struct {
	TenantID    string `json:"-"`
	StoreID     string `json:"storeId"`
	SKUID       string `json:"skuId"`
	PriceAmount *int64 `json:"priceAmount"`
	IsAvailable *bool  `json:"isAvailable"`
}

// DraftMenu is the editable catalog projected for one store. Repositories must
// resolve store overrides into FinalPriceAmount and Available before returning it.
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
	ID     string                `json:"id"`
	Code   string                `json:"code"`
	Name   string                `json:"name"`
	Groups []DraftMenuComboGroup `json:"groups"`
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

// MenuSnapshot is serialized once and stored in store_menu_publications.snapshot.
// It deliberately contains only values needed by consumers; later catalog edits
// cannot alter an already published release.
type MenuSnapshot struct {
	SchemaVersion int                 `json:"schemaVersion"`
	StoreID       string              `json:"storeId"`
	Version       uint64              `json:"version"`
	PublishedAt   time.Time           `json:"publishedAt"`
	Categories    []DraftMenuCategory `json:"categories"`
}

type MenuPublication struct {
	ID             string          `json:"id"`
	TenantID       string          `json:"-"`
	StoreID        string          `json:"storeId"`
	Version        uint64          `json:"version"`
	IdempotencyKey string          `json:"idempotencyKey"`
	Snapshot       json.RawMessage `json:"snapshot"`
	SnapshotSHA256 string          `json:"snapshotSha256"`
	PublishedBy    string          `json:"publishedBy"`
	PublishedAt    time.Time       `json:"publishedAt"`
}
