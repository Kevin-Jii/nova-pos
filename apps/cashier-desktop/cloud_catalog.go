package main

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

type CatalogListInput struct {
	CategoryID string `json:"categoryId,omitempty"`
	Keyword    string `json:"keyword"`
	Status     uint   `json:"status"`
	Page       int    `json:"page"`
	PageSize   int    `json:"pageSize"`
}

type CatalogCategoryDTO struct {
	ID          string `json:"id"`
	ParentID    string `json:"parentId,omitempty"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	SortOrder   int    `json:"sortOrder"`
	Status      uint8  `json:"status"`
}

type CatalogCategoryPageDTO struct {
	Items    []CatalogCategoryDTO `json:"items"`
	Page     int                  `json:"page"`
	PageSize int                  `json:"pageSize"`
	Total    int                  `json:"total"`
}

type CatalogCategoryInput struct {
	ParentID    string `json:"parentId,omitempty"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	SortOrder   int    `json:"sortOrder"`
}

type CatalogUnitDTO struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
	Status    uint8  `json:"status"`
}

type CatalogUnitsDTO struct {
	Items []CatalogUnitDTO `json:"items"`
}

type CatalogUnitInput struct {
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
}

type StoreSKUOverrideDTO struct {
	StoreID     string `json:"storeId"`
	SKUID       string `json:"skuId"`
	PriceAmount *int64 `json:"priceAmount"`
	IsAvailable *bool  `json:"isAvailable"`
}

type CatalogSKUDTO struct {
	ID            string               `json:"id"`
	ProductID     string               `json:"productId"`
	Code          string               `json:"code"`
	Name          string               `json:"name"`
	Barcode       string               `json:"barcode,omitempty"`
	QuantityValue *float64             `json:"quantityValue,omitempty"`
	UnitID        string               `json:"unitId,omitempty"`
	UnitName      string               `json:"unitName,omitempty"`
	PriceAmount   int64                `json:"priceAmount"`
	CostAmount    *int64               `json:"costAmount,omitempty"`
	IsDefault     bool                 `json:"isDefault"`
	SortOrder     int                  `json:"sortOrder"`
	Status        uint8                `json:"status"`
	StoreOverride *StoreSKUOverrideDTO `json:"storeOverride,omitempty"`
}

type CatalogSKUInput struct {
	ProductID     string   `json:"productId,omitempty"`
	Code          string   `json:"code"`
	Name          string   `json:"name"`
	Barcode       string   `json:"barcode,omitempty"`
	QuantityValue *float64 `json:"quantityValue,omitempty"`
	UnitID        string   `json:"unitId,omitempty"`
	PriceAmount   int64    `json:"priceAmount"`
	CostAmount    *int64   `json:"costAmount,omitempty"`
	IsDefault     bool     `json:"isDefault"`
	SortOrder     int      `json:"sortOrder"`
}

