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
	Status    uint      `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type CashPaymentTransaction struct {
	ID               string    `json:"id"`
	TenantID         string    `json:"tenantId"`
	StoreID          string    `json:"storeId"`
	OrderID          string    `json:"orderId"`
	PaymentIntentID  string    `json:"paymentIntentId"`
	PaymentAttemptID string    `json:"paymentAttemptId"`
	ShiftID          string    `json:"shiftId"`
	TransactionNo    string    `json:"transactionNo"`
	Channel          string    `json:"channel"`
	Amount           int64     `json:"amount"`
	ReceivedAmount   int64     `json:"receivedAmount"`
	ChangeAmount     int64     `json:"changeAmount"`
	Status           string    `json:"status"`
	CashierUserID    string    `json:"cashierUserId"`
	PaidAt           time.Time `json:"paidAt"`
}

type CashPaymentCommand struct {
	TenantID, StoreID, OrderID, ShiftID            string
	IntentID, AttemptID, TransactionID, MovementID string
	ActorID, RequestID, RequestSHA256              string
	Amount, ReceivedAmount                         int64
	PaidAt                                         time.Time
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
	RequestedBy          string     `json:"requestedBy"`
	RequestedAt          time.Time  `json:"requestedAt"`
	ApprovedBy           string     `json:"approvedBy,omitempty"`
	ApprovedAt           *time.Time `json:"approvedAt,omitempty"`
	RejectedBy           string     `json:"rejectedBy,omitempty"`
	RejectedAt           *time.Time `json:"rejectedAt,omitempty"`
	RejectionReason      string     `json:"rejectionReason,omitempty"`
	CompletedAt          *time.Time `json:"completedAt,omitempty"`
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
	HandledBy            string    `json:"handledBy"`
	ProcessedAt          time.Time `json:"processedAt"`
}

type CashRefundCommand struct {
	TenantID, StoreID, OrderID, RefundID, PaymentTransactionID string
	ShiftID, TransactionID, MovementID                         string
	ActorID, RequestID, RequestSHA256                          string
	Amount                                                     int64
	Reason                                                     string
	At                                                         time.Time
}

type CashRefundDecisionCommand struct {
	TenantID, StoreID, RefundID       string
	ActorID, RequestID, RequestSHA256 string
	Approve                           bool
	RejectionReason                   string
	At                                time.Time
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

type AuditEvent struct {
	ID           string          `json:"id"`
	TenantID     string          `json:"tenantId"`
	StoreID      string          `json:"storeId"`
	ActorUserID  string          `json:"actorUserId"`
	Action       string          `json:"action"`
	ResourceType string          `json:"resourceType"`
	ResourceID   string          `json:"resourceId"`
	RequestID    string          `json:"requestId"`
	BeforeData   json.RawMessage `json:"beforeData,omitempty"`
	AfterData    json.RawMessage `json:"afterData,omitempty"`
	IPAddress    string          `json:"ipAddress"`
	CreatedAt    time.Time       `json:"createdAt"`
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
	OpenedBy           string     `json:"openedBy"`
	OpenedAt           time.Time  `json:"openedAt"`
	OpeningFloatAmount int64      `json:"openingFloatAmount"`
	ClosedBy           string     `json:"closedBy,omitempty"`
	ClosedAt           *time.Time `json:"closedAt,omitempty"`
	ExpectedCashAmount *int64     `json:"expectedCashAmount,omitempty"`
	ActualCashAmount   *int64     `json:"actualCashAmount,omitempty"`
	VarianceAmount     *int64     `json:"varianceAmount,omitempty"`
	Note               string     `json:"note"`
	CreatedAt          time.Time  `json:"createdAt"`
	UpdatedAt          time.Time  `json:"updatedAt"`
}
