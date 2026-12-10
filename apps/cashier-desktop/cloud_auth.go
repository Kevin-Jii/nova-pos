package main

// 云端客户端·账号与会话：登录、租户/门店选择、当前身份与收银台引导数据（自 cloud_client.go 拆分）。

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type LoginInput struct {
	Username string `json:"username"`
	Password string `json:"password"`
	DeviceID string `json:"deviceId,omitempty"`
}

type UserDTO struct {
	ID          string `json:"id"`
	TenantID    string `json:"tenantId"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
}

type StoreDTO struct {
	StoreID string `json:"storeId"`
	Code    string `json:"code"`
	Name    string `json:"name"`
}

type TokenPairDTO struct {
	AccessToken  string    `json:"accessToken"`
	RefreshToken string    `json:"refreshToken"`
	AccessExpiry time.Time `json:"accessExpiry"`
}

type SessionDTO struct {
	User          UserDTO `json:"user"`
	StoreID       string  `json:"storeId,omitempty"`
	TenantID      string  `json:"tenantId,omitempty"`
	Kind          string  `json:"kind,omitempty"`
	Authenticated bool    `json:"authenticated"`
}

type TenantDTO struct {
	ID     string `json:"id"`
	Code   string `json:"code"`
	Name   string `json:"name"`
	Status uint   `json:"status"`
}

type TenantPageDTO struct {
	Items    []TenantDTO `json:"items"`
	Page     int         `json:"page"`
	PageSize int         `json:"pageSize"`
	Total    int         `json:"total"`
}

type ListTenantsInput struct {
	Keyword  string `json:"keyword"`
	Status   uint   `json:"status"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
}

