package main

// 云端客户端·平台管理：平台菜单与餐厅（租户）/门店维护（自 cloud_client.go 拆分）。

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
)

type PlatformMenuDTO struct {
	ID             string            `json:"id"`
	ParentID       string            `json:"parentId,omitempty"`
	Code           string            `json:"code"`
	Name           string            `json:"name"`
	Route          string            `json:"route,omitempty"`
	Icon           string            `json:"icon,omitempty"`
	PermissionCode string            `json:"permissionCode,omitempty"`
	Type           string            `json:"type"`
	SortOrder      int               `json:"sortOrder"`
	Visible        bool              `json:"visible"`
	Audience       string            `json:"audience,omitempty"`
	Children       []PlatformMenuDTO `json:"children,omitempty"`
}

type CreatePlatformMenuInput struct {
	Name           string `json:"name"`
	Route          string `json:"route,omitempty"`
	Icon           string `json:"icon,omitempty"`
	ParentID       string `json:"parentId,omitempty"`
	MenuType       string `json:"menuType"`
	SortOrder      int    `json:"sortOrder"`
	Visible        bool   `json:"visible"`
	PermissionCode string `json:"permissionCode,omitempty"`
	Audience       string `json:"audience"`
}

type UpdatePlatformMenuInput struct {
	Name           string `json:"name"`
	Route          string `json:"route,omitempty"`
	Icon           string `json:"icon,omitempty"`
	ParentID       string `json:"parentId,omitempty"`
	MenuType       string `json:"menuType"`
	SortOrder      int    `json:"sortOrder"`
	Visible        bool   `json:"visible"`
	PermissionCode string `json:"permissionCode,omitempty"`
	Audience       string `json:"audience"`
}

type PlatformPermissionOptionDTO struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Module      string `json:"module"`
	Description string `json:"description"`
}

// requirePlatformMenuAdmin 确认当前会话可以管理平台菜单。
func (c *CloudClient) requirePlatformMenuAdmin() error {
	if c.currentKind() != sessionKindPlatform {
		return fmt.Errorf("只有平台管理员可以配置菜单")
	}
	return nil
}

// ListPlatformMenus 向云端发起列出平台菜单树的请求。
func (c *CloudClient) ListPlatformMenus(ctx context.Context) ([]PlatformMenuDTO, error) {
	if err := c.requirePlatformMenuAdmin(); err != nil {
		return nil, err
	}
	var result struct {
		Items []PlatformMenuDTO `json:"items"`
	}
	if err := c.request(ctx, http.MethodGet, apiBasePath+"/platform/menus", nil, "", &result); err != nil {
		return nil, err
	}
	if result.Items == nil {
		return []PlatformMenuDTO{}, nil
	}
	return result.Items, nil
}

// ListPlatformMenuPermissionOptions 向云端发起列出平台菜单可绑定的权限选项的请求。
func (c *CloudClient) ListPlatformMenuPermissionOptions(ctx context.Context) ([]PlatformPermissionOptionDTO, error) {
	if err := c.requirePlatformMenuAdmin(); err != nil {
		return nil, err
	}
	var result struct {
		Items []PlatformPermissionOptionDTO `json:"items"`
	}
	if err := c.request(ctx, http.MethodGet, apiBasePath+"/platform/menu-options/permissions", nil, "", &result); err != nil {
		return nil, err
	}
	if result.Items == nil {
		return []PlatformPermissionOptionDTO{}, nil
	}
	return result.Items, nil
}

// CreatePlatformMenu 向云端发起创建平台菜单的请求。
func (c *CloudClient) CreatePlatformMenu(ctx context.Context, in CreatePlatformMenuInput) (PlatformMenuDTO, error) {
	if err := c.requirePlatformMenuAdmin(); err != nil {
		return PlatformMenuDTO{}, err
	}
	var out PlatformMenuDTO
	err := c.request(ctx, http.MethodPost, apiBasePath+"/platform/menus", in, "", &out)
	return out, err
}

// UpdatePlatformMenu 向云端发起更新平台菜单的请求。
func (c *CloudClient) UpdatePlatformMenu(ctx context.Context, menuID string, in UpdatePlatformMenuInput) (PlatformMenuDTO, error) {
	if err := c.requirePlatformMenuAdmin(); err != nil {
		return PlatformMenuDTO{}, err
	}
	var out PlatformMenuDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/platform/menus/"+url.PathEscape(menuID), in, "", &out)
	return out, err
}

// DeletePlatformMenu 向云端发起删除平台菜单的请求。
func (c *CloudClient) DeletePlatformMenu(ctx context.Context, menuID string) error {
	if err := c.requirePlatformMenuAdmin(); err != nil {
		return err
	}
	var out struct {
		Deleted bool `json:"deleted"`
	}
	return c.request(ctx, http.MethodDelete, apiBasePath+"/platform/menus/"+url.PathEscape(menuID), nil, "", &out)
}

type CreateRestaurantStoreInput struct {
	Name              string `json:"name"`
	BusinessDayCutoff string `json:"businessDayCutoff,omitempty"`
}

type CreateRestaurantInput struct {
	Name  string                     `json:"name"`
	Store CreateRestaurantStoreInput `json:"store"`
}

type UpdateRestaurantInput struct {
	Name string `json:"name"`
}

