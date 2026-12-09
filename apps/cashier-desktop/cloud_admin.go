package main

// 云端客户端·后台管理：部门、字典、用户与角色（自 cloud_client.go 拆分）。

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// adminUsersPath 返回用户管理接口路径，平台会话下会落到所选租户。
func (c *CloudClient) adminUsersPath(userID string) (string, error) {
	if c.currentKind() == sessionKindPlatform {
		tenantID, err := c.requirePlatformTenant()
		if err != nil {
			return "", err
		}
		path := apiBasePath + "/platform/tenants/" + url.PathEscape(tenantID) + "/users"
		if userID != "" {
			path += "/" + url.PathEscape(userID)
		}
		return path, nil
	}
	path := apiBasePath + "/admin/users"
	if userID != "" {
		path += "/" + url.PathEscape(userID)
	}
	return path, nil
}

// adminRolesPath 返回角色管理接口路径，平台会话下会落到所选租户。
func (c *CloudClient) adminRolesPath(roleID, suffix string) (string, error) {
	if c.currentKind() == sessionKindPlatform {
		tenantID, err := c.requirePlatformTenant()
		if err != nil {
			return "", err
		}
		path := apiBasePath + "/platform/tenants/" + url.PathEscape(tenantID) + "/roles"
		if roleID != "" {
			path += "/" + url.PathEscape(roleID)
		}
		if suffix != "" {
			path += "/" + suffix
		}
		return path, nil
	}
	path := apiBasePath + "/admin/roles"
	if roleID != "" {
		path += "/" + url.PathEscape(roleID)
	}
	if suffix != "" {
		path += "/" + suffix
	}
	return path, nil
}

// adminDepartmentsPath 返回部门管理接口路径，平台会话下会落到所选租户。
func (c *CloudClient) adminDepartmentsPath(departmentID, suffix string) (string, error) {
	if c.currentKind() == sessionKindPlatform {
		tenantID, err := c.requirePlatformTenant()
		if err != nil {
			return "", err
		}
		path := apiBasePath + "/platform/tenants/" + url.PathEscape(tenantID) + "/departments"
		if departmentID != "" {
			path += "/" + url.PathEscape(departmentID)
		}
		if suffix != "" {
			path += "/" + suffix
		}
		return path, nil
	}
	path := apiBasePath + "/admin/departments"
	if departmentID != "" {
		path += "/" + url.PathEscape(departmentID)
	}
	if suffix != "" {
		path += "/" + suffix
	}
	return path, nil
}

// adminDictionaryTypesPath 返回字典类型管理接口路径，平台会话下会落到所选租户。
func (c *CloudClient) adminDictionaryTypesPath(typeID, suffix string) (string, error) {
	if c.currentKind() == sessionKindPlatform {
		tenantID, err := c.requirePlatformTenant()
		if err != nil {
			return "", err
		}
		path := apiBasePath + "/platform/tenants/" + url.PathEscape(tenantID) + "/dictionary-types"
		if typeID != "" {
			path += "/" + url.PathEscape(typeID)
		}
		if suffix != "" {
			path += "/" + suffix
		}
		return path, nil
	}
	path := apiBasePath + "/admin/dictionary-types"
	if typeID != "" {
		path += "/" + url.PathEscape(typeID)
	}
	if suffix != "" {
		path += "/" + suffix
	}
	return path, nil
}

// adminDictionaryItemsPath 返回字典项管理接口路径，平台会话下会落到所选租户。
func (c *CloudClient) adminDictionaryItemsPath(itemID, suffix string) (string, error) {
	if c.currentKind() == sessionKindPlatform {
		tenantID, err := c.requirePlatformTenant()
		if err != nil {
			return "", err
		}
		path := apiBasePath + "/platform/tenants/" + url.PathEscape(tenantID) + "/dictionary-items"
		if itemID != "" {
			path += "/" + url.PathEscape(itemID)
		}
		if suffix != "" {
			path += "/" + suffix
		}
		return path, nil
	}
	path := apiBasePath + "/admin/dictionary-items"
	if itemID != "" {
		path += "/" + url.PathEscape(itemID)
	}
	if suffix != "" {
		path += "/" + suffix
	}
	return path, nil
}

// dictionariesLookupPath 返回字典查询接口路径，平台会话下会落到所选租户。
func (c *CloudClient) dictionariesLookupPath(suffix string) (string, error) {
	if c.currentKind() == sessionKindPlatform {
		tenantID, err := c.requirePlatformTenant()
		if err != nil {
			return "", err
		}
		path := apiBasePath + "/platform/tenants/" + url.PathEscape(tenantID) + "/dictionaries"
		if suffix != "" {
			path += "/" + suffix
		}
		return path, nil
	}
	path := apiBasePath + "/dictionaries"
	if suffix != "" {
		path += "/" + suffix
	}
	return path, nil
}

