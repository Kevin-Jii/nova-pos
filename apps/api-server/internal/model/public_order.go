package model

import "time"

// PublicOrder 是顾客端（小程序）订单契约。金额一律为分、由服务端定价，前端只展示。
// Status 保持原有支付向状态，待接单时仍可能是 pending_payment，这样已有支付按钮不会被接单拦住。
// FulfillmentStatus 才是接单进度：pending_accept / accepted / preparing / served / completed / cancelled / rejected。
type PublicOrder struct {
	ID                string            `json:"id"`
	OrderNo           string            `json:"orderNo"`
	StoreID           string            `json:"storeId"`
	TableID           string            `json:"tableId,omitempty"`
	Status            string            `json:"status"` // pending_payment / paid / preparing / served / completed / cancelled
	FulfillmentStatus string            `json:"fulfillmentStatus,omitempty"`
	AcceptanceStatus  string            `json:"acceptanceStatus,omitempty"`
	RejectReason      string            `json:"rejectReason,omitempty"`
	PendingBatchNo    uint              `json:"pendingBatchNo,omitempty"`
	LatestBatchNo     uint              `json:"latestBatchNo,omitempty"`
	PayStatus         string            `json:"payStatus,omitempty"` // unpaid / partial / paid
	Items             []PublicOrderItem `json:"items"`
	TotalAmount       int64             `json:"totalAmount"`   // 商品小计（分，不含服务费等附加费）
	PayableAmount     int64             `json:"payableAmount"` // 应付总额（分）
	GuestCount        uint              `json:"guestCount,omitempty"`
	Remark            string            `json:"remark,omitempty"`
	CreatedAt         time.Time         `json:"createdAt"`
}

// PublicOrderItem 是顾客端订单行。UnitPrice 为 SKU 成交单价（不含加料），
// Amount 为行总额（含加料与套餐加价），均以服务端落单结果为准。
type PublicOrderItem struct {
	ProductID string `json:"productId"`
	SKUID     string `json:"skuId"`
	Name      string `json:"name"`
	SKUName   string `json:"skuName"`
	UnitPrice int64  `json:"unitPrice"`
	Qty       uint   `json:"qty"`
	Amount    int64  `json:"amount"`
	BatchNo   uint   `json:"batchNo,omitempty"`
	SpecText  string `json:"specText,omitempty"`
}
