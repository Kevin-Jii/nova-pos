// Package printer 维护门店云打印机配置（芯烨云）：打印机档案增删改查与芯烨云账号
// 绑定同步、在线状态、测试打印，以及门店级自动打印开关。
package printer

import (
	"context"
	"strconv"
	"strings"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"
	xpmodel "api-server/internal/pkg/xpyun/model"
	"api-server/internal/service/identity"

	"github.com/oklog/ulid/v2"
)

// 打印机模块权限码（迁移 00037）。
const (
	PermissionRead   = "printer.read"
	PermissionManage = "printer.manage"
)

// Actor 是已认证调用方（与 catalog/dining 同形）。
type Actor struct {
	TenantID        string
	UserID          string
	PlatformAdminID string
	StoreID         string
}

// AuthorizationProvider 提供租户用户授权查询。
type AuthorizationProvider interface {
	GetAuthorization(ctx context.Context, tenantID, userID string) (identity.Authorization, error)
}

// Gateway 是芯烨云客户端的最小接口（*xpyun.Client 天然满足）；未配置时为 nil。
type Gateway interface {
	AddPrinter(sn, name string) *xpmodel.XPYunResp
	DelPrinter(snList []string) *xpmodel.XPYunResp
	UpdatePrinter(sn, name string) *xpmodel.XPYunResp
	PrintReceipt(sn, content string, copies int) *xpmodel.XPYunResp
	QueryPrinterStatus(sn string) *xpmodel.XPYunResp
}

// Repository 是打印机配置仓储，读写必须始终按 tenantID 限制。
type Repository interface {
	ListPrinters(ctx context.Context, tenantID, storeID string) ([]model.StorePrinter, error)
	GetPrinter(ctx context.Context, tenantID, storeID, printerID string) (*model.StorePrinter, error)
	FindPrinterBySN(ctx context.Context, tenantID, sn string) (*model.StorePrinter, error)
	CreatePrinter(ctx context.Context, printer model.StorePrinter) error
	UpdatePrinter(ctx context.Context, printer model.StorePrinter) error
	DeletePrinter(ctx context.Context, tenantID, storeID, printerID string) error
	GetPrintSettings(ctx context.Context, tenantID, storeID string) (*model.StorePrintSettings, error)
	SavePrintSettings(ctx context.Context, tenantID, storeID string, settings model.StorePrintSettings) error
}

// Service 是打印机配置服务。
type Service struct {
	repository    Repository
	gateway       Gateway
	authorization AuthorizationProvider
	now           func() time.Time
	newID         func() string
}

// NewService 构造服务；gateway 可为 nil（芯烨云未配置时仅本地配置可用，绑定/打印类操作会报错）。
func NewService(repository Repository, gateway Gateway, authorization AuthorizationProvider) (*Service, error) {
	if repository == nil || authorization == nil {
		return nil, fail(consts.CodeInternal, "打印机仓储与授权提供方不能为空")
	}
	return &Service{repository: repository, gateway: gateway, authorization: authorization, now: time.Now, newID: func() string { return ulid.Make().String() }}, nil
}

func (s *Service) authorize(ctx context.Context, actor Actor, storeID, permission string) error {
	if actor.TenantID == "" || actor.StoreID == "" || storeID == "" || actor.StoreID != storeID {
		return fail(consts.CodeForbidden)
	}
	isTenantUser := actor.UserID != "" && actor.PlatformAdminID == ""
	isPlatformAdmin := actor.UserID == "" && len(actor.PlatformAdminID) == 26
	if !isTenantUser && !isPlatformAdmin {
		return fail(consts.CodeForbidden)
	}
	if isPlatformAdmin {
		return nil
	}
	authorization, err := s.authorization.GetAuthorization(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return preserveCode(err, "加载最新授权信息")
	}
	canAccessStore := false
	for _, store := range authorization.Stores {
		if store.StoreID == storeID {
			canAccessStore = true
			break
		}
	}
	hasPermission := false
	for _, code := range authorization.Permissions {
		if code == permission {
			hasPermission = true
			break
		}
	}
	if !canAccessStore || !hasPermission {
		return fail(consts.CodeForbidden)
	}
	return nil
}

// GatewayConfigured 返回芯烨云是否已配置（供页面提示）。
func (s *Service) GatewayConfigured() bool { return s.gateway != nil }

