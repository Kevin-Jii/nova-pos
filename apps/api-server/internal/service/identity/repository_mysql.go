package identity

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"
	"api-server/internal/model/entity"

	_ "github.com/gogf/gf/contrib/drivers/mysql/v2"
	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
)

type MySQLRepository struct{}

// NewMySQLRepository 构造身份模块的 MySQL 仓储。
func NewMySQLRepository() *MySQLRepository {
	return &MySQLRepository{}
}

// FindUsersByUsername 按用户名联查启用中的租户，返回匹配的用户列表。
func (r *MySQLRepository) FindUsersByUsername(ctx context.Context, username string) ([]model.UserIdentity, error) {
	var rows []entity.Users
	usersColumns := dao.Users.Columns()
	tenantsColumns := dao.Tenants.Columns()
	err := dao.Users.Ctx(ctx).
		InnerJoin(dao.Tenants.Table()+" t", "t."+tenantsColumns.Id+"="+dao.Users.Table()+"."+usersColumns.TenantId).
		Fields(dao.Users.Table()+".*").
		Where(do.Users{Username: username}).
		Where("t."+tenantsColumns.Status, activeStatus).
		Order(dao.Users.Table() + "." + usersColumns.Id).
		Limit(maxLoginCandidates + 1).
		Scan(&rows)
	if err != nil {
		return nil, gerror.Wrap(err, "查询登录用户")
	}
	users := make([]model.UserIdentity, 0, len(rows))
	for _, row := range rows {
		users = append(users, *userIdentityFromEntity(row))
	}
	return users, nil
}

// FindUserByID 按租户和用户 ID 查询用户，不存在时返回空。
func (r *MySQLRepository) FindUserByID(ctx context.Context, tenantID, userID string) (*model.UserIdentity, error) {
	var row entity.Users
	err := dao.Users.Ctx(ctx).
		Where(do.Users{Id: userID, TenantId: tenantID}).
		Scan(&row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "按 ID 查询用户")
	}
	if row.Id == "" {
		return nil, nil
	}
	return userIdentityFromEntity(row), nil
}

// CreateLoginSession 在事务中锁定用户后创建租户登录会话。
func (r *MySQLRepository) CreateLoginSession(ctx context.Context, session model.AuthSession, loginAt time.Time) error {
	return dao.AuthSessions.Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var user struct {
			ID           string
			Status       uint
			TokenVersion uint
		}
		err := tx.Ctx(ctx).GetScan(
			&user,
			"SELECT id,status,token_version FROM users WHERE tenant_id=? AND id=? FOR UPDATE",
			session.TenantID,
			session.UserID,
		)
		if errors.Is(err, sql.ErrNoRows) || user.ID == "" || user.Status != activeStatus || user.TokenVersion != session.TokenVersion {
			return ErrInvalidCredentials
		}
		if err != nil {
			return gerror.Wrap(err, "锁定登录用户")
		}
		if _, err = tx.Ctx(ctx).Exec(
			"INSERT INTO auth_sessions (id,tenant_id,user_id,refresh_token_hash,token_version,device_id,user_agent,ip_address,expires_at,last_used_at) VALUES (?,?,?,?,?,?,?,?,?,?)",
			session.ID,
			session.TenantID,
			session.UserID,
			session.RefreshTokenHash,
			session.TokenVersion,
			session.DeviceID,
			session.UserAgent,
			session.IPAddress,
			gtime.New(session.ExpiresAt),
			gtime.New(loginAt),
		); err != nil {
			return gerror.Wrap(err, "写入认证会话")
		}
		if _, err = tx.Ctx(ctx).Exec(
			"UPDATE users SET last_login_at=? WHERE tenant_id=? AND id=?",
			gtime.New(loginAt),
			session.TenantID,
			session.UserID,
		); err != nil {
			return gerror.Wrap(err, "更新用户最后登录时间")
		}
		return nil
	})
}

// FindSessionByRefreshHash 按刷新令牌哈希查询租户认证会话。
func (r *MySQLRepository) FindSessionByRefreshHash(ctx context.Context, refreshHash string) (*model.AuthSession, error) {
	var row entity.AuthSessions
	err := dao.AuthSessions.Ctx(ctx).
		Where(do.AuthSessions{RefreshTokenHash: refreshHash}).
		Scan(&row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询认证会话")
	}
	return authSessionFromEntity(row), nil
}

