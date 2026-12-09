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
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const defaultAPIBaseURL = "http://127.0.0.1:12048"

// apiBasePath 是后端接口根路径（服务端 .env 的 NOVA_API_PREFIX + NOVA_API_VERSION），
// 所有请求路径都以它开头拼接相对路径，服务端改前缀/版本时只改这一处。
const apiBasePath = "/nova/pos/v1"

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
	"dictionary.read", "dictionary.create", "dictionary.update", "dictionary.disable",
}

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

type AuthMenuNode struct {
	Code     string         `json:"code"`
	Name     string         `json:"name"`
	Route    string         `json:"route,omitempty"`
	Icon     string         `json:"icon,omitempty"`
	Type     string         `json:"type"`
	Children []AuthMenuNode `json:"children,omitempty"`
}

type myMenusDTO struct {
	Menus []AuthMenuNode `json:"menus"`
}

type APIError struct {
	Status    int    `json:"status"`
	Code      int    `json:"code"`
	Module    string `json:"module,omitempty"`
	Reason    string `json:"reason,omitempty"`
	Message   string `json:"message"`
	Analysis  string `json:"analysis,omitempty"`
	RequestID string `json:"requestId"`
}

// Error 把接口错误整理为可展示的说明，必要时附带错误码。
func (e *APIError) Error() string {
	text := e.Analysis
	if text == "" {
		text = e.Message
	}
	if text == "" {
		text = "操作失败，请稍后重试"
	}
	if e.Code != 0 {
		return fmt.Sprintf("%s（%d）", text, e.Code)
	}
	return text
}

type apiEnvelope struct {
	Code      *int            `json:"code"`
	Message   string          `json:"message"`
	Analysis  string          `json:"analysis"`
	Module    string          `json:"module"`
	Reason    string          `json:"reason"`
	Data      json.RawMessage `json:"data"`
	RequestID string          `json:"requestId"`
}
type CloudClient struct {
	mu                                          sync.RWMutex
	checkoutMu                                  sync.Mutex
	refreshMu                                   sync.Mutex
	baseURL, accessToken, refreshToken, storeID string
	tenantID                                    string
	accessExpiry                                time.Time
	kind                                        sessionKind
	user                                        UserDTO
	pendingCheckout                             *pendingCheckout
	pendingTableSale                            *pendingTableSale
	pendingHold                                 *pendingHold
	pendingRecallPay                            *pendingRecallPay
	pendingAdd                                  *pendingMutation
	pendingReturn                               *pendingMutation
	pendingRefundRequest                        *pendingMutation
	pendingRefundDecision                       *pendingMutation
	pendingRefundComplete                       *pendingMutation
	pendingQuickOrder                           *pendingMutation
	httpClient                                  *http.Client
}

type pendingCheckout struct {
	fingerprint           string
	orderKey, paymentKey  string
	order                 OrderDTO
	confirmationAttempted bool
	confirmed             bool
}

type pendingTableSale struct {
	fingerprint string
	orderKey    string
}

type pendingHold struct {
	fingerprint string
	orderKey    string
	order       HeldOrderDTO
	created     bool
}

type pendingRecallPay struct {
	orderID               string
	paymentKey            string
	confirmationAttempted bool
	confirmed             bool
}

// pendingMutation 记住一笔尚未确认的加菜或退菜幂等键。
type pendingMutation struct {
	fingerprint string
	key         string
}

// NewCloudClient 构造云端客户端，默认使用环境变量或内置的 API 基础地址。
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

// Configure 校验并设置云端 API 的基础地址，地址变更时会清空当前会话。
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
	changed := c.baseURL != next
	if changed {
		c.accessToken, c.refreshToken, c.storeID, c.tenantID = "", "", "", ""
		c.accessExpiry = time.Time{}
		c.kind = sessionKindNone
		c.user = UserDTO{}
		c.pendingCheckout = nil
		c.pendingTableSale = nil
		c.pendingHold = nil
		c.pendingRecallPay = nil
		c.pendingAdd = nil
		c.pendingReturn = nil
		c.pendingRefundRequest = nil
		c.pendingRefundDecision = nil
		c.pendingRefundComplete = nil
		c.pendingQuickOrder = nil
	}
	c.baseURL = next
	c.mu.Unlock()
	if changed {
		c.clearPersistedSession()
	}
	return nil
}

// setTokens 保存当前访问令牌、刷新令牌和访问令牌过期时间，并同步持久化会话。
func (c *CloudClient) setTokens(access, refresh string, expiry time.Time) {
	c.mu.Lock()
	c.accessToken = access
	c.refreshToken = refresh
	c.accessExpiry = expiry
	c.mu.Unlock()
	c.persistSession()
}

// token 返回当前访问令牌。
func (c *CloudClient) token() string { c.mu.RLock(); defer c.mu.RUnlock(); return c.accessToken }

// ClearSession 清空本地保存的令牌、门店、租户和会话类型，不请求云端。
func (c *CloudClient) ClearSession() {
	c.mu.Lock()
	c.accessToken = ""
	c.refreshToken = ""
	c.accessExpiry = time.Time{}
	c.storeID = ""
	c.tenantID = ""
	c.kind = sessionKindNone
	c.user = UserDTO{}
	c.pendingCheckout = nil
	c.pendingTableSale = nil
	c.pendingHold = nil
	c.pendingRecallPay = nil
	c.pendingAdd = nil
	c.pendingReturn = nil
	c.pendingRefundRequest = nil
	c.pendingRefundDecision = nil
	c.pendingRefundComplete = nil
	c.pendingQuickOrder = nil
	c.mu.Unlock()
	c.clearPersistedSession()
}

// stripQuery 去掉路径中的查询字符串，只保留路径部分。
func stripQuery(path string) string {
	if i := strings.Index(path, "?"); i >= 0 {
		return path[:i]
	}
	return path
}

// isPublicAuthPath 判断路径是否为无需已登录即可访问的登录或刷新接口。
func isPublicAuthPath(path string) bool {
	switch stripQuery(path) {
	case apiBasePath + "/auth/login", apiBasePath + "/auth/refresh",
		apiBasePath + "/platform/auth/login", apiBasePath + "/platform/auth/refresh":
		return true
	default:
		return false
	}
}

// isPlatformAPIPath 判断路径是否属于平台管理接口。
func isPlatformAPIPath(path string) bool {
	return strings.HasPrefix(stripQuery(path), apiBasePath+"/platform/")
}

// isUnauthorizedAPIError 判断错误是否为 HTTP 401 未授权。
func isUnauthorizedAPIError(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Status == http.StatusUnauthorized
}

// isNotFoundAPIError 判断错误是否为 HTTP 404 或业务未找到。
func isNotFoundAPIError(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && (apiErr.Status == http.StatusNotFound || apiErr.Code == 10004)
}

// currentKind 返回当前会话类型：平台、租户或未登录。
func (c *CloudClient) currentKind() sessionKind {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.kind
}

// selectedTenantID 返回当前已选择的平台管理租户 ID。
func (c *CloudClient) selectedTenantID() string {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.tenantID
}

// authorizeRequestPath 按当前会话类型校验目标路径是否允许访问。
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

// requirePlatformTenant 确认当前是平台会话且已选择要管理的租户。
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

// rejectPlatformPOS 拒绝平台管理员进入收银台前台相关操作。
func (c *CloudClient) rejectPlatformPOS() error {
	if c.currentKind() == sessionKindPlatform {
		return fmt.Errorf("平台管理员请在后台工作台管理租户员工，不能进入收银台")
	}
	return nil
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

// request 向云端发送 HTTP 请求并解析统一响应；访问令牌过期（401）时用刷新令牌换新后重试一次。
func (c *CloudClient) request(ctx context.Context, method, path string, body any, idempotency string, out any) error {
	var bodyBytes []byte
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		bodyBytes = b
	}
	if err := c.authorizeRequestPath(path); err != nil {
		return err
	}
	if !isPublicAuthPath(path) {
		c.refreshIfExpiringSoon(ctx)
	}
	for attempt := 0; ; attempt++ {
		err, status, usedToken := c.doRequest(ctx, method, path, bodyBytes, idempotency, out)
		if err == nil {
			return nil
		}
		if status != http.StatusUnauthorized || attempt > 0 || isPublicAuthPath(path) {
			return err
		}
		if !c.refreshAccessToken(ctx, usedToken) {
			return err
		}
	}
}