type CatalogProductDTO struct {
	ID          string `json:"id"`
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

type CatalogProductListItemDTO struct {
	CatalogProductDTO
	SKUs []CatalogSKUDTO `json:"skus"`
}

type CatalogProductPageDTO struct {
	Items    []CatalogProductListItemDTO `json:"items"`
	Page     int                         `json:"page"`
	PageSize int                         `json:"pageSize"`
	Total    int                         `json:"total"`
}

type CatalogProductInput struct {
	CategoryID  string `json:"categoryId"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	ImageURL    string `json:"imageUrl,omitempty"`
	ProductType string `json:"productType,omitempty"`
	UnitName    string `json:"unitName"`
	UnitID      string `json:"unitId,omitempty"`
	SortOrder   int    `json:"sortOrder"`
}

type CatalogSpecValueDTO struct {
	ID          string `json:"id"`
	SpecGroupID string `json:"specGroupId"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	SortOrder   int    `json:"sortOrder"`
	Status      uint8  `json:"status"`
}

type CatalogSpecGroupDTO struct {
	ID            string               `json:"id"`
	Code          string               `json:"code"`
	Name          string               `json:"name"`
	SelectionMode string               `json:"selectionMode"`
	MinSelect     uint                 `json:"minSelect"`
	MaxSelect     uint                 `json:"maxSelect"`
	SortOrder     int                  `json:"sortOrder"`
	Status        uint8                `json:"status"`
	Values        []CatalogSpecValueDTO `json:"values,omitempty"`
}

type CatalogSpecGroupPageDTO struct {
	Items    []CatalogSpecGroupDTO `json:"items"`
	Page     int                   `json:"page"`
	PageSize int                   `json:"pageSize"`
	Total    int                   `json:"total"`
}

type CatalogSpecGroupInput struct {
	Code          string `json:"code"`
	Name          string `json:"name"`
	SelectionMode string `json:"selectionMode,omitempty"`
	MinSelect     uint   `json:"minSelect"`
	MaxSelect     uint   `json:"maxSelect"`
	SortOrder     int    `json:"sortOrder"`
}

type CatalogSpecValueInput struct {
	SpecGroupID string `json:"specGroupId,omitempty"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	SortOrder   int    `json:"sortOrder"`
}

type CatalogModifierDTO struct {
	ID              string `json:"id"`
	ModifierGroupID string `json:"modifierGroupId"`
	Code            string `json:"code"`
	Name            string `json:"name"`
	PriceAmount     int64  `json:"priceAmount"`
	SortOrder       int    `json:"sortOrder"`
	Status          uint8  `json:"status"`
}

type CatalogModifierGroupDTO struct {
	ID          string               `json:"id"`
	Code        string               `json:"code"`
	Name        string               `json:"name"`
	MinSelect   uint                 `json:"minSelect"`
	MaxSelect   uint                 `json:"maxSelect"`
	AllowRepeat bool                 `json:"allowRepeat"`
	SortOrder   int                  `json:"sortOrder"`
	Status      uint8                `json:"status"`
	Modifiers   []CatalogModifierDTO `json:"modifiers,omitempty"`
}

type CatalogModifierGroupPageDTO struct {
	Items    []CatalogModifierGroupDTO `json:"items"`
	Page     int                       `json:"page"`
	PageSize int                       `json:"pageSize"`
	Total    int                       `json:"total"`
}

type CatalogModifierGroupInput struct {
	Code        string `json:"code"`
	Name        string `json:"name"`
	MinSelect   uint   `json:"minSelect"`
	MaxSelect   uint   `json:"maxSelect"`
	AllowRepeat bool   `json:"allowRepeat"`
	SortOrder   int    `json:"sortOrder"`
}

type CatalogModifierInput struct {
	ModifierGroupID string `json:"modifierGroupId,omitempty"`
	Code            string `json:"code"`
	Name            string `json:"name"`
	PriceAmount     int64  `json:"priceAmount"`
	SortOrder       int    `json:"sortOrder"`
}

type CatalogComboOptionDTO struct {
	ID               string `json:"id"`
	ComboGroupID     string `json:"comboGroupId"`
	SKUID            string `json:"skuId"`
	PriceDeltaAmount int64  `json:"priceDeltaAmount"`
	IsDefault        bool   `json:"isDefault"`
	SortOrder        int    `json:"sortOrder"`
	Status           uint8  `json:"status"`
}

type CatalogComboGroupDTO struct {
	ID        string                  `json:"id"`
	ComboID   string                  `json:"comboId"`
	Name      string                  `json:"name"`
	MinSelect uint                    `json:"minSelect"`
	MaxSelect uint                    `json:"maxSelect"`
	SortOrder int                     `json:"sortOrder"`
	Options   []CatalogComboOptionDTO `json:"options,omitempty"`
}

type CatalogComboItemDTO struct {
	ID          string `json:"id"`
	ComboID     string `json:"comboId"`
	SKUID       string `json:"skuId"`
	Quantity    uint   `json:"quantity"`
	SortOrder   int    `json:"sortOrder"`
	SKUCode     string `json:"skuCode,omitempty"`
	SKUName     string `json:"skuName,omitempty"`
	ProductID   string `json:"productId,omitempty"`
	ProductCode string `json:"productCode,omitempty"`
	ProductName string `json:"productName,omitempty"`
	UnitName    string `json:"unitName,omitempty"`
}

type CatalogComboDTO struct {
	ID          string                 `json:"id"`
	ProductID   string                 `json:"productId"`
	Code        string                 `json:"code"`
	Name        string                 `json:"name"`
	PriceAmount int64                  `json:"priceAmount"`
	Status      uint8                  `json:"status"`
	Items       []CatalogComboItemDTO  `json:"items,omitempty"`
	Groups      []CatalogComboGroupDTO `json:"groups,omitempty"`
}

type CatalogComboPageDTO struct {
	Items    []CatalogComboDTO `json:"items"`
	Page     int               `json:"page"`
	PageSize int               `json:"pageSize"`
	Total    int               `json:"total"`
}

type CatalogComboInput struct {
	ProductID   string `json:"productId,omitempty"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	PriceAmount *int64 `json:"priceAmount,omitempty"`
}

type CatalogComboItemInput struct {
	SKUID     string `json:"skuId"`
	Quantity  uint   `json:"quantity"`
	SortOrder int    `json:"sortOrder"`
}

type CatalogComboItemsDTO struct {
	Items []CatalogComboItemDTO `json:"items"`
}

type CatalogSKUStockDTO struct {
	StoreID    string   `json:"storeId"`
	SKUID      string   `json:"skuId"`
	TrackStock bool     `json:"trackStock"`
	StockQty   float64  `json:"stockQty"`
	WarnQty    *float64 `json:"warnQty,omitempty"`
	DefaultQty *float64 `json:"defaultQty,omitempty"`
	AutoRefill bool     `json:"autoRefill"`
	UpdatedAt  string   `json:"updatedAt,omitempty"`
}

type CatalogSKUStockInput struct {
	TrackStock bool     `json:"trackStock"`
	StockQty   float64  `json:"stockQty"`
	WarnQty    *float64 `json:"warnQty,omitempty"`
	Remark     string   `json:"remark,omitempty"`
	DefaultQty *float64 `json:"defaultQty,omitempty"`
	AutoRefill *bool    `json:"autoRefill,omitempty"`
}

type CatalogStockMovementDTO struct {
	ID           string  `json:"id"`
	StoreID      string  `json:"storeId"`
	SKUID        string  `json:"skuId"`
	MovementType string  `json:"movementType"`
	ChangeQty    float64 `json:"changeQty"`
	BeforeQty    float64 `json:"beforeQty"`
	AfterQty     float64 `json:"afterQty"`
	Remark       string  `json:"remark,omitempty"`
	CreatedAt    string  `json:"createdAt,omitempty"`
}

type CatalogStockMovementPageDTO struct {
	Items    []CatalogStockMovementDTO `json:"items"`
	Page     int                       `json:"page"`
	PageSize int                       `json:"pageSize"`
	Total    int                       `json:"total"`
}

type CatalogComboGroupInput struct {
	Name      string `json:"name"`
	MinSelect uint   `json:"minSelect"`
	MaxSelect uint   `json:"maxSelect"`
	SortOrder int    `json:"sortOrder"`
}

type CatalogComboOptionInput struct {
	SKUID            string `json:"skuId"`
	PriceDeltaAmount int64  `json:"priceDeltaAmount"`
	IsDefault        bool   `json:"isDefault"`
	SortOrder        int    `json:"sortOrder"`
}

type CatalogProductSpecGroupDetailDTO struct {
	ProductID   string               `json:"productId"`
	SpecGroupID string               `json:"specGroupId"`
	SortOrder   int                  `json:"sortOrder"`
	Group       CatalogSpecGroupDTO  `json:"group"`
	Values      []CatalogSpecValueDTO `json:"values"`
}

type CatalogProductModifierGroupDetailDTO struct {
	ProductID       string                  `json:"productId"`
	ModifierGroupID string                  `json:"modifierGroupId"`
	MinSelect       *uint                   `json:"minSelect,omitempty"`
	MaxSelect       *uint                   `json:"maxSelect,omitempty"`
	SortOrder       int                     `json:"sortOrder"`
	Group           CatalogModifierGroupDTO `json:"group"`
	Modifiers       []CatalogModifierDTO    `json:"modifiers"`
}

type CatalogProductDetailDTO struct {
	CatalogProductDTO
	SKUs           []CatalogSKUDTO                       `json:"skus"`
	SpecGroups     []CatalogProductSpecGroupDetailDTO    `json:"specGroups"`
	ModifierGroups []CatalogProductModifierGroupDetailDTO `json:"modifierGroups"`
	Combo          *CatalogComboDTO                      `json:"combo,omitempty"`
}

type DraftMenuDTO struct {
	SchemaVersion int    `json:"schemaVersion"`
	StoreID       string `json:"storeId"`
	Categories    any    `json:"categories"`
}

type MenuPublicationSummaryDTO struct {
	ID                  string    `json:"id"`
	StoreID             string    `json:"storeId"`
	Version             uint64    `json:"version"`
	IdempotencyKey      string    `json:"idempotencyKey"`
	SnapshotSHA256      string    `json:"snapshotSha256"`
	PublishedBy         string    `json:"publishedBy,omitempty"`
	PlatformPublishedBy string    `json:"platformPublishedBy,omitempty"`
	PublishedAt         time.Time `json:"publishedAt"`
}

type MenuPublicationPageDTO struct {
	Items    []MenuPublicationSummaryDTO `json:"items"`
	Page     int                         `json:"page"`
	PageSize int                         `json:"pageSize"`
	Total    int                         `json:"total"`
}

type StoreSKUOverrideInput struct {
	PriceAmount *int64 `json:"priceAmount"`
	IsAvailable *bool  `json:"isAvailable"`
}

// rejectPlatformCatalog 拒绝平台管理员维护租户商品目录。
func (c *CloudClient) rejectPlatformCatalog() error {
	if c.currentKind() == sessionKindPlatform {
		return fmt.Errorf("平台管理员不能在收银桌面维护租户商品目录")
	}
	return nil
}

// catalogListQuery 把目录列表查询参数编码为 URL 查询字符串。
func (c *CloudClient) catalogListQuery(in CatalogListInput) string {
	if in.Page == 0 {
		in.Page = 1
	}
	if in.PageSize == 0 {
		in.PageSize = 20
	}
	query := url.Values{}
	if strings.TrimSpace(in.CategoryID) != "" {
		query.Set("categoryId", strings.TrimSpace(in.CategoryID))
	}
	if strings.TrimSpace(in.Keyword) != "" {
		query.Set("keyword", strings.TrimSpace(in.Keyword))
	}
	query.Set("status", strconv.FormatUint(uint64(in.Status), 10))
	query.Set("page", strconv.Itoa(in.Page))
	query.Set("pageSize", strconv.Itoa(in.PageSize))
	return query.Encode()
}

// ListCatalogCategories 向云端发起列出商品分类的请求。
func (c *CloudClient) ListCatalogCategories(ctx context.Context, in CatalogListInput) (CatalogCategoryPageDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogCategoryPageDTO{}, err
	}
	if _, err := c.requireSelectedStore(); err != nil {
		return CatalogCategoryPageDTO{}, err
	}
	var out CatalogCategoryPageDTO
	if err := c.request(ctx, http.MethodGet, apiBasePath+"/catalog/categories?"+c.catalogListQuery(in), nil, "", &out); err != nil {
		return CatalogCategoryPageDTO{}, err
	}
	if out.Items == nil {
		out.Items = []CatalogCategoryDTO{}
	}
	return out, nil
}

