package printer

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"api-server/internal/consts"
	"api-server/internal/model"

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
		AutoPrintKitchen int `orm:"auto_print_kitchen"`
		AutoPrintReceipt int `orm:"auto_print_receipt"`
	}
	err := g.DB().Model("store_print_settings").Ctx(ctx).
		Where("tenant_id", tenantID).Where("store_id", storeID).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &model.StorePrintSettings{AutoPrintKitchen: row.AutoPrintKitchen == 1, AutoPrintReceipt: row.AutoPrintReceipt == 1}, nil
}

// printSettingsWrite 是 store_print_settings 的写入结构（主键 tenant_id + store_id，Save 时存在则更新）。
type printSettingsWrite struct {
	TenantID         string `json:"tenant_id"`
	StoreID          string `json:"store_id"`
	AutoPrintKitchen int    `json:"auto_print_kitchen"`
	AutoPrintReceipt int    `json:"auto_print_receipt"`
}

func (r *MySQLRepository) SavePrintSettings(ctx context.Context, tenantID, storeID string, settings model.StorePrintSettings) error {
	_, err := g.DB().Model("store_print_settings").Ctx(ctx).Data(printSettingsWrite{
		TenantID: tenantID, StoreID: storeID,
		AutoPrintKitchen: boolToInt(settings.AutoPrintKitchen), AutoPrintReceipt: boolToInt(settings.AutoPrintReceipt),
	}).Save()
	return err
}

func boolToInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
