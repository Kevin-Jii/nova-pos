package identity

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"

	mysqlDriver "github.com/go-sql-driver/mysql"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/oklog/ulid/v2"
)

var _ ManagementRepository = (*MySQLRepository)(nil)

type managedUserRow struct {
	ID, Username, DisplayName, Phone string
	Status                           uint
	LastLoginAt                      *time.Time `orm:"last_login_at"`
	CreatedAt, UpdatedAt             time.Time
}

func (r *MySQLRepository) ListManagedUsers(ctx context.Context, tenantID string, in ListManagedUsersInput) (out model.ManagedUserPage, err error) {
	where, args := " WHERE tenant_id=?", []any{tenantID}
	if in.Keyword != "" {
		where += " AND (username LIKE ? OR display_name LIKE ? OR phone LIKE ?)"
		keyword := "%" + escapeLike(in.Keyword) + "%"
		args = append(args, keyword, keyword, keyword)
	}
	if in.Status != 0 {
		where += " AND status=?"
		args = append(args, in.Status)
	}
	var count struct{ Total int }
	if err = g.DB().GetScan(ctx, &count, "SELECT COUNT(*) total FROM users"+where, args...); err != nil {
		return out, gerror.Wrap(err, "count managed users")
	}
	args = append(args, in.PageSize, (in.Page-1)*in.PageSize)
	var rows []managedUserRow
	if err = g.DB().GetScan(ctx, &rows, "SELECT id,username,display_name,COALESCE(phone,'') phone,status,last_login_at,created_at,updated_at FROM users"+where+" ORDER BY created_at DESC,id DESC LIMIT ? OFFSET ?", args...); err != nil {
		return out, gerror.Wrap(err, "list managed users")
	}
	out = model.ManagedUserPage{Items: make([]model.ManagedUser, 0, len(rows)), Page: in.Page, PageSize: in.PageSize, Total: count.Total}
	for _, row := range rows {
		user, loadErr := r.loadManagedUser(ctx, tenantID, row.ID)
		if loadErr != nil {
			return model.ManagedUserPage{}, loadErr
		}
		out.Items = append(out.Items, *user)
	}
	return out, nil
}

func (r *MySQLRepository) GetManagedUser(ctx context.Context, tenantID, userID string) (*model.ManagedUser, error) {
	return r.loadManagedUser(ctx, tenantID, userID)
}

func (r *MySQLRepository) loadManagedUser(ctx context.Context, tenantID, userID string) (*model.ManagedUser, error) {
	var row managedUserRow
	err := g.DB().GetScan(ctx, &row, "SELECT id,username,display_name,COALESCE(phone,'') phone,status,last_login_at,created_at,updated_at FROM users WHERE tenant_id=? AND id=?", tenantID, userID)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "get managed user")
	}
	var roles []model.ManagedRole
	if err = g.DB().GetScan(ctx, &roles, "SELECT r.id,r.code,r.name,r.data_scope,r.built_in,r.status FROM roles r JOIN user_roles ur ON ur.tenant_id=r.tenant_id AND ur.role_id=r.id WHERE ur.tenant_id=? AND ur.user_id=? ORDER BY r.name,r.id", tenantID, userID); err != nil {
		return nil, gerror.Wrap(err, "list managed user roles")
	}
	var stores []model.ManagedStore
	if err = g.DB().GetScan(ctx, &stores, "SELECT s.id,s.code,s.name,s.status FROM stores s JOIN user_store_scopes us ON us.tenant_id=s.tenant_id AND us.store_id=s.id WHERE us.tenant_id=? AND us.user_id=? ORDER BY s.name,s.id", tenantID, userID); err != nil {
		return nil, gerror.Wrap(err, "list managed user stores")
	}
	return &model.ManagedUser{ID: row.ID, Username: row.Username, DisplayName: row.DisplayName, Phone: row.Phone, Status: row.Status, Roles: nonNilRoles(roles), Stores: nonNilStores(stores), LastLoginAt: row.LastLoginAt, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt}, nil
}

