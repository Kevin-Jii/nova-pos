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
	PriceAmount   int64                `json:"priceAmount"`
	CostAmount    *int64               `json:"costAmount,omitempty"`
	IsDefault     bool                 `json:"isDefault"`
	SortOrder     int                  `json:"sortOrder"`
	Status        uint8                `json:"status"`
	StoreOverride *StoreSKUOverrideDTO `json:"storeOverride,omitempty"`
}

type CatalogSKUInput struct {
	ProductID   string `json:"productId,omitempty"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Barcode     string `json:"barcode,omitempty"`
	PriceAmount int64  `json:"priceAmount"`
	CostAmount  *int64 `json:"costAmount,omitempty"`
	IsDefault   bool   `json:"isDefault"`
	SortOrder   int    `json:"sortOrder"`
}

type CatalogProductDTO struct {
	ID          string `json:"id"`
	CategoryID  string `json:"categoryId"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Description string `json:"description"`
	ImageURL    string `json:"imageUrl"`
	ProductType string `json:"productType"`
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

type CatalogComboDTO struct {
	ID        string                 `json:"id"`
	ProductID string                 `json:"productId"`
	Code      string                 `json:"code"`
	Name      string                 `json:"name"`
	Status    uint8                  `json:"status"`
	Groups    []CatalogComboGroupDTO `json:"groups,omitempty"`
}

type CatalogComboPageDTO struct {
	Items    []CatalogComboDTO `json:"items"`
	Page     int               `json:"page"`
	PageSize int               `json:"pageSize"`
	Total    int               `json:"total"`
}

type CatalogComboInput struct {
	ProductID string `json:"productId,omitempty"`
	Code      string `json:"code"`
	Name      string `json:"name"`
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

func (c *CloudClient) rejectPlatformCatalog() error {
	if c.currentKind() == sessionKindPlatform {
		return fmt.Errorf("平台管理员不能在收银桌面维护租户商品目录")
	}
	return nil
}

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

func (c *CloudClient) ListCatalogCategories(ctx context.Context, in CatalogListInput) (CatalogCategoryPageDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogCategoryPageDTO{}, err
	}
	if _, err := c.requireSelectedStore(); err != nil {
		return CatalogCategoryPageDTO{}, err
	}
	var out CatalogCategoryPageDTO
	if err := c.request(ctx, http.MethodGet, "/api/v1/catalog/categories?"+c.catalogListQuery(in), nil, "", &out); err != nil {
		return CatalogCategoryPageDTO{}, err
	}
	if out.Items == nil {
		out.Items = []CatalogCategoryDTO{}
	}
	return out, nil
}

func (c *CloudClient) CreateCatalogCategory(ctx context.Context, in CatalogCategoryInput) (CatalogCategoryDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogCategoryDTO{}, err
	}
	var out CatalogCategoryDTO
	err := c.request(ctx, http.MethodPost, "/api/v1/catalog/categories", in, "", &out)
	return out, err
}

func (c *CloudClient) UpdateCatalogCategory(ctx context.Context, categoryID string, in CatalogCategoryInput) (CatalogCategoryDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogCategoryDTO{}, err
	}
	var out CatalogCategoryDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/catalog/categories/"+url.PathEscape(strings.TrimSpace(categoryID)), in, "", &out)
	return out, err
}

func (c *CloudClient) SetCatalogCategoryStatus(ctx context.Context, categoryID string, status uint8) (CatalogCategoryDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogCategoryDTO{}, err
	}
	var out CatalogCategoryDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/catalog/categories/"+url.PathEscape(strings.TrimSpace(categoryID))+"/status", map[string]uint8{"status": status}, "", &out)
	return out, err
}