// doRequest 执行一次 HTTP 请求并解析统一响应，返回错误、HTTP 状态码和本次使用的访问令牌。
func (c *CloudClient) doRequest(ctx context.Context, method, path string, bodyBytes []byte, idempotency string, out any) (error, int, string) {
	var payload io.Reader
	if bodyBytes != nil {
		payload = bytes.NewReader(bodyBytes)
	}
	c.mu.RLock()
	baseURL, accessToken := c.baseURL, c.accessToken
	c.mu.RUnlock()
	req, err := http.NewRequestWithContext(ctx, method, baseURL+path, payload)
	if err != nil {
		return err, 0, accessToken
	}
	if bodyBytes != nil {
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
		return fmt.Errorf("请求云端 API 失败：%w", err), 0, accessToken
	}
	defer resp.Body.Close()
	var env apiEnvelope
	dec := json.NewDecoder(io.LimitReader(resp.Body, 4<<20))
	if err = dec.Decode(&env); err != nil {
		return fmt.Errorf("云端 API 返回的响应结构无效（HTTP %d）：%w", resp.StatusCode, err), resp.StatusCode, accessToken
	}
	if env.Code == nil || env.Message == "" || len(env.Data) == 0 {
		return fmt.Errorf("云端 API 返回的响应结构无效（HTTP %d）", resp.StatusCode), resp.StatusCode, accessToken
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || *env.Code != 0 {
		return &APIError{Status: resp.StatusCode, Code: *env.Code, Module: env.Module, Reason: env.Reason, Message: env.Message, Analysis: env.Analysis, RequestID: env.RequestID}, resp.StatusCode, accessToken
	}
	if out != nil {
		if err = json.Unmarshal(env.Data, out); err != nil {
			return fmt.Errorf("解析云端 API 数据失败：%w", err), resp.StatusCode, accessToken
		}
	}
	return nil, resp.StatusCode, accessToken
}

// refreshIfExpiringSoon 在访问令牌已过期或将在 60 秒内过期时提前刷新，让请求不必先撞一次 401。
// 过期时间未知（零值，如选店后或旧版会话文件恢复）时不处理，仍由 401 后的被动刷新兜底；刷新失败也不拦截，请求照常发出。
func (c *CloudClient) refreshIfExpiringSoon(ctx context.Context) {
	c.mu.RLock()
	access, refresh, expiry := c.accessToken, c.refreshToken, c.accessExpiry
	c.mu.RUnlock()
	if access == "" || refresh == "" || expiry.IsZero() {
		return
	}
	if time.Until(expiry) > 60*time.Second {
		return
	}
	c.refreshAccessToken(ctx, access)
}

// refreshAccessToken 用刷新令牌换取新的令牌对。staleToken 是刚才收到 401 的请求所用的访问令牌，
// 若其他协程已经刷新过则直接复用新令牌；刷新成功或已刷新返回 true。
func (c *CloudClient) refreshAccessToken(ctx context.Context, staleToken string) bool {
	c.refreshMu.Lock()
	defer c.refreshMu.Unlock()
	c.mu.RLock()
	access, refresh, kind := c.accessToken, c.refreshToken, c.kind
	c.mu.RUnlock()
	if access != "" && access != staleToken {
		return true
	}
	if refresh == "" {
		return false
	}
	path := apiBasePath + "/auth/refresh"
	if kind == sessionKindPlatform {
		path = apiBasePath + "/platform/auth/refresh"
	}
	var result struct {
		Tokens TokenPairDTO `json:"tokens"`
	}
	if err := c.request(ctx, http.MethodPost, path, map[string]string{"refreshToken": refresh}, "", &result); err != nil {
		return false
	}
	if result.Tokens.AccessToken == "" {
		return false
	}
	newRefresh := result.Tokens.RefreshToken
	if newRefresh == "" {
		newRefresh = refresh
	}
	c.setTokens(result.Tokens.AccessToken, newRefresh, result.Tokens.AccessExpiry)
	return true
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
	ID                           string    `json:"id"`
	TenantID                     string    `json:"tenantId"`
	Code                         string    `json:"code"`
	Name                         string    `json:"name"`
	Timezone                     string    `json:"timezone"`
	BusinessDayCutoff            string    `json:"businessDayCutoff"`
	BusinessHoursStart           string    `json:"businessHoursStart"`
	BusinessHoursEnd             string    `json:"businessHoursEnd"`
	ServiceChargeRateBasisPoints int       `json:"serviceChargeRateBasisPoints"`
	PackagingFeeAmount           int64     `json:"packagingFeeAmount"`
	RoundingMode                 string    `json:"roundingMode"`
	RefundApprovalRequired       bool      `json:"refundApprovalRequired"`
	Status                       uint      `json:"status"`
	UpdatedAt                    time.Time `json:"updatedAt"`
}
type UpdateStoreSettingsInput struct {
	Name                         string `json:"name"`
	Timezone                     string `json:"timezone"`
	BusinessDayCutoff            string `json:"businessDayCutoff"`
	BusinessHoursStart           string `json:"businessHoursStart"`
	BusinessHoursEnd             string `json:"businessHoursEnd"`
	ServiceChargeRateBasisPoints int    `json:"serviceChargeRateBasisPoints"`
	PackagingFeeAmount           int64  `json:"packagingFeeAmount"`
	RoundingMode                 string `json:"roundingMode"`
	RefundApprovalRequired       bool   `json:"refundApprovalRequired"`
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
	ID                 string     `json:"id"`
	TenantID           string     `json:"tenantId,omitempty"`
	StoreID            string     `json:"storeId"`
	DrawerID           string     `json:"drawerId"`
	ShiftNo            string     `json:"shiftNo"`
	Status             string     `json:"status"`
	OpenedBy           string     `json:"openedBy,omitempty"`
	PlatformOpenedBy   string     `json:"platformOpenedBy,omitempty"`
	OpenedAt           time.Time  `json:"openedAt"`
	OpeningFloatAmount int64      `json:"openingFloatAmount"`
	ClosedBy           string     `json:"closedBy,omitempty"`
	PlatformClosedBy   string     `json:"platformClosedBy,omitempty"`
	ClosedAt           *time.Time `json:"closedAt,omitempty"`
	ExpectedCashAmount *int64     `json:"expectedCashAmount,omitempty"`
	ActualCashAmount   *int64     `json:"actualCashAmount,omitempty"`
	VarianceAmount     *int64     `json:"varianceAmount,omitempty"`
	Note               string     `json:"note,omitempty"`
}
type ShiftPageDTO struct {
	Items    []ShiftDTO `json:"items"`
	Page     int        `json:"page"`
	PageSize int        `json:"pageSize"`
	Total    int        `json:"total"`
}
type ListShiftsInput struct {
	Status   string `json:"status,omitempty"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
}
type CashMovementDTO struct {
	ID                   string    `json:"id"`
	TenantID             string    `json:"tenantId,omitempty"`
	StoreID              string    `json:"storeId,omitempty"`
	ShiftID              string    `json:"shiftId"`
	SequenceNo           int64     `json:"sequenceNo"`
	MovementType         string    `json:"movementType"`
	Amount               int64     `json:"amount"`
	PaymentTransactionID string    `json:"paymentTransactionId,omitempty"`
	RefundTransactionID  string    `json:"refundTransactionId,omitempty"`
	Reason               string    `json:"reason"`
	ActorUserID          string    `json:"actorUserId,omitempty"`
	PlatformActorID      string    `json:"platformActorId,omitempty"`
	RequestID            string    `json:"requestId,omitempty"`
	OccurredAt           time.Time `json:"occurredAt"`
}
type ShiftCashSummaryDTO struct {
	OpeningFloatAmount int64 `json:"openingFloatAmount"`
	CashSalesAmount    int64 `json:"cashSalesAmount"`
	CashRefundAmount   int64 `json:"cashRefundAmount"`
	CashInAmount       int64 `json:"cashInAmount"`
	CashOutAmount      int64 `json:"cashOutAmount"`
	CashDropAmount     int64 `json:"cashDropAmount"`
	ExpectedCashAmount int64 `json:"expectedCashAmount"`
}
type ShiftDetailDTO struct {
	ShiftDTO
	Summary   ShiftCashSummaryDTO `json:"summary"`
	Movements []CashMovementDTO   `json:"movements"`
}
type CreateShiftCashMovementInput struct {
	MovementType string `json:"movementType"`
	Amount       int64  `json:"amount"`
	Reason       string `json:"reason"`
}
type CloseShiftInput struct {
	ActualCashAmount int64  `json:"actualCashAmount"`
	Note             string `json:"note,omitempty"`
}
type HandoverShiftInput struct {
	SuccessorUserID  string `json:"successorUserId"`
	ActualCashAmount int64  `json:"actualCashAmount"`
	Note             string `json:"note,omitempty"`
}
type HandoverCandidateDTO struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
}
type HandoverShiftResultDTO struct {
	ClosedShift ShiftDTO `json:"closedShift"`
	OpenedShift ShiftDTO `json:"openedShift"`
}
type OpenShiftInput struct {
	DrawerID           string `json:"drawerId"`
	OpeningFloatAmount int64  `json:"openingFloatAmount"`
	Note               string `json:"note,omitempty"`
}
type SaleModifierSelection struct {
	GroupID    string `json:"groupId"`
	ModifierID string `json:"modifierId"`
	Quantity   uint   `json:"quantity"`
}
type SaleComboSelection struct {
	GroupID  string `json:"groupId"`
	OptionID string `json:"optionId"`
	Quantity uint   `json:"quantity"`
}
type QuickSaleItem struct {
	SKUID     string                  `json:"skuId"`
	Quantity  uint                    `json:"quantity"`
	Note      string                  `json:"note,omitempty"`
	Modifiers []SaleModifierSelection `json:"modifiers,omitempty"`
	Combo     []SaleComboSelection    `json:"combo,omitempty"`
}
type QuoteOrderInput struct {
	OrderType     string          `json:"orderType,omitempty"`
	PublicationID string          `json:"publicationId,omitempty"`
	OrderID       string          `json:"orderId,omitempty"`
	Items         []QuickSaleItem `json:"items"`
}
type QuoteLineDTO struct {
	SKUID            string `json:"skuId"`
	ProductName      string `json:"productName"`
	SKUName          string `json:"skuName"`
	Quantity         uint   `json:"quantity"`
	UnitPriceAmount  int64  `json:"unitPriceAmount"`
	ModifierAmount   int64  `json:"modifierAmount"`
	ComboDeltaAmount int64  `json:"comboDeltaAmount"`
	TotalAmount      int64  `json:"totalAmount"`
	SelectionSummary string `json:"selectionSummary,omitempty"`
}
type QuoteOrderDTO struct {
	Lines               []QuoteLineDTO `json:"lines"`
	SubtotalAmount      int64          `json:"subtotalAmount"`
	DiscountAmount      int64          `json:"discountAmount"`
	ServiceChargeAmount int64          `json:"serviceChargeAmount"`
	PackagingFeeAmount  int64          `json:"packagingFeeAmount"`
	TaxAmount           int64          `json:"taxAmount"`
	RoundingAmount      int64          `json:"roundingAmount"`
	TotalAmount         int64          `json:"totalAmount"`
}
type QuickSaleInput struct {
	OrderType      string          `json:"orderType,omitempty"`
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
type OrderLineDTO struct {
	ID               string `json:"id"`
	BatchNo          uint   `json:"batchNo,omitempty"`
	ProductName      string `json:"productName"`
	SKUName          string `json:"skuName"`
	Quantity         uint   `json:"quantity"`
	Amount           int64  `json:"amount"`
	Note             string `json:"note,omitempty"`
	SelectionSummary string `json:"selectionSummary,omitempty"`
	BatchNo          uint   `json:"batchNo"`
}
type OrderDetailDTO struct {
	ID                  string                  `json:"id"`
	OrderNo             string                  `json:"orderNo"`
	OrderType           string                  `json:"orderType,omitempty"`
	Source              string                  `json:"source,omitempty"`
	Status              string                  `json:"status"`
	AcceptanceStatus    string                  `json:"acceptanceStatus,omitempty"`
	RejectReason        string                  `json:"rejectReason,omitempty"`
	PendingBatchNo      uint                    `json:"pendingBatchNo,omitempty"`
	Held                bool                    `json:"held"`
	BusinessDay         string                  `json:"businessDay,omitempty"`
	GuestCount          uint                    `json:"guestCount,omitempty"`
	TableCode           string                  `json:"tableCode,omitempty"`
	CreatedAt           time.Time               `json:"createdAt,omitempty"`
	SubtotalAmount      int64                   `json:"subtotalAmount,omitempty"`
	DiscountAmount      int64                   `json:"discountAmount,omitempty"`
	ServiceChargeAmount int64                   `json:"serviceChargeAmount,omitempty"`
	PackagingFeeAmount  int64                   `json:"packagingFeeAmount,omitempty"`
	TaxAmount           int64                   `json:"taxAmount,omitempty"`
	RoundingAmount      int64                   `json:"roundingAmount,omitempty"`
	TotalAmount         int64                   `json:"totalAmount"`
	Note                string                  `json:"note,omitempty"`
	Items               []OrderLineDTO          `json:"items"`
	Payment             OrderPaymentSummaryDTO  `json:"payment"`
	Refund              OrderRefundSummaryDTO   `json:"refund"`
	Events              []OrderTimelineEventDTO `json:"events"`
	Returns             []OrderItemReturnDTO    `json:"returns"`
}

// OrderPaymentViewDTO 是历史订单详情里的一笔收款。金额单位为分。
type OrderPaymentViewDTO struct {
	ID             string    `json:"id"`
	TransactionNo  string    `json:"transactionNo"`
	Channel        string    `json:"channel"`
	Amount         int64     `json:"amount"`
	ReceivedAmount int64     `json:"receivedAmount"`
	ChangeAmount   int64     `json:"changeAmount"`
	Status         string    `json:"status"`
	PaidAt         time.Time `json:"paidAt"`
}

// OrderPaymentSummaryDTO 是一张订单的收款汇总。PaidAmount 只计成功交易。
type OrderPaymentSummaryDTO struct {
	Status         string                `json:"status"`
	PaidAmount     int64                 `json:"paidAmount"`
	RefundedAmount int64                 `json:"refundedAmount"`
	Payments       []OrderPaymentViewDTO `json:"payments"`
}

// OrderRefundSummaryDTO 是一张订单的退款汇总。金额单位为分。退菜记录不在这里。
type OrderRefundSummaryDTO struct {
	CompletedAmount  int64           `json:"completedAmount"`
	ReservedAmount   int64           `json:"reservedAmount"`
	RefundableAmount int64           `json:"refundableAmount"`
	Refunds          []CashRefundDTO `json:"refunds"`
}

// OrderTimelineEventDTO 是订单事件时间线上的一条记录。
type OrderTimelineEventDTO struct {
	ID          string    `json:"id"`
	SequenceNo  uint64    `json:"sequenceNo"`
	EventType   string    `json:"eventType"`
	FromStatus  string    `json:"fromStatus,omitempty"`
	ToStatus    string    `json:"toStatus,omitempty"`
	ActorUserID string    `json:"actorUserId,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
}

// OrderItemReturnDTO 是一条退菜记录。它不是支付退款。金额单位为分。
type OrderItemReturnDTO struct {
	ID           string    `json:"id"`
	OrderItemID  string    `json:"orderItemId"`
	ProductName  string    `json:"productName"`
	Quantity     uint      `json:"quantity"`
	ReturnAmount int64     `json:"returnAmount"`
	Reason       string    `json:"reason"`
	ReturnedBy   string    `json:"returnedBy,omitempty"`
	ReturnedAt   time.Time `json:"returnedAt"`
}

// ListOrdersInput 是历史订单列表的筛选条件。时间使用 RFC3339，营业日使用 YYYY-MM-DD。
type ListOrdersInput struct {
	OrderNo     string `json:"orderNo,omitempty"`
	CreatedFrom string `json:"createdFrom,omitempty"`
	CreatedTo   string `json:"createdTo,omitempty"`
	BusinessDay string `json:"businessDay,omitempty"`
	Status      string `json:"status,omitempty"`
	Payment     string `json:"payment,omitempty"`
	CashierID   string `json:"cashierId,omitempty"`
	TableID     string `json:"tableId,omitempty"`
	SessionID   string `json:"sessionId,omitempty"`
	Source      string `json:"source,omitempty"`
	Acceptance  string `json:"acceptance,omitempty"`
	Incomplete  bool   `json:"incomplete,omitempty"`
	Held        string `json:"held,omitempty"`
	Page        int    `json:"page"`
	PageSize    int    `json:"pageSize"`
}

// OrderSummaryDTO 是历史订单列表中的一行。金额单位为分。
type OrderSummaryDTO struct {
	ID               string    `json:"id"`
	OrderNo          string    `json:"orderNo"`
	OrderType        string    `json:"orderType"`
	Source           string    `json:"source"`
	Status           string    `json:"status"`
	AcceptanceStatus string    `json:"acceptanceStatus,omitempty"`
	RejectReason     string    `json:"rejectReason,omitempty"`
	PendingBatchNo   uint      `json:"pendingBatchNo,omitempty"`
	Held             bool      `json:"held"`
	PaymentStatus    string    `json:"paymentStatus"`
	RefundStatus     string    `json:"refundStatus,omitempty"`
	BusinessDay      string    `json:"businessDay,omitempty"`
	CreatedBy        string    `json:"createdBy,omitempty"`
	TableID          string    `json:"tableId,omitempty"`
	TableCode        string    `json:"tableCode,omitempty"`
	GuestCount       uint      `json:"guestCount"`
	TotalAmount      int64     `json:"totalAmount"`
	PaidAmount       int64     `json:"paidAmount"`
	RefundedAmount   int64     `json:"refundedAmount"`
	CreatedAt        time.Time `json:"createdAt"`
}

// OrderPageDTO 是当前门店的历史订单分页。
type OrderPageDTO struct {
	Items    []OrderSummaryDTO `json:"items"`
	Page     int               `json:"page"`
	PageSize int               `json:"pageSize"`
	Total    int               `json:"total"`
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

// CashRefundDTO 是一笔现金退款申请。金额单位为分。
type CashRefundDTO struct {
	ID                   string     `json:"id"`
	OrderID              string     `json:"orderId"`
	PaymentTransactionID string     `json:"paymentTransactionId"`
	RefundNo             string     `json:"refundNo"`
	RequestedAmount      int64      `json:"requestedAmount"`
	Reason               string     `json:"reason"`
	Status               string     `json:"status"`
	RequestedAt          time.Time  `json:"requestedAt"`
	ApprovedAt           *time.Time `json:"approvedAt,omitempty"`
	RejectedAt           *time.Time `json:"rejectedAt,omitempty"`
	RejectionReason      string     `json:"rejectionReason,omitempty"`
	CompletedAt          *time.Time `json:"completedAt,omitempty"`
	ChannelStatus        string     `json:"channelStatus,omitempty"`
	WxRefundID           string     `json:"wxRefundId,omitempty"`
}

// CashRefundablePaymentDTO 是一笔已成功支付（现金或微信）的可退余额。可退金额由服务端计算。
type CashRefundablePaymentDTO struct {
	PaymentTransactionID string          `json:"paymentTransactionId"`
	Channel              string          `json:"channel"`
	Amount               int64           `json:"amount"`
	ReservedAmount       int64           `json:"reservedAmount"`
	RefundableAmount     int64           `json:"refundableAmount"`
	Refunds              []CashRefundDTO `json:"refunds"`
}

// OrderCashRefundContextDTO 是从一张订单发起现金退款时的只读结果。
type OrderCashRefundContextDTO struct {
	OrderID                string                     `json:"orderId"`
	OrderNo                string                     `json:"orderNo"`
	Status                 string                     `json:"status"`
	RefundApprovalRequired bool                       `json:"refundApprovalRequired"`
	Payments               []CashRefundablePaymentDTO `json:"payments"`
}

// OrderRefundItemDTO 是订单菜品行在退款视角下的可退情况（已退数量由服务端汇总）。
type OrderRefundItemDTO struct {
	ID               string `json:"id"`
	ProductName      string `json:"productName"`
	SKUName          string `json:"skuName"`
	Status           string `json:"status"`
	Quantity         uint   `json:"quantity"`
	TotalAmount      int64  `json:"totalAmount"`
	RefundedQuantity uint   `json:"refundedQuantity"`
	RefundedAmount   int64  `json:"refundedAmount"`
	RefundableQty    uint   `json:"refundableQuantity"`
}

// OrderRefundContextDTO 是从历史订单发起退款时的只读结果：全部渠道支付与菜品可退数量。
type OrderRefundContextDTO struct {
	OrderID                string                     `json:"orderId"`
	OrderNo                string                     `json:"orderNo"`
	Status                 string                     `json:"status"`
	RefundApprovalRequired bool                       `json:"refundApprovalRequired"`
	Payments               []CashRefundablePaymentDTO `json:"payments"`
	Items                  []OrderRefundItemDTO       `json:"items"`
}

// RefundItemSelectionInput 是部分退款选中的一行菜品（只带行与数量，金额由服务端计算）。
type RefundItemSelectionInput struct {
	OrderItemID string `json:"orderItemId"`
	Quantity    uint   `json:"quantity"`
}

// RequestOrderRefundInput 发起统一退款申请：整单或按菜品部分退款，不提交客户端计算的金额。
type RequestOrderRefundInput struct {
	OrderID              string                     `json:"orderId"`
	PaymentTransactionID string                     `json:"paymentTransactionId"`
	FullRefund           bool                       `json:"fullRefund"`
	Items                []RefundItemSelectionInput `json:"items"`
	Reason               string                     `json:"reason"`
}

// WechatRefundResultDTO 是完成微信退款的结果：退款单与微信侧渠道状态。
type WechatRefundResultDTO struct {
	Refund        CashRefundDTO `json:"refund"`
	OutRefundNo   string        `json:"outRefundNo"`
	WxRefundID    string        `json:"wxRefundId,omitempty"`
	ChannelStatus string        `json:"channelStatus"`
	Idempotent    bool          `json:"idempotent"`
}

// CashRefundPageDTO 是现金退款分页。
type CashRefundPageDTO struct {
	Items    []CashRefundDTO `json:"items"`
	Page     int             `json:"page"`
	PageSize int             `json:"pageSize"`
	Total    int             `json:"total"`
}

// ListCashRefundsInput 是现金退款查询条件。
type ListCashRefundsInput struct {
	Status   string `json:"status,omitempty"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
}

// RequestCashRefundInput 只提交本次申请金额和原因，不提交累计可退合计。
type RequestCashRefundInput struct {
	OrderID              string `json:"orderId"`
	PaymentTransactionID string `json:"paymentTransactionId"`
	Amount               int64  `json:"amount"`
	Reason               string `json:"reason"`
}

// CashRefundResultDTO 是申请或审批后的退款结果。
type CashRefundResultDTO struct {
	Refund     CashRefundDTO `json:"refund"`
	Idempotent bool          `json:"idempotent"`
}

// DecideCashRefundInput 是批准或拒绝一笔待审批退款。拒绝时原因必填。
type DecideCashRefundInput struct {
	RefundID        string `json:"refundId"`
	Approve         bool   `json:"approve"`
	RejectionReason string `json:"rejectionReason,omitempty"`
}

// CompleteCashRefundInput 是在当前班次完成一笔已批准的现金退款。
type CompleteCashRefundInput struct {
	RefundID string `json:"refundId"`
	ShiftID  string `json:"shiftId"`
}

// CashRefundTransactionDTO 是完成退款后的退款流水。对应钱箱流水为负数。
type CashRefundTransactionDTO struct {
	ID      string `json:"id"`
	ShiftID string `json:"shiftId"`
	Amount  int64  `json:"amount"`
	Status  string `json:"status"`
}

// CashRefundCompletionDTO 是完成现金退款的结果。
type CashRefundCompletionDTO struct {
	Refund      CashRefundDTO            `json:"refund"`
	Transaction CashRefundTransactionDTO `json:"transaction"`
	Idempotent  bool                     `json:"idempotent"`
}

// HoldTicketInput 是把当前购物车挂成云端草稿的请求。金额由服务端按已发布菜单计算。
type HoldTicketInput struct {
	OrderType     string          `json:"orderType"`
	SessionID     string          `json:"sessionId,omitempty"`
	PublicationID string          `json:"publicationId"`
	Items         []QuickSaleItem `json:"items"`
	GuestCount    uint            `json:"guestCount"`
	Note          string          `json:"note,omitempty"`
}

// HeldOrderDTO 是一张可取回的草稿挂单。金额单位为分。
type HeldOrderDTO struct {
	ID              string `json:"id"`
	OrderNo         string `json:"orderNo"`
	OrderType       string `json:"orderType"`
	DiningSessionID string `json:"diningSessionId,omitempty"`
	TableID         string `json:"tableId,omitempty"`
	TableCode       string `json:"tableCode,omitempty"`
	GuestCount      uint   `json:"guestCount"`
	ItemCount       uint   `json:"itemCount"`
	TotalAmount     int64  `json:"totalAmount"`
	Note            string `json:"note"`
	CreatedAt       string `json:"createdAt,omitempty"`
}

// HeldOrderListDTO 是当前门店的挂单列表。
type HeldOrderListDTO struct {
	Items []HeldOrderDTO `json:"items"`
}

// OrderHeldDTO 是挂起或恢复后的结果。
type OrderHeldDTO struct {
	OrderID string `json:"orderId"`
	Held    bool   `json:"held"`
}

// PayRecalledOrderInput 是对已取回草稿收款。金额以服务端订单成交价为准。
type PayRecalledOrderInput struct {
	OrderID        string `json:"orderId"`
	ShiftID        string `json:"shiftId"`
	ReceivedAmount int64  `json:"receivedAmount"`
}

// AddOrderItemsInput 是向已有订单加菜的请求。请求里没有单价或应付。
type AddOrderItemsInput struct {
	OrderID string          `json:"orderId"`
	Items   []QuickSaleItem `json:"items"`
}

// AutoRefundDTO 是退菜联动自动退款的结果（后端在已付订单退菜时按原渠道执行）。
type AutoRefundDTO struct {
	Status  string `json:"status"`
	Amount  int64  `json:"amount"`
	Channel string `json:"channel,omitempty"`
	Message string `json:"message,omitempty"`
}

// ReturnOrderItemResultDTO 是退菜结果：重算后的订单详情 + 联动自动退款结果（未触发时为空）。
type ReturnOrderItemResultDTO struct {
	Order      OrderDetailDTO `json:"order"`
	AutoRefund *AutoRefundDTO `json:"autoRefund,omitempty"`
}

// ReturnOrderItemInput 是退菜请求。原因必填；订单已付清时后端会联动自动退款。
type ReturnOrderItemInput struct {
	OrderID  string `json:"orderId"`
	ItemID   string `json:"itemId"`
	Quantity uint   `json:"quantity"`
	Reason   string `json:"reason"`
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

// makeIdempotencyKey 生成用于写操作的幂等键。
func makeIdempotencyKey() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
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

// LoadCashierData 加载收银台所需的已发布菜单、桌台和当前班次等数据。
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

// OpenShift 向云端发起开启收银班次的请求。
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
	err := c.request(ctx, http.MethodPost, apiBasePath+"/stores/"+url.PathEscape(store)+"/shifts", in, "", &out)
	return out, err
}

// rejectPlatformFinanceWrite 拒绝平台管理员写入班次资金相关接口。
func (c *CloudClient) rejectPlatformFinanceWrite() error {
	if c.currentKind() == sessionKindPlatform {
		return fmt.Errorf("平台账号不能登记或核对门店资金。开班、支出、缴款和关班需由门店收银员或管理员在对应门店完成。")
	}
	return nil
}

// requireSelectedStore 确认当前已选择门店，否则返回错误。
func (c *CloudClient) requireSelectedStore() (string, error) {
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return "", fmt.Errorf("请先选择门店")
	}
	return store, nil
}

// ListShifts 向云端发起列出班次的请求。
func (c *CloudClient) ListShifts(ctx context.Context, in ListShiftsInput) (ShiftPageDTO, error) {
	if err := c.rejectPlatformFinanceWrite(); err != nil {
		return ShiftPageDTO{}, fmt.Errorf("平台账号不能直接查询门店班次。请使用门店账号查看班次历史，或先由门店人员完成开班和关班。")
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return ShiftPageDTO{}, err
	}
	if in.Page == 0 {
		in.Page = 1
	}
	if in.PageSize == 0 {
		in.PageSize = 20
	}
	query := url.Values{}
	if in.Status != "" {
		query.Set("status", in.Status)
	}
	query.Set("page", strconv.Itoa(in.Page))
	query.Set("pageSize", strconv.Itoa(in.PageSize))
	var out ShiftPageDTO
	err = c.request(ctx, http.MethodGet, apiBasePath+"/stores/"+url.PathEscape(store)+"/shifts?"+query.Encode(), nil, "", &out)
	if err != nil {
		return ShiftPageDTO{}, err
	}
	if out.Items == nil {
		out.Items = []ShiftDTO{}
	}
	return out, nil
}

// GetShift 向云端发起查询班次详情的请求。
func (c *CloudClient) GetShift(ctx context.Context, shiftID string) (ShiftDetailDTO, error) {
	if err := c.rejectPlatformFinanceWrite(); err != nil {
		return ShiftDetailDTO{}, fmt.Errorf("平台账号不能直接查询门店班次明细。请使用门店账号查看备用金、现金收入、支出、缴款和关班差异。")
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return ShiftDetailDTO{}, err
	}
	shiftID = strings.TrimSpace(shiftID)
	if shiftID == "" {
		return ShiftDetailDTO{}, fmt.Errorf("请选择要查看的班次")
	}
	var out ShiftDetailDTO
	err = c.request(ctx, http.MethodGet, apiBasePath+"/stores/"+url.PathEscape(store)+"/shifts/"+url.PathEscape(shiftID), nil, "", &out)
	if err != nil {
		return ShiftDetailDTO{}, err
	}
	if out.Movements == nil {
		out.Movements = []CashMovementDTO{}
	}
	return out, nil
}

// CreateShiftCashMovement 向云端发起登记班次现金出入的请求。
func (c *CloudClient) CreateShiftCashMovement(ctx context.Context, shiftID string, in CreateShiftCashMovementInput) (CashMovementDTO, error) {
	if err := c.rejectPlatformFinanceWrite(); err != nil {
		return CashMovementDTO{}, err
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return CashMovementDTO{}, err
	}
	shiftID = strings.TrimSpace(shiftID)
	if shiftID == "" {
		return CashMovementDTO{}, fmt.Errorf("请选择要登记的班次")
	}
	var out CashMovementDTO
	err = c.request(ctx, http.MethodPost, apiBasePath+"/stores/"+url.PathEscape(store)+"/shifts/"+url.PathEscape(shiftID)+"/movements", in, "", &out)
	return out, err
}

// CloseShift 向云端发起关闭班次的请求。
func (c *CloudClient) CloseShift(ctx context.Context, shiftID string, in CloseShiftInput) (ShiftDTO, error) {
	if err := c.rejectPlatformFinanceWrite(); err != nil {
		return ShiftDTO{}, err
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return ShiftDTO{}, err
	}
	shiftID = strings.TrimSpace(shiftID)
	if shiftID == "" {
		return ShiftDTO{}, fmt.Errorf("请选择要关闭的班次")
	}
	var out ShiftDTO
	err = c.request(ctx, http.MethodPost, apiBasePath+"/stores/"+url.PathEscape(store)+"/shifts/"+url.PathEscape(shiftID)+"/close", in, "", &out)
	return out, err
}

// ListHandoverCandidates 向云端发起列出交班候选人的请求。
func (c *CloudClient) ListHandoverCandidates(ctx context.Context, shiftID string) ([]HandoverCandidateDTO, error) {
	if err := c.rejectPlatformFinanceWrite(); err != nil {
		return nil, err
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return nil, err
	}
	shiftID = strings.TrimSpace(shiftID)
	if shiftID == "" {
		return nil, fmt.Errorf("请选择要交接的班次")
	}
	var out struct {
		Items []HandoverCandidateDTO `json:"items"`
	}
	err = c.request(ctx, http.MethodGet, apiBasePath+"/stores/"+url.PathEscape(store)+"/shifts/"+url.PathEscape(shiftID)+"/handover-candidates", nil, "", &out)
	if err != nil {
		return nil, err
	}
	if out.Items == nil {
		out.Items = []HandoverCandidateDTO{}
	}
	return out.Items, nil
}

// HandoverShift 向云端发起将班次交接给继任者的请求。
func (c *CloudClient) HandoverShift(ctx context.Context, shiftID string, in HandoverShiftInput) (HandoverShiftResultDTO, error) {
	if err := c.rejectPlatformFinanceWrite(); err != nil {
		return HandoverShiftResultDTO{}, err
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return HandoverShiftResultDTO{}, err
	}
	shiftID = strings.TrimSpace(shiftID)
	if shiftID == "" {
		return HandoverShiftResultDTO{}, fmt.Errorf("请选择要交接的班次")
	}
	var out HandoverShiftResultDTO
	err = c.request(ctx, http.MethodPost, apiBasePath+"/stores/"+url.PathEscape(store)+"/shifts/"+url.PathEscape(shiftID)+"/handover", in, "", &out)
	return out, err
}

type DiningAreaDTO struct {
	ID        string `json:"id"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
	Status    uint8  `json:"status"`
}
type DiningSessionDTO struct {
	ID                string `json:"id"`
	TableID           string `json:"tableId"`
	GuestCount        uint   `json:"guestCount"`
	ServiceMode       string `json:"serviceMode"`
	Status            string `json:"status"`
	OpenedAt          string `json:"openedAt"`
	Note              string `json:"note"`
	CookingOrderCount int    `json:"cookingOrderCount"`
	ReadyOrderCount   int    `json:"readyOrderCount"`
	ActiveOrderID     string `json:"activeOrderId,omitempty"`
	ActiveOrderTotal  int64  `json:"activeOrderTotal,omitempty"`
	ActiveOrderStatus string `json:"activeOrderStatus,omitempty"`
	OrderTotal        int64  `json:"orderTotal"`
	PaidAmount        int64  `json:"paidAmount"`
	UnpaidAmount      int64  `json:"unpaidAmount"`
}
type DiningTableDTO struct {
	ID              string            `json:"id"`
	AreaID          string            `json:"areaId"`
	Code            string            `json:"code"`
	Name            string            `json:"name"`
	Capacity        uint              `json:"capacity"`
	SortOrder       int               `json:"sortOrder"`
	Status          uint8             `json:"status"`
	QrToken         string            `json:"qrToken,omitempty"`
	QrStatus        uint8             `json:"qrStatus"`
	QrScanCount     int64             `json:"qrScanCount"`
	QrLastScannedAt string            `json:"qrLastScannedAt,omitempty"`
	Occupied        bool              `json:"occupied"`
	FloorStatus     string            `json:"floorStatus"`
	OpenSession     *DiningSessionDTO `json:"openSession"`
}
type DiningAreaListDTO struct {
	Items []DiningAreaDTO `json:"items"`
}
type DiningTableListDTO struct {
	Items []DiningTableDTO `json:"items"`
}
type OpenDiningSessionInput struct {
	GuestCount  uint   `json:"guestCount"`
	ServiceMode string `json:"serviceMode"`
	Note        string `json:"note,omitempty"`
}
type CreateDiningAreaInput struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
}
type CreateDiningTableInput struct {
	AreaID    string `json:"areaId,omitempty"`
	Code      string `json:"code,omitempty"`
	Name      string `json:"name,omitempty"`
	Kind      string `json:"kind,omitempty"`
	Capacity  uint   `json:"capacity"`
	SortOrder int    `json:"sortOrder,omitempty"`
}
type UpdateDiningAreaInput struct {
	Code      string `json:"code"`
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
}
type ReorderDiningAreasInput struct {
	AreaIDs []string `json:"areaIds"`
}
type UpdateDiningTableInput struct {
	AreaID    string `json:"areaId"`
	Code      string `json:"code"`
	Name      string `json:"name"`
	Capacity  uint   `json:"capacity"`
	SortOrder int    `json:"sortOrder"`
}
type TableSaleInput struct {
	OrderType        string          `json:"orderType"`
	SessionID        string          `json:"sessionId"`
	PublicationID    string          `json:"publicationId"`
	Items            []QuickSaleItem `json:"items"`
	GuestCount       uint            `json:"guestCount"`
	Note             string          `json:"note,omitempty"`
	ExpectedAmount   int64           `json:"expectedAmount"`
	ActiveOrderID    string          `json:"activeOrderId,omitempty"`
	ActiveOrderTotal int64           `json:"activeOrderTotal"`
	ShiftID          string          `json:"shiftId,omitempty"`
	ReceivedAmount   int64           `json:"receivedAmount"`
	Pay              bool            `json:"pay"`
}

// diningBase 返回当前门店堂食接口的基础路径。
func (c *CloudClient) diningBase() (string, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return "", err
	}
	store, err := c.requireTenantStore()
	if err != nil {
		return "", err
	}
	return apiBasePath + "/stores/" + url.PathEscape(store) + "/dining", nil
}

