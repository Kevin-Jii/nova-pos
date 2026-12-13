package printer

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// MySQLRepository 是打印机配置的 MySQL 仓储。新表尚未用 gf gen dao 生成 dao/do，
// 写入按 GoFrame 规范使用本文件的结构化写入类型，不用 g.Map；生成 dao 后再切换到 do 对象。
type MySQLRepository struct{}

// NewMySQLRepository 构造仓储。
func NewMySQLRepository() *MySQLRepository { return &MySQLRepository{} }

var _ Repository = (*MySQLRepository)(nil)

type printerRow struct {
	ID        string      `orm:"id"`
	TenantID  string      `orm:"tenant_id"`
	StoreID   string      `orm:"store_id"`
	SN        string      `orm:"sn"`
	Name      string      `orm:"name"`
	Purpose   string      `orm:"purpose"`
	Copies    int         `orm:"copies"`
	Status    uint8       `orm:"status"`
	CreatedAt *gtime.Time `orm:"created_at"`
	UpdatedAt *gtime.Time `orm:"updated_at"`
}

func (r printerRow) toModel() model.StorePrinter {
	printer := model.StorePrinter{
		ID: r.ID, TenantID: r.TenantID, StoreID: r.StoreID, SN: r.SN, Name: r.Name,
		Purpose: r.Purpose, Copies: r.Copies, Status: r.Status, OnlineStatus: -1,
	}
	if r.CreatedAt != nil {
		printer.CreatedAt = r.CreatedAt.Time
	}
	if r.UpdatedAt != nil {
		printer.UpdatedAt = r.UpdatedAt.Time
	}
	return printer
}

func (r *MySQLRepository) ListPrinters(ctx context.Context, tenantID, storeID string) ([]model.StorePrinter, error) {
	var rows []printerRow
	err := g.DB().Model("store_printers").Ctx(ctx).
		Where("tenant_id", tenantID).Where("store_id", storeID).
		OrderAsc("created_at").Scan(&rows)
	if err != nil {
		return nil, err
	}
	printers := make([]model.StorePrinter, 0, len(rows))
	for _, row := range rows {
		printers = append(printers, row.toModel())
	}
	return printers, nil
}

func (r *MySQLRepository) GetPrinter(ctx context.Context, tenantID, storeID, printerID string) (*model.StorePrinter, error) {
	var row printerRow
	err := g.DB().Model("store_printers").Ctx(ctx).
		Where("tenant_id", tenantID).Where("store_id", storeID).Where("id", printerID).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	printer := row.toModel()
	return &printer, nil
}

func (r *MySQLRepository) FindPrinterBySN(ctx context.Context, tenantID, sn string) (*model.StorePrinter, error) {
	var row printerRow
	err := g.DB().Model("store_printers").Ctx(ctx).
		Where("tenant_id", tenantID).Where("sn", sn).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	printer := row.toModel()
	return &printer, nil
}

// printerInsert 是 store_printers 的新增写入结构。
type printerInsert struct {
	ID       string `json:"id"`
	TenantID string `json:"tenant_id"`
	StoreID  string `json:"store_id"`
	SN       string `json:"sn"`
	Name     string `json:"name"`
	Purpose  string `json:"purpose"`
	Copies   int    `json:"copies"`
	Status   uint8  `json:"status"`
}

func (r *MySQLRepository) CreatePrinter(ctx context.Context, printer model.StorePrinter) error {
	_, err := g.DB().Model("store_printers").Ctx(ctx).Data(printerInsert{
		ID: printer.ID, TenantID: printer.TenantID, StoreID: printer.StoreID,
		SN: printer.SN, Name: printer.Name, Purpose: printer.Purpose,
		Copies: printer.Copies, Status: printer.Status,
	}).Insert()
	if err != nil && strings.Contains(err.Error(), "Duplicate entry") {
		return fail(consts.CodeConflict, "该打印机已添加，请勿重复添加")
	}
	return err
}

// printerUpdate 是 store_printers 的可编辑字段写入结构。
type printerUpdate struct {
	Name    string `json:"name"`
	Purpose string `json:"purpose"`
	Copies  int    `json:"copies"`
	Status  uint8  `json:"status"`
}