// adminPermissionTreePath 返回权限树接口路径，平台会话下会落到所选租户。
func (c *CloudClient) adminPermissionTreePath() (string, error) {
	if c.currentKind() == sessionKindPlatform {
		tenantID, err := c.requirePlatformTenant()
		if err != nil {
			return "", err
		}
		return apiBasePath + "/platform/tenants/" + url.PathEscape(tenantID) + "/role-options/permissions", nil
	}
	return apiBasePath + "/admin/role-options/permissions", nil
}

type AdminRoleDTO struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	DataScope string `json:"dataScope"`
	BuiltIn   bool   `json:"builtIn"`
	Status    uint   `json:"status"`
}

type AdminStoreDTO struct {
	ID     string `json:"id"`
	Code   string `json:"code"`
	Name   string `json:"name"`
	Status uint   `json:"status"`
}

type AdminUserDTO struct {
	ID             string          `json:"id"`
	Username       string          `json:"username"`
	DisplayName    string          `json:"displayName"`
	Phone          string          `json:"phone,omitempty"`
	Status         uint            `json:"status"`
	DepartmentID   string          `json:"departmentId,omitempty"`
	DepartmentName string          `json:"departmentName,omitempty"`
	Roles          []AdminRoleDTO  `json:"roles"`
	Stores         []AdminStoreDTO `json:"stores"`
	LastLoginAt    *time.Time      `json:"lastLoginAt,omitempty"`
	CreatedAt      time.Time       `json:"createdAt"`
	UpdatedAt      time.Time       `json:"updatedAt"`
}

type AdminUserPageDTO struct {
	Items    []AdminUserDTO `json:"items"`
	Page     int            `json:"page"`
	PageSize int            `json:"pageSize"`
	Total    int            `json:"total"`
}

type ListAdminUsersInput struct {
	Keyword  string `json:"keyword"`
	Status   uint   `json:"status"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
}

type CreateAdminUserInput struct {
	Username     string   `json:"username"`
	DisplayName  string   `json:"displayName"`
	Phone        string   `json:"phone"`
	Password     string   `json:"password"`
	RoleIDs      []string `json:"roleIds"`
	StoreIDs     []string `json:"storeIds"`
	DepartmentID string   `json:"departmentId"`
}

type UpdateAdminUserInput struct {
	DisplayName  string `json:"displayName"`
	Phone        string `json:"phone"`
	DepartmentID string `json:"departmentId"`
}

type AdminDepartmentDTO struct {
	ID        string               `json:"id"`
	ParentID  string               `json:"parentId,omitempty"`
	Code      string               `json:"code"`
	Name      string               `json:"name"`
	SortOrder int                  `json:"sortOrder"`
	Status    uint                 `json:"status"`
	Remark    string               `json:"remark,omitempty"`
	Children  []AdminDepartmentDTO `json:"children"`
	CreatedAt time.Time            `json:"createdAt"`
	UpdatedAt time.Time            `json:"updatedAt"`
}

type AdminDepartmentListDTO struct {
	Items []AdminDepartmentDTO `json:"items"`
}

type CreateAdminDepartmentInput struct {
	Name      string `json:"name"`
	ParentID  string `json:"parentId"`
	SortOrder int    `json:"sortOrder"`
	Remark    string `json:"remark"`
}

type UpdateAdminDepartmentInput struct {
	Name      string `json:"name"`
	ParentID  string `json:"parentId"`
	SortOrder int    `json:"sortOrder"`
	Remark    string `json:"remark"`
}

// ListAdminDepartments 向云端发起列出管理部门的请求。
func (c *CloudClient) ListAdminDepartments(ctx context.Context) (AdminDepartmentListDTO, error) {
	path, err := c.adminDepartmentsPath("", "")
	if err != nil {
		return AdminDepartmentListDTO{}, err
	}
	var out AdminDepartmentListDTO
	err = c.request(ctx, http.MethodGet, path, nil, "", &out)
	if out.Items == nil {
		out.Items = []AdminDepartmentDTO{}
	}
	return out, err
}

// GetAdminDepartment 向云端发起查询部门详情的请求。
func (c *CloudClient) GetAdminDepartment(ctx context.Context, departmentID string) (AdminDepartmentDTO, error) {
	path, err := c.adminDepartmentsPath(departmentID, "")
	if err != nil {
		return AdminDepartmentDTO{}, err
	}
	var out AdminDepartmentDTO
	err = c.request(ctx, http.MethodGet, path, nil, "", &out)
	if out.Children == nil {
		out.Children = []AdminDepartmentDTO{}
	}
	return out, err
}

// CreateAdminDepartment 向云端发起创建部门的请求。
func (c *CloudClient) CreateAdminDepartment(ctx context.Context, in CreateAdminDepartmentInput) (AdminDepartmentDTO, error) {
	path, err := c.adminDepartmentsPath("", "")
	if err != nil {
		return AdminDepartmentDTO{}, err
	}
	var out AdminDepartmentDTO
	err = c.request(ctx, http.MethodPost, path, in, "", &out)
	return out, err
}

// UpdateAdminDepartment 向云端发起更新部门的请求。
func (c *CloudClient) UpdateAdminDepartment(ctx context.Context, departmentID string, in UpdateAdminDepartmentInput) (AdminDepartmentDTO, error) {
	path, err := c.adminDepartmentsPath(departmentID, "")
	if err != nil {
		return AdminDepartmentDTO{}, err
	}
	var out AdminDepartmentDTO
	err = c.request(ctx, http.MethodPut, path, in, "", &out)
	return out, err
}

// SetAdminDepartmentStatus 向云端发起设置部门启用状态的请求。
func (c *CloudClient) SetAdminDepartmentStatus(ctx context.Context, departmentID string, status uint) (AdminDepartmentDTO, error) {
	path, err := c.adminDepartmentsPath(departmentID, "status")
	if err != nil {
		return AdminDepartmentDTO{}, err
	}
	var out AdminDepartmentDTO
	err = c.request(ctx, http.MethodPut, path, map[string]uint{"status": status}, "", &out)
	return out, err
}

// DeleteAdminDepartment 向云端发起删除部门的请求。
func (c *CloudClient) DeleteAdminDepartment(ctx context.Context, departmentID string) error {
	path, err := c.adminDepartmentsPath(departmentID, "")
	if err != nil {
		return err
	}
	return c.request(ctx, http.MethodDelete, path, nil, "", nil)
}

type AdminDictionaryTypeDTO struct {
	ID        string    `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	SortOrder int       `json:"sortOrder"`
	Status    uint      `json:"status"`
	Remark    string    `json:"remark,omitempty"`
	ItemCount int       `json:"itemCount"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type AdminDictionaryTypePageDTO struct {
	Items    []AdminDictionaryTypeDTO `json:"items"`
	Page     int                      `json:"page"`
	PageSize int                      `json:"pageSize"`
	Total    int                      `json:"total"`
}

type ListAdminDictionaryTypesInput struct {
	Keyword  string `json:"keyword"`
	Status   uint   `json:"status"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
}

