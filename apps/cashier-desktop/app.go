package main

import (
	"context"
	"fmt"
	"net/url"
	"strings"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// App 收银台桌面应用，保存运行上下文和云端客户端。
type App struct {
	ctx          context.Context
	cloud        *CloudClient
	ordersWindow application.Window
}

// NewApp 构造收银台桌面应用，并初始化云端客户端，恢复上次持久化的登录会话。
func NewApp() *App {
	app := &App{cloud: NewCloudClient()}
	app.cloud.RestoreSession()
	app.cloud.RestorePending()
	return app
}

// ServiceStartup 保存应用生命周期上下文，供后续云端请求在应用退出时取消。
func (a *App) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	a.ctx = ctx
	// 门店事件订阅：云端 SSE 主动推送扫码下单/收款/桌台变更，转发给前端刷新楼面。
	a.cloud.SetStoreEventHandler(func(eventType string) {
		if app := application.Get(); app != nil {
			app.Event.Emit("nova:store-event", eventType)
		}
	})
	a.cloud.StartEventSubscription(ctx)
	return nil
}

// OpenSessionOrdersWindow 打开本桌订单独立窗口（Wails 多窗口）。窗口已打开时切换到目标会话并聚焦，不重复开窗；
// 窗口内通过 view=session-orders 渲染独立页面，与主收银窗口共用同一套绑定和云端会话。
func (a *App) OpenSessionOrdersWindow(sessionID string, tableLabel string, baseURL string, openedAt string, tableID string) error {
	sessionID = strings.TrimSpace(sessionID)
	if sessionID == "" {
		return fmt.Errorf("缺少就餐会话，无法打开本桌订单窗口")
	}
	app := application.Get()
	if app == nil {
		return fmt.Errorf("应用尚未就绪")
	}
	// baseURL 由前端传当前页面地址：开发模式下新窗口必须同样走 Vite 服务，生产走资源服务，相对路径在开发模式会打开空白页。
	target := "/?view=session-orders&sessionId=" + url.QueryEscape(sessionID) + "&table=" + url.QueryEscape(tableLabel)
	if tid := strings.TrimSpace(tableID); tid != "" {
		target += "&tableId=" + url.QueryEscape(tid)
	}
	if opened := strings.TrimSpace(openedAt); opened != "" {
		target += "&openedAt=" + url.QueryEscape(opened)
	}
	if base := strings.TrimSuffix(strings.TrimSpace(baseURL), "/"); strings.HasPrefix(base, "http://") || strings.HasPrefix(base, "https://") || strings.HasPrefix(base, "wails://") {
		target = base + target
	}
	if a.ordersWindow != nil {
		a.ordersWindow.SetURL(target)
		a.ordersWindow.Show()
		a.ordersWindow.Focus()
		return nil
	}
	title := "本桌订单"
	if label := strings.TrimSpace(tableLabel); label != "" {
		title += " · " + label
	}
	// 本桌订单窗口用固定尺寸：不允许缩放，窗口内布局按这个尺寸自适应排版。
	win := app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            title,
		Width:            1080,
		Height:           720,
		MinWidth:         1080,
		MinHeight:        720,
		MaxWidth:         1080,
		MaxHeight:        720,
		DisableResize:    true,
		BackgroundColour: application.NewRGB(27, 38, 54),
		URL:              target,
	})
	a.ordersWindow = win
	win.OnWindowEvent(events.Common.WindowClosing, func(event *application.WindowEvent) {
		a.ordersWindow = nil
	})
	return nil
}

// Configure 通过云端客户端设置云端 API 的基础地址。
func (a *App) Configure(baseURL string) error { return a.cloud.Configure(baseURL) }

// Login 通过云端客户端登录并返回会话。
func (a *App) Login(in LoginInput) (SessionDTO, error) { return a.cloud.Login(a.ctx, in) }

// ListStores 通过云端客户端列出当前账号可访问的门店。
func (a *App) ListStores() ([]StoreDTO, error) { return a.cloud.ListStores(a.ctx) }

// GetMyCurrentShift 通过云端客户端查询当前用户的开放班次。
func (a *App) GetMyCurrentShift() (ShiftDTO, error) { return a.cloud.GetMyCurrentShift(a.ctx) }

// SelectStore 通过云端客户端选择当前工作门店。
func (a *App) SelectStore(storeID string) (SessionDTO, error) {
	return a.cloud.SelectStore(a.ctx, storeID)
}

// GetSession 通过云端客户端返回当前本地会话信息。
func (a *App) GetSession() SessionDTO { return a.cloud.GetSession() }

// GetMe 通过云端客户端查询当前登录用户资料。
func (a *App) GetMe() (MeDTO, error) { return a.cloud.GetMe(a.ctx) }

// GetPermissions 通过云端客户端查询当前用户权限。
func (a *App) GetPermissions() ([]string, error) { return a.cloud.GetPermissions(a.ctx) }

// GetMyMenus 通过云端客户端查询当前用户可见菜单。
func (a *App) GetMyMenus() ([]AuthMenuNode, error) { return a.cloud.GetMyMenus(a.ctx) }

// ListPlatformMenus 通过云端客户端列出平台菜单树。
func (a *App) ListPlatformMenus() ([]PlatformMenuDTO, error) {
	return a.cloud.ListPlatformMenus(a.ctx)
}

// ListPlatformMenuPermissionOptions 通过云端客户端列出平台菜单可绑定的权限选项。
func (a *App) ListPlatformMenuPermissionOptions() ([]PlatformPermissionOptionDTO, error) {
	return a.cloud.ListPlatformMenuPermissionOptions(a.ctx)
}

// CreatePlatformMenu 通过云端客户端创建平台菜单。
func (a *App) CreatePlatformMenu(in CreatePlatformMenuInput) (PlatformMenuDTO, error) {
	return a.cloud.CreatePlatformMenu(a.ctx, in)
}

// UpdatePlatformMenu 通过云端客户端更新平台菜单。
func (a *App) UpdatePlatformMenu(menuID string, in UpdatePlatformMenuInput) (PlatformMenuDTO, error) {
	return a.cloud.UpdatePlatformMenu(a.ctx, menuID, in)
}

// DeletePlatformMenu 通过云端客户端删除平台菜单。
func (a *App) DeletePlatformMenu(menuID string) error {
	return a.cloud.DeletePlatformMenu(a.ctx, menuID)
}

// ClearSession 清空本地会话，不请求云端。
func (a *App) ClearSession() { a.cloud.ClearSession() }

// Logout 通过云端客户端退出登录并撤销云端会话。
func (a *App) Logout() error { return a.cloud.Logout(a.ctx) }

// LoadCashierData 通过云端客户端加载收银台所需的菜单和桌台等数据。
func (a *App) LoadCashierData() (CashierDataDTO, error) { return a.cloud.LoadCashierData(a.ctx) }

