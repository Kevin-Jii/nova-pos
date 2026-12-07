package finance

import (
	"api-server/api/finance/v1"
	"context"
)

type IFinanceV1 interface {
	// ListCashDrawers 列出指定门店的钱箱。
	ListCashDrawers(context.Context, *v1.ListCashDrawersReq) (*v1.ListCashDrawersRes, error)
	// CreateCashDrawer 在指定门店创建钱箱。
	CreateCashDrawer(context.Context, *v1.CreateCashDrawerReq) (*v1.CreateCashDrawerRes, error)
	// UpdateCashDrawer 更新指定钱箱的名称和绑定设备。
	UpdateCashDrawer(context.Context, *v1.UpdateCashDrawerReq) (*v1.UpdateCashDrawerRes, error)
	// SetCashDrawerStatus 更新指定钱箱的启用状态。
	SetCashDrawerStatus(context.Context, *v1.SetCashDrawerStatusReq) (*v1.SetCashDrawerStatusRes, error)
	// SetDefaultCashDrawer 将指定钱箱设为门店默认钱箱。
	SetDefaultCashDrawer(context.Context, *v1.SetDefaultCashDrawerReq) (*v1.SetDefaultCashDrawerRes, error)
	// GetCurrentShift 获取指定门店当前的开放班次；没有开放班次时返回未找到。
	GetCurrentShift(context.Context, *v1.GetCurrentShiftReq) (*v1.GetCurrentShiftRes, error)
	// GetMyCurrentShift 查询当前登录用户的开放班次，不要求已选门店。
	GetMyCurrentShift(context.Context, *v1.GetMyCurrentShiftReq) (*v1.GetMyCurrentShiftRes, error)
	// ListShifts 分页查询指定门店的班次，可按状态过滤。
	ListShifts(context.Context, *v1.ListShiftsReq) (*v1.ListShiftsRes, error)
	// GetShift 获取指定班次详情。
	GetShift(context.Context, *v1.GetShiftReq) (*v1.GetShiftRes, error)
	// OpenShift 在指定钱箱上开班，并记录备用金。
	OpenShift(context.Context, *v1.OpenShiftReq) (*v1.OpenShiftRes, error)
	// CreateShiftCashMovement 为指定班次登记一笔现金出入。
	CreateShiftCashMovement(context.Context, *v1.CreateShiftCashMovementReq) (*v1.CreateShiftCashMovementRes, error)
	// CloseShift 按实盘现金关闭指定班次。
	CloseShift(context.Context, *v1.CloseShiftReq) (*v1.CloseShiftRes, error)
	// ListHandoverCandidates 列出可交接该班次的人员。
	ListHandoverCandidates(context.Context, *v1.ListHandoverCandidatesReq) (*v1.ListHandoverCandidatesRes, error)
	// HandoverShift 将班次交接给指定继任者，并按实盘现金结转。
	HandoverShift(context.Context, *v1.HandoverShiftReq) (*v1.HandoverShiftRes, error)
	// CreateCashPayment 为订单创建现金收款。
	CreateCashPayment(context.Context, *v1.CreateCashPaymentReq) (*v1.CreateCashPaymentRes, error)
	// GetOrderCashRefund 查询一张订单上已成功现金支付的可退金额。
	GetOrderCashRefund(context.Context, *v1.GetOrderCashRefundReq) (*v1.GetOrderCashRefundRes, error)
	// ListCashRefunds 分页查询当前门店的现金退款。
	ListCashRefunds(context.Context, *v1.ListCashRefundsReq) (*v1.ListCashRefundsRes, error)
	// RequestCashRefund 按幂等键发起现金退款申请。
	RequestCashRefund(context.Context, *v1.RequestCashRefundReq) (*v1.RequestCashRefundRes, error)
	// DecideCashRefund 审批现金退款申请。
	DecideCashRefund(context.Context, *v1.DecideCashRefundReq) (*v1.DecideCashRefundRes, error)
	// CompleteCashRefund 在指定班次上完成现金退款。
	CompleteCashRefund(context.Context, *v1.CompleteCashRefundReq) (*v1.CompleteCashRefundRes, error)
	// GetOrderRefund 查询订单退款上下文（全部渠道可退余额与菜品可退数量）。
	GetOrderRefund(context.Context, *v1.GetOrderRefundReq) (*v1.GetOrderRefundRes, error)
	// RequestOrderRefund 按幂等键发起统一退款申请（整单或按菜品）。
	RequestOrderRefund(context.Context, *v1.RequestOrderRefundReq) (*v1.RequestOrderRefundRes, error)
	// CompleteWechatRefund 完成已批准的微信退款（调微信退款接口）。
	CompleteWechatRefund(context.Context, *v1.CompleteWechatRefundReq) (*v1.CompleteWechatRefundRes, error)
	// ListAuditEvents 分页查询收银相关审计事件。
	ListAuditEvents(context.Context, *v1.ListAuditEventsReq) (*v1.ListAuditEventsRes, error)
	// GetWechatPayConfig 查询当前租户的微信支付配置（密钥不回显）。
	GetWechatPayConfig(context.Context, *v1.GetWechatPayConfigReq) (*v1.GetWechatPayConfigRes, error)
	// SaveWechatPayConfig 保存当前租户的微信支付配置，APIv3 密钥只写不读。
	SaveWechatPayConfig(context.Context, *v1.SaveWechatPayConfigReq) (*v1.SaveWechatPayConfigRes, error)
}