// ListPrinters 列出门店打印机并实时填充在线状态（查询失败记为未知，不阻断列表）。
func (s *Service) ListPrinters(ctx context.Context, actor Actor, storeID string) ([]model.StorePrinter, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	printers, err := s.repository.ListPrinters(ctx, actor.TenantID, storeID)
	if err != nil {
		return nil, preserveCode(err, "查询打印机列表")
	}
	for i := range printers {
		printers[i].OnlineStatus = s.onlineStatus(printers[i].SN)
	}
	return printers, nil
}

func (s *Service) onlineStatus(sn string) int {
	if s.gateway == nil {
		return -1
	}
	resp := s.gateway.QueryPrinterStatus(sn)
	if !gatewayOK(resp) {
		return -1
	}
	switch value := resp.Content.Data.(type) {
	case float64:
		return int(value)
	case int:
		return value
	case string:
		if parsed, err := strconv.Atoi(strings.TrimSpace(value)); err == nil {
			return parsed
		}
	}
	return -1
}

// CreatePrinterInput 是添加打印机的入参。
type CreatePrinterInput struct {
	SN      string
	Name    string
	Purpose string
	Copies  int
}

// CreatePrinter 添加打印机：本地查重 → 芯烨云绑定 → 落库（落库失败时补偿解绑）。
func (s *Service) CreatePrinter(ctx context.Context, actor Actor, storeID string, input CreatePrinterInput) (*model.StorePrinter, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionManage); err != nil {
		return nil, err
	}
	// 参数合法性由接口层 CreatePrinterReq 的 v 标签校验（框架在路由绑定时自动执行），
	// 服务层只做归一化与业务校验（查重、芯烨云绑定）。
	sn := strings.TrimSpace(input.SN)
	name := strings.TrimSpace(input.Name)
	purpose := strings.TrimSpace(input.Purpose)
	if purpose == "" {
		purpose = model.PrinterPurposeReceipt
	}
	copies := input.Copies
	if copies == 0 {
		copies = 1
	}
	existing, err := s.repository.FindPrinterBySN(ctx, actor.TenantID, sn)
	if err != nil {
		return nil, preserveCode(err, "校验打印机 SN")
	}
	if existing != nil {
		return nil, fail(consts.CodeConflict, "该打印机已添加，请勿重复添加")
	}
	if s.gateway == nil {
		return nil, fail(consts.CodeInternal, "芯烨云未配置：请先在服务端设置 XPYUN_USER / XPYUN_USER_KEY")
	}
	if resp := s.gateway.AddPrinter(sn, name); !gatewayOK(resp) {
		return nil, failf(consts.CodeInvalidRequest, "芯烨云添加打印机失败：%s", gatewayMessage(resp, "未知错误"))
	}
	now := s.now()
	printer := model.StorePrinter{ID: s.newID(), TenantID: actor.TenantID, StoreID: storeID, SN: sn, Name: name, Purpose: purpose, Copies: copies, Status: 1, OnlineStatus: -1, CreatedAt: now, UpdatedAt: now}
	if err := s.repository.CreatePrinter(ctx, printer); err != nil {
		_ = s.gateway.DelPrinter([]string{sn}) // 落库失败补偿解绑，忽略结果
		return nil, preserveCode(err, "保存打印机")
	}
	printer.OnlineStatus = s.onlineStatus(sn)
	return &printer, nil
}

// UpdatePrinterInput 是编辑打印机的入参（nil 表示不改）。
type UpdatePrinterInput struct {
	Name    *string
	Purpose *string
	Copies  *int
	Status  *uint8
}

// UpdatePrinter 编辑打印机；名称变更时先同步芯烨云，同步失败则不落库。
func (s *Service) UpdatePrinter(ctx context.Context, actor Actor, storeID, printerID string, input UpdatePrinterInput) (*model.StorePrinter, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionManage); err != nil {
		return nil, err
	}
	printer, err := s.repository.GetPrinter(ctx, actor.TenantID, storeID, printerID)
	if err != nil {
		return nil, preserveCode(err, "读取打印机")
	}
	if printer == nil {
		return nil, fail(consts.CodeNotFound)
	}
	// 字段合法性由接口层 UpdatePrinterReq 的 v 标签校验，服务层只做归一化与赋值。
	nameChanged := false
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		nameChanged = name != printer.Name
		printer.Name = name
	}
	if input.Purpose != nil {
		printer.Purpose = strings.TrimSpace(*input.Purpose)
	}
	if input.Copies != nil {
		printer.Copies = *input.Copies
	}
	if input.Status != nil {
		printer.Status = *input.Status
	}
	if nameChanged && s.gateway != nil {
		if resp := s.gateway.UpdatePrinter(printer.SN, printer.Name); !gatewayOK(resp) {
			return nil, failf(consts.CodeInvalidRequest, "芯烨云同步打印机名称失败：%s", gatewayMessage(resp, "未知错误"))
		}
	}
	printer.UpdatedAt = s.now()
	if err := s.repository.UpdatePrinter(ctx, *printer); err != nil {
		return nil, preserveCode(err, "保存打印机")
	}
	printer.OnlineStatus = s.onlineStatus(printer.SN)
	return printer, nil
}