// CreateCatalogCategory 向云端发起创建商品分类的请求。
func (c *CloudClient) CreateCatalogCategory(ctx context.Context, in CatalogCategoryInput) (CatalogCategoryDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogCategoryDTO{}, err
	}
	var out CatalogCategoryDTO
	err := c.request(ctx, http.MethodPost, apiBasePath+"/catalog/categories", in, "", &out)
	return out, err
}

// UpdateCatalogCategory 向云端发起更新商品分类的请求。
func (c *CloudClient) UpdateCatalogCategory(ctx context.Context, categoryID string, in CatalogCategoryInput) (CatalogCategoryDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogCategoryDTO{}, err
	}
	var out CatalogCategoryDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/catalog/categories/"+url.PathEscape(strings.TrimSpace(categoryID)), in, "", &out)
	return out, err
}

// SetCatalogCategoryStatus 向云端发起设置商品分类状态的请求。
func (c *CloudClient) SetCatalogCategoryStatus(ctx context.Context, categoryID string, status uint8) (CatalogCategoryDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogCategoryDTO{}, err
	}
	var out CatalogCategoryDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/catalog/categories/"+url.PathEscape(strings.TrimSpace(categoryID))+"/status", map[string]uint8{"status": status}, "", &out)
	return out, err
}