func (r *MySQLRepository) UpdatePrinter(ctx context.Context, printer model.StorePrinter) error {
	_, err := g.DB().Model("store_printers").Ctx(ctx).
		Where("tenant_id", printer.TenantID).Where("store_id", printer.StoreID).Where("id", printer.ID).
		Data(printerUpdate{Name: printer.Name, Purpose: printer.Purpose, Copies: printer.Copies, Status: printer.Status}).Update()
	return err
}

func (r *MySQLRepository) DeletePrinter(ctx context.Context, tenantID, storeID, printerID string) error {
	_, err := g.DB().Model("store_printers").Ctx(ctx).
		Where("tenant_id", tenantID).Where("store_id", storeID).Where("id", printerID).Delete()
	return err
}

func (r *MySQLRepository) GetPrintSettings(ctx context.Context, tenantID, storeID string) (*model.StorePrintSettings, error) {
	var row struct {
		AutoPrintKitchen int    `orm:"auto_print_kitchen"`
		AutoPrintReceipt int    `orm:"auto_print_receipt"`
		ReceiptTemplate  string `orm:"receipt_template"`
	}
	err := g.DB().Model("store_print_settings").Ctx(ctx).
		Where("tenant_id", tenantID).Where("store_id", storeID).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &model.StorePrintSettings{AutoPrintKitchen: row.AutoPrintKitchen == 1, AutoPrintReceipt: row.AutoPrintReceipt == 1, ReceiptTemplate: row.ReceiptTemplate}, nil
}

// printSettingsWrite 是 store_print_settings 的写入结构（主键 tenant_id + store_id，Save 时存在则更新）。
type printSettingsWrite struct {
	TenantID         string `json:"tenant_id"`
	StoreID          string `json:"store_id"`
	AutoPrintKitchen int    `json:"auto_print_kitchen"`
	AutoPrintReceipt int    `json:"auto_print_receipt"`
	ReceiptTemplate  string `json:"receipt_template"`
}