// ListAdminDepartments 通过云端客户端列出管理部门。
func (a *App) ListAdminDepartments() (AdminDepartmentListDTO, error) {
	return a.cloud.ListAdminDepartments(a.ctx)
}

// GetAdminDepartment 通过云端客户端查询部门详情。
func (a *App) GetAdminDepartment(departmentID string) (AdminDepartmentDTO, error) {
	return a.cloud.GetAdminDepartment(a.ctx, departmentID)
}

// CreateAdminDepartment 通过云端客户端创建部门。
func (a *App) CreateAdminDepartment(in CreateAdminDepartmentInput) (AdminDepartmentDTO, error) {
	return a.cloud.CreateAdminDepartment(a.ctx, in)
}

// UpdateAdminDepartment 通过云端客户端更新部门。
func (a *App) UpdateAdminDepartment(departmentID string, in UpdateAdminDepartmentInput) (AdminDepartmentDTO, error) {
	return a.cloud.UpdateAdminDepartment(a.ctx, departmentID, in)
}

// SetAdminDepartmentStatus 通过云端客户端设置部门启用状态。
func (a *App) SetAdminDepartmentStatus(departmentID string, status uint) (AdminDepartmentDTO, error) {
	return a.cloud.SetAdminDepartmentStatus(a.ctx, departmentID, status)
}

// DeleteAdminDepartment 通过云端客户端删除部门。
func (a *App) DeleteAdminDepartment(departmentID string) error {
	return a.cloud.DeleteAdminDepartment(a.ctx, departmentID)
}

// ListAdminDictionaryTypes 通过云端客户端分页查询字典类型。
func (a *App) ListAdminDictionaryTypes(in ListAdminDictionaryTypesInput) (AdminDictionaryTypePageDTO, error) {
	return a.cloud.ListAdminDictionaryTypes(a.ctx, in)
}

// GetAdminDictionaryType 通过云端客户端查询字典类型详情。
func (a *App) GetAdminDictionaryType(typeID string) (AdminDictionaryTypeDTO, error) {
	return a.cloud.GetAdminDictionaryType(a.ctx, typeID)
}

// CreateAdminDictionaryType 通过云端客户端创建字典类型。
func (a *App) CreateAdminDictionaryType(in CreateAdminDictionaryTypeInput) (AdminDictionaryTypeDTO, error) {
	return a.cloud.CreateAdminDictionaryType(a.ctx, in)
}

// UpdateAdminDictionaryType 通过云端客户端更新字典类型。
func (a *App) UpdateAdminDictionaryType(typeID string, in UpdateAdminDictionaryTypeInput) (AdminDictionaryTypeDTO, error) {
	return a.cloud.UpdateAdminDictionaryType(a.ctx, typeID, in)
}

// SetAdminDictionaryTypeStatus 通过云端客户端设置字典类型启用状态。
func (a *App) SetAdminDictionaryTypeStatus(typeID string, status uint) (AdminDictionaryTypeDTO, error) {
	return a.cloud.SetAdminDictionaryTypeStatus(a.ctx, typeID, status)
}

// DeleteAdminDictionaryType 通过云端客户端删除字典类型。
func (a *App) DeleteAdminDictionaryType(typeID string) error {
	return a.cloud.DeleteAdminDictionaryType(a.ctx, typeID)
}

// ListAdminDictionaryItems 通过云端客户端分页查询指定类型下的字典项。
func (a *App) ListAdminDictionaryItems(typeID string, in ListAdminDictionaryItemsInput) (AdminDictionaryItemPageDTO, error) {
	return a.cloud.ListAdminDictionaryItems(a.ctx, typeID, in)
}

// GetAdminDictionaryItem 通过云端客户端查询字典项详情。
func (a *App) GetAdminDictionaryItem(itemID string) (AdminDictionaryItemDTO, error) {
	return a.cloud.GetAdminDictionaryItem(a.ctx, itemID)
}

// CreateAdminDictionaryItem 通过云端客户端在指定类型下创建字典项。
func (a *App) CreateAdminDictionaryItem(typeID string, in CreateAdminDictionaryItemInput) (AdminDictionaryItemDTO, error) {
	return a.cloud.CreateAdminDictionaryItem(a.ctx, typeID, in)
}

// UpdateAdminDictionaryItem 通过云端客户端更新字典项。
func (a *App) UpdateAdminDictionaryItem(itemID string, in UpdateAdminDictionaryItemInput) (AdminDictionaryItemDTO, error) {
	return a.cloud.UpdateAdminDictionaryItem(a.ctx, itemID, in)
}

// SetAdminDictionaryItemStatus 通过云端客户端设置字典项启用状态。
func (a *App) SetAdminDictionaryItemStatus(itemID string, status uint) (AdminDictionaryItemDTO, error) {
	return a.cloud.SetAdminDictionaryItemStatus(a.ctx, itemID, status)
}

// DeleteAdminDictionaryItem 通过云端客户端删除字典项。
func (a *App) DeleteAdminDictionaryItem(itemID string) error {
	return a.cloud.DeleteAdminDictionaryItem(a.ctx, itemID)
}

// GetDictionary 通过云端客户端按类型编码查询单个启用字典。
func (a *App) GetDictionary(typeCode string) (DictionaryLookupDTO, error) {
	return a.cloud.GetDictionary(a.ctx, typeCode)
}

// QueryDictionaries 通过云端客户端按多个类型编码批量查询启用字典。
func (a *App) QueryDictionaries(codes []string) (DictionaryLookupMapDTO, error) {
	return a.cloud.QueryDictionaries(a.ctx, codes)
}

// ListAdminUsers 通过云端客户端列出用户。
func (a *App) ListAdminUsers(in ListAdminUsersInput) (AdminUserPageDTO, error) {
	return a.cloud.ListAdminUsers(a.ctx, in)
}

// GetAdminUser 通过云端客户端查询用户详情。
func (a *App) GetAdminUser(userID string) (AdminUserDTO, error) {
	return a.cloud.GetAdminUser(a.ctx, userID)
}

// CreateAdminUser 通过云端客户端创建用户。
func (a *App) CreateAdminUser(in CreateAdminUserInput) (AdminUserDTO, error) {
	return a.cloud.CreateAdminUser(a.ctx, in)
}

// UpdateAdminUser 通过云端客户端更新用户。
func (a *App) UpdateAdminUser(userID string, in UpdateAdminUserInput) (AdminUserDTO, error) {
	return a.cloud.UpdateAdminUser(a.ctx, userID, in)
}

// SetAdminUserStatus 通过云端客户端设置用户启用状态。
func (a *App) SetAdminUserStatus(userID string, status uint) (AdminUserDTO, error) {
	return a.cloud.SetAdminUserStatus(a.ctx, userID, status)
}

// ResetAdminUserPassword 通过云端客户端重置用户密码。
func (a *App) ResetAdminUserPassword(userID, password string) error {
	return a.cloud.ResetAdminUserPassword(a.ctx, userID, password)
}