// DeleteCatalogCategory 向云端发起删除商品分类的请求。
func (c *CloudClient) DeleteCatalogCategory(ctx context.Context, categoryID string) (CatalogCategoryDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogCategoryDTO{}, err
	}
	var out CatalogCategoryDTO
	err := c.request(ctx, http.MethodDelete, apiBasePath+"/catalog/categories/"+url.PathEscape(strings.TrimSpace(categoryID)), nil, "", &out)
	return out, err
}

// ListCatalogUnits 向云端发起列出商品单位的请求。
func (c *CloudClient) ListCatalogUnits(ctx context.Context) (CatalogUnitsDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogUnitsDTO{}, err
	}
	var out CatalogUnitsDTO
	err := c.request(ctx, http.MethodGet, apiBasePath+"/catalog/units", nil, "", &out)
	return out, err
}

// CreateCatalogUnit 向云端发起创建商品单位的请求。
func (c *CloudClient) CreateCatalogUnit(ctx context.Context, in CatalogUnitInput) (CatalogUnitDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogUnitDTO{}, err
	}
	var out CatalogUnitDTO
	err := c.request(ctx, http.MethodPost, apiBasePath+"/catalog/units", in, "", &out)
	return out, err
}

// UpdateCatalogUnit 向云端发起更新商品单位的请求。
func (c *CloudClient) UpdateCatalogUnit(ctx context.Context, unitID string, in CatalogUnitInput) (CatalogUnitDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogUnitDTO{}, err
	}
	var out CatalogUnitDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/catalog/units/"+url.PathEscape(strings.TrimSpace(unitID)), in, "", &out)
	return out, err
}

// SetCatalogUnitStatus 向云端发起设置商品单位状态的请求。
func (c *CloudClient) SetCatalogUnitStatus(ctx context.Context, unitID string, status uint8) (CatalogUnitDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogUnitDTO{}, err
	}
	var out CatalogUnitDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/catalog/units/"+url.PathEscape(strings.TrimSpace(unitID))+"/status", map[string]uint8{"status": status}, "", &out)
	return out, err
}

// DeleteCatalogUnit 向云端发起删除商品单位的请求。
func (c *CloudClient) DeleteCatalogUnit(ctx context.Context, unitID string) (CatalogUnitDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogUnitDTO{}, err
	}
	var out CatalogUnitDTO
	err := c.request(ctx, http.MethodDelete, apiBasePath+"/catalog/units/"+url.PathEscape(strings.TrimSpace(unitID)), nil, "", &out)
	return out, err
}

// ListCatalogProducts 向云端发起列出商品的请求。
func (c *CloudClient) ListCatalogProducts(ctx context.Context, in CatalogListInput) (CatalogProductPageDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogProductPageDTO{}, err
	}
	if _, err := c.requireSelectedStore(); err != nil {
		return CatalogProductPageDTO{}, err
	}
	var out CatalogProductPageDTO
	if err := c.request(ctx, http.MethodGet, apiBasePath+"/catalog/products?"+c.catalogListQuery(in), nil, "", &out); err != nil {
		return CatalogProductPageDTO{}, err
	}
	if out.Items == nil {
		out.Items = []CatalogProductListItemDTO{}
	}
	for i := range out.Items {
		if out.Items[i].SKUs == nil {
			out.Items[i].SKUs = []CatalogSKUDTO{}
		}
	}
	return out, nil
}

// GetCatalogProductDetail 向云端发起查询商品管理详情的请求。
func (c *CloudClient) GetCatalogProductDetail(ctx context.Context, productID string) (CatalogProductDetailDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogProductDetailDTO{}, err
	}
	var out CatalogProductDetailDTO
	if err := c.request(ctx, http.MethodGet, apiBasePath+"/catalog/products/"+url.PathEscape(strings.TrimSpace(productID))+"/detail", nil, "", &out); err != nil {
		return CatalogProductDetailDTO{}, err
	}
	if out.SKUs == nil {
		out.SKUs = []CatalogSKUDTO{}
	}
	return out, nil
}

// CreateCatalogProduct 向云端发起创建商品的请求。
func (c *CloudClient) CreateCatalogProduct(ctx context.Context, in CatalogProductInput) (CatalogProductDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogProductDTO{}, err
	}
	var out CatalogProductDTO
	err := c.request(ctx, http.MethodPost, apiBasePath+"/catalog/products", in, "", &out)
	return out, err
}

// UpdateCatalogProduct 向云端发起更新商品的请求。
func (c *CloudClient) UpdateCatalogProduct(ctx context.Context, productID string, in CatalogProductInput) (CatalogProductDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogProductDTO{}, err
	}
	var out CatalogProductDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/catalog/products/"+url.PathEscape(strings.TrimSpace(productID)), in, "", &out)
	return out, err
}

// SetCatalogProductStatus 向云端发起设置商品状态的请求。
func (c *CloudClient) SetCatalogProductStatus(ctx context.Context, productID string, status uint8) (CatalogProductDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogProductDTO{}, err
	}
	var out CatalogProductDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/catalog/products/"+url.PathEscape(strings.TrimSpace(productID))+"/status", map[string]uint8{"status": status}, "", &out)
	return out, err
}

// DeleteCatalogProduct 向云端发起删除商品的请求。
func (c *CloudClient) DeleteCatalogProduct(ctx context.Context, productID string) (CatalogProductDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogProductDTO{}, err
	}
	var out CatalogProductDTO
	err := c.request(ctx, http.MethodDelete, apiBasePath+"/catalog/products/"+url.PathEscape(strings.TrimSpace(productID)), nil, "", &out)
	return out, err
}

// CreateCatalogSKU 向云端发起创建商品 SKU的请求。
func (c *CloudClient) CreateCatalogSKU(ctx context.Context, in CatalogSKUInput) (CatalogSKUDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogSKUDTO{}, err
	}
	var out CatalogSKUDTO
	err := c.request(ctx, http.MethodPost, apiBasePath+"/catalog/skus", in, "", &out)
	return out, err
}

