package main

// 云端客户端·订单：下单/结账/挂单/退菜、退款、快速收银与微信付款码（自 cloud_client.go 拆分）。

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

type SaleModifierSelection struct {
	GroupID    string `json:"groupId"`
	ModifierID string `json:"modifierId"`
	Quantity   uint   `json:"quantity"`
}

type SaleComboSelection struct {
	GroupID  string `json:"groupId"`
	OptionID string `json:"optionId"`
	Quantity uint   `json:"quantity"`
}

type QuickSaleItem struct {
	SKUID     string                  `json:"skuId"`
	Quantity  uint                    `json:"quantity"`
	Note      string                  `json:"note,omitempty"`
	Modifiers []SaleModifierSelection `json:"modifiers,omitempty"`
	Combo     []SaleComboSelection    `json:"combo,omitempty"`
}

type QuoteOrderInput struct {
	OrderType     string          `json:"orderType,omitempty"`
	PublicationID string          `json:"publicationId,omitempty"`
	OrderID       string          `json:"orderId,omitempty"`
	Items         []QuickSaleItem `json:"items"`
}

type QuoteLineDTO struct {
	SKUID            string `json:"skuId"`
	ProductName      string `json:"productName"`
	SKUName          string `json:"skuName"`
	Quantity         uint   `json:"quantity"`
	UnitPriceAmount  int64  `json:"unitPriceAmount"`
	ModifierAmount   int64  `json:"modifierAmount"`
	ComboDeltaAmount int64  `json:"comboDeltaAmount"`
	TotalAmount      int64  `json:"totalAmount"`
	SelectionSummary string `json:"selectionSummary,omitempty"`
}

type QuoteOrderDTO struct {
	Lines               []QuoteLineDTO `json:"lines"`
	SubtotalAmount      int64          `json:"subtotalAmount"`
	DiscountAmount      int64          `json:"discountAmount"`
	ServiceChargeAmount int64          `json:"serviceChargeAmount"`
	PackagingFeeAmount  int64          `json:"packagingFeeAmount"`
	TaxAmount           int64          `json:"taxAmount"`
	RoundingAmount      int64          `json:"roundingAmount"`
	TotalAmount         int64          `json:"totalAmount"`
}

