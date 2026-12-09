package model

import "time"

const (
	OrderTypeDineIn       = "dine_in"
	OrderTypeTakeaway     = "takeaway"
	OrderTypeQuickSale    = "quick_sale"
	OrderStatusDraft      = "draft"
	OrderStatusConfirmed  = "confirmed"
	OrderStatusPreparing  = "preparing"
	OrderStatusReady      = "ready"
	OrderStatusCompleted  = "completed"
	OrderStatusCanceled   = "canceled"
	OrderItemStatusActive = "active"
	// 订单来源。当前开单接口不接收来源，新订单和历史订单默认 pos。
	OrderSourcePOS      = "pos"
	OrderSourceWaiter   = "waiter"
	OrderSourceQROrder  = "qr_order"
	OrderSourceDelivery = "delivery"
	OrderSourceOpenAPI  = "open_api"
	// 扫码接单状态。与订单履约状态分开：顾客提交后订单仍可以是 confirmed，以便支付。
	// none 表示这张订单不走接单（收银台开单）；pending 等待接单；accepted 已接单；rejected 已拒单。
	OrderAcceptanceNone     = "none"
	OrderAcceptancePending  = "pending"
	OrderAcceptanceAccepted = "accepted"
	OrderAcceptanceRejected = "rejected"
	// 历史订单上的支付状态，由已成功收款和已完成退款推导，不是支付交易自身的状态。
	OrderPaymentUnpaid   = "unpaid"
	OrderPaymentPartial  = "partial"
	OrderPaymentPaid     = "paid"
	OrderPaymentRefunded = "refunded"
)

// Order 是首次创建订单时持久化的聚合。金额使用最小货币单位，绝不以浮点数表示。
type Order struct {
	ID                  string      `json:"id"`
	TenantID            string      `json:"-"`
	StoreID             string      `json:"storeId"`
	OrderNo             string      `json:"orderNo"`
	OrderType           string      `json:"orderType"`
	FulfillmentType     string      `json:"fulfillmentType"`
	DiningSessionID     string      `json:"diningSessionId,omitempty"`
	MenuPublicationID   string      `json:"menuPublicationId"`
	Status              string      `json:"status"`
	Held                bool        `json:"held"`
	GuestCount          uint        `json:"guestCount"`
	SubtotalAmount      int64       `json:"subtotalAmount"`
	DiscountAmount      int64       `json:"discountAmount"`
	ServiceChargeAmount int64       `json:"serviceChargeAmount"`
	PackagingFeeAmount  int64       `json:"packagingFeeAmount"`
	TaxAmount           int64       `json:"taxAmount"`
	RoundingAmount      int64       `json:"roundingAmount"`
	TotalAmount         int64       `json:"totalAmount"`
	Note                string      `json:"note"`
	CreatedBy           string      `json:"createdBy,omitempty"`
	PlatformCreatedBy   string      `json:"platformCreatedBy,omitempty"`
	CreatedAt           time.Time   `json:"createdAt"`
	Items               []OrderItem `json:"items"`
}

type OrderItem struct {
	ID                string                   `json:"id"`
	LineNo            uint                     `json:"lineNo"`
	SKUID             string                   `json:"skuId"`
	ProductCode       string                   `json:"productCode"`
	ProductName       string                   `json:"productName"`
	SKUCode           string                   `json:"skuCode"`
	SKUName           string                   `json:"skuName"`
	SpecSnapshot      []OrderItemSpec          `json:"specSnapshot"`
	ModifierSnapshot  []OrderItemModifierGroup `json:"modifierSnapshot"`
	ComboSnapshot     []OrderItemComboGroup    `json:"comboSnapshot"`
	Quantity          uint                     `json:"quantity"`
	UnitPriceAmount   int64                    `json:"unitPriceAmount"`
	ModifierAmount    int64                    `json:"modifierAmount"`
	ComboDeltaAmount  int64                    `json:"comboDeltaAmount"`
	DiscountAmount    int64                    `json:"discountAmount"`
	TotalAmount       int64                    `json:"totalAmount"`
	Status            string                   `json:"status"`
	Note              string                   `json:"note"`
	CreatedBy         string                   `json:"createdBy,omitempty"`
	PlatformCreatedBy string                   `json:"platformCreatedBy,omitempty"`
}

type OrderItemSpec struct {
	GroupID   string `json:"groupId"`
	GroupCode string `json:"groupCode"`
	GroupName string `json:"groupName"`
	ValueID   string `json:"valueId"`
	ValueCode string `json:"valueCode"`
	ValueName string `json:"valueName"`
}

type OrderItemModifierGroup struct {
	GroupID    string              `json:"groupId"`
	GroupCode  string              `json:"groupCode"`
	GroupName  string              `json:"groupName"`
	Selections []OrderItemModifier `json:"selections"`
}