func (c *CloudClient) ListCatalogProducts(ctx context.Context, in CatalogListInput) (CatalogProductPageDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogProductPageDTO{}, err
	}
	if _, err := c.requireSelectedStore(); err != nil {
		return CatalogProductPageDTO{}, err
	}
	var out CatalogProductPageDTO
	if err := c.request(ctx, http.MethodGet, "/api/v1/catalog/products?"+c.catalogListQuery(in), nil, "", &out); err != nil {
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

func (c *CloudClient) GetCatalogProductDetail(ctx context.Context, productID string) (CatalogProductDetailDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogProductDetailDTO{}, err
	}
	var out CatalogProductDetailDTO
	if err := c.request(ctx, http.MethodGet, "/api/v1/catalog/products/"+url.PathEscape(strings.TrimSpace(productID))+"/detail", nil, "", &out); err != nil {
		return CatalogProductDetailDTO{}, err
	}
	if out.SKUs == nil {
		out.SKUs = []CatalogSKUDTO{}
	}
	return out, nil
}

func (c *CloudClient) CreateCatalogProduct(ctx context.Context, in CatalogProductInput) (CatalogProductDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogProductDTO{}, err
	}
	var out CatalogProductDTO
	err := c.request(ctx, http.MethodPost, "/api/v1/catalog/products", in, "", &out)
	return out, err
}

func (c *CloudClient) UpdateCatalogProduct(ctx context.Context, productID string, in CatalogProductInput) (CatalogProductDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogProductDTO{}, err
	}
	var out CatalogProductDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/catalog/products/"+url.PathEscape(strings.TrimSpace(productID)), in, "", &out)
	return out, err
}

func (c *CloudClient) SetCatalogProductStatus(ctx context.Context, productID string, status uint8) (CatalogProductDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogProductDTO{}, err
	}
	var out CatalogProductDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/catalog/products/"+url.PathEscape(strings.TrimSpace(productID))+"/status", map[string]uint8{"status": status}, "", &out)
	return out, err
}

func (c *CloudClient) DeleteCatalogProduct(ctx context.Context, productID string) (CatalogProductDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogProductDTO{}, err
	}
	var out CatalogProductDTO
	err := c.request(ctx, http.MethodDelete, "/api/v1/catalog/products/"+url.PathEscape(strings.TrimSpace(productID)), nil, "", &out)
	return out, err
}

func (c *CloudClient) CreateCatalogSKU(ctx context.Context, in CatalogSKUInput) (CatalogSKUDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogSKUDTO{}, err
	}
	var out CatalogSKUDTO
	err := c.request(ctx, http.MethodPost, "/api/v1/catalog/skus", in, "", &out)
	return out, err
}

func (c *CloudClient) UpdateCatalogSKU(ctx context.Context, skuID string, in CatalogSKUInput) (CatalogSKUDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogSKUDTO{}, err
	}
	var out CatalogSKUDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/catalog/skus/"+url.PathEscape(strings.TrimSpace(skuID)), in, "", &out)
	return out, err
}

func (c *CloudClient) SetCatalogSKUStatus(ctx context.Context, skuID string, status uint8) (CatalogSKUDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogSKUDTO{}, err
	}
	var out CatalogSKUDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/catalog/skus/"+url.PathEscape(strings.TrimSpace(skuID))+"/status", map[string]uint8{"status": status}, "", &out)
	return out, err
}

func (c *CloudClient) ListCatalogSpecGroups(ctx context.Context, in CatalogListInput) (CatalogSpecGroupPageDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogSpecGroupPageDTO{}, err
	}
	var out CatalogSpecGroupPageDTO
	if err := c.request(ctx, http.MethodGet, "/api/v1/catalog/spec-groups?"+c.catalogListQuery(in), nil, "", &out); err != nil {
		return CatalogSpecGroupPageDTO{}, err
	}
	if out.Items == nil {
		out.Items = []CatalogSpecGroupDTO{}
	}
	return out, nil
}

func (c *CloudClient) CreateCatalogSpecGroup(ctx context.Context, in CatalogSpecGroupInput) (CatalogSpecGroupDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogSpecGroupDTO{}, err
	}
	var out CatalogSpecGroupDTO
	err := c.request(ctx, http.MethodPost, "/api/v1/catalog/spec-groups", in, "", &out)
	return out, err
}

