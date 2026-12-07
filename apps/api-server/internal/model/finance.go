package model

import (
	"encoding/json"
	"time"
)

const (
	CashDrawerActive   = 1
	CashDrawerDisabled = 2
	ShiftStatusOpen    = "open"
	ShiftStatusClosed  = "closed"
)

type CashDrawer struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenantId"`
	StoreID   string    `json:"storeId"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	DeviceID  string    `json:"deviceId"`
	IsDefault bool      `json:"isDefault"`
	Status    uint      `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type CashPaymentTransaction struct {
	ID                string    `json:"id"`
	TenantID          string    `json:"tenantId"`
	StoreID           string    `json:"storeId"`
	OrderID           string    `json:"orderId"`
	PaymentIntentID   string    `json:"paymentIntentId"`
	PaymentAttemptID  string    `json:"paymentAttemptId"`
	ShiftID           string    `json:"shiftId"`
	TransactionNo     string    `json:"transactionNo"`
	Channel           string    `json:"channel"`
	Amount            int64     `json:"amount"`
	ReceivedAmount    int64     `json:"receivedAmount"`
	ChangeAmount      int64     `json:"changeAmount"`
	Status            string    `json:"status"`
	CashierUserID     string    `json:"cashierUserId,omitempty"`
	PlatformCashierID string    `json:"platformCashierId,omitempty"`
	PaidAt            time.Time `json:"paidAt"`
}

type CashPaymentCommand struct {
	TenantID, StoreID, OrderID, ShiftID                string
	IntentID, AttemptID, TransactionID, MovementID     string
	ActorID, PlatformActorID, RequestID, RequestSHA256 string
	Amount, ReceivedAmount                             int64
	PaidAt                                             time.Time
}

type CashPaymentResult struct {
	Payment    CashPaymentTransaction `json:"payment"`
	Idempotent bool                   `json:"idempotent"`
}

const (
	RefundStatusPending   = "pending"
	RefundStatusApproved  = "approved"
	RefundStatusRejected  = "rejected"
	RefundStatusCompleted = "completed"
)

type CashRefund struct {
	ID                   string     `json:"id"`
	TenantID             string     `json:"tenantId"`
	StoreID              string     `json:"storeId"`
	OrderID              string     `json:"orderId"`
	PaymentTransactionID string     `json:"paymentTransactionId"`
	RefundNo             string     `json:"refundNo"`
	RequestedAmount      int64      `json:"requestedAmount"`
	Reason               string     `json:"reason"`
	Status               string     `json:"status"`
	RequestedBy          string     `json:"requestedBy,omitempty"`
	PlatformRequestedBy  string     `json:"platformRequestedBy,omitempty"`
	RequestedAt          time.Time  `json:"requestedAt"`
	ApprovedBy           string     `json:"approvedBy,omitempty"`
	PlatformApprovedBy   string     `json:"platformApprovedBy,omitempty"`
	ApprovedAt           *time.Time `json:"approvedAt,omitempty"`
	RejectedBy           string     `json:"rejectedBy,omitempty"`
	PlatformRejectedBy   string     `json:"platformRejectedBy,omitempty"`
	RejectedAt           *time.Time `json:"rejectedAt,omitempty"`
	RejectionReason      string     `json:"rejectionReason,omitempty"`
	CompletedAt          *time.Time `json:"completedAt,omitempty"`
	// ChannelStatus 是微信退款的渠道状态（processing/success/closed/abnormal），现金退款为空。
	ChannelStatus string `json:"channelStatus,omitempty"`
	// WxRefundID 是微信退款单号，现金退款为空。
	WxRefundID string `json:"wxRefundId,omitempty"`
}

type CashRefundTransaction struct {
	ID                   string    `json:"id"`
	TenantID             string    `json:"tenantId"`
	StoreID              string    `json:"storeId"`
	RefundID             string    `json:"refundId"`
	PaymentTransactionID string    `json:"paymentTransactionId"`
	ShiftID              string    `json:"shiftId"`
	TransactionNo        string    `json:"transactionNo"`
	Channel              string    `json:"channel"`
	Amount               int64     `json:"amount"`
	Status               string    `json:"status"`
	HandledBy            string    `json:"handledBy,omitempty"`
	PlatformHandledBy    string    `json:"platformHandledBy,omitempty"`
	ProcessedAt          time.Time `json:"processedAt"`
}

type CashRefundCommand struct {
	TenantID, StoreID, OrderID, RefundID, PaymentTransactionID string
	ShiftID, TransactionID, MovementID                         string
	ActorID, PlatformActorID, RequestID, RequestSHA256         string
	Amount                                                     int64
	Reason                                                     string
	At                                                         time.Time
}

type CashRefundDecisionCommand struct {
	TenantID, StoreID, RefundID                        string
	ActorID, PlatformActorID, RequestID, RequestSHA256 string
	Approve                                            bool
	RejectionReason                                    string
	At                                                 time.Time
}