type CreateAdminDictionaryTypeInput struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
	Remark    string `json:"remark"`
}

type UpdateAdminDictionaryTypeInput struct {
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
	Remark    string `json:"remark"`
}

type AdminDictionaryItemDTO struct {
	ID        string    `json:"id"`
	TypeID    string    `json:"typeId"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Value     string    `json:"value,omitempty"`
	SortOrder int       `json:"sortOrder"`
	Status    uint      `json:"status"`
	Remark    string    `json:"remark,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type AdminDictionaryItemPageDTO struct {
	Items    []AdminDictionaryItemDTO `json:"items"`
	Page     int                      `json:"page"`
	PageSize int                      `json:"pageSize"`
	Total    int                      `json:"total"`
}

type ListAdminDictionaryItemsInput struct {
	Keyword  string `json:"keyword"`
	Status   uint   `json:"status"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
}

type CreateAdminDictionaryItemInput struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	Value     string `json:"value"`
	SortOrder int    `json:"sortOrder"`
	Remark    string `json:"remark"`
}

type UpdateAdminDictionaryItemInput struct {
	Name      string `json:"name"`
	Value     string `json:"value"`
	SortOrder int    `json:"sortOrder"`
	Remark    string `json:"remark"`
}

type DictionaryLookupDTO struct {
	Type  AdminDictionaryTypeDTO   `json:"type"`
	Items []AdminDictionaryItemDTO `json:"items"`
}

type DictionaryLookupMapDTO struct {
	Items map[string]DictionaryLookupDTO `json:"items"`
}

// ListAdminDictionaryTypes 向云端发起分页查询字典类型的请求。
func (c *CloudClient) ListAdminDictionaryTypes(ctx context.Context, in ListAdminDictionaryTypesInput) (AdminDictionaryTypePageDTO, error) {
	path, err := c.adminDictionaryTypesPath("", "")
	if err != nil {
		return AdminDictionaryTypePageDTO{}, err
	}
	query := url.Values{}
	query.Set("page", fmt.Sprint(in.Page))
	query.Set("pageSize", fmt.Sprint(in.PageSize))
	if strings.TrimSpace(in.Keyword) != "" {
		query.Set("keyword", strings.TrimSpace(in.Keyword))
	}
	if in.Status != 0 {
		query.Set("status", fmt.Sprint(in.Status))
	}
	var out AdminDictionaryTypePageDTO
	err = c.request(ctx, http.MethodGet, path+"?"+query.Encode(), nil, "", &out)
	if out.Items == nil {
		out.Items = []AdminDictionaryTypeDTO{}
	}
	return out, err
}

// GetAdminDictionaryType 向云端发起查询字典类型详情的请求。
func (c *CloudClient) GetAdminDictionaryType(ctx context.Context, typeID string) (AdminDictionaryTypeDTO, error) {
	path, err := c.adminDictionaryTypesPath(typeID, "")
	if err != nil {
		return AdminDictionaryTypeDTO{}, err
	}
	var out AdminDictionaryTypeDTO
	err = c.request(ctx, http.MethodGet, path, nil, "", &out)
	return out, err
}

// CreateAdminDictionaryType 向云端发起创建字典类型的请求。
func (c *CloudClient) CreateAdminDictionaryType(ctx context.Context, in CreateAdminDictionaryTypeInput) (AdminDictionaryTypeDTO, error) {
	path, err := c.adminDictionaryTypesPath("", "")
	if err != nil {
		return AdminDictionaryTypeDTO{}, err
	}
	var out AdminDictionaryTypeDTO
	err = c.request(ctx, http.MethodPost, path, in, "", &out)
	return out, err
}

// UpdateAdminDictionaryType 向云端发起更新字典类型的请求。
func (c *CloudClient) UpdateAdminDictionaryType(ctx context.Context, typeID string, in UpdateAdminDictionaryTypeInput) (AdminDictionaryTypeDTO, error) {
	path, err := c.adminDictionaryTypesPath(typeID, "")
	if err != nil {
		return AdminDictionaryTypeDTO{}, err
	}
	var out AdminDictionaryTypeDTO
	err = c.request(ctx, http.MethodPut, path, in, "", &out)
	return out, err
}

// SetAdminDictionaryTypeStatus 向云端发起设置字典类型启用状态的请求。
func (c *CloudClient) SetAdminDictionaryTypeStatus(ctx context.Context, typeID string, status uint) (AdminDictionaryTypeDTO, error) {
	path, err := c.adminDictionaryTypesPath(typeID, "status")
	if err != nil {
		return AdminDictionaryTypeDTO{}, err
	}
	var out AdminDictionaryTypeDTO
	err = c.request(ctx, http.MethodPut, path, map[string]uint{"status": status}, "", &out)
	return out, err
}

// DeleteAdminDictionaryType 向云端发起删除字典类型的请求。
func (c *CloudClient) DeleteAdminDictionaryType(ctx context.Context, typeID string) error {
	path, err := c.adminDictionaryTypesPath(typeID, "")
	if err != nil {
		return err
	}
	return c.request(ctx, http.MethodDelete, path, nil, "", nil)
}

// ListAdminDictionaryItems 向云端发起分页查询指定类型下字典项的请求。
func (c *CloudClient) ListAdminDictionaryItems(ctx context.Context, typeID string, in ListAdminDictionaryItemsInput) (AdminDictionaryItemPageDTO, error) {
	path, err := c.adminDictionaryTypesPath(typeID, "items")
	if err != nil {
		return AdminDictionaryItemPageDTO{}, err
	}
	query := url.Values{}
	query.Set("page", fmt.Sprint(in.Page))
	query.Set("pageSize", fmt.Sprint(in.PageSize))
	if strings.TrimSpace(in.Keyword) != "" {
		query.Set("keyword", strings.TrimSpace(in.Keyword))
	}
	if in.Status != 0 {
		query.Set("status", fmt.Sprint(in.Status))
	}
	var out AdminDictionaryItemPageDTO
	err = c.request(ctx, http.MethodGet, path+"?"+query.Encode(), nil, "", &out)
	if out.Items == nil {
		out.Items = []AdminDictionaryItemDTO{}
	}
	return out, err
}

// GetAdminDictionaryItem 向云端发起查询字典项详情的请求。
func (c *CloudClient) GetAdminDictionaryItem(ctx context.Context, itemID string) (AdminDictionaryItemDTO, error) {
	path, err := c.adminDictionaryItemsPath(itemID, "")
	if err != nil {
		return AdminDictionaryItemDTO{}, err
	}
	var out AdminDictionaryItemDTO
	err = c.request(ctx, http.MethodGet, path, nil, "", &out)
	return out, err
}

// CreateAdminDictionaryItem 向云端发起在指定类型下创建字典项的请求。
func (c *CloudClient) CreateAdminDictionaryItem(ctx context.Context, typeID string, in CreateAdminDictionaryItemInput) (AdminDictionaryItemDTO, error) {
	path, err := c.adminDictionaryTypesPath(typeID, "items")
	if err != nil {
		return AdminDictionaryItemDTO{}, err
	}
	var out AdminDictionaryItemDTO
	err = c.request(ctx, http.MethodPost, path, in, "", &out)
	return out, err
}

// UpdateAdminDictionaryItem 向云端发起更新字典项的请求。
func (c *CloudClient) UpdateAdminDictionaryItem(ctx context.Context, itemID string, in UpdateAdminDictionaryItemInput) (AdminDictionaryItemDTO, error) {
	path, err := c.adminDictionaryItemsPath(itemID, "")
	if err != nil {
		return AdminDictionaryItemDTO{}, err
	}
	var out AdminDictionaryItemDTO
	err = c.request(ctx, http.MethodPut, path, in, "", &out)
	return out, err
}

// SetAdminDictionaryItemStatus 向云端发起设置字典项启用状态的请求。
func (c *CloudClient) SetAdminDictionaryItemStatus(ctx context.Context, itemID string, status uint) (AdminDictionaryItemDTO, error) {
	path, err := c.adminDictionaryItemsPath(itemID, "status")
	if err != nil {
		return AdminDictionaryItemDTO{}, err
	}
	var out AdminDictionaryItemDTO
	err = c.request(ctx, http.MethodPut, path, map[string]uint{"status": status}, "", &out)
	return out, err
}

// DeleteAdminDictionaryItem 向云端发起删除字典项的请求。
func (c *CloudClient) DeleteAdminDictionaryItem(ctx context.Context, itemID string) error {
	path, err := c.adminDictionaryItemsPath(itemID, "")
	if err != nil {
		return err
	}
	return c.request(ctx, http.MethodDelete, path, nil, "", nil)
}

// GetDictionary 向云端发起按类型编码查询单个启用字典的请求。
func (c *CloudClient) GetDictionary(ctx context.Context, typeCode string) (DictionaryLookupDTO, error) {
	path, err := c.dictionariesLookupPath(url.PathEscape(strings.TrimSpace(typeCode)))
	if err != nil {
		return DictionaryLookupDTO{}, err
	}
	var out DictionaryLookupDTO
	err = c.request(ctx, http.MethodGet, path, nil, "", &out)
	if out.Items == nil {
		out.Items = []AdminDictionaryItemDTO{}
	}
	return out, err
}

// QueryDictionaries 向云端发起按多个类型编码批量查询启用字典的请求。
func (c *CloudClient) QueryDictionaries(ctx context.Context, codes []string) (DictionaryLookupMapDTO, error) {
	path, err := c.dictionariesLookupPath("query")
	if err != nil {
		return DictionaryLookupMapDTO{}, err
	}
	var out DictionaryLookupMapDTO
	err = c.request(ctx, http.MethodPost, path, map[string][]string{"codes": codes}, "", &out)
	if out.Items == nil {
		out.Items = map[string]DictionaryLookupDTO{}
	}
	return out, err
}

// ListAdminUsers 向云端发起列出用户的请求。
func (c *CloudClient) ListAdminUsers(ctx context.Context, in ListAdminUsersInput) (AdminUserPageDTO, error) {
	base, err := c.adminUsersPath("")
	if err != nil {
		return AdminUserPageDTO{}, err
	}
	query := url.Values{}
	query.Set("page", fmt.Sprint(in.Page))
	query.Set("pageSize", fmt.Sprint(in.PageSize))
	if strings.TrimSpace(in.Keyword) != "" {
		query.Set("keyword", strings.TrimSpace(in.Keyword))
	}
	if in.Status != 0 {
		query.Set("status", fmt.Sprint(in.Status))
	}
	var out AdminUserPageDTO
	err = c.request(ctx, http.MethodGet, base+"?"+query.Encode(), nil, "", &out)
	if out.Items == nil {
		out.Items = []AdminUserDTO{}
	}
	return out, err
}

// GetAdminUser 向云端发起查询用户详情的请求。
func (c *CloudClient) GetAdminUser(ctx context.Context, userID string) (AdminUserDTO, error) {
	path, err := c.adminUsersPath(userID)
	if err != nil {
		return AdminUserDTO{}, err
	}
	var out AdminUserDTO
	err = c.request(ctx, http.MethodGet, path, nil, "", &out)
	return out, err
}

// CreateAdminUser 向云端发起创建用户的请求。
func (c *CloudClient) CreateAdminUser(ctx context.Context, in CreateAdminUserInput) (AdminUserDTO, error) {
	path, err := c.adminUsersPath("")
	if err != nil {
		return AdminUserDTO{}, err
	}
	var out AdminUserDTO
	err = c.request(ctx, http.MethodPost, path, in, "", &out)
	return out, err
}

// UpdateAdminUser 向云端发起更新用户的请求。
func (c *CloudClient) UpdateAdminUser(ctx context.Context, userID string, in UpdateAdminUserInput) (AdminUserDTO, error) {
	path, err := c.adminUsersPath(userID)
	if err != nil {
		return AdminUserDTO{}, err
	}
	var out AdminUserDTO
	err = c.request(ctx, http.MethodPut, path, in, "", &out)
	return out, err
}

// SetAdminUserStatus 向云端发起设置用户启用状态的请求。
func (c *CloudClient) SetAdminUserStatus(ctx context.Context, userID string, status uint) (AdminUserDTO, error) {
	path, err := c.adminUsersPath(userID)
	if err != nil {
		return AdminUserDTO{}, err
	}
	var out AdminUserDTO
	err = c.request(ctx, http.MethodPut, path+"/status", map[string]uint{"status": status}, "", &out)
	return out, err
}

// ResetAdminUserPassword 向云端发起重置用户密码的请求。
func (c *CloudClient) ResetAdminUserPassword(ctx context.Context, userID, password string) error {
	path, err := c.adminUsersPath(userID)
	if err != nil {
		return err
	}
	return c.request(ctx, http.MethodPut, path+"/password", map[string]string{"password": password}, "", nil)
}

// ReplaceAdminUserRoles 向云端发起替换用户角色的请求。
func (c *CloudClient) ReplaceAdminUserRoles(ctx context.Context, userID string, roleIDs []string) (AdminUserDTO, error) {
	path, err := c.adminUsersPath(userID)
	if err != nil {
		return AdminUserDTO{}, err
	}
	var out AdminUserDTO
	err = c.request(ctx, http.MethodPut, path+"/roles", map[string][]string{"roleIds": roleIDs}, "", &out)
	return out, err
}

// ReplaceAdminUserStores 向云端发起替换用户可访问门店的请求。
func (c *CloudClient) ReplaceAdminUserStores(ctx context.Context, userID string, storeIDs []string) (AdminUserDTO, error) {
	path, err := c.adminUsersPath(userID)
	if err != nil {
		return AdminUserDTO{}, err
	}
	var out AdminUserDTO
	err = c.request(ctx, http.MethodPut, path+"/stores", map[string][]string{"storeIds": storeIDs}, "", &out)
	return out, err
}

// ListAdminRoleOptions 向云端发起列出可供分配的角色选项的请求。
func (c *CloudClient) ListAdminRoleOptions(ctx context.Context) ([]AdminRoleDTO, error) {
	path := apiBasePath + "/admin/user-options/roles"
	if c.currentKind() == sessionKindPlatform {
		tenantID, err := c.requirePlatformTenant()
		if err != nil {
			return nil, err
		}
		path = apiBasePath + "/platform/tenants/" + url.PathEscape(tenantID) + "/user-options/roles"
	}
	var out struct {
		Items []AdminRoleDTO `json:"items"`
	}
	err := c.request(ctx, http.MethodGet, path, nil, "", &out)
	if out.Items == nil {
		out.Items = []AdminRoleDTO{}
	}
	return out.Items, err
}

// ListAdminStoreOptions 向云端发起列出可供分配的门店选项的请求。
func (c *CloudClient) ListAdminStoreOptions(ctx context.Context) ([]AdminStoreDTO, error) {
	path := apiBasePath + "/admin/user-options/stores"
	if c.currentKind() == sessionKindPlatform {
		tenantID, err := c.requirePlatformTenant()
		if err != nil {
			return nil, err
		}
		path = apiBasePath + "/platform/tenants/" + url.PathEscape(tenantID) + "/user-options/stores"
	}
	var out struct {
		Items []AdminStoreDTO `json:"items"`
	}
	err := c.request(ctx, http.MethodGet, path, nil, "", &out)
	if out.Items == nil {
		out.Items = []AdminStoreDTO{}
	}
	return out.Items, err
}

type AdminPermissionDTO struct {
	ID          string `json:"id"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Module      string `json:"module"`
	Description string `json:"description"`
}

