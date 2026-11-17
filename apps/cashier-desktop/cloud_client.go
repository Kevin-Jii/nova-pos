package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

const defaultAPIBaseURL = "http://127.0.0.1:8000"

type sessionKind string

const (
	sessionKindNone     sessionKind = ""
	sessionKindTenant   sessionKind = "tenant"
	sessionKindPlatform sessionKind = "platform"
)

var platformAdminPermissions = []string{
	"user.read", "user.create", "user.update", "user.disable",
	"user.password.reset", "user.role.assign", "user.store.assign",
	"role.read", "role.create", "role.update", "role.disable",
	"role.permission.assign", "role.member.assign",
}

type APIError struct {
	Status    int    `json:"status"`
	Code      int    `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"requestId"`
}

func (e *APIError) Error() string {
	if e.RequestID != "" {
		return fmt.Sprintf("云端 API 错误（代码 %d，HTTP %d，请求 %s）：%s", e.Code, e.Status, e.RequestID, e.Message)
	}
	return fmt.Sprintf("云端 API 错误（HTTP %d）：%s", e.Status, e.Message)
}

type apiEnvelope struct {
	Code      *int            `json:"code"`
	Message   string          `json:"message"`
	Data      json.RawMessage `json:"data"`
	RequestID string          `json:"requestId"`
}
type CloudClient struct {
	mu                                          sync.RWMutex
	checkoutMu                                  sync.Mutex
	baseURL, accessToken, refreshToken, storeID string
	tenantID                                    string
	kind                                        sessionKind
	user                                        UserDTO
	pendingCheckout                             *pendingCheckout
	httpClient                                  *http.Client
}

type pendingCheckout struct {
	fingerprint           string
	orderKey, paymentKey  string
	order                 OrderDTO
	confirmationAttempted bool
	confirmed             bool
}

func NewCloudClient() *CloudClient {
	base := strings.TrimRight(os.Getenv("NOVA_API_BASE_URL"), "/")
	if base == "" {
		base = defaultAPIBaseURL
	}
	return &CloudClient{baseURL: base, httpClient: &http.Client{
		Timeout: 20 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}}
}
func (c *CloudClient) Configure(base string) error {
	u, err := url.Parse(strings.TrimSpace(base))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("API 基础地址无效")
	}
	host := u.Hostname()
	ip := net.ParseIP(host)
	isLoopback := strings.EqualFold(host, "localhost") || (ip != nil && ip.IsLoopback())
	if u.Scheme == "http" && !isLoopback {
		return fmt.Errorf("非本机回环地址必须使用 HTTPS 连接 API")
	}
	next := strings.TrimRight(u.String(), "/")
	c.mu.Lock()
	if c.baseURL != next {
		c.accessToken, c.refreshToken, c.storeID, c.tenantID = "", "", "", ""
		c.kind = sessionKindNone
		c.user = UserDTO{}
		c.pendingCheckout = nil
	}
	c.baseURL = next
	c.mu.Unlock()
	return nil
}
func (c *CloudClient) setTokens(access, refresh string) {
	c.mu.Lock()
	c.accessToken = access
	c.refreshToken = refresh
	c.mu.Unlock()
}
func (c *CloudClient) token() string { c.mu.RLock(); defer c.mu.RUnlock(); return c.accessToken }
func (c *CloudClient) ClearSession() {
	c.mu.Lock()
	c.accessToken = ""
	c.refreshToken = ""
	c.storeID = ""
	c.tenantID = ""
	c.kind = sessionKindNone
	c.user = UserDTO{}
	c.pendingCheckout = nil
	c.mu.Unlock()
}

func stripQuery(path string) string {
	if i := strings.Index(path, "?"); i >= 0 {
		return path[:i]
	}
	return path
}

func isPublicAuthPath(path string) bool {
	switch stripQuery(path) {
	case "/api/v1/auth/login", "/api/v1/auth/refresh",
		"/api/v1/platform/auth/login", "/api/v1/platform/auth/refresh":
		return true
	default:
		return false
	}
}

func isPlatformAPIPath(path string) bool {
	return strings.HasPrefix(stripQuery(path), "/api/v1/platform/")
}

func isUnauthorizedAPIError(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Status == http.StatusUnauthorized
}

func isNotFoundAPIError(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && (apiErr.Status == http.StatusNotFound || apiErr.Code == 10004)
}

func (c *CloudClient) currentKind() sessionKind {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.kind
}

func (c *CloudClient) selectedTenantID() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.tenantID
}

func (c *CloudClient) authorizeRequestPath(path string) error {
	if isPublicAuthPath(path) {
		return nil
	}
	kind := c.currentKind()
	platformPath := isPlatformAPIPath(path)
	switch kind {
	case sessionKindPlatform:
		if !platformPath {
			return fmt.Errorf("平台管理员会话不能访问租户接口")
		}
	default:
		if platformPath {
			return fmt.Errorf("租户会话不能访问平台接口")
		}
	}
	return nil
}

