package identity

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"api-server/internal/model"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

type platformAdminRow struct {
	ID           string `orm:"id"`
	Username     string `orm:"username"`
	DisplayName  string `orm:"display_name"`
	PasswordHash string `orm:"password_hash"`
	Status       uint8  `orm:"status"`
	TokenVersion uint   `orm:"token_version"`
}

type platformSessionRow struct {
	ID               string      `orm:"id"`
	PlatformAdminID  string      `orm:"platform_admin_id"`
	RefreshTokenHash string      `orm:"refresh_token_hash"`
	TokenVersion     uint        `orm:"token_version"`
	DeviceID         string      `orm:"device_id"`
	UserAgent        string      `orm:"user_agent"`
	IPAddress        string      `orm:"ip_address"`
	ExpiresAt        *gtime.Time `orm:"expires_at"`
	RevokedAt        *gtime.Time `orm:"revoked_at"`
}

func (r *MySQLRepository) FindPlatformAdminByUsername(ctx context.Context, username string) (*model.PlatformAdminIdentity, error) {
	var row platformAdminRow
	err := g.DB().Model("platform_admins").Ctx(ctx).Where("username", username).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "按用户名查询平台管理员")
	}
	return platformAdminFromRow(row), nil
}

func (r *MySQLRepository) FindPlatformAdminByID(ctx context.Context, platformAdminID string) (*model.PlatformAdminIdentity, error) {
	var row platformAdminRow
	err := g.DB().Model("platform_admins").Ctx(ctx).Where("id", platformAdminID).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "按 ID 查询平台管理员")
	}
	return platformAdminFromRow(row), nil
}

func (r *MySQLRepository) CreatePlatformLoginSession(ctx context.Context, session model.PlatformAuthSession, loginAt time.Time) error {
	return g.DB().Transaction(ctx, func(ctx context.Context, tx gdb.TX) error {
		var admin platformAdminRow
		err := tx.Ctx(ctx).GetScan(&admin, "SELECT id,status,token_version FROM platform_admins WHERE id=? FOR UPDATE", session.PlatformAdminID)
		if errors.Is(err, sql.ErrNoRows) || admin.ID == "" || admin.Status != activeStatus || admin.TokenVersion != session.TokenVersion {
			return ErrInvalidCredentials
		}
		if err != nil {
			return gerror.Wrap(err, "锁定平台管理员")
		}
		if _, err = tx.Ctx(ctx).Exec(
			"INSERT INTO platform_auth_sessions (id,platform_admin_id,refresh_token_hash,token_version,device_id,user_agent,ip_address,expires_at,last_used_at) VALUES (?,?,?,?,?,?,?,?,?)",
			session.ID, session.PlatformAdminID, session.RefreshTokenHash, session.TokenVersion,
			session.DeviceID, session.UserAgent, session.IPAddress, gtime.New(session.ExpiresAt), gtime.New(loginAt),
		); err != nil {
			return gerror.Wrap(err, "写入平台认证会话")
		}
		if _, err = tx.Ctx(ctx).Exec("UPDATE platform_admins SET last_login_at=? WHERE id=?", gtime.New(loginAt), session.PlatformAdminID); err != nil {
			return gerror.Wrap(err, "更新平台管理员最后登录时间")
		}
		return nil
	})
}

func (r *MySQLRepository) FindPlatformSessionByRefreshHash(ctx context.Context, refreshHash string) (*model.PlatformAuthSession, error) {
	return findPlatformSession(ctx, "refresh_token_hash", refreshHash)
}

func (r *MySQLRepository) FindPlatformSessionByID(ctx context.Context, sessionID string) (*model.PlatformAuthSession, error) {
	return findPlatformSession(ctx, "id", sessionID)
}

func findPlatformSession(ctx context.Context, field, value string) (*model.PlatformAuthSession, error) {
	var row platformSessionRow
	err := g.DB().Model("platform_auth_sessions").Ctx(ctx).Where(field, value).Scan(&row)
	if errors.Is(err, sql.ErrNoRows) || row.ID == "" {
		return nil, nil
	}
	if err != nil {
		return nil, gerror.Wrap(err, "查询平台认证会话")
	}
	if row.ExpiresAt == nil {
		return nil, gerror.New("平台认证会话缺少过期时间")
	}
	session := &model.PlatformAuthSession{
		ID: row.ID, PlatformAdminID: row.PlatformAdminID, RefreshTokenHash: row.RefreshTokenHash,
		TokenVersion: row.TokenVersion, DeviceID: row.DeviceID, UserAgent: row.UserAgent,
		IPAddress: row.IPAddress, ExpiresAt: row.ExpiresAt.Time,
	}
	if row.RevokedAt != nil {
		revokedAt := row.RevokedAt.Time
		session.RevokedAt = &revokedAt
	}
	return session, nil
}

func (r *MySQLRepository) RotatePlatformRefreshToken(
	ctx context.Context,
	sessionID, oldHash, newHash string,
	usedAt, expiresAt time.Time,
) (bool, error) {
	result, err := g.DB().Model("platform_auth_sessions").Ctx(ctx).
		Where("id", sessionID).Where("refresh_token_hash", oldHash).WhereNull("revoked_at").
		WhereGT("expires_at", gtime.New(usedAt)).
		Data(g.Map{"refresh_token_hash": newHash, "last_used_at": gtime.New(usedAt), "expires_at": gtime.New(expiresAt)}).
		Update()
	if err != nil {
		return false, gerror.Wrap(err, "更新平台刷新令牌")
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return false, gerror.Wrap(err, "读取平台刷新令牌更新结果")
	}
	return rows == 1, nil
}

func (r *MySQLRepository) RevokePlatformSession(ctx context.Context, sessionID string, revokedAt time.Time) error {
	_, err := g.DB().Model("platform_auth_sessions").Ctx(ctx).
		Where("id", sessionID).WhereNull("revoked_at").Data(g.Map{"revoked_at": gtime.New(revokedAt)}).Update()
	if err != nil {
		return gerror.Wrap(err, "撤销平台认证会话")
	}
	return nil
}

func platformAdminFromRow(row platformAdminRow) *model.PlatformAdminIdentity {
	return &model.PlatformAdminIdentity{
		ID: row.ID, Username: row.Username, DisplayName: row.DisplayName,
		PasswordHash: row.PasswordHash, Status: row.Status, TokenVersion: row.TokenVersion,
	}
}