// DeletePrinter 删除打印机：先在芯烨云解绑，成功后再删本地记录。
func (s *Service) DeletePrinter(ctx context.Context, actor Actor, storeID, printerID string) error {
	if err := s.authorize(ctx, actor, storeID, PermissionManage); err != nil {
		return err
	}
	printer, err := s.repository.GetPrinter(ctx, actor.TenantID, storeID, printerID)
	if err != nil {
		return preserveCode(err, "读取打印机")
	}
	if printer == nil {
		return fail(consts.CodeNotFound)
	}
	if s.gateway != nil {
		if resp := s.gateway.DelPrinter([]string{printer.SN}); !gatewayOK(resp) {
			return failf(consts.CodeInvalidRequest, "芯烨云解绑打印机失败：%s", gatewayMessage(resp, "未知错误"))
		}
	}
	if err := s.repository.DeletePrinter(ctx, actor.TenantID, storeID, printerID); err != nil {
		return preserveCode(err, "删除打印机")
	}
	return nil
}

// TestPrint 向指定打印机发送一张测试小票。
func (s *Service) TestPrint(ctx context.Context, actor Actor, storeID, printerID string) error {
	if err := s.authorize(ctx, actor, storeID, PermissionManage); err != nil {
		return err
	}
	printer, err := s.repository.GetPrinter(ctx, actor.TenantID, storeID, printerID)
	if err != nil {
		return preserveCode(err, "读取打印机")
	}
	if printer == nil {
		return fail(consts.CodeNotFound)
	}
	if s.gateway == nil {
		return fail(consts.CodeInternal, "芯烨云未配置：请先在服务端设置 XPYUN_USER / XPYUN_USER_KEY")
	}
	content := "<C><B>Nova POS 测试打印</B><BR></C>" +
		"<L>打印机：" + printer.Name + "<BR></L>" +
		"<L>SN：" + printer.SN + "<BR></L>" +
		"<L>时间：" + s.now().Format("2006-01-02 15:04:05") + "<BR></L>" +
		"<C>如看到本小票，打印机工作正常<BR></C>"
	resp := s.gateway.PrintReceipt(printer.SN, content, 1)
	if !gatewayOK(resp) {
		return failf(consts.CodeInvalidRequest, "测试打印失败：%s", gatewayMessage(resp, "未知错误"))
	}
	return nil
}

// GetPrintSettings 读取门店打印开关（无记录时返回默认全关）。
func (s *Service) GetPrintSettings(ctx context.Context, actor Actor, storeID string) (*model.StorePrintSettings, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	settings, err := s.repository.GetPrintSettings(ctx, actor.TenantID, storeID)
	if err != nil {
		return nil, preserveCode(err, "读取打印设置")
	}
	if settings == nil {
		settings = &model.StorePrintSettings{}
	}
	return settings, nil
}

// UpdatePrintSettings 保存门店打印开关。
func (s *Service) UpdatePrintSettings(ctx context.Context, actor Actor, storeID string, settings model.StorePrintSettings) (*model.StorePrintSettings, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionManage); err != nil {
		return nil, err
	}
	if err := s.repository.SavePrintSettings(ctx, actor.TenantID, storeID, settings); err != nil {
		return nil, preserveCode(err, "保存打印设置")
	}
	return &settings, nil
}

func gatewayOK(resp *xpmodel.XPYunResp) bool {
	return resp != nil && resp.Content != nil && resp.Content.Code == 0
}

func gatewayMessage(resp *xpmodel.XPYunResp, fallback string) string {
	if resp != nil && resp.Content != nil && strings.TrimSpace(resp.Content.Msg) != "" {
		return resp.Content.Msg
	}
	return fallback
}