// ListDiningAreas 向云端发起列出就餐区域的请求。
func (c *CloudClient) ListDiningAreas(ctx context.Context) (DiningAreaListDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningAreaListDTO{}, err
	}
	var out DiningAreaListDTO
	if err = c.request(ctx, http.MethodGet, base+"/areas", nil, "", &out); err != nil {
		return DiningAreaListDTO{}, err
	}
	if out.Items == nil {
		out.Items = []DiningAreaDTO{}
	}
	return out, nil
}

// ListDiningTables 向云端发起列出桌台的请求。
func (c *CloudClient) ListDiningTables(ctx context.Context) (DiningTableListDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningTableListDTO{}, err
	}
	var out DiningTableListDTO
	if err = c.request(ctx, http.MethodGet, base+"/tables", nil, "", &out); err != nil {
		return DiningTableListDTO{}, err
	}
	if out.Items == nil {
		out.Items = []DiningTableDTO{}
	}
	return out, nil
}

// CreateDiningArea 向云端发起创建就餐区域的请求。
func (c *CloudClient) CreateDiningArea(ctx context.Context, in CreateDiningAreaInput) (DiningAreaDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningAreaDTO{}, err
	}
	var out DiningAreaDTO
	err = c.request(ctx, http.MethodPost, base+"/areas", in, "", &out)
	return out, err
}

