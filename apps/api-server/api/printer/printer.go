package printer

import (
	"context"

	"api-server/api/printer/v1"
)

type IPrinterV1 interface {
	// Status 查询芯烨云打印机在线状态。
	Status(ctx context.Context, req *v1.StatusReq) (res *v1.StatusRes, err error)
	// ListPrinters 列出当前门店打印机配置与打印设置。
	ListPrinters(ctx context.Context, req *v1.ListPrintersReq) (res *v1.ListPrintersRes, err error)
	// CreatePrinter 添加打印机并绑定芯烨云账号。
	CreatePrinter(ctx context.Context, req *v1.CreatePrinterReq) (res *v1.CreatePrinterRes, err error)
	// UpdatePrinter 编辑打印机。
	UpdatePrinter(ctx context.Context, req *v1.UpdatePrinterReq) (res *v1.UpdatePrinterRes, err error)
	// DeletePrinter 删除打印机并解绑芯烨云账号。
	DeletePrinter(ctx context.Context, req *v1.DeletePrinterReq) (res *v1.DeletePrinterRes, err error)
	// TestPrint 发送测试小票。
	TestPrint(ctx context.Context, req *v1.TestPrintReq) (res *v1.TestPrintRes, err error)
	// UpdatePrintSettings 保存门店打印设置。
	UpdatePrintSettings(ctx context.Context, req *v1.UpdatePrintSettingsReq) (res *v1.UpdatePrintSettingsRes, err error)
	// PrintReceipt 按需打印结账小票。
	PrintReceipt(ctx context.Context, req *v1.PrintReceiptReq) (res *v1.PrintReceiptRes, err error)
	// ListPrinterTemplates 列出某台打印机的模板。
	ListPrinterTemplates(ctx context.Context, req *v1.ListPrinterTemplatesReq) (res *v1.ListPrinterTemplatesRes, err error)
	// SavePrinterTemplate 新增或更新一套模板。
	SavePrinterTemplate(ctx context.Context, req *v1.SavePrinterTemplateReq) (res *v1.SavePrinterTemplateRes, err error)
	// DeletePrinterTemplate 删除一套模板。
	DeletePrinterTemplate(ctx context.Context, req *v1.DeletePrinterTemplateReq) (res *v1.DeletePrinterTemplateRes, err error)
}
