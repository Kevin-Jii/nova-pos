package identity

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/oklog/ulid/v2"
)

var _ DictionaryManagementRepository = (*MySQLRepository)(nil)

type managedDictionaryTypeRow struct {
	ID, Code, Name, Remark string
	SortOrder, ItemCount   int
	Status                 uint
	CreatedAt, UpdatedAt   time.Time
}

type managedDictionaryItemRow struct {
	ID, TypeID, Code, Name, Value, Remark string
	SortOrder                             int
	Status                                uint
	CreatedAt, UpdatedAt                  time.Time
}

// ListDictionaryTypes 按关键字和状态分页查询租户下的字典类型。
func (r *MySQLRepository) ListDictionaryTypes(ctx context.Context, tenantID string, in ListManagedDictionaryTypesInput) (out model.ManagedDictionaryTypePage, err error) {
	where, args := " WHERE t.tenant_id=?", []any{tenantID}
	if in.Keyword != "" {
		where += " AND (t.code LIKE ? OR t.name LIKE ?)"
		keyword := "%" + escapeLike(in.Keyword) + "%"
		args = append(args, keyword, keyword)
	}
	if stored, ok := dictionaryStoredStatus(in.Status); ok {
		where += " AND t.status=?"
		args = append(args, stored)
	}
	var count struct{ Total int }
	if err = g.DB().GetScan(ctx, &count, "SELECT COUNT(*) total FROM dictionary_types t"+where, args...); err != nil {
		return out, gerror.Wrap(err, "统计数据字典类型")
	}
	args = append(args, in.PageSize, (in.Page-1)*in.PageSize)
	var rows []managedDictionaryTypeRow
	query := "SELECT t.id,t.code,t.name,t.sort_order,t.status,COALESCE(t.remark,'') remark,t.created_at,t.updated_at," +
		"(SELECT COUNT(*) FROM dictionary_items i WHERE i.tenant_id=t.tenant_id AND i.type_id=t.id) item_count " +
		"FROM dictionary_types t" + where + " ORDER BY t.sort_order ASC,t.name ASC,t.id ASC LIMIT ? OFFSET ?"
	if err = g.DB().GetScan(ctx, &rows, query, args...); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return out, gerror.Wrap(err, "查询数据字典类型")
	}
	out = model.ManagedDictionaryTypePage{Items: make([]model.ManagedDictionaryType, 0, len(rows)), Page: in.Page, PageSize: in.PageSize, Total: count.Total}
	for _, row := range rows {
		out.Items = append(out.Items, dictionaryTypeFromRow(row))
	}
	return out, nil
}

// GetDictionaryType 按 ID 查询字典类型，不存在时返回空。
func (r *MySQLRepository) GetDictionaryType(ctx context.Context, tenantID, typeID string) (*model.ManagedDictionaryType, error) {
	return getDictionaryType(ctx, g.DB(), tenantID, typeID, false)
}

// GetDictionaryTypeByCode 按编码查询字典类型，不存在时返回空。
func (r *MySQLRepository) GetDictionaryTypeByCode(ctx context.Context, tenantID, code string) (*model.ManagedDictionaryType, error) {
	var row managedDictionaryTypeRow
	err := g.DB().GetScan(ctx, &row, "SELECT t.id,t.code,t.name,t.sort_order,t.status,COALESCE(t.remark,'') remark,t.created_at,t.updated_at,"+
		"(SELECT COUNT(*) FROM dictionary_items i WHERE i.tenant_id=t.tenant_id AND i.type_id=t.id) item_count "+
		"FROM dictionary_types t WHERE t.tenant_id=? AND t.code=?", tenantID, code)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "按编码获取数据字典类型")
	}
	value := dictionaryTypeFromRow(row)
	return &value, nil
}