// CreateDiningTable 向云端发起创建桌台的请求。
func (c *CloudClient) CreateDiningTable(ctx context.Context, in CreateDiningTableInput) (DiningTableDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningTableDTO{}, err
	}
	var out DiningTableDTO
	err = c.request(ctx, http.MethodPost, base+"/tables", in, "", &out)
	return out, err
}

// UpdateDiningArea 向云端发起更新就餐区域编码、名称和排序的请求。
func (c *CloudClient) UpdateDiningArea(ctx context.Context, areaID string, in UpdateDiningAreaInput) (DiningAreaDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningAreaDTO{}, err
	}
	areaID = strings.TrimSpace(areaID)
	in.Code, in.Name = strings.TrimSpace(in.Code), strings.TrimSpace(in.Name)
	if areaID == "" || in.Code == "" || in.Name == "" {
		return DiningAreaDTO{}, fmt.Errorf("请填写区域编码和名称")
	}
	var out DiningAreaDTO
	err = c.request(ctx, http.MethodPut, base+"/areas/"+url.PathEscape(areaID), in, "", &out)
	return out, err
}

// ReorderDiningAreas 向云端发起按给定顺序重排全部就餐区域的请求。
func (c *CloudClient) ReorderDiningAreas(ctx context.Context, in ReorderDiningAreasInput) (DiningAreaListDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningAreaListDTO{}, err
	}
	if len(in.AreaIDs) == 0 {
		return DiningAreaListDTO{}, fmt.Errorf("请按当前区域完整排序")
	}
	var out DiningAreaListDTO
	if err = c.request(ctx, http.MethodPut, base+"/area-order", in, "", &out); err != nil {
		return DiningAreaListDTO{}, err
	}
	if out.Items == nil {
		out.Items = []DiningAreaDTO{}
	}
	return out, nil
}

// SetDiningAreaStatus 向云端发起启用或停用就餐区域的请求。
func (c *CloudClient) SetDiningAreaStatus(ctx context.Context, areaID string, status uint8) (DiningAreaDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningAreaDTO{}, err
	}
	areaID = strings.TrimSpace(areaID)
	if areaID == "" || (status != 1 && status != 2) {
		return DiningAreaDTO{}, fmt.Errorf("请选择要启用或停用的区域")
	}
	var out DiningAreaDTO
	err = c.request(ctx, http.MethodPut, base+"/areas/"+url.PathEscape(areaID)+"/status", map[string]any{"status": status}, "", &out)
	return out, err
}

// UpdateDiningTable 向云端发起更新桌号、名称、容纳人数和所属区域的请求。
func (c *CloudClient) UpdateDiningTable(ctx context.Context, tableID string, in UpdateDiningTableInput) (DiningTableDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningTableDTO{}, err
	}
	tableID = strings.TrimSpace(tableID)
	in.AreaID, in.Code, in.Name = strings.TrimSpace(in.AreaID), strings.TrimSpace(in.Code), strings.TrimSpace(in.Name)
	if tableID == "" || in.AreaID == "" || in.Code == "" || in.Name == "" || in.Capacity == 0 || in.Capacity > 65535 {
		return DiningTableDTO{}, fmt.Errorf("请填写桌号、名称、所属区域和容纳人数")
	}
	var out DiningTableDTO
	err = c.request(ctx, http.MethodPut, base+"/tables/"+url.PathEscape(tableID), in, "", &out)
	return out, err
}

// SetDiningTableStatus 向云端发起启用或停用桌台的请求。
func (c *CloudClient) SetDiningTableStatus(ctx context.Context, tableID string, status uint8) (DiningTableDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningTableDTO{}, err
	}
	tableID = strings.TrimSpace(tableID)
	if tableID == "" || (status != 1 && status != 2) {
		return DiningTableDTO{}, fmt.Errorf("请选择要启用或停用的桌台")
	}
	var out DiningTableDTO
	err = c.request(ctx, http.MethodPut, base+"/tables/"+url.PathEscape(tableID)+"/status", map[string]any{"status": status}, "", &out)
	return out, err
}

// SetTableQRStatus 向云端发起启用或停用桌码的请求（与桌台启停独立）。
func (c *CloudClient) SetTableQRStatus(ctx context.Context, tableID string, status uint8) (DiningTableDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningTableDTO{}, err
	}
	tableID = strings.TrimSpace(tableID)
	if tableID == "" || (status != 1 && status != 2) {
		return DiningTableDTO{}, fmt.Errorf("请选择要启用或停用的桌码")
	}
	var out DiningTableDTO
	err = c.request(ctx, http.MethodPut, base+"/tables/"+url.PathEscape(tableID)+"/qr-status", map[string]any{"status": status}, "", &out)
	return out, err
}

// ResetTableQR 向云端发起重置桌码 token 的请求，旧桌码立即失效。
func (c *CloudClient) ResetTableQR(ctx context.Context, tableID string) (DiningTableDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningTableDTO{}, err
	}
	tableID = strings.TrimSpace(tableID)
	if tableID == "" {
		return DiningTableDTO{}, fmt.Errorf("请选择要重置桌码的桌台")
	}
	var out DiningTableDTO
	err = c.request(ctx, http.MethodPost, base+"/tables/"+url.PathEscape(tableID)+"/qr-reset", nil, "", &out)
	return out, err
}

type TableMiniCodeDTO struct {
	ContentType string `json:"contentType"`
	ImageBase64 string `json:"imageBase64"`
}

// GetTableMiniCode 向云端获取桌台的小程序码图片（微信服务端接口生成）。
// version 指定小程序码版本（release / trial / develop），为空时用服务端配置的默认版本。
func (c *CloudClient) GetTableMiniCode(ctx context.Context, tableID, version string) (TableMiniCodeDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return TableMiniCodeDTO{}, err
	}
	tableID = strings.TrimSpace(tableID)
	if tableID == "" {
		return TableMiniCodeDTO{}, fmt.Errorf("请选择要生成桌码的桌台")
	}
	path := base + "/tables/" + url.PathEscape(tableID) + "/mini-code"
	if version = strings.TrimSpace(version); version != "" {
		query := url.Values{}
		query.Set("version", version)
		path += "?" + query.Encode()
	}
	var out TableMiniCodeDTO
	err = c.request(ctx, http.MethodGet, path, nil, "", &out)
	return out, err
}