func (c *CloudClient) requirePlatformTenant() (string, error) {
	if c.currentKind() != sessionKindPlatform {
		return "", fmt.Errorf("当前不是平台管理员会话")
	}
	tenantID := c.selectedTenantID()
	if tenantID == "" {
		return "", fmt.Errorf("请先选择要管理的租户")
	}
	return tenantID, nil
}

func (c *CloudClient) adminUsersPath(userID string) (string, error) {
	if c.currentKind() == sessionKindPlatform {
		tenantID, err := c.requirePlatformTenant()
		if err != nil {
			return "", err
		}
		path := "/api/v1/platform/tenants/" + url.PathEscape(tenantID) + "/users"
		if userID != "" {
			path += "/" + url.PathEscape(userID)
		}
		return path, nil
	}
	path := "/api/v1/admin/users"
	if userID != "" {
		path += "/" + url.PathEscape(userID)
	}
	return path, nil
}

func (c *CloudClient) rejectPlatformPOS() error {
	if c.currentKind() == sessionKindPlatform {
		return fmt.Errorf("平台管理员请在后台工作台管理租户员工，不能进入收银台")
	}
	return nil
}

func (c *CloudClient) adminRolesPath(roleID, suffix string) (string, error) {
	if c.currentKind() == sessionKindPlatform {
		tenantID, err := c.requirePlatformTenant()
		if err != nil {
			return "", err
		}
		path := "/api/v1/platform/tenants/" + url.PathEscape(tenantID) + "/roles"
		if roleID != "" {
			path += "/" + url.PathEscape(roleID)
		}
		if suffix != "" {
			path += "/" + suffix
		}
		return path, nil
	}
	path := "/api/v1/admin/roles"
	if roleID != "" {
		path += "/" + url.PathEscape(roleID)
	}
	if suffix != "" {
		path += "/" + suffix
	}
	return path, nil
}

