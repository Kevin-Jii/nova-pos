package identity

import (
	"context"
	"database/sql"
	"errors"
	"sync"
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

// MySQLRepository 是身份模块的 MySQL 仓储；菜单定义为全局基础数据，带进程内短时缓存。
type MySQLRepository struct {
	menuDefinitionsMu      sync.Mutex
	menuDefinitionsCache   []model.MenuDefinition
	menuDefinitionsExpires time.Time
}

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
	if len(roleRows) == 0 {
		return grants, nil
	}
	roleIDs := make([]string, 0, len(roleRows))
	for _, role := range roleRows {
		roleIDs = append(roleIDs, role.Id)
	}
	// 权限与菜单各用一次 IN 批量查询代替逐角色查询，避免 N+1 往返。
	permissionCodes, err := r.findRolesPermissionCodes(ctx, tenantID, roleIDs)
	if err != nil {
		return nil, err
	}
	menuCodes, err := r.findRolesMenuCodes(ctx, tenantID, roleIDs)
	if err != nil {
		return nil, err
	}
	for _, role := range roleRows {
		grants = append(grants, model.RoleGrant{
			RoleID:          role.Id,
			DataScope:       role.DataScope,
			PermissionCodes: permissionCodes[role.Id],
			MenuCodes:       menuCodes[role.Id],
		})
	}
	return grants, nil
}

// roleCodeRow 是批量授权查询的单行结果：一行对应某个角色拥有的一条编码。
type roleCodeRow struct {
	RoleID string `orm:"role_id"`
	Code   string `orm:"code"`
}

// findRolesPermissionCodes 一次查询多个角色的全部权限编码，按角色 ID 分组返回（组内按编码排序）。
func (r *MySQLRepository) findRolesPermissionCodes(
	ctx context.Context,
	tenantID string,
	roleIDs []string,
) (map[string][]string, error) {
	var (
		permissionColumns     = dao.Permissions.Columns()
		rolePermissionColumns = dao.RolePermissions.Columns()
		roleColumns           = dao.Roles.Columns()
	)
	var rows []roleCodeRow
	err := dao.Permissions.Ctx(ctx).
		InnerJoin(dao.RolePermissions.Table()+" rp",
			"rp."+rolePermissionColumns.PermissionId+"="+dao.Permissions.Table()+"."+permissionColumns.Id).
		InnerJoin(dao.Roles.Table()+" r",
			"r."+roleColumns.Id+"=rp."+rolePermissionColumns.RoleId+
				" AND r."+roleColumns.TenantId+"=rp."+rolePermissionColumns.TenantId).
		Fields("rp."+rolePermissionColumns.RoleId+" AS role_id", dao.Permissions.Table()+"."+permissionColumns.Code+" AS code").
		Where("rp."+rolePermissionColumns.TenantId, tenantID).
		WhereIn("rp."+rolePermissionColumns.RoleId, roleIDs).
		Where("r."+roleColumns.TenantId, tenantID).
		Where("r."+roleColumns.Status, activeStatus).
		Order("rp." + rolePermissionColumns.RoleId).
		Order(dao.Permissions.Table() + "." + permissionColumns.Code).
		Scan(&rows)
	if err != nil {
		return nil, gerror.Wrap(err, "批量查询角色权限")
	}
	grouped := make(map[string][]string, len(roleIDs))
	for _, row := range rows {
		grouped[row.RoleID] = append(grouped[row.RoleID], row.Code)
	}
	return grouped, nil
}

// findRolesMenuCodes 一次查询多个角色的全部菜单编码，按角色 ID 分组返回（组内按菜单排序号、编码排序）。
func (r *MySQLRepository) findRolesMenuCodes(
	ctx context.Context,
	tenantID string,
	roleIDs []string,
) (map[string][]string, error) {
	var (
		menuColumns     = dao.Menus.Columns()
		roleMenuColumns = dao.RoleMenus.Columns()
		roleColumns     = dao.Roles.Columns()
	)
	var rows []roleCodeRow
	err := dao.Menus.Ctx(ctx).
		InnerJoin(dao.RoleMenus.Table()+" rm",
			"rm."+roleMenuColumns.MenuId+"="+dao.Menus.Table()+"."+menuColumns.Id).
		InnerJoin(dao.Roles.Table()+" r",
			"r."+roleColumns.Id+"=rm."+roleMenuColumns.RoleId+
				" AND r."+roleColumns.TenantId+"=rm."+roleMenuColumns.TenantId).
		Fields("rm."+roleMenuColumns.RoleId+" AS role_id", dao.Menus.Table()+"."+menuColumns.Code+" AS code").
		Where("rm."+roleMenuColumns.TenantId, tenantID).
		WhereIn("rm."+roleMenuColumns.RoleId, roleIDs).
		Where("r."+roleColumns.TenantId, tenantID).
		Where("r."+roleColumns.Status, activeStatus).
		Order("rm." + roleMenuColumns.RoleId).
		Order(dao.Menus.Table() + "." + menuColumns.SortOrder).
		Order(dao.Menus.Table() + "." + menuColumns.Code).
		Scan(&rows)
	if err != nil {
		return nil, gerror.Wrap(err, "批量查询角色菜单")
	}
	grouped := make(map[string][]string, len(roleIDs))
	for _, row := range rows {
		grouped[row.RoleID] = append(grouped[row.RoleID], row.Code)
	}
	return grouped, nil
}

// menuDefinitionsCacheTTL 是菜单定义的进程内缓存时长。菜单定义是全局基础数据，极少变更，
// 每次授权都全表查询纯属浪费；过期后下一次调用自动回源。
const menuDefinitionsCacheTTL = time.Minute

// FindAllMenuDefinitions 按排序号查询全部菜单定义，命中缓存时不查库。
func (r *MySQLRepository) FindAllMenuDefinitions(ctx context.Context) ([]model.MenuDefinition, error) {
	r.menuDefinitionsMu.Lock()
	defer r.menuDefinitionsMu.Unlock()
	if r.menuDefinitionsCache != nil && time.Now().Before(r.menuDefinitionsExpires) {
		return r.menuDefinitionsCache, nil
	}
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
	r.menuDefinitionsCache = definitions
	r.menuDefinitionsExpires = time.Now().Add(menuDefinitionsCacheTTL)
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
