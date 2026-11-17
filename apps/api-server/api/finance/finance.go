package finance

import (
	"api-server/api/finance/v1"
	"context"
)

type IFinanceV1 interface {
	ListCashDrawers(context.Context, *v1.ListCashDrawersReq) (*v1.ListCashDrawersRes, error)
	CreateCashDrawer(context.Context, *v1.CreateCashDrawerReq) (*v1.CreateCashDrawerRes, error)
	UpdateCashDrawer(context.Context, *v1.UpdateCashDrawerReq) (*v1.UpdateCashDrawerRes, error)
	SetCashDrawerStatus(context.Context, *v1.SetCashDrawerStatusReq) (*v1.SetCashDrawerStatusRes, error)
	SetDefaultCashDrawer(context.Context, *v1.SetDefaultCashDrawerReq) (*v1.SetDefaultCashDrawerRes, error)
	GetCurrentShift(context.Context, *v1.GetCurrentShiftReq) (*v1.GetCurrentShiftRes, error)
	OpenShift(context.Context, *v1.OpenShiftReq) (*v1.OpenShiftRes, error)
	CloseShift(context.Context, *v1.CloseShiftReq) (*v1.CloseShiftRes, error)
	CreateCashPayment(context.Context, *v1.CreateCashPaymentReq) (*v1.CreateCashPaymentRes, error)
	RequestCashRefund(context.Context, *v1.RequestCashRefundReq) (*v1.RequestCashRefundRes, error)
	DecideCashRefund(context.Context, *v1.DecideCashRefundReq) (*v1.DecideCashRefundRes, error)
	CompleteCashRefund(context.Context, *v1.CompleteCashRefundReq) (*v1.CompleteCashRefundRes, error)
	ListAuditEvents(context.Context, *v1.ListAuditEventsReq) (*v1.ListAuditEventsRes, error)
}