// ReplaceAdminUserRoles 通过云端客户端替换用户角色。
func (a *App) ReplaceAdminUserRoles(userID string, roleIDs []string) (AdminUserDTO, error) {
	return a.cloud.ReplaceAdminUserRoles(a.ctx, userID, roleIDs)
}

// ReplaceAdminUserStores 通过云端客户端替换用户可访问门店。
func (a *App) ReplaceAdminUserStores(userID string, storeIDs []string) (AdminUserDTO, error) {
	return a.cloud.ReplaceAdminUserStores(a.ctx, userID, storeIDs)
}

// ListAdminRoleOptions 通过云端客户端列出可供分配的角色选项。
func (a *App) ListAdminRoleOptions() ([]AdminRoleDTO, error) {
	return a.cloud.ListAdminRoleOptions(a.ctx)
}

// ListAdminStoreOptions 通过云端客户端列出可供分配的门店选项。
func (a *App) ListAdminStoreOptions() ([]AdminStoreDTO, error) {
	return a.cloud.ListAdminStoreOptions(a.ctx)
}

// OpenShift 通过云端客户端开启收银班次。
func (a *App) OpenShift(in OpenShiftInput) (ShiftDTO, error) { return a.cloud.OpenShift(a.ctx, in) }

// CheckoutQuickSale 通过云端客户端提交外带或快速收银。堂食不走这条路径。
func (a *App) CheckoutQuickSale(in QuickSaleInput) (QuickSaleResultDTO, error) {
	return a.cloud.CheckoutQuickSale(a.ctx, in)
}

// ListHeldOrders 查询当前门店可取回的草稿挂单。
func (a *App) ListHeldOrders() (HeldOrderListDTO, error) {
	return a.cloud.ListHeldOrders(a.ctx)
}

// HoldTicket 把当前购物车挂成云端草稿。堂食必须绑定已开台桌台。
func (a *App) HoldTicket(in HoldTicketInput) (HeldOrderDTO, error) {
	return a.cloud.HoldTicket(a.ctx, in)
}

// RecallTicket 取回一张挂单，并取消其挂起标记。
func (a *App) RecallTicket(orderID string) (OrderDetailDTO, error) {
	return a.cloud.RecallTicket(a.ctx, orderID)
}

// SetOrderHeld 挂起或恢复一张草稿订单。
func (a *App) SetOrderHeld(orderID string, held bool) (OrderHeldDTO, error) {
	return a.cloud.SetOrderHeld(a.ctx, orderID, held)
}

// PayRecalledOrder 按服务端成交价收取一张已取回的柜台订单。
func (a *App) PayRecalledOrder(in PayRecalledOrderInput) (QuickSaleResultDTO, error) {
	return a.cloud.PayRecalledOrder(a.ctx, in)
}

// QuoteOrder 按已发布菜单向云端试算成交价，不创建订单、不收款。
func (a *App) QuoteOrder(in QuoteOrderInput) (QuoteOrderDTO, error) {
	return a.cloud.QuoteOrder(a.ctx, in)
}

// AddOrderItems 按幂等键向已有订单加菜，并返回服务端重算后的订单。
func (a *App) AddOrderItems(in AddOrderItemsInput) (OrderDetailDTO, error) {
	return a.cloud.AddOrderItems(a.ctx, in)
}

// ReturnOrderItem 按幂等键退回订单中的菜品并记录原因。退菜不是退款。
func (a *App) ReturnOrderItem(in ReturnOrderItemInput) (ReturnOrderItemResultDTO, error) {
	return a.cloud.ReturnOrderItem(a.ctx, in)
}

// GetOrderCashRefund 读取一张订单上已成功现金支付的可退余额。可退金额由服务端计算。
func (a *App) GetOrderCashRefund(orderID string) (OrderCashRefundContextDTO, error) {
	return a.cloud.GetOrderCashRefund(a.ctx, orderID)
}

// ListCashRefunds 分页查询当前门店的现金退款，供审批、拒绝或完成。
func (a *App) ListCashRefunds(in ListCashRefundsInput) (CashRefundPageDTO, error) {
	return a.cloud.ListCashRefunds(a.ctx, in)
}

// RequestCashRefund 按幂等键从订单发起现金退款申请。请求只带本次金额。
func (a *App) RequestCashRefund(in RequestCashRefundInput) (CashRefundResultDTO, error) {
	return a.cloud.RequestCashRefund(a.ctx, in)
}

// DecideCashRefund 按幂等键批准或拒绝现金退款。
func (a *App) DecideCashRefund(in DecideCashRefundInput) (CashRefundResultDTO, error) {
	return a.cloud.DecideCashRefund(a.ctx, in)
}

// CompleteCashRefund 按幂等键在当前班次完成已批准的现金退款。
func (a *App) CompleteCashRefund(in CompleteCashRefundInput) (CashRefundCompletionDTO, error) {
	return a.cloud.CompleteCashRefund(a.ctx, in)
}

// GetOrderRefundContext 读取一张订单的退款上下文：全部渠道支付可退余额与菜品可退数量。
func (a *App) GetOrderRefundContext(orderID string) (OrderRefundContextDTO, error) {
	return a.cloud.GetOrderRefundContext(a.ctx, orderID)
}

// RequestOrderRefund 按幂等键发起统一退款申请（整单或按菜品部分退款）。
func (a *App) RequestOrderRefund(in RequestOrderRefundInput) (CashRefundResultDTO, error) {
	return a.cloud.RequestOrderRefund(a.ctx, in)
}

// CompleteWechatRefund 按幂等键完成已批准的微信退款（原路退回）。
func (a *App) CompleteWechatRefund(refundID string) (WechatRefundResultDTO, error) {
	return a.cloud.CompleteWechatRefund(a.ctx, refundID)
}

// CreateQuickOrder 创建快速收银金额单（无菜品明细，落单即已确认可支付）。
func (a *App) CreateQuickOrder(in CreateQuickOrderInput) (QuickOrderDTO, error) {
	return a.cloud.CreateQuickOrder(a.ctx, in)
}

// CreateWechatMicropayPayment 扫顾客付款码发起收款（付款码不自动重试，结果未知时查单确认）。
// amount 为本次收款金额（分），0 表示收全部待付，混合支付时传小于待付的金额。
func (a *App) CreateWechatMicropayPayment(orderID, authCode string, amount int64) (WechatMicropayResultDTO, error) {
	return a.cloud.CreateWechatMicropayPayment(a.ctx, orderID, authCode, amount)
}

// CreateCashPayment 对已有订单登记一笔现金收款（整单结清或混合支付的部分现金）。
func (a *App) CreateCashPayment(in CreateCashPaymentInput) (PaymentResultDTO, error) {
	return a.cloud.CreateCashPayment(a.ctx, in)
}