// FindSessionByID 按会话 ID 查询租户认证会话。
func (r *MySQLRepository) FindSessionByID(ctx context.Context, sessionID string) (*model.AuthSession, error) {
	var row entity.AuthSessions
	err := dao.AuthSessions.Ctx(ctx).
		Where(do.AuthSessions{Id: sessionID}).
		Scan(&row)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "按 ID 查询认证会话")
	}
	return authSessionFromEntity(row), nil
}

// RotateRefreshToken 仅在旧哈希匹配时轮换租户会话的刷新令牌，成功则返回 true。
func (r *MySQLRepository) RotateRefreshToken(
	ctx context.Context,
	sessionID, oldHash, newHash string,
	usedAt, expiresAt time.Time,
) (bool, error) {
	columns := dao.AuthSessions.Columns()
	result, err := dao.AuthSessions.Ctx(ctx).
		Where(do.AuthSessions{Id: sessionID, RefreshTokenHash: oldHash}).
		WhereNull(columns.RevokedAt).
		WhereGT(columns.ExpiresAt, gtime.New(usedAt)).
		Data(do.AuthSessions{
			RefreshTokenHash: newHash,
			LastUsedAt:       gtime.New(usedAt),
			ExpiresAt:        gtime.New(expiresAt),
		}).Update()
	if err != nil {
		return false, gerror.Wrap(err, "更新刷新令牌")
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return false, gerror.Wrap(err, "读取刷新令牌更新结果")
	}
	return rows == 1, nil
}

// RevokeSession 把尚未撤销的租户认证会话标记为已撤销。
func (r *MySQLRepository) RevokeSession(ctx context.Context, sessionID string, revokedAt time.Time) error {
	_, err := dao.AuthSessions.Ctx(ctx).
		Where(do.AuthSessions{Id: sessionID}).
		WhereNull(dao.AuthSessions.Columns().RevokedAt).
		Data(do.AuthSessions{RevokedAt: gtime.New(revokedAt)}).
		Update()
	if err != nil {
		return gerror.Wrap(err, "撤销认证会话")
	}
	return nil
}

// FindActiveRoleGrants 查询用户当前有效的角色授权，包含权限和菜单。
func (r *MySQLRepository) FindActiveRoleGrants(
	ctx context.Context,
	tenantID, userID string,
) ([]model.RoleGrant, error) {
	var roleRows []entity.Roles
	var (
		roleColumns     = dao.Roles.Columns()
		userRoleColumns = dao.UserRoles.Columns()
		userColumns     = dao.Users.Columns()
	)
	err := dao.Roles.Ctx(ctx).
		InnerJoin(dao.UserRoles.Table()+" ur",
			"ur."+userRoleColumns.RoleId+"="+dao.Roles.Table()+"."+roleColumns.Id+
				" AND ur."+userRoleColumns.TenantId+"="+dao.Roles.Table()+"."+roleColumns.TenantId).
		InnerJoin(dao.Users.Table()+" u",
			"u."+userColumns.Id+"=ur."+userRoleColumns.UserId+
				" AND u."+userColumns.TenantId+"=ur."+userRoleColumns.TenantId).
		Fields(dao.Roles.Table()+".*").
		Where(dao.Roles.Table()+"."+roleColumns.TenantId, tenantID).
		Where(dao.Roles.Table()+"."+roleColumns.Status, activeStatus).
		Where("ur."+userRoleColumns.TenantId, tenantID).
		Where("ur."+userRoleColumns.UserId, userID).
		Where("u."+userColumns.TenantId, tenantID).
		Where("u."+userColumns.Id, userID).
		Where("u."+userColumns.Status, activeStatus).
		Order(dao.Roles.Table() + "." + roleColumns.Id).
		Scan(&roleRows)
	if err != nil {
		return nil, gerror.Wrap(err, "查询有效角色")
	}

	grants := make([]model.RoleGrant, 0, len(roleRows))
	for _, role := range roleRows {
		var (
			permissionRows []entity.Permissions
			menuRows       []entity.Menus
		)
		if err = r.findRolePermissions(ctx, tenantID, role.Id, &permissionRows); err != nil {
			return nil, err
		}
		if err = r.findRoleMenus(ctx, tenantID, role.Id, &menuRows); err != nil {
			return nil, err
		}
		grant := model.RoleGrant{RoleID: role.Id, DataScope: role.DataScope}
		for _, permission := range permissionRows {
			grant.PermissionCodes = append(grant.PermissionCodes, permission.Code)
		}
		for _, menu := range menuRows {
			grant.MenuCodes = append(grant.MenuCodes, menu.Code)
		}
		grants = append(grants, grant)
	}
	return grants, nil
}