func (r *MySQLRepository) SavePrintSettings(ctx context.Context, tenantID, storeID string, settings model.StorePrintSettings) error {
	_, err := g.DB().Model("store_print_settings").Ctx(ctx).Data(printSettingsWrite{
		TenantID: tenantID, StoreID: storeID,
		AutoPrintKitchen: boolToInt(settings.AutoPrintKitchen), AutoPrintReceipt: boolToInt(settings.AutoPrintReceipt),
		ReceiptTemplate: settings.ReceiptTemplate,
	}).Save()
	return err
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

// ---- 订单小票数据（自动打印，TicketRepository 可选能力） ----

var _ TicketRepository = (*MySQLRepository)(nil)

// orderTicketRow 是小票订单头查询行：订单本体 + 门店名与桌台名（经就餐会话关联）。
type orderTicketRow struct {
	OrderNo         string      `orm:"order_no"`
	OrderType       string      `orm:"order_type"`
	StoreName       string      `orm:"store_name"`
	TableName       string      `orm:"table_name"`
	GuestCount      uint        `orm:"guest_count"`
	Note            string      `orm:"note"`
	SubtotalAmount  int64       `orm:"subtotal_amount"`
	DiscountAmount  int64       `orm:"discount_amount"`
	ServiceAmount   int64       `orm:"service_charge_amount"`
	PackagingAmount int64       `orm:"packaging_fee_amount"`
	RoundingAmount  int64       `orm:"rounding_amount"`
	TotalAmount     int64       `orm:"total_amount"`
	CreatedAt       *gtime.Time `orm:"created_at"`
}

// orderTicketItemRow 是小票明细行查询行，快照列在内存里拼成展示文本。
type orderTicketItemRow struct {
	ProductName      string `orm:"product_name"`
	SKUName          string `orm:"sku_name"`
	SpecSnapshot     string `orm:"spec_snapshot"`
	ModifierSnapshot string `orm:"modifier_snapshot"`
	ComboSnapshot    string `orm:"combo_snapshot"`
	Quantity         uint   `orm:"quantity"`
	UnitPrice        int64  `orm:"unit_price_amount"`
	Total            int64  `orm:"total_amount"`
	Status           string `orm:"status"`
	Note             string `orm:"note"`
	BatchNo          uint   `orm:"batch_no"`
}

func (r *MySQLRepository) LoadOrderTicket(ctx context.Context, tenantID, storeID, orderID string) (*orderTicket, error) {
	var row orderTicketRow
	err := g.DB().GetScan(ctx, &row, `SELECT o.order_no, o.order_type, o.guest_count, o.note,
		o.subtotal_amount, o.discount_amount, o.service_charge_amount, o.packaging_fee_amount,
		o.rounding_amount, o.total_amount, o.created_at,
		COALESCE(st.name, '') AS store_name, COALESCE(t.name, '') AS table_name
		FROM orders o
		LEFT JOIN stores st ON st.id = o.store_id
		LEFT JOIN dining_sessions ds ON ds.tenant_id = o.tenant_id AND ds.id = o.dining_session_id
		LEFT JOIN dining_tables t ON t.tenant_id = o.tenant_id AND t.id = ds.table_id
		WHERE o.tenant_id = ? AND o.store_id = ? AND o.id = ?`, tenantID, storeID, orderID)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var itemRows []orderTicketItemRow
	if err := g.DB().GetScan(ctx, &itemRows, `SELECT product_name, sku_name, spec_snapshot, modifier_snapshot, combo_snapshot,
		quantity, unit_price_amount, total_amount, status, note, batch_no
		FROM order_items WHERE tenant_id = ? AND order_id = ? ORDER BY line_no ASC`, tenantID, orderID); err != nil {
		return nil, err
	}
	paidValue, err := g.DB().GetValue(ctx, `SELECT COALESCE(SUM(amount), 0) FROM payment_transactions
		WHERE tenant_id = ? AND order_id = ? AND status = 'succeeded'`, tenantID, orderID)
	if err != nil {
		return nil, err
	}
	ticket := &orderTicket{
		OrderNo: row.OrderNo, OrderType: row.OrderType, StoreName: row.StoreName,
		TableName: row.TableName, GuestCount: row.GuestCount, Note: row.Note,
		SubtotalAmount: row.SubtotalAmount, DiscountAmount: row.DiscountAmount,
		ServiceAmount: row.ServiceAmount, PackagingAmount: row.PackagingAmount,
		RoundingAmount: row.RoundingAmount, TotalAmount: row.TotalAmount,
		PaidAmount: paidValue.Int64(),
	}
	if row.CreatedAt != nil {
		ticket.CreatedAt = row.CreatedAt.Time
	}
	for _, itemRow := range itemRows {
		if itemRow.Status == "returned" || itemRow.Status == "canceled" {
			continue // 已退/已取消的行不上票
		}
		ticket.Items = append(ticket.Items, orderTicketItem{
			ProductName: itemRow.ProductName, SKUName: itemRow.SKUName,
			SpecText: ticketSpecText(itemRow.SpecSnapshot, itemRow.ModifierSnapshot, itemRow.ComboSnapshot),
			Quantity: itemRow.Quantity, UnitPrice: itemRow.UnitPrice,
			Total: itemRow.Total, Note: itemRow.Note, BatchNo: itemRow.BatchNo,
		})
	}
	return ticket, nil
}

func (r *MySQLRepository) FindOrderByOutTradeNo(ctx context.Context, tenantID, outTradeNo string) (string, string, error) {
	var row struct {
		StoreID string `orm:"store_id"`
		OrderID string `orm:"order_id"`
	}
	err := g.DB().GetScan(ctx, &row, `SELECT a.store_id, i.order_id
		FROM payment_attempts a
		JOIN payment_intents i ON i.tenant_id = a.tenant_id AND i.id = a.payment_intent_id
		WHERE a.tenant_id = ? AND a.out_trade_no = ?`, tenantID, outTradeNo)
	if errors.Is(err, sql.ErrNoRows) {
		return "", "", nil
	}
	if err != nil {
		return "", "", err
	}
	return row.StoreID, row.OrderID, nil
}

// ---- 按打印机小票模板（TemplateRepository 可选能力） ----

type printerTemplateRow struct {
	ID        string      `orm:"id"`
	PrinterID string      `orm:"printer_id"`
	Name      string      `orm:"name"`
	Content   string      `orm:"content"`
	IsDefault int         `orm:"is_default"`
	CreatedAt *gtime.Time `orm:"created_at"`
	UpdatedAt *gtime.Time `orm:"updated_at"`
}

func (row printerTemplateRow) toModel() model.PrinterTemplate {
	tpl := model.PrinterTemplate{ID: row.ID, PrinterID: row.PrinterID, Name: row.Name, Content: row.Content, IsDefault: row.IsDefault == 1}
	if row.CreatedAt != nil {
		tpl.CreatedAt = row.CreatedAt.Time
	}
	if row.UpdatedAt != nil {
		tpl.UpdatedAt = row.UpdatedAt.Time
	}
	return tpl
}

type printerTemplateWrite struct {
	ID        string `json:"id"`
	TenantID  string `json:"tenant_id"`
	StoreID   string `json:"store_id"`
	PrinterID string `json:"printer_id"`
	Name      string `json:"name"`
	Content   string `json:"content"`
	IsDefault int    `json:"is_default"`
}

// ListPrinterTemplates 列出某台打印机的全部模板（默认模板在前）。
func (r *MySQLRepository) ListPrinterTemplates(ctx context.Context, tenantID, storeID, printerID string) ([]model.PrinterTemplate, error) {
	var rows []printerTemplateRow
	err := g.DB().Model("printer_templates").Ctx(ctx).
		Where("tenant_id", tenantID).Where("store_id", storeID).Where("printer_id", printerID).
		OrderDesc("is_default").OrderAsc("created_at").Scan(&rows)
	if errors.Is(err, sql.ErrNoRows) {
		return []model.PrinterTemplate{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := make([]model.PrinterTemplate, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.toModel())
	}
	return out, nil
}

// SavePrinterTemplate 新增或更新一套模板；设为默认时同事务清掉该打印机其他默认。
func (r *MySQLRepository) SavePrinterTemplate(ctx context.Context, tenantID, storeID string, tpl model.PrinterTemplate) error {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if tpl.IsDefault {
			if _, err := tx.Model("printer_templates").Ctx(ctx).
				Where("tenant_id", tenantID).Where("store_id", storeID).Where("printer_id", tpl.PrinterID).
				Data(printerTemplateWrite{IsDefault: 0}).Update(); err != nil {
				return err
			}
		}
		_, err := tx.Model("printer_templates").Ctx(ctx).Data(printerTemplateWrite{
			ID: tpl.ID, TenantID: tenantID, StoreID: storeID, PrinterID: tpl.PrinterID,
			Name: tpl.Name, Content: tpl.Content, IsDefault: boolToInt(tpl.IsDefault),
		}).Save()
		return err
	})
}