// QueryWechatMicropayPayment 查询订单最近一笔付款码收款状态（服务端实时查单推进）。
func (a *App) QueryWechatMicropayPayment(orderID string) (WechatMicropayResultDTO, error) {
	return a.cloud.QueryWechatMicropayPayment(a.ctx, orderID)
}

// TransitionOrder 把订单流转到确认、制作、出餐、完成或取消，并返回服务端订单。
func (a *App) TransitionOrder(orderID, status string) (OrderDetailDTO, error) {
	return a.cloud.TransitionOrder(a.ctx, orderID, status)
}

// ListDiningAreas 通过云端客户端列出就餐区域。
func (a *App) ListDiningAreas() (DiningAreaListDTO, error) { return a.cloud.ListDiningAreas(a.ctx) }

// ListDiningTables 通过云端客户端列出桌台。
func (a *App) ListDiningTables() (DiningTableListDTO, error) {
	return a.cloud.ListDiningTables(a.ctx)
}

// CreateDiningArea 通过云端客户端创建就餐区域。
func (a *App) CreateDiningArea(in CreateDiningAreaInput) (DiningAreaDTO, error) {
	return a.cloud.CreateDiningArea(a.ctx, in)
}

// CreateDiningTable 通过云端客户端创建桌台。
func (a *App) CreateDiningTable(in CreateDiningTableInput) (DiningTableDTO, error) {
	return a.cloud.CreateDiningTable(a.ctx, in)
}

// UpdateDiningArea 通过云端客户端更新就餐区域。
func (a *App) UpdateDiningArea(areaID string, in UpdateDiningAreaInput) (DiningAreaDTO, error) {
	return a.cloud.UpdateDiningArea(a.ctx, areaID, in)
}

// ReorderDiningAreas 通过云端客户端调整就餐区域顺序。
func (a *App) ReorderDiningAreas(in ReorderDiningAreasInput) (DiningAreaListDTO, error) {
	return a.cloud.ReorderDiningAreas(a.ctx, in)
}

// SetDiningAreaStatus 通过云端客户端启用或停用就餐区域。
func (a *App) SetDiningAreaStatus(areaID string, status uint8) (DiningAreaDTO, error) {
	return a.cloud.SetDiningAreaStatus(a.ctx, areaID, status)
}

// UpdateDiningTable 通过云端客户端更新桌台。
func (a *App) UpdateDiningTable(tableID string, in UpdateDiningTableInput) (DiningTableDTO, error) {
	return a.cloud.UpdateDiningTable(a.ctx, tableID, in)
}

// SetDiningTableStatus 通过云端客户端启用或停用桌台。
func (a *App) SetDiningTableStatus(tableID string, status uint8) (DiningTableDTO, error) {
	return a.cloud.SetDiningTableStatus(a.ctx, tableID, status)
}

// SetTableQRStatus 通过云端客户端启用或停用桌码。
func (a *App) SetTableQRStatus(tableID string, status uint8) (DiningTableDTO, error) {
	return a.cloud.SetTableQRStatus(a.ctx, tableID, status)
}

// ResetTableQR 通过云端客户端重置桌码 token。
func (a *App) ResetTableQR(tableID string) (DiningTableDTO, error) {
	return a.cloud.ResetTableQR(a.ctx, tableID)
}

// GetTableMiniCode 通过云端客户端获取桌台的小程序码图片（version 为空时用服务端默认版本）。
func (a *App) GetTableMiniCode(tableID, version string) (TableMiniCodeDTO, error) {
	return a.cloud.GetTableMiniCode(a.ctx, tableID, version)
}

// OpenDiningSession 通过云端客户端开启桌台就餐会话。
func (a *App) OpenDiningSession(tableID string, in OpenDiningSessionInput) (DiningSessionDTO, error) {
	return a.cloud.OpenDiningSession(a.ctx, tableID, in)
}

// CloseDiningSession 通过云端客户端关闭桌台就餐会话。
func (a *App) CloseDiningSession(sessionID string) (DiningSessionDTO, error) {
	return a.cloud.CloseDiningSession(a.ctx, sessionID)
}

// TransferDiningSession 通过云端客户端把会话转到目标空闲桌台。
func (a *App) TransferDiningSession(sessionID, targetTableID string) (DiningSessionDTO, error) {
	return a.cloud.TransferDiningSession(a.ctx, sessionID, targetTableID)
}

// MergeDiningSession 通过云端客户端把源会话未结束订单合并到目标桌台会话。
func (a *App) MergeDiningSession(sessionID, targetTableID string) (DiningSessionDTO, error) {
	return a.cloud.MergeDiningSession(a.ctx, sessionID, targetTableID)
}

// GetOrder 通过云端客户端查询订单详情。
func (a *App) GetOrder(orderID string) (OrderDetailDTO, error) {
	return a.cloud.GetOrder(a.ctx, orderID)
}

// ListOrders 按当前门店分页查询历史订单。
func (a *App) ListOrders(in ListOrdersInput) (OrderPageDTO, error) {
	return a.cloud.ListOrders(a.ctx, in)
}

// DecideOrderAcceptance 通过云端客户端接单或拒单。拒单必须填写原因。
func (a *App) DecideOrderAcceptance(orderID, decision, reason string) (OrderAcceptanceDTO, error) {
	return a.cloud.DecideOrderAcceptance(a.ctx, orderID, decision, reason)
}

// SubmitTableOrder 通过云端客户端提交桌台订单并结账。
func (a *App) SubmitTableOrder(in TableSaleInput) (QuickSaleResultDTO, error) {
	return a.cloud.SubmitTableOrder(a.ctx, in)
}

// ListAdminRoles 通过云端客户端列出角色。
func (a *App) ListAdminRoles(in ListAdminRolesInput) (AdminRolePageDTO, error) {
	return a.cloud.ListAdminRoles(a.ctx, in)
}

// GetAdminRole 通过云端客户端查询角色详情。
func (a *App) GetAdminRole(roleID string) (AdminRoleDetailDTO, error) {
	return a.cloud.GetAdminRole(a.ctx, roleID)
}

// CreateAdminRole 通过云端客户端创建角色。
func (a *App) CreateAdminRole(in CreateAdminRoleInput) (AdminRoleDetailDTO, error) {
	return a.cloud.CreateAdminRole(a.ctx, in)
}

// UpdateAdminRole 通过云端客户端更新角色。
func (a *App) UpdateAdminRole(roleID string, in UpdateAdminRoleInput) (AdminRoleDetailDTO, error) {
	return a.cloud.UpdateAdminRole(a.ctx, roleID, in)
}

// SetAdminRoleStatus 通过云端客户端设置角色启用状态。
func (a *App) SetAdminRoleStatus(roleID string, status uint) (AdminRoleDetailDTO, error) {
	return a.cloud.SetAdminRoleStatus(a.ctx, roleID, status)
}