// OpenDiningSession 向云端发起开启桌台就餐会话的请求。
func (c *CloudClient) OpenDiningSession(ctx context.Context, tableID string, in OpenDiningSessionInput) (DiningSessionDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningSessionDTO{}, err
	}
	tableID = strings.TrimSpace(tableID)
	if tableID == "" || in.GuestCount == 0 || (in.ServiceMode != "dine_in" && in.ServiceMode != "takeaway") {
		return DiningSessionDTO{}, fmt.Errorf("请选择堂食或打包，并填写就餐人数")
	}
	var out DiningSessionDTO
	err = c.request(ctx, http.MethodPost, base+"/tables/"+url.PathEscape(tableID)+"/sessions", in, "", &out)
	return out, err
}

// CloseDiningSession 向云端发起关闭桌台就餐会话的请求。
func (c *CloudClient) CloseDiningSession(ctx context.Context, sessionID string) (DiningSessionDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningSessionDTO{}, err
	}
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return DiningSessionDTO{}, fmt.Errorf("请选择要关闭的桌台")
	}
	var out DiningSessionDTO
	err = c.request(ctx, http.MethodPost, base+"/sessions/"+url.PathEscape(sessionID)+"/close", map[string]any{}, "", &out)
	return out, err
}

// TransferDiningSession 向云端发起转台请求：把会话整体移到目标空闲桌台。
func (c *CloudClient) TransferDiningSession(ctx context.Context, sessionID, targetTableID string) (DiningSessionDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningSessionDTO{}, err
	}
	sessionID = strings.TrimSpace(sessionID)
	targetTableID = strings.TrimSpace(targetTableID)
	if sessionID == "" || targetTableID == "" {
		return DiningSessionDTO{}, fmt.Errorf("请选择要转台的桌台和目标桌台")
	}
	var out DiningSessionDTO
	err = c.request(ctx, http.MethodPost, base+"/sessions/"+url.PathEscape(sessionID)+"/transfer", map[string]any{"targetTableId": targetTableID}, "", &out)
	return out, err
}

// MergeDiningSession 向云端发起并台请求：把源会话未结束订单合并到目标桌台会话。
func (c *CloudClient) MergeDiningSession(ctx context.Context, sessionID, targetTableID string) (DiningSessionDTO, error) {
	base, err := c.diningBase()
	if err != nil {
		return DiningSessionDTO{}, err
	}
	sessionID = strings.TrimSpace(sessionID)
	targetTableID = strings.TrimSpace(targetTableID)
	if sessionID == "" || targetTableID == "" {
		return DiningSessionDTO{}, fmt.Errorf("请选择要并台的桌台和目标桌台")
	}
	var out DiningSessionDTO
	err = c.request(ctx, http.MethodPost, base+"/sessions/"+url.PathEscape(sessionID)+"/merge", map[string]any{"targetTableId": targetTableID}, "", &out)
	return out, err
}

// GetOrder 向云端发起查询订单详情的请求。
func (c *CloudClient) GetOrder(ctx context.Context, orderID string) (OrderDetailDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return OrderDetailDTO{}, err
	}
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return OrderDetailDTO{}, fmt.Errorf("请先选择门店")
	}
	orderID = strings.TrimSpace(orderID)
	if orderID == "" {
		return OrderDetailDTO{}, fmt.Errorf("请选择订单")
	}
	var out OrderDetailDTO
	err := c.request(ctx, http.MethodGet, apiBasePath+"/stores/"+url.PathEscape(store)+"/orders/"+url.PathEscape(orderID), nil, "", &out)
	normalizeOrderDetail(&out)
	return out, err
}

// ListOrders 按当前门店分页查询历史订单。筛选条件交给已有的订单列表接口，不另建查询。
func (c *CloudClient) ListOrders(ctx context.Context, in ListOrdersInput) (OrderPageDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return OrderPageDTO{}, err
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return OrderPageDTO{}, err
	}
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.PageSize <= 0 {
		in.PageSize = 20
	}
	if in.PageSize > 100 {
		return OrderPageDTO{}, fmt.Errorf("每页条数不能超过 100")
	}
	query := url.Values{}
	setQuery := func(key, value string) {
		value = strings.TrimSpace(value)
		if value != "" {
			query.Set(key, value)
		}
	}
	setQuery("orderNo", in.OrderNo)
	setQuery("createdFrom", in.CreatedFrom)
	setQuery("createdTo", in.CreatedTo)
	setQuery("businessDay", in.BusinessDay)
	setQuery("status", in.Status)
	setQuery("payment", in.Payment)
	setQuery("cashierId", in.CashierID)
	setQuery("tableId", in.TableID)
	setQuery("sessionId", in.SessionID)
	setQuery("source", in.Source)
	setQuery("acceptance", in.Acceptance)
	if in.Incomplete {
		query.Set("incomplete", "true")
	}
	switch strings.TrimSpace(in.Held) {
	case "true", "false", "1", "0":
		query.Set("held", strings.TrimSpace(in.Held))
	}
	query.Set("page", strconv.Itoa(in.Page))
	query.Set("pageSize", strconv.Itoa(in.PageSize))
	var out OrderPageDTO
	err = c.request(ctx, http.MethodGet, apiBasePath+"/stores/"+url.PathEscape(store)+"/orders?"+query.Encode(), nil, "", &out)
	if err != nil {
		return OrderPageDTO{}, err
	}
	if out.Items == nil {
		out.Items = []OrderSummaryDTO{}
	}
	return out, nil
}

// OrderAcceptanceDTO 是扫码订单接单或拒单的结果。金额不在这里。
type OrderAcceptanceDTO struct {
	OrderID          string `json:"orderId"`
	AcceptanceStatus string `json:"acceptanceStatus"`
	Status           string `json:"status"`
	RejectReason     string `json:"rejectReason,omitempty"`
	Idempotent       bool   `json:"idempotent"`
}

// DecideOrderAcceptance 向云端提交扫码订单的接单或拒单。每次调用使用新的幂等键。
func (c *CloudClient) DecideOrderAcceptance(ctx context.Context, orderID, decision, reason string) (OrderAcceptanceDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return OrderAcceptanceDTO{}, err
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return OrderAcceptanceDTO{}, err
	}
	orderID = strings.TrimSpace(orderID)
	decision = strings.TrimSpace(decision)
	reason = strings.TrimSpace(reason)
	if orderID == "" {
		return OrderAcceptanceDTO{}, fmt.Errorf("请选择订单")
	}
	if decision != "accept" && decision != "reject" {
		return OrderAcceptanceDTO{}, fmt.Errorf("接单决定无效")
	}
	if decision == "reject" && reason == "" {
		return OrderAcceptanceDTO{}, fmt.Errorf("请填写拒单原因")
	}
	key, err := makeIdempotencyKey()
	if err != nil {
		return OrderAcceptanceDTO{}, err
	}
	var out OrderAcceptanceDTO
	err = c.request(ctx, http.MethodPost, apiBasePath+"/stores/"+url.PathEscape(store)+"/orders/"+url.PathEscape(orderID)+"/acceptance", map[string]string{"decision": decision, "reason": reason}, key, &out)
	return out, err
}

// normalizeOrderDetail 保证详情里的列表字段不为 null，方便页面分开展示。
func normalizeOrderDetail(out *OrderDetailDTO) {
	if out.Items == nil {
		out.Items = []OrderLineDTO{}
	}
	if out.Payment.Payments == nil {
		out.Payment.Payments = []OrderPaymentViewDTO{}
	}
	if out.Refund.Refunds == nil {
		out.Refund.Refunds = []CashRefundDTO{}
	}
	if out.Events == nil {
		out.Events = []OrderTimelineEventDTO{}
	}
	if out.Returns == nil {
		out.Returns = []OrderItemReturnDTO{}
	}
}

// SubmitTableOrder 向云端发起提交桌台订单并结账的请求。
func (c *CloudClient) SubmitTableOrder(ctx context.Context, in TableSaleInput) (QuickSaleResultDTO, error) {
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
	if in.OrderType != "dine_in" && in.OrderType != "takeaway" {
		return QuickSaleResultDTO{}, fmt.Errorf("桌台订单只能是堂食或外带")
	}
	if in.OrderType == "dine_in" && strings.TrimSpace(in.SessionID) == "" {
		return QuickSaleResultDTO{}, fmt.Errorf("堂食必须绑定已开台桌台")
	}
	if in.SessionID == "" {
		return QuickSaleResultDTO{}, fmt.Errorf("请先开台，再点单")
	}
	if len(in.Items) > 0 && in.PublicationID == "" {
		return QuickSaleResultDTO{}, fmt.Errorf("请确认门店已发布菜单")
	}
	if len(in.Items) == 0 && in.ActiveOrderID == "" {
		return QuickSaleResultDTO{}, fmt.Errorf("请先添加商品")
	}
	if in.Pay && in.ShiftID == "" {
		return QuickSaleResultDTO{}, fmt.Errorf("请先开班")
	}
	if in.GuestCount == 0 {
		in.GuestCount = 1
	}
	fingerprint, err := saleFingerprint(in, "expectedAmount", "receivedAmount", "activeOrderTotal")
	if err != nil {
		return QuickSaleResultDTO{}, err
	}
	c.mu.Lock()
	pending := c.pendingTableSale
	if pending != nil && pending.fingerprint != fingerprint {
		c.mu.Unlock()
		return QuickSaleResultDTO{}, fmt.Errorf("上一笔桌台订单尚未确认，请重试同一笔交易后再开始新订单")
	}
	if pending == nil {
		orderKey, keyErr := makeIdempotencyKey()
		if keyErr != nil {
			c.mu.Unlock()
			return QuickSaleResultDTO{}, keyErr
		}
		pending = &pendingTableSale{fingerprint: fingerprint, orderKey: orderKey}
		c.pendingTableSale = pending
	}
	c.mu.Unlock()

	orderPath := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/checkout"
	body := map[string]any{"orderType": in.OrderType, "sessionId": in.SessionID, "publicationId": in.PublicationID, "guestCount": in.GuestCount, "note": in.Note, "items": in.Items, "activeOrderId": in.ActiveOrderID, "shiftId": in.ShiftID, "receivedAmount": in.ReceivedAmount, "pay": in.Pay}
	var result QuickSaleResultDTO
	for attempt := 0; attempt < 3; attempt++ {
		result = QuickSaleResultDTO{}
		err = c.request(ctx, http.MethodPost, orderPath, body, pending.orderKey, &result)
		if err == nil || !retryableCheckout(err) || attempt == 2 {
			break
		}
		timer := time.NewTimer(checkoutBackoff(attempt))
		select {
		case <-ctx.Done():
			timer.Stop()
			return QuickSaleResultDTO{}, ctx.Err()
		case <-timer.C:
		}
	}
	if err != nil {
		return QuickSaleResultDTO{}, err
	}
	result.IdempotencyKey = pending.orderKey
	c.mu.Lock()
	c.pendingTableSale = nil
	c.mu.Unlock()
	return result, nil
}

// retryableCheckout 判断结账请求是否因瞬时错误而可以重试。
func retryableCheckout(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.Code == 10500 || apiErr.Code == 10006
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	text := err.Error()
	return strings.Contains(text, "connection reset") || strings.Contains(text, "broken pipe")
}

// definitiveAPIError 判断云端是否明确拒绝了这次请求，从而可以释放幂等键。
func definitiveAPIError(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && !retryableCheckout(err)
}

// postIdempotent 为加菜或退菜保留同一把幂等键，并在瞬时失败时重试。明确的业务错误会释放这把键。
func (c *CloudClient) postIdempotent(ctx context.Context, slot **pendingMutation, fingerprint, busy, path string, body any, dest any) error {
	c.mu.Lock()
	current := *slot
	if current != nil && current.fingerprint != fingerprint {
		c.mu.Unlock()
		return errors.New(busy)
	}
	if current == nil {
		key, err := makeIdempotencyKey()
		if err != nil {
			c.mu.Unlock()
			return err
		}
		current = &pendingMutation{fingerprint: fingerprint, key: key}
		*slot = current
	}
	key := current.key
	c.mu.Unlock()

	var err error
	for attempt := 0; attempt < 3; attempt++ {
		err = c.request(ctx, http.MethodPost, path, body, key, dest)
		if err == nil || !retryableCheckout(err) || attempt == 2 {
			break
		}
		timer := time.NewTimer(checkoutBackoff(attempt))
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	if err == nil || definitiveAPIError(err) {
		c.mu.Lock()
		if *slot != nil && (*slot).fingerprint == fingerprint {
			*slot = nil
		}
		c.mu.Unlock()
	}
	return err
}

// checkoutBackoff 计算结账重试的等待时间。
func checkoutBackoff(attempt int) time.Duration {
	base := 200 * time.Millisecond
	for i := 0; i < attempt; i++ {
		base *= 2
	}
	if base > 2*time.Second {
		base = 2 * time.Second
	}
	span := int64(base/2) + 1
	jitter := time.Duration(time.Now().UnixNano() % span)
	return base + jitter
}

// QuoteOrder 按已发布菜单向云端试算成交价，不创建订单、不收款。
func (c *CloudClient) QuoteOrder(ctx context.Context, in QuoteOrderInput) (QuoteOrderDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return QuoteOrderDTO{}, err
	}
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return QuoteOrderDTO{}, fmt.Errorf("请先选择门店")
	}
	if len(in.Items) == 0 {
		return QuoteOrderDTO{}, fmt.Errorf("请先添加商品")
	}
	var out QuoteOrderDTO
	err := c.request(ctx, http.MethodPost, apiBasePath+"/stores/"+url.PathEscape(store)+"/orders/quote", in, "", &out)
	if err != nil {
		return QuoteOrderDTO{}, err
	}
	if out.Lines == nil {
		out.Lines = []QuoteLineDTO{}
	}
	return out, nil
}