// findRolePermissions 查询指定角色已绑定的权限列表。
func (r *MySQLRepository) findRolePermissions(
	ctx context.Context,
	tenantID, roleID string,
	rows *[]entity.Permissions,
) error {
	var (
		permissionColumns     = dao.Permissions.Columns()
		rolePermissionColumns = dao.RolePermissions.Columns()
		roleColumns           = dao.Roles.Columns()
	)
	err := dao.Permissions.Ctx(ctx).
		InnerJoin(dao.RolePermissions.Table()+" rp",
			"rp."+rolePermissionColumns.PermissionId+"="+dao.Permissions.Table()+"."+permissionColumns.Id).
		InnerJoin(dao.Roles.Table()+" r",
			"r."+roleColumns.Id+"=rp."+rolePermissionColumns.RoleId+
				" AND r."+roleColumns.TenantId+"=rp."+rolePermissionColumns.TenantId).
		Fields(dao.Permissions.Table()+".*").
		Where("rp."+rolePermissionColumns.TenantId, tenantID).
		Where("rp."+rolePermissionColumns.RoleId, roleID).
		Where("r."+roleColumns.TenantId, tenantID).
		Where("r."+roleColumns.Status, activeStatus).
		Order(dao.Permissions.Table() + "." + permissionColumns.Code).
		Scan(rows)
	if err != nil {
		return gerror.Wrap(err, "查询角色权限")
	}
	return nil
}

// findRoleMenus 查询指定角色已绑定的菜单列表。
func (r *MySQLRepository) findRoleMenus(
	ctx context.Context,
	tenantID, roleID string,
	rows *[]entity.Menus,
) error {
	var (
		menuColumns     = dao.Menus.Columns()
		roleMenuColumns = dao.RoleMenus.Columns()
		roleColumns     = dao.Roles.Columns()
	)
	err := dao.Menus.Ctx(ctx).
		InnerJoin(dao.RoleMenus.Table()+" rm",
			"rm."+roleMenuColumns.MenuId+"="+dao.Menus.Table()+"."+menuColumns.Id).
		InnerJoin(dao.Roles.Table()+" r",
			"r."+roleColumns.Id+"=rm."+roleMenuColumns.RoleId+
				" AND r."+roleColumns.TenantId+"=rm."+roleMenuColumns.TenantId).
		Fields(dao.Menus.Table()+".*").
		Where("rm."+roleMenuColumns.TenantId, tenantID).
		Where("rm."+roleMenuColumns.RoleId, roleID).
		Where("r."+roleColumns.TenantId, tenantID).
		Where("r."+roleColumns.Status, activeStatus).
		Order(dao.Menus.Table() + "." + menuColumns.SortOrder).
		Order(dao.Menus.Table() + "." + menuColumns.Code).
		Scan(rows)
	if err != nil {
		return gerror.Wrap(err, "查询角色菜单")
	}
	return nil
}

// FindAllMenuDefinitions 按排序号查询全部菜单定义。
func (r *MySQLRepository) FindAllMenuDefinitions(ctx context.Context) ([]model.MenuDefinition, error) {
	var rows []entity.Menus
	columns := dao.Menus.Columns()
	if err := dao.Menus.Ctx(ctx).
		Order(columns.SortOrder).
		Order(columns.Code).
		Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "查询菜单定义")
	}
	definitions := make([]model.MenuDefinition, 0, len(rows))
	for _, row := range rows {
		definitions = append(definitions, model.MenuDefinition{
			ID: row.Id, ParentID: row.ParentId, Code: row.Code, Name: row.Name,
			Route: row.Route, Icon: row.Icon, PermissionCode: row.PermissionCode,
			Type: row.MenuType, SortOrder: row.SortOrder, Visible: row.Visible == activeStatus,
			Audience: row.Audience,
		})
	}
	return definitions, nil
}