// ReplaceAdminRolePermissions 通过云端客户端替换角色的权限和菜单。
func (a *App) ReplaceAdminRolePermissions(roleID string, permissionIDs, menuIDs []string) (AdminRoleDetailDTO, error) {
	return a.cloud.ReplaceAdminRolePermissions(a.ctx, roleID, permissionIDs, menuIDs)
}

// ListAdminRoleMembers 通过云端客户端列出角色成员。
func (a *App) ListAdminRoleMembers(roleID string, input struct {
	Keyword  string `json:"keyword"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
}) (AdminRoleMemberPageDTO, error) {
	return a.cloud.ListAdminRoleMembers(a.ctx, roleID, input.Keyword, input.Page, input.PageSize)
}

// ListAdminRoleMemberCandidates 通过云端客户端列出可加入角色的用户。
func (a *App) ListAdminRoleMemberCandidates(roleID string, input struct {
	Keyword  string `json:"keyword"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
}) (AdminRoleMemberPageDTO, error) {
	return a.cloud.ListAdminRoleMemberCandidates(a.ctx, roleID, input.Keyword, input.Page, input.PageSize)
}

// AddAdminRoleMember 通过云端客户端把用户加入角色。
func (a *App) AddAdminRoleMember(roleID, userID string) (AdminRoleDetailDTO, error) {
	return a.cloud.AddAdminRoleMember(a.ctx, roleID, userID)
}

// RemoveAdminRoleMember 通过云端客户端把用户从角色移除。
func (a *App) RemoveAdminRoleMember(roleID, userID string) (AdminRoleDetailDTO, error) {
	return a.cloud.RemoveAdminRoleMember(a.ctx, roleID, userID)
}

// GetAdminPermissionTree 通过云端客户端查询权限树。
func (a *App) GetAdminPermissionTree() (AdminPermissionTreeDTO, error) {
	return a.cloud.GetAdminPermissionTree(a.ctx)
}

// ListTenants 通过云端客户端列出平台可管理的租户。
func (a *App) ListTenants(in ListTenantsInput) (TenantPageDTO, error) {
	return a.cloud.ListTenants(a.ctx, in)
}

// SelectTenant 通过云端客户端选择当前要管理的租户。
func (a *App) SelectTenant(tenantID string) (SessionDTO, error) {
	return a.cloud.SelectTenant(a.ctx, tenantID)
}

// CreateRestaurant 通过云端客户端创建餐厅租户。
func (a *App) CreateRestaurant(in CreateRestaurantInput) (TenantDTO, error) {
	return a.cloud.CreateRestaurant(a.ctx, in)
}

// UpdateRestaurant 通过云端客户端更新餐厅租户。
func (a *App) UpdateRestaurant(tenantID string, in UpdateRestaurantInput) (TenantDTO, error) {
	return a.cloud.UpdateRestaurant(a.ctx, tenantID, in)
}

// SetRestaurantStatus 通过云端客户端设置餐厅租户启用状态。
func (a *App) SetRestaurantStatus(tenantID string, status uint) (TenantDTO, error) {
	return a.cloud.SetRestaurantStatus(a.ctx, tenantID, status)
}

// ListRestaurantStores 通过云端客户端列出餐厅下的门店。
func (a *App) ListRestaurantStores(tenantID string) ([]RestaurantStoreDTO, error) {
	return a.cloud.ListRestaurantStores(a.ctx, tenantID)
}

// CreateRestaurantStore 通过云端客户端创建餐厅门店。
func (a *App) CreateRestaurantStore(tenantID string, in CreateRestaurantStoreInput) (RestaurantStoreDTO, error) {
	return a.cloud.CreateRestaurantStore(a.ctx, tenantID, in)
}

// UpdateRestaurantStore 通过云端客户端更新餐厅门店。
func (a *App) UpdateRestaurantStore(tenantID, storeID string, in CreateRestaurantStoreInput) (RestaurantStoreDTO, error) {
	return a.cloud.UpdateRestaurantStore(a.ctx, tenantID, storeID, in)
}

// SetRestaurantStoreStatus 通过云端客户端设置餐厅门店启用状态。
func (a *App) SetRestaurantStoreStatus(tenantID, storeID string, status uint) (RestaurantStoreDTO, error) {
	return a.cloud.SetRestaurantStoreStatus(a.ctx, tenantID, storeID, status)
}

// GetStoreSettings 通过云端客户端查询门店设置。
func (a *App) GetStoreSettings() (StoreSettingsDTO, error) {
	return a.cloud.GetStoreSettings(a.ctx)
}

// UpdateStoreSettings 通过云端客户端更新门店设置。
func (a *App) UpdateStoreSettings(in UpdateStoreSettingsInput) (StoreSettingsDTO, error) {
	return a.cloud.UpdateStoreSettings(a.ctx, in)
}

// SetStoreStatus 通过云端客户端设置门店启用状态。
func (a *App) SetStoreStatus(status uint) (StoreSettingsDTO, error) {
	return a.cloud.SetStoreStatus(a.ctx, status)
}

// ListCashDrawers 通过云端客户端列出钱箱。
func (a *App) ListCashDrawers() ([]CashDrawerDTO, error) {
	return a.cloud.ListCashDrawers(a.ctx)
}

// CreateCashDrawer 通过云端客户端创建钱箱。
func (a *App) CreateCashDrawer(in CreateCashDrawerInput) (CashDrawerDTO, error) {
	return a.cloud.CreateCashDrawer(a.ctx, in)
}

// UpdateCashDrawer 通过云端客户端更新钱箱。
func (a *App) UpdateCashDrawer(drawerID string, in UpdateCashDrawerInput) (CashDrawerDTO, error) {
	return a.cloud.UpdateCashDrawer(a.ctx, drawerID, in)
}

// SetCashDrawerStatus 通过云端客户端设置钱箱启用状态。
func (a *App) SetCashDrawerStatus(drawerID string, status uint) (CashDrawerDTO, error) {
	return a.cloud.SetCashDrawerStatus(a.ctx, drawerID, status)
}

// SetDefaultCashDrawer 通过云端客户端设置默认钱箱。
func (a *App) SetDefaultCashDrawer(drawerID string) (CashDrawerDTO, error) {
	return a.cloud.SetDefaultCashDrawer(a.ctx, drawerID)
}

// ListShifts 通过云端客户端列出班次。
func (a *App) ListShifts(in ListShiftsInput) (ShiftPageDTO, error) {
	return a.cloud.ListShifts(a.ctx, in)
}

// GetShift 通过云端客户端查询班次详情。
func (a *App) GetShift(shiftID string) (ShiftDetailDTO, error) {
	return a.cloud.GetShift(a.ctx, shiftID)
}

// CreateShiftCashMovement 通过云端客户端登记班次现金出入。
func (a *App) CreateShiftCashMovement(shiftID string, in CreateShiftCashMovementInput) (CashMovementDTO, error) {
	return a.cloud.CreateShiftCashMovement(a.ctx, shiftID, in)
}

