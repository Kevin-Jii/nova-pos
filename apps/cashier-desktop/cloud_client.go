package main

// 云端客户端核心：会话与令牌、请求管线（含 401 刷新重试）与路径守卫（自 cloud_client.go 拆分）。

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
	pendingCashPayment                          *pendingMutation
	httpClient                                  *http.Client
	online                                      bool
	lastBootID                                  string
	onStoreEvent                                func(eventType string)
	eventsOnce                                  sync.Once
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
	return &CloudClient{baseURL: base, online: true, httpClient: &http.Client{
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
		c.pendingCashPayment = nil
		c.persistPending()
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
	c.pendingCashPayment = nil
	c.persistPending()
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

// rejectPlatformPOS 拒绝平台管理员进入收银台前台相关操作。
func (c *CloudClient) rejectPlatformPOS() error {
	if c.currentKind() == sessionKindPlatform {
		return fmt.Errorf("平台管理员请在后台工作台管理租户员工，不能进入收银台")
	}
	return nil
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
	// 防重复提交：每个写请求自动带唯一幂等键（调用方已传的沿用其 pending 键），
	// 401 刷新重试复用同键，服务端幂等中间件保证只执行一次。
	if idempotency == "" && method != http.MethodGet && method != http.MethodHead {
		idempotency = newIdempotencyKey()
	}
	if !isPublicAuthPath(path) {
		c.refreshIfExpiringSoon(ctx)
	}
	for attempt := 0; ; attempt++ {
		err, status, usedToken := c.doRequest(ctx, method, path, bodyBytes, idempotency, out)
		if err == nil {
			c.setOnline(true)
			return nil
		}
		if isNetworkError(err) {
			c.setOnline(false)
		}
		if status != http.StatusUnauthorized || isPublicAuthPath(path) {
			return err
		}
		if attempt > 0 || !c.refreshAccessToken(ctx, usedToken) {
			// token 过期且刷新失败：通知前端全局弹窗提示后跳登录页。
			c.emitStoreEvent("session_expired")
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

type MenuPublicationDTO struct {
	ID             string `json:"id"`
	StoreID        string `json:"storeId"`
	Version        uint64 `json:"version"`
	Snapshot       any    `json:"snapshot"`
	SnapshotSHA256 string `json:"snapshotSha256"`
	PublishedAt    string `json:"publishedAt"`
}

// makeIdempotencyKey 生成用于写操作的幂等键。
func makeIdempotencyKey() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

// newIdempotencyKey 生成随机幂等键（32 位十六进制）。
func newIdempotencyKey() string {
	var buf [16]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return fmt.Sprintf("fallback-%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(buf[:])
}