// CreateDictionaryType 在事务中写入字典类型并记审计。
func (r *MySQLRepository) CreateDictionaryType(ctx context.Context, actor ManagementActor, value model.ManagedDictionaryType, requestID string) (out *model.ManagedDictionaryType, err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var remark any
		if value.Remark != "" {
			remark = value.Remark
		}
		if _, e := tx.Ctx(ctx).Exec("INSERT INTO dictionary_types (id,tenant_id,code,name,sort_order,status,remark) VALUES (?,?,?,?,?,?,?)", value.ID, actor.TenantID, value.Code, value.Name, value.SortOrder, value.Status, remark); e != nil {
			return managementWriteError(e, "创建数据字典类型")
		}
		return insertDictionaryAudit(ctx, tx, actor, "dictionary.type.created", value.ID, requestID, nil, dictionaryTypeAuditData(value))
	})
	if err != nil {
		return nil, err
	}
	return r.GetDictionaryType(ctx, actor.TenantID, value.ID)
}

// UpdateDictionaryType 锁定字典类型后更新名称、排序和备注，并记审计。
func (r *MySQLRepository) UpdateDictionaryType(ctx context.Context, actor ManagementActor, typeID string, value model.ManagedDictionaryType, requestID string) (out *model.ManagedDictionaryType, err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, e := lockManagedDictionaryType(ctx, tx, actor.TenantID, typeID)
		if e != nil {
			return e
		}
		var remark any
		if value.Remark != "" {
			remark = value.Remark
		}
		if _, e = tx.Ctx(ctx).Exec("UPDATE dictionary_types SET name=?,sort_order=?,remark=? WHERE tenant_id=? AND id=?", value.Name, value.SortOrder, remark, actor.TenantID, typeID); e != nil {
			return managementWriteError(e, "更新数据字典类型")
		}
		after := before
		after.Name, after.SortOrder, after.Remark = value.Name, value.SortOrder, value.Remark
		return insertDictionaryAudit(ctx, tx, actor, "dictionary.type.updated", typeID, requestID, dictionaryTypeAuditData(before), dictionaryTypeAuditData(after))
	})
	if err != nil {
		return nil, err
	}
	return r.GetDictionaryType(ctx, actor.TenantID, typeID)
}

// SetDictionaryTypeStatus 锁定字典类型后更新启用状态，并记审计。
func (r *MySQLRepository) SetDictionaryTypeStatus(ctx context.Context, actor ManagementActor, typeID string, status uint, requestID string) (out *model.ManagedDictionaryType, err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, e := lockManagedDictionaryType(ctx, tx, actor.TenantID, typeID)
		if e != nil {
			return e
		}
		if before.Status == status {
			return insertDictionaryAudit(ctx, tx, actor, "dictionary.type.status.changed", typeID, requestID, dictionaryTypeAuditData(before), dictionaryTypeAuditData(before))
		}
		if _, e = tx.Ctx(ctx).Exec("UPDATE dictionary_types SET status=? WHERE tenant_id=? AND id=?", status, actor.TenantID, typeID); e != nil {
			return managementWriteError(e, "变更数据字典类型状态")
		}
		after := before
		after.Status = status
		return insertDictionaryAudit(ctx, tx, actor, "dictionary.type.status.changed", typeID, requestID, dictionaryTypeAuditData(before), dictionaryTypeAuditData(after))
	})
	if err != nil {
		return nil, err
	}
	return r.GetDictionaryType(ctx, actor.TenantID, typeID)
}

// DeleteDictionaryType 锁定字典类型后删除该记录，并记审计。
func (r *MySQLRepository) DeleteDictionaryType(ctx context.Context, actor ManagementActor, typeID, requestID string) error {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, e := lockManagedDictionaryType(ctx, tx, actor.TenantID, typeID)
		if e != nil {
			return e
		}
		if _, e = tx.Ctx(ctx).Exec("DELETE FROM dictionary_types WHERE tenant_id=? AND id=?", actor.TenantID, typeID); e != nil {
			return managementWriteError(e, "删除数据字典类型")
		}
		return insertDictionaryAudit(ctx, tx, actor, "dictionary.type.deleted", typeID, requestID, dictionaryTypeAuditData(before), nil)
	})
}