func (r *MySQLRepository) CreateManagedUser(ctx context.Context, tenantID, actorID string, value model.ManagedUser, passwordHash string, roleIDs, storeIDs []string, requestID string) (out *model.ManagedUser, err error) {
	err = dao.Users.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if err := validateRoleIDs(ctx, tx, tenantID, roleIDs); err != nil {
			return err
		}
		if err := rejectSuperAdminAssignment(ctx, tx, tenantID, roleIDs); err != nil {
			return err
		}
		if err := validateStoreIDs(ctx, tx, tenantID, storeIDs); err != nil {
			return err
		}
		var phone any
		if value.Phone != "" {
			phone = value.Phone
		}
		_, e := tx.Ctx(ctx).Exec("INSERT INTO users (id,tenant_id,username,display_name,phone,password_hash,status,token_version) VALUES (?,?,?,?,?,?,?,1)", value.ID, tenantID, value.Username, value.DisplayName, phone, passwordHash, value.Status)
		if e != nil {
			return managementWriteError(e, "create managed user")
		}
		for _, id := range roleIDs {
			if _, e = tx.Ctx(ctx).Exec("INSERT INTO user_roles (tenant_id,user_id,role_id) VALUES (?,?,?)", tenantID, value.ID, id); e != nil {
				return managementWriteError(e, "assign initial user role")
			}
		}
		for _, id := range storeIDs {
			if _, e = tx.Ctx(ctx).Exec("INSERT INTO user_store_scopes (tenant_id,user_id,store_id) VALUES (?,?,?)", tenantID, value.ID, id); e != nil {
				return managementWriteError(e, "assign initial user store")
			}
		}
		return insertManagementAudit(ctx, tx, tenantID, actorID, "user.created", value.ID, requestID, nil, userAuditData{Username: value.Username, DisplayName: value.DisplayName, Phone: value.Phone, Status: value.Status, RoleIDs: roleIDs, StoreIDs: storeIDs})
	})
	if err != nil {
		return nil, err
	}
	return r.loadManagedUser(ctx, tenantID, value.ID)
}

func (r *MySQLRepository) UpdateManagedUser(ctx context.Context, tenantID, actorID, userID, displayName, phone, requestID string) (out *model.ManagedUser, err error) {
	err = dao.Users.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, e := lockManagedUser(ctx, tx, tenantID, userID)
		if e != nil {
			return e
		}
		var phoneValue any
		if phone != "" {
			phoneValue = phone
		}
		if _, e = tx.Ctx(ctx).Exec("UPDATE users SET display_name=?,phone=? WHERE tenant_id=? AND id=?", displayName, phoneValue, tenantID, userID); e != nil {
			return managementWriteError(e, "update managed user")
		}
		after := before
		after.DisplayName, after.Phone = displayName, phone
		return insertManagementAudit(ctx, tx, tenantID, actorID, "user.updated", userID, requestID, before, after)
	})
	if err != nil {
		return nil, err
	}
	return r.loadManagedUser(ctx, tenantID, userID)
}

func (r *MySQLRepository) SetManagedUserStatus(ctx context.Context, tenantID, actorID, userID string, status uint, requestID string) (out *model.ManagedUser, err error) {
	err = dao.Users.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, e := lockManagedUser(ctx, tx, tenantID, userID)
		if e != nil {
			return e
		}
		if before.Status == status {
			return insertManagementAudit(ctx, tx, tenantID, actorID, "user.status.changed", userID, requestID, before, before)
		}
		if status == 2 {
			protected, e := hasBuiltInSuperAdmin(ctx, tx, tenantID, userID)
			if e != nil {
				return e
			}
			if protected {
				return gerror.NewCode(consts.CodeForbidden, "built-in super administrator cannot be disabled")
			}
		}
		if _, e = tx.Ctx(ctx).Exec("UPDATE users SET status=?,token_version=token_version+1 WHERE tenant_id=? AND id=?", status, tenantID, userID); e != nil {
			return managementWriteError(e, "change managed user status")
		}
		if e = revokeManagedUserSessions(ctx, tx, tenantID, userID); e != nil {
			return e
		}
		after := before
		after.Status = status
		return insertManagementAudit(ctx, tx, tenantID, actorID, "user.status.changed", userID, requestID, before, after)
	})
	if err != nil {
		return nil, err
	}
	return r.loadManagedUser(ctx, tenantID, userID)
}

