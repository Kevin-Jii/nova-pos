package main

// 云端客户端·资金与门店配置：班次、钱箱、门店设置、打印机与支付配置（自 cloud_client.go 拆分）。

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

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
	AutoPrintReceipt bool   `json:"autoPrintReceipt"`
	ReceiptTemplate  string `json:"receiptTemplate"`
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

// AuditEventDTO 是操作审计事件（验收点 13 操作日志）。
type AuditEventDTO struct {
	ID              string `json:"id"`
	StoreID         string `json:"storeId"`
	ActorUserID     string `json:"actorUserId,omitempty"`
	PlatformActorID string `json:"platformActorId,omitempty"`
	Action          string `json:"action"`
	ResourceType    string `json:"resourceType"`
	ResourceID      string `json:"resourceId"`
	RequestID       string `json:"requestId"`
	BeforeData      any    `json:"beforeData,omitempty"`
	AfterData       any    `json:"afterData,omitempty"`
	IPAddress       string `json:"ipAddress"`
	CreatedAt       string `json:"createdAt"`
}

// AuditEventPageDTO 是审计事件分页结果。
type AuditEventPageDTO struct {
	Items    []AuditEventDTO `json:"items"`
	Page     int             `json:"page"`
	PageSize int             `json:"pageSize"`
	Total    int             `json:"total"`
}

// ListAuditEventsInput 是操作日志筛选条件。
type ListAuditEventsInput struct {
	Action       string `json:"action"`
	ResourceType string `json:"resourceType"`
	ResourceID   string `json:"resourceId"`
	RequestID    string `json:"requestId"`
	ActorUserID  string `json:"actorUserId"`
	Page         int    `json:"page"`
	PageSize     int    `json:"pageSize"`
}

// ListAuditEvents 分页查询当前门店的操作审计事件，只能看授权门店的日志（服务端校验 audit.read）。
func (c *CloudClient) ListAuditEvents(ctx context.Context, in ListAuditEventsInput) (AuditEventPageDTO, error) {
	store, err := c.requireSelectedStore()
	if err != nil {
		return AuditEventPageDTO{}, err
	}
	if in.Page == 0 {
		in.Page = 1
	}
	if in.PageSize == 0 {
		in.PageSize = 20
	}
	query := url.Values{}
	for key, value := range map[string]string{
		"action": in.Action, "resourceType": in.ResourceType, "resourceId": in.ResourceID,
		"requestId": in.RequestID, "actorUserId": in.ActorUserID,
	} {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			query.Set(key, trimmed)
		}
	}
	query.Set("page", strconv.Itoa(in.Page))
	query.Set("pageSize", strconv.Itoa(in.PageSize))
	var out AuditEventPageDTO
	err = c.request(ctx, http.MethodGet, apiBasePath+"/stores/"+url.PathEscape(store)+"/audit-events?"+query.Encode(), nil, "", &out)
	if err != nil {
		return AuditEventPageDTO{}, err
	}
	if out.Items == nil {
		out.Items = []AuditEventDTO{}
	}
	return out, nil
}
