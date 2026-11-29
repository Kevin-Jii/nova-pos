package order

import (
	"context"
	"strings"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"
)

// CashPayInput 是桌台结账里的现金收款。RequestID 与下单使用同一把幂等键，操作名不同，因此不会互相覆盖。
type CashPayInput struct {
	OrderID        string
	ShiftID        string
	RequestID      string
	Amount         int64
	ReceivedAmount int64
}

// CashPayer 由资金服务实现。结账在收款成功之后才把订单走到已完成；重放时由资金服务返回已成功的收款，不再记第二笔。
type CashPayer interface {
	// PayCash 为订单登记现金支付。
	PayCash(context.Context, Actor, string, CashPayInput) (model.CashPaymentResult, error)
}

// CheckoutTableInput 是收银台的一次桌台提交。Pay 为 false 时只下单并确认，不收款、也不完成订单。
type CheckoutTableInput struct {
	OrderType      string
	SessionID      string
	PublicationID  string
	GuestCount     uint
	Note           string
	Items          []CreateOrderItemInput
	ActiveOrderID  string
	ShiftID        string
	ReceivedAmount int64
	Pay            bool
}

// CheckoutTable 校验结账权限后创建或沿用桌台订单，收款后将状态推进到已完成；已完成订单则回放结果。
func (s *Service) CheckoutTable(ctx context.Context, actor Actor, storeID, requestID string, in CheckoutTableInput, payer CashPayer) (model.TableCheckoutResult, error) {
	requestID = strings.TrimSpace(requestID)
	in.OrderType = strings.TrimSpace(in.OrderType)
	in.SessionID = strings.TrimSpace(in.SessionID)
	in.PublicationID = strings.TrimSpace(in.PublicationID)
	in.ActiveOrderID = strings.TrimSpace(in.ActiveOrderID)
	in.ShiftID = strings.TrimSpace(in.ShiftID)
	in.Note = strings.TrimSpace(in.Note)
	if in.Items == nil {
		in.Items = []CreateOrderItemInput{}
	}
	if requestID == "" || utf8.RuneCountInString(requestID) > 128 || (in.OrderType != model.OrderTypeDineIn && in.OrderType != model.OrderTypeTakeaway) || in.SessionID == "" || utf8.RuneCountInString(in.SessionID) > 26 {
		return model.TableCheckoutResult{}, fail(consts.CodeInvalidRequest, "桌台结账的请求标识、就餐方式或会话无效")
	}
	if len(in.Items) == 0 && in.ActiveOrderID == "" {
		return model.TableCheckoutResult{}, fail(consts.CodeInvalidRequest, "请先添加商品")
	}
	if len(in.Items) > 0 && in.PublicationID == "" {
		return model.TableCheckoutResult{}, fail(consts.CodeInvalidRequest, "请确认门店已发布菜单")
	}
	if in.Pay && in.ShiftID == "" {
		return model.TableCheckoutResult{}, fail(consts.CodeInvalidRequest, "请先开班")
	}
	if in.Pay && payer == nil {
		return model.TableCheckoutResult{}, fail(consts.CodeInternal)
	}
	if err := s.authorizeCheckout(ctx, actor, storeID, in); err != nil {
		return model.TableCheckoutResult{}, err
	}

	orderID := in.ActiveOrderID
	if len(in.Items) > 0 && in.ActiveOrderID == "" {
		created, err := s.CreateOrder(ctx, actor, storeID, requestID, CreateOrderInput{OrderType: in.OrderType, SessionID: in.SessionID, PublicationID: in.PublicationID, GuestCount: in.GuestCount, Note: in.Note, Items: in.Items})
		if err != nil {
			return model.TableCheckoutResult{}, err
		}
		orderID = created.Order.ID
	} else if len(in.Items) > 0 {
		if _, err := s.AddOrderItems(ctx, actor, storeID, in.ActiveOrderID, requestID, in.Items); err != nil {
			return model.TableCheckoutResult{}, err
		}
	}

	detail, err := s.GetOrder(ctx, actor, storeID, orderID)
	if err != nil {
		return model.TableCheckoutResult{}, err
	}
	if detail.Status == model.OrderStatusDraft {
		if _, err = s.TransitionOrder(ctx, actor, storeID, orderID, model.OrderStatusConfirmed); err != nil {
			return model.TableCheckoutResult{}, err
		}
		detail, err = s.GetOrder(ctx, actor, storeID, orderID)
		if err != nil {
			return model.TableCheckoutResult{}, err
		}
	}
	if detail.Status == model.OrderStatusCanceled {
		return model.TableCheckoutResult{}, fail(consts.CodeConflict, "订单当前不可结账")
	}
	result := model.TableCheckoutResult{Order: model.TableCheckoutOrder{ID: detail.ID, TotalAmount: detail.TotalAmount, Status: detail.Status}}
	if !in.Pay {
		return result, nil
	}
	if detail.TotalAmount <= 0 || in.ReceivedAmount < detail.TotalAmount {
		return model.TableCheckoutResult{}, fail(consts.CodeInvalidRequest, "实收金额不能少于订单金额")
	}
	payment, err := payer.PayCash(ctx, actor, storeID, CashPayInput{OrderID: orderID, ShiftID: in.ShiftID, RequestID: requestID, Amount: detail.TotalAmount, ReceivedAmount: in.ReceivedAmount})
	if err != nil {
		return model.TableCheckoutResult{}, err
	}
	detail, err = s.GetOrder(ctx, actor, storeID, orderID)
	if err != nil {
		return model.TableCheckoutResult{}, err
	}
	for _, next := range forwardTableStatuses(detail.Status) {
		if _, err = s.TransitionOrder(ctx, actor, storeID, orderID, next); err != nil {
			return model.TableCheckoutResult{}, err
		}
	}
	if detail.Status != model.OrderStatusCompleted {
		detail, err = s.GetOrder(ctx, actor, storeID, orderID)
		if err != nil {
			return model.TableCheckoutResult{}, err
		}
	}
	return model.TableCheckoutResult{Order: model.TableCheckoutOrder{ID: detail.ID, TotalAmount: detail.TotalAmount, Status: detail.Status}, Payment: payment.Payment}, nil
}