func (r *MySQLRepository) ResetManagedUserPassword(ctx context.Context, tenantID, actorID, userID, passwordHash, requestID string) (err error) {
	return dao.Users.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		before, e := lockManagedUser(ctx, tx, tenantID, userID)
		if e != nil {
			return e
		}
		if _, e = tx.Ctx(ctx).Exec("UPDATE users SET password_hash=?,token_version=token_version+1 WHERE tenant_id=? AND id=?", passwordHash, tenantID, userID); e != nil {
			return managementWriteError(e, "reset managed user password")
		}
		if e = revokeManagedUserSessions(ctx, tx, tenantID, userID); e != nil {
			return e
		}
		return insertManagementAudit(ctx, tx, tenantID, actorID, "user.password.reset", userID, requestID, map[string]any{"status": before.Status}, map[string]any{"status": before.Status, "sessionsRevoked": true})
	})
}

func (r *MySQLRepository) ReplaceManagedUserRoles(ctx context.Context, tenantID, actorID, userID string, roleIDs []string, requestID string) (out *model.ManagedUser, err error) {
	err = dao.Users.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, e := lockManagedUser(ctx, tx, tenantID, userID); e != nil {
			return e
		}
		if e := validateRoleIDs(ctx, tx, tenantID, roleIDs); e != nil {
			return e
		}
		before, e := currentIDs(ctx, tx, "SELECT role_id id FROM user_roles WHERE tenant_id=? AND user_id=? ORDER BY role_id FOR UPDATE", tenantID, userID)
		if e != nil {
			return e
		}
		protected, e := hasBuiltInSuperAdmin(ctx, tx, tenantID, userID)
		if e != nil {
			return e
		}
		if !protected {
			if e = rejectSuperAdminAssignment(ctx, tx, tenantID, roleIDs); e != nil {
				return e
			}
		}
		if protected {
			var keeps bool
			for _, id := range roleIDs {
				var row struct{ ID string }
				if e = tx.Ctx(ctx).GetScan(&row, "SELECT id FROM roles WHERE tenant_id=? AND id=? AND code='super_admin' AND built_in=1", tenantID, id); e != nil && !errors.Is(e, sql.ErrNoRows) {
					return gerror.Wrap(e, "verify protected role")
				}
				keeps = keeps || row.ID != ""
			}
			if !keeps {
				return gerror.NewCode(consts.CodeForbidden, "built-in super administrator role cannot be removed")
			}
		}
		if sameIDs(before, roleIDs) {
			return insertManagementAudit(ctx, tx, tenantID, actorID, "user.roles.replaced", userID, requestID, map[string]any{"roleIds": before}, map[string]any{"roleIds": before})
		}
		if _, e = tx.Ctx(ctx).Exec("DELETE FROM user_roles WHERE tenant_id=? AND user_id=?", tenantID, userID); e != nil {
			return managementWriteError(e, "clear managed user roles")
		}
		for _, id := range roleIDs {
			if _, e = tx.Ctx(ctx).Exec("INSERT INTO user_roles (tenant_id,user_id,role_id) VALUES (?,?,?)", tenantID, userID, id); e != nil {
				return managementWriteError(e, "assign managed user role")
			}
		}
		if e = bumpAndRevoke(ctx, tx, tenantID, userID); e != nil {
			return e
		}
		return insertManagementAudit(ctx, tx, tenantID, actorID, "user.roles.replaced", userID, requestID, map[string]any{"roleIds": before}, map[string]any{"roleIds": roleIDs})
	})
	if err != nil {
		return nil, err
	}
	return r.loadManagedUser(ctx, tenantID, userID)
}

