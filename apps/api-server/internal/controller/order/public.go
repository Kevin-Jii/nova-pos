package order

import (
	"context"

	orderAPI "api-server/api/order"
	"api-server/internal/consts"
	diningService "api-server/internal/service/dining"
	orderService "api-server/internal/service/order"
	printerService "api-server/internal/service/printer"
)

// PublicControllerV1 是顾客扫码点餐的公开订单控制器（免登录）：桌码 token 即凭证，
// 先经 dining 服务按 token 解析并核对路径租户/门店与桌台归属，再进入订单服务。
type PublicControllerV1 struct {
	service *orderService.Service
	dining  *diningService.Service
	printer *printerService.Service
}

// NewPublicV1 构造公开订单控制器。
func NewPublicV1(service *orderService.Service, dining *diningService.Service, printer *printerService.Service) *PublicControllerV1 {
	return &PublicControllerV1{service: service, dining: dining, printer: printer}
}

var _ orderAPI.IOrderPublicV1 = (*PublicControllerV1)(nil)

// CreatePublicOrder 校验桌码归属后下单：路径与请求体的租户/门店/桌台必须与 token
// 解析结果完全一致，任一不一致统一按桌码无效处理（不向未登录调用方泄露结构）。
func (c *PublicControllerV1) CreatePublicOrder(ctx context.Context, req *orderAPI.CreatePublicOrderReq) (*orderAPI.CreatePublicOrderRes, error) {
	resolved, err := c.dining.LookupTableContext(ctx, req.QRToken)
	if err != nil {
		return nil, err
	}
	if resolved.TenantID != req.TenantID || resolved.Store.ID != req.StoreID || resolved.Table == nil || resolved.Table.ID != req.TableID {
		return nil, fail(consts.CodeNotFound, "桌码无效或已停用")
	}
	items := make([]orderService.PublicOrderItemInput, 0, len(req.Items))
	for _, item := range req.Items {
		items = append(items, orderService.PublicOrderItemInput{SKUID: item.SKUID, Quantity: item.Qty, ModifierItemIDs: item.ModifierItemIDs})
	}
	value, err := c.service.CreatePublicOrder(ctx, req.TenantID, req.StoreID, req.TableID, req.IdempotencyKey, orderService.PublicOrderInput{
		GuestCount: req.GuestCount, Note: req.Remark, Items: items, PayNow: req.PayNow,
	})
	if err != nil {
		return nil, err
	}
	res := orderAPI.CreatePublicOrderRes(*value)
	return &res, nil
}

// GetPublicOrder 校验桌码归属后返回订单：订单所属桌台必须与 token 解析的桌台一致，
// 否则统一按未找到处理（不泄露其他桌台的订单存在性）。
func (c *PublicControllerV1) GetPublicOrder(ctx context.Context, req *orderAPI.GetPublicOrderReq) (*orderAPI.GetPublicOrderRes, error) {
	resolved, err := c.dining.LookupTableContext(ctx, req.TableToken)
	if err != nil {
		return nil, err
	}
	if resolved.TenantID != req.TenantID || resolved.Store.ID != req.StoreID || resolved.Table == nil {
		return nil, fail(consts.CodeNotFound, "桌码无效或已停用")
	}
	value, err := c.service.GetPublicOrder(ctx, req.TenantID, req.StoreID, req.OrderID)
	if err != nil {
		return nil, err
	}
	if value.TableID != resolved.Table.ID {
		return nil, fail(consts.CodeNotFound, "未找到订单")
	}
	res := orderAPI.GetPublicOrderRes(*value)
	return &res, nil
}

// PrintPublicReceipt 校验桌码归属后按需打印结账小票（未结清时服务端不打）。
func (c *PublicControllerV1) PrintPublicReceipt(ctx context.Context, req *orderAPI.PrintPublicReceiptReq) (*orderAPI.PrintPublicReceiptRes, error) {
	resolved, err := c.dining.LookupTableContext(ctx, req.TableToken)
	if err != nil {
		return nil, err
	}
	if resolved.TenantID != req.TenantID || resolved.Store.ID != req.StoreID || resolved.Table == nil {
		return nil, fail(consts.CodeNotFound, "桌码无效或已停用")
	}
	value, err := c.service.GetPublicOrder(ctx, req.TenantID, req.StoreID, req.OrderID)
	if err != nil {
		return nil, err
	}
	if value.TableID != resolved.Table.ID {
		return nil, fail(consts.CodeNotFound, "未找到订单")
	}
	if c.printer != nil {
		if err := c.printer.PrintReceiptPublic(ctx, req.TenantID, req.StoreID, req.OrderID); err != nil {
			return nil, err
		}
	}
	return &orderAPI.PrintPublicReceiptRes{}, nil
}
