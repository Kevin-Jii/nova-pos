package model

import "time"

const (
	DiningStatusActive    uint8 = 1
	DiningStatusDisabled  uint8 = 2
	DiningSessionOpen           = "open"
	DiningSessionClosed         = "closed"
	DiningServiceDineIn         = "dine_in"
	DiningServiceTakeaway       = "takeaway"
	DiningFloorIdle             = "idle"
	DiningFloorOpened           = "opened"
	DiningFloorDining           = "dining"
	DiningFloorCheckout         = "checkout"
	DiningFloorDisabled         = "disabled"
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
	Occupied    bool   `json:"occupied"`
	FloorStatus string `json:"floorStatus"`
	// AreaStatus 只参与楼面状态计算，不返回给调用方。0 表示调用方未提供区域状态。
	AreaStatus  uint8          `json:"-"`
	OpenSession *DiningSession `json:"openSession"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
}

// TableMiniCode 是桌台的小程序码图片（微信服务端接口生成，顾客扫码直接打开小程序）。
type TableMiniCode struct {
	ContentType string `json:"contentType"`
	ImageBase64 string `json:"imageBase64"`
}

type DiningSession struct {
	ID                string     `json:"id"`
	TenantID          string     `json:"-"`
	StoreID           string     `json:"storeId"`
	TableID           string     `json:"tableId"`
	GuestCount        uint       `json:"guestCount"`
	ServiceMode       string     `json:"serviceMode"`
	Status            string     `json:"status"`
	CookingOrderCount int        `json:"cookingOrderCount"`
	ReadyOrderCount   int        `json:"readyOrderCount"`
	ActiveOrderID     string     `json:"activeOrderId,omitempty"`
	ActiveOrderTotal  int64      `json:"activeOrderTotal,omitempty"`
	ActiveOrderStatus string     `json:"activeOrderStatus,omitempty"`
	OpenedBy          string     `json:"openedBy,omitempty"`
	PlatformOpenedBy  string     `json:"platformOpenedBy,omitempty"`
	OpenedAt          time.Time  `json:"openedAt"`
	ClosedBy          string     `json:"closedBy,omitempty"`
	PlatformClosedBy  string     `json:"platformClosedBy,omitempty"`
	ClosedAt          *time.Time `json:"closedAt,omitempty"`
	Note              string     `json:"note"`
}