// CountDictionaryItems 统计指定字典类型下的字典项数量。
func (r *MySQLRepository) CountDictionaryItems(ctx context.Context, tenantID, typeID string) (int, error) {
	var row struct{ Total int }
	if err := g.DB().GetScan(ctx, &row, "SELECT COUNT(*) total FROM dictionary_items WHERE tenant_id=? AND type_id=?", tenantID, typeID); err != nil {
		return 0, gerror.Wrap(err, "统计数据字典项")
	}
	return row.Total, nil
}

// ListDictionaryItems 按关键字和状态分页查询指定类型下的字典项。
func (r *MySQLRepository) ListDictionaryItems(ctx context.Context, tenantID string, in ListManagedDictionaryItemsInput) (out model.ManagedDictionaryItemPage, err error) {
	where, args := " WHERE i.tenant_id=? AND i.type_id=?", []any{tenantID, in.TypeID}
	if in.Keyword != "" {
		where += " AND (i.code LIKE ? OR i.name LIKE ? OR i.value LIKE ?)"
		keyword := "%" + escapeLike(in.Keyword) + "%"
		args = append(args, keyword, keyword, keyword)
	}
	if stored, ok := dictionaryStoredStatus(in.Status); ok {
		where += " AND i.status=?"
		args = append(args, stored)
	}
	var count struct{ Total int }
	if err = g.DB().GetScan(ctx, &count, "SELECT COUNT(*) total FROM dictionary_items i"+where, args...); err != nil {
		return out, gerror.Wrap(err, "统计数据字典项")
	}
	args = append(args, in.PageSize, (in.Page-1)*in.PageSize)
	var rows []managedDictionaryItemRow
	query := "SELECT i.id,i.type_id,i.code,i.name,COALESCE(i.value,'') value,i.sort_order,i.status,COALESCE(i.remark,'') remark,i.created_at,i.updated_at " +
		"FROM dictionary_items i" + where + " ORDER BY i.sort_order ASC,i.name ASC,i.id ASC LIMIT ? OFFSET ?"
	if err = g.DB().GetScan(ctx, &rows, query, args...); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return out, gerror.Wrap(err, "查询数据字典项")
	}
	out = model.ManagedDictionaryItemPage{Items: make([]model.ManagedDictionaryItem, 0, len(rows)), Page: in.Page, PageSize: in.PageSize, Total: count.Total}
	for _, row := range rows {
		out.Items = append(out.Items, dictionaryItemFromRow(row))
	}
	return out, nil
}

// ListEnabledDictionaryItems 查询指定类型下全部启用的字典项，按排序号和名称排列。
func (r *MySQLRepository) ListEnabledDictionaryItems(ctx context.Context, tenantID, typeID string) ([]model.ManagedDictionaryItem, error) {
	var rows []managedDictionaryItemRow
	err := g.DB().GetScan(ctx, &rows, "SELECT i.id,i.type_id,i.code,i.name,COALESCE(i.value,'') value,i.sort_order,i.status,COALESCE(i.remark,'') remark,i.created_at,i.updated_at "+
		"FROM dictionary_items i WHERE i.tenant_id=? AND i.type_id=? AND i.status=? ORDER BY i.sort_order ASC,i.name ASC,i.id ASC", tenantID, typeID, DictionaryStatusEnabled)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Wrap(err, "查询启用数据字典项")
	}
	items := make([]model.ManagedDictionaryItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, dictionaryItemFromRow(row))
	}
	return items, nil
}

// GetDictionaryItem 按 ID 查询字典项，不存在时返回空。
func (r *MySQLRepository) GetDictionaryItem(ctx context.Context, tenantID, itemID string) (*model.ManagedDictionaryItem, error) {
	return getDictionaryItem(ctx, g.DB(), tenantID, itemID, false)
}