func (c *CloudClient) UpdateCatalogSpecGroup(ctx context.Context, groupID string, in CatalogSpecGroupInput) (CatalogSpecGroupDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogSpecGroupDTO{}, err
	}
	var out CatalogSpecGroupDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/catalog/spec-groups/"+url.PathEscape(strings.TrimSpace(groupID)), in, "", &out)
	return out, err
}

func (c *CloudClient) SetCatalogSpecGroupStatus(ctx context.Context, groupID string, status uint8) (CatalogSpecGroupDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogSpecGroupDTO{}, err
	}
	var out CatalogSpecGroupDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/catalog/spec-groups/"+url.PathEscape(strings.TrimSpace(groupID))+"/status", map[string]uint8{"status": status}, "", &out)
	return out, err
}

func (c *CloudClient) CreateCatalogSpecValue(ctx context.Context, in CatalogSpecValueInput) (CatalogSpecValueDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogSpecValueDTO{}, err
	}
	var out CatalogSpecValueDTO
	err := c.request(ctx, http.MethodPost, "/api/v1/catalog/spec-values", in, "", &out)
	return out, err
}

func (c *CloudClient) UpdateCatalogSpecValue(ctx context.Context, valueID string, in CatalogSpecValueInput) (CatalogSpecValueDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogSpecValueDTO{}, err
	}
	var out CatalogSpecValueDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/catalog/spec-values/"+url.PathEscape(strings.TrimSpace(valueID)), in, "", &out)
	return out, err
}

func (c *CloudClient) SetCatalogSpecValueStatus(ctx context.Context, valueID string, status uint8) (CatalogSpecValueDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogSpecValueDTO{}, err
	}
	var out CatalogSpecValueDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/catalog/spec-values/"+url.PathEscape(strings.TrimSpace(valueID))+"/status", map[string]uint8{"status": status}, "", &out)
	return out, err
}

func (c *CloudClient) BindProductSpecGroup(ctx context.Context, productID, specGroupID string, sortOrder int) error {
	if err := c.rejectPlatformCatalog(); err != nil {
		return err
	}
	return c.request(ctx, http.MethodPost, "/api/v1/catalog/products/"+url.PathEscape(strings.TrimSpace(productID))+"/spec-groups", map[string]any{"specGroupId": specGroupID, "sortOrder": sortOrder}, "", &struct{}{})
}

func (c *CloudClient) BindSKUSpecValue(ctx context.Context, skuID, specValueID string) error {
	if err := c.rejectPlatformCatalog(); err != nil {
		return err
	}
	return c.request(ctx, http.MethodPost, "/api/v1/catalog/skus/"+url.PathEscape(strings.TrimSpace(skuID))+"/spec-values", map[string]any{"specValueId": specValueID}, "", &struct{}{})
}

func (c *CloudClient) ListCatalogModifierGroups(ctx context.Context, in CatalogListInput) (CatalogModifierGroupPageDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogModifierGroupPageDTO{}, err
	}
	var out CatalogModifierGroupPageDTO
	if err := c.request(ctx, http.MethodGet, "/api/v1/catalog/modifier-groups?"+c.catalogListQuery(in), nil, "", &out); err != nil {
		return CatalogModifierGroupPageDTO{}, err
	}
	if out.Items == nil {
		out.Items = []CatalogModifierGroupDTO{}
	}
	return out, nil
}

func (c *CloudClient) CreateCatalogModifierGroup(ctx context.Context, in CatalogModifierGroupInput) (CatalogModifierGroupDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogModifierGroupDTO{}, err
	}
	var out CatalogModifierGroupDTO
	err := c.request(ctx, http.MethodPost, "/api/v1/catalog/modifier-groups", in, "", &out)
	return out, err
}

func (c *CloudClient) UpdateCatalogModifierGroup(ctx context.Context, groupID string, in CatalogModifierGroupInput) (CatalogModifierGroupDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogModifierGroupDTO{}, err
	}
	var out CatalogModifierGroupDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/catalog/modifier-groups/"+url.PathEscape(strings.TrimSpace(groupID)), in, "", &out)
	return out, err
}