type RestaurantStoreDTO struct {
	ID                string `json:"id"`
	Code              string `json:"code"`
	Name              string `json:"name"`
	Timezone          string `json:"timezone,omitempty"`
	BusinessDayCutoff string `json:"businessDayCutoff,omitempty"`
	Status            uint   `json:"status"`
}

// requirePlatformSession 确认当前是平台管理员会话。
func (c *CloudClient) requirePlatformSession() error {
	if c.currentKind() != sessionKindPlatform {
		return fmt.Errorf("只有平台管理员可以管理餐厅")
	}
	return nil
}

// restaurantStoresPath 返回指定租户下餐厅门店相关接口的路径。
func restaurantStoresPath(tenantID, storeID string) string {
	path := apiBasePath + "/platform/tenants/" + url.PathEscape(tenantID) + "/stores"
	if storeID != "" {
		path += "/" + url.PathEscape(storeID)
	}
	return path
}

// CreateRestaurant 向云端发起创建餐厅租户的请求。
func (c *CloudClient) CreateRestaurant(ctx context.Context, in CreateRestaurantInput) (TenantDTO, error) {
	if err := c.requirePlatformSession(); err != nil {
		return TenantDTO{}, err
	}
	var out TenantDTO
	err := c.request(ctx, http.MethodPost, apiBasePath+"/platform/tenants", in, "", &out)
	return out, err
}

// UpdateRestaurant 向云端发起更新餐厅租户的请求。
func (c *CloudClient) UpdateRestaurant(ctx context.Context, tenantID string, in UpdateRestaurantInput) (TenantDTO, error) {
	if err := c.requirePlatformSession(); err != nil {
		return TenantDTO{}, err
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return TenantDTO{}, fmt.Errorf("缺少餐厅 ID")
	}
	var out TenantDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/platform/tenants/"+url.PathEscape(tenantID), in, "", &out)
	return out, err
}

// SetRestaurantStatus 向云端发起设置餐厅租户启用状态的请求。
func (c *CloudClient) SetRestaurantStatus(ctx context.Context, tenantID string, status uint) (TenantDTO, error) {
	if err := c.requirePlatformSession(); err != nil {
		return TenantDTO{}, err
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return TenantDTO{}, fmt.Errorf("缺少餐厅 ID")
	}
	var out TenantDTO
	err := c.request(ctx, http.MethodPut, apiBasePath+"/platform/tenants/"+url.PathEscape(tenantID)+"/status", map[string]uint{"status": status}, "", &out)
	return out, err
}

// ListRestaurantStores 向云端发起列出餐厅下的门店的请求。
func (c *CloudClient) ListRestaurantStores(ctx context.Context, tenantID string) ([]RestaurantStoreDTO, error) {
	if err := c.requirePlatformSession(); err != nil {
		return nil, err
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return nil, fmt.Errorf("缺少餐厅 ID")
	}
	var out struct {
		Items []RestaurantStoreDTO `json:"items"`
	}
	err := c.request(ctx, http.MethodGet, restaurantStoresPath(tenantID, ""), nil, "", &out)
	if out.Items == nil {
		out.Items = []RestaurantStoreDTO{}
	}
	return out.Items, err
}

// CreateRestaurantStore 向云端发起创建餐厅门店的请求。
func (c *CloudClient) CreateRestaurantStore(ctx context.Context, tenantID string, in CreateRestaurantStoreInput) (RestaurantStoreDTO, error) {
	if err := c.requirePlatformSession(); err != nil {
		return RestaurantStoreDTO{}, err
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return RestaurantStoreDTO{}, fmt.Errorf("缺少餐厅 ID")
	}
	var out RestaurantStoreDTO
	err := c.request(ctx, http.MethodPost, restaurantStoresPath(tenantID, ""), in, "", &out)
	return out, err
}

// UpdateRestaurantStore 向云端发起更新餐厅门店的请求。
func (c *CloudClient) UpdateRestaurantStore(ctx context.Context, tenantID, storeID string, in CreateRestaurantStoreInput) (RestaurantStoreDTO, error) {
	if err := c.requirePlatformSession(); err != nil {
		return RestaurantStoreDTO{}, err
	}
	tenantID, storeID = strings.TrimSpace(tenantID), strings.TrimSpace(storeID)
	if tenantID == "" || storeID == "" {
		return RestaurantStoreDTO{}, fmt.Errorf("缺少餐厅或门店 ID")
	}
	var out RestaurantStoreDTO
	err := c.request(ctx, http.MethodPut, restaurantStoresPath(tenantID, storeID), in, "", &out)
	return out, err
}

// SetRestaurantStoreStatus 向云端发起设置餐厅门店启用状态的请求。
func (c *CloudClient) SetRestaurantStoreStatus(ctx context.Context, tenantID, storeID string, status uint) (RestaurantStoreDTO, error) {
	if err := c.requirePlatformSession(); err != nil {
		return RestaurantStoreDTO{}, err
	}
	tenantID, storeID = strings.TrimSpace(tenantID), strings.TrimSpace(storeID)
	if tenantID == "" || storeID == "" {
		return RestaurantStoreDTO{}, fmt.Errorf("缺少餐厅或门店 ID")
	}
	var out RestaurantStoreDTO
	err := c.request(ctx, http.MethodPut, restaurantStoresPath(tenantID, storeID)+"/status", map[string]uint{"status": status}, "", &out)
	return out, err
}