func (c *CloudClient) adminPermissionTreePath() (string, error) {
	if c.currentKind() == sessionKindPlatform {
		tenantID, err := c.requirePlatformTenant()
		if err != nil {
			return "", err
		}
		return "/api/v1/platform/tenants/" + url.PathEscape(tenantID) + "/role-options/permissions", nil
	}
	return "/api/v1/admin/role-options/permissions", nil
}
func (c *CloudClient) request(ctx context.Context, method, path string, body any, idempotency string, out any) error {
	var payload io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = bytes.NewReader(b)
	}
	c.mu.RLock()
	baseURL, accessToken := c.baseURL, c.accessToken
	c.mu.RUnlock()
	if err := c.authorizeRequestPath(path); err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, method, baseURL+path, payload)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if accessToken != "" && !isPublicAuthPath(path) {
		req.Header.Set("Authorization", "Bearer "+accessToken)
	}
	if idempotency != "" {
		req.Header.Set("Idempotency-Key", idempotency)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("请求云端 API 失败：%w", err)
	}
	defer resp.Body.Close()
	var env apiEnvelope
	dec := json.NewDecoder(io.LimitReader(resp.Body, 4<<20))
	if err = dec.Decode(&env); err != nil {
		return fmt.Errorf("云端 API 返回的响应结构无效（HTTP %d）：%w", resp.StatusCode, err)
	}
	if env.Code == nil || env.Message == "" || len(env.Data) == 0 {
		return fmt.Errorf("云端 API 返回的响应结构无效（HTTP %d）", resp.StatusCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || *env.Code != 0 {
		return &APIError{Status: resp.StatusCode, Code: *env.Code, Message: env.Message, RequestID: env.RequestID}
	}
	if out != nil {
		if err = json.Unmarshal(env.Data, out); err != nil {
			return fmt.Errorf("解析云端 API 数据失败：%w", err)
		}
	}
	return nil
}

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
type CashDrawerDTO struct {
	ID        string `json:"id"`
	StoreID   string `json:"storeId"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	DeviceID  string `json:"deviceId"`
	IsDefault bool   `json:"isDefault"`
	Status    uint   `json:"status"`
}
type StoreSettingsDTO struct {
	ID                 string    `json:"id"`
	TenantID           string    `json:"tenantId"`
	Code               string    `json:"code"`
	Name               string    `json:"name"`
	Timezone           string    `json:"timezone"`
	BusinessDayCutoff  string    `json:"businessDayCutoff"`
	BusinessHoursStart string    `json:"businessHoursStart"`
	BusinessHoursEnd   string    `json:"businessHoursEnd"`
	Status             uint      `json:"status"`
	UpdatedAt          time.Time `json:"updatedAt"`
}
type UpdateStoreSettingsInput struct {
	Name               string `json:"name"`
	Timezone           string `json:"timezone"`
	BusinessDayCutoff  string `json:"businessDayCutoff"`
	BusinessHoursStart string `json:"businessHoursStart"`
	BusinessHoursEnd   string `json:"businessHoursEnd"`
}
type CreateCashDrawerInput struct {
	Name     string `json:"name"`
	DeviceID string `json:"deviceId,omitempty"`
}
type UpdateCashDrawerInput struct {
	Name     string `json:"name"`
	DeviceID string `json:"deviceId"`
}
type MenuPublicationDTO struct {
	ID             string `json:"id"`
	StoreID        string `json:"storeId"`
	Version        uint64 `json:"version"`
	Snapshot       any    `json:"snapshot"`
	SnapshotSHA256 string `json:"snapshotSha256"`
	PublishedAt    string `json:"publishedAt"`
}
type CashierDataDTO struct {
	Me           MeDTO              `json:"me"`
	Permissions  []string           `json:"permissions"`
	Menu         MenuPublicationDTO `json:"menu"`
	CashDrawers  []CashDrawerDTO    `json:"cashDrawers"`
	CurrentShift *ShiftDTO          `json:"currentShift,omitempty"`
}
type ShiftDTO struct {
	ID                 string `json:"id"`
	StoreID            string `json:"storeId"`
	DrawerID           string `json:"drawerId"`
	ShiftNo            string `json:"shiftNo"`
	Status             string `json:"status"`
	OpeningFloatAmount int64  `json:"openingFloatAmount"`
}
type OpenShiftInput struct {
	DrawerID           string `json:"drawerId"`
	OpeningFloatAmount int64  `json:"openingFloatAmount"`
	Note               string `json:"note,omitempty"`
}
type QuickSaleItem struct {
	SKUID    string `json:"skuId"`
	Quantity uint   `json:"quantity"`
	Note     string `json:"note,omitempty"`
}
type QuickSaleInput struct {
	PublicationID  string          `json:"publicationId"`
	Items          []QuickSaleItem `json:"items"`
	GuestCount     uint            `json:"guestCount"`
	Note           string          `json:"note,omitempty"`
	ShiftID        string          `json:"shiftId"`
	ExpectedAmount int64           `json:"expectedAmount"`
	ReceivedAmount int64           `json:"receivedAmount"`
}
type OrderDTO struct {
	ID          string `json:"id"`
	TotalAmount int64  `json:"totalAmount"`
	Status      string `json:"status"`
}
type OrderCreateDTO struct {
	Order      OrderDTO `json:"order"`
	Idempotent bool     `json:"idempotent"`
}
type TransitionDTO struct {
	OrderID    string `json:"orderId"`
	FromStatus string `json:"fromStatus"`
	ToStatus   string `json:"toStatus"`
}
type PaymentDTO struct {
	ID             string `json:"id"`
	OrderID        string `json:"orderId"`
	Amount         int64  `json:"amount"`
	ReceivedAmount int64  `json:"receivedAmount"`
	ChangeAmount   int64  `json:"changeAmount"`
	Status         string `json:"status"`
}
type PaymentResultDTO struct {
	Payment    PaymentDTO `json:"payment"`
	Idempotent bool       `json:"idempotent"`
}
type QuickSaleResultDTO struct {
	Order          OrderDTO   `json:"order"`
	Payment        PaymentDTO `json:"payment"`
	IdempotencyKey string     `json:"idempotencyKey"`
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
	ID          string          `json:"id"`
	Username    string          `json:"username"`
	DisplayName string          `json:"displayName"`
	Phone       string          `json:"phone,omitempty"`
	Status      uint            `json:"status"`
	Roles       []AdminRoleDTO  `json:"roles"`
	Stores      []AdminStoreDTO `json:"stores"`
	LastLoginAt *time.Time      `json:"lastLoginAt,omitempty"`
	CreatedAt   time.Time       `json:"createdAt"`
	UpdatedAt   time.Time       `json:"updatedAt"`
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
	Username    string   `json:"username"`
	DisplayName string   `json:"displayName"`
	Phone       string   `json:"phone"`
	Password    string   `json:"password"`
	RoleIDs     []string `json:"roleIds"`
	StoreIDs    []string `json:"storeIds"`
}
type UpdateAdminUserInput struct {
	DisplayName string `json:"displayName"`
	Phone       string `json:"phone"`
}

func makeIdempotencyKey() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
func (c *CloudClient) Login(ctx context.Context, in LoginInput) (SessionDTO, error) {
	c.ClearSession()
	var tenantResult struct {
		User   UserDTO      `json:"user"`
		Tokens TokenPairDTO `json:"tokens"`
	}
	err := c.request(ctx, http.MethodPost, "/api/v1/auth/login", in, "", &tenantResult)
	if err == nil {
		c.setTokens(tenantResult.Tokens.AccessToken, tenantResult.Tokens.RefreshToken)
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
	if platformErr := c.request(ctx, http.MethodPost, "/api/v1/platform/auth/login", in, "", &platformResult); platformErr != nil {
		return SessionDTO{}, err
	}
	c.setTokens(platformResult.Tokens.AccessToken, platformResult.Tokens.RefreshToken)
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

// bindSolePlatformTenant selects the only available tenant after a platform login
// so admin APIs can run without a separate SelectTenant call. Listing or selection
// failures are ignored: login itself already succeeded, and the UI can retry.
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
func (c *CloudClient) GetMe(ctx context.Context) (MeDTO, error) {
	if c.currentKind() == sessionKindPlatform {
		var admin struct {
			ID          string `json:"id"`
			Username    string `json:"username"`
			DisplayName string `json:"displayName"`
		}
		if err := c.request(ctx, http.MethodGet, "/api/v1/platform/me", nil, "", &admin); err != nil {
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
	if err := c.request(ctx, http.MethodGet, "/api/v1/me", nil, "", &result); err != nil {
		return MeDTO{}, err
	}
	return result, nil
}
func (c *CloudClient) GetPermissions(ctx context.Context) ([]string, error) {
	if c.currentKind() == sessionKindPlatform {
		grants := make([]string, len(platformAdminPermissions))
		copy(grants, platformAdminPermissions)
		return grants, nil
	}
	var result PermissionsDTO
	if err := c.request(ctx, http.MethodGet, "/api/v1/me/permissions", nil, "", &result); err != nil {
		return nil, err
	}
	if result.Permissions == nil {
		result.Permissions = []string{}
	}
	return result.Permissions, nil
}
func (c *CloudClient) ListStores(ctx context.Context) ([]StoreDTO, error) {
	if c.currentKind() == sessionKindPlatform {
		return []StoreDTO{}, nil
	}
	var result struct {
		Stores []StoreDTO `json:"stores"`
	}
	if err := c.request(ctx, http.MethodGet, "/api/v1/me/stores", nil, "", &result); err != nil {
		return nil, err
	}
	if result.Stores == nil {
		result.Stores = []StoreDTO{}
	}
	return result.Stores, nil
}
func (c *CloudClient) SelectStore(ctx context.Context, storeID string) (SessionDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return SessionDTO{}, err
	}
	var result struct {
		AccessToken string `json:"accessToken"`
		StoreID     string `json:"storeId"`
	}
	if err := c.request(ctx, http.MethodPost, "/api/v1/auth/select-store", map[string]string{"storeId": storeID}, "", &result); err != nil {
		return SessionDTO{}, err
	}
	c.mu.Lock()
	c.accessToken = result.AccessToken
	c.storeID = result.StoreID
	c.mu.Unlock()
	session := c.GetSession()
	session.StoreID = result.StoreID
	session.Authenticated = true
	return session, nil
}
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
func (c *CloudClient) Logout(ctx context.Context) error {
	path := "/api/v1/auth/logout"
	if c.currentKind() == sessionKindPlatform {
		path = "/api/v1/platform/auth/logout"
	}
	defer c.ClearSession()
	if c.token() != "" {
		if err := c.request(ctx, http.MethodPost, path, struct{}{}, "", nil); err != nil {
			return err
		}
	}
	return nil
}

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
	err := c.request(ctx, http.MethodGet, "/api/v1/platform/tenants?"+query.Encode(), nil, "", &out)
	if out.Items == nil {
		out.Items = []TenantDTO{}
	}
	return out, err
}

func (c *CloudClient) SelectTenant(ctx context.Context, tenantID string) (SessionDTO, error) {
	if c.currentKind() != sessionKindPlatform {
		return SessionDTO{}, fmt.Errorf("只有平台管理员可以选择租户")
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		c.mu.Lock()
		c.tenantID = ""
		c.mu.Unlock()
		return c.GetSession(), nil
	}
	var tenant TenantDTO
	if err := c.request(ctx, http.MethodGet, "/api/v1/platform/tenants/"+url.PathEscape(tenantID), nil, "", &tenant); err != nil {
		return SessionDTO{}, err
	}
	if tenant.Status != 1 {
		return SessionDTO{}, fmt.Errorf("该餐厅已停用")
	}
	c.mu.Lock()
	c.tenantID = tenant.ID
	c.mu.Unlock()
	return c.GetSession(), nil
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

func (c *CloudClient) requirePlatformSession() error {
	if c.currentKind() != sessionKindPlatform {
		return fmt.Errorf("只有平台管理员可以管理餐厅")
	}
	return nil
}

func restaurantStoresPath(tenantID, storeID string) string {
	path := "/api/v1/platform/tenants/" + url.PathEscape(tenantID) + "/stores"
	if storeID != "" {
		path += "/" + url.PathEscape(storeID)
	}
	return path
}

func (c *CloudClient) CreateRestaurant(ctx context.Context, in CreateRestaurantInput) (TenantDTO, error) {
	if err := c.requirePlatformSession(); err != nil {
		return TenantDTO{}, err
	}
	var out TenantDTO
	err := c.request(ctx, http.MethodPost, "/api/v1/platform/tenants", in, "", &out)
	return out, err
}

func (c *CloudClient) UpdateRestaurant(ctx context.Context, tenantID string, in UpdateRestaurantInput) (TenantDTO, error) {
	if err := c.requirePlatformSession(); err != nil {
		return TenantDTO{}, err
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return TenantDTO{}, fmt.Errorf("缺少餐厅 ID")
	}
	var out TenantDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/platform/tenants/"+url.PathEscape(tenantID), in, "", &out)
	return out, err
}

func (c *CloudClient) SetRestaurantStatus(ctx context.Context, tenantID string, status uint) (TenantDTO, error) {
	if err := c.requirePlatformSession(); err != nil {
		return TenantDTO{}, err
	}
	tenantID = strings.TrimSpace(tenantID)
	if tenantID == "" {
		return TenantDTO{}, fmt.Errorf("缺少餐厅 ID")
	}
	var out TenantDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/platform/tenants/"+url.PathEscape(tenantID)+"/status", map[string]uint{"status": status}, "", &out)
	return out, err
}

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

func (c *CloudClient) LoadCashierData(ctx context.Context) (CashierDataDTO, error) {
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
	if err := c.request(ctx, http.MethodGet, "/api/v1/me/permissions", nil, "", &permissions); err != nil {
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
	if err := c.request(ctx, http.MethodGet, "/api/v1/stores/"+url.PathEscape(store)+"/menu/published/latest", nil, "", &out.Menu); err != nil {
		if !isNotFoundAPIError(err) {
			return out, err
		}
		out.Menu = MenuPublicationDTO{StoreID: store}
	}
	var drawers struct {
		Items []CashDrawerDTO `json:"items"`
	}
	if err := c.request(ctx, http.MethodGet, "/api/v1/stores/"+url.PathEscape(store)+"/cash-drawers", nil, "", &drawers); err != nil {
		return out, err
	}
	if drawers.Items == nil {
		drawers.Items = []CashDrawerDTO{}
	}
	out.CashDrawers = drawers.Items
	var current ShiftDTO
	if err := c.request(ctx, http.MethodGet, "/api/v1/stores/"+url.PathEscape(store)+"/shifts/current", nil, "", &current); err != nil {
		if !isNotFoundAPIError(err) {
			return out, err
		}
	} else if current.ID != "" && current.Status == "open" {
		out.CurrentShift = &current
	}
	return out, nil
}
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
func (c *CloudClient) GetAdminUser(ctx context.Context, userID string) (AdminUserDTO, error) {
	path, err := c.adminUsersPath(userID)
	if err != nil {
		return AdminUserDTO{}, err
	}
	var out AdminUserDTO
	err = c.request(ctx, http.MethodGet, path, nil, "", &out)
	return out, err
}
func (c *CloudClient) CreateAdminUser(ctx context.Context, in CreateAdminUserInput) (AdminUserDTO, error) {
	path, err := c.adminUsersPath("")
	if err != nil {
		return AdminUserDTO{}, err
	}
	var out AdminUserDTO
	err = c.request(ctx, http.MethodPost, path, in, "", &out)
	return out, err
}
func (c *CloudClient) UpdateAdminUser(ctx context.Context, userID string, in UpdateAdminUserInput) (AdminUserDTO, error) {
	path, err := c.adminUsersPath(userID)
	if err != nil {
		return AdminUserDTO{}, err
	}
	var out AdminUserDTO
	err = c.request(ctx, http.MethodPut, path, in, "", &out)
	return out, err
}
func (c *CloudClient) SetAdminUserStatus(ctx context.Context, userID string, status uint) (AdminUserDTO, error) {
	path, err := c.adminUsersPath(userID)
	if err != nil {
		return AdminUserDTO{}, err
	}
	var out AdminUserDTO
	err = c.request(ctx, http.MethodPut, path+"/status", map[string]uint{"status": status}, "", &out)
	return out, err
}
func (c *CloudClient) ResetAdminUserPassword(ctx context.Context, userID, password string) error {
	path, err := c.adminUsersPath(userID)
	if err != nil {
		return err
	}
	return c.request(ctx, http.MethodPut, path+"/password", map[string]string{"password": password}, "", nil)
}
func (c *CloudClient) ReplaceAdminUserRoles(ctx context.Context, userID string, roleIDs []string) (AdminUserDTO, error) {
	path, err := c.adminUsersPath(userID)
	if err != nil {
		return AdminUserDTO{}, err
	}
	var out AdminUserDTO
	err = c.request(ctx, http.MethodPut, path+"/roles", map[string][]string{"roleIds": roleIDs}, "", &out)
	return out, err
}
func (c *CloudClient) ReplaceAdminUserStores(ctx context.Context, userID string, storeIDs []string) (AdminUserDTO, error) {
	path, err := c.adminUsersPath(userID)
	if err != nil {
		return AdminUserDTO{}, err
	}
	var out AdminUserDTO
	err = c.request(ctx, http.MethodPut, path+"/stores", map[string][]string{"storeIds": storeIDs}, "", &out)
	return out, err
}
func (c *CloudClient) ListAdminRoleOptions(ctx context.Context) ([]AdminRoleDTO, error) {
	path := "/api/v1/admin/user-options/roles"
	if c.currentKind() == sessionKindPlatform {
		tenantID, err := c.requirePlatformTenant()
		if err != nil {
			return nil, err
		}
		path = "/api/v1/platform/tenants/" + url.PathEscape(tenantID) + "/user-options/roles"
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
func (c *CloudClient) ListAdminStoreOptions(ctx context.Context) ([]AdminStoreDTO, error) {
	path := "/api/v1/admin/user-options/stores"
	if c.currentKind() == sessionKindPlatform {
		tenantID, err := c.requirePlatformTenant()
		if err != nil {
			return nil, err
		}
		path = "/api/v1/platform/tenants/" + url.PathEscape(tenantID) + "/user-options/stores"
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
}
type UpdateAdminRoleInput struct {
	Name      string `json:"name"`
	DataScope string `json:"dataScope"`
}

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
func (c *CloudClient) GetAdminRole(ctx context.Context, roleID string) (AdminRoleDetailDTO, error) {
	path, err := c.adminRolesPath(roleID, "")
	if err != nil {
		return AdminRoleDetailDTO{}, err
	}
	var out AdminRoleDetailDTO
	err = c.request(ctx, http.MethodGet, path, nil, "", &out)
	return out, err
}
func (c *CloudClient) CreateAdminRole(ctx context.Context, in CreateAdminRoleInput) (AdminRoleDetailDTO, error) {
	path, err := c.adminRolesPath("", "")
	if err != nil {
		return AdminRoleDetailDTO{}, err
	}
	var out AdminRoleDetailDTO
	err = c.request(ctx, http.MethodPost, path, in, "", &out)
	return out, err
}
func (c *CloudClient) UpdateAdminRole(ctx context.Context, roleID string, in UpdateAdminRoleInput) (AdminRoleDetailDTO, error) {
	path, err := c.adminRolesPath(roleID, "")
	if err != nil {
		return AdminRoleDetailDTO{}, err
	}
	var out AdminRoleDetailDTO
	err = c.request(ctx, http.MethodPut, path, in, "", &out)
	return out, err
}
func (c *CloudClient) SetAdminRoleStatus(ctx context.Context, roleID string, status uint) (AdminRoleDetailDTO, error) {
	path, err := c.adminRolesPath(roleID, "status")
	if err != nil {
		return AdminRoleDetailDTO{}, err
	}
	var out AdminRoleDetailDTO
	err = c.request(ctx, http.MethodPut, path, map[string]uint{"status": status}, "", &out)
	return out, err
}
func (c *CloudClient) ReplaceAdminRolePermissions(ctx context.Context, roleID string, permissionIDs []string) (AdminRoleDetailDTO, error) {
	path, err := c.adminRolesPath(roleID, "permissions")
	if err != nil {
		return AdminRoleDetailDTO{}, err
	}
	var out AdminRoleDetailDTO
	err = c.request(ctx, http.MethodPut, path, map[string][]string{"permissionIds": permissionIDs}, "", &out)
	return out, err
}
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
func (c *CloudClient) AddAdminRoleMember(ctx context.Context, roleID, userID string) (AdminRoleDetailDTO, error) {
	path, err := c.adminRolesPath(roleID, "members")
	if err != nil {
		return AdminRoleDetailDTO{}, err
	}
	var out AdminRoleDetailDTO
	err = c.request(ctx, http.MethodPost, path, map[string]string{"userId": userID}, "", &out)
	return out, err
}
func (c *CloudClient) RemoveAdminRoleMember(ctx context.Context, roleID, userID string) (AdminRoleDetailDTO, error) {
	path, err := c.adminRolesPath(roleID, "members/"+url.PathEscape(userID))
	if err != nil {
		return AdminRoleDetailDTO{}, err
	}
	var out AdminRoleDetailDTO
	err = c.request(ctx, http.MethodDelete, path, nil, "", &out)
	return out, err
}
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

func (c *CloudClient) OpenShift(ctx context.Context, in OpenShiftInput) (ShiftDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return ShiftDTO{}, err
	}
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return ShiftDTO{}, fmt.Errorf("请先选择门店")
	}
	var out ShiftDTO
	err := c.request(ctx, http.MethodPost, "/api/v1/stores/"+url.PathEscape(store)+"/shifts", in, "", &out)
	return out, err
}
func (c *CloudClient) CheckoutQuickSale(ctx context.Context, in QuickSaleInput) (QuickSaleResultDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return QuickSaleResultDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()

	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return QuickSaleResultDTO{}, fmt.Errorf("请先选择门店")
	}
	if in.PublicationID == "" || len(in.Items) == 0 || in.ShiftID == "" {
		return QuickSaleResultDTO{}, fmt.Errorf("缺少下单所需的发布菜单、商品明细或班次信息")
	}
	if in.ExpectedAmount <= 0 || in.ReceivedAmount < in.ExpectedAmount {
		return QuickSaleResultDTO{}, fmt.Errorf("订单金额必须大于零，且实收金额不能少于应收金额")
	}
	if in.GuestCount == 0 {
		in.GuestCount = 1
	}
	fingerprintBytes, err := json.Marshal(in)
	if err != nil {
		return QuickSaleResultDTO{}, err
	}
	fingerprint := string(fingerprintBytes)

	c.mu.Lock()
	pending := c.pendingCheckout
	if pending != nil && pending.fingerprint != fingerprint {
		c.mu.Unlock()
		return QuickSaleResultDTO{}, fmt.Errorf("上一笔收款结果尚未确认，请重试同一笔交易后再开始新订单")
	}
	if pending == nil {
		orderKey, keyErr := makeIdempotencyKey()
		if keyErr != nil {
			c.mu.Unlock()
			return QuickSaleResultDTO{}, keyErr
		}
		paymentKey, keyErr := makeIdempotencyKey()
		if keyErr != nil {
			c.mu.Unlock()
			return QuickSaleResultDTO{}, keyErr
		}
		pending = &pendingCheckout{fingerprint: fingerprint, orderKey: orderKey, paymentKey: paymentKey}
		c.pendingCheckout = pending
	}
	c.mu.Unlock()

	orderPath := "/api/v1/stores/" + url.PathEscape(store) + "/orders"
	if pending.order.ID == "" {
		var created OrderCreateDTO
		body := map[string]any{"orderType": "quick_sale", "publicationId": in.PublicationID, "guestCount": in.GuestCount, "note": in.Note, "items": in.Items}
		if err = c.request(ctx, http.MethodPost, orderPath, body, pending.orderKey, &created); err != nil {
			return QuickSaleResultDTO{}, err
		}
		pending.order = created.Order
	}
	if pending.order.TotalAmount != in.ExpectedAmount {
		serverTotal := pending.order.TotalAmount
		c.mu.Lock()
		c.pendingCheckout = nil
		c.mu.Unlock()
		return QuickSaleResultDTO{}, fmt.Errorf("服务端订单金额已从 %d 变为 %d，购物车已清空，请重新加载商品", in.ExpectedAmount, serverTotal)
	}
	if !pending.confirmed {
		wasAttempted := pending.confirmationAttempted
		pending.confirmationAttempted = true
		var transition TransitionDTO
		if err = c.request(ctx, http.MethodPatch, orderPath+"/"+url.PathEscape(pending.order.ID)+"/status", map[string]string{"status": "confirmed"}, "", &transition); err != nil {
			var apiErr *APIError
			if !wasAttempted || !errors.As(err, &apiErr) || apiErr.Status != http.StatusConflict {
				return QuickSaleResultDTO{}, err
			}
			// The first response may have been lost after the transition succeeded.
			// Cash payment is still authoritative and rejects a draft order.
			pending.order.Status = "confirmed"
		} else {
			pending.order.Status = transition.ToStatus
		}
		pending.confirmed = true
	}
	var payment PaymentResultDTO
	paymentBody := map[string]any{"shiftId": in.ShiftID, "amount": pending.order.TotalAmount, "receivedAmount": in.ReceivedAmount}
	if err = c.request(ctx, http.MethodPost, orderPath+"/"+url.PathEscape(pending.order.ID)+"/payments/cash", paymentBody, pending.paymentKey, &payment); err != nil {
		return QuickSaleResultDTO{}, err
	}
	result := QuickSaleResultDTO{Order: pending.order, Payment: payment.Payment, IdempotencyKey: pending.paymentKey}
	c.mu.Lock()
	c.pendingCheckout = nil
	c.mu.Unlock()
	return result, nil
}

func (c *CloudClient) requireTenantStore() (string, error) {
	if c.currentKind() == sessionKindPlatform {
		return "", fmt.Errorf("平台管理员请在餐厅管理中维护门店")
	}
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return "", fmt.Errorf("请先选择门店")
	}
	return store, nil
}

func (c *CloudClient) storeSettingsPath() (string, error) {
	store, err := c.requireTenantStore()
	if err != nil {
		return "", err
	}
	return "/api/v1/stores/" + url.PathEscape(store) + "/settings", nil
}

func (c *CloudClient) cashDrawerPath(drawerID, suffix string) (string, error) {
	store, err := c.requireTenantStore()
	if err != nil {
		return "", err
	}
	path := "/api/v1/stores/" + url.PathEscape(store) + "/cash-drawers"
	if drawerID != "" {
		path += "/" + url.PathEscape(drawerID)
	}
	if suffix != "" {
		path += suffix
	}
	return path, nil
}

func (c *CloudClient) GetStoreSettings(ctx context.Context) (StoreSettingsDTO, error) {
	path, err := c.storeSettingsPath()
	if err != nil {
		return StoreSettingsDTO{}, err
	}
	var out StoreSettingsDTO
	if err = c.request(ctx, http.MethodGet, path, nil, "", &out); err != nil {
		return StoreSettingsDTO{}, err
	}
	return out, nil
}

func (c *CloudClient) UpdateStoreSettings(ctx context.Context, in UpdateStoreSettingsInput) (StoreSettingsDTO, error) {
	path, err := c.storeSettingsPath()
	if err != nil {
		return StoreSettingsDTO{}, err
	}
	var out StoreSettingsDTO
	if err = c.request(ctx, http.MethodPut, path, in, "", &out); err != nil {
		return StoreSettingsDTO{}, err
	}
	return out, nil
}

func (c *CloudClient) SetStoreStatus(ctx context.Context, status uint) (StoreSettingsDTO, error) {
	store, err := c.requireTenantStore()
	if err != nil {
		return StoreSettingsDTO{}, err
	}
	var out StoreSettingsDTO
	if err = c.request(ctx, http.MethodPut, "/api/v1/stores/"+url.PathEscape(store)+"/status", map[string]uint{"status": status}, "", &out); err != nil {
		return StoreSettingsDTO{}, err
	}
	return out, nil
}

func (c *CloudClient) ListCashDrawers(ctx context.Context) ([]CashDrawerDTO, error) {
	path, err := c.cashDrawerPath("", "")
	if err != nil {
		return nil, err
	}
	var drawers struct {
		Items []CashDrawerDTO `json:"items"`
	}
	if err = c.request(ctx, http.MethodGet, path, nil, "", &drawers); err != nil {
		return nil, err
	}
	if drawers.Items == nil {
		drawers.Items = []CashDrawerDTO{}
	}
	return drawers.Items, nil
}

func (c *CloudClient) CreateCashDrawer(ctx context.Context, in CreateCashDrawerInput) (CashDrawerDTO, error) {
	path, err := c.cashDrawerPath("", "")
	if err != nil {
		return CashDrawerDTO{}, err
	}
	var out CashDrawerDTO
	if err = c.request(ctx, http.MethodPost, path, in, "", &out); err != nil {
		return CashDrawerDTO{}, err
	}
	return out, nil
}

func (c *CloudClient) UpdateCashDrawer(ctx context.Context, drawerID string, in UpdateCashDrawerInput) (CashDrawerDTO, error) {
	path, err := c.cashDrawerPath(drawerID, "")
	if err != nil {
		return CashDrawerDTO{}, err
	}
	var out CashDrawerDTO
	if err = c.request(ctx, http.MethodPut, path, in, "", &out); err != nil {
		return CashDrawerDTO{}, err
	}
	return out, nil
}

func (c *CloudClient) SetCashDrawerStatus(ctx context.Context, drawerID string, status uint) (CashDrawerDTO, error) {
	path, err := c.cashDrawerPath(drawerID, "/status")
	if err != nil {
		return CashDrawerDTO{}, err
	}
	var out CashDrawerDTO
	if err = c.request(ctx, http.MethodPut, path, map[string]uint{"status": status}, "", &out); err != nil {
		return CashDrawerDTO{}, err
	}
	return out, nil
}

func (c *CloudClient) SetDefaultCashDrawer(ctx context.Context, drawerID string) (CashDrawerDTO, error) {
	path, err := c.cashDrawerPath(drawerID, "/default")
	if err != nil {
		return CashDrawerDTO{}, err
	}
	var out CashDrawerDTO
	if err = c.request(ctx, http.MethodPut, path, nil, "", &out); err != nil {
		return CashDrawerDTO{}, err
	}
	return out, nil
}