type QuickSaleInput struct {
	OrderType      string          `json:"orderType,omitempty"`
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

type OrderLineDTO struct {
	ID               string `json:"id"`
	ProductName      string `json:"productName"`
	SKUName          string `json:"skuName"`
	Quantity         uint   `json:"quantity"`
	Amount           int64  `json:"amount"`
	Note             string `json:"note,omitempty"`
	SelectionSummary string `json:"selectionSummary,omitempty"`
	BatchNo          uint   `json:"batchNo"`
}

type OrderDetailDTO struct {
	ID                  string                  `json:"id"`
	OrderNo             string                  `json:"orderNo"`
	OrderType           string                  `json:"orderType,omitempty"`
	Source              string                  `json:"source,omitempty"`
	Status              string                  `json:"status"`
	AcceptanceStatus    string                  `json:"acceptanceStatus,omitempty"`
	RejectReason        string                  `json:"rejectReason,omitempty"`
	PendingBatchNo      uint                    `json:"pendingBatchNo,omitempty"`
	Held                bool                    `json:"held"`
	BusinessDay         string                  `json:"businessDay,omitempty"`
	GuestCount          uint                    `json:"guestCount,omitempty"`
	TableCode           string                  `json:"tableCode,omitempty"`
	CreatedAt           time.Time               `json:"createdAt,omitempty"`
	SubtotalAmount      int64                   `json:"subtotalAmount,omitempty"`
	DiscountAmount      int64                   `json:"discountAmount,omitempty"`
	ServiceChargeAmount int64                   `json:"serviceChargeAmount,omitempty"`
	PackagingFeeAmount  int64                   `json:"packagingFeeAmount,omitempty"`
	TaxAmount           int64                   `json:"taxAmount,omitempty"`
	RoundingAmount      int64                   `json:"roundingAmount,omitempty"`
	TotalAmount         int64                   `json:"totalAmount"`
	Note                string                  `json:"note,omitempty"`
	Items               []OrderLineDTO          `json:"items"`
	Payment             OrderPaymentSummaryDTO  `json:"payment"`
	Refund              OrderRefundSummaryDTO   `json:"refund"`
	Events              []OrderTimelineEventDTO `json:"events"`
	Returns             []OrderItemReturnDTO    `json:"returns"`
}

// OrderPaymentViewDTO 是历史订单详情里的一笔收款。金额单位为分。
type OrderPaymentViewDTO struct {
	ID             string    `json:"id"`
	TransactionNo  string    `json:"transactionNo"`
	Channel        string    `json:"channel"`
	Amount         int64     `json:"amount"`
	ReceivedAmount int64     `json:"receivedAmount"`
	ChangeAmount   int64     `json:"changeAmount"`
	Status         string    `json:"status"`
	PaidAt         time.Time `json:"paidAt"`
}

// OrderPaymentSummaryDTO 是一张订单的收款汇总。PaidAmount 只计成功交易。
type OrderPaymentSummaryDTO struct {
	Status         string                `json:"status"`
	PaidAmount     int64                 `json:"paidAmount"`
	RefundedAmount int64                 `json:"refundedAmount"`
	Payments       []OrderPaymentViewDTO `json:"payments"`
}

// OrderRefundSummaryDTO 是一张订单的退款汇总。金额单位为分。退菜记录不在这里。
type OrderRefundSummaryDTO struct {
	CompletedAmount  int64           `json:"completedAmount"`
	ReservedAmount   int64           `json:"reservedAmount"`
	RefundableAmount int64           `json:"refundableAmount"`
	Refunds          []CashRefundDTO `json:"refunds"`
}

// OrderTimelineEventDTO 是订单事件时间线上的一条记录。
type OrderTimelineEventDTO struct {
	ID          string    `json:"id"`
	SequenceNo  uint64    `json:"sequenceNo"`
	EventType   string    `json:"eventType"`
	FromStatus  string    `json:"fromStatus,omitempty"`
	ToStatus    string    `json:"toStatus,omitempty"`
	ActorUserID string    `json:"actorUserId,omitempty"`
	CreatedAt   time.Time `json:"createdAt"`
}

// OrderItemReturnDTO 是一条退菜记录。它不是支付退款。金额单位为分。
type OrderItemReturnDTO struct {
	ID           string    `json:"id"`
	OrderItemID  string    `json:"orderItemId"`
	ProductName  string    `json:"productName"`
	Quantity     uint      `json:"quantity"`
	ReturnAmount int64     `json:"returnAmount"`
	Reason       string    `json:"reason"`
	ReturnedBy   string    `json:"returnedBy,omitempty"`
	ReturnedAt   time.Time `json:"returnedAt"`
}

// ListOrdersInput 是历史订单列表的筛选条件。时间使用 RFC3339，营业日使用 YYYY-MM-DD。
type ListOrdersInput struct {
	OrderNo     string `json:"orderNo,omitempty"`
	CreatedFrom string `json:"createdFrom,omitempty"`
	CreatedTo   string `json:"createdTo,omitempty"`
	BusinessDay string `json:"businessDay,omitempty"`
	Status      string `json:"status,omitempty"`
	Payment     string `json:"payment,omitempty"`
	CashierID   string `json:"cashierId,omitempty"`
	TableID     string `json:"tableId,omitempty"`
	SessionID   string `json:"sessionId,omitempty"`
	Source      string `json:"source,omitempty"`
	Acceptance  string `json:"acceptance,omitempty"`
	Incomplete  bool   `json:"incomplete,omitempty"`
	Held        string `json:"held,omitempty"`
	Page        int    `json:"page"`
	PageSize    int    `json:"pageSize"`
}

// OrderSummaryDTO 是历史订单列表中的一行。金额单位为分。
type OrderSummaryDTO struct {
	ID               string    `json:"id"`
	OrderNo          string    `json:"orderNo"`
	OrderType        string    `json:"orderType"`
	Source           string    `json:"source"`
	Status           string    `json:"status"`
	AcceptanceStatus string    `json:"acceptanceStatus,omitempty"`
	RejectReason     string    `json:"rejectReason,omitempty"`
	PendingBatchNo   uint      `json:"pendingBatchNo,omitempty"`
	Held             bool      `json:"held"`
	PaymentStatus    string    `json:"paymentStatus"`
	RefundStatus     string    `json:"refundStatus,omitempty"`
	BusinessDay      string    `json:"businessDay,omitempty"`
	CreatedBy        string    `json:"createdBy,omitempty"`
	TableID          string    `json:"tableId,omitempty"`
	TableCode        string    `json:"tableCode,omitempty"`
	GuestCount       uint      `json:"guestCount"`
	TotalAmount      int64     `json:"totalAmount"`
	PaidAmount       int64     `json:"paidAmount"`
	RefundedAmount   int64     `json:"refundedAmount"`
	CreatedAt        time.Time `json:"createdAt"`
}

// OrderPageDTO 是当前门店的历史订单分页。
type OrderPageDTO struct {
	Items    []OrderSummaryDTO `json:"items"`
	Page     int               `json:"page"`
	PageSize int               `json:"pageSize"`
	Total    int               `json:"total"`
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

// CashRefundDTO 是一笔现金退款申请。金额单位为分。
type CashRefundDTO struct {
	ID                   string     `json:"id"`
	OrderID              string     `json:"orderId"`
	PaymentTransactionID string     `json:"paymentTransactionId"`
	RefundNo             string     `json:"refundNo"`
	RequestedAmount      int64      `json:"requestedAmount"`
	Reason               string     `json:"reason"`
	Status               string     `json:"status"`
	RequestedAt          time.Time  `json:"requestedAt"`
	ApprovedAt           *time.Time `json:"approvedAt,omitempty"`
	RejectedAt           *time.Time `json:"rejectedAt,omitempty"`
	RejectionReason      string     `json:"rejectionReason,omitempty"`
	CompletedAt          *time.Time `json:"completedAt,omitempty"`
	ChannelStatus        string     `json:"channelStatus,omitempty"`
	WxRefundID           string     `json:"wxRefundId,omitempty"`
}

// CashRefundablePaymentDTO 是一笔已成功支付（现金或微信）的可退余额。可退金额由服务端计算。
type CashRefundablePaymentDTO struct {
	PaymentTransactionID string          `json:"paymentTransactionId"`
	Channel              string          `json:"channel"`
	Amount               int64           `json:"amount"`
	ReservedAmount       int64           `json:"reservedAmount"`
	RefundableAmount     int64           `json:"refundableAmount"`
	Refunds              []CashRefundDTO `json:"refunds"`
}

// OrderCashRefundContextDTO 是从一张订单发起现金退款时的只读结果。
type OrderCashRefundContextDTO struct {
	OrderID                string                     `json:"orderId"`
	OrderNo                string                     `json:"orderNo"`
	Status                 string                     `json:"status"`
	RefundApprovalRequired bool                       `json:"refundApprovalRequired"`
	Payments               []CashRefundablePaymentDTO `json:"payments"`
}

// OrderRefundItemDTO 是订单菜品行在退款视角下的可退情况（已退数量由服务端汇总）。
type OrderRefundItemDTO struct {
	ID               string `json:"id"`
	ProductName      string `json:"productName"`
	SKUName          string `json:"skuName"`
	Status           string `json:"status"`
	Quantity         uint   `json:"quantity"`
	TotalAmount      int64  `json:"totalAmount"`
	RefundedQuantity uint   `json:"refundedQuantity"`
	RefundedAmount   int64  `json:"refundedAmount"`
	RefundableQty    uint   `json:"refundableQuantity"`
}

// OrderRefundContextDTO 是从历史订单发起退款时的只读结果：全部渠道支付与菜品可退数量。
type OrderRefundContextDTO struct {
	OrderID                string                     `json:"orderId"`
	OrderNo                string                     `json:"orderNo"`
	Status                 string                     `json:"status"`
	RefundApprovalRequired bool                       `json:"refundApprovalRequired"`
	Payments               []CashRefundablePaymentDTO `json:"payments"`
	Items                  []OrderRefundItemDTO       `json:"items"`
}

// RefundItemSelectionInput 是部分退款选中的一行菜品（只带行与数量，金额由服务端计算）。
type RefundItemSelectionInput struct {
	OrderItemID string `json:"orderItemId"`
	Quantity    uint   `json:"quantity"`
}

// RequestOrderRefundInput 发起统一退款申请：整单或按菜品部分退款，不提交客户端计算的金额。
type RequestOrderRefundInput struct {
	OrderID              string                     `json:"orderId"`
	PaymentTransactionID string                     `json:"paymentTransactionId"`
	FullRefund           bool                       `json:"fullRefund"`
	Items                []RefundItemSelectionInput `json:"items"`
	Reason               string                     `json:"reason"`
}

// WechatRefundResultDTO 是完成微信退款的结果：退款单与微信侧渠道状态。
type WechatRefundResultDTO struct {
	Refund        CashRefundDTO `json:"refund"`
	OutRefundNo   string        `json:"outRefundNo"`
	WxRefundID    string        `json:"wxRefundId,omitempty"`
	ChannelStatus string        `json:"channelStatus"`
	Idempotent    bool          `json:"idempotent"`
}

// CashRefundPageDTO 是现金退款分页。
type CashRefundPageDTO struct {
	Items    []CashRefundDTO `json:"items"`
	Page     int             `json:"page"`
	PageSize int             `json:"pageSize"`
	Total    int             `json:"total"`
}

// ListCashRefundsInput 是现金退款查询条件。
type ListCashRefundsInput struct {
	Status   string `json:"status,omitempty"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
}

// RequestCashRefundInput 只提交本次申请金额和原因，不提交累计可退合计。
type RequestCashRefundInput struct {
	OrderID              string `json:"orderId"`
	PaymentTransactionID string `json:"paymentTransactionId"`
	Amount               int64  `json:"amount"`
	Reason               string `json:"reason"`
}

// CashRefundResultDTO 是申请或审批后的退款结果。
type CashRefundResultDTO struct {
	Refund     CashRefundDTO `json:"refund"`
	Idempotent bool          `json:"idempotent"`
}

// DecideCashRefundInput 是批准或拒绝一笔待审批退款。拒绝时原因必填。
type DecideCashRefundInput struct {
	RefundID        string `json:"refundId"`
	Approve         bool   `json:"approve"`
	RejectionReason string `json:"rejectionReason,omitempty"`
}

// CompleteCashRefundInput 是在当前班次完成一笔已批准的现金退款。
type CompleteCashRefundInput struct {
	RefundID string `json:"refundId"`
	ShiftID  string `json:"shiftId"`
}

// CashRefundTransactionDTO 是完成退款后的退款流水。对应钱箱流水为负数。
type CashRefundTransactionDTO struct {
	ID      string `json:"id"`
	ShiftID string `json:"shiftId"`
	Amount  int64  `json:"amount"`
	Status  string `json:"status"`
}

// CashRefundCompletionDTO 是完成现金退款的结果。
type CashRefundCompletionDTO struct {
	Refund      CashRefundDTO            `json:"refund"`
	Transaction CashRefundTransactionDTO `json:"transaction"`
	Idempotent  bool                     `json:"idempotent"`
}

// HoldTicketInput 是把当前购物车挂成云端草稿的请求。金额由服务端按已发布菜单计算。
type HoldTicketInput struct {
	OrderType     string          `json:"orderType"`
	SessionID     string          `json:"sessionId,omitempty"`
	PublicationID string          `json:"publicationId"`
	Items         []QuickSaleItem `json:"items"`
	GuestCount    uint            `json:"guestCount"`
	Note          string          `json:"note,omitempty"`
}

// HeldOrderDTO 是一张可取回的草稿挂单。金额单位为分。
type HeldOrderDTO struct {
	ID              string `json:"id"`
	OrderNo         string `json:"orderNo"`
	OrderType       string `json:"orderType"`
	DiningSessionID string `json:"diningSessionId,omitempty"`
	TableID         string `json:"tableId,omitempty"`
	TableCode       string `json:"tableCode,omitempty"`
	GuestCount      uint   `json:"guestCount"`
	ItemCount       uint   `json:"itemCount"`
	TotalAmount     int64  `json:"totalAmount"`
	Note            string `json:"note"`
	CreatedAt       string `json:"createdAt,omitempty"`
}

// HeldOrderListDTO 是当前门店的挂单列表。
type HeldOrderListDTO struct {
	Items []HeldOrderDTO `json:"items"`
}

// OrderHeldDTO 是挂起或恢复后的结果。
type OrderHeldDTO struct {
	OrderID string `json:"orderId"`
	Held    bool   `json:"held"`
}

// PayRecalledOrderInput 是对已取回草稿收款。金额以服务端订单成交价为准。
type PayRecalledOrderInput struct {
	OrderID        string `json:"orderId"`
	ShiftID        string `json:"shiftId"`
	ReceivedAmount int64  `json:"receivedAmount"`
}

// AddOrderItemsInput 是向已有订单加菜的请求。请求里没有单价或应付。
type AddOrderItemsInput struct {
	OrderID string          `json:"orderId"`
	Items   []QuickSaleItem `json:"items"`
}

// AutoRefundDTO 是退菜联动自动退款的结果（后端在已付订单退菜时按原渠道执行）。
type AutoRefundDTO struct {
	Status  string `json:"status"`
	Amount  int64  `json:"amount"`
	Channel string `json:"channel,omitempty"`
	Message string `json:"message,omitempty"`
}

// ReturnOrderItemResultDTO 是退菜结果：重算后的订单详情 + 联动自动退款结果（未触发时为空）。
type ReturnOrderItemResultDTO struct {
	Order      OrderDetailDTO `json:"order"`
	AutoRefund *AutoRefundDTO `json:"autoRefund,omitempty"`
}

// ReturnOrderItemInput 是退菜请求。原因必填；订单已付清时后端会联动自动退款。
type ReturnOrderItemInput struct {
	OrderID  string `json:"orderId"`
	ItemID   string `json:"itemId"`
	Quantity uint   `json:"quantity"`
	Reason   string `json:"reason"`
}

// GetOrder 向云端发起查询订单详情的请求。
func (c *CloudClient) GetOrder(ctx context.Context, orderID string) (OrderDetailDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return OrderDetailDTO{}, err
	}
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return OrderDetailDTO{}, fmt.Errorf("请先选择门店")
	}
	orderID = strings.TrimSpace(orderID)
	if orderID == "" {
		return OrderDetailDTO{}, fmt.Errorf("请选择订单")
	}
	var out OrderDetailDTO
	err := c.request(ctx, http.MethodGet, apiBasePath+"/stores/"+url.PathEscape(store)+"/orders/"+url.PathEscape(orderID), nil, "", &out)
	normalizeOrderDetail(&out)
	return out, err
}

// ListOrders 按当前门店分页查询历史订单。筛选条件交给已有的订单列表接口，不另建查询。
func (c *CloudClient) ListOrders(ctx context.Context, in ListOrdersInput) (OrderPageDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return OrderPageDTO{}, err
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return OrderPageDTO{}, err
	}
	if in.Page <= 0 {
		in.Page = 1
	}
	if in.PageSize <= 0 {
		in.PageSize = 20
	}
	if in.PageSize > 100 {
		return OrderPageDTO{}, fmt.Errorf("每页条数不能超过 100")
	}
	query := url.Values{}
	setQuery := func(key, value string) {
		value = strings.TrimSpace(value)
		if value != "" {
			query.Set(key, value)
		}
	}
	setQuery("orderNo", in.OrderNo)
	setQuery("createdFrom", in.CreatedFrom)
	setQuery("createdTo", in.CreatedTo)
	setQuery("businessDay", in.BusinessDay)
	setQuery("status", in.Status)
	setQuery("payment", in.Payment)
	setQuery("cashierId", in.CashierID)
	setQuery("tableId", in.TableID)
	setQuery("sessionId", in.SessionID)
	setQuery("source", in.Source)
	setQuery("acceptance", in.Acceptance)
	if in.Incomplete {
		query.Set("incomplete", "true")
	}
	switch strings.TrimSpace(in.Held) {
	case "true", "false", "1", "0":
		query.Set("held", strings.TrimSpace(in.Held))
	}
	query.Set("page", strconv.Itoa(in.Page))
	query.Set("pageSize", strconv.Itoa(in.PageSize))
	var out OrderPageDTO
	err = c.request(ctx, http.MethodGet, apiBasePath+"/stores/"+url.PathEscape(store)+"/orders?"+query.Encode(), nil, "", &out)
	if err != nil {
		return OrderPageDTO{}, err
	}
	if out.Items == nil {
		out.Items = []OrderSummaryDTO{}
	}
	return out, nil
}

// OrderAcceptanceDTO 是扫码订单接单或拒单的结果。金额不在这里。
type OrderAcceptanceDTO struct {
	OrderID          string `json:"orderId"`
	AcceptanceStatus string `json:"acceptanceStatus"`
	Status           string `json:"status"`
	RejectReason     string `json:"rejectReason,omitempty"`
	Idempotent       bool   `json:"idempotent"`
}

// DecideOrderAcceptance 向云端提交扫码订单的接单或拒单。每次调用使用新的幂等键。
func (c *CloudClient) DecideOrderAcceptance(ctx context.Context, orderID, decision, reason string) (OrderAcceptanceDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return OrderAcceptanceDTO{}, err
	}
	store, err := c.requireSelectedStore()
	if err != nil {
		return OrderAcceptanceDTO{}, err
	}
	orderID = strings.TrimSpace(orderID)
	decision = strings.TrimSpace(decision)
	reason = strings.TrimSpace(reason)
	if orderID == "" {
		return OrderAcceptanceDTO{}, fmt.Errorf("请选择订单")
	}
	if decision != "accept" && decision != "reject" {
		return OrderAcceptanceDTO{}, fmt.Errorf("接单决定无效")
	}
	if decision == "reject" && reason == "" {
		return OrderAcceptanceDTO{}, fmt.Errorf("请填写拒单原因")
	}
	key, err := makeIdempotencyKey()
	if err != nil {
		return OrderAcceptanceDTO{}, err
	}
	var out OrderAcceptanceDTO
	err = c.request(ctx, http.MethodPost, apiBasePath+"/stores/"+url.PathEscape(store)+"/orders/"+url.PathEscape(orderID)+"/acceptance", map[string]string{"decision": decision, "reason": reason}, key, &out)
	return out, err
}

// normalizeOrderDetail 保证详情里的列表字段不为 null，方便页面分开展示。
func normalizeOrderDetail(out *OrderDetailDTO) {
	if out.Items == nil {
		out.Items = []OrderLineDTO{}
	}
	if out.Payment.Payments == nil {
		out.Payment.Payments = []OrderPaymentViewDTO{}
	}
	if out.Refund.Refunds == nil {
		out.Refund.Refunds = []CashRefundDTO{}
	}
	if out.Events == nil {
		out.Events = []OrderTimelineEventDTO{}
	}
	if out.Returns == nil {
		out.Returns = []OrderItemReturnDTO{}
	}
}

// SubmitTableOrder 向云端发起提交桌台订单并结账的请求。
func (c *CloudClient) SubmitTableOrder(ctx context.Context, in TableSaleInput) (QuickSaleResultDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return QuickSaleResultDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return QuickSaleResultDTO{}, fmt.Errorf("请先选择门店")
	}
	if in.OrderType != "dine_in" && in.OrderType != "takeaway" {
		return QuickSaleResultDTO{}, fmt.Errorf("桌台订单只能是堂食或外带")
	}
	if in.OrderType == "dine_in" && strings.TrimSpace(in.SessionID) == "" {
		return QuickSaleResultDTO{}, fmt.Errorf("堂食必须绑定已开台桌台")
	}
	if in.SessionID == "" {
		return QuickSaleResultDTO{}, fmt.Errorf("请先开台，再点单")
	}
	if len(in.Items) > 0 && in.PublicationID == "" {
		return QuickSaleResultDTO{}, fmt.Errorf("请确认门店已发布菜单")
	}
	if len(in.Items) == 0 && in.ActiveOrderID == "" {
		return QuickSaleResultDTO{}, fmt.Errorf("请先添加商品")
	}
	if in.Pay && in.ShiftID == "" {
		return QuickSaleResultDTO{}, fmt.Errorf("请先开班")
	}
	if in.GuestCount == 0 {
		in.GuestCount = 1
	}
	fingerprint, err := saleFingerprint(in, "expectedAmount", "receivedAmount", "activeOrderTotal")
	if err != nil {
		return QuickSaleResultDTO{}, err
	}
	c.mu.Lock()
	pending := c.pendingTableSale
	if pending != nil && pending.fingerprint != fingerprint {
		c.mu.Unlock()
		return QuickSaleResultDTO{}, fmt.Errorf("上一笔桌台订单尚未确认，请重试同一笔交易后再开始新订单")
	}
	if pending == nil {
		orderKey, keyErr := makeIdempotencyKey()
		if keyErr != nil {
			c.mu.Unlock()
			return QuickSaleResultDTO{}, keyErr
		}
		pending = &pendingTableSale{fingerprint: fingerprint, orderKey: orderKey}
		c.pendingTableSale = pending
		c.persistPending()
	}
	c.mu.Unlock()

	orderPath := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/checkout"
	body := map[string]any{"orderType": in.OrderType, "sessionId": in.SessionID, "publicationId": in.PublicationID, "guestCount": in.GuestCount, "note": in.Note, "items": in.Items, "activeOrderId": in.ActiveOrderID, "shiftId": in.ShiftID, "receivedAmount": in.ReceivedAmount, "pay": in.Pay}
	var result QuickSaleResultDTO
	for attempt := 0; attempt < 3; attempt++ {
		result = QuickSaleResultDTO{}
		err = c.request(ctx, http.MethodPost, orderPath, body, pending.orderKey, &result)
		if err == nil || !retryableCheckout(err) || attempt == 2 {
			break
		}
		timer := time.NewTimer(checkoutBackoff(attempt))
		select {
		case <-ctx.Done():
			timer.Stop()
			return QuickSaleResultDTO{}, ctx.Err()
		case <-timer.C:
		}
	}
	if err != nil {
		if definitiveAPIError(err) {
			// 服务端明确拒绝：这笔交易没有发生，释放待确认槽位，
			// 否则后续任何新订单都会被上一笔的指纹挡住。
			c.mu.Lock()
			if c.pendingTableSale == pending {
				c.pendingTableSale = nil
				c.persistPending()
			}
			c.mu.Unlock()
		}
		return QuickSaleResultDTO{}, err
	}
	result.IdempotencyKey = pending.orderKey
	c.mu.Lock()
	c.pendingTableSale = nil
	c.persistPending()
	c.mu.Unlock()
	return result, nil
}

// retryableCheckout 判断结账请求是否因瞬时错误而可以重试。
func retryableCheckout(err error) bool {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.Code == 10500 || apiErr.Code == 10006
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	text := err.Error()
	return strings.Contains(text, "connection reset") || strings.Contains(text, "broken pipe")
}

// definitiveAPIError 判断云端是否明确拒绝了这次请求，从而可以释放幂等键。
func definitiveAPIError(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && !retryableCheckout(err)
}

// postIdempotent 为加菜或退菜保留同一把幂等键，并在瞬时失败时重试。明确的业务错误会释放这把键。
func (c *CloudClient) postIdempotent(ctx context.Context, slot **pendingMutation, fingerprint, busy, path string, body any, dest any) error {
	c.mu.Lock()
	current := *slot
	if current != nil && current.fingerprint != fingerprint {
		c.mu.Unlock()
		return errors.New(busy)
	}
	if current == nil {
		key, err := makeIdempotencyKey()
		if err != nil {
			c.mu.Unlock()
			return err
		}
		current = &pendingMutation{fingerprint: fingerprint, key: key}
		*slot = current
		c.persistPending()
	}
	key := current.key
	c.mu.Unlock()

	var err error
	for attempt := 0; attempt < 3; attempt++ {
		err = c.request(ctx, http.MethodPost, path, body, key, dest)
		if err == nil || !retryableCheckout(err) || attempt == 2 {
			break
		}
		timer := time.NewTimer(checkoutBackoff(attempt))
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
	if err == nil || definitiveAPIError(err) {
		c.mu.Lock()
		if *slot != nil && (*slot).fingerprint == fingerprint {
			*slot = nil
			c.persistPending()
		}
		c.mu.Unlock()
	}
	return err
}

// checkoutBackoff 计算结账重试的等待时间。
func checkoutBackoff(attempt int) time.Duration {
	base := 200 * time.Millisecond
	for i := 0; i < attempt; i++ {
		base *= 2
	}
	if base > 2*time.Second {
		base = 2 * time.Second
	}
	span := int64(base/2) + 1
	jitter := time.Duration(time.Now().UnixNano() % span)
	return base + jitter
}

// QuoteOrder 按已发布菜单向云端试算成交价，不创建订单、不收款。
func (c *CloudClient) QuoteOrder(ctx context.Context, in QuoteOrderInput) (QuoteOrderDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return QuoteOrderDTO{}, err
	}
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return QuoteOrderDTO{}, fmt.Errorf("请先选择门店")
	}
	if len(in.Items) == 0 {
		return QuoteOrderDTO{}, fmt.Errorf("请先添加商品")
	}
	var out QuoteOrderDTO
	err := c.request(ctx, http.MethodPost, apiBasePath+"/stores/"+url.PathEscape(store)+"/orders/quote", in, "", &out)
	if err != nil {
		return QuoteOrderDTO{}, err
	}
	if out.Lines == nil {
		out.Lines = []QuoteLineDTO{}
	}
	return out, nil
}

// saleFingerprint 生成不含客户端金额的交易指纹，实收修正可以复用同一笔未完成结账。
func saleFingerprint(in any, ignore ...string) (string, error) {
	raw, err := json.Marshal(in)
	if err != nil {
		return "", err
	}
	payload := map[string]json.RawMessage{}
	if err = json.Unmarshal(raw, &payload); err != nil {
		return "", err
	}
	for _, key := range ignore {
		delete(payload, key)
	}
	keys := make([]string, 0, len(payload))
	for key := range payload {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	var buf bytes.Buffer
	buf.WriteByte('{')
	for index, key := range keys {
		if index > 0 {
			buf.WriteByte(',')
		}
		encodedKey, keyErr := json.Marshal(key)
		if keyErr != nil {
			return "", keyErr
		}
		buf.Write(encodedKey)
		buf.WriteByte(':')
		buf.Write(payload[key])
	}
	buf.WriteByte('}')
	return buf.String(), nil
}

// CheckoutQuickSale 向云端提交快餐结账请求，失败时按幂等键重试。
func (c *CloudClient) CheckoutQuickSale(ctx context.Context, in QuickSaleInput) (QuickSaleResultDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return QuickSaleResultDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()

	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return QuickSaleResultDTO{}, fmt.Errorf("请先选择门店")
	}
	orderType := strings.TrimSpace(in.OrderType)
	if orderType == "" {
		orderType = "quick_sale"
	}
	if orderType == "dine_in" {
		return QuickSaleResultDTO{}, fmt.Errorf("堂食必须绑定已开台桌台")
	}
	if orderType != "quick_sale" && orderType != "takeaway" {
		return QuickSaleResultDTO{}, fmt.Errorf("柜台订单只能是外带或快速收银")
	}
	if in.PublicationID == "" || len(in.Items) == 0 || in.ShiftID == "" {
		return QuickSaleResultDTO{}, fmt.Errorf("缺少下单所需的发布菜单、商品明细或班次信息")
	}
	if in.ReceivedAmount < 0 {
		return QuickSaleResultDTO{}, fmt.Errorf("实收金额无效")
	}
	if in.GuestCount == 0 {
		in.GuestCount = 1
	}
	fingerprint, err := saleFingerprint(in, "expectedAmount", "receivedAmount")
	if err != nil {
		return QuickSaleResultDTO{}, err
	}

	c.mu.Lock()
	pending := c.pendingCheckout
	if pending != nil && pending.fingerprint != fingerprint {
		c.mu.Unlock()
		return QuickSaleResultDTO{}, fmt.Errorf("上一笔收款结果尚未确认，请重试同一笔交易后再开始新订单")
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
		c.persistPending()
	}
	c.mu.Unlock()

	orderPath := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders"
	if pending.order.ID == "" {
		var created OrderCreateDTO
		body := map[string]any{"orderType": orderType, "publicationId": in.PublicationID, "guestCount": in.GuestCount, "note": in.Note, "items": in.Items}
		if err = c.request(ctx, http.MethodPost, orderPath, body, pending.orderKey, &created); err != nil {
			if definitiveAPIError(err) {
				c.mu.Lock()
				if c.pendingCheckout == pending {
					c.pendingCheckout = nil
					c.persistPending()
				}
				c.mu.Unlock()
			}
			return QuickSaleResultDTO{}, err
		}
		pending.order = created.Order
	}
	if pending.order.TotalAmount <= 0 {
		return QuickSaleResultDTO{}, fmt.Errorf("服务端成交价无效")
	}
	if in.ReceivedAmount < pending.order.TotalAmount {
		return QuickSaleResultDTO{}, fmt.Errorf("实收金额不能少于成交价 %d", pending.order.TotalAmount)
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
	c.persistPending()
	c.mu.Unlock()
	return result, nil
}

// ListHeldOrders 查询当前门店仍可取回的草稿挂单。
func (c *CloudClient) ListHeldOrders(ctx context.Context) (HeldOrderListDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return HeldOrderListDTO{}, err
	}
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return HeldOrderListDTO{}, fmt.Errorf("请先选择门店")
	}
	var out HeldOrderListDTO
	err := c.request(ctx, http.MethodGet, apiBasePath+"/stores/"+url.PathEscape(store)+"/orders/held", nil, "", &out)
	if out.Items == nil {
		out.Items = []HeldOrderDTO{}
	}
	return out, err
}

// HoldTicket 按已发布菜单创建草稿并挂起。堂食必须带已开台桌台，快速收银不能带桌台。
func (c *CloudClient) HoldTicket(ctx context.Context, in HoldTicketInput) (HeldOrderDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return HeldOrderDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return HeldOrderDTO{}, fmt.Errorf("请先选择门店")
	}
	in.OrderType = strings.TrimSpace(in.OrderType)
	in.SessionID = strings.TrimSpace(in.SessionID)
	in.PublicationID = strings.TrimSpace(in.PublicationID)
	in.Note = strings.TrimSpace(in.Note)
	switch in.OrderType {
	case "dine_in":
		if in.SessionID == "" {
			return HeldOrderDTO{}, fmt.Errorf("堂食必须绑定已开台桌台")
		}
	case "takeaway":
	case "quick_sale":
		if in.SessionID != "" {
			return HeldOrderDTO{}, fmt.Errorf("快速收银不能绑定桌台")
		}
	default:
		return HeldOrderDTO{}, fmt.Errorf("就餐方式无效")
	}
	if in.PublicationID == "" || len(in.Items) == 0 {
		return HeldOrderDTO{}, fmt.Errorf("请先添加商品")
	}
	if in.GuestCount == 0 {
		in.GuestCount = 1
	}
	fingerprint, err := saleFingerprint(in)
	if err != nil {
		return HeldOrderDTO{}, err
	}
	c.mu.Lock()
	pending := c.pendingHold
	if pending != nil && pending.fingerprint != fingerprint {
		c.mu.Unlock()
		return HeldOrderDTO{}, fmt.Errorf("上一笔挂单尚未确认，请重试同一笔交易后再开始新挂单")
	}
	if pending == nil {
		orderKey, keyErr := makeIdempotencyKey()
		if keyErr != nil {
			c.mu.Unlock()
			return HeldOrderDTO{}, keyErr
		}
		pending = &pendingHold{fingerprint: fingerprint, orderKey: orderKey}
		c.pendingHold = pending
		c.persistPending()
	}
	c.mu.Unlock()

	orderPath := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders"
	if !pending.created {
		var created struct {
			Order struct {
				ID              string `json:"id"`
				OrderNo         string `json:"orderNo"`
				OrderType       string `json:"orderType"`
				DiningSessionID string `json:"diningSessionId"`
				GuestCount      uint   `json:"guestCount"`
				TotalAmount     int64  `json:"totalAmount"`
				Note            string `json:"note"`
				Items           []struct {
					ID string `json:"id"`
				} `json:"items"`
			} `json:"order"`
		}
		body := map[string]any{"orderType": in.OrderType, "publicationId": in.PublicationID, "guestCount": in.GuestCount, "note": in.Note, "items": in.Items}
		if in.SessionID != "" {
			body["sessionId"] = in.SessionID
		}
		if err = c.request(ctx, http.MethodPost, orderPath, body, pending.orderKey, &created); err != nil {
			if definitiveAPIError(err) {
				c.mu.Lock()
				if c.pendingHold == pending {
					c.pendingHold = nil
					c.persistPending()
				}
				c.mu.Unlock()
			}
			return HeldOrderDTO{}, err
		}
		pending.order = HeldOrderDTO{ID: created.Order.ID, OrderNo: created.Order.OrderNo, OrderType: created.Order.OrderType, DiningSessionID: created.Order.DiningSessionID, GuestCount: created.Order.GuestCount, ItemCount: uint(len(created.Order.Items)), TotalAmount: created.Order.TotalAmount, Note: created.Order.Note}
		pending.created = true
	}
	if _, err = c.SetOrderHeld(ctx, pending.order.ID, true); err != nil {
		return HeldOrderDTO{}, err
	}
	result := pending.order
	c.mu.Lock()
	c.pendingHold = nil
	c.persistPending()
	c.mu.Unlock()
	return result, nil
}

// RecallTicket 取消挂起并返回订单详情，便于收银台按服务端成交价收款。
func (c *CloudClient) RecallTicket(ctx context.Context, orderID string) (OrderDetailDTO, error) {
	orderID = strings.TrimSpace(orderID)
	if orderID == "" {
		return OrderDetailDTO{}, fmt.Errorf("请选择挂单")
	}
	if _, err := c.SetOrderHeld(ctx, orderID, false); err != nil {
		return OrderDetailDTO{}, err
	}
	return c.GetOrder(ctx, orderID)
}

// SetOrderHeld 挂起或恢复一张草稿订单。订单已经处于目标状态时视为成功。
func (c *CloudClient) SetOrderHeld(ctx context.Context, orderID string, held bool) (OrderHeldDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return OrderHeldDTO{}, err
	}
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return OrderHeldDTO{}, fmt.Errorf("请先选择门店")
	}
	orderID = strings.TrimSpace(orderID)
	if orderID == "" {
		return OrderHeldDTO{}, fmt.Errorf("请选择订单")
	}
	var out OrderHeldDTO
	err := c.request(ctx, http.MethodPatch, apiBasePath+"/stores/"+url.PathEscape(store)+"/orders/"+url.PathEscape(orderID)+"/held", map[string]any{"held": held}, "", &out)
	if err != nil {
		if heldStateAlreadyApplied(err) {
			return OrderHeldDTO{OrderID: orderID, Held: held}, nil
		}
		return OrderHeldDTO{}, err
	}
	return out, nil
}

// payableOrderStatus 判断订单是否可以按服务端成交价现金收款。草稿要先确认。
func payableOrderStatus(status string) bool {
	return status == "confirmed" || status == "preparing" || status == "ready"
}

// PayRecalledOrder 按服务端成交价现金收取一张已取回的柜台订单，不另建订单。草稿会先确认，已确认、制作中或已出餐的订单直接收款。
func (c *CloudClient) PayRecalledOrder(ctx context.Context, in PayRecalledOrderInput) (QuickSaleResultDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return QuickSaleResultDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return QuickSaleResultDTO{}, fmt.Errorf("请先选择门店")
	}
	in.OrderID = strings.TrimSpace(in.OrderID)
	in.ShiftID = strings.TrimSpace(in.ShiftID)
	if in.OrderID == "" || in.ShiftID == "" {
		return QuickSaleResultDTO{}, fmt.Errorf("请选择已取回的订单和当前班次")
	}
	if in.ReceivedAmount < 0 {
		return QuickSaleResultDTO{}, fmt.Errorf("实收金额无效")
	}
	detail, err := c.GetOrder(ctx, in.OrderID)
	if err != nil {
		return QuickSaleResultDTO{}, err
	}
	if detail.TotalAmount <= 0 {
		return QuickSaleResultDTO{}, fmt.Errorf("服务端成交价无效")
	}
	if in.ReceivedAmount < detail.TotalAmount {
		return QuickSaleResultDTO{}, fmt.Errorf("实收金额不能少于成交价 %d", detail.TotalAmount)
	}
	c.mu.Lock()
	pending := c.pendingRecallPay
	if pending != nil && pending.orderID != in.OrderID {
		c.mu.Unlock()
		return QuickSaleResultDTO{}, fmt.Errorf("上一笔取单收款尚未确认，请重试同一笔交易后再开始新订单")
	}
	if pending == nil {
		paymentKey, keyErr := makeIdempotencyKey()
		if keyErr != nil {
			c.mu.Unlock()
			return QuickSaleResultDTO{}, keyErr
		}
		pending = &pendingRecallPay{orderID: in.OrderID, paymentKey: paymentKey}
		c.pendingRecallPay = pending
		c.persistPending()
	}
	c.mu.Unlock()
	orderPath := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/" + url.PathEscape(in.OrderID)
	switch detail.Status {
	case "draft":
		if !pending.confirmed {
			pending.confirmationAttempted = true
			var transition TransitionDTO
			if err = c.request(ctx, http.MethodPatch, orderPath+"/status", map[string]string{"status": "confirmed"}, "", &transition); err != nil {
				var apiErr *APIError
				if !errors.As(err, &apiErr) || apiErr.Status != http.StatusConflict {
					return QuickSaleResultDTO{}, err
				}
				detail, err = c.GetOrder(ctx, in.OrderID)
				if err != nil {
					return QuickSaleResultDTO{}, err
				}
				if !payableOrderStatus(detail.Status) {
					return QuickSaleResultDTO{}, fmt.Errorf("订单当前不可支付")
				}
			}
			pending.confirmed = true
		}
	case "confirmed", "preparing", "ready":
		pending.confirmed = true
	default:
		c.mu.Lock()
		if c.pendingRecallPay == pending {
			c.pendingRecallPay = nil
			c.persistPending()
		}
		c.mu.Unlock()
		return QuickSaleResultDTO{}, fmt.Errorf("订单当前不可支付")
	}
	var payment PaymentResultDTO
	paymentBody := map[string]any{"shiftId": in.ShiftID, "amount": detail.TotalAmount, "receivedAmount": in.ReceivedAmount}
	if err = c.request(ctx, http.MethodPost, orderPath+"/payments/cash", paymentBody, pending.paymentKey, &payment); err != nil {
		if definitiveAPIError(err) {
			c.mu.Lock()
			if c.pendingRecallPay == pending {
				c.pendingRecallPay = nil
				c.persistPending()
			}
			c.mu.Unlock()
		}
		return QuickSaleResultDTO{}, err
	}
	c.mu.Lock()
	c.pendingRecallPay = nil
	c.persistPending()
	c.mu.Unlock()
	paidStatus := detail.Status
	if paidStatus == "draft" {
		paidStatus = "confirmed"
	}
	return QuickSaleResultDTO{Order: OrderDTO{ID: detail.ID, TotalAmount: detail.TotalAmount, Status: paidStatus}, Payment: payment.Payment, IdempotencyKey: pending.paymentKey}, nil
}

// AddOrderItems 按幂等键向已有订单加菜。成交价由服务端按该订单的已发布菜单重算，不采用客户端合计。
func (c *CloudClient) AddOrderItems(ctx context.Context, in AddOrderItemsInput) (OrderDetailDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return OrderDetailDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return OrderDetailDTO{}, fmt.Errorf("请先选择门店")
	}
	in.OrderID = strings.TrimSpace(in.OrderID)
	if in.OrderID == "" || len(in.Items) == 0 {
		return OrderDetailDTO{}, fmt.Errorf("请选择订单并添加商品")
	}
	fingerprint, err := saleFingerprint(in)
	if err != nil {
		return OrderDetailDTO{}, err
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/" + url.PathEscape(in.OrderID) + "/items"
	if err = c.postIdempotent(ctx, &c.pendingAdd, fingerprint, "上一笔加菜尚未确认，请重试同一笔后再开始新的加菜", path, map[string]any{"items": in.Items}, nil); err != nil {
		return OrderDetailDTO{}, err
	}
	return c.GetOrder(ctx, in.OrderID)
}

// ReturnOrderItem 按幂等键退回指定数量并记录原因，然后读取服务端重算后的订单。
// 已付订单退菜时后端联动自动退款，结果在 AutoRefund 中带回供界面提示。
func (c *CloudClient) ReturnOrderItem(ctx context.Context, in ReturnOrderItemInput) (ReturnOrderItemResultDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return ReturnOrderItemResultDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return ReturnOrderItemResultDTO{}, fmt.Errorf("请先选择门店")
	}
	in.OrderID = strings.TrimSpace(in.OrderID)
	in.ItemID = strings.TrimSpace(in.ItemID)
	in.Reason = strings.TrimSpace(in.Reason)
	if in.OrderID == "" || in.ItemID == "" || in.Quantity == 0 || in.Reason == "" {
		return ReturnOrderItemResultDTO{}, fmt.Errorf("请选择菜品、数量和退菜原因")
	}
	fingerprint, err := saleFingerprint(in)
	if err != nil {
		return ReturnOrderItemResultDTO{}, err
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/" + url.PathEscape(in.OrderID) + "/items/" + url.PathEscape(in.ItemID) + "/returns"
	var raw struct {
		AutoRefund *AutoRefundDTO `json:"autoRefund,omitempty"`
	}
	if err = c.postIdempotent(ctx, &c.pendingReturn, fingerprint, "上一笔退菜尚未确认，请重试同一笔后再开始新的退菜", path, map[string]any{"quantity": in.Quantity, "reason": in.Reason}, &raw); err != nil {
		return ReturnOrderItemResultDTO{}, err
	}
	detail, err := c.GetOrder(ctx, in.OrderID)
	if err != nil {
		return ReturnOrderItemResultDTO{}, err
	}
	return ReturnOrderItemResultDTO{Order: detail, AutoRefund: raw.AutoRefund}, nil
}

// selectedStoreID 返回已选门店。平台会话和未选门店不能做现金退款。
func (c *CloudClient) selectedStoreID() (string, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return "", err
	}
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return "", fmt.Errorf("请先选择门店")
	}
	return store, nil
}

// GetOrderCashRefund 读取一张订单上已成功现金支付的可退余额。可退金额由服务端计算。
func (c *CloudClient) GetOrderCashRefund(ctx context.Context, orderID string) (OrderCashRefundContextDTO, error) {
	store, err := c.selectedStoreID()
	if err != nil {
		return OrderCashRefundContextDTO{}, err
	}
	orderID = strings.TrimSpace(orderID)
	if orderID == "" {
		return OrderCashRefundContextDTO{}, fmt.Errorf("请选择订单")
	}
	var out OrderCashRefundContextDTO
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/" + url.PathEscape(orderID) + "/cash-refunds"
	if err = c.request(ctx, http.MethodGet, path, nil, "", &out); err != nil {
		return OrderCashRefundContextDTO{}, err
	}
	if out.Payments == nil {
		out.Payments = []CashRefundablePaymentDTO{}
	}
	return out, nil
}

// ListCashRefunds 分页查询当前门店的现金退款。未指定状态时服务端只返回待审批和已批准。
func (c *CloudClient) ListCashRefunds(ctx context.Context, in ListCashRefundsInput) (CashRefundPageDTO, error) {
	store, err := c.selectedStoreID()
	if err != nil {
		return CashRefundPageDTO{}, err
	}
	query := url.Values{}
	if status := strings.TrimSpace(in.Status); status != "" {
		query.Set("status", status)
	}
	if in.Page > 0 {
		query.Set("page", strconv.Itoa(in.Page))
	}
	if in.PageSize > 0 {
		query.Set("pageSize", strconv.Itoa(in.PageSize))
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/refunds"
	if encoded := query.Encode(); encoded != "" {
		path += "?" + encoded
	}
	var out CashRefundPageDTO
	if err = c.request(ctx, http.MethodGet, path, nil, "", &out); err != nil {
		return CashRefundPageDTO{}, err
	}
	if out.Items == nil {
		out.Items = []CashRefundDTO{}
	}
	return out, nil
}

// RequestCashRefund 按幂等键从订单发起现金退款申请。请求只带本次金额，不带客户端计算的可退合计。
func (c *CloudClient) RequestCashRefund(ctx context.Context, in RequestCashRefundInput) (CashRefundResultDTO, error) {
	store, err := c.selectedStoreID()
	if err != nil {
		return CashRefundResultDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()
	in.OrderID = strings.TrimSpace(in.OrderID)
	in.PaymentTransactionID = strings.TrimSpace(in.PaymentTransactionID)
	in.Reason = strings.TrimSpace(in.Reason)
	if in.OrderID == "" || in.PaymentTransactionID == "" || in.Amount <= 0 || in.Reason == "" {
		return CashRefundResultDTO{}, fmt.Errorf("请选择订单、现金支付、退款金额和原因")
	}
	fingerprint, err := saleFingerprint(in)
	if err != nil {
		return CashRefundResultDTO{}, err
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/" + url.PathEscape(in.OrderID) + "/refunds/cash"
	var out CashRefundResultDTO
	body := map[string]any{"paymentTransactionId": in.PaymentTransactionID, "amount": in.Amount, "reason": in.Reason}
	if err = c.postIdempotent(ctx, &c.pendingRefundRequest, fingerprint, "上一笔退款申请尚未确认，请重试同一笔后再开始新的申请", path, body, &out); err != nil {
		return CashRefundResultDTO{}, err
	}
	return out, nil
}

// DecideCashRefund 按幂等键批准或拒绝现金退款。拒绝必须填写原因。
func (c *CloudClient) DecideCashRefund(ctx context.Context, in DecideCashRefundInput) (CashRefundResultDTO, error) {
	store, err := c.selectedStoreID()
	if err != nil {
		return CashRefundResultDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()
	in.RefundID = strings.TrimSpace(in.RefundID)
	in.RejectionReason = strings.TrimSpace(in.RejectionReason)
	if in.RefundID == "" || (!in.Approve && in.RejectionReason == "") || (in.Approve && in.RejectionReason != "") {
		return CashRefundResultDTO{}, fmt.Errorf("请选择退款，拒绝时填写原因")
	}
	fingerprint, err := saleFingerprint(in)
	if err != nil {
		return CashRefundResultDTO{}, err
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/refunds/" + url.PathEscape(in.RefundID) + "/decision"
	var out CashRefundResultDTO
	body := map[string]any{"approve": in.Approve, "rejectionReason": in.RejectionReason}
	if err = c.postIdempotent(ctx, &c.pendingRefundDecision, fingerprint, "上一笔退款审批尚未确认，请重试同一笔后再开始新的审批", path, body, &out); err != nil {
		return CashRefundResultDTO{}, err
	}
	return out, nil
}

// CompleteCashRefund 按幂等键在当前班次完成已批准的现金退款。服务端写入钱箱负数流水。
func (c *CloudClient) CompleteCashRefund(ctx context.Context, in CompleteCashRefundInput) (CashRefundCompletionDTO, error) {
	store, err := c.selectedStoreID()
	if err != nil {
		return CashRefundCompletionDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()
	in.RefundID = strings.TrimSpace(in.RefundID)
	in.ShiftID = strings.TrimSpace(in.ShiftID)
	if in.RefundID == "" || in.ShiftID == "" {
		return CashRefundCompletionDTO{}, fmt.Errorf("请选择已批准的退款和当前班次")
	}
	fingerprint, err := saleFingerprint(in)
	if err != nil {
		return CashRefundCompletionDTO{}, err
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/refunds/" + url.PathEscape(in.RefundID) + "/complete"
	var out CashRefundCompletionDTO
	if err = c.postIdempotent(ctx, &c.pendingRefundComplete, fingerprint, "上一笔退款完成尚未确认，请重试同一笔后再完成其他退款", path, map[string]any{"shiftId": in.ShiftID}, &out); err != nil {
		return CashRefundCompletionDTO{}, err
	}
	return out, nil
}

// GetOrderRefundContext 读取一张订单的退款上下文：全部渠道已成功支付的可退余额与菜品可退数量。
func (c *CloudClient) GetOrderRefundContext(ctx context.Context, orderID string) (OrderRefundContextDTO, error) {
	store, err := c.selectedStoreID()
	if err != nil {
		return OrderRefundContextDTO{}, err
	}
	orderID = strings.TrimSpace(orderID)
	if orderID == "" {
		return OrderRefundContextDTO{}, fmt.Errorf("请选择订单")
	}
	var out OrderRefundContextDTO
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/" + url.PathEscape(orderID) + "/refund-context"
	if err = c.request(ctx, http.MethodGet, path, nil, "", &out); err != nil {
		return OrderRefundContextDTO{}, err
	}
	if out.Payments == nil {
		out.Payments = []CashRefundablePaymentDTO{}
	}
	if out.Items == nil {
		out.Items = []OrderRefundItemDTO{}
	}
	return out, nil
}

// RequestOrderRefund 按幂等键发起统一退款申请（整单或按菜品）。只提交选择，不提交客户端计算的金额。
func (c *CloudClient) RequestOrderRefund(ctx context.Context, in RequestOrderRefundInput) (CashRefundResultDTO, error) {
	store, err := c.selectedStoreID()
	if err != nil {
		return CashRefundResultDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()
	in.OrderID = strings.TrimSpace(in.OrderID)
	in.PaymentTransactionID = strings.TrimSpace(in.PaymentTransactionID)
	in.Reason = strings.TrimSpace(in.Reason)
	if in.OrderID == "" || in.PaymentTransactionID == "" || in.Reason == "" || (!in.FullRefund && len(in.Items) == 0) {
		return CashRefundResultDTO{}, fmt.Errorf("请选择订单、支付、退款菜品和原因")
	}
	fingerprint, err := saleFingerprint(in)
	if err != nil {
		return CashRefundResultDTO{}, err
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/" + url.PathEscape(in.OrderID) + "/refunds"
	var out CashRefundResultDTO
	body := map[string]any{"paymentTransactionId": in.PaymentTransactionID, "fullRefund": in.FullRefund, "items": in.Items, "reason": in.Reason}
	if err = c.postIdempotent(ctx, &c.pendingRefundRequest, fingerprint, "上一笔退款申请尚未确认，请重试同一笔后再开始新的申请", path, body, &out); err != nil {
		return CashRefundResultDTO{}, err
	}
	return out, nil
}

// CompleteWechatRefund 按幂等键完成已批准的微信退款，服务端调微信退款接口原路退回。
func (c *CloudClient) CompleteWechatRefund(ctx context.Context, refundID string) (WechatRefundResultDTO, error) {
	store, err := c.selectedStoreID()
	if err != nil {
		return WechatRefundResultDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()
	refundID = strings.TrimSpace(refundID)
	if refundID == "" {
		return WechatRefundResultDTO{}, fmt.Errorf("请选择已批准的退款")
	}
	fingerprint, err := saleFingerprint(struct{ RefundID string }{refundID})
	if err != nil {
		return WechatRefundResultDTO{}, err
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/refunds/" + url.PathEscape(refundID) + "/complete-wechat"
	var out WechatRefundResultDTO
	if err = c.postIdempotent(ctx, &c.pendingRefundComplete, fingerprint, "上一笔退款完成尚未确认，请重试同一笔后再完成其他退款", path, map[string]any{}, &out); err != nil {
		return WechatRefundResultDTO{}, err
	}
	return out, nil
}

// QuickOrderDTO 是快速收银金额单的桌面视图。
type QuickOrderDTO struct {
	ID          string    `json:"id"`
	OrderNo     string    `json:"orderNo"`
	Status      string    `json:"status"`
	TotalAmount int64     `json:"totalAmount"`
	CreatedAt   time.Time `json:"createdAt"`
	Idempotent  bool      `json:"idempotent"`
}

// CreateQuickOrderInput 是创建快速收银金额单的桥接入参（金额单位为分）。
type CreateQuickOrderInput struct {
	Amount int64  `json:"amount"`
	Note   string `json:"note"`
}

// CreateQuickOrder 向云端创建快速收银金额单：无菜品明细，落单即已确认可支付。
func (c *CloudClient) CreateQuickOrder(ctx context.Context, in CreateQuickOrderInput) (QuickOrderDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return QuickOrderDTO{}, err
	}
	store, err := c.selectedStoreID()
	if err != nil {
		return QuickOrderDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()
	if in.Amount <= 0 {
		return QuickOrderDTO{}, fmt.Errorf("请输入收款金额")
	}
	fingerprint, err := saleFingerprint(in)
	if err != nil {
		return QuickOrderDTO{}, err
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/quick-orders"
	var out QuickOrderDTO
	if err = c.postIdempotent(ctx, &c.pendingQuickOrder, fingerprint, "上一笔快速收款尚未确认，请重试同一笔后再开始新的收款", path, in, &out); err != nil {
		return QuickOrderDTO{}, err
	}
	return out, nil
}

// WechatMicropayResultDTO 是付款码收款的桌面视图：发起与查单共用。
// Status 取值 processing / succeeded / failed / closed。
type WechatMicropayResultDTO struct {
	PaymentIntentID  string `json:"paymentIntentId"`
	PaymentAttemptID string `json:"paymentAttemptId"`
	OutTradeNo       string `json:"outTradeNo"`
	Amount           int64  `json:"amount"`
	Status           string `json:"status"`
	FailureReason    string `json:"failureReason,omitempty"`
}

// CreateWechatMicropayPayment 向云端提交付款码收款。amount 为本次收款金额（分），
// 0 表示收全部待付，混合支付时传小于待付的金额。付款码是一次性凭证，本方法
// 不做自动重试：网络结果未知时服务端尝试保持处理中，用查单接口确认，避免同一
// 付款码被重复提交。
func (c *CloudClient) CreateWechatMicropayPayment(ctx context.Context, orderID, authCode string, amount int64) (WechatMicropayResultDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return WechatMicropayResultDTO{}, err
	}
	store, err := c.selectedStoreID()
	if err != nil {
		return WechatMicropayResultDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()
	orderID = strings.TrimSpace(orderID)
	authCode = strings.TrimSpace(authCode)
	if orderID == "" {
		return WechatMicropayResultDTO{}, fmt.Errorf("请选择订单")
	}
	if authCode == "" {
		return WechatMicropayResultDTO{}, fmt.Errorf("请扫描顾客付款码")
	}
	if amount < 0 {
		return WechatMicropayResultDTO{}, fmt.Errorf("收款金额无效")
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/" + url.PathEscape(orderID) + "/payments/wechat-micropay"
	var out WechatMicropayResultDTO
	if err = c.request(ctx, http.MethodPost, path, map[string]any{"authCode": authCode, "amount": amount}, "", &out); err != nil {
		return WechatMicropayResultDTO{}, err
	}
	return out, nil
}

// QueryWechatMicropayPayment 向云端查询订单最近一笔付款码收款状态（服务端实时查单推进）。
func (c *CloudClient) QueryWechatMicropayPayment(ctx context.Context, orderID string) (WechatMicropayResultDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return WechatMicropayResultDTO{}, err
	}
	store, err := c.selectedStoreID()
	if err != nil {
		return WechatMicropayResultDTO{}, err
	}
	orderID = strings.TrimSpace(orderID)
	if orderID == "" {
		return WechatMicropayResultDTO{}, fmt.Errorf("请选择订单")
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/" + url.PathEscape(orderID) + "/payments/wechat-micropay"
	var out WechatMicropayResultDTO
	if err = c.request(ctx, http.MethodGet, path, nil, "", &out); err != nil {
		return WechatMicropayResultDTO{}, err
	}
	return out, nil
}

// CreateCashPaymentInput 是对已有订单登记一笔现金收款的输入：Amount 为本次
// 计入订单的金额（分），ReceivedAmount 为顾客实付现金（分），差额为找零。
// 混合支付时 Amount 小于待付、ReceivedAmount 等于 Amount（无找零）。
type CreateCashPaymentInput struct {
	OrderID        string `json:"orderId"`
	ShiftID        string `json:"shiftId"`
	Amount         int64  `json:"amount"`
	ReceivedAmount int64  `json:"receivedAmount"`
}

// CreateCashPayment 对已有订单登记一笔现金收款（整单结清或混合支付的部分现金）。
// 同一笔收款网络失败重试时复用同一把幂等键，不会重复登记。
func (c *CloudClient) CreateCashPayment(ctx context.Context, in CreateCashPaymentInput) (PaymentResultDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return PaymentResultDTO{}, err
	}
	store, err := c.selectedStoreID()
	if err != nil {
		return PaymentResultDTO{}, err
	}
	c.checkoutMu.Lock()
	defer c.checkoutMu.Unlock()
	in.OrderID = strings.TrimSpace(in.OrderID)
	in.ShiftID = strings.TrimSpace(in.ShiftID)
	if in.OrderID == "" {
		return PaymentResultDTO{}, fmt.Errorf("请选择订单")
	}
	if in.ShiftID == "" {
		return PaymentResultDTO{}, fmt.Errorf("请先开班")
	}
	if in.Amount <= 0 || in.ReceivedAmount < in.Amount {
		return PaymentResultDTO{}, fmt.Errorf("现金金额无效")
	}
	fingerprint := fmt.Sprintf("%s|%s|%d|%d", in.OrderID, in.ShiftID, in.Amount, in.ReceivedAmount)
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/" + url.PathEscape(in.OrderID) + "/payments/cash"
	body := map[string]any{"shiftId": in.ShiftID, "amount": in.Amount, "receivedAmount": in.ReceivedAmount}
	var out PaymentResultDTO
	if err = c.postIdempotent(ctx, &c.pendingCashPayment, fingerprint, "上一笔现金收款尚未确认，请重试同一笔后再开始新的收款", path, body, &out); err != nil {
		return PaymentResultDTO{}, err
	}
	return out, nil
}

// TransitionOrder 把订单流转到确认、制作、出餐、完成或取消，并返回服务端订单。
func (c *CloudClient) TransitionOrder(ctx context.Context, orderID, status string) (OrderDetailDTO, error) {
	if err := c.rejectPlatformPOS(); err != nil {
		return OrderDetailDTO{}, err
	}
	c.mu.RLock()
	store := c.storeID
	c.mu.RUnlock()
	if store == "" {
		return OrderDetailDTO{}, fmt.Errorf("请先选择门店")
	}
	orderID = strings.TrimSpace(orderID)
	status = strings.TrimSpace(status)
	switch status {
	case "confirmed", "preparing", "ready", "completed", "canceled":
	default:
		return OrderDetailDTO{}, fmt.Errorf("订单状态无效")
	}
	if orderID == "" {
		return OrderDetailDTO{}, fmt.Errorf("请选择订单")
	}
	path := apiBasePath + "/stores/" + url.PathEscape(store) + "/orders/" + url.PathEscape(orderID)
	var transition TransitionDTO
	if err := c.request(ctx, http.MethodPatch, path+"/status", map[string]string{"status": status}, "", &transition); err != nil {
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.Status != http.StatusConflict {
			return OrderDetailDTO{}, err
		}
		detail, getErr := c.GetOrder(ctx, orderID)
		if getErr != nil || detail.Status != status {
			return OrderDetailDTO{}, err
		}
		return detail, nil
	}
	return c.GetOrder(ctx, orderID)
}

// heldStateAlreadyApplied 判断挂起接口是否因为订单已经处于目标状态而冲突。
func heldStateAlreadyApplied(err error) bool {
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Code != 10005 {
		return false
	}
	text := apiErr.Message + apiErr.Analysis
	return strings.Contains(text, "已经处于请求的挂起状态")
}