// GetDictionaryItemByCode 按类型和编码查询字典项，不存在时返回空。
func (r *MySQLRepository) GetDictionaryItemByCode(ctx context.Context, tenantID, typeID, code string) (*model.ManagedDictionaryItem, error) {
	var row managedDictionaryItemRow
	err := g.DB().GetScan(ctx, &row, "SELECT i.id,i.type_id,i.code,i.name,COALESCE(i.value,'') value,i.sort_order,i.status,COALESCE(i.remark,'') remark,i.created_at,i.updated_at "+
		"FROM dictionary_items i WHERE i.tenant_id=? AND i.type_id=? AND i.code=?", tenantID, typeID, code)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "按编码获取数据字典项")
	}
	value := dictionaryItemFromRow(row)
	return &value, nil
}

// CreateDictionaryItem 在事务中写入字典项并记审计。
func (r *MySQLRepository) CreateDictionaryItem(ctx context.Context, actor ManagementActor, value model.ManagedDictionaryItem, requestID string) (out *model.ManagedDictionaryItem, err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var itemValue, remark any
		if value.Value != "" {
			itemValue = value.Value
		}
		if value.Remark != "" {
			remark = value.Remark
		}
		if _, e := tx.Ctx(ctx).Exec("INSERT INTO dictionary_items (id,tenant_id,type_id,code,name,value,sort_order,status,remark) VALUES (?,?,?,?,?,?,?,?,?)", value.ID, actor.TenantID, value.TypeID, value.Code, value.Name, itemValue, value.SortOrder, value.Status, remark); e != nil {
			return managementWriteError(e, "创建数据字典项")
		}
		return insertDictionaryAudit(ctx, tx, actor, "dictionary.item.created", value.ID, requestID, nil, dictionaryItemAuditData(value))
	})
	if err != nil {
		return nil, err
	}
	return r.GetDictionaryItem(ctx, actor.TenantID, value.ID)
}

// UpdateDictionaryItem 锁定字典项后更新名称、取值、排序和备注，并记审计。
func (r *MySQLRepository) UpdateDictionaryItem(ctx context.Context, actor ManagementActor, itemID string, value model.ManagedDictionaryItem, requestID string) (out *model.ManagedDictionaryItem, err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, e := lockManagedDictionaryItem(ctx, tx, actor.TenantID, itemID)
		if e != nil {
			return e
		}
		var itemValue, remark any
		if value.Value != "" {
			itemValue = value.Value
		}
		if value.Remark != "" {
			remark = value.Remark
		}
		if _, e = tx.Ctx(ctx).Exec("UPDATE dictionary_items SET name=?,value=?,sort_order=?,remark=? WHERE tenant_id=? AND id=?", value.Name, itemValue, value.SortOrder, remark, actor.TenantID, itemID); e != nil {
			return managementWriteError(e, "更新数据字典项")
		}
		after := before
		after.Name, after.Value, after.SortOrder, after.Remark = value.Name, value.Value, value.SortOrder, value.Remark
		return insertDictionaryAudit(ctx, tx, actor, "dictionary.item.updated", itemID, requestID, dictionaryItemAuditData(before), dictionaryItemAuditData(after))
	})
	if err != nil {
		return nil, err
	}
	return r.GetDictionaryItem(ctx, actor.TenantID, itemID)
}

// SetDictionaryItemStatus 锁定字典项后更新启用状态，并记审计。
func (r *MySQLRepository) SetDictionaryItemStatus(ctx context.Context, actor ManagementActor, itemID string, status uint, requestID string) (out *model.ManagedDictionaryItem, err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, e := lockManagedDictionaryItem(ctx, tx, actor.TenantID, itemID)
		if e != nil {
			return e
		}
		if before.Status == status {
			return insertDictionaryAudit(ctx, tx, actor, "dictionary.item.status.changed", itemID, requestID, dictionaryItemAuditData(before), dictionaryItemAuditData(before))
		}
		if _, e = tx.Ctx(ctx).Exec("UPDATE dictionary_items SET status=? WHERE tenant_id=? AND id=?", status, actor.TenantID, itemID); e != nil {
			return managementWriteError(e, "变更数据字典项状态")
		}
		after := before
		after.Status = status
		return insertDictionaryAudit(ctx, tx, actor, "dictionary.item.status.changed", itemID, requestID, dictionaryItemAuditData(before), dictionaryItemAuditData(after))
	})
	if err != nil {
		return nil, err
	}
	return r.GetDictionaryItem(ctx, actor.TenantID, itemID)
}