// saleFingerprint 生成不含客户端金额的交易指纹，实收修正可以复用同一笔未完成结账。
func saleFingerprint(in any, ignore ...string) (string, error) {
	raw, err := json.Marshal(in)
	if err != nil {
		return "", err
	}
	payload := map[string]json.RawMessage{}
	if err = json.Unmarshal(raw, &payload); err != nil {
		return "", err
	}
	for _, key := range ignore {
		delete(payload, key)
	}
	keys := make([]string, 0, len(payload))
	for key := range payload {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var buf bytes.Buffer
	buf.WriteByte('{')
	for index, key := range keys {
		if index > 0 {
			buf.WriteByte(',')
		}
		encodedKey, keyErr := json.Marshal(key)
		if keyErr != nil {
			return "", keyErr
		}
		buf.Write(encodedKey)
		buf.WriteByte(':')
		buf.Write(payload[key])
	}
	buf.WriteByte('}')
	return buf.String(), nil
}

// CheckoutQuickSale 向云端提交快餐结账请求，失败时按幂等键重试。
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
	orderType := strings.TrimSpace(in.OrderType)
	if orderType == "" {
		orderType = "quick_sale"
	}
	if orderType == "dine_in" {
		return QuickSaleResultDTO{}, fmt.Errorf("堂食必须绑定已开台桌台")
	}
	if orderType != "quick_sale" && orderType != "takeaway" {
		return QuickSaleResultDTO{}, fmt.Errorf("柜台订单只能是外带或快速收银")
	}
	if in.PublicationID == "" || len(in.Items) == 0 || in.ShiftID == "" {
		return QuickSaleResultDTO{}, fmt.Errorf("缺少下单所需的发布菜单、商品明细或班次信息")
	}
	if in.ReceivedAmount < 0 {
		return QuickSaleResultDTO{}, fmt.Errorf("实收金额无效")
	}
	if in.GuestCount == 0 {
		in.GuestCount = 1
	}
	fingerprint, err := saleFingerprint(in, "expectedAmount", "receivedAmount")
	if err != nil {
		return QuickSaleResultDTO{}, err
	}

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

	orderPath := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders"
	if pending.order.ID == "" {
		var created OrderCreateDTO
		body := map[string]any{"orderType": orderType, "publicationId": in.PublicationID, "guestCount": in.GuestCount, "note": in.Note, "items": in.Items}
		if err = c.request(ctx, http.MethodPost, orderPath, body, pending.orderKey, &created); err != nil {
			return QuickSaleResultDTO{}, err
		}
		pending.order = created.Order
	}
	if pending.order.TotalAmount <= 0 {
		return QuickSaleResultDTO{}, fmt.Errorf("服务端成交价无效")
	}
	if in.ReceivedAmount < pending.order.TotalAmount {
		return QuickSaleResultDTO{}, fmt.Errorf("实收金额不能少于成交价 %d", pending.order.TotalAmount)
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

// ListHeldOrders 查询当前门店仍可取回的草稿挂单。
func (c *CloudClient) ListHeldOrders(ctx context.Context) (HeldOrderListDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return HeldOrderListDTO{}, err
	}
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return HeldOrderListDTO{}, fmt.Errorf("请先选择门店")
	}
	var out HeldOrderListDTO
	err := c.request(ctx, http.MethodGet, apiBasePath+"/stores/"+url.PathEscape(store)+"/orders/held", nil, "", &out)
	if out.Items == nil {
		out.Items = []HeldOrderDTO{}
	}
	return out, err
}

// HoldTicket 按已发布菜单创建草稿并挂起。堂食必须带已开台桌台，快速收银不能带桌台。
func (c *CloudClient) HoldTicket(ctx context.Context, in HoldTicketInput) (HeldOrderDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return HeldOrderDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return HeldOrderDTO{}, fmt.Errorf("请先选择门店")
	}
	in.OrderType = strings.TrimSpace(in.OrderType)
	in.SessionID = strings.TrimSpace(in.SessionID)
	in.PublicationID = strings.TrimSpace(in.PublicationID)
	in.Note = strings.TrimSpace(in.Note)
	switch in.OrderType {
	case "dine_in":
		if in.SessionID == "" {
			return HeldOrderDTO{}, fmt.Errorf("堂食必须绑定已开台桌台")
		}
	case "takeaway":
	case "quick_sale":
		if in.SessionID != "" {
			return HeldOrderDTO{}, fmt.Errorf("快速收银不能绑定桌台")
		}
	default:
		return HeldOrderDTO{}, fmt.Errorf("就餐方式无效")
	}
	if in.PublicationID == "" || len(in.Items) == 0 {
		return HeldOrderDTO{}, fmt.Errorf("请先添加商品")
	}
	if in.GuestCount == 0 {
		in.GuestCount = 1
	}
	fingerprint, err := saleFingerprint(in)
	if err != nil {
		return HeldOrderDTO{}, err
	}
	c.mu.Lock()
	pending := c.pendingHold
	if pending != nil && pending.fingerprint != fingerprint {
		c.mu.Unlock()
		return HeldOrderDTO{}, fmt.Errorf("上一笔挂单尚未确认，请重试同一笔交易后再开始新挂单")
	}
	if pending == nil {
		orderKey, keyErr := makeIdempotencyKey()
		if keyErr != nil {
			c.mu.Unlock()
			return HeldOrderDTO{}, keyErr
		}
		pending = &pendingHold{fingerprint: fingerprint, orderKey: orderKey}
		c.pendingHold = pending
	}
	c.mu.Unlock()

	orderPath := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders"
	if !pending.created {
		var created struct {
			Order struct {
				ID              string `json:"id"`
				OrderNo         string `json:"orderNo"`
				OrderType       string `json:"orderType"`
				DiningSessionID string `json:"diningSessionId"`
				GuestCount      uint   `json:"guestCount"`
				TotalAmount     int64  `json:"totalAmount"`
				Note            string `json:"note"`
				Items           []struct {
					ID string `json:"id"`
				} `json:"items"`
			} `json:"order"`
		}
		body := map[string]any{"orderType": in.OrderType, "publicationId": in.PublicationID, "guestCount": in.GuestCount, "note": in.Note, "items": in.Items}
		if in.SessionID != "" {
			body["sessionId"] = in.SessionID
		}
		if err = c.request(ctx, http.MethodPost, orderPath, body, pending.orderKey, &created); err != nil {
			return HeldOrderDTO{}, err
		}
		pending.order = HeldOrderDTO{ID: created.Order.ID, OrderNo: created.Order.OrderNo, OrderType: created.Order.OrderType, DiningSessionID: created.Order.DiningSessionID, GuestCount: created.Order.GuestCount, ItemCount: uint(len(created.Order.Items)), TotalAmount: created.Order.TotalAmount, Note: created.Order.Note}
		pending.created = true
	}
	if _, err = c.SetOrderHeld(ctx, pending.order.ID, true); err != nil {
		return HeldOrderDTO{}, err
	}
	result := pending.order
	c.mu.Lock()
	c.pendingHold = nil
	c.mu.Unlock()
	return result, nil
}

// RecallTicket 取消挂起并返回订单详情，便于收银台按服务端成交价收款。
func (c *CloudClient) RecallTicket(ctx context.Context, orderID string) (OrderDetailDTO, error) {
	orderID = strings.TrimSpace(orderID)
	if orderID == "" {
		return OrderDetailDTO{}, fmt.Errorf("请选择挂单")
	}
	if _, err := c.SetOrderHeld(ctx, orderID, false); err != nil {
		return OrderDetailDTO{}, err
	}
	return c.GetOrder(ctx, orderID)
}

// SetOrderHeld 挂起或恢复一张草稿订单。订单已经处于目标状态时视为成功。
func (c *CloudClient) SetOrderHeld(ctx context.Context, orderID string, held bool) (OrderHeldDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return OrderHeldDTO{}, err
	}
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return OrderHeldDTO{}, fmt.Errorf("请先选择门店")
	}
	orderID = strings.TrimSpace(orderID)
	if orderID == "" {
		return OrderHeldDTO{}, fmt.Errorf("请选择订单")
	}
	var out OrderHeldDTO
	err := c.request(ctx, http.MethodPatch, apiBasePath+"/stores/"+url.PathEscape(store)+"/orders/"+url.PathEscape(orderID)+"/held", map[string]any{"held": held}, "", &out)
	if err != nil {
		if heldStateAlreadyApplied(err) {
			return OrderHeldDTO{OrderID: orderID, Held: held}, nil
		}
		return OrderHeldDTO{}, err
	}
	return out, nil
}

// payableOrderStatus 判断订单是否可以按服务端成交价现金收款。草稿要先确认。
func payableOrderStatus(status string) bool {
	return status == "confirmed" || status == "preparing" || status == "ready"
}

// PayRecalledOrder 按服务端成交价现金收取一张已取回的柜台订单，不另建订单。草稿会先确认，已确认、制作中或已出餐的订单直接收款。
func (c *CloudClient) PayRecalledOrder(ctx context.Context, in PayRecalledOrderInput) (QuickSaleResultDTO, error) {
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
	in.OrderID = strings.TrimSpace(in.OrderID)
	in.ShiftID = strings.TrimSpace(in.ShiftID)
	if in.OrderID == "" || in.ShiftID == "" {
		return QuickSaleResultDTO{}, fmt.Errorf("请选择已取回的订单和当前班次")
	}
	if in.ReceivedAmount < 0 {
		return QuickSaleResultDTO{}, fmt.Errorf("实收金额无效")
	}
	detail, err := c.GetOrder(ctx, in.OrderID)
	if err != nil {
		return QuickSaleResultDTO{}, err
	}
	if detail.TotalAmount <= 0 {
		return QuickSaleResultDTO{}, fmt.Errorf("服务端成交价无效")
	}
	if in.ReceivedAmount < detail.TotalAmount {
		return QuickSaleResultDTO{}, fmt.Errorf("实收金额不能少于成交价 %d", detail.TotalAmount)
	}
	c.mu.Lock()
	pending := c.pendingRecallPay
	if pending != nil && pending.orderID != in.OrderID {
		c.mu.Unlock()
		return QuickSaleResultDTO{}, fmt.Errorf("上一笔取单收款尚未确认，请重试同一笔交易后再开始新订单")
	}
	if pending == nil {
		paymentKey, keyErr := makeIdempotencyKey()
		if keyErr != nil {
			c.mu.Unlock()
			return QuickSaleResultDTO{}, keyErr
		}
		pending = &pendingRecallPay{orderID: in.OrderID, paymentKey: paymentKey}
		c.pendingRecallPay = pending
	}
	c.mu.Unlock()
	orderPath := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/" + url.PathEscape(in.OrderID)
	switch detail.Status {
	case "draft":
		if !pending.confirmed {
			pending.confirmationAttempted = true
			var transition TransitionDTO
			if err = c.request(ctx, http.MethodPatch, orderPath+"/status", map[string]string{"status": "confirmed"}, "", &transition); err != nil {
				var apiErr *APIError
				if !errors.As(err, &apiErr) || apiErr.Status != http.StatusConflict {
					return QuickSaleResultDTO{}, err
				}
				detail, err = c.GetOrder(ctx, in.OrderID)
				if err != nil {
					return QuickSaleResultDTO{}, err
				}
				if !payableOrderStatus(detail.Status) {
					return QuickSaleResultDTO{}, fmt.Errorf("订单当前不可支付")
				}
			}
			pending.confirmed = true
		}
	case "confirmed", "preparing", "ready":
		pending.confirmed = true
	default:
		return QuickSaleResultDTO{}, fmt.Errorf("订单当前不可支付")
	}
	var payment PaymentResultDTO
	paymentBody := map[string]any{"shiftId": in.ShiftID, "amount": detail.TotalAmount, "receivedAmount": in.ReceivedAmount}
	if err = c.request(ctx, http.MethodPost, orderPath+"/payments/cash", paymentBody, pending.paymentKey, &payment); err != nil {
		return QuickSaleResultDTO{}, err
	}
	c.mu.Lock()
	c.pendingRecallPay = nil
	c.mu.Unlock()
	paidStatus := detail.Status
	if paidStatus == "draft" {
		paidStatus = "confirmed"
	}
	return QuickSaleResultDTO{Order: OrderDTO{ID: detail.ID, TotalAmount: detail.TotalAmount, Status: paidStatus}, Payment: payment.Payment, IdempotencyKey: pending.paymentKey}, nil
}

// AddOrderItems 按幂等键向已有订单加菜。成交价由服务端按该订单的已发布菜单重算，不采用客户端合计。
func (c *CloudClient) AddOrderItems(ctx context.Context, in AddOrderItemsInput) (OrderDetailDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return OrderDetailDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return OrderDetailDTO{}, fmt.Errorf("请先选择门店")
	}
	in.OrderID = strings.TrimSpace(in.OrderID)
	if in.OrderID == "" || len(in.Items) == 0 {
		return OrderDetailDTO{}, fmt.Errorf("请选择订单并添加商品")
	}
	fingerprint, err := saleFingerprint(in)
	if err != nil {
		return OrderDetailDTO{}, err
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/" + url.PathEscape(in.OrderID) + "/items"
	if err = c.postIdempotent(ctx, &c.pendingAdd, fingerprint, "上一笔加菜尚未确认，请重试同一笔后再开始新的加菜", path, map[string]any{"items": in.Items}, nil); err != nil {
		return OrderDetailDTO{}, err
	}
	return c.GetOrder(ctx, in.OrderID)
}