// CloseShift 通过云端客户端关闭班次。
func (a *App) CloseShift(shiftID string, in CloseShiftInput) (ShiftDTO, error) {
	return a.cloud.CloseShift(a.ctx, shiftID, in)
}

// ListHandoverCandidates 通过云端客户端列出交班候选人。
func (a *App) ListHandoverCandidates(shiftID string) ([]HandoverCandidateDTO, error) {
	return a.cloud.ListHandoverCandidates(a.ctx, shiftID)
}

// HandoverShift 通过云端客户端将班次交接给继任者。
func (a *App) HandoverShift(shiftID string, in HandoverShiftInput) (HandoverShiftResultDTO, error) {
	return a.cloud.HandoverShift(a.ctx, shiftID, in)
}

// ListCatalogCategories 通过云端客户端列出商品分类。
func (a *App) ListCatalogCategories(in CatalogListInput) (CatalogCategoryPageDTO, error) {
	return a.cloud.ListCatalogCategories(a.ctx, in)
}

// CreateCatalogCategory 通过云端客户端创建商品分类。
func (a *App) CreateCatalogCategory(in CatalogCategoryInput) (CatalogCategoryDTO, error) {
	return a.cloud.CreateCatalogCategory(a.ctx, in)
}

// UpdateCatalogCategory 通过云端客户端更新商品分类。
func (a *App) UpdateCatalogCategory(categoryID string, in CatalogCategoryInput) (CatalogCategoryDTO, error) {
	return a.cloud.UpdateCatalogCategory(a.ctx, categoryID, in)
}

// SetCatalogCategoryStatus 通过云端客户端设置商品分类状态。
func (a *App) SetCatalogCategoryStatus(categoryID string, status uint8) (CatalogCategoryDTO, error) {
	return a.cloud.SetCatalogCategoryStatus(a.ctx, categoryID, status)
}

// DeleteCatalogCategory 通过云端客户端删除商品分类。
func (a *App) DeleteCatalogCategory(categoryID string) (CatalogCategoryDTO, error) {
	return a.cloud.DeleteCatalogCategory(a.ctx, categoryID)
}

// ListCatalogProducts 通过云端客户端列出商品。
func (a *App) ListCatalogProducts(in CatalogListInput) (CatalogProductPageDTO, error) {
	return a.cloud.ListCatalogProducts(a.ctx, in)
}

// GetCatalogProductDetail 通过云端客户端查询商品管理详情。
func (a *App) GetCatalogProductDetail(productID string) (CatalogProductDetailDTO, error) {
	return a.cloud.GetCatalogProductDetail(a.ctx, productID)
}

// CreateCatalogProduct 通过云端客户端创建商品。
func (a *App) CreateCatalogProduct(in CatalogProductInput) (CatalogProductDTO, error) {
	return a.cloud.CreateCatalogProduct(a.ctx, in)
}

// UpdateCatalogProduct 通过云端客户端更新商品。
func (a *App) UpdateCatalogProduct(productID string, in CatalogProductInput) (CatalogProductDTO, error) {
	return a.cloud.UpdateCatalogProduct(a.ctx, productID, in)
}

// SetCatalogProductStatus 通过云端客户端设置商品状态。
func (a *App) SetCatalogProductStatus(productID string, status uint8) (CatalogProductDTO, error) {
	return a.cloud.SetCatalogProductStatus(a.ctx, productID, status)
}

// DeleteCatalogProduct 通过云端客户端删除商品。
func (a *App) DeleteCatalogProduct(productID string) (CatalogProductDTO, error) {
	return a.cloud.DeleteCatalogProduct(a.ctx, productID)
}

// CreateCatalogSKU 通过云端客户端创建商品 SKU。
func (a *App) CreateCatalogSKU(in CatalogSKUInput) (CatalogSKUDTO, error) {
	return a.cloud.CreateCatalogSKU(a.ctx, in)
}

// UpdateCatalogSKU 通过云端客户端更新商品 SKU。
func (a *App) UpdateCatalogSKU(skuID string, in CatalogSKUInput) (CatalogSKUDTO, error) {
	return a.cloud.UpdateCatalogSKU(a.ctx, skuID, in)
}

// SetCatalogSKUStatus 通过云端客户端设置 SKU 状态。
func (a *App) SetCatalogSKUStatus(skuID string, status uint8) (CatalogSKUDTO, error) {
	return a.cloud.SetCatalogSKUStatus(a.ctx, skuID, status)
}

// ListCatalogSpecGroups 通过云端客户端列出规格组。
func (a *App) ListCatalogSpecGroups(in CatalogListInput) (CatalogSpecGroupPageDTO, error) {
	return a.cloud.ListCatalogSpecGroups(a.ctx, in)
}

// CreateCatalogSpecGroup 通过云端客户端创建规格组。
func (a *App) CreateCatalogSpecGroup(in CatalogSpecGroupInput) (CatalogSpecGroupDTO, error) {
	return a.cloud.CreateCatalogSpecGroup(a.ctx, in)
}

// UpdateCatalogSpecGroup 通过云端客户端更新规格组。
func (a *App) UpdateCatalogSpecGroup(groupID string, in CatalogSpecGroupInput) (CatalogSpecGroupDTO, error) {
	return a.cloud.UpdateCatalogSpecGroup(a.ctx, groupID, in)
}

// SetCatalogSpecGroupStatus 通过云端客户端设置规格组状态。
func (a *App) SetCatalogSpecGroupStatus(groupID string, status uint8) (CatalogSpecGroupDTO, error) {
	return a.cloud.SetCatalogSpecGroupStatus(a.ctx, groupID, status)
}

// CreateCatalogSpecValue 通过云端客户端创建规格值。
func (a *App) CreateCatalogSpecValue(in CatalogSpecValueInput) (CatalogSpecValueDTO, error) {
	return a.cloud.CreateCatalogSpecValue(a.ctx, in)
}

// UpdateCatalogSpecValue 通过云端客户端更新规格值。
func (a *App) UpdateCatalogSpecValue(valueID string, in CatalogSpecValueInput) (CatalogSpecValueDTO, error) {
	return a.cloud.UpdateCatalogSpecValue(a.ctx, valueID, in)
}

// SetCatalogSpecValueStatus 通过云端客户端设置规格值状态。
func (a *App) SetCatalogSpecValueStatus(valueID string, status uint8) (CatalogSpecValueDTO, error) {
	return a.cloud.SetCatalogSpecValueStatus(a.ctx, valueID, status)
}

// BindProductSpecGroup 通过云端客户端把规格组绑定到商品。
func (a *App) BindProductSpecGroup(productID, specGroupID string, sortOrder int) error {
	return a.cloud.BindProductSpecGroup(a.ctx, productID, specGroupID, sortOrder)
}