func (r *MySQLRepository) ReplaceManagedUserStores(ctx context.Context, tenantID, actorID, userID string, storeIDs []string, requestID string) (out *model.ManagedUser, err error) {
	err = dao.Users.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		if _, e := lockManagedUser(ctx, tx, tenantID, userID); e != nil {
			return e
		}
		if e := validateStoreIDs(ctx, tx, tenantID, storeIDs); e != nil {
			return e
		}
		before, e := currentIDs(ctx, tx, "SELECT store_id id FROM user_store_scopes WHERE tenant_id=? AND user_id=? ORDER BY store_id FOR UPDATE", tenantID, userID)
		if e != nil {
			return e
		}
		if sameIDs(before, storeIDs) {
			return insertManagementAudit(ctx, tx, tenantID, actorID, "user.stores.replaced", userID, requestID, map[string]any{"storeIds": before}, map[string]any{"storeIds": before})
		}
		if _, e = tx.Ctx(ctx).Exec("DELETE FROM user_store_scopes WHERE tenant_id=? AND user_id=?", tenantID, userID); e != nil {
			return managementWriteError(e, "clear managed user stores")
		}
		for _, id := range storeIDs {
			if _, e = tx.Ctx(ctx).Exec("INSERT INTO user_store_scopes (tenant_id,user_id,store_id) VALUES (?,?,?)", tenantID, userID, id); e != nil {
				return managementWriteError(e, "assign managed user store")
			}
		}
		if e = bumpAndRevoke(ctx, tx, tenantID, userID); e != nil {
			return e
		}
		return insertManagementAudit(ctx, tx, tenantID, actorID, "user.stores.replaced", userID, requestID, map[string]any{"storeIds": before}, map[string]any{"storeIds": storeIDs})
	})
	if err != nil {
		return nil, err
	}
	return r.loadManagedUser(ctx, tenantID, userID)
}

func (r *MySQLRepository) ListManagedRoles(ctx context.Context, tenantID string) (out []model.ManagedRole, err error) {
	err = g.DB().GetScan(ctx, &out, "SELECT id,code,name,data_scope,built_in,status FROM roles WHERE tenant_id=? AND status=1 AND NOT (code='super_admin' AND built_in=1) ORDER BY name,id", tenantID)
	if err != nil {
		return nil, gerror.Wrap(err, "list assignable roles")
	}
	return nonNilRoles(out), nil
}
func (r *MySQLRepository) ListManagedStores(ctx context.Context, tenantID string) (out []model.ManagedStore, err error) {
	err = g.DB().GetScan(ctx, &out, "SELECT id,code,name,status FROM stores WHERE tenant_id=? AND status=1 ORDER BY name,id", tenantID)
	if err != nil {
		return nil, gerror.Wrap(err, "list assignable stores")
	}
	return nonNilStores(out), nil
}

type userAuditData struct {
	Username    string   `json:"username,omitempty"`
	DisplayName string   `json:"displayName"`
	Phone       string   `json:"phone,omitempty"`
	Status      uint     `json:"status"`
	RoleIDs     []string `json:"roleIds,omitempty"`
	StoreIDs    []string `json:"storeIds,omitempty"`
}