// ReturnOrderItem 按幂等键退回指定数量并记录原因，然后读取服务端重算后的订单。
// 已付订单退菜时后端联动自动退款，结果在 AutoRefund 中带回供界面提示。
func (c *CloudClient) ReturnOrderItem(ctx context.Context, in ReturnOrderItemInput) (ReturnOrderItemResultDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return ReturnOrderItemResultDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return ReturnOrderItemResultDTO{}, fmt.Errorf("请先选择门店")
	}
	in.OrderID = strings.TrimSpace(in.OrderID)
	in.ItemID = strings.TrimSpace(in.ItemID)
	in.Reason = strings.TrimSpace(in.Reason)
	if in.OrderID == "" || in.ItemID == "" || in.Quantity == 0 || in.Reason == "" {
		return ReturnOrderItemResultDTO{}, fmt.Errorf("请选择菜品、数量和退菜原因")
	}
	fingerprint, err := saleFingerprint(in)
	if err != nil {
		return ReturnOrderItemResultDTO{}, err
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/" + url.PathEscape(in.OrderID) + "/items/" + url.PathEscape(in.ItemID) + "/returns"
	var raw struct {
		AutoRefund *AutoRefundDTO `json:"autoRefund,omitempty"`
	}
	if err = c.postIdempotent(ctx, &c.pendingReturn, fingerprint, "上一笔退菜尚未确认，请重试同一笔后再开始新的退菜", path, map[string]any{"quantity": in.Quantity, "reason": in.Reason}, &raw); err != nil {
		return ReturnOrderItemResultDTO{}, err
	}
	detail, err := c.GetOrder(ctx, in.OrderID)
	if err != nil {
		return ReturnOrderItemResultDTO{}, err
	}
	return ReturnOrderItemResultDTO{Order: detail, AutoRefund: raw.AutoRefund}, nil
}

// selectedStoreID 返回已选门店。平台会话和未选门店不能做现金退款。
func (c *CloudClient) selectedStoreID() (string, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return "", err
	}
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return "", fmt.Errorf("请先选择门店")
	}
	return store, nil
}

// GetOrderCashRefund 读取一张订单上已成功现金支付的可退余额。可退金额由服务端计算。
func (c *CloudClient) GetOrderCashRefund(ctx context.Context, orderID string) (OrderCashRefundContextDTO, error) {
	store, err := c.selectedStoreID()
	if err != nil {
		return OrderCashRefundContextDTO{}, err
	}
	orderID = strings.TrimSpace(orderID)
	if orderID == "" {
		return OrderCashRefundContextDTO{}, fmt.Errorf("请选择订单")
	}
	var out OrderCashRefundContextDTO
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/" + url.PathEscape(orderID) + "/cash-refunds"
	if err = c.request(ctx, http.MethodGet, path, nil, "", &out); err != nil {
		return OrderCashRefundContextDTO{}, err
	}
	if out.Payments == nil {
		out.Payments = []CashRefundablePaymentDTO{}
	}
	return out, nil
}