// BindSKUSpecValue 通过云端客户端把规格值绑定到 SKU。
func (a *App) BindSKUSpecValue(skuID, specValueID string) error {
	return a.cloud.BindSKUSpecValue(a.ctx, skuID, specValueID)
}

// ListCatalogModifierGroups 通过云端客户端列出加料分组。
func (a *App) ListCatalogModifierGroups(in CatalogListInput) (CatalogModifierGroupPageDTO, error) {
	return a.cloud.ListCatalogModifierGroups(a.ctx, in)
}

// CreateCatalogModifierGroup 通过云端客户端创建加料分组。
func (a *App) CreateCatalogModifierGroup(in CatalogModifierGroupInput) (CatalogModifierGroupDTO, error) {
	return a.cloud.CreateCatalogModifierGroup(a.ctx, in)
}

// UpdateCatalogModifierGroup 通过云端客户端更新加料分组。
func (a *App) UpdateCatalogModifierGroup(groupID string, in CatalogModifierGroupInput) (CatalogModifierGroupDTO, error) {
	return a.cloud.UpdateCatalogModifierGroup(a.ctx, groupID, in)
}

// SetCatalogModifierGroupStatus 通过云端客户端设置加料分组状态。
func (a *App) SetCatalogModifierGroupStatus(groupID string, status uint8) (CatalogModifierGroupDTO, error) {
	return a.cloud.SetCatalogModifierGroupStatus(a.ctx, groupID, status)
}

// CreateCatalogModifier 通过云端客户端创建加料项。
func (a *App) CreateCatalogModifier(in CatalogModifierInput) (CatalogModifierDTO, error) {
	return a.cloud.CreateCatalogModifier(a.ctx, in)
}

// UpdateCatalogModifier 通过云端客户端更新加料项。
func (a *App) UpdateCatalogModifier(modifierID string, in CatalogModifierInput) (CatalogModifierDTO, error) {
	return a.cloud.UpdateCatalogModifier(a.ctx, modifierID, in)
}

// SetCatalogModifierStatus 通过云端客户端设置加料项状态。
func (a *App) SetCatalogModifierStatus(modifierID string, status uint8) (CatalogModifierDTO, error) {
	return a.cloud.SetCatalogModifierStatus(a.ctx, modifierID, status)
}

// BindProductModifierGroup 通过云端客户端把加料分组绑定到商品。
func (a *App) BindProductModifierGroup(productID, modifierGroupID string, minSelect, maxSelect *uint, sortOrder int) error {
	return a.cloud.BindProductModifierGroup(a.ctx, productID, modifierGroupID, minSelect, maxSelect, sortOrder)
}

// ListCatalogCombos 通过云端客户端列出套餐。
func (a *App) ListCatalogCombos(in CatalogListInput) (CatalogComboPageDTO, error) {
	return a.cloud.ListCatalogCombos(a.ctx, in)
}

// GetCatalogComboDetail 通过云端客户端查询套餐详情。
func (a *App) GetCatalogComboDetail(comboID string) (CatalogComboDTO, error) {
	return a.cloud.GetCatalogComboDetail(a.ctx, comboID)
}

// CreateCatalogCombo 通过云端客户端创建套餐。
func (a *App) CreateCatalogCombo(in CatalogComboInput) (CatalogComboDTO, error) {
	return a.cloud.CreateCatalogCombo(a.ctx, in)
}

// UpdateCatalogCombo 通过云端客户端更新套餐。
func (a *App) UpdateCatalogCombo(comboID string, in CatalogComboInput) (CatalogComboDTO, error) {
	return a.cloud.UpdateCatalogCombo(a.ctx, comboID, in)
}

// SetCatalogComboStatus 通过云端客户端设置套餐状态。
func (a *App) SetCatalogComboStatus(comboID string, status uint8) (CatalogComboDTO, error) {
	return a.cloud.SetCatalogComboStatus(a.ctx, comboID, status)
}

// CreateCatalogComboGroup 通过云端客户端创建套餐分组。
func (a *App) CreateCatalogComboGroup(comboID string, in CatalogComboGroupInput) (CatalogComboGroupDTO, error) {
	return a.cloud.CreateCatalogComboGroup(a.ctx, comboID, in)
}

// UpdateCatalogComboGroup 通过云端客户端更新套餐分组。
func (a *App) UpdateCatalogComboGroup(groupID string, in CatalogComboGroupInput) (CatalogComboGroupDTO, error) {
	return a.cloud.UpdateCatalogComboGroup(a.ctx, groupID, in)
}

// CreateCatalogComboOption 通过云端客户端创建套餐选项。
func (a *App) CreateCatalogComboOption(groupID string, in CatalogComboOptionInput) (CatalogComboOptionDTO, error) {
	return a.cloud.CreateCatalogComboOption(a.ctx, groupID, in)
}

// UpdateCatalogComboOption 通过云端客户端更新套餐选项。
func (a *App) UpdateCatalogComboOption(optionID string, in CatalogComboOptionInput) (CatalogComboOptionDTO, error) {
	return a.cloud.UpdateCatalogComboOption(a.ctx, optionID, in)
}

// SetCatalogComboOptionStatus 通过云端客户端设置套餐选项状态。
func (a *App) SetCatalogComboOptionStatus(optionID string, status uint8) (CatalogComboOptionDTO, error) {
	return a.cloud.SetCatalogComboOptionStatus(a.ctx, optionID, status)
}

// ListCatalogComboItems 通过云端客户端列出套餐组成项。
func (a *App) ListCatalogComboItems(comboID string) (CatalogComboItemsDTO, error) {
	return a.cloud.ListCatalogComboItems(a.ctx, comboID)
}

// CreateCatalogComboItem 通过云端客户端新增套餐组成项。
func (a *App) CreateCatalogComboItem(comboID string, in CatalogComboItemInput) (CatalogComboItemDTO, error) {
	return a.cloud.CreateCatalogComboItem(a.ctx, comboID, in)
}

// UpdateCatalogComboItem 通过云端客户端更新套餐组成项。
func (a *App) UpdateCatalogComboItem(itemID string, in CatalogComboItemInput) (CatalogComboItemDTO, error) {
	return a.cloud.UpdateCatalogComboItem(a.ctx, itemID, in)
}

// DeleteCatalogComboItem 通过云端客户端删除套餐组成项。
func (a *App) DeleteCatalogComboItem(itemID string) (CatalogComboItemDTO, error) {
	return a.cloud.DeleteCatalogComboItem(a.ctx, itemID)
}

// GetCatalogSKUStock 通过云端客户端查询 SKU 门店库存。
func (a *App) GetCatalogSKUStock(skuID string) (CatalogSKUStockDTO, error) {
	return a.cloud.GetCatalogSKUStock(a.ctx, skuID)
}