// UpdateCatalogSKU 向云端发起更新商品 SKU的请求。
func (c *CloudClient) UpdateCatalogSKU(ctx context.Context, skuID string, in CatalogSKUInput) (CatalogSKUDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogSKUDTO{}, err
	}
	var out CatalogSKUDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/catalog/skus/"+url.PathEscape(strings.TrimSpace(skuID)), in, "", &out)
	return out, err
}

// SetCatalogSKUStatus 向云端发起设置 SKU 状态的请求。
func (c *CloudClient) SetCatalogSKUStatus(ctx context.Context, skuID string, status uint8) (CatalogSKUDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogSKUDTO{}, err
	}
	var out CatalogSKUDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/catalog/skus/"+url.PathEscape(strings.TrimSpace(skuID))+"/status", map[string]uint8{"status": status}, "", &out)
	return out, err
}

// ListCatalogSpecGroups 向云端发起列出规格组的请求。
func (c *CloudClient) ListCatalogSpecGroups(ctx context.Context, in CatalogListInput) (CatalogSpecGroupPageDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogSpecGroupPageDTO{}, err
	}
	var out CatalogSpecGroupPageDTO
	if err := c.request(ctx, http.MethodGet, apiBasePath+"/catalog/spec-groups?"+c.catalogListQuery(in), nil, "", &out); err != nil {
		return CatalogSpecGroupPageDTO{}, err
	}
	if out.Items == nil {
		out.Items = []CatalogSpecGroupDTO{}
	}
	return out, nil
}

// CreateCatalogSpecGroup 向云端发起创建规格组的请求。
func (c *CloudClient) CreateCatalogSpecGroup(ctx context.Context, in CatalogSpecGroupInput) (CatalogSpecGroupDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogSpecGroupDTO{}, err
	}
	var out CatalogSpecGroupDTO
	err := c.request(ctx, http.MethodPost, apiBasePath+"/catalog/spec-groups", in, "", &out)
	return out, err
}

// UpdateCatalogSpecGroup 向云端发起更新规格组的请求。
func (c *CloudClient) UpdateCatalogSpecGroup(ctx context.Context, groupID string, in CatalogSpecGroupInput) (CatalogSpecGroupDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogSpecGroupDTO{}, err
	}
	var out CatalogSpecGroupDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/catalog/spec-groups/"+url.PathEscape(strings.TrimSpace(groupID)), in, "", &out)
	return out, err
}

// SetCatalogSpecGroupStatus 向云端发起设置规格组状态的请求。
func (c *CloudClient) SetCatalogSpecGroupStatus(ctx context.Context, groupID string, status uint8) (CatalogSpecGroupDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogSpecGroupDTO{}, err
	}
	var out CatalogSpecGroupDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/catalog/spec-groups/"+url.PathEscape(strings.TrimSpace(groupID))+"/status", map[string]uint8{"status": status}, "", &out)
	return out, err
}

// CreateCatalogSpecValue 向云端发起创建规格值的请求。
func (c *CloudClient) CreateCatalogSpecValue(ctx context.Context, in CatalogSpecValueInput) (CatalogSpecValueDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogSpecValueDTO{}, err
	}
	var out CatalogSpecValueDTO
	err := c.request(ctx, http.MethodPost, apiBasePath+"/catalog/spec-values", in, "", &out)
	return out, err
}

// UpdateCatalogSpecValue 向云端发起更新规格值的请求。
func (c *CloudClient) UpdateCatalogSpecValue(ctx context.Context, valueID string, in CatalogSpecValueInput) (CatalogSpecValueDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogSpecValueDTO{}, err
	}
	var out CatalogSpecValueDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/catalog/spec-values/"+url.PathEscape(strings.TrimSpace(valueID)), in, "", &out)
	return out, err
}

// SetCatalogSpecValueStatus 向云端发起设置规格值状态的请求。
func (c *CloudClient) SetCatalogSpecValueStatus(ctx context.Context, valueID string, status uint8) (CatalogSpecValueDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogSpecValueDTO{}, err
	}
	var out CatalogSpecValueDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/catalog/spec-values/"+url.PathEscape(strings.TrimSpace(valueID))+"/status", map[string]uint8{"status": status}, "", &out)
	return out, err
}

// BindProductSpecGroup 向云端发起把规格组绑定到商品的请求。
func (c *CloudClient) BindProductSpecGroup(ctx context.Context, productID, specGroupID string, sortOrder int) error {
	if err := c.rejectPlatformCatalog(); err != nil {
		return err
	}
	return c.request(ctx, http.MethodPost, apiBasePath+"/catalog/products/"+url.PathEscape(strings.TrimSpace(productID))+"/spec-groups", map[string]any{"specGroupId": specGroupID, "sortOrder": sortOrder}, "", &struct{}{})
}

// BindSKUSpecValue 向云端发起把规格值绑定到 SKU的请求。
func (c *CloudClient) BindSKUSpecValue(ctx context.Context, skuID, specValueID string) error {
	if err := c.rejectPlatformCatalog(); err != nil {
		return err
	}
	return c.request(ctx, http.MethodPost, apiBasePath+"/catalog/skus/"+url.PathEscape(strings.TrimSpace(skuID))+"/spec-values", map[string]any{"specValueId": specValueID}, "", &struct{}{})
}

