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

// StorePrintSettings 是门店级打印开关：订单确认与支付入账的自动打印触发按此开关出单。
type StorePrintSettings struct {
	AutoPrintKitchen bool `json:"autoPrintKitchen"` // 新订单接单后自动打印后厨单
	AutoPrintReceipt bool   `json:"autoPrintReceipt"` // 下单自动打印前台上菜单
	ReceiptTemplate  string `json:"receiptTemplate"`  // 结账小票模板 JSON（编辑器元素数组），空为默认版式
}

// PrinterTemplate 是某台打印机的一套小票模板（content 为编辑器元素数组 JSON）。
type PrinterTemplate struct {
	ID        string    `json:"id"`
	PrinterID string    `json:"printerId"`
	Name      string    `json:"name"`
	Content   string    `json:"content"`
	IsDefault bool      `json:"isDefault"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