// DeleteDictionaryItem 锁定字典项后删除该记录，并记审计。
func (r *MySQLRepository) DeleteDictionaryItem(ctx context.Context, actor ManagementActor, itemID, requestID string) error {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, e := lockManagedDictionaryItem(ctx, tx, actor.TenantID, itemID)
		if e != nil {
			return e
		}
		if _, e = tx.Ctx(ctx).Exec("DELETE FROM dictionary_items WHERE tenant_id=? AND id=?", actor.TenantID, itemID); e != nil {
			return managementWriteError(e, "删除数据字典项")
		}
		return insertDictionaryAudit(ctx, tx, actor, "dictionary.item.deleted", itemID, requestID, dictionaryItemAuditData(before), nil)
	})
}

// getDictionaryType 按 ID 查询字典类型，可选在事务中加锁。
func getDictionaryType(ctx context.Context, db any, tenantID, typeID string, lock bool) (*model.ManagedDictionaryType, error) {
	query := "SELECT t.id,t.code,t.name,t.sort_order,t.status,COALESCE(t.remark,'') remark,t.created_at,t.updated_at," +
		"(SELECT COUNT(*) FROM dictionary_items i WHERE i.tenant_id=t.tenant_id AND i.type_id=t.id) item_count " +
		"FROM dictionary_types t WHERE t.tenant_id=? AND t.id=?"
	if lock {
		query += " FOR UPDATE"
	}
	var row managedDictionaryTypeRow
	var err error
	switch q := db.(type) {
	case gdb.TX:
		err = q.Ctx(ctx).GetScan(&row, query, tenantID, typeID)
	default:
		err = g.DB().GetScan(ctx, &row, query, tenantID, typeID)
	}
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		if lock {
			return nil, fail(consts.CodeNotFound, "字典类型不存在")
		}
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "获取数据字典类型")
	}
	value := dictionaryTypeFromRow(row)
	return &value, nil
}

// getDictionaryItem 按 ID 查询字典项，可选在事务中加锁。
func getDictionaryItem(ctx context.Context, db any, tenantID, itemID string, lock bool) (*model.ManagedDictionaryItem, error) {
	query := "SELECT i.id,i.type_id,i.code,i.name,COALESCE(i.value,'') value,i.sort_order,i.status,COALESCE(i.remark,'') remark,i.created_at,i.updated_at FROM dictionary_items i WHERE i.tenant_id=? AND i.id=?"
	if lock {
		query += " FOR UPDATE"
	}
	var row managedDictionaryItemRow
	var err error
	switch q := db.(type) {
	case gdb.TX:
		err = q.Ctx(ctx).GetScan(&row, query, tenantID, itemID)
	default:
		err = g.DB().GetScan(ctx, &row, query, tenantID, itemID)
	}
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		if lock {
			return nil, fail(consts.CodeNotFound, "字典项不存在")
		}
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "获取数据字典项")
	}
	value := dictionaryItemFromRow(row)
	return &value, nil
}

// lockManagedDictionaryType 在事务中锁定并查询指定字典类型，不存在时返回未找到。
func lockManagedDictionaryType(ctx context.Context, tx gdb.TX, tenantID, typeID string) (model.ManagedDictionaryType, error) {
	item, err := getDictionaryType(ctx, tx, tenantID, typeID, true)
	if err != nil {
		return model.ManagedDictionaryType{}, err
	}
	return *item, nil
}

// lockManagedDictionaryItem 在事务中锁定并查询指定字典项，不存在时返回未找到。
func lockManagedDictionaryItem(ctx context.Context, tx gdb.TX, tenantID, itemID string) (model.ManagedDictionaryItem, error) {
	item, err := getDictionaryItem(ctx, tx, tenantID, itemID, true)
	if err != nil {
		return model.ManagedDictionaryItem{}, err
	}
	return *item, nil
}