// ListCatalogModifierGroups 向云端发起列出加料分组的请求。
func (c *CloudClient) ListCatalogModifierGroups(ctx context.Context, in CatalogListInput) (CatalogModifierGroupPageDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogModifierGroupPageDTO{}, err
	}
	var out CatalogModifierGroupPageDTO
	if err := c.request(ctx, http.MethodGet, apiBasePath+"/catalog/modifier-groups?"+c.catalogListQuery(in), nil, "", &out); err != nil {
		return CatalogModifierGroupPageDTO{}, err
	}
	if out.Items == nil {
		out.Items = []CatalogModifierGroupDTO{}
	}
	return out, nil
}

// CreateCatalogModifierGroup 向云端发起创建加料分组的请求。
func (c *CloudClient) CreateCatalogModifierGroup(ctx context.Context, in CatalogModifierGroupInput) (CatalogModifierGroupDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogModifierGroupDTO{}, err
	}
	var out CatalogModifierGroupDTO
	err := c.request(ctx, http.MethodPost, apiBasePath+"/catalog/modifier-groups", in, "", &out)
	return out, err
}

// UpdateCatalogModifierGroup 向云端发起更新加料分组的请求。
func (c *CloudClient) UpdateCatalogModifierGroup(ctx context.Context, groupID string, in CatalogModifierGroupInput) (CatalogModifierGroupDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogModifierGroupDTO{}, err
	}
	var out CatalogModifierGroupDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/catalog/modifier-groups/"+url.PathEscape(strings.TrimSpace(groupID)), in, "", &out)
	return out, err
}

// SetCatalogModifierGroupStatus 向云端发起设置加料分组状态的请求。
func (c *CloudClient) SetCatalogModifierGroupStatus(ctx context.Context, groupID string, status uint8) (CatalogModifierGroupDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogModifierGroupDTO{}, err
	}
	var out CatalogModifierGroupDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/catalog/modifier-groups/"+url.PathEscape(strings.TrimSpace(groupID))+"/status", map[string]uint8{"status": status}, "", &out)
	return out, err
}

// CreateCatalogModifier 向云端发起创建加料项的请求。
func (c *CloudClient) CreateCatalogModifier(ctx context.Context, in CatalogModifierInput) (CatalogModifierDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogModifierDTO{}, err
	}
	var out CatalogModifierDTO
	err := c.request(ctx, http.MethodPost, apiBasePath+"/catalog/modifiers", in, "", &out)
	return out, err
}

// UpdateCatalogModifier 向云端发起更新加料项的请求。
func (c *CloudClient) UpdateCatalogModifier(ctx context.Context, modifierID string, in CatalogModifierInput) (CatalogModifierDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogModifierDTO{}, err
	}
	var out CatalogModifierDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/catalog/modifiers/"+url.PathEscape(strings.TrimSpace(modifierID)), in, "", &out)
	return out, err
}

// SetCatalogModifierStatus 向云端发起设置加料项状态的请求。
func (c *CloudClient) SetCatalogModifierStatus(ctx context.Context, modifierID string, status uint8) (CatalogModifierDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogModifierDTO{}, err
	}
	var out CatalogModifierDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/catalog/modifiers/"+url.PathEscape(strings.TrimSpace(modifierID))+"/status", map[string]uint8{"status": status}, "", &out)
	return out, err
}

// BindProductModifierGroup 向云端发起把加料分组绑定到商品的请求。
func (c *CloudClient) BindProductModifierGroup(ctx context.Context, productID, modifierGroupID string, minSelect, maxSelect *uint, sortOrder int) error {
	if err := c.rejectPlatformCatalog(); err != nil {
		return err
	}
	body := map[string]any{"modifierGroupId": modifierGroupID, "sortOrder": sortOrder}
	if minSelect != nil {
		body["minSelect"] = *minSelect
	}
	if maxSelect != nil {
		body["maxSelect"] = *maxSelect
	}
	return c.request(ctx, http.MethodPost, apiBasePath+"/catalog/products/"+url.PathEscape(strings.TrimSpace(productID))+"/modifier-groups", body, "", &struct{}{})
}

// ListCatalogCombos 向云端发起列出套餐的请求。
func (c *CloudClient) ListCatalogCombos(ctx context.Context, in CatalogListInput) (CatalogComboPageDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboPageDTO{}, err
	}
	var out CatalogComboPageDTO
	if err := c.request(ctx, http.MethodGet, apiBasePath+"/catalog/combos?"+c.catalogListQuery(in), nil, "", &out); err != nil {
		return CatalogComboPageDTO{}, err
	}
	if out.Items == nil {
		out.Items = []CatalogComboDTO{}
	}
	return out, nil
}

// GetCatalogComboDetail 向云端发起查询套餐详情的请求。
func (c *CloudClient) GetCatalogComboDetail(ctx context.Context, comboID string) (CatalogComboDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboDTO{}, err
	}
	var out CatalogComboDTO
	err := c.request(ctx, http.MethodGet, apiBasePath+"/catalog/combos/"+url.PathEscape(strings.TrimSpace(comboID))+"/detail", nil, "", &out)
	return out, err
}

// CreateCatalogCombo 向云端发起创建套餐的请求。
func (c *CloudClient) CreateCatalogCombo(ctx context.Context, in CatalogComboInput) (CatalogComboDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboDTO{}, err
	}
	var out CatalogComboDTO
	err := c.request(ctx, http.MethodPost, apiBasePath+"/catalog/combos", in, "", &out)
	return out, err
}

// UpdateCatalogCombo 向云端发起更新套餐的请求。
func (c *CloudClient) UpdateCatalogCombo(ctx context.Context, comboID string, in CatalogComboInput) (CatalogComboDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboDTO{}, err
	}
	var out CatalogComboDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/catalog/combos/"+url.PathEscape(strings.TrimSpace(comboID)), in, "", &out)
	return out, err
}