// authorizeCheckout 按结账入参校验读、创建、改单和完成等所需权限。
func (s *Service) authorizeCheckout(ctx context.Context, actor Actor, storeID string, in CheckoutTableInput) error {
	if err := s.authorizePermission(ctx, actor, storeID, PermissionRead); err != nil {
		return err
	}
	switch {
	case len(in.Items) > 0 && in.ActiveOrderID == "":
		if err := s.authorizePermission(ctx, actor, storeID, PermissionCreate); err != nil {
			return err
		}
	case len(in.Items) > 0:
		if err := s.authorizePermission(ctx, actor, storeID, PermissionModify); err != nil {
			return err
		}
	default:
		if err := s.authorizePermission(ctx, actor, storeID, PermissionRead); err != nil {
			return err
		}
	}
	if len(in.Items) == 0 || in.ActiveOrderID == "" || in.Pay {
		if err := s.authorizePermission(ctx, actor, storeID, PermissionConfirm); err != nil {
			return err
		}
	}
	if in.Pay {
		if err := s.authorizePermission(ctx, actor, storeID, PermissionComplete); err != nil {
			return err
		}
	}
	return nil
}

// forwardTableStatuses 返回从当前状态推进到已完成所需经过的中间状态列表。
func forwardTableStatuses(from string) []string {
	switch from {
	case model.OrderStatusConfirmed:
		return []string{model.OrderStatusPreparing, model.OrderStatusReady, model.OrderStatusCompleted}
	case model.OrderStatusPreparing:
		return []string{model.OrderStatusReady, model.OrderStatusCompleted}
	case model.OrderStatusReady:
		return []string{model.OrderStatusCompleted}
	default:
		return nil
	}
}
