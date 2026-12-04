package v1

import (
	"api-server/internal/model"
	"github.com/gogf/gf/v2/frame/g"
)

type ListCashDrawersReq struct {
	g.Meta  `path:"/api/v1/stores/{storeId}/cash-drawers" tags:"现金资金管理" method:"get" summary:"查询钱箱列表" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
}
type ListCashDrawersRes struct {
	Items []model.CashDrawer `json:"items"`
}

type CreateCashDrawerReq struct {
	g.Meta   `path:"/api/v1/stores/{storeId}/cash-drawers" tags:"现金资金管理" method:"post" summary:"创建钱箱" security:"Bearer"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:1,26"`
	Name     string `json:"name" v:"required|length:1,128"`
	DeviceID string `json:"deviceId" v:"length:0,128"`
}
type CreateCashDrawerRes model.CashDrawer

type UpdateCashDrawerReq struct {
	g.Meta   `path:"/api/v1/stores/{storeId}/cash-drawers/{drawerId}" tags:"现金资金管理" method:"put" summary:"更新钱箱" security:"Bearer"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:1,26"`
	DrawerID string `json:"drawerId" in:"path" v:"required|length:1,26"`
	Name     string `json:"name" v:"required|length:1,128"`
	DeviceID string `json:"deviceId" v:"length:0,128"`
}
type UpdateCashDrawerRes model.CashDrawer

type SetCashDrawerStatusReq struct {
	g.Meta   `path:"/api/v1/stores/{storeId}/cash-drawers/{drawerId}/status" tags:"现金资金管理" method:"put" summary:"启用或停用钱箱" security:"Bearer"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:1,26"`
	DrawerID string `json:"drawerId" in:"path" v:"required|length:1,26"`
	Status   uint   `json:"status" v:"required|in:1,2"`
}
type SetCashDrawerStatusRes model.CashDrawer

type SetDefaultCashDrawerReq struct {
	g.Meta   `path:"/api/v1/stores/{storeId}/cash-drawers/{drawerId}/default" tags:"现金资金管理" method:"put" summary:"设置默认钱箱" security:"Bearer"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:1,26"`
	DrawerID string `json:"drawerId" in:"path" v:"required|length:1,26"`
}
type SetDefaultCashDrawerRes model.CashDrawer