// SetCatalogSKUStock 通过云端客户端设置 SKU 门店库存。
func (a *App) SetCatalogSKUStock(skuID string, in CatalogSKUStockInput) (CatalogSKUStockDTO, error) {
	return a.cloud.SetCatalogSKUStock(a.ctx, skuID, in)
}

// ListCatalogStockMovements 通过云端客户端分页列出 SKU 库存流水。
func (a *App) ListCatalogStockMovements(skuID string, page, pageSize int) (CatalogStockMovementPageDTO, error) {
	return a.cloud.ListCatalogStockMovements(a.ctx, skuID, page, pageSize)
}

// ListCatalogUnits 通过云端客户端列出商品单位。
func (a *App) ListCatalogUnits() (CatalogUnitsDTO, error) {
	return a.cloud.ListCatalogUnits(a.ctx)
}

// CreateCatalogUnit 通过云端客户端创建商品单位。
func (a *App) CreateCatalogUnit(in CatalogUnitInput) (CatalogUnitDTO, error) {
	return a.cloud.CreateCatalogUnit(a.ctx, in)
}

// UpdateCatalogUnit 通过云端客户端更新商品单位。
func (a *App) UpdateCatalogUnit(unitID string, in CatalogUnitInput) (CatalogUnitDTO, error) {
	return a.cloud.UpdateCatalogUnit(a.ctx, unitID, in)
}

// SetCatalogUnitStatus 通过云端客户端设置商品单位状态。
func (a *App) SetCatalogUnitStatus(unitID string, status uint8) (CatalogUnitDTO, error) {
	return a.cloud.SetCatalogUnitStatus(a.ctx, unitID, status)
}

// DeleteCatalogUnit 通过云端客户端删除商品单位。
func (a *App) DeleteCatalogUnit(unitID string) (CatalogUnitDTO, error) {
	return a.cloud.DeleteCatalogUnit(a.ctx, unitID)
}

// PutStoreSKUOverride 通过云端客户端设置门店 SKU 覆盖配置。
func (a *App) PutStoreSKUOverride(skuID string, in StoreSKUOverrideInput) (StoreSKUOverrideDTO, error) {
	return a.cloud.PutStoreSKUOverride(a.ctx, skuID, in)
}

// MarkStoreSKUSoldOut 通过云端客户端将门店 SKU 标记为沽清。
func (a *App) MarkStoreSKUSoldOut(skuID string) (StoreSKUOverrideDTO, error) {
	return a.cloud.MarkStoreSKUSoldOut(a.ctx, skuID)
}

// RestoreStoreSKUAvailability 通过云端客户端恢复门店 SKU 的可售状态。
func (a *App) RestoreStoreSKUAvailability(skuID string) (StoreSKUOverrideDTO, error) {
	return a.cloud.RestoreStoreSKUAvailability(a.ctx, skuID)
}

// GetDraftMenu 通过云端客户端查询草稿菜单。
func (a *App) GetDraftMenu() (DraftMenuDTO, error) { return a.cloud.GetDraftMenu(a.ctx) }

// PublishMenu 通过云端客户端发布当前草稿菜单。
func (a *App) PublishMenu() (MenuPublicationDTO, error) { return a.cloud.PublishMenu(a.ctx) }

// ListMenuPublications 通过云端客户端列出已发布的菜单版本。
func (a *App) ListMenuPublications(page, pageSize int) (MenuPublicationPageDTO, error) {
	return a.cloud.ListMenuPublications(a.ctx, page, pageSize)
}

// GetPublishedMenuVersion 通过云端客户端查询指定版本的已发布菜单。
func (a *App) GetPublishedMenuVersion(version uint64) (MenuPublicationDTO, error) {
	return a.cloud.GetPublishedMenuVersion(a.ctx, version)
}

// ListPrinters 通过云端客户端列出门店打印机配置。
func (a *App) ListPrinters() (PrinterListDTO, error) { return a.cloud.ListPrinters(a.ctx) }

// CreatePrinter 通过云端客户端添加打印机。
func (a *App) CreatePrinter(in CreatePrinterInput) (StorePrinterDTO, error) {
	return a.cloud.CreatePrinter(a.ctx, in)
}

// UpdatePrinter 通过云端客户端编辑打印机。
func (a *App) UpdatePrinter(printerID string, in UpdatePrinterInput) (StorePrinterDTO, error) {
	return a.cloud.UpdatePrinter(a.ctx, printerID, in)
}

// DeletePrinter 通过云端客户端删除打印机。
func (a *App) DeletePrinter(printerID string) error { return a.cloud.DeletePrinter(a.ctx, printerID) }

// TestPrint 通过云端客户端发送测试小票。
func (a *App) TestPrint(printerID string) error { return a.cloud.TestPrint(a.ctx, printerID) }

// UpdatePrintSettings 通过云端客户端保存门店打印设置。
func (a *App) UpdatePrintSettings(in StorePrintSettingsDTO) (StorePrintSettingsDTO, error) {
	return a.cloud.UpdatePrintSettings(a.ctx, in)
}

// GetWechatPayConfig 通过云端客户端获取当前租户的微信支付配置（密钥不回显）。
func (a *App) GetWechatPayConfig() (TenantPayConfigDTO, error) {
	return a.cloud.GetWechatPayConfig(a.ctx)
}

// SaveWechatPayConfig 通过云端客户端保存当前租户的微信支付配置。
func (a *App) SaveWechatPayConfig(in SavePayConfigInput) (TenantPayConfigDTO, error) {
	return a.cloud.SaveWechatPayConfig(a.ctx, in)
}

// IsOnline 返回当前联网状态，前端启动时取初值，之后靠 nova:store-event 的 online/offline 事件更新。
func (a *App) IsOnline() bool { return a.cloud.IsOnline() }

// HasUnconfirmedPending 报告是否存在重启前未确认的交易，前端据此提示重试同一笔。
func (a *App) HasUnconfirmedPending() bool { return a.cloud.HasUnconfirmedPending() }

// ListAuditEvents 分页查询当前门店操作日志。
func (a *App) ListAuditEvents(in ListAuditEventsInput) (AuditEventPageDTO, error) {
	return a.cloud.ListAuditEvents(a.ctx, in)
}

// GetAppVersion 返回桌面端版本号。
func (a *App) GetAppVersion() string { return a.cloud.GetAppVersion() }

// CheckForUpdate 检查桌面端是否有新版本。
func (a *App) CheckForUpdate() (UpdateCheckDTO, error) { return a.cloud.CheckForUpdate(a.ctx) }

// DownloadUpdate 下载桌面端更新包到下载目录。
func (a *App) DownloadUpdate(downloadURL string) (string, error) {
	return a.cloud.DownloadUpdate(a.ctx, downloadURL)
}

// ListAppReleases 查询桌面版本发布历史（平台超管）。
func (a *App) ListAppReleases() ([]AppReleaseDTO, error) { return a.cloud.ListAppReleases(a.ctx) }