// ListCashRefunds 分页查询当前门店的现金退款。未指定状态时服务端只返回待审批和已批准。
func (c *CloudClient) ListCashRefunds(ctx context.Context, in ListCashRefundsInput) (CashRefundPageDTO, error) {
	store, err := c.selectedStoreID()
	if err != nil {
		return CashRefundPageDTO{}, err
	}
	query := url.Values{}
	if status := strings.TrimSpace(in.Status); status != "" {
		query.Set("status", status)
	}
	if in.Page > 0 {
		query.Set("page", strconv.Itoa(in.Page))
	}
	if in.PageSize > 0 {
		query.Set("pageSize", strconv.Itoa(in.PageSize))
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/refunds"
	if encoded := query.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var out CashRefundPageDTO
	if err = c.request(ctx, http.MethodGet, path, nil, "", &out); err != nil {
		return CashRefundPageDTO{}, err
	}
	if out.Items == nil {
		out.Items = []CashRefundDTO{}
	}
	return out, nil
}

// RequestCashRefund 按幂等键从订单发起现金退款申请。请求只带本次金额，不带客户端计算的可退合计。
func (c *CloudClient) RequestCashRefund(ctx context.Context, in RequestCashRefundInput) (CashRefundResultDTO, error) {
	store, err := c.selectedStoreID()
	if err != nil {
		return CashRefundResultDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()
	in.OrderID = strings.TrimSpace(in.OrderID)
	in.PaymentTransactionID = strings.TrimSpace(in.PaymentTransactionID)
	in.Reason = strings.TrimSpace(in.Reason)
	if in.OrderID == "" || in.PaymentTransactionID == "" || in.Amount <= 0 || in.Reason == "" {
		return CashRefundResultDTO{}, fmt.Errorf("请选择订单、现金支付、退款金额和原因")
	}
	fingerprint, err := saleFingerprint(in)
	if err != nil {
		return CashRefundResultDTO{}, err
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/" + url.PathEscape(in.OrderID) + "/refunds/cash"
	var out CashRefundResultDTO
	body := map[string]any{"paymentTransactionId": in.PaymentTransactionID, "amount": in.Amount, "reason": in.Reason}
	if err = c.postIdempotent(ctx, &c.pendingRefundRequest, fingerprint, "上一笔退款申请尚未确认，请重试同一笔后再开始新的申请", path, body, &out); err != nil {
		return CashRefundResultDTO{}, err
	}
	return out, nil
}

// DecideCashRefund 按幂等键批准或拒绝现金退款。拒绝必须填写原因。
func (c *CloudClient) DecideCashRefund(ctx context.Context, in DecideCashRefundInput) (CashRefundResultDTO, error) {
	store, err := c.selectedStoreID()
	if err != nil {
		return CashRefundResultDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()
	in.RefundID = strings.TrimSpace(in.RefundID)
	in.RejectionReason = strings.TrimSpace(in.RejectionReason)
	if in.RefundID == "" || (!in.Approve && in.RejectionReason == "") || (in.Approve && in.RejectionReason != "") {
		return CashRefundResultDTO{}, fmt.Errorf("请选择退款，拒绝时填写原因")
	}
	fingerprint, err := saleFingerprint(in)
	if err != nil {
		return CashRefundResultDTO{}, err
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/refunds/" + url.PathEscape(in.RefundID) + "/decision"
	var out CashRefundResultDTO
	body := map[string]any{"approve": in.Approve, "rejectionReason": in.RejectionReason}
	if err = c.postIdempotent(ctx, &c.pendingRefundDecision, fingerprint, "上一笔退款审批尚未确认，请重试同一笔后再开始新的审批", path, body, &out); err != nil {
		return CashRefundResultDTO{}, err
	}
	return out, nil
}

// CompleteCashRefund 按幂等键在当前班次完成已批准的现金退款。服务端写入钱箱负数流水。
func (c *CloudClient) CompleteCashRefund(ctx context.Context, in CompleteCashRefundInput) (CashRefundCompletionDTO, error) {
	store, err := c.selectedStoreID()
	if err != nil {
		return CashRefundCompletionDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()
	in.RefundID = strings.TrimSpace(in.RefundID)
	in.ShiftID = strings.TrimSpace(in.ShiftID)
	if in.RefundID == "" || in.ShiftID == "" {
		return CashRefundCompletionDTO{}, fmt.Errorf("请选择已批准的退款和当前班次")
	}
	fingerprint, err := saleFingerprint(in)
	if err != nil {
		return CashRefundCompletionDTO{}, err
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/refunds/" + url.PathEscape(in.RefundID) + "/complete"
	var out CashRefundCompletionDTO
	if err = c.postIdempotent(ctx, &c.pendingRefundComplete, fingerprint, "上一笔退款完成尚未确认，请重试同一笔后再完成其他退款", path, map[string]any{"shiftId": in.ShiftID}, &out); err != nil {
		return CashRefundCompletionDTO{}, err
	}
	return out, nil
}

// GetOrderRefundContext 读取一张订单的退款上下文：全部渠道已成功支付的可退余额与菜品可退数量。
func (c *CloudClient) GetOrderRefundContext(ctx context.Context, orderID string) (OrderRefundContextDTO, error) {
	store, err := c.selectedStoreID()
	if err != nil {
		return OrderRefundContextDTO{}, err
	}
	orderID = strings.TrimSpace(orderID)
	if orderID == "" {
		return OrderRefundContextDTO{}, fmt.Errorf("请选择订单")
	}
	var out OrderRefundContextDTO
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/" + url.PathEscape(orderID) + "/refund-context"
	if err = c.request(ctx, http.MethodGet, path, nil, "", &out); err != nil {
		return OrderRefundContextDTO{}, err
	}
	if out.Payments == nil {
		out.Payments = []CashRefundablePaymentDTO{}
	}
	if out.Items == nil {
		out.Items = []OrderRefundItemDTO{}
	}
	return out, nil
}

// RequestOrderRefund 按幂等键发起统一退款申请（整单或按菜品）。只提交选择，不提交客户端计算的金额。
func (c *CloudClient) RequestOrderRefund(ctx context.Context, in RequestOrderRefundInput) (CashRefundResultDTO, error) {
	store, err := c.selectedStoreID()
	if err != nil {
		return CashRefundResultDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()
	in.OrderID = strings.TrimSpace(in.OrderID)
	in.PaymentTransactionID = strings.TrimSpace(in.PaymentTransactionID)
	in.Reason = strings.TrimSpace(in.Reason)
	if in.OrderID == "" || in.PaymentTransactionID == "" || in.Reason == "" || (!in.FullRefund && len(in.Items) == 0) {
		return CashRefundResultDTO{}, fmt.Errorf("请选择订单、支付、退款菜品和原因")
	}
	fingerprint, err := saleFingerprint(in)
	if err != nil {
		return CashRefundResultDTO{}, err
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/" + url.PathEscape(in.OrderID) + "/refunds"
	var out CashRefundResultDTO
	body := map[string]any{"paymentTransactionId": in.PaymentTransactionID, "fullRefund": in.FullRefund, "items": in.Items, "reason": in.Reason}
	if err = c.postIdempotent(ctx, &c.pendingRefundRequest, fingerprint, "上一笔退款申请尚未确认，请重试同一笔后再开始新的申请", path, body, &out); err != nil {
		return CashRefundResultDTO{}, err
	}
	return out, nil
}

// CompleteWechatRefund 按幂等键完成已批准的微信退款，服务端调微信退款接口原路退回。
func (c *CloudClient) CompleteWechatRefund(ctx context.Context, refundID string) (WechatRefundResultDTO, error) {
	store, err := c.selectedStoreID()
	if err != nil {
		return WechatRefundResultDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()
	refundID = strings.TrimSpace(refundID)
	if refundID == "" {
		return WechatRefundResultDTO{}, fmt.Errorf("请选择已批准的退款")
	}
	fingerprint, err := saleFingerprint(struct{ RefundID string }{refundID})
	if err != nil {
		return WechatRefundResultDTO{}, err
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/refunds/" + url.PathEscape(refundID) + "/complete-wechat"
	var out WechatRefundResultDTO
	if err = c.postIdempotent(ctx, &c.pendingRefundComplete, fingerprint, "上一笔退款完成尚未确认，请重试同一笔后再完成其他退款", path, map[string]any{}, &out); err != nil {
		return WechatRefundResultDTO{}, err
	}
	return out, nil
}

// QuickOrderDTO 是快速收银金额单的桌面视图。
type QuickOrderDTO struct {
	ID          string    `json:"id"`
	OrderNo     string    `json:"orderNo"`
	Status      string    `json:"status"`
	TotalAmount int64     `json:"totalAmount"`
	CreatedAt   time.Time `json:"createdAt"`
	Idempotent  bool      `json:"idempotent"`
}

// CreateQuickOrderInput 是创建快速收银金额单的桥接入参（金额单位为分）。
type CreateQuickOrderInput struct {
	Amount int64  `json:"amount"`
	Note   string `json:"note"`
}

// CreateQuickOrder 向云端创建快速收银金额单：无菜品明细，落单即已确认可支付。
func (c *CloudClient) CreateQuickOrder(ctx context.Context, in CreateQuickOrderInput) (QuickOrderDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return QuickOrderDTO{}, err
	}
	store, err := c.selectedStoreID()
	if err != nil {
		return QuickOrderDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()
	if in.Amount <= 0 {
		return QuickOrderDTO{}, fmt.Errorf("请输入收款金额")
	}
	fingerprint, err := saleFingerprint(in)
	if err != nil {
		return QuickOrderDTO{}, err
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/quick-orders"
	var out QuickOrderDTO
	if err = c.postIdempotent(ctx, &c.pendingQuickOrder, fingerprint, "上一笔快速收款尚未确认，请重试同一笔后再开始新的收款", path, in, &out); err != nil {
		return QuickOrderDTO{}, err
	}
	return out, nil
}

// WechatMicropayResultDTO 是付款码收款的桌面视图：发起与查单共用。
// Status 取值 processing / succeeded / failed / closed。
type WechatMicropayResultDTO struct {
	PaymentIntentID  string `json:"paymentIntentId"`
	PaymentAttemptID string `json:"paymentAttemptId"`
	OutTradeNo       string `json:"outTradeNo"`
	Amount           int64  `json:"amount"`
	Status           string `json:"status"`
	FailureReason    string `json:"failureReason,omitempty"`
}

// CreateWechatMicropayPayment 向云端提交付款码收款。付款码是一次性凭证，
// 本方法不做自动重试：网络结果未知时服务端尝试保持处理中，用查单接口确认，
// 避免同一付款码被重复提交。
func (c *CloudClient) CreateWechatMicropayPayment(ctx context.Context, orderID, authCode string) (WechatMicropayResultDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return WechatMicropayResultDTO{}, err
	}
	store, err := c.selectedStoreID()
	if err != nil {
		return WechatMicropayResultDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()
	orderID = strings.TrimSpace(orderID)
	authCode = strings.TrimSpace(authCode)
	if orderID == "" {
		return WechatMicropayResultDTO{}, fmt.Errorf("请选择订单")
	}
	if authCode == "" {
		return WechatMicropayResultDTO{}, fmt.Errorf("请扫描顾客付款码")
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/" + url.PathEscape(orderID) + "/payments/wechat-micropay"
	var out WechatMicropayResultDTO
	if err = c.request(ctx, http.MethodPost, path, map[string]string{"authCode": authCode}, "", &out); err != nil {
		return WechatMicropayResultDTO{}, err
	}
	return out, nil
}

// QueryWechatMicropayPayment 向云端查询订单最近一笔付款码收款状态（服务端实时查单推进）。
func (c *CloudClient) QueryWechatMicropayPayment(ctx context.Context, orderID string) (WechatMicropayResultDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return WechatMicropayResultDTO{}, err
	}
	store, err := c.selectedStoreID()
	if err != nil {
		return WechatMicropayResultDTO{}, err
	}
	orderID = strings.TrimSpace(orderID)
	if orderID == "" {
		return WechatMicropayResultDTO{}, fmt.Errorf("请选择订单")
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/" + url.PathEscape(orderID) + "/payments/wechat-micropay"
	var out WechatMicropayResultDTO
	if err = c.request(ctx, http.MethodGet, path, nil, "", &out); err != nil {
		return WechatMicropayResultDTO{}, err
	}
	return out, nil
}

// TransitionOrder 把订单流转到确认、制作、出餐、完成或取消，并返回服务端订单。
func (c *CloudClient) TransitionOrder(ctx context.Context, orderID, status string) (OrderDetailDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return OrderDetailDTO{}, err
	}
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return OrderDetailDTO{}, fmt.Errorf("请先选择门店")
	}
	orderID = strings.TrimSpace(orderID)
	status = strings.TrimSpace(status)
	switch status {
	case "confirmed", "preparing", "ready", "completed", "canceled":
	default:
		return OrderDetailDTO{}, fmt.Errorf("订单状态无效")
	}
	if orderID == "" {
		return OrderDetailDTO{}, fmt.Errorf("请选择订单")
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/" + url.PathEscape(orderID)
	var transition TransitionDTO
	if err := c.request(ctx, http.MethodPatch, path+"/status", map[string]string{"status": status}, "", &transition); err != nil {
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.Status != http.StatusConflict {
			return OrderDetailDTO{}, err
		}
		detail, getErr := c.GetOrder(ctx, orderID)
		if getErr != nil || detail.Status != status {
			return OrderDetailDTO{}, err
		}
		return detail, nil
	}
	return c.GetOrder(ctx, orderID)
}

// heldStateAlreadyApplied 判断挂起接口是否因为订单已经处于目标状态而冲突。
func heldStateAlreadyApplied(err error) bool {
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Code != 10005 {
		return false
	}
	text := apiErr.Message + apiErr.Analysis
	return strings.Contains(text, "已经处于请求的挂起状态")
}

// requireTenantStore 确认当前是租户会话且已选择门店。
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

// storeSettingsPath 返回当前门店设置接口的路径。
func (c *CloudClient) storeSettingsPath() (string, error) {
	store, err := c.requireTenantStore()
	if err != nil {
		return "", err
	}
	return apiBasePath + "/stores/" + url.PathEscape(store) + "/settings", nil
}

// cashDrawerPath 返回当前门店钱箱接口的路径。
func (c *CloudClient) cashDrawerPath(drawerID, suffix string) (string, error) {
	store, err := c.requireTenantStore()
	if err != nil {
		return "", err
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/cash-drawers"
	if drawerID != "" {
		path += "/" + url.PathEscape(drawerID)
	}
	if suffix != "" {
		path += suffix
	}
	return path, nil
}

// GetStoreSettings 向云端发起查询门店设置的请求。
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

// UpdateStoreSettings 向云端发起更新门店设置的请求。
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

// SetStoreStatus 向云端发起设置门店启用状态的请求。
func (c *CloudClient) SetStoreStatus(ctx context.Context, status uint) (StoreSettingsDTO, error) {
	store, err := c.requireTenantStore()
	if err != nil {
		return StoreSettingsDTO{}, err
	}
	var out StoreSettingsDTO
	if err = c.request(ctx, http.MethodPut, apiBasePath+"/stores/"+url.PathEscape(store)+"/status", map[string]uint{"status": status}, "", &out); err != nil {
		return StoreSettingsDTO{}, err
	}
	return out, nil
}

// ListCashDrawers 向云端发起列出钱箱的请求。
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

// CreateCashDrawer 向云端发起创建钱箱的请求。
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

// UpdateCashDrawer 向云端发起更新钱箱的请求。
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

// SetCashDrawerStatus 向云端发起设置钱箱启用状态的请求。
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

// SetDefaultCashDrawer 向云端发起设置默认钱箱的请求。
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

// StorePrinterDTO 是门店云打印机的前端数据。
type StorePrinterDTO struct {
	ID           string `json:"id"`
	SN           string `json:"sn"`
	Name         string `json:"name"`
	Purpose      string `json:"purpose"`
	Copies       int    `json:"copies"`
	Status       uint   `json:"status"`
	OnlineStatus int    `json:"onlineStatus"`
}

// StorePrintSettingsDTO 是门店打印开关。
type StorePrintSettingsDTO struct {
	AutoPrintKitchen bool `json:"autoPrintKitchen"`
	AutoPrintReceipt bool `json:"autoPrintReceipt"`
}

// PrinterListDTO 是打印机配置页的一次性数据（列表 + 设置 + 芯烨云配置状态）。
type PrinterListDTO struct {
	Configured bool                  `json:"configured"`
	Printers   []StorePrinterDTO     `json:"printers"`
	Settings   StorePrintSettingsDTO `json:"settings"`
}

// CreatePrinterInput 是添加打印机的桥接入参。
type CreatePrinterInput struct {
	SN      string `json:"sn"`
	Name    string `json:"name"`
	Purpose string `json:"purpose"`
	Copies  int    `json:"copies"`
}

// UpdatePrinterInput 是编辑打印机的桥接入参（nil 表示不改）。
type UpdatePrinterInput struct {
	Name    *string `json:"name,omitempty"`
	Purpose *string `json:"purpose,omitempty"`
	Copies  *int    `json:"copies,omitempty"`
	Status  *uint   `json:"status,omitempty"`
}

// printerPath 返回当前门店打印机接口的路径。
func (c *CloudClient) printerPath(printerID, suffix string) (string, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return "", err
	}
	store, err := c.requireTenantStore()
	if err != nil {
		return "", err
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/printers"
	if printerID != "" {
		path += "/" + url.PathEscape(printerID)
	}
	return path + suffix, nil
}

// ListPrinters 向云端发起列出门店打印机配置的请求。
func (c *CloudClient) ListPrinters(ctx context.Context) (PrinterListDTO, error) {
	path, err := c.printerPath("", "")
	if err != nil {
		return PrinterListDTO{}, err
	}
	var out PrinterListDTO
	if err = c.request(ctx, http.MethodGet, path, nil, "", &out); err != nil {
		return PrinterListDTO{}, err
	}
	if out.Printers == nil {
		out.Printers = []StorePrinterDTO{}
	}
	return out, nil
}

// CreatePrinter 向云端发起添加打印机的请求。
func (c *CloudClient) CreatePrinter(ctx context.Context, in CreatePrinterInput) (StorePrinterDTO, error) {
	path, err := c.printerPath("", "")
	if err != nil {
		return StorePrinterDTO{}, err
	}
	var out struct {
		Printer StorePrinterDTO `json:"printer"`
	}
	if err = c.request(ctx, http.MethodPost, path, in, "", &out); err != nil {
		return StorePrinterDTO{}, err
	}
	return out.Printer, nil
}

// UpdatePrinter 向云端发起编辑打印机的请求。
func (c *CloudClient) UpdatePrinter(ctx context.Context, printerID string, in UpdatePrinterInput) (StorePrinterDTO, error) {
	path, err := c.printerPath(printerID, "")
	if err != nil {
		return StorePrinterDTO{}, err
	}
	var out struct {
		Printer StorePrinterDTO `json:"printer"`
	}
	if err = c.request(ctx, http.MethodPut, path, in, "", &out); err != nil {
		return StorePrinterDTO{}, err
	}
	return out.Printer, nil
}

// DeletePrinter 向云端发起删除打印机的请求。
func (c *CloudClient) DeletePrinter(ctx context.Context, printerID string) error {
	path, err := c.printerPath(printerID, "")
	if err != nil {
		return err
	}
	return c.request(ctx, http.MethodDelete, path, nil, "", nil)
}

// TestPrint 向云端发起测试打印的请求。
func (c *CloudClient) TestPrint(ctx context.Context, printerID string) error {
	path, err := c.printerPath(printerID, "/test-print")
	if err != nil {
		return err
	}
	return c.request(ctx, http.MethodPost, path, nil, "", nil)
}

// UpdatePrintSettings 向云端发起保存门店打印设置的请求。
func (c *CloudClient) UpdatePrintSettings(ctx context.Context, in StorePrintSettingsDTO) (StorePrintSettingsDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return StorePrintSettingsDTO{}, err
	}
	store, err := c.requireTenantStore()
	if err != nil {
		return StorePrintSettingsDTO{}, err
	}
	var out struct {
		Settings StorePrintSettingsDTO `json:"settings"`
	}
	if err = c.request(ctx, http.MethodPut, apiBasePath+"/stores/"+url.PathEscape(store)+"/print-settings", in, "", &out); err != nil {
		return StorePrintSettingsDTO{}, err
	}
	return out.Settings, nil
}

// TenantPayConfigDTO 是租户微信支付配置的桌面视图（APIv3 密钥只显示是否已设置，不回显）。
type TenantPayConfigDTO struct {
	ID                 string `json:"id"`
	TenantID           string `json:"tenantId"`
	Mode               string `json:"mode"`
	WxAppID            string `json:"wxAppid"`
	WxMchID            string `json:"wxMchid"`
	WxSubMchID         string `json:"wxSubMchid"`
	CertSerialNo       string `json:"certSerialNo"`
	APIV3KeySet        bool   `json:"apiV3KeySet"`
	APIV2KeySet        bool   `json:"apiV2KeySet"`
	PrivateKeyPath     string `json:"privateKeyPath"`
	WxPayPublicKeyID   string `json:"wxPayPublicKeyId"`
	WxPayPublicKeyPath string `json:"wxPayPublicKeyPath"`
	NotifyBaseURL      string `json:"notifyBaseUrl"`
	Status             string `json:"status"`
	Configured         bool   `json:"configured"`
}

// SavePayConfigInput 是保存租户微信支付配置的桥接入参（APIV3Key 为空表示保留已保存的密钥）。
type SavePayConfigInput struct {
	Mode               string `json:"mode"`
	WxAppID            string `json:"wxAppid"`
	WxMchID            string `json:"wxMchid"`
	WxSubMchID         string `json:"wxSubMchid"`
	CertSerialNo       string `json:"certSerialNo"`
	APIV3Key           string `json:"apiV3Key"`
	APIV2Key           string `json:"apiV2Key"`
	PrivateKeyPath     string `json:"privateKeyPath"`
	WxPayPublicKeyID   string `json:"wxPayPublicKeyId"`
	WxPayPublicKeyPath string `json:"wxPayPublicKeyPath"`
	NotifyBaseURL      string `json:"notifyBaseUrl"`
	Status             string `json:"status"`
}

// payConfigPath 返回当前门店支付配置接口的路径。
func (c *CloudClient) payConfigPath() (string, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return "", err
	}
	store, err := c.requireTenantStore()
	if err != nil {
		return "", err
	}
	return apiBasePath + "/stores/" + url.PathEscape(store) + "/pay-config/wechat", nil
}

// GetWechatPayConfig 向云端获取当前租户的微信支付配置。
func (c *CloudClient) GetWechatPayConfig(ctx context.Context) (TenantPayConfigDTO, error) {
	path, err := c.payConfigPath()
	if err != nil {
		return TenantPayConfigDTO{}, err
	}
	var out TenantPayConfigDTO
	err = c.request(ctx, http.MethodGet, path, nil, "", &out)
	return out, err
}

// SaveWechatPayConfig 向云端保存当前租户的微信支付配置。
func (c *CloudClient) SaveWechatPayConfig(ctx context.Context, in SavePayConfigInput) (TenantPayConfigDTO, error) {
	path, err := c.payConfigPath()
	if err != nil {
		return TenantPayConfigDTO{}, err
	}
	var out TenantPayConfigDTO
	err = c.request(ctx, http.MethodPut, path, in, "", &out)
	return out, err
}