// SetCatalogComboStatus 向云端发起设置套餐状态的请求。
func (c *CloudClient) SetCatalogComboStatus(ctx context.Context, comboID string, status uint8) (CatalogComboDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboDTO{}, err
	}
	var out CatalogComboDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/catalog/combos/"+url.PathEscape(strings.TrimSpace(comboID))+"/status", map[string]uint8{"status": status}, "", &out)
	return out, err
}

// CreateCatalogComboGroup 向云端发起创建套餐分组的请求。
func (c *CloudClient) CreateCatalogComboGroup(ctx context.Context, comboID string, in CatalogComboGroupInput) (CatalogComboGroupDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboGroupDTO{}, err
	}
	var out CatalogComboGroupDTO
	err := c.request(ctx, http.MethodPost, apiBasePath+"/catalog/combos/"+url.PathEscape(strings.TrimSpace(comboID))+"/groups", in, "", &out)
	return out, err
}

// UpdateCatalogComboGroup 向云端发起更新套餐分组的请求。
func (c *CloudClient) UpdateCatalogComboGroup(ctx context.Context, groupID string, in CatalogComboGroupInput) (CatalogComboGroupDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboGroupDTO{}, err
	}
	var out CatalogComboGroupDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/catalog/combo-groups/"+url.PathEscape(strings.TrimSpace(groupID)), in, "", &out)
	return out, err
}

// CreateCatalogComboOption 向云端发起创建套餐选项的请求。
func (c *CloudClient) CreateCatalogComboOption(ctx context.Context, groupID string, in CatalogComboOptionInput) (CatalogComboOptionDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboOptionDTO{}, err
	}
	var out CatalogComboOptionDTO
	err := c.request(ctx, http.MethodPost, apiBasePath+"/catalog/combo-groups/"+url.PathEscape(strings.TrimSpace(groupID))+"/options", in, "", &out)
	return out, err
}

// UpdateCatalogComboOption 向云端发起更新套餐选项的请求。
func (c *CloudClient) UpdateCatalogComboOption(ctx context.Context, optionID string, in CatalogComboOptionInput) (CatalogComboOptionDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboOptionDTO{}, err
	}
	var out CatalogComboOptionDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/catalog/combo-options/"+url.PathEscape(strings.TrimSpace(optionID)), in, "", &out)
	return out, err
}

// SetCatalogComboOptionStatus 向云端发起设置套餐选项状态的请求。
func (c *CloudClient) SetCatalogComboOptionStatus(ctx context.Context, optionID string, status uint8) (CatalogComboOptionDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboOptionDTO{}, err
	}
	var out CatalogComboOptionDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/catalog/combo-options/"+url.PathEscape(strings.TrimSpace(optionID))+"/status", map[string]uint8{"status": status}, "", &out)
	return out, err
}

// CreateCatalogComboItem 向云端发起为套餐添加固定打包组成的请求。
func (c *CloudClient) CreateCatalogComboItem(ctx context.Context, comboID string, in CatalogComboItemInput) (CatalogComboItemDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboItemDTO{}, err
	}
	var out CatalogComboItemDTO
	err := c.request(ctx, http.MethodPost, apiBasePath+"/catalog/combos/"+url.PathEscape(strings.TrimSpace(comboID))+"/items", in, "", &out)
	return out, err
}

// ListCatalogComboItems 向云端发起查询套餐固定打包组成的请求。
func (c *CloudClient) ListCatalogComboItems(ctx context.Context, comboID string) (CatalogComboItemsDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboItemsDTO{}, err
	}
	var out CatalogComboItemsDTO
	if err := c.request(ctx, http.MethodGet, apiBasePath+"/catalog/combos/"+url.PathEscape(strings.TrimSpace(comboID))+"/items", nil, "", &out); err != nil {
		return CatalogComboItemsDTO{}, err
	}
	if out.Items == nil {
		out.Items = []CatalogComboItemDTO{}
	}
	return out, nil
}

// UpdateCatalogComboItem 向云端发起更新套餐固定打包组成的请求。
func (c *CloudClient) UpdateCatalogComboItem(ctx context.Context, itemID string, in CatalogComboItemInput) (CatalogComboItemDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboItemDTO{}, err
	}
	var out CatalogComboItemDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/catalog/combo-items/"+url.PathEscape(strings.TrimSpace(itemID)), in, "", &out)
	return out, err
}

// DeleteCatalogComboItem 向云端发起删除套餐固定打包组成的请求。
func (c *CloudClient) DeleteCatalogComboItem(ctx context.Context, itemID string) (CatalogComboItemDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboItemDTO{}, err
	}
	var out CatalogComboItemDTO
	err := c.request(ctx, http.MethodDelete, apiBasePath+"/catalog/combo-items/"+url.PathEscape(strings.TrimSpace(itemID)), nil, "", &out)
	return out, err
}

// GetCatalogSKUStock 向云端发起查询当前门店 SKU 库存的请求。
func (c *CloudClient) GetCatalogSKUStock(ctx context.Context, skuID string) (CatalogSKUStockDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogSKUStockDTO{}, err
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return CatalogSKUStockDTO{}, err
	}
	var out CatalogSKUStockDTO
	err = c.request(ctx, http.MethodGet, apiBasePath+"/stores/"+url.PathEscape(store)+"/skus/"+url.PathEscape(strings.TrimSpace(skuID))+"/stock", nil, "", &out)
	return out, err
}

// SetCatalogSKUStock 向云端发起设置当前门店 SKU 库存的请求。
func (c *CloudClient) SetCatalogSKUStock(ctx context.Context, skuID string, in CatalogSKUStockInput) (CatalogSKUStockDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogSKUStockDTO{}, err
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return CatalogSKUStockDTO{}, err
	}
	var out CatalogSKUStockDTO
	err = c.request(ctx, http.MethodPut, apiBasePath+"/stores/"+url.PathEscape(store)+"/skus/"+url.PathEscape(strings.TrimSpace(skuID))+"/stock", in, "", &out)
	return out, err
}

