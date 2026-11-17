package dining

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"

	mysqlDriver "github.com/go-sql-driver/mysql"
	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/oklog/ulid/v2"
)

type MySQLRepository struct{}

func NewMySQLRepository() *MySQLRepository { return &MySQLRepository{} }

func (r *MySQLRepository) ListAreas(ctx context.Context, tenantID, storeID string) ([]model.DiningArea, error) {
	var rows []struct {
		ID, TenantID, StoreID, Code, Name string
		SortOrder                         int
		Status                            uint8
		CreatedAt, UpdatedAt              *gtime.Time
	}
	err := dao.DiningAreas.Ctx(ctx).Fields("id,tenant_id,store_id,code,name,sort_order,status,created_at,updated_at").Where(do.DiningAreas{TenantId: tenantID, StoreId: storeID}).Order("sort_order ASC,id ASC").Scan(&rows)
	if err != nil {
		return nil, gerror.Wrap(err, "查询就餐区域")
	}
	out := make([]model.DiningArea, 0, len(rows))
	for _, v := range rows {
		out = append(out, model.DiningArea{ID: v.ID, TenantID: v.TenantID, StoreID: v.StoreID, Code: v.Code, Name: v.Name, SortOrder: v.SortOrder, Status: v.Status, CreatedAt: toTime(v.CreatedAt), UpdatedAt: toTime(v.UpdatedAt)})
	}
	return out, nil
}
func (r *MySQLRepository) CreateArea(ctx context.Context, v model.DiningArea, platformAdminID string) error {
	return dao.DiningAreas.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err := tx.Model(dao.DiningAreas.Table()).Safe().Ctx(ctx).Data(do.DiningAreas{Id: v.ID, TenantId: v.TenantID, StoreId: v.StoreID, Code: v.Code, Name: v.Name, SortOrder: v.SortOrder, Status: v.Status}).Insert()
		if err = diningWriteError(err, "写入就餐区域"); err != nil {
			return err
		}
		return insertPlatformDiningAudit(ctx, tx, platformAdminID, v.TenantID, "dining.area.create", "dining_area", v.ID, v.StoreID)
	})
}
func (r *MySQLRepository) ListTables(ctx context.Context, tenantID, storeID, areaID string) ([]model.DiningTable, error) {
	type row struct {
		ID, TenantID, StoreID, AreaID, Code, Name string
		Capacity                                  uint
		SortOrder                                 int
		Status                                    uint8
		CreatedAt, UpdatedAt                      *gtime.Time
		SessionID                                 string      `orm:"session_id"`
		GuestCount                                uint        `orm:"guest_count"`
		SessionStatus                             string      `orm:"session_status"`
		OpenedBy                                  string      `orm:"opened_by"`
		PlatformOpenedBy                          string      `orm:"platform_opened_by"`
		OpenedAt                                  *gtime.Time `orm:"opened_at"`
		Note                                      string
	}
	var rows []row
	query := "SELECT t.id,t.tenant_id,t.store_id,t.area_id,t.code,t.name,t.capacity,t.sort_order,t.status,t.created_at,t.updated_at,s.id session_id,s.guest_count,s.status session_status,s.opened_by,s.platform_opened_by,s.opened_at,s.note FROM dining_tables t LEFT JOIN dining_sessions s ON s.tenant_id=t.tenant_id AND s.store_id=t.store_id AND s.table_id=t.id AND s.status='open' WHERE t.tenant_id=? AND t.store_id=?"
	args := []any{tenantID, storeID}
	if areaID != "" {
		query += " AND t.area_id=?"
		args = append(args, areaID)
	}
	query += " ORDER BY t.sort_order ASC,t.id ASC"
	if err := g.DB().GetScan(ctx, &rows, query, args...); err != nil {
		return nil, gerror.Wrap(err, "查询餐桌")
	}
	out := make([]model.DiningTable, 0, len(rows))
	for _, v := range rows {
		table := model.DiningTable{ID: v.ID, TenantID: v.TenantID, StoreID: v.StoreID, AreaID: v.AreaID, Code: v.Code, Name: v.Name, Capacity: v.Capacity, SortOrder: v.SortOrder, Status: v.Status, CreatedAt: toTime(v.CreatedAt), UpdatedAt: toTime(v.UpdatedAt)}
		if v.SessionID != "" {
			table.Occupied = true
			table.OpenSession = &model.DiningSession{ID: v.SessionID, TenantID: v.TenantID, StoreID: v.StoreID, TableID: v.ID, GuestCount: v.GuestCount, Status: v.SessionStatus, OpenedBy: v.OpenedBy, PlatformOpenedBy: v.PlatformOpenedBy, OpenedAt: toTime(v.OpenedAt), Note: v.Note}
		}
		out = append(out, table)
	}
	return out, nil
}
func (r *MySQLRepository) CreateTable(ctx context.Context, v model.DiningTable, platformAdminID string) error {
	return dao.DiningTables.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var area struct {
			Status uint8 `orm:"status"`
		}
		err := tx.Ctx(ctx).GetScan(&area, "SELECT status FROM dining_areas WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", v.TenantID, v.StoreID, v.AreaID)
		if errors.Is(err, sql.ErrNoRows) || area.Status == 0 {
			return gerror.NewCode(consts.CodeNotFound, "未找到就餐区域")
		}
		if err != nil {
			return gerror.Wrap(err, "锁定就餐区域")
		}
		if area.Status != model.DiningStatusActive {
			return gerror.NewCode(consts.CodeConflict, "就餐区域已禁用")
		}
		_, err = tx.Model(dao.DiningTables.Table()).Safe().Ctx(ctx).Data(do.DiningTables{Id: v.ID, TenantId: v.TenantID, StoreId: v.StoreID, AreaId: v.AreaID, Code: v.Code, Name: v.Name, Capacity: v.Capacity, SortOrder: v.SortOrder, Status: v.Status}).Insert()
		if err = diningWriteError(err, "写入餐桌"); err != nil {
			return err
		}
		return insertPlatformDiningAudit(ctx, tx, platformAdminID, v.TenantID, "dining.table.create", "dining_table", v.ID, v.StoreID)
	})
}
func (r *MySQLRepository) OpenSession(ctx context.Context, v model.DiningSession) error {
	return dao.DiningSessions.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var tableRow struct {
			Status     uint8 `orm:"status"`
			AreaStatus uint8 `orm:"area_status"`
		}
		err := tx.Ctx(ctx).GetScan(&tableRow, "SELECT t.status,a.status area_status FROM dining_tables t JOIN dining_areas a ON a.tenant_id=t.tenant_id AND a.store_id=t.store_id AND a.id=t.area_id WHERE t.tenant_id=? AND t.store_id=? AND t.id=? FOR UPDATE", v.TenantID, v.StoreID, v.TableID)
		if errors.Is(err, sql.ErrNoRows) || tableRow.Status == 0 {
			return gerror.NewCode(consts.CodeNotFound, "未找到餐桌")
		}
		if err != nil {
			return gerror.Wrap(err, "锁定餐桌")
		}
		if tableRow.Status != model.DiningStatusActive || tableRow.AreaStatus != model.DiningStatusActive {
			return gerror.NewCode(consts.CodeConflict, "餐桌或所属区域已禁用")
		}
		// 显式列按设计省略生成列 active_table_id；两类 actor 中空值必须写 SQL NULL。
		_, err = tx.Ctx(ctx).Exec("INSERT INTO dining_sessions (id,tenant_id,store_id,table_id,guest_count,status,opened_by,platform_opened_by,opened_at,note) VALUES (?,?,?,?,?,?,?,?,?,?)", v.ID, v.TenantID, v.StoreID, v.TableID, v.GuestCount, v.Status, nullableID(v.OpenedBy), nullableID(v.PlatformOpenedBy), v.OpenedAt, v.Note)
		if err = diningWriteError(err, "写入就餐会话"); err != nil {
			return err
		}
		return insertPlatformDiningAudit(ctx, tx, v.PlatformOpenedBy, v.TenantID, "dining.session.open", "dining_session", v.ID, v.StoreID)
	})
}
func (r *MySQLRepository) CloseSession(ctx context.Context, tenantID, storeID, sessionID, closedBy, platformClosedBy string, closedAt time.Time) (out *model.DiningSession, err error) {
	err = dao.DiningSessions.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var row struct {
			ID, TenantID, StoreID, TableID string
			GuestCount                     uint
			Status, OpenedBy               string
			PlatformOpenedBy               string `orm:"platform_opened_by"`
			OpenedAt                       *gtime.Time
			ClosedBy                       string
			ClosedAt                       *gtime.Time
			Note                           string
		}
		e := tx.Ctx(ctx).GetScan(&row, "SELECT id,tenant_id,store_id,table_id,guest_count,status,opened_by,platform_opened_by,opened_at,closed_by,closed_at,note FROM dining_sessions WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", tenantID, storeID, sessionID)
		if errors.Is(e, sql.ErrNoRows) || row.ID == "" {
			return gerror.NewCode(consts.CodeNotFound, "未找到就餐会话")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定就餐会话")
		}
		if row.Status != model.DiningSessionOpen {
			return gerror.NewCode(consts.CodeConflict, "就餐会话未处于开启状态")
		}
		// 释放餐桌前先锁定有效订单，使关闭操作与后续订单状态转换串行执行，并防止新会话与尚有未完成工作的
		// 旧会话共用餐桌。
		var activeOrders []struct {
			ID string `orm:"id"`
		}
		e = tx.Ctx(ctx).GetScan(&activeOrders, "SELECT id FROM orders WHERE tenant_id=? AND store_id=? AND dining_session_id=? AND status IN ('draft','confirmed','preparing','ready') FOR UPDATE", tenantID, storeID, sessionID)
		if e != nil && !errors.Is(e, sql.ErrNoRows) {
			return gerror.Wrap(e, "锁定就餐会话进行中的订单")
		}
		if len(activeOrders) != 0 {
			return gerror.NewCode(consts.CodeConflict, "就餐会话仍有进行中的订单")
		}
		_, e = tx.Model(dao.DiningSessions.Table()).Safe().Ctx(ctx).Where(do.DiningSessions{TenantId: tenantID, StoreId: storeID, Id: sessionID}).Data(g.Map{"status": model.DiningSessionClosed, "closed_by": nullableID(closedBy), "platform_closed_by": nullableID(platformClosedBy), "closed_at": gtime.New(closedAt)}).Update()
		if e != nil {
			return diningWriteError(e, "更新就餐会话")
		}
		if e = insertPlatformDiningAudit(ctx, tx, platformClosedBy, tenantID, "dining.session.close", "dining_session", sessionID, storeID); e != nil {
			return e
		}
		out = &model.DiningSession{ID: row.ID, TenantID: row.TenantID, StoreID: row.StoreID, TableID: row.TableID, GuestCount: row.GuestCount, Status: model.DiningSessionClosed, OpenedBy: row.OpenedBy, PlatformOpenedBy: row.PlatformOpenedBy, OpenedAt: toTime(row.OpenedAt), ClosedBy: closedBy, PlatformClosedBy: platformClosedBy, ClosedAt: &closedAt, Note: row.Note}
		return nil
	})
	return
}
func insertPlatformDiningAudit(ctx context.Context, tx gdb.TX, platformAdminID, tenantID, action, resourceType, resourceID, storeID string) error {
	if platformAdminID == "" {
		return nil
	}
	_, err := tx.Ctx(ctx).Exec(
		"INSERT INTO platform_audit_events (id,platform_admin_id,target_tenant_id,action,resource_type,resource_id,details) VALUES (?,?,?,?,?,?,JSON_OBJECT('storeId',?))",
		ulid.Make().String(), platformAdminID, tenantID, action, resourceType, resourceID, storeID,
	)
	return diningWriteError(err, "写入平台堂食审计")
}

func nullableID(value string) any {
	if value == "" {
		return nil
	}
	return value
}

func diningWriteError(err error, message string) error {
	if err == nil {
		return nil
	}
	var my *mysqlDriver.MySQLError
	if errors.As(err, &my) {
		switch my.Number {
		case 1062:
			return gerror.WrapCode(consts.CodeConflict, err, message)
		case 1451, 1452:
			return gerror.WrapCode(consts.CodeNotFound, err, message)
		case 3819:
			return gerror.WrapCode(consts.CodeInvalidRequest, err, message)
		}
	}
	return gerror.Wrap(err, message)
}
func toTime(v *gtime.Time) time.Time {
	if v == nil {
		return time.Time{}
	}
	return v.Time
}
