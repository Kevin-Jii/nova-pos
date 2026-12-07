package model

import "time"

// 打印机用途（store_printers.purpose）。
const (
	PrinterPurposeReceipt = "receipt" // 前台小票
	PrinterPurposeKitchen = "kitchen" // 后厨出单
	PrinterPurposeLabel   = "label"   // 标签
)

// StorePrinter 是门店的一台云打印机配置（芯烨云 SN 在租户内唯一）。
// OnlineStatus 为列表时实时查询的在线状态：0 离线 / 1 在线正常 / 2 在线异常 / -1 未知（未配置或查询失败）。
type StorePrinter struct {
	ID           string    `json:"id"`
	TenantID     string    `json:"-"`
	StoreID      string    `json:"-"`
	SN           string    `json:"sn"`
	Name         string    `json:"name"`
	Purpose      string    `json:"purpose"`
	Copies       int       `json:"copies"`
	Status       uint8     `json:"status"` // 1 启用 / 2 停用
	OnlineStatus int       `json:"onlineStatus"`
	CreatedAt    time.Time `json:"createdAt"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// StorePrintSettings 是门店级打印开关（随订单流程在接单/结账时消费，本期只维护配置）。
type StorePrintSettings struct {
	AutoPrintKitchen bool `json:"autoPrintKitchen"` // 新订单接单后自动打印后厨单
	AutoPrintReceipt bool `json:"autoPrintReceipt"` // 结账成功后自动打印前台小票
}
