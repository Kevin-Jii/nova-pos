package v1

import (
	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

// StatusReq 查询芯烨云打印机状态：0-离线，1-在线正常，2-在线异常。
type StatusReq struct {
	g.Meta `path:"/printer/status" tags:"云打印机" method:"get" summary:"查询芯烨云打印机状态"`
	Sn     string `json:"sn" v:"required" dc:"打印机编号 SN"`
}

type StatusRes struct {
	Configured bool        `json:"configured"`
	Sn         string      `json:"sn"`
	Code       int         `json:"code" dc:"芯烨云返回码，0 为成功"`
	Msg        string      `json:"msg"`
	Data       interface{} `json:"data,omitempty" dc:"状态值：0-离线 1-在线正常 2-在线异常"`
}

// ListPrintersReq 列出当前门店的打印机配置（含实时在线状态）。
type ListPrintersReq struct {
	g.Meta  `path:"/stores/{storeId}/printers" tags:"云打印机" method:"get" summary:"门店打印机列表"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
}

type ListPrintersRes struct {
	Configured bool                  `json:"configured" dc:"芯烨云是否已配置（未配置时绑定与打印不可用）"`
	Printers   []model.StorePrinter  `json:"printers"`
	Settings   model.StorePrintSettings `json:"settings"`
}

// CreatePrinterReq 添加打印机（同时在芯烨云账号下绑定）。
type CreatePrinterReq struct {
	g.Meta  `path:"/stores/{storeId}/printers" tags:"云打印机" method:"post" summary:"添加打印机"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
	SN      string `json:"sn" v:"required|length:1,64|regex:^\\S+$#打印机SN不能为空|打印机SN长度须为1-64位|打印机SN不能包含空白字符"`
	Name    string `json:"name" v:"required|length:1,128#打印机名称不能为空|打印机名称长度须为1-128位"`
	Purpose string `json:"purpose" v:"in:receipt,kitchen,label#打印机用途不合法"`
	Copies  int    `json:"copies" v:"between:0,9#打印份数不合法"`
}

type CreatePrinterRes struct {
	Printer model.StorePrinter `json:"printer"`
}

// UpdatePrinterReq 编辑打印机（名称/用途/份数/启停）。
type UpdatePrinterReq struct {
	g.Meta    `path:"/stores/{storeId}/printers/{printerId}" tags:"云打印机" method:"put" summary:"编辑打印机"`
	StoreID   string  `json:"storeId" in:"path" v:"required|length:1,26"`
	PrinterID string  `json:"printerId" in:"path" v:"required|length:1,26"`
	Name      *string `json:"name" v:"length:1,128#打印机名称长度须为1-128位"`
	Purpose   *string `json:"purpose" v:"in:receipt,kitchen,label#打印机用途不合法"`
	Copies    *int    `json:"copies" v:"between:1,9#打印份数须在1-9之间"`
	Status    *uint8  `json:"status" v:"in:1,2#打印机状态不合法"`
}

type UpdatePrinterRes struct {
	Printer model.StorePrinter `json:"printer"`
}

// DeletePrinterReq 删除打印机（同时在芯烨云账号下解绑）。
type DeletePrinterReq struct {
	g.Meta    `path:"/stores/{storeId}/printers/{printerId}" tags:"云打印机" method:"delete" summary:"删除打印机"`
	StoreID   string `json:"storeId" in:"path" v:"required|length:1,26"`
	PrinterID string `json:"printerId" in:"path" v:"required|length:1,26"`
}

type DeletePrinterRes struct{}

// TestPrintReq 向打印机发送测试小票。
type TestPrintReq struct {
	g.Meta    `path:"/stores/{storeId}/printers/{printerId}/test-print" tags:"云打印机" method:"post" summary:"测试打印"`
	StoreID   string `json:"storeId" in:"path" v:"required|length:1,26"`
	PrinterID string `json:"printerId" in:"path" v:"required|length:1,26"`
}

type TestPrintRes struct{}

// UpdatePrintSettingsReq 保存门店打印开关。
type UpdatePrintSettingsReq struct {
	g.Meta           `path:"/stores/{storeId}/print-settings" tags:"云打印机" method:"put" summary:"保存门店打印设置"`
	StoreID          string `json:"storeId" in:"path" v:"required|length:1,26"`
	AutoPrintKitchen bool   `json:"autoPrintKitchen"`
	AutoPrintReceipt bool   `json:"autoPrintReceipt"`
	ReceiptTemplate  string `json:"receiptTemplate" v:"length:0,65535#小票模板过长"`
}

type UpdatePrintSettingsRes struct {
	Settings model.StorePrintSettings `json:"settings"`
}

// PrintReceiptReq 按需打印结账小票（结账后询问顾客需要时调用）。
type PrintReceiptReq struct {
	g.Meta  `path:"/stores/{storeId}/orders/{orderId}/print-receipt" tags:"云打印机" method:"post" summary:"按需打印结账小票"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
	OrderID string `json:"orderId" in:"path" v:"required|length:1,26"`
}

type PrintReceiptRes struct{}

// ListPrinterTemplatesReq 列出某台打印机的模板。
type ListPrinterTemplatesReq struct {
	g.Meta    `path:"/stores/{storeId}/printers/{printerId}/templates" tags:"云打印机" method:"get" summary:"打印机模板列表"`
	StoreID   string `json:"storeId" in:"path" v:"required|length:1,26"`
	PrinterID string `json:"printerId" in:"path" v:"required|length:1,26"`
}

type ListPrinterTemplatesRes struct {
	Templates []model.PrinterTemplate `json:"templates"`
}

// SavePrinterTemplateReq 新增或更新一套模板（id 空为新建，isDefault 设为打印用模板）。
type SavePrinterTemplateReq struct {
	g.Meta    `path:"/stores/{storeId}/printers/{printerId}/templates" tags:"云打印机" method:"post" summary:"保存打印机模板"`
	StoreID   string `json:"storeId" in:"path" v:"required|length:1,26"`
	PrinterID string `json:"printerId" in:"path" v:"required|length:1,26"`
	ID        string `json:"id" v:"length:0,26"`
	Name      string `json:"name" v:"length:0,128#模板名称过长"`
	Content   string `json:"content" v:"length:0,65535#模板内容过长"`
	IsDefault bool   `json:"isDefault"`
}

type SavePrinterTemplateRes struct {
	Templates []model.PrinterTemplate `json:"templates"`
}

// DeletePrinterTemplateReq 删除一套模板。
type DeletePrinterTemplateReq struct {
	g.Meta     `path:"/stores/{storeId}/printers/{printerId}/templates/{templateId}" tags:"云打印机" method:"delete" summary:"删除打印机模板"`
	StoreID    string `json:"storeId" in:"path" v:"required|length:1,26"`
	PrinterID  string `json:"printerId" in:"path" v:"required|length:1,26"`
	TemplateID string `json:"templateId" in:"path" v:"required|length:1,26"`
}

type DeletePrinterTemplateRes struct {
	Templates []model.PrinterTemplate `json:"templates"`
}