type AdminMenuDTO struct {
	ID             string `json:"id"`
	ParentID       string `json:"parentId,omitempty"`
	Code           string `json:"code"`
	Name           string `json:"name"`
	Route          string `json:"route,omitempty"`
	Icon           string `json:"icon,omitempty"`
	PermissionCode string `json:"permissionCode,omitempty"`
	Type           string `json:"type"`
	SortOrder      int    `json:"sortOrder"`
	Visible        bool   `json:"visible"`
}

type AdminRoleDetailDTO struct {
	AdminRoleDTO
	Permissions []AdminPermissionDTO `json:"permissions"`
	Menus       []AdminMenuDTO       `json:"menus"`
	MemberCount int                  `json:"memberCount"`
	CreatedAt   time.Time            `json:"createdAt"`
	UpdatedAt   time.Time            `json:"updatedAt"`
}

type AdminRolePageDTO struct {
	Items    []AdminRoleDetailDTO `json:"items"`
	Page     int                  `json:"page"`
	PageSize int                  `json:"pageSize"`
	Total    int                  `json:"total"`
}

type AdminRoleMemberDTO struct {
	ID          string     `json:"id"`
	Username    string     `json:"username"`
	DisplayName string     `json:"displayName"`
	Phone       string     `json:"phone,omitempty"`
	Status      uint       `json:"status"`
	LastLoginAt *time.Time `json:"lastLoginAt,omitempty"`
	CreatedAt   time.Time  `json:"createdAt"`
}