type GetCurrentShiftReq struct {
	g.Meta  `path:"/api/v1/stores/{storeId}/shifts/current" tags:"现金资金管理" method:"get" summary:"查询当前开放班次" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
}
type GetCurrentShiftRes model.Shift

type GetMyCurrentShiftReq struct {
	g.Meta `path:"/api/v1/me/shifts/current" tags:"现金资金管理" method:"get" summary:"查询当前用户的开放班次" security:"Bearer"`
}
type GetMyCurrentShiftRes model.Shift

type ListShiftsReq struct {
	g.Meta   `path:"/api/v1/stores/{storeId}/shifts" tags:"现金资金管理" method:"get" summary:"查询班次历史" security:"Bearer"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:1,26"`
	Status   string `json:"status" in:"query" v:"length:0,16"`
	Page     int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListShiftsRes model.ShiftPage

type GetShiftReq struct {
	g.Meta  `path:"/api/v1/stores/{storeId}/shifts/{shiftId}" tags:"现金资金管理" method:"get" summary:"查询班次明细" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
	ShiftID string `json:"shiftId" in:"path" v:"required|length:1,26"`
}
type GetShiftRes model.ShiftDetail

type CreateShiftCashMovementReq struct {
	g.Meta       `path:"/api/v1/stores/{storeId}/shifts/{shiftId}/movements" tags:"现金资金管理" method:"post" summary:"登记班次现金支出或缴款" security:"Bearer"`
	StoreID      string `json:"storeId" in:"path" v:"required|length:1,26"`
	ShiftID      string `json:"shiftId" in:"path" v:"required|length:1,26"`
	MovementType string `json:"movementType" v:"required|in:cash_out,cash_drop"`
	Amount       int64  `json:"amount" v:"required|min:1"`
	Reason       string `json:"reason" v:"required|length:1,500"`
}
type CreateShiftCashMovementRes model.CashMovement

type OpenShiftReq struct {
	g.Meta             `path:"/api/v1/stores/{storeId}/shifts" tags:"现金资金管理" method:"post" summary:"开启现金班次" security:"Bearer"`
	StoreID            string `json:"storeId" in:"path" v:"required|length:1,26"`
	DrawerID           string `json:"drawerId" v:"required|length:1,26"`
	OpeningFloatAmount int64  `json:"openingFloatAmount" v:"min:0"`
	Note               string `json:"note" v:"length:0,500"`
}
type OpenShiftRes model.Shift

type CloseShiftReq struct {
	g.Meta           `path:"/api/v1/stores/{storeId}/shifts/{shiftId}/close" tags:"现金资金管理" method:"post" summary:"关闭并核对现金班次" security:"Bearer"`
	StoreID          string `json:"storeId" in:"path" v:"required|length:1,26"`
	ShiftID          string `json:"shiftId" in:"path" v:"required|length:1,26"`
	ActualCashAmount int64  `json:"actualCashAmount" v:"min:0"`
	Note             string `json:"note" v:"length:0,500"`
}
type CloseShiftRes model.Shift

type ListHandoverCandidatesReq struct {
	g.Meta  `path:"/api/v1/stores/{storeId}/shifts/{shiftId}/handover-candidates" tags:"现金资金管理" method:"get" summary:"查询可接班同事" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
	ShiftID string `json:"shiftId" in:"path" v:"required|length:1,26"`
}
type ListHandoverCandidatesRes struct {
	Items []model.HandoverCandidate `json:"items"`
}

type HandoverShiftReq struct {
	g.Meta           `path:"/api/v1/stores/{storeId}/shifts/{shiftId}/handover" tags:"现金资金管理" method:"post" summary:"交班给同事并开启新班次" security:"Bearer"`
	StoreID          string `json:"storeId" in:"path" v:"required|length:1,26"`
	ShiftID          string `json:"shiftId" in:"path" v:"required|length:1,26"`
	SuccessorUserID  string `json:"successorUserId" v:"required|length:1,26"`
	ActualCashAmount int64  `json:"actualCashAmount" v:"min:0"`
	Note             string `json:"note" v:"length:0,500"`
}
type HandoverShiftRes model.HandoverShiftResult

type CreateCashPaymentReq struct {
	g.Meta         `path:"/api/v1/stores/{storeId}/orders/{orderId}/payments/cash" tags:"现金资金管理" method:"post" summary:"创建现金支付" security:"Bearer"`
	StoreID        string `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID        string `json:"orderId" in:"path" v:"required|length:1,26"`
	IdempotencyKey string `json:"Idempotency-Key" in:"header" v:"required|length:1,128"`
	ShiftID        string `json:"shiftId" v:"required|length:1,26"`
	Amount         int64  `json:"amount" v:"required|min:1"`
	ReceivedAmount int64  `json:"receivedAmount" v:"required|min:1"`
}
type CreateCashPaymentRes model.CashPaymentResult

type RequestCashRefundReq struct {
	g.Meta               `path:"/api/v1/stores/{storeId}/orders/{orderId}/refunds/cash" tags:"现金资金管理" method:"post" summary:"申请现金退款" security:"Bearer"`
	StoreID              string `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID              string `json:"orderId" in:"path" v:"required|length:1,26"`
	IdempotencyKey       string `json:"Idempotency-Key" in:"header" v:"required|length:1,128"`
	PaymentTransactionID string `json:"paymentTransactionId" v:"required|length:1,26"`
	Amount               int64  `json:"amount" v:"required|min:1"`
	Reason               string `json:"reason" v:"required|length:1,500"`
}
type RequestCashRefundRes model.CashRefundResult

type DecideCashRefundReq struct {
	g.Meta          `path:"/api/v1/stores/{storeId}/refunds/{refundId}/decision" tags:"现金资金管理" method:"post" summary:"批准或拒绝现金退款" security:"Bearer"`
	StoreID         string `json:"storeId" in:"path" v:"required|length:1,26"`
	RefundID        string `json:"refundId" in:"path" v:"required|length:1,26"`
	IdempotencyKey  string `json:"Idempotency-Key" in:"header" v:"required|length:1,128"`
	Approve         *bool  `json:"approve" v:"required"`
	RejectionReason string `json:"rejectionReason" v:"length:0,500"`
}
type DecideCashRefundRes model.CashRefundResult

type CompleteCashRefundReq struct {
	g.Meta         `path:"/api/v1/stores/{storeId}/refunds/{refundId}/complete" tags:"现金资金管理" method:"post" summary:"完成已批准的现金退款" security:"Bearer"`
	StoreID        string `json:"storeId" in:"path" v:"required|length:1,26"`
	RefundID       string `json:"refundId" in:"path" v:"required|length:1,26"`
	IdempotencyKey string `json:"Idempotency-Key" in:"header" v:"required|length:1,128"`
	ShiftID        string `json:"shiftId" v:"required|length:1,26"`
}
type CompleteCashRefundRes model.CashRefundCompletionResult

type GetOrderCashRefundReq struct {
	g.Meta  `path:"/api/v1/stores/{storeId}/orders/{orderId}/cash-refunds" tags:"现金资金管理" method:"get" summary:"查询订单现金可退金额" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID string `json:"orderId" in:"path" v:"required|length:1,26"`
}
type GetOrderCashRefundRes model.OrderCashRefundContext

type ListCashRefundsReq struct {
	g.Meta   `path:"/api/v1/stores/{storeId}/refunds" tags:"现金资金管理" method:"get" summary:"查询现金退款" security:"Bearer"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:1,26"`
	Status   string `json:"status" in:"query" v:"length:0,16"`
	Page     int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListCashRefundsRes model.CashRefundPage

type ListAuditEventsReq struct {
	g.Meta       `path:"/api/v1/stores/{storeId}/audit-events" tags:"现金资金管理" method:"get" summary:"查询操作审计事件" security:"Bearer"`
	StoreID      string `json:"storeId" in:"path" v:"required|length:1,26"`
	Action       string `json:"action" in:"query" v:"length:0,128"`
	ResourceType string `json:"resourceType" in:"query" v:"length:0,64"`
	ResourceID   string `json:"resourceId" in:"query" v:"length:0,64"`
	RequestID    string `json:"requestId" in:"query" v:"length:0,128"`
	Page         int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize     int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListAuditEventsRes model.AuditEventPage
