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

type APIError struct {
	Status    int    `json:"status"`
	Code      int    `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"requestId"`
}

func (e *APIError) Error() string {
	if e.RequestID != "" {
		return fmt.Sprintf("cloud API error (%d, HTTP %d, request %s): %s", e.Code, e.Status, e.RequestID, e.Message)
	}
	return fmt.Sprintf("cloud API error (HTTP %d): %s", e.Status, e.Message)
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
		return fmt.Errorf("invalid API base URL")
	}
	host := u.Hostname()
	ip := net.ParseIP(host)
	isLoopback := strings.EqualFold(host, "localhost") || (ip != nil && ip.IsLoopback())
	if u.Scheme == "http" && !isLoopback {
		return fmt.Errorf("HTTPS is required for non-loopback API addresses")
	}
	next := strings.TrimRight(u.String(), "/")
	c.mu.Lock()
	if c.baseURL != next {
		c.accessToken, c.refreshToken, c.storeID = "", "", ""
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
	c.user = UserDTO{}
	c.pendingCheckout = nil
	c.mu.Unlock()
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
	req, err := http.NewRequestWithContext(ctx, method, baseURL+path, payload)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if accessToken != "" && path != "/api/v1/auth/login" && path != "/api/v1/auth/refresh" {
		req.Header.Set("Authorization", "Bearer "+accessToken)
	}
	if idempotency != "" {
		req.Header.Set("Idempotency-Key", idempotency)
	}
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("cloud API request: %w", err)
	}
	defer resp.Body.Close()
	var env apiEnvelope
	dec := json.NewDecoder(io.LimitReader(resp.Body, 4<<20))
	if err = dec.Decode(&env); err != nil {
		return fmt.Errorf("cloud API returned invalid envelope (HTTP %d): %w", resp.StatusCode, err)
	}
	if env.Code == nil || env.Message == "" || len(env.Data) == 0 {
		return fmt.Errorf("cloud API returned invalid envelope (HTTP %d)", resp.StatusCode)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 || *env.Code != 0 {
		return &APIError{Status: resp.StatusCode, Code: *env.Code, Message: env.Message, RequestID: env.RequestID}
	}
	if out != nil {
		if err = json.Unmarshal(env.Data, out); err != nil {
			return fmt.Errorf("decode cloud API data: %w", err)
		}
	}
	return nil
}