func (c *CloudClient) SetCatalogModifierGroupStatus(ctx context.Context, groupID string, status uint8) (CatalogModifierGroupDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogModifierGroupDTO{}, err
	}
	var out CatalogModifierGroupDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/catalog/modifier-groups/"+url.PathEscape(strings.TrimSpace(groupID))+"/status", map[string]uint8{"status": status}, "", &out)
	return out, err
}

func (c *CloudClient) CreateCatalogModifier(ctx context.Context, in CatalogModifierInput) (CatalogModifierDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogModifierDTO{}, err
	}
	var out CatalogModifierDTO
	err := c.request(ctx, http.MethodPost, "/api/v1/catalog/modifiers", in, "", &out)
	return out, err
}

func (c *CloudClient) UpdateCatalogModifier(ctx context.Context, modifierID string, in CatalogModifierInput) (CatalogModifierDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogModifierDTO{}, err
	}
	var out CatalogModifierDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/catalog/modifiers/"+url.PathEscape(strings.TrimSpace(modifierID)), in, "", &out)
	return out, err
}

func (c *CloudClient) SetCatalogModifierStatus(ctx context.Context, modifierID string, status uint8) (CatalogModifierDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogModifierDTO{}, err
	}
	var out CatalogModifierDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/catalog/modifiers/"+url.PathEscape(strings.TrimSpace(modifierID))+"/status", map[string]uint8{"status": status}, "", &out)
	return out, err
}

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
	return c.request(ctx, http.MethodPost, "/api/v1/catalog/products/"+url.PathEscape(strings.TrimSpace(productID))+"/modifier-groups", body, "", &struct{}{})
}

func (c *CloudClient) ListCatalogCombos(ctx context.Context, in CatalogListInput) (CatalogComboPageDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboPageDTO{}, err
	}
	var out CatalogComboPageDTO
	if err := c.request(ctx, http.MethodGet, "/api/v1/catalog/combos?"+c.catalogListQuery(in), nil, "", &out); err != nil {
		return CatalogComboPageDTO{}, err
	}
	if out.Items == nil {
		out.Items = []CatalogComboDTO{}
	}
	return out, nil
}

func (c *CloudClient) GetCatalogComboDetail(ctx context.Context, comboID string) (CatalogComboDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboDTO{}, err
	}
	var out CatalogComboDTO
	err := c.request(ctx, http.MethodGet, "/api/v1/catalog/combos/"+url.PathEscape(strings.TrimSpace(comboID))+"/detail", nil, "", &out)
	return out, err
}

func (c *CloudClient) CreateCatalogCombo(ctx context.Context, in CatalogComboInput) (CatalogComboDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboDTO{}, err
	}
	var out CatalogComboDTO
	err := c.request(ctx, http.MethodPost, "/api/v1/catalog/combos", in, "", &out)
	return out, err
}

func (c *CloudClient) UpdateCatalogCombo(ctx context.Context, comboID string, in CatalogComboInput) (CatalogComboDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboDTO{}, err
	}
	var out CatalogComboDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/catalog/combos/"+url.PathEscape(strings.TrimSpace(comboID)), in, "", &out)
	return out, err
}

func (c *CloudClient) SetCatalogComboStatus(ctx context.Context, comboID string, status uint8) (CatalogComboDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboDTO{}, err
	}
	var out CatalogComboDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/catalog/combos/"+url.PathEscape(strings.TrimSpace(comboID))+"/status", map[string]uint8{"status": status}, "", &out)
	return out, err
}

func (c *CloudClient) CreateCatalogComboGroup(ctx context.Context, comboID string, in CatalogComboGroupInput) (CatalogComboGroupDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboGroupDTO{}, err
	}
	var out CatalogComboGroupDTO
	err := c.request(ctx, http.MethodPost, "/api/v1/catalog/combos/"+url.PathEscape(strings.TrimSpace(comboID))+"/groups", in, "", &out)
	return out, err
}

func (c *CloudClient) UpdateCatalogComboGroup(ctx context.Context, groupID string, in CatalogComboGroupInput) (CatalogComboGroupDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboGroupDTO{}, err
	}
	var out CatalogComboGroupDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/catalog/combo-groups/"+url.PathEscape(strings.TrimSpace(groupID)), in, "", &out)
	return out, err
}