// ListCatalogStockMovements 向云端发起分页查询当前门店 SKU 库存流水的请求。
func (c *CloudClient) ListCatalogStockMovements(ctx context.Context, skuID string, page, pageSize int) (CatalogStockMovementPageDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogStockMovementPageDTO{}, err
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return CatalogStockMovementPageDTO{}, err
	}
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}
	query := url.Values{"page": []string{strconv.Itoa(page)}, "pageSize": []string{strconv.Itoa(pageSize)}}
	var out CatalogStockMovementPageDTO
	if err := c.request(ctx, http.MethodGet, apiBasePath+"/stores/"+url.PathEscape(store)+"/skus/"+url.PathEscape(strings.TrimSpace(skuID))+"/stock/movements?"+query.Encode(), nil, "", &out); err != nil {
		return CatalogStockMovementPageDTO{}, err
	}
	if out.Items == nil {
		out.Items = []CatalogStockMovementDTO{}
	}
	return out, nil
}

// PutStoreSKUOverride 向云端发起设置门店 SKU 覆盖配置的请求。
func (c *CloudClient) PutStoreSKUOverride(ctx context.Context, skuID string, in StoreSKUOverrideInput) (StoreSKUOverrideDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return StoreSKUOverrideDTO{}, err
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return StoreSKUOverrideDTO{}, err
	}
	var out StoreSKUOverrideDTO
	err = c.request(ctx, http.MethodPut, apiBasePath+"/stores/"+url.PathEscape(store)+"/skus/"+url.PathEscape(strings.TrimSpace(skuID))+"/override", in, "", &out)
	return out, err
}

// MarkStoreSKUSoldOut 向云端发起将门店 SKU 标记为沽清的请求。
func (c *CloudClient) MarkStoreSKUSoldOut(ctx context.Context, skuID string) (StoreSKUOverrideDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return StoreSKUOverrideDTO{}, err
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return StoreSKUOverrideDTO{}, err
	}
	var out StoreSKUOverrideDTO
	err = c.request(ctx, http.MethodPost, apiBasePath+"/stores/"+url.PathEscape(store)+"/skus/"+url.PathEscape(strings.TrimSpace(skuID))+"/sold-out", map[string]any{}, "", &out)
	return out, err
}

// RestoreStoreSKUAvailability 向云端发起恢复门店 SKU 的可售状态的请求。
func (c *CloudClient) RestoreStoreSKUAvailability(ctx context.Context, skuID string) (StoreSKUOverrideDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return StoreSKUOverrideDTO{}, err
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return StoreSKUOverrideDTO{}, err
	}
	var out StoreSKUOverrideDTO
	err = c.request(ctx, http.MethodPost, apiBasePath+"/stores/"+url.PathEscape(store)+"/skus/"+url.PathEscape(strings.TrimSpace(skuID))+"/restore-available", map[string]any{}, "", &out)
	return out, err
}

// GetDraftMenu 向云端发起查询草稿菜单的请求。
func (c *CloudClient) GetDraftMenu(ctx context.Context) (DraftMenuDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return DraftMenuDTO{}, err
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return DraftMenuDTO{}, err
	}
	var out DraftMenuDTO
	err = c.request(ctx, http.MethodGet, apiBasePath+"/stores/"+url.PathEscape(store)+"/menu/draft", nil, "", &out)
	return out, err
}

// PublishMenu 向云端发起发布当前草稿菜单的请求。
func (c *CloudClient) PublishMenu(ctx context.Context) (MenuPublicationDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return MenuPublicationDTO{}, err
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return MenuPublicationDTO{}, err
	}
	key, err := makeIdempotencyKey()
	if err != nil {
		return MenuPublicationDTO{}, fmt.Errorf("生成发布幂等键失败：%w", err)
	}
	var out MenuPublicationDTO
	err = c.request(ctx, http.MethodPost, apiBasePath+"/stores/"+url.PathEscape(store)+"/menu/publish", map[string]any{}, key, &out)
	return out, err
}

// ListMenuPublications 向云端发起列出已发布的菜单版本的请求。
func (c *CloudClient) ListMenuPublications(ctx context.Context, page, pageSize int) (MenuPublicationPageDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return MenuPublicationPageDTO{}, err
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return MenuPublicationPageDTO{}, err
	}
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 20
	}
	query := url.Values{}
	query.Set("page", strconv.Itoa(page))
	query.Set("pageSize", strconv.Itoa(pageSize))
	var out MenuPublicationPageDTO
	if err = c.request(ctx, http.MethodGet, apiBasePath+"/stores/"+url.PathEscape(store)+"/menu/publications?"+query.Encode(), nil, "", &out); err != nil {
		return MenuPublicationPageDTO{}, err
	}
	if out.Items == nil {
		out.Items = []MenuPublicationSummaryDTO{}
	}
	return out, nil
}

// GetPublishedMenuVersion 向云端发起查询指定版本的已发布菜单的请求。
func (c *CloudClient) GetPublishedMenuVersion(ctx context.Context, version uint64) (MenuPublicationDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return MenuPublicationDTO{}, err
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return MenuPublicationDTO{}, err
	}
	if version < 1 {
		return MenuPublicationDTO{}, fmt.Errorf("请选择要查看的菜单版本")
	}
	var out MenuPublicationDTO
	err = c.request(ctx, http.MethodGet, apiBasePath+"/stores/"+url.PathEscape(store)+"/menu/publications/"+strconv.FormatUint(version, 10), nil, "", &out)
	return out, err
}
