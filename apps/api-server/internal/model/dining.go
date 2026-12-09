package model

import "time"

const (
	DiningStatusActive       uint8 = 1
	DiningStatusDisabled     uint8 = 2
	DiningSessionOpen              = "open"
	DiningSessionClosed            = "closed"
	DiningServiceDineIn            = "dine_in"
	DiningServiceTakeaway          = "takeaway"
	DiningFloorIdle                = "idle"
	DiningFloorOpened              = "opened"
	DiningFloorPendingAccept       = "pending_accept"
	DiningFloorDining              = "dining"
	DiningFloorCheckout            = "checkout"
	DiningFloorPaid                = "paid"
	DiningFloorDisabled            = "disabled"
)

type DiningArea struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"-"`
	StoreID   string    `json:"storeId"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	SortOrder int       `json:"sortOrder"`
	Status    uint8     `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type DiningTable struct {
	ID          string `json:"id"`
	TenantID    string `json:"-"`
	StoreID     string `json:"storeId"`
	AreaID      string `json:"areaId"`
	Code        string `json:"code"`
	Name        string `json:"name"`
	Capacity    uint   `json:"capacity"`
	SortOrder   int    `json:"sortOrder"`
	Status      uint8  `json:"status"`
	QrToken     string `json:"qrToken,omitempty"`
	QrStatus    uint8  `json:"qrStatus"`
	QrScanCount int64  `json:"qrScanCount"`
	// QrLastScannedAt 是最近一次扫码解析时间，未扫码过时为 nil。
	QrLastScannedAt *time.Time `json:"qrLastScannedAt,omitempty"`
	Occupied        bool       `json:"occupied"`
	FloorStatus     string     `json:"floorStatus"`
	// AreaStatus 只参与楼面状态计算，不返回给调用方。0 表示调用方未提供区域状态。
	AreaStatus  uint8          `json:"-"`
	OpenSession *DiningSession `json:"openSession"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
}

// Brief 是解析结果中的门店/桌台简要信息。
type Brief struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// ResolvedTableContext 是桌码公开解析的权威结果：租户、门店、桌台与当前已发布菜单版本。
type ResolvedTableContext struct {
	TenantID    string `json:"tenantId"`
	Store       Brief  `json:"store"`
	Table       *Brief `json:"table,omitempty"`
	QRToken     string `json:"qrToken"`
	MenuVersion string `json:"menuVersion"`
}

// TableMiniCode 是桌台的小程序码图片（微信服务端接口生成，顾客扫码直接打开小程序）。
type TableMiniCode struct {
	ContentType string `json:"contentType"`
	ImageBase64 string `json:"imageBase64"`
}

type DiningSession struct {
	ID                 string `json:"id"`
	TenantID           string `json:"-"`
	StoreID            string `json:"storeId"`
	TableID            string `json:"tableId"`
	GuestCount         uint   `json:"guestCount"`
	ServiceMode        string `json:"serviceMode"`
	Status             string `json:"status"`
	CookingOrderCount  int    `json:"cookingOrderCount"`
	ReadyOrderCount    int    `json:"readyOrderCount"`
	PendingAcceptCount int    `json:"pendingAcceptCount"`
	ActiveOrderID      string `json:"activeOrderId,omitempty"`
	ActiveOrderTotal   int64  `json:"activeOrderTotal,omitempty"`
	ActiveOrderStatus  string `json:"activeOrderStatus,omitempty"`
	// OrderTotal/PaidAmount 是该会话未结束订单（draft/confirmed/preparing/ready）的
	// 应付合计与已成功收款合计，UnpaidAmount 为待收差额，供楼面区分已结账/未结账。
	OrderTotal       int64      `json:"orderTotal"`
	PaidAmount       int64      `json:"paidAmount"`
	UnpaidAmount     int64      `json:"unpaidAmount"`
	OpenedBy         string     `json:"openedBy,omitempty"`
	PlatformOpenedBy string     `json:"platformOpenedBy,omitempty"`
	OpenedAt         time.Time  `json:"openedAt"`
	ClosedBy         string     `json:"closedBy,omitempty"`
	PlatformClosedBy string     `json:"platformClosedBy,omitempty"`
	ClosedAt         *time.Time `json:"closedAt,omitempty"`
	Note             string     `json:"note"`
}
