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
)

// Order is the aggregate persisted for an initial order creation. Money is in
// the currency's minimum unit and is never represented as floating point.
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
	TaxAmount           int64       `json:"taxAmount"`
	RoundingAmount      int64       `json:"roundingAmount"`
	TotalAmount         int64       `json:"totalAmount"`
	Note                string      `json:"note"`
	CreatedBy           string      `json:"createdBy"`
	CreatedAt           time.Time   `json:"createdAt"`
	Items               []OrderItem `json:"items"`
}

type OrderItem struct {
	ID               string                   `json:"id"`
	LineNo           uint                     `json:"lineNo"`
	SKUID            string                   `json:"skuId"`
	ProductCode      string                   `json:"productCode"`
	ProductName      string                   `json:"productName"`
	SKUCode          string                   `json:"skuCode"`
	SKUName          string                   `json:"skuName"`
	SpecSnapshot     []OrderItemSpec          `json:"specSnapshot"`
	ModifierSnapshot []OrderItemModifierGroup `json:"modifierSnapshot"`
	ComboSnapshot    []OrderItemComboGroup    `json:"comboSnapshot"`
	Quantity         uint                     `json:"quantity"`
	UnitPriceAmount  int64                    `json:"unitPriceAmount"`
	ModifierAmount   int64                    `json:"modifierAmount"`
	ComboDeltaAmount int64                    `json:"comboDeltaAmount"`
	DiscountAmount   int64                    `json:"discountAmount"`
	TotalAmount      int64                    `json:"totalAmount"`
	Status           string                   `json:"status"`
	Note             string                   `json:"note"`
	CreatedBy        string                   `json:"createdBy"`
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

// OrderCreateCommand is the repository transaction boundary. The repository
// owns idempotency, dining-session locking/validation, order-number allocation,
// and all writes. RequestSHA256 is over the service's normalized request.
type OrderCreateCommand struct {
	RequestID     string `json:"requestId"`
	RequestSHA256 string `json:"requestSha256"`
	Order         Order  `json:"order"`
}

type OrderCreateResult struct {
	Order      Order `json:"order"`
	Idempotent bool  `json:"idempotent"`
}

type OrderHeldCommand struct {
	TenantID  string
	StoreID   string
	OrderID   string
	Held      bool
	ActorID   string
	RequestID string
}

type OrderHeldResult struct {
	OrderID string `json:"orderId"`
	Held    bool   `json:"held"`
}

type OrderTransitionCommand struct {
	TenantID  string
	StoreID   string
	OrderID   string
	ToStatus  string
	ActorID   string
	RequestID string
	ChangedAt time.Time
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
}

type OrderAddItemsCommand struct {
	TenantID      string
	StoreID       string
	OrderID       string
	ActorID       string
	RequestID     string
	RequestSHA256 string
	Items         []OrderItem
}

type OrderAddItemsResult struct {
	OrderID        string      `json:"orderId"`
	BatchNo        uint        `json:"batchNo"`
	AddedItems     []OrderItem `json:"addedItems"`
	SubtotalAmount int64       `json:"subtotalAmount"`
	TotalAmount    int64       `json:"totalAmount"`
	Idempotent     bool        `json:"idempotent"`
}

type OrderReturnItemCommand struct {
	TenantID      string
	StoreID       string
	OrderID       string
	OrderItemID   string
	Quantity      uint
	Reason        string
	ActorID       string
	RequestID     string
	RequestSHA256 string
	ReturnedAt    time.Time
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
}