type CashRefundResult struct {
	Refund     CashRefund `json:"refund"`
	Idempotent bool       `json:"idempotent"`
}

type CashRefundCompletionResult struct {
	Refund      CashRefund            `json:"refund"`
	Transaction CashRefundTransaction `json:"transaction"`
	Idempotent  bool                  `json:"idempotent"`
}

// CashRefundablePayment 是一笔已成功的支付（现金或微信），以及服务端算出的已占用和仍可退金额。金额单位为分。
type CashRefundablePayment struct {
	PaymentTransactionID string       `json:"paymentTransactionId"`
	Channel              string       `json:"channel"`
	Amount               int64        `json:"amount"`
	ReservedAmount       int64        `json:"reservedAmount"`
	RefundableAmount     int64        `json:"refundableAmount"`
	Refunds              []CashRefund `json:"refunds"`
}

// OrderCashRefundContext 是从一张订单发起现金退款时需要的只读结果。可退金额不接受客户端合计。
type OrderCashRefundContext struct {
	OrderID                string                  `json:"orderId"`
	OrderNo                string                  `json:"orderNo"`
	Status                 string                  `json:"status"`
	RefundApprovalRequired bool                    `json:"refundApprovalRequired"`
	Payments               []CashRefundablePayment `json:"payments"`
}

// CashRefundPage 是当前门店待处理或按状态筛选的现金退款分页。
type CashRefundPage struct {
	Items    []CashRefund `json:"items"`
	Page     int          `json:"page"`
	PageSize int          `json:"pageSize"`
	Total    int          `json:"total"`
}

type AuditEvent struct {
	ID              string          `json:"id"`
	TenantID        string          `json:"tenantId"`
	StoreID         string          `json:"storeId"`
	ActorUserID     string          `json:"actorUserId,omitempty"`
	PlatformActorID string          `json:"platformActorId,omitempty"`
	Action          string          `json:"action"`
	ResourceType    string          `json:"resourceType"`
	ResourceID      string          `json:"resourceId"`
	RequestID       string          `json:"requestId"`
	BeforeData      json.RawMessage `json:"beforeData,omitempty"`
	AfterData       json.RawMessage `json:"afterData,omitempty"`
	IPAddress       string          `json:"ipAddress"`
	CreatedAt       time.Time       `json:"createdAt"`
}

type AuditEventPage struct {
	Items    []AuditEvent `json:"items"`
	Page     int          `json:"page"`
	PageSize int          `json:"pageSize"`
	Total    int          `json:"total"`
}

type Shift struct {
	ID                 string     `json:"id"`
	TenantID           string     `json:"tenantId"`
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
	Note               string     `json:"note"`
	CreatedAt          time.Time  `json:"createdAt"`
	UpdatedAt          time.Time  `json:"updatedAt"`
}

const (
	CashMovementOpeningFloat      = "opening_float"
	CashMovementCashSale          = "cash_sale"
	CashMovementCashRefund        = "cash_refund"
	CashMovementCashIn            = "cash_in"
	CashMovementCashOut           = "cash_out"
	CashMovementCashDrop          = "cash_drop"
	CashMovementClosingAdjustment = "closing_adjustment"
)

type CashMovement struct {
	ID                   string    `json:"id"`
	TenantID             string    `json:"tenantId"`
	StoreID              string    `json:"storeId"`
	ShiftID              string    `json:"shiftId"`
	SequenceNo           int64     `json:"sequenceNo"`
	MovementType         string    `json:"movementType"`
	Amount               int64     `json:"amount"`
	PaymentTransactionID string    `json:"paymentTransactionId,omitempty"`
	RefundTransactionID  string    `json:"refundTransactionId,omitempty"`
	Reason               string    `json:"reason"`
	ActorUserID          string    `json:"actorUserId,omitempty"`
	PlatformActorID      string    `json:"platformActorId,omitempty"`
	RequestID            string    `json:"requestId"`
	OccurredAt           time.Time `json:"occurredAt"`
}

type ShiftCashSummary struct {
	OpeningFloatAmount int64 `json:"openingFloatAmount"`
	CashSalesAmount    int64 `json:"cashSalesAmount"`
	CashRefundAmount   int64 `json:"cashRefundAmount"`
	CashInAmount       int64 `json:"cashInAmount"`
	CashOutAmount      int64 `json:"cashOutAmount"`
	CashDropAmount     int64 `json:"cashDropAmount"`
	ExpectedCashAmount int64 `json:"expectedCashAmount"`
}

type ShiftDetail struct {
	Shift
	Summary   ShiftCashSummary `json:"summary"`
	Movements []CashMovement   `json:"movements"`
}

type ShiftPage struct {
	Items    []Shift `json:"items"`
	Page     int     `json:"page"`
	PageSize int     `json:"pageSize"`
	Total    int     `json:"total"`
}

type HandoverCandidate struct {
	ID          string `json:"id"`
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
}

type HandoverShiftResult struct {
	ClosedShift Shift `json:"closedShift"`
	OpenedShift Shift `json:"openedShift"`
}
