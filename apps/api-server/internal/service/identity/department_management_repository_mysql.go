package identity

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/oklog/ulid/v2"
)

var _ DepartmentManagementRepository = (*MySQLRepository)(nil)

type managedDepartmentRow struct {
	ID, ParentID, Code, Name, Remark string
	SortOrder                        int
	Status                           uint
	CreatedAt, UpdatedAt             time.Time
}

func (r *MySQLRepository) ListDepartments(ctx context.Context, tenantID string) ([]model.ManagedDepartment, error) {
	var rows []managedDepartmentRow
	err := g.DB().GetScan(ctx, &rows, "SELECT id,COALESCE(parent_id,'') parent_id,code,name,sort_order,status,COALESCE(remark,'') remark,created_at,updated_at FROM departments WHERE tenant_id=? ORDER BY sort_order ASC,name ASC,id ASC", tenantID)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, gerror.Wrap(err, "查询组织部门")
	}
	items := make([]model.ManagedDepartment, 0, len(rows))
	for _, row := range rows {
		items = append(items, departmentFromRow(row))
	}
	return items, nil
}

func (r *MySQLRepository) GetDepartment(ctx context.Context, tenantID, departmentID string) (*model.ManagedDepartment, error) {
	var row managedDepartmentRow
	err := g.DB().GetScan(ctx, &row, "SELECT id,COALESCE(parent_id,'') parent_id,code,name,sort_order,status,COALESCE(remark,'') remark,created_at,updated_at FROM departments WHERE tenant_id=? AND id=?", tenantID, departmentID)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "获取组织部门")
	}
	value := departmentFromRow(row)
	return &value, nil
}

func (r *MySQLRepository) CreateDepartment(ctx context.Context, actor ManagementActor, value model.ManagedDepartment, requestID string) (out *model.ManagedDepartment, err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		code, e := nextDepartmentCode(ctx, tx, actor.TenantID)
		if e != nil {
			return e
		}
		value.Code = code
		var parent, remark any
		if value.ParentID != "" {
			parent = value.ParentID
		}
		if value.Remark != "" {
			remark = value.Remark
		}
		if _, e = tx.Ctx(ctx).Exec("INSERT INTO departments (id,tenant_id,parent_id,code,name,sort_order,status,remark) VALUES (?,?,?,?,?,?,?,?)", value.ID, actor.TenantID, parent, value.Code, value.Name, value.SortOrder, value.Status, remark); e != nil {
			return managementWriteError(e, "创建组织部门")
		}
		return insertDepartmentAudit(ctx, tx, actor, "department.created", value.ID, requestID, nil, departmentAuditData(value))
	})
	if err != nil {
		return nil, err
	}
	return r.GetDepartment(ctx, actor.TenantID, value.ID)
}

func (r *MySQLRepository) UpdateDepartment(ctx context.Context, actor ManagementActor, tenantID, departmentID string, value model.ManagedDepartment, requestID string) (out *model.ManagedDepartment, err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, e := lockManagedDepartment(ctx, tx, tenantID, departmentID)
		if e != nil {
			return e
		}
		var parent, remark any
		if value.ParentID != "" {
			parent = value.ParentID
		}
		if value.Remark != "" {
			remark = value.Remark
		}
		if _, e = tx.Ctx(ctx).Exec("UPDATE departments SET parent_id=?,name=?,sort_order=?,remark=? WHERE tenant_id=? AND id=?", parent, value.Name, value.SortOrder, remark, tenantID, departmentID); e != nil {
			return managementWriteError(e, "更新组织部门")
		}
		after := before
		after.ParentID, after.Name, after.SortOrder, after.Remark = value.ParentID, value.Name, value.SortOrder, value.Remark
		return insertDepartmentAudit(ctx, tx, actor, "department.updated", departmentID, requestID, departmentAuditData(before), departmentAuditData(after))
	})
	if err != nil {
		return nil, err
	}
	return r.GetDepartment(ctx, tenantID, departmentID)
}

func (r *MySQLRepository) SetDepartmentStatus(ctx context.Context, actor ManagementActor, tenantID, departmentID string, status uint, requestID string) (out *model.ManagedDepartment, err error) {
	err = g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, e := lockManagedDepartment(ctx, tx, tenantID, departmentID)
		if e != nil {
			return e
		}
		if before.Status == status {
			return insertDepartmentAudit(ctx, tx, actor, "department.status.changed", departmentID, requestID, departmentAuditData(before), departmentAuditData(before))
		}
		if _, e = tx.Ctx(ctx).Exec("UPDATE departments SET status=? WHERE tenant_id=? AND id=?", status, tenantID, departmentID); e != nil {
			return managementWriteError(e, "变更组织部门状态")
		}
		after := before
		after.Status = status
		return insertDepartmentAudit(ctx, tx, actor, "department.status.changed", departmentID, requestID, departmentAuditData(before), departmentAuditData(after))
	})
	if err != nil {
		return nil, err
	}
	return r.GetDepartment(ctx, tenantID, departmentID)
}

func (r *MySQLRepository) DeleteDepartment(ctx context.Context, actor ManagementActor, tenantID, departmentID, requestID string) error {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, e := lockManagedDepartment(ctx, tx, tenantID, departmentID)
		if e != nil {
			return e
		}
		if _, e = tx.Ctx(ctx).Exec("DELETE FROM departments WHERE tenant_id=? AND id=?", tenantID, departmentID); e != nil {
			return managementWriteError(e, "删除组织部门")
		}
		return insertDepartmentAudit(ctx, tx, actor, "department.deleted", departmentID, requestID, departmentAuditData(before), nil)
	})
}