type LoginInput struct {
	TenantCode string `json:"tenantCode"`
	Username   string `json:"username"`
	Password   string `json:"password"`
	DeviceID   string `json:"deviceId,omitempty"`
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
	Authenticated bool    `json:"authenticated"`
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
	ID       string `json:"id"`
	StoreID  string `json:"storeId"`
	Code     string `json:"code"`
	Name     string `json:"name"`
	DeviceID string `json:"deviceId"`
	Status   uint   `json:"status"`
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
	Me          MeDTO              `json:"me"`
	Permissions []string           `json:"permissions"`
	Menu        MenuPublicationDTO `json:"menu"`
	CashDrawers []CashDrawerDTO    `json:"cashDrawers"`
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
	var result struct {
		User   UserDTO      `json:"user"`
		Tokens TokenPairDTO `json:"tokens"`
	}
	err := c.request(ctx, http.MethodPost, "/api/v1/auth/login", in, "", &result)
	if err != nil {
		return SessionDTO{}, err
	}
	c.setTokens(result.Tokens.AccessToken, result.Tokens.RefreshToken)
	c.mu.Lock()
	c.user = result.User
	c.mu.Unlock()
	return SessionDTO{User: result.User, Authenticated: true}, nil
}
func (c *CloudClient) GetMe(ctx context.Context) (MeDTO, error) {
	var result MeDTO
	if err := c.request(ctx, http.MethodGet, "/api/v1/me", nil, "", &result); err != nil {
		return MeDTO{}, err
	}
	return result, nil
}
func (c *CloudClient) GetPermissions(ctx context.Context) ([]string, error) {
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
	return SessionDTO{StoreID: result.StoreID, Authenticated: true}, nil
}
func (c *CloudClient) GetSession() SessionDTO {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return SessionDTO{User: c.user, StoreID: c.storeID, Authenticated: c.accessToken != ""}
}
func (c *CloudClient) Logout(ctx context.Context) error {
	defer c.ClearSession()
	if c.token() != "" {
		if err := c.request(ctx, http.MethodPost, "/api/v1/auth/logout", struct{}{}, "", nil); err != nil {
			return err
		}
	}
	return nil
}
func (c *CloudClient) LoadCashierData(ctx context.Context) (CashierDataDTO, error) {
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return CashierDataDTO{}, fmt.Errorf("select a store first")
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
		return out, fmt.Errorf("cashier workspace requires permissions: %s", strings.Join(missing, ", "))
	}
	if err := c.request(ctx, http.MethodGet, "/api/v1/stores/"+url.PathEscape(store)+"/menu/published/latest", nil, "", &out.Menu); err != nil {
		return out, err
	}
	var drawers struct {
		Items []CashDrawerDTO `json:"items"`
	}
	if err := c.request(ctx, http.MethodGet, "/api/v1/stores/"+url.PathEscape(store)+"/cash-drawers", nil, "", &drawers); err != nil {
		return out, err
	}
	out.CashDrawers = drawers.Items
	return out, nil
}
func (c *CloudClient) ListAdminUsers(ctx context.Context, in ListAdminUsersInput) (AdminUserPageDTO, error) {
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
	err := c.request(ctx, http.MethodGet, "/api/v1/admin/users?"+query.Encode(), nil, "", &out)
	if out.Items == nil {
		out.Items = []AdminUserDTO{}
	}
	return out, err
}
func (c *CloudClient) GetAdminUser(ctx context.Context, userID string) (AdminUserDTO, error) {
	var out AdminUserDTO
	err := c.request(ctx, http.MethodGet, "/api/v1/admin/users/"+url.PathEscape(userID), nil, "", &out)
	return out, err
}
func (c *CloudClient) CreateAdminUser(ctx context.Context, in CreateAdminUserInput) (AdminUserDTO, error) {
	var out AdminUserDTO
	err := c.request(ctx, http.MethodPost, "/api/v1/admin/users", in, "", &out)
	return out, err
}
func (c *CloudClient) UpdateAdminUser(ctx context.Context, userID string, in UpdateAdminUserInput) (AdminUserDTO, error) {
	var out AdminUserDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/admin/users/"+url.PathEscape(userID), in, "", &out)
	return out, err
}
func (c *CloudClient) SetAdminUserStatus(ctx context.Context, userID string, status uint) (AdminUserDTO, error) {
	var out AdminUserDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/admin/users/"+url.PathEscape(userID)+"/status", map[string]uint{"status": status}, "", &out)
	return out, err
}
func (c *CloudClient) ResetAdminUserPassword(ctx context.Context, userID, password string) error {
	return c.request(ctx, http.MethodPut, "/api/v1/admin/users/"+url.PathEscape(userID)+"/password", map[string]string{"password": password}, "", nil)
}
func (c *CloudClient) ReplaceAdminUserRoles(ctx context.Context, userID string, roleIDs []string) (AdminUserDTO, error) {
	var out AdminUserDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/admin/users/"+url.PathEscape(userID)+"/roles", map[string][]string{"roleIds": roleIDs}, "", &out)
	return out, err
}
func (c *CloudClient) ReplaceAdminUserStores(ctx context.Context, userID string, storeIDs []string) (AdminUserDTO, error) {
	var out AdminUserDTO
	err := c.request(ctx, http.MethodPut, "/api/v1/admin/users/"+url.PathEscape(userID)+"/stores", map[string][]string{"storeIds": storeIDs}, "", &out)
	return out, err
}
func (c *CloudClient) ListAdminRoleOptions(ctx context.Context) ([]AdminRoleDTO, error) {
	var out struct {
		Items []AdminRoleDTO `json:"items"`
	}
	err := c.request(ctx, http.MethodGet, "/api/v1/admin/user-options/roles", nil, "", &out)
	if out.Items == nil {
		out.Items = []AdminRoleDTO{}
	}
	return out.Items, err
}
func (c *CloudClient) ListAdminStoreOptions(ctx context.Context) ([]AdminStoreDTO, error) {
	var out struct {
		Items []AdminStoreDTO `json:"items"`
	}
	err := c.request(ctx, http.MethodGet, "/api/v1/admin/user-options/stores", nil, "", &out)
	if out.Items == nil {
		out.Items = []AdminStoreDTO{}
	}
	return out.Items, err
}

func (c *CloudClient) OpenShift(ctx context.Context, in OpenShiftInput) (ShiftDTO, error) {
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return ShiftDTO{}, fmt.Errorf("select a store first")
	}
	var out ShiftDTO
	err := c.request(ctx, http.MethodPost, "/api/v1/stores/"+url.PathEscape(store)+"/shifts", in, "", &out)
	return out, err
}
func (c *CloudClient) CheckoutQuickSale(ctx context.Context, in QuickSaleInput) (QuickSaleResultDTO, error) {
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()

	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return QuickSaleResultDTO{}, fmt.Errorf("select a store first")
	}
	if in.PublicationID == "" || len(in.Items) == 0 || in.ShiftID == "" {
		return QuickSaleResultDTO{}, fmt.Errorf("publicationId, items and shiftId are required")
	}
	if in.ExpectedAmount <= 0 || in.ReceivedAmount < in.ExpectedAmount {
		return QuickSaleResultDTO{}, fmt.Errorf("a positive expected amount and sufficient received amount are required")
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
		return QuickSaleResultDTO{}, fmt.Errorf("a previous checkout has an uncertain result; retry the same sale before starting another")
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
		return QuickSaleResultDTO{}, fmt.Errorf("server order total changed from %d to %d; cart was cleared for reload", in.ExpectedAmount, serverTotal)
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