// FindAccessibleStores 按用户数据范围查询可访问的门店列表。
func (r *MySQLRepository) FindAccessibleStores(
	ctx context.Context,
	tenantID, userID, dataScope string,
) ([]model.StoreScope, error) {
	var rows []entity.Stores
	var (
		storeColumns = dao.Stores.Columns()
		userColumns  = dao.Users.Columns()
	)
	query := dao.Stores.Ctx(ctx).
		InnerJoin(dao.Users.Table()+" u",
			"u."+userColumns.TenantId+"="+dao.Stores.Table()+"."+storeColumns.TenantId).
		Fields(dao.Stores.Table()+".*").
		Where(dao.Stores.Table()+"."+storeColumns.TenantId, tenantID).
		Where(dao.Stores.Table()+"."+storeColumns.Status, activeStatus).
		Where("u."+userColumns.TenantId, tenantID).
		Where("u."+userColumns.Id, userID).
		Where("u."+userColumns.Status, activeStatus)
	if dataScope != DataScopeTenant {
		scopeColumns := dao.UserStoreScopes.Columns()
		query = query.
			InnerJoin(dao.UserStoreScopes.Table()+" uss",
				"uss."+scopeColumns.StoreId+"="+dao.Stores.Table()+"."+storeColumns.Id+
					" AND uss."+scopeColumns.TenantId+"="+dao.Stores.Table()+"."+storeColumns.TenantId+
					" AND uss."+scopeColumns.UserId+"=u."+userColumns.Id).
			Where("uss."+scopeColumns.TenantId, tenantID).
			Where("uss."+scopeColumns.UserId, userID)
	}
	if err := query.Order(dao.Stores.Table() + "." + storeColumns.Code).Scan(&rows); err != nil {
		return nil, gerror.Wrap(err, "查询可访问门店")
	}
	stores := make([]model.StoreScope, 0, len(rows))
	for _, row := range rows {
		stores = append(stores, model.StoreScope{StoreID: row.Id, Code: row.Code, Name: row.Name})
	}
	return stores, nil
}

// ListActiveUsers 列出租户下状态为启用的用户。
func (r *MySQLRepository) ListActiveUsers(ctx context.Context, tenantID string) ([]ActiveUser, error) {
	var rows []entity.Users
	usersColumns := dao.Users.Columns()
	err := dao.Users.Ctx(ctx).
		Fields(usersColumns.Id, usersColumns.Username, usersColumns.DisplayName).
		Where(do.Users{TenantId: tenantID, Status: activeStatus}).
		Order(usersColumns.DisplayName + "," + usersColumns.Username + "," + usersColumns.Id).
		Scan(&rows)
	if err != nil {
		return nil, gerror.Wrap(err, "列出有效用户")
	}
	users := make([]ActiveUser, 0, len(rows))
	for _, row := range rows {
		users = append(users, ActiveUser{ID: row.Id, Username: row.Username, DisplayName: row.DisplayName})
	}
	return users, nil
}

// FindActiveUser 按 ID 查找租户下状态为启用的用户，不存在时返回空。
func (r *MySQLRepository) FindActiveUser(ctx context.Context, tenantID, userID string) (*ActiveUser, error) {
	var row entity.Users
	err := dao.Users.Ctx(ctx).
		Fields(dao.Users.Columns().Id, dao.Users.Columns().Username, dao.Users.Columns().DisplayName).
		Where(do.Users{Id: userID, TenantId: tenantID, Status: activeStatus}).
		Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.Id == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查找有效用户")
	}
	return &ActiveUser{ID: row.Id, Username: row.Username, DisplayName: row.DisplayName}, nil
}

// userIdentityFromEntity 把用户数据实体转换为业务身份模型。
func userIdentityFromEntity(row entity.Users) *model.UserIdentity {
	return &model.UserIdentity{
		ID: row.Id, TenantID: row.TenantId, Username: row.Username,
		DisplayName: row.DisplayName, PasswordHash: row.PasswordHash,
		Status: uint8(row.Status), TokenVersion: row.TokenVersion,
	}
}

// authSessionFromEntity 把认证会话实体转换为业务模型，缺少过期时间时返回空。
func authSessionFromEntity(row entity.AuthSessions) *model.AuthSession {
	if row.Id == "" || row.ExpiresAt == nil {
		return nil
	}
	result := &model.AuthSession{
		ID: row.Id, TenantID: row.TenantId, UserID: row.UserId,
		RefreshTokenHash: row.RefreshTokenHash, TokenVersion: row.TokenVersion,
		DeviceID: row.DeviceId, UserAgent: row.UserAgent, IPAddress: row.IpAddress,
		ExpiresAt: row.ExpiresAt.Time,
	}
	if row.RevokedAt != nil {
		revokedAt := row.RevokedAt.Time
		result.RevokedAt = &revokedAt
	}
	return result
}

var (
	_ IdentityRepository      = (*MySQLRepository)(nil)
	_ AuthorizationRepository = (*MySQLRepository)(nil)
)
