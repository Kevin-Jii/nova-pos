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

// NewMySQLRepository 构造堂食模块的 MySQL 仓储。
func NewMySQLRepository() *MySQLRepository { return &MySQLRepository{} }

// ListAreas 按租户和门店查询就餐区域，并按排序号返回。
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
// CreateArea 在事务中写入就餐区域，若由平台管理员操作则同时记审计。
func (r *MySQLRepository) CreateArea(ctx context.Context, v model.DiningArea, platformAdminID string) error {
	return dao.DiningAreas.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		_, err := tx.Model(dao.DiningAreas.Table()).Safe().Ctx(ctx).Data(do.DiningAreas{Id: v.ID, TenantId: v.TenantID, StoreId: v.StoreID, Code: v.Code, Name: v.Name, SortOrder: v.SortOrder, Status: v.Status}).Insert()
		if err = diningWriteError(err, "写入就餐区域"); err != nil {
			return err
		}
		return insertPlatformDiningAudit(ctx, tx, platformAdminID, v.TenantID, "dining.area.create", "dining_area", v.ID, v.StoreID)
	})
}
// ListTables 查询桌台列表，并左连接当前开台会话及进行中订单数量。
func (r *MySQLRepository) ListTables(ctx context.Context, tenantID, storeID, areaID string) ([]model.DiningTable, error) {
	type row struct {
		ID, TenantID, StoreID, AreaID, Code, Name string
		Capacity                                  uint
		SortOrder                                 int
		Status                                    uint8
		QrToken                                   string `orm:"qr_token"`
		CreatedAt, UpdatedAt                      *gtime.Time
		SessionID                                 string      `orm:"session_id"`
		GuestCount                                uint        `orm:"guest_count"`
		ServiceMode                               string      `orm:"service_mode"`
		SessionStatus                             string      `orm:"session_status"`
		OpenedBy                                  string      `orm:"opened_by"`
		PlatformOpenedBy                          string      `orm:"platform_opened_by"`
		OpenedAt                                  *gtime.Time `orm:"opened_at"`
		Note                                      string
		CookingOrders                             int    `orm:"cooking_orders"`
		ReadyOrders                               int    `orm:"ready_orders"`
		ActiveOrderID                             string `orm:"active_order_id"`
		ActiveOrderTotal                          *int64 `orm:"active_order_total"`
		ActiveOrderStatus                         string `orm:"active_order_status"`
	}
	var rows []row
	query := "SELECT t.id,t.tenant_id,t.store_id,t.area_id,t.code,t.name,t.capacity,t.sort_order,t.status,t.qr_token,t.created_at,t.updated_at,s.id session_id,s.guest_count,s.service_mode,s.status session_status,s.opened_by,s.platform_opened_by,s.opened_at,s.note," +
		"COALESCE(agg.cooking_orders,0) cooking_orders,COALESCE(agg.ready_orders,0) ready_orders,active.id active_order_id,active.total_amount active_order_total,active.status active_order_status " +
		"FROM dining_tables t " +
		"LEFT JOIN dining_sessions s ON s.tenant_id=t.tenant_id AND s.store_id=t.store_id AND s.table_id=t.id AND s.status='open' " +
		"LEFT JOIN (SELECT dining_session_id, CAST(SUM(status IN ('draft','confirmed','preparing')) AS SIGNED) cooking_orders, CAST(SUM(status='ready') AS SIGNED) ready_orders FROM orders WHERE tenant_id=? AND store_id=? AND dining_session_id IS NOT NULL AND status IN ('draft','confirmed','preparing','ready') GROUP BY dining_session_id) agg ON agg.dining_session_id=s.id " +
		"LEFT JOIN (SELECT dining_session_id, id, total_amount, status FROM (SELECT dining_session_id, id, total_amount, status, ROW_NUMBER() OVER (PARTITION BY dining_session_id ORDER BY created_at, id) rn FROM orders WHERE tenant_id=? AND store_id=? AND dining_session_id IS NOT NULL AND status IN ('confirmed','preparing','ready')) ranked WHERE rn=1) active ON active.dining_session_id=s.id " +
		"WHERE t.tenant_id=? AND t.store_id=?"
	args := []any{tenantID, storeID, tenantID, storeID, tenantID, storeID}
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
		table := model.DiningTable{ID: v.ID, TenantID: v.TenantID, StoreID: v.StoreID, AreaID: v.AreaID, Code: v.Code, Name: v.Name, Capacity: v.Capacity, SortOrder: v.SortOrder, Status: v.Status, QrToken: v.QrToken, CreatedAt: toTime(v.CreatedAt), UpdatedAt: toTime(v.UpdatedAt)}
		if v.SessionID != "" {
			table.Occupied = true
			session := model.DiningSession{ID: v.SessionID, TenantID: v.TenantID, StoreID: v.StoreID, TableID: v.ID, GuestCount: v.GuestCount, ServiceMode: v.ServiceMode, Status: v.SessionStatus, OpenedBy: v.OpenedBy, PlatformOpenedBy: v.PlatformOpenedBy, OpenedAt: toTime(v.OpenedAt), Note: v.Note, CookingOrderCount: v.CookingOrders, ReadyOrderCount: v.ReadyOrders, ActiveOrderID: v.ActiveOrderID, ActiveOrderStatus: v.ActiveOrderStatus}
			if v.ActiveOrderTotal != nil {
				session.ActiveOrderTotal = *v.ActiveOrderTotal
			}
			table.OpenSession = &session
		}
		out = append(out, table)
	}
	return out, nil
}
// CreateKindTable 在事务中确保类型区域存在，按已占用编号生成下一张该类型桌台并写入。
func (r *MySQLRepository) CreateKindTable(ctx context.Context, v model.DiningTable, kind, platformAdminID string) (model.DiningTable, error) {
	spec, ok := tableKindByCode[kind]
	if !ok {
		return model.DiningTable{}, fail(consts.CodeInvalidRequest, "请选择大厅、包厢或打包")
	}
	err := dao.DiningTables.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		areaID, err := ensureKindArea(ctx, tx, v.TenantID, v.StoreID, spec, platformAdminID)
		if err != nil {
			return err
		}
		var rows []struct {
			Code string
			Name string
		}
		if err = tx.Ctx(ctx).GetScan(&rows, "SELECT code,name FROM dining_tables WHERE tenant_id=? AND store_id=? FOR UPDATE", v.TenantID, v.StoreID); err != nil {
			return gerror.Wrap(err, "锁定餐桌编号")
		}
		taken := make([]string, 0, len(rows)*2)
		for _, row := range rows {
			taken = append(taken, row.Code, row.Name)
		}
		label, sortOrder, err := nextKindLabel(kind, taken)
		if err != nil {
			return err
		}
		v.AreaID, v.Code, v.Name, v.SortOrder = areaID, label, label, sortOrder
		token := v.QrToken
		if token == "" {
			token, err = newTableQRToken()
			if err != nil {
				return gerror.Wrap(err, "生成桌码")
			}
			v.QrToken = token
		}
		_, err = tx.Ctx(ctx).Exec("INSERT INTO dining_tables (id,tenant_id,store_id,area_id,code,name,capacity,sort_order,status,qr_token) VALUES (?,?,?,?,?,?,?,?,?,?)", v.ID, v.TenantID, v.StoreID, v.AreaID, v.Code, v.Name, v.Capacity, v.SortOrder, v.Status, token)
		if err = diningWriteError(err, "写入餐桌"); err != nil {
			return err
		}
		return insertPlatformDiningAudit(ctx, tx, platformAdminID, v.TenantID, "dining.table.create", "dining_table", v.ID, v.StoreID)
	})
	if err != nil {
		return model.DiningTable{}, err
	}
	return v, nil
}
// ensureKindArea 锁定或创建指定类型的就餐区域，已停用则重新启用。
func ensureKindArea(ctx context.Context, tx gdb.TX, tenantID, storeID string, spec tableKindSpec, platformAdminID string) (string, error) {
	var area struct {
		ID     string
		Status uint8
	}
	err := tx.Ctx(ctx).GetScan(&area, "SELECT id,status FROM dining_areas WHERE tenant_id=? AND store_id=? AND code=? FOR UPDATE", tenantID, storeID, spec.areaCode)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", gerror.Wrap(err, "锁定就餐区域")
	}
	if area.ID != "" {
		if area.Status != model.DiningStatusActive {
			if _, err = tx.Ctx(ctx).Exec("UPDATE dining_areas SET status=? WHERE tenant_id=? AND store_id=? AND id=?", model.DiningStatusActive, tenantID, storeID, area.ID); err != nil {
				return "", gerror.Wrap(err, "启用就餐区域")
			}
		}
		return area.ID, nil
	}
	areaID := ulid.Make().String()
	_, err = tx.Ctx(ctx).Exec("INSERT INTO dining_areas (id,tenant_id,store_id,code,name,sort_order,status) VALUES (?,?,?,?,?,?,?)", areaID, tenantID, storeID, spec.areaCode, spec.areaName, spec.areaSort, model.DiningStatusActive)
	if err = diningWriteError(err, "写入就餐区域"); err != nil {
		return "", err
	}
	if err = insertPlatformDiningAudit(ctx, tx, platformAdminID, tenantID, "dining.area.create", "dining_area", areaID, storeID); err != nil {
		return "", err
	}
	return areaID, nil
}
// CreateTable 校验区域存在且启用后写入桌台；桌码为空时自动生成，平台操作会记审计。
func (r *MySQLRepository) CreateTable(ctx context.Context, v model.DiningTable, platformAdminID string) error {
	return dao.DiningTables.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var area struct {
			Status uint8 `orm:"status"`
		}
		err := tx.Ctx(ctx).GetScan(&area, "SELECT status FROM dining_areas WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", v.TenantID, v.StoreID, v.AreaID)
		if errors.Is(err, sql.ErrNoRows) || area.Status == 0 {
			return fail(consts.CodeNotFound, "未找到就餐区域")
		}
		if err != nil {
			return gerror.Wrap(err, "锁定就餐区域")
		}
		if area.Status != model.DiningStatusActive {
			return fail(consts.CodeConflict, "就餐区域已禁用")
		}
		token := v.QrToken
		if token == "" {
			token, err = newTableQRToken()
			if err != nil {
				return gerror.Wrap(err, "生成桌码")
			}
		}
		_, err = tx.Ctx(ctx).Exec("INSERT INTO dining_tables (id,tenant_id,store_id,area_id,code,name,capacity,sort_order,status,qr_token) VALUES (?,?,?,?,?,?,?,?,?,?)", v.ID, v.TenantID, v.StoreID, v.AreaID, v.Code, v.Name, v.Capacity, v.SortOrder, v.Status, token)
		if err = diningWriteError(err, "写入餐桌"); err != nil {
			return err
		}
		return insertPlatformDiningAudit(ctx, tx, platformAdminID, v.TenantID, "dining.table.create", "dining_table", v.ID, v.StoreID)
	})
}
// OpenSession 锁定桌台和区域并开启就餐会话；桌台或区域停用时拒绝，空的操作者 ID 写入 SQL NULL。
func (r *MySQLRepository) OpenSession(ctx context.Context, v model.DiningSession) error {
	return dao.DiningSessions.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var tableRow struct {
			Status     uint8 `orm:"status"`
			AreaStatus uint8 `orm:"area_status"`
		}
		err := tx.Ctx(ctx).GetScan(&tableRow, "SELECT t.status,a.status area_status FROM dining_tables t JOIN dining_areas a ON a.tenant_id=t.tenant_id AND a.store_id=t.store_id AND a.id=t.area_id WHERE t.tenant_id=? AND t.store_id=? AND t.id=? FOR UPDATE", v.TenantID, v.StoreID, v.TableID)
		if errors.Is(err, sql.ErrNoRows) || tableRow.Status == 0 {
			return fail(consts.CodeNotFound, "未找到餐桌")
		}
		if err != nil {
			return gerror.Wrap(err, "锁定餐桌")
		}
		if tableRow.Status != model.DiningStatusActive || tableRow.AreaStatus != model.DiningStatusActive {
			return fail(consts.CodeConflict, "餐桌或所属区域已禁用")
		}
		mode := v.ServiceMode
		if mode == "" {
			mode = model.DiningServiceDineIn
		}
		// 显式列按设计省略生成列 active_table_id；两类 actor 中空值必须写 SQL NULL。
		_, err = tx.Ctx(ctx).Exec("INSERT INTO dining_sessions (id,tenant_id,store_id,table_id,guest_count,service_mode,status,opened_by,platform_opened_by,opened_at,note) VALUES (?,?,?,?,?,?,?,?,?,?,?)", v.ID, v.TenantID, v.StoreID, v.TableID, v.GuestCount, mode, v.Status, nullableID(v.OpenedBy), nullableID(v.PlatformOpenedBy), v.OpenedAt, v.Note)
		if err = diningWriteError(err, "写入就餐会话"); err != nil {
			return err
		}
		return insertPlatformDiningAudit(ctx, tx, v.PlatformOpenedBy, v.TenantID, "dining.session.open", "dining_session", v.ID, v.StoreID)
	})
}
// CloseSession 锁定开放会话及其未完成订单后关台；会话不存在或未开启时返回相应错误。
func (r *MySQLRepository) CloseSession(ctx context.Context, tenantID, storeID, sessionID, closedBy, platformClosedBy string, closedAt time.Time) (out *model.DiningSession, err error) {
	err = dao.DiningSessions.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var row struct {
			ID, TenantID, StoreID, TableID string
			GuestCount                     uint
			ServiceMode                    string `orm:"service_mode"`
			Status, OpenedBy               string
			PlatformOpenedBy               string `orm:"platform_opened_by"`
			OpenedAt                       *gtime.Time
			ClosedBy                       string
			ClosedAt                       *gtime.Time
			Note                           string
		}
		e := tx.Ctx(ctx).GetScan(&row, "SELECT id,tenant_id,store_id,table_id,guest_count,service_mode,status,opened_by,platform_opened_by,opened_at,closed_by,closed_at,note FROM dining_sessions WHERE tenant_id=? AND store_id=? AND id=? FOR UPDATE", tenantID, storeID, sessionID)
		if errors.Is(e, sql.ErrNoRows) || row.ID == "" {
			return fail(consts.CodeNotFound, "未找到就餐会话")
		}
		if e != nil {
			return gerror.Wrap(e, "锁定就餐会话")
		}
		if row.Status != model.DiningSessionOpen {
			return fail(consts.CodeConflict, "就餐会话未处于开启状态")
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
			return fail(consts.CodeConflict, "就餐会话仍有进行中的订单")
		}
		_, e = tx.Model(dao.DiningSessions.Table()).Safe().Ctx(ctx).Where(do.DiningSessions{TenantId: tenantID, StoreId: storeID, Id: sessionID}).Data(g.Map{"status": model.DiningSessionClosed, "closed_by": nullableID(closedBy), "platform_closed_by": nullableID(platformClosedBy), "closed_at": gtime.New(closedAt)}).Update()
		if e != nil {
			return diningWriteError(e, "更新就餐会话")
		}
		if e = insertPlatformDiningAudit(ctx, tx, platformClosedBy, tenantID, "dining.session.close", "dining_session", sessionID, storeID); e != nil {
			return e
		}
		out = &model.DiningSession{ID: row.ID, TenantID: row.TenantID, StoreID: row.StoreID, TableID: row.TableID, GuestCount: row.GuestCount, ServiceMode: row.ServiceMode, Status: model.DiningSessionClosed, OpenedBy: row.OpenedBy, PlatformOpenedBy: row.PlatformOpenedBy, OpenedAt: toTime(row.OpenedAt), ClosedBy: closedBy, PlatformClosedBy: platformClosedBy, ClosedAt: &closedAt, Note: row.Note}
		return nil
	})
	return
}
// insertPlatformDiningAudit 当存在平台管理员 ID 时写入平台堂食审计事件，否则跳过。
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

// nullableID 空字符串转为 SQL NULL，否则返回原 ID。
func nullableID(value string) any {
	if value == "" {
		return nil
	}
	return value
}

// diningWriteError 把 MySQL 唯一冲突、外键和检查约束等错误映射为对应业务错误码。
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
// toTime 把 GoFrame 时间指针转为 time.Time，空指针返回零值。
func toTime(v *gtime.Time) time.Time {
	if v == nil {
		return time.Time{}
	}
	return v.Time
}