// dictionaryTypeFromRow 把字典类型查询行转换为业务模型。
func dictionaryTypeFromRow(row managedDictionaryTypeRow) model.ManagedDictionaryType {
	return model.ManagedDictionaryType{
		ID: row.ID, Code: row.Code, Name: row.Name, SortOrder: row.SortOrder, Status: row.Status,
		Remark: row.Remark, ItemCount: row.ItemCount, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

// dictionaryItemFromRow 把字典项查询行转换为业务模型。
func dictionaryItemFromRow(row managedDictionaryItemRow) model.ManagedDictionaryItem {
	return model.ManagedDictionaryItem{
		ID: row.ID, TypeID: row.TypeID, Code: row.Code, Name: row.Name, Value: row.Value,
		SortOrder: row.SortOrder, Status: row.Status, Remark: row.Remark, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
}

type dictionaryTypeAuditPayload struct {
	Code      string `json:"code,omitempty"`
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
	Status    uint   `json:"status"`
	Remark    string `json:"remark,omitempty"`
}

type dictionaryItemAuditPayload struct {
	TypeID    string `json:"typeId,omitempty"`
	Code      string `json:"code,omitempty"`
	Name      string `json:"name"`
	Value     string `json:"value,omitempty"`
	SortOrder int    `json:"sortOrder"`
	Status    uint   `json:"status"`
	Remark    string `json:"remark,omitempty"`
}

// dictionaryTypeAuditData 构造字典类型审计所需的变更数据。
func dictionaryTypeAuditData(value model.ManagedDictionaryType) dictionaryTypeAuditPayload {
	return dictionaryTypeAuditPayload{Code: value.Code, Name: value.Name, SortOrder: value.SortOrder, Status: value.Status, Remark: value.Remark}
}

// dictionaryItemAuditData 构造字典项审计所需的变更数据。
func dictionaryItemAuditData(value model.ManagedDictionaryItem) dictionaryItemAuditPayload {
	return dictionaryItemAuditPayload{TypeID: value.TypeID, Code: value.Code, Name: value.Name, Value: value.Value, SortOrder: value.SortOrder, Status: value.Status, Remark: value.Remark}
}

// insertDictionaryAudit 写入数据字典管理审计事件。
func insertDictionaryAudit(ctx context.Context, tx gdb.TX, actor ManagementActor, action, resourceID, requestID string, before, after any) error {
	encode := func(v any) (any, error) {
		if v == nil {
			return nil, nil
		}
		b, err := json.Marshal(v)
		if err != nil {
			return nil, err
		}
		return string(b), nil
	}
	beforeJSON, err := encode(before)
	if err != nil {
		return gerror.Wrap(err, "编码数据字典审计变更前数据")
	}
	afterJSON, err := encode(after)
	if err != nil {
		return gerror.Wrap(err, "编码数据字典审计变更后数据")
	}
	var actorUserID, platformActorID any
	if actor.Platform {
		platformActorID = actor.UserID
	} else {
		actorUserID = actor.UserID
	}
	resourceType := "dictionary_type"
	if len(action) >= 16 && action[:16] == "dictionary.item." {
		resourceType = "dictionary_item"
	}
	_, err = tx.Ctx(ctx).Exec("INSERT INTO audit_events (id,tenant_id,store_id,actor_user_id,platform_actor_id,action,resource_type,resource_id,request_id,before_data,after_data) VALUES (?,?,NULL,?,?,?,?,?,?,?,?)", ulid.Make().String(), actor.TenantID, actorUserID, platformActorID, action, resourceType, resourceID, requestID, beforeJSON, afterJSON)
	return managementWriteError(err, "写入数据字典审计记录")
}

// dictionaryStoredStatus 把列表筛选状态映射为库中存储的启用或停用值。
func dictionaryStoredStatus(filter uint) (uint, bool) {
	switch filter {
	case dictionaryListStatusEnabled:
		return DictionaryStatusEnabled, true
	case dictionaryListStatusDisabled:
		return DictionaryStatusDisabled, true
	default:
		return 0, false
	}
}