func (c *CloudClient) CreateCatalogComboOption(ctx context.Context, groupID string, in CatalogComboOptionInput) (CatalogComboOptionDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboOptionDTO{}, err
	}
	var out CatalogComboOptionDTO
	err := c.request(ctx, http.MethodPost, "/api/v1/catalog/combo-groups/"+url.PathEscape(strings.TrimSpace(groupID))+"/options", in, "", &out)
	return out, err
}

func (c *CloudClient) UpdateCatalogComboOption(ctx context.Context, optionID string, in CatalogComboOptionInput) (CatalogComboOptionDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboOptionDTO{}, err
	}
	var out CatalogComboOptionDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/catalog/combo-options/"+url.PathEscape(strings.TrimSpace(optionID)), in, "", &out)
	return out, err
}

func (c *CloudClient) SetCatalogComboOptionStatus(ctx context.Context, optionID string, status uint8) (CatalogComboOptionDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return CatalogComboOptionDTO{}, err
	}
	var out CatalogComboOptionDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/catalog/combo-options/"+url.PathEscape(strings.TrimSpace(optionID))+"/status", map[string]uint8{"status": status}, "", &out)
	return out, err
}

func (c *CloudClient) PutStoreSKUOverride(ctx context.Context, skuID string, in StoreSKUOverrideInput) (StoreSKUOverrideDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return StoreSKUOverrideDTO{}, err
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return StoreSKUOverrideDTO{}, err
	}
	var out StoreSKUOverrideDTO
	err = c.request(ctx, http.MethodPut, "/api/v1/stores/"+url.PathEscape(store)+"/skus/"+url.PathEscape(strings.TrimSpace(skuID))+"/override", in, "", &out)
	return out, err
}

func (c *CloudClient) MarkStoreSKUSoldOut(ctx context.Context, skuID string) (StoreSKUOverrideDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return StoreSKUOverrideDTO{}, err
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return StoreSKUOverrideDTO{}, err
	}
	var out StoreSKUOverrideDTO
	err = c.request(ctx, http.MethodPost, "/api/v1/stores/"+url.PathEscape(store)+"/skus/"+url.PathEscape(strings.TrimSpace(skuID))+"/sold-out", map[string]any{}, "", &out)
	return out, err
}

func (c *CloudClient) RestoreStoreSKUAvailability(ctx context.Context, skuID string) (StoreSKUOverrideDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return StoreSKUOverrideDTO{}, err
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return StoreSKUOverrideDTO{}, err
	}
	var out StoreSKUOverrideDTO
	err = c.request(ctx, http.MethodPost, "/api/v1/stores/"+url.PathEscape(store)+"/skus/"+url.PathEscape(strings.TrimSpace(skuID))+"/restore-available", map[string]any{}, "", &out)
	return out, err
}

func (c *CloudClient) GetDraftMenu(ctx context.Context) (DraftMenuDTO, error) {
	if err := c.rejectPlatformCatalog(); err != nil {
		return DraftMenuDTO{}, err
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return DraftMenuDTO{}, err
	}
	var out DraftMenuDTO
	err = c.request(ctx, http.MethodGet, "/api/v1/stores/"+url.PathEscape(store)+"/menu/draft", nil, "", &out)
	return out, err
}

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
	err = c.request(ctx, http.MethodPost, "/api/v1/stores/"+url.PathEscape(store)+"/menu/publish", map[string]any{}, key, &out)
	return out, err
}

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
	if err = c.request(ctx, http.MethodGet, "/api/v1/stores/"+url.PathEscape(store)+"/menu/publications?"+query.Encode(), nil, "", &out); err != nil {
		return MenuPublicationPageDTO{}, err
	}
	if out.Items == nil {
		out.Items = []MenuPublicationSummaryDTO{}
	}
	return out, nil
}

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
	err = c.request(ctx, http.MethodGet, "/api/v1/stores/"+url.PathEscape(store)+"/menu/publications/"+strconv.FormatUint(version, 10), nil, "", &out)
	return out, err
}