type OrderItemModifier struct {
	ModifierID  string `json:"modifierId"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Quantity    uint   `json:"quantity"`
	PriceAmount int64  `json:"priceAmount"`
}

type OrderItemComboGroup struct {
	GroupID    string                 `json:"groupId"`
	GroupName  string                 `json:"groupName"`
	Selections []OrderItemComboOption `json:"selections"`
}

type OrderItemComboOption struct {
	OptionID         string `json:"optionId"`
	SKUID            string `json:"skuId"`
	ProductCode      string `json:"productCode"`
	ProductName      string `json:"productName"`
	SKUCode          string `json:"skuCode"`
	SKUName          string `json:"skuName"`
	Quantity         uint   `json:"quantity"`
	PriceDeltaAmount int64  `json:"priceDeltaAmount"`
}

// OrderCreateCommand 是仓储事务边界。仓储负责幂等性、用餐会话锁定与校验、订单号分配及
// 所有写入。RequestSHA256 根据服务层规范化后的请求计算。
type OrderCreateCommand struct {
	RequestID       string `json:"requestId"`
	RequestSHA256   string `json:"requestSha256"`
	PlatformActorID string `json:"platformActorId,omitempty"`
	Order           Order  `json:"order"`
}

type OrderCreateResult struct {
	Order      Order `json:"order"`
	Idempotent bool  `json:"idempotent"`
}

type OrderHeldCommand struct {
	TenantID        string
	StoreID         string
	OrderID         string
	Held            bool
	ActorID         string
	PlatformActorID string
	RequestID       string
}

type OrderHeldResult struct {
	OrderID string `json:"orderId"`
	Held    bool   `json:"held"`
}

// HeldOrder 是收银台取单列表里的一张草稿挂单。金额单位为分。
type HeldOrder struct {
	ID              string    `json:"id"`
	OrderNo         string    `json:"orderNo"`
	OrderType       string    `json:"orderType"`
	DiningSessionID string    `json:"diningSessionId,omitempty"`
	TableID         string    `json:"tableId,omitempty"`
	TableCode       string    `json:"tableCode,omitempty"`
	GuestCount      uint      `json:"guestCount"`
	ItemCount       uint      `json:"itemCount"`
	TotalAmount     int64     `json:"totalAmount"`
	Note            string    `json:"note"`
	CreatedAt       time.Time `json:"createdAt"`
}

// HeldOrderList 是当前门店仍处于挂起状态的草稿订单。
type HeldOrderList struct {
	Items []HeldOrder `json:"items"`
}

type OrderTransitionCommand struct {
	TenantID        string
	StoreID         string
	OrderID         string
	ToStatus        string
	ActorID         string
	PlatformActorID string
	RequestID       string
	ChangedAt       time.Time
}

type OrderTransitionResult struct {
	OrderID    string `json:"orderId"`
	FromStatus string `json:"fromStatus"`
	ToStatus   string `json:"toStatus"`
}

type OrderModificationContext struct {
	OrderID           string
	MenuPublicationID string
	Status            string
	Held              bool
	FulfillmentType   string
	SubtotalAmount    int64
	DiscountAmount    int64
	TaxAmount         int64
}

type OrderAddItemsCommand struct {
	TenantID            string
	StoreID             string
	OrderID             string
	ActorID             string
	PlatformActorID     string
	RequestID           string
	RequestSHA256       string
	Items               []OrderItem
	SubtotalAmount      int64
	DiscountAmount      int64
	ServiceChargeAmount int64
	PackagingFeeAmount  int64
	TaxAmount           int64
	RoundingAmount      int64
	TotalAmount         int64
}

type OrderAddItemsResult struct {
	OrderID             string      `json:"orderId"`
	BatchNo             uint        `json:"batchNo"`
	AddedItems          []OrderItem `json:"addedItems"`
	SubtotalAmount      int64       `json:"subtotalAmount"`
	DiscountAmount      int64       `json:"discountAmount"`
	ServiceChargeAmount int64       `json:"serviceChargeAmount"`
	PackagingFeeAmount  int64       `json:"packagingFeeAmount"`
	TaxAmount           int64       `json:"taxAmount"`
	RoundingAmount      int64       `json:"roundingAmount"`
	TotalAmount         int64       `json:"totalAmount"`
	Idempotent          bool        `json:"idempotent"`
}

type OrderReturnItemCommand struct {
	TenantID        string
	StoreID         string
	OrderID         string
	OrderItemID     string
	Quantity        uint
	Reason          string
	ActorID         string
	PlatformActorID string
	RequestID       string
	RequestSHA256   string
	ReturnedAt      time.Time
}

type OrderReturnItemResult struct {
	ReturnID           string `json:"returnId"`
	OrderID            string `json:"orderId"`
	OrderItemID        string `json:"orderItemId"`
	Quantity           uint   `json:"quantity"`
	CumulativeQuantity uint   `json:"cumulativeQuantity"`
	ReturnAmount       int64  `json:"returnAmount"`
	ItemStatus         string `json:"itemStatus"`
	Idempotent         bool   `json:"idempotent"`
	// AutoRefund 是退菜联动自动退款的结果（已付订单退菜时由订单服务触发 finance 执行），未触发时为空。
	AutoRefund *AutoRefundResult `json:"autoRefund,omitempty"`
}

// OrderDetail 是订单只读详情。Items 仍是扣除退菜后需要结账的商品行。
// 支付、退款、退菜记录和事件时间线供历史订单查看。金额单位为分。
type OrderDetail struct {
	ID                  string                `json:"id"`
	OrderNo             string                `json:"orderNo"`
	OrderType           string                `json:"orderType,omitempty"`
	FulfillmentType     string                `json:"fulfillmentType,omitempty"`
	Source              string                `json:"source,omitempty"`
	Status              string                `json:"status"`
	AcceptanceStatus    string                `json:"acceptanceStatus,omitempty"`
	RejectReason        string                `json:"rejectReason,omitempty"`
	PendingBatchNo      uint                  `json:"pendingBatchNo,omitempty"`
	Held                bool                  `json:"held"`
	BusinessDay         string                `json:"businessDay,omitempty"`
	GuestCount          uint                  `json:"guestCount,omitempty"`
	DiningSessionID     string                `json:"diningSessionId,omitempty"`
	TableID             string                `json:"tableId,omitempty"`
	TableCode           string                `json:"tableCode,omitempty"`
	CreatedBy           string                `json:"createdBy,omitempty"`
	CreatedAt           time.Time             `json:"createdAt,omitempty"`
	SubtotalAmount      int64                 `json:"subtotalAmount"`
	DiscountAmount      int64                 `json:"discountAmount"`
	ServiceChargeAmount int64                 `json:"serviceChargeAmount"`
	PackagingFeeAmount  int64                 `json:"packagingFeeAmount"`
	TaxAmount           int64                 `json:"taxAmount"`
	RoundingAmount      int64                 `json:"roundingAmount"`
	TotalAmount         int64                 `json:"totalAmount"`
	Note                string                `json:"note,omitempty"`
	Items               []OrderLine           `json:"items"`
	Payment             OrderPaymentSummary   `json:"payment"`
	Refund              OrderRefundSummary    `json:"refund"`
	Events              []OrderTimelineEvent  `json:"events"`
	Returns             []OrderItemReturnView `json:"returns"`
}

// OrderPaymentSummary 是一张订单的收款汇总。PaidAmount 只计成功交易，金额单位为分。
type OrderPaymentSummary struct {
	Status         string                   `json:"status"`
	PaidAmount     int64                    `json:"paidAmount"`
	RefundedAmount int64                    `json:"refundedAmount"`
	Payments       []CashPaymentTransaction `json:"payments"`
}

// OrderRefundSummary 是一张订单的退款汇总。ReservedAmount 含待审批、已批准和已完成申请。
// 发起退款时的逐笔可退余额仍以现金退款查询为准。金额单位为分。
type OrderRefundSummary struct {
	CompletedAmount  int64        `json:"completedAmount"`
	ReservedAmount   int64        `json:"reservedAmount"`
	RefundableAmount int64        `json:"refundableAmount"`
	Refunds          []CashRefund `json:"refunds"`
}

// OrderTimelineEvent 是订单事件时间线上的一条追加记录。
type OrderTimelineEvent struct {
	ID          string    `json:"id"`
	SequenceNo  uint64    `json:"sequenceNo"`
	EventType   string    `json:"eventType"`
	FromStatus  string    `json:"fromStatus,omitempty"`
	ToStatus    string    `json:"toStatus,omitempty"`
	ActorUserID string    `json:"actorUserId,omitempty"`
	RequestID   string    `json:"requestId"`
	CreatedAt   time.Time `json:"createdAt"`
}

// OrderItemReturnView 是一条退菜事实。它不是支付退款。金额单位为分。
type OrderItemReturnView struct {
	ID           string    `json:"id"`
	OrderItemID  string    `json:"orderItemId"`
	ProductName  string    `json:"productName"`
	Quantity     uint      `json:"quantity"`
	ReturnAmount int64     `json:"returnAmount"`
	Reason       string    `json:"reason"`
	ReturnedBy   string    `json:"returnedBy,omitempty"`
	ReturnedAt   time.Time `json:"returnedAt"`
}

// OrderSummary 是历史订单列表中的一行。金额单位为分。
type OrderSummary struct {
	ID               string `json:"id"`
	OrderNo          string `json:"orderNo"`
	OrderType        string `json:"orderType"`
	Source           string `json:"source"`
	Status           string `json:"status"`
	AcceptanceStatus string `json:"acceptanceStatus,omitempty"`
	RejectReason     string `json:"rejectReason,omitempty"`
	PendingBatchNo   uint   `json:"pendingBatchNo,omitempty"`
	Held             bool   `json:"held"`
	PaymentStatus    string `json:"paymentStatus"`
	// RefundStatus 是列表展示用的退款进度派生状态（pending/processing/abnormal/failed/completed），无退款为空。
	RefundStatus   string    `json:"refundStatus,omitempty"`
	BusinessDay    string    `json:"businessDay,omitempty"`
	CreatedBy      string    `json:"createdBy,omitempty"`
	TableID        string    `json:"tableId,omitempty"`
	TableCode      string    `json:"tableCode,omitempty"`
	GuestCount     uint      `json:"guestCount"`
	TotalAmount    int64     `json:"totalAmount"`
	PaidAmount     int64     `json:"paidAmount"`
	RefundedAmount int64     `json:"refundedAmount"`
	CreatedAt      time.Time `json:"createdAt"`
}

// OrderPage 是当前门店的历史订单分页。
type OrderPage struct {
	Items    []OrderSummary `json:"items"`
	Page     int            `json:"page"`
	PageSize int            `json:"pageSize"`
	Total    int            `json:"total"`
}

// OrderLine 是扣除已退数量后仍需结账的商品行。
type OrderLine struct {
	ID               string `json:"id"`
	BatchNo          uint   `json:"batchNo,omitempty"`
	ProductName      string `json:"productName"`
	SKUName          string `json:"skuName"`
	Quantity         uint   `json:"quantity"`
	Amount           int64  `json:"amount"`
	Note             string `json:"note,omitempty"`
	SelectionSummary string `json:"selectionSummary,omitempty"`
	// BatchNo 是下单批次：第 1 次下单为 1，每次加菜递增；收银台按批次分组展示。
	BatchNo uint `json:"batchNo"`
}

// OrderAcceptanceCommand 是收银员接单或拒单。Decision 只接受 accept 或 reject。
type OrderAcceptanceCommand struct {
	TenantID        string
	StoreID         string
	OrderID         string
	Decision        string
	Reason          string
	ActorID         string
	PlatformActorID string
	RequestID       string
	RequestSHA256   string
	ChangedAt       time.Time
}

// OrderAcceptanceResult 是接单或拒单的结果。Status 是订单履约状态，金额单位不在这里。
type OrderAcceptanceResult struct {
	OrderID          string `json:"orderId"`
	AcceptanceStatus string `json:"acceptanceStatus"`
	Status           string `json:"status"`
	RejectReason     string `json:"rejectReason,omitempty"`
	Idempotent       bool   `json:"idempotent"`
}

// OrderQuoteLine 是试算返回的一行成交价。金额全部来自已发布菜单，单位为分。
type OrderQuoteLine struct {
	SKUID            string                   `json:"skuId"`
	ProductName      string                   `json:"productName"`
	SKUName          string                   `json:"skuName"`
	Quantity         uint                     `json:"quantity"`
	UnitPriceAmount  int64                    `json:"unitPriceAmount"`
	ModifierAmount   int64                    `json:"modifierAmount"`
	ComboDeltaAmount int64                    `json:"comboDeltaAmount"`
	TotalAmount      int64                    `json:"totalAmount"`
	SelectionSummary string                   `json:"selectionSummary,omitempty"`
	SpecSnapshot     []OrderItemSpec          `json:"specSnapshot"`
	ModifierSnapshot []OrderItemModifierGroup `json:"modifierSnapshot"`
	ComboSnapshot    []OrderItemComboGroup    `json:"comboSnapshot"`
}

// OrderQuote 是按门店计价公式试算后的订单金额，不落库、不收款。
type OrderQuote struct {
	Lines               []OrderQuoteLine `json:"lines"`
	SubtotalAmount      int64            `json:"subtotalAmount"`
	DiscountAmount      int64            `json:"discountAmount"`
	ServiceChargeAmount int64            `json:"serviceChargeAmount"`
	PackagingFeeAmount  int64            `json:"packagingFeeAmount"`
	TaxAmount           int64            `json:"taxAmount"`
	RoundingAmount      int64            `json:"roundingAmount"`
	TotalAmount         int64            `json:"totalAmount"`
}

// TableCheckoutOrder 是桌台一次结账返回给收银台的订单摘要。
type TableCheckoutOrder struct {
	ID          string `json:"id"`
	TotalAmount int64  `json:"totalAmount"`
	Status      string `json:"status"`
}

// TableCheckoutResult 把下单、现金收款和完成订单放在同一次结果里。未收款时 Payment 为空。
type TableCheckoutResult struct {
	Order   TableCheckoutOrder     `json:"order"`
	Payment CashPaymentTransaction `json:"payment"`
}