func lockManagedUser(ctx context.Context, tx gdb.TX, tenantID, userID string) (userAuditData, error) {
	var row struct {
		Username, DisplayName, Phone string
		Status                       uint
	}
	err := tx.Ctx(ctx).GetScan(&row, "SELECT username,display_name,COALESCE(phone,'') phone,status FROM users WHERE tenant_id=? AND id=? FOR UPDATE", tenantID, userID)
	if errors.Is(err, sql.ErrNoRows) || row.Username == "" {
		return userAuditData{}, gerror.NewCode(consts.CodeNotFound)
	}
	if err != nil {
		return userAuditData{}, gerror.Wrap(err, "lock managed user")
	}
	return userAuditData{Username: row.Username, DisplayName: row.DisplayName, Phone: row.Phone, Status: row.Status}, nil
}
func rejectSuperAdminAssignment(ctx context.Context, tx gdb.TX, tenantID string, ids []string) error {
	for _, id := range ids {
		var row struct{ ID string }
		err := tx.Ctx(ctx).GetScan(&row, "SELECT id FROM roles WHERE tenant_id=? AND id=? AND code='super_admin' AND built_in=1", tenantID, id)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			return gerror.Wrap(err, "check protected role assignment")
		}
		if row.ID != "" {
			return gerror.NewCode(consts.CodeForbidden, "built-in super administrator role cannot be assigned")
		}
	}
	return nil
}
func validateRoleIDs(ctx context.Context, tx gdb.TX, tenantID string, ids []string) error {
	for _, id := range ids {
		var row struct{ ID string }
		err := tx.Ctx(ctx).GetScan(&row, "SELECT id FROM roles WHERE tenant_id=? AND id=? AND status=1 FOR UPDATE", tenantID, id)
		if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
			return gerror.NewCode(consts.CodeNotFound, "role not found")
		}
		if err != nil {
			return gerror.Wrap(err, "validate managed user role")
		}
	}
	return nil
}
func validateStoreIDs(ctx context.Context, tx gdb.TX, tenantID string, ids []string) error {
	for _, id := range ids {
		var row struct{ ID string }
		err := tx.Ctx(ctx).GetScan(&row, "SELECT id FROM stores WHERE tenant_id=? AND id=? AND status=1 FOR UPDATE", tenantID, id)
		if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
			return gerror.NewCode(consts.CodeNotFound, "store not found")
		}
		if err != nil {
			return gerror.Wrap(err, "validate managed user store")
		}
	}
	return nil
}
func currentIDs(ctx context.Context, tx gdb.TX, query string, args ...any) ([]string, error) {
	var rows []struct{ ID string }
	if err := tx.Ctx(ctx).GetScan(&rows, query, args...); err != nil {
		return nil, gerror.Wrap(err, "load current assignments")
	}
	out := make([]string, 0, len(rows))
	for _, row := range rows {
		out = append(out, row.ID)
	}
	return out, nil
}
func sameIDs(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	seen := map[string]bool{}
	for _, v := range a {
		seen[v] = true
	}
	for _, v := range b {
		if !seen[v] {
			return false
		}
	}
	return true
}
func hasBuiltInSuperAdmin(ctx context.Context, tx gdb.TX, tenantID, userID string) (bool, error) {
	var row struct{ ID string }
	err := tx.Ctx(ctx).GetScan(&row, "SELECT r.id FROM roles r JOIN user_roles ur ON ur.tenant_id=r.tenant_id AND ur.role_id=r.id WHERE ur.tenant_id=? AND ur.user_id=? AND r.code='super_admin' AND r.built_in=1 FOR UPDATE", tenantID, userID)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, gerror.Wrap(err, "check protected administrator")
	}
	return row.ID != "", nil
}
func revokeManagedUserSessions(ctx context.Context, tx gdb.TX, tenantID, userID string) error {
	if _, err := tx.Ctx(ctx).Exec("UPDATE auth_sessions SET revoked_at=COALESCE(revoked_at,UTC_TIMESTAMP(3)) WHERE tenant_id=? AND user_id=? AND revoked_at IS NULL", tenantID, userID); err != nil {
		return managementWriteError(err, "revoke managed user sessions")
	}
	return nil
}
func bumpAndRevoke(ctx context.Context, tx gdb.TX, tenantID, userID string) error {
	if _, err := tx.Ctx(ctx).Exec("UPDATE users SET token_version=token_version+1 WHERE tenant_id=? AND id=?", tenantID, userID); err != nil {
		return managementWriteError(err, "increment managed user token version")
	}
	return revokeManagedUserSessions(ctx, tx, tenantID, userID)
}
func insertManagementAudit(ctx context.Context, tx gdb.TX, tenantID, actorID, action, userID, requestID string, before, after any) error {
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
		return gerror.Wrap(err, "encode user audit before")
	}
	afterJSON, err := encode(after)
	if err != nil {
		return gerror.Wrap(err, "encode user audit after")
	}
	_, err = tx.Ctx(ctx).Exec("INSERT INTO audit_events (id,tenant_id,store_id,actor_user_id,action,resource_type,resource_id,request_id,before_data,after_data) VALUES (?,?,NULL,?,?,?,?,?,?,?)", ulid.Make().String(), tenantID, actorID, action, "user", userID, requestID, beforeJSON, afterJSON)
	return managementWriteError(err, "insert user audit")
}
func managementWriteError(err error, message string) error {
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
func nonNilRoles(v []model.ManagedRole) []model.ManagedRole {
	if v == nil {
		return []model.ManagedRole{}
	}
	return v
}
func nonNilStores(v []model.ManagedStore) []model.ManagedStore {
	if v == nil {
		return []model.ManagedStore{}
	}
	return v
}
func escapeLike(v string) string {
	return strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(v)
}