func (r *MySQLRepository) NextDepartmentCode(ctx context.Context, tenantID string) (string, error) {
	return nextDepartmentCode(ctx, g.DB(), tenantID)
}

func (r *MySQLRepository) CountDepartmentChildren(ctx context.Context, tenantID, departmentID string) (int, error) {
	return countDepartments(ctx, "SELECT COUNT(*) total FROM departments WHERE tenant_id=? AND parent_id=?", tenantID, departmentID)
}

func (r *MySQLRepository) CountEnabledDepartmentChildren(ctx context.Context, tenantID, departmentID string) (int, error) {
	return countDepartments(ctx, "SELECT COUNT(*) total FROM departments WHERE tenant_id=? AND parent_id=? AND status=?", tenantID, departmentID, DepartmentStatusEnabled)
}

func (r *MySQLRepository) CountDepartmentUsers(ctx context.Context, tenantID, departmentID string) (int, error) {
	return countDepartments(ctx, "SELECT COUNT(*) total FROM users WHERE tenant_id=? AND department_id=?", tenantID, departmentID)
}

func nextDepartmentCode(ctx context.Context, db any, tenantID string) (string, error) {
	var codes []string
	var err error
	switch q := db.(type) {
	case gdb.TX:
		err = q.Ctx(ctx).GetScan(&codes, "SELECT code FROM departments WHERE tenant_id=? AND code LIKE 'DEP%'", tenantID)
	default:
		err = g.DB().GetScan(ctx, &codes, "SELECT code FROM departments WHERE tenant_id=? AND code LIKE 'DEP%'", tenantID)
	}
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return "", gerror.Wrap(err, "生成部门编码")
	}
	max := 0
	for _, code := range codes {
		if !strings.HasPrefix(code, "DEP") {
			continue
		}
		n, convErr := strconv.Atoi(code[3:])
		if convErr == nil && n > max {
			max = n
		}
	}
	return fmt.Sprintf("DEP%04d", max+1), nil
}

func countDepartments(ctx context.Context, query string, args ...any) (int, error) {
	var row struct{ Total int }
	if err := g.DB().GetScan(ctx, &row, query, args...); err != nil {
		return 0, gerror.Wrap(err, "统计组织部门引用")
	}
	return row.Total, nil
}

func lockManagedDepartment(ctx context.Context, tx gdb.TX, tenantID, departmentID string) (model.ManagedDepartment, error) {
	var row managedDepartmentRow
	err := tx.Ctx(ctx).GetScan(&row, "SELECT id,COALESCE(parent_id,'') parent_id,code,name,sort_order,status,COALESCE(remark,'') remark,created_at,updated_at FROM departments WHERE tenant_id=? AND id=? FOR UPDATE", tenantID, departmentID)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return model.ManagedDepartment{}, gerror.NewCode(consts.CodeNotFound, "部门不存在")
	}
	if err != nil {
		return model.ManagedDepartment{}, gerror.Wrap(err, "锁定组织部门")
	}
	return departmentFromRow(row), nil
}

func departmentFromRow(row managedDepartmentRow) model.ManagedDepartment {
	return model.ManagedDepartment{
		ID:        row.ID,
		ParentID:  row.ParentID,
		Code:      row.Code,
		Name:      row.Name,
		SortOrder: row.SortOrder,
		Status:    row.Status,
		Remark:    row.Remark,
		Children:  []model.ManagedDepartment{},
		CreatedAt: row.CreatedAt,
		UpdatedAt: row.UpdatedAt,
	}
}

type departmentAuditPayload struct {
	ParentID  string `json:"parentId,omitempty"`
	Code      string `json:"code,omitempty"`
	Name      string `json:"name"`
	SortOrder int    `json:"sortOrder"`
	Status    uint   `json:"status"`
	Remark    string `json:"remark,omitempty"`
}

func departmentAuditData(value model.ManagedDepartment) departmentAuditPayload {
	return departmentAuditPayload{ParentID: value.ParentID, Code: value.Code, Name: value.Name, SortOrder: value.SortOrder, Status: value.Status, Remark: value.Remark}
}

func insertDepartmentAudit(ctx context.Context, tx gdb.TX, actor ManagementActor, action, departmentID, requestID string, before, after any) error {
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
		return gerror.Wrap(err, "编码部门审计变更前数据")
	}
	afterJSON, err := encode(after)
	if err != nil {
		return gerror.Wrap(err, "编码部门审计变更后数据")
	}
	var actorUserID, platformActorID any
	if actor.Platform {
		platformActorID = actor.UserID
	} else {
		actorUserID = actor.UserID
	}
	_, err = tx.Ctx(ctx).Exec("INSERT INTO audit_events (id,tenant_id,store_id,actor_user_id,platform_actor_id,action,resource_type,resource_id,request_id,before_data,after_data) VALUES (?,?,NULL,?,?,?,?,?,?,?,?)", ulid.Make().String(), actor.TenantID, actorUserID, platformActorID, action, "department", departmentID, requestID, beforeJSON, afterJSON)
	return managementWriteError(err, "写入部门审计记录")
}