type MeDTO struct {
	TenantID    string `json:"tenantId"`
	UserID      string `json:"userId"`
	StoreID     string `json:"storeId,omitempty"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	DataScope   string `json:"dataScope"`
}

type PermissionsDTO struct {
	Permissions []string `json:"permissions"`
}

type CashierDataDTO struct {
	Me           MeDTO              `json:"me"`
	Permissions  []string           `json:"permissions"`
	Menu         MenuPublicationDTO `json:"menu"`
	CashDrawers  []CashDrawerDTO    `json:"cashDrawers"`
	CurrentShift *ShiftDTO          `json:"currentShift,omitempty"`
}

// Login 先尝试租户登录，失败且为未授权时再回退到平台登录。
func (c *CloudClient) Login(ctx context.Context, in LoginInput) (SessionDTO, error) {
	c.ClearSession()
	var tenantResult struct {
		User   UserDTO      `json:"user"`
		Tokens TokenPairDTO `json:"tokens"`
	}
	err := c.request(ctx, http.MethodPost, apiBasePath+"/auth/login", in, "", &tenantResult)
	if err == nil {
		c.setTokens(tenantResult.Tokens.AccessToken, tenantResult.Tokens.RefreshToken, tenantResult.Tokens.AccessExpiry)
		c.mu.Lock()
		c.user = tenantResult.User
		c.kind = sessionKindTenant
		c.mu.Unlock()
		return SessionDTO{User: tenantResult.User, Kind: string(sessionKindTenant), Authenticated: true}, nil
	}
	if !isUnauthorizedAPIError(err) {
		return SessionDTO{}, err
	}
	var platformResult struct {
		Admin  UserDTO      `json:"admin"`
		Tokens TokenPairDTO `json:"tokens"`
	}
	if platformErr := c.request(ctx, http.MethodPost, apiBasePath+"/platform/auth/login", in, "", &platformResult); platformErr != nil {
		return SessionDTO{}, err
	}
	c.setTokens(platformResult.Tokens.AccessToken, platformResult.Tokens.RefreshToken, platformResult.Tokens.AccessExpiry)
	c.mu.Lock()
	c.user = platformResult.Admin
	c.kind = sessionKindPlatform
	c.tenantID = ""
	c.mu.Unlock()
	c.bindSolePlatformTenant(ctx)
	return SessionDTO{
		User:          platformResult.Admin,
		Kind:          string(sessionKindPlatform),
		TenantID:      c.selectedTenantID(),
		Authenticated: true,
	}, nil
}

// bindSolePlatformTenant 平台登录后如果只有一个可选租户，则自动绑定该租户。
func (c *CloudClient) bindSolePlatformTenant(ctx context.Context) {
	page, err := c.ListTenants(ctx, ListTenantsInput{Status: 1, Page: 1, PageSize: 100})
	if err != nil {
		return
	}
	items := make([]TenantDTO, 0, len(page.Items))
	for _, item := range page.Items {
		if item.Status == 1 {
			items = append(items, item)
		}
	}
	if len(items) != 1 {
		return
	}
	_, _ = c.SelectTenant(ctx, items[0].ID)
}

// GetMe 向云端发起查询当前登录用户资料的请求。
func (c *CloudClient) GetMe(ctx context.Context) (MeDTO, error) {
	if c.currentKind() == sessionKindPlatform {
		var admin struct {
			ID          string `json:"id"`
			Username    string `json:"username"`
			DisplayName string `json:"displayName"`
		}
		if err := c.request(ctx, http.MethodGet, apiBasePath+"/platform/me", nil, "", &admin); err != nil {
			return MeDTO{}, err
		}
		return MeDTO{
			UserID:      admin.ID,
			Username:    admin.Username,
			DisplayName: admin.DisplayName,
			DataScope:   "platform",
			TenantID:    c.selectedTenantID(),
		}, nil
	}
	var result MeDTO
	if err := c.request(ctx, http.MethodGet, apiBasePath+"/me", nil, "", &result); err != nil {
		return MeDTO{}, err
	}
	return result, nil
}

// GetPermissions 向云端发起查询当前用户权限的请求。
func (c *CloudClient) GetPermissions(ctx context.Context) ([]string, error) {
	if c.currentKind() == sessionKindPlatform {
		grants := make([]string, len(platformAdminPermissions))
		copy(grants, platformAdminPermissions)
		return grants, nil
	}
	var result PermissionsDTO
	if err := c.request(ctx, http.MethodGet, apiBasePath+"/me/permissions", nil, "", &result); err != nil {
		return nil, err
	}
	if result.Permissions == nil {
		result.Permissions = []string{}
	}
	return result.Permissions, nil
}

// GetMyMenus 向云端发起查询当前用户可见菜单的请求。
func (c *CloudClient) GetMyMenus(ctx context.Context) ([]AuthMenuNode, error) {
	path := apiBasePath + "/me/menus"
	if c.currentKind() == sessionKindPlatform {
		path = apiBasePath + "/platform/me/menus"
	}
	var result myMenusDTO
	if err := c.request(ctx, http.MethodGet, path, nil, "", &result); err != nil {
		return nil, err
	}
	if result.Menus == nil {
		return []AuthMenuNode{}, nil
	}
	return result.Menus, nil
}

// ListStores 向云端发起列出当前账号可访问的门店的请求。
func (c *CloudClient) ListStores(ctx context.Context) ([]StoreDTO, error) {
	if c.currentKind() == sessionKindPlatform {
		return []StoreDTO{}, nil
	}
	var result struct {
		Stores []StoreDTO `json:"stores"`
	}
	if err := c.request(ctx, http.MethodGet, apiBasePath+"/me/stores", nil, "", &result); err != nil {
		return nil, err
	}
	if result.Stores == nil {
		result.Stores = []StoreDTO{}
	}
	return result.Stores, nil
}

// GetMyCurrentShift 向云端发起查询当前用户的开放班次的请求。
func (c *CloudClient) GetMyCurrentShift(ctx context.Context) (ShiftDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return ShiftDTO{}, err
	}
	var current ShiftDTO
	if err := c.request(ctx, http.MethodGet, apiBasePath+"/me/shifts/current", nil, "", &current); err != nil {
		if isNotFoundAPIError(err) {
			return ShiftDTO{}, nil
		}
		return ShiftDTO{}, err
	}
	return current, nil
}

// SelectStore 向云端发起选择当前工作门店的请求。
func (c *CloudClient) SelectStore(ctx context.Context, storeID string) (SessionDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return SessionDTO{}, err
	}
	var result struct {
		AccessToken string `json:"accessToken"`
		StoreID     string `json:"storeId"`
	}
	if err := c.request(ctx, http.MethodPost, apiBasePath+"/auth/select-store", map[string]string{"storeId": storeID}, "", &result); err != nil {
		return SessionDTO{}, err
	}
	c.mu.Lock()
	c.accessToken = result.AccessToken
	c.storeID = result.StoreID
	c.accessExpiry = time.Time{} // 选店接口不返回过期时间，清空后由 401 被动刷新兜底
	c.mu.Unlock()
	c.persistSession()
	session := c.GetSession()
	session.StoreID = result.StoreID
	session.Authenticated = true
	return session, nil
}

// GetSession 向云端发起返回当前本地会话信息的请求。
func (c *CloudClient) GetSession() SessionDTO {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return SessionDTO{
		User:          c.user,
		StoreID:       c.storeID,
		TenantID:      c.tenantID,
		Kind:          string(c.kind),
		Authenticated: c.accessToken != "",
	}
}

// Logout 向云端发起退出登录并撤销云端会话的请求。
func (c *CloudClient) Logout(ctx context.Context) error {
	path := apiBasePath + "/auth/logout"
	if c.currentKind() == sessionKindPlatform {
		path = apiBasePath + "/platform/auth/logout"
	}
	defer c.ClearSession()
	if c.token() != "" {
		if err := c.request(ctx, http.MethodPost, path, struct{}{}, "", nil); err != nil {
			return err
		}
	}
	return nil
}

// ListTenants 向云端发起列出平台可管理的租户的请求。
func (c *CloudClient) ListTenants(ctx context.Context, in ListTenantsInput) (TenantPageDTO, error) {
	if c.currentKind() != sessionKindPlatform {
		return TenantPageDTO{}, fmt.Errorf("只有平台管理员可以查看租户列表")
	}
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.PageSize <= 0 {
		in.PageSize = 100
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
	var out TenantPageDTO
	err := c.request(ctx, http.MethodGet, apiBasePath+"/platform/tenants?"+query.Encode(), nil, "", &out)
	if out.Items == nil {
		out.Items = []TenantDTO{}
	}
	return out, err
}

// SelectTenant 向云端发起选择当前要管理的租户的请求。
func (c *CloudClient) SelectTenant(ctx context.Context, tenantID string) (SessionDTO, error) {
	if c.currentKind() != sessionKindPlatform {
		return SessionDTO{}, fmt.Errorf("只有平台管理员可以选择租户")
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		c.mu.Lock()
		c.tenantID = ""
		c.mu.Unlock()
		c.persistSession()
		return c.GetSession(), nil
	}
	var tenant TenantDTO
	if err := c.request(ctx, http.MethodGet, apiBasePath+"/platform/tenants/"+url.PathEscape(tenantID), nil, "", &tenant); err != nil {
		return SessionDTO{}, err
	}
	if tenant.Status != 1 {
		return SessionDTO{}, fmt.Errorf("该餐厅已停用")
	}
	c.mu.Lock()
	c.tenantID = tenant.ID
	c.mu.Unlock()
	c.persistSession()
	return c.GetSession(), nil
}

// LoadCashierData 加载收银台所需的已发布菜单、桌台和当前班次等数据。
// LoadCashierData 加载收银工作台数据；断网时回退本机快照（菜单/班次/权限），
// 让收银台重启后仍能进入营业现场。联网成功即刷新快照。
func (c *CloudClient) LoadCashierData(ctx context.Context) (CashierDataDTO, error) {
	out, err := c.loadCashierDataOnline(ctx)
	if err == nil {
		c.mu.RLock()
		store := c.storeID
		c.mu.RUnlock()
		c.persistSnapshot("cashier-data.json", store, out)
		return out, nil
	}
	if isNetworkError(err) {
		c.mu.RLock()
		store := c.storeID
		c.mu.RUnlock()
		var cached CashierDataDTO
		if store != "" && c.loadSnapshot("cashier-data.json", store, &cached) {
			return cached, nil
		}
	}
	return out, err
}

func (c *CloudClient) loadCashierDataOnline(ctx context.Context) (CashierDataDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return CashierDataDTO{}, err
	}
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return CashierDataDTO{}, fmt.Errorf("请先选择门店")
	}
	var out CashierDataDTO
	var err error
	if out.Me, err = c.GetMe(ctx); err != nil {
		return out, err
	}
	var permissions PermissionsDTO
	if err := c.request(ctx, http.MethodGet, apiBasePath+"/me/permissions", nil, "", &permissions); err != nil {
		return out, err
	}
	out.Permissions = permissions.Permissions
	permissionSet := make(map[string]bool, len(out.Permissions))
	for _, permission := range out.Permissions {
		permissionSet[permission] = true
	}
	var missing []string
	for _, required := range []string{"catalog.read", "shift.read"} {
		if !permissionSet[required] {
			missing = append(missing, required)
		}
	}
	if len(missing) > 0 {
		return out, fmt.Errorf("收银工作台缺少以下权限：%s", strings.Join(missing, ", "))
	}
	if err := c.request(ctx, http.MethodGet, apiBasePath+"/stores/"+url.PathEscape(store)+"/menu/published/latest", nil, "", &out.Menu); err != nil {
		if !isNotFoundAPIError(err) {
			return out, err
		}
		out.Menu = MenuPublicationDTO{StoreID: store}
	}
	var drawers struct {
		Items []CashDrawerDTO `json:"items"`
	}
	if err := c.request(ctx, http.MethodGet, apiBasePath+"/stores/"+url.PathEscape(store)+"/cash-drawers", nil, "", &drawers); err != nil {
		return out, err
	}
	if drawers.Items == nil {
		drawers.Items = []CashDrawerDTO{}
	}
	out.CashDrawers = drawers.Items
	var current ShiftDTO
	if err := c.request(ctx, http.MethodGet, apiBasePath+"/stores/"+url.PathEscape(store)+"/shifts/current", nil, "", &current); err != nil {
		if !isNotFoundAPIError(err) {
			return out, err
		}
	} else if current.ID != "" && current.Status == "open" {
		out.CurrentShift = &current
	}
	return out, nil
}
