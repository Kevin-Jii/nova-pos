package printer

import (
	"context"

	"api-server/api/printer/v1"
	"api-server/internal/apperr"
	"api-server/internal/consts"
	"api-server/internal/model"
	appMiddleware "api-server/internal/service/middleware"
	printerService "api-server/internal/service/printer"
)

// printerActor 从会话取当前操作者并要求已选择门店（与 dining 的 selectedActor 同规则）。
func printerActor(ctx context.Context) (printerService.Actor, error) {
	claims, ok := appMiddleware.ClaimsFromContext(ctx)
	if !ok {
		return printerService.Actor{}, apperr.New("printer", "打印机", consts.CodeUnauthenticated, "")
	}
	if claims.StoreID == "" {
		return printerService.Actor{}, apperr.New("printer", "打印机", consts.CodeForbidden, "必须先选择门店")
	}
	return printerService.Actor{TenantID: claims.TenantID, UserID: claims.UserID, StoreID: claims.StoreID}, nil
}

// ListPrinters 列出当前门店打印机与打印设置。
func (c *ControllerV1) ListPrinters(ctx context.Context, req *v1.ListPrintersReq) (*v1.ListPrintersRes, error) {
	actor, err := printerActor(ctx)
	if err != nil {
		return nil, err
	}
	printers, err := c.service.ListPrinters(ctx, actor, req.StoreID)
	if err != nil {
		return nil, err
	}
	settings, err := c.service.GetPrintSettings(ctx, actor, req.StoreID)
	if err != nil {
		return nil, err
	}
	if printers == nil {
		printers = []model.StorePrinter{}
	}
	return &v1.ListPrintersRes{Configured: c.service.GatewayConfigured(), Printers: printers, Settings: *settings}, nil
}

// CreatePrinter 添加打印机。
func (c *ControllerV1) CreatePrinter(ctx context.Context, req *v1.CreatePrinterReq) (*v1.CreatePrinterRes, error) {
	actor, err := printerActor(ctx)
	if err != nil {
		return nil, err
	}
	printer, err := c.service.CreatePrinter(ctx, actor, req.StoreID, printerService.CreatePrinterInput{SN: req.SN, Name: req.Name, Purpose: req.Purpose, Copies: req.Copies})
	if err != nil {
		return nil, err
	}
	return &v1.CreatePrinterRes{Printer: *printer}, nil
}

// UpdatePrinter 编辑打印机。
func (c *ControllerV1) UpdatePrinter(ctx context.Context, req *v1.UpdatePrinterReq) (*v1.UpdatePrinterRes, error) {
	actor, err := printerActor(ctx)
	if err != nil {
		return nil, err
	}
	printer, err := c.service.UpdatePrinter(ctx, actor, req.StoreID, req.PrinterID, printerService.UpdatePrinterInput{Name: req.Name, Purpose: req.Purpose, Copies: req.Copies, Status: req.Status})
	if err != nil {
		return nil, err
	}
	return &v1.UpdatePrinterRes{Printer: *printer}, nil
}

// DeletePrinter 删除打印机。
func (c *ControllerV1) DeletePrinter(ctx context.Context, req *v1.DeletePrinterReq) (*v1.DeletePrinterRes, error) {
	actor, err := printerActor(ctx)
	if err != nil {
		return nil, err
	}
	if err := c.service.DeletePrinter(ctx, actor, req.StoreID, req.PrinterID); err != nil {
		return nil, err
	}
	return &v1.DeletePrinterRes{}, nil
}

// TestPrint 发送测试小票。
func (c *ControllerV1) TestPrint(ctx context.Context, req *v1.TestPrintReq) (*v1.TestPrintRes, error) {
	actor, err := printerActor(ctx)
	if err != nil {
		return nil, err
	}
	if err := c.service.TestPrint(ctx, actor, req.StoreID, req.PrinterID); err != nil {
		return nil, err
	}
	return &v1.TestPrintRes{}, nil
}

// UpdatePrintSettings 保存门店打印设置。
func (c *ControllerV1) UpdatePrintSettings(ctx context.Context, req *v1.UpdatePrintSettingsReq) (*v1.UpdatePrintSettingsRes, error) {
	actor, err := printerActor(ctx)
	if err != nil {
		return nil, err
	}
	settings, err := c.service.UpdatePrintSettings(ctx, actor, req.StoreID, model.StorePrintSettings{AutoPrintKitchen: req.AutoPrintKitchen, AutoPrintReceipt: req.AutoPrintReceipt, ReceiptTemplate: req.ReceiptTemplate})
	if err != nil {
		return nil, err
	}
	return &v1.UpdatePrintSettingsRes{Settings: *settings}, nil
}

// PrintReceipt 按需打印结账小票到前台打印机。
func (c *ControllerV1) PrintReceipt(ctx context.Context, req *v1.PrintReceiptReq) (*v1.PrintReceiptRes, error) {
	actor, err := printerActor(ctx)
	if err != nil {
		return nil, err
	}
	if err := c.service.PrintReceiptOnDemand(ctx, actor, req.StoreID, req.OrderID); err != nil {
		return nil, err
	}
	return &v1.PrintReceiptRes{}, nil
}

// ListPrinterTemplates 列出某台打印机的模板。
func (c *ControllerV1) ListPrinterTemplates(ctx context.Context, req *v1.ListPrinterTemplatesReq) (*v1.ListPrinterTemplatesRes, error) {
	actor, err := printerActor(ctx)
	if err != nil {
		return nil, err
	}
	list, err := c.service.ListPrinterTemplates(ctx, actor, req.StoreID, req.PrinterID)
	if err != nil {
		return nil, err
	}
	return &v1.ListPrinterTemplatesRes{Templates: list}, nil
}

// SavePrinterTemplate 新增或更新一套模板。
func (c *ControllerV1) SavePrinterTemplate(ctx context.Context, req *v1.SavePrinterTemplateReq) (*v1.SavePrinterTemplateRes, error) {
	actor, err := printerActor(ctx)
	if err != nil {
		return nil, err
	}
	list, err := c.service.SavePrinterTemplate(ctx, actor, req.StoreID, req.PrinterID, printerService.SavePrinterTemplateInput{
		ID: req.ID, Name: req.Name, Content: req.Content, IsDefault: req.IsDefault,
	})
	if err != nil {
		return nil, err
	}
	return &v1.SavePrinterTemplateRes{Templates: list}, nil
}

// DeletePrinterTemplate 删除一套模板。
func (c *ControllerV1) DeletePrinterTemplate(ctx context.Context, req *v1.DeletePrinterTemplateReq) (*v1.DeletePrinterTemplateRes, error) {
	actor, err := printerActor(ctx)
	if err != nil {
		return nil, err
	}
	list, err := c.service.DeletePrinterTemplate(ctx, actor, req.StoreID, req.PrinterID, req.TemplateID)
	if err != nil {
		return nil, err
	}
	return &v1.DeletePrinterTemplateRes{Templates: list}, nil
}