type AdminRoleMemberPageDTO struct {
	Items    []AdminRoleMemberDTO `json:"items"`
	Page     int                  `json:"page"`
	PageSize int                  `json:"pageSize"`
	Total    int                  `json:"total"`
}

type AdminPermissionModuleDTO struct {
	Module      string               `json:"module"`
	Name        string               `json:"name"`
	Permissions []AdminPermissionDTO `json:"permissions"`
}

type AdminPermissionTreeDTO struct {
	Modules []AdminPermissionModuleDTO `json:"modules"`
	Menus   []AdminMenuDTO             `json:"menus"`
}

type ListAdminRolesInput struct {
	Keyword  string `json:"keyword"`
	Status   uint   `json:"status"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
}

type CreateAdminRoleInput struct {
	Code          string   `json:"code"`
	Name          string   `json:"name"`
	DataScope     string   `json:"dataScope"`
	PermissionIDs []string `json:"permissionIds"`
	MenuIDs       []string `json:"menuIds"`
}

type UpdateAdminRoleInput struct {
	Name      string `json:"name"`
	DataScope string `json:"dataScope"`
}

// ListAdminRoles 向云端发起列出角色的请求。
func (c *CloudClient) ListAdminRoles(ctx context.Context, in ListAdminRolesInput) (AdminRolePageDTO, error) {
	path, err := c.adminRolesPath("", "")
	if err != nil {
		return AdminRolePageDTO{}, err
	}
	query := url.Values{}
	query.Set("page", fmt.Sprint(in.Page))
	query.Set("pageSize", fmt.Sprint(in.PageSize))
	if strings.TrimSpace(in.Keyword) != "" {
		query.Set("keyword", strings.TrimSpace(in.Keyword))
	}
	if in.Status != 0 {
		query.Set("status", fmt.Sprint(in.Status))
	}
	var out AdminRolePageDTO
	err = c.request(ctx, http.MethodGet, path+"?"+query.Encode(), nil, "", &out)
	if out.Items == nil {
		out.Items = []AdminRoleDetailDTO{}
	}
	return out, err
}

// GetAdminRole 向云端发起查询角色详情的请求。
func (c *CloudClient) GetAdminRole(ctx context.Context, roleID string) (AdminRoleDetailDTO, error) {
	path, err := c.adminRolesPath(roleID, "")
	if err != nil {
		return AdminRoleDetailDTO{}, err
	}
	var out AdminRoleDetailDTO
	err = c.request(ctx, http.MethodGet, path, nil, "", &out)
	return out, err
}

// CreateAdminRole 向云端发起创建角色的请求。
func (c *CloudClient) CreateAdminRole(ctx context.Context, in CreateAdminRoleInput) (AdminRoleDetailDTO, error) {
	path, err := c.adminRolesPath("", "")
	if err != nil {
		return AdminRoleDetailDTO{}, err
	}
	if in.PermissionIDs == nil {
		in.PermissionIDs = []string{}
	}
	if in.MenuIDs == nil {
		in.MenuIDs = []string{}
	}
	var out AdminRoleDetailDTO
	err = c.request(ctx, http.MethodPost, path, in, "", &out)
	return out, err
}

// UpdateAdminRole 向云端发起更新角色的请求。
func (c *CloudClient) UpdateAdminRole(ctx context.Context, roleID string, in UpdateAdminRoleInput) (AdminRoleDetailDTO, error) {
	path, err := c.adminRolesPath(roleID, "")
	if err != nil {
		return AdminRoleDetailDTO{}, err
	}
	var out AdminRoleDetailDTO
	err = c.request(ctx, http.MethodPut, path, in, "", &out)
	return out, err
}

// SetAdminRoleStatus 向云端发起设置角色启用状态的请求。
func (c *CloudClient) SetAdminRoleStatus(ctx context.Context, roleID string, status uint) (AdminRoleDetailDTO, error) {
	path, err := c.adminRolesPath(roleID, "status")
	if err != nil {
		return AdminRoleDetailDTO{}, err
	}
	var out AdminRoleDetailDTO
	err = c.request(ctx, http.MethodPut, path, map[string]uint{"status": status}, "", &out)
	return out, err
}

// ReplaceAdminRolePermissions 向云端发起替换角色的权限和菜单的请求。
func (c *CloudClient) ReplaceAdminRolePermissions(ctx context.Context, roleID string, permissionIDs, menuIDs []string) (AdminRoleDetailDTO, error) {
	path, err := c.adminRolesPath(roleID, "permissions")
	if err != nil {
		return AdminRoleDetailDTO{}, err
	}
	if permissionIDs == nil {
		permissionIDs = []string{}
	}
	if menuIDs == nil {
		menuIDs = []string{}
	}
	var out AdminRoleDetailDTO
	err = c.request(ctx, http.MethodPut, path, map[string][]string{"permissionIds": permissionIDs, "menuIds": menuIDs}, "", &out)
	return out, err
}

// ListAdminRoleMembers 向云端发起列出角色成员的请求。
func (c *CloudClient) ListAdminRoleMembers(ctx context.Context, roleID string, keyword string, page, pageSize int) (AdminRoleMemberPageDTO, error) {
	path, err := c.adminRolesPath(roleID, "members")
	if err != nil {
		return AdminRoleMemberPageDTO{}, err
	}
	query := url.Values{}
	query.Set("page", fmt.Sprint(page))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if strings.TrimSpace(keyword) != "" {
		query.Set("keyword", strings.TrimSpace(keyword))
	}
	var out AdminRoleMemberPageDTO
	err = c.request(ctx, http.MethodGet, path+"?"+query.Encode(), nil, "", &out)
	if out.Items == nil {
		out.Items = []AdminRoleMemberDTO{}
	}
	return out, err
}

// ListAdminRoleMemberCandidates 向云端发起列出可加入角色的用户的请求。
func (c *CloudClient) ListAdminRoleMemberCandidates(ctx context.Context, roleID string, keyword string, page, pageSize int) (AdminRoleMemberPageDTO, error) {
	path, err := c.adminRolesPath(roleID, "member-candidates")
	if err != nil {
		return AdminRoleMemberPageDTO{}, err
	}
	query := url.Values{}
	query.Set("page", fmt.Sprint(page))
	query.Set("pageSize", fmt.Sprint(pageSize))
	if strings.TrimSpace(keyword) != "" {
		query.Set("keyword", strings.TrimSpace(keyword))
	}
	var out AdminRoleMemberPageDTO
	err = c.request(ctx, http.MethodGet, path+"?"+query.Encode(), nil, "", &out)
	if out.Items == nil {
		out.Items = []AdminRoleMemberDTO{}
	}
	return out, err
}

// AddAdminRoleMember 向云端发起把用户加入角色的请求。
func (c *CloudClient) AddAdminRoleMember(ctx context.Context, roleID, userID string) (AdminRoleDetailDTO, error) {
	path, err := c.adminRolesPath(roleID, "members")
	if err != nil {
		return AdminRoleDetailDTO{}, err
	}
	var out AdminRoleDetailDTO
	err = c.request(ctx, http.MethodPost, path, map[string]string{"userId": userID}, "", &out)
	return out, err
}

// RemoveAdminRoleMember 向云端发起把用户从角色移除的请求。
func (c *CloudClient) RemoveAdminRoleMember(ctx context.Context, roleID, userID string) (AdminRoleDetailDTO, error) {
	path, err := c.adminRolesPath(roleID, "members/"+url.PathEscape(userID))
	if err != nil {
		return AdminRoleDetailDTO{}, err
	}
	var out AdminRoleDetailDTO
	err = c.request(ctx, http.MethodDelete, path, nil, "", &out)
	return out, err
}

// GetAdminPermissionTree 向云端发起查询权限树的请求。
func (c *CloudClient) GetAdminPermissionTree(ctx context.Context) (AdminPermissionTreeDTO, error) {
	path, err := c.adminPermissionTreePath()
	if err != nil {
		return AdminPermissionTreeDTO{}, err
	}
	var out AdminPermissionTreeDTO
	err = c.request(ctx, http.MethodGet, path, nil, "", &out)
	if out.Modules == nil {
		out.Modules = []AdminPermissionModuleDTO{}
	}
	if out.Menus == nil {
		out.Menus = []AdminMenuDTO{}
	}
	return out, err
}