// DeletePrinterTemplate 删除一套模板。
func (r *MySQLRepository) DeletePrinterTemplate(ctx context.Context, tenantID, storeID, printerID, templateID string) error {
	_, err := g.DB().Model("printer_templates").Ctx(ctx).
		Where("tenant_id", tenantID).Where("store_id", storeID).
		Where("printer_id", printerID).Where("id", templateID).Delete()
	return err
}

// DefaultPrinterTemplate 取某台打印机的默认模板内容，无则返回空串。
func (r *MySQLRepository) DefaultPrinterTemplate(ctx context.Context, tenantID, storeID, printerID string) (string, error) {
	var row struct {
		Content string `orm:"content"`
	}
	err := g.DB().Model("printer_templates").Ctx(ctx).
		Where("tenant_id", tenantID).Where("store_id", storeID).
		Where("printer_id", printerID).Where("is_default", 1).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return row.Content, nil
}

// ClaimDishTicketPrint 原子占用一张菜品单的打印标记：首次返回 true，
// 已打过返回 false（提交并支付订单结算时补打、与下单即打互斥防重复）。
func (r *MySQLRepository) ClaimDishTicketPrint(ctx context.Context, tenantID, storeID, orderID string, batchNo uint) (bool, error) {
	res, err := g.DB().Ctx(ctx).Exec(
		"INSERT IGNORE INTO order_print_marks (tenant_id, store_id, order_id, batch_no) VALUES (?,?,?,?)",
		tenantID, storeID, orderID, batchNo)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n == 1, nil
}
