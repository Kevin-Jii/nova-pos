package identity

import (
	"context"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/oklog/ulid/v2"
)

type PlatformIdentityRepository interface {
	// FindPlatformAdminByUsername 按用户名查询平台管理员。
	FindPlatformAdminByUsername(ctx context.Context, username string) (*model.PlatformAdminIdentity, error)
	// FindPlatformAdminByID 按 ID 查询平台管理员。
	FindPlatformAdminByID(ctx context.Context, platformAdminID string) (*model.PlatformAdminIdentity, error)
	// CreatePlatformLoginSession 创建平台登录会话。
	CreatePlatformLoginSession(ctx context.Context, session model.PlatformAuthSession, loginAt time.Time) error
	// FindPlatformSessionByRefreshHash 按刷新令牌哈希查询平台认证会话。
	FindPlatformSessionByRefreshHash(ctx context.Context, refreshHash string) (*model.PlatformAuthSession, error)
	// FindPlatformSessionByID 按会话 ID 查询平台认证会话。
	FindPlatformSessionByID(ctx context.Context, sessionID string) (*model.PlatformAuthSession, error)
	// RotatePlatformRefreshToken 在旧哈希匹配时轮换平台刷新令牌。
	RotatePlatformRefreshToken(ctx context.Context, sessionID, oldHash, newHash string, usedAt, expiresAt time.Time) (bool, error)
	// RevokePlatformSession 撤销指定的平台认证会话。
	RevokePlatformSession(ctx context.Context, sessionID string, revokedAt time.Time) error
}

type PlatformLoginInput struct {
	Username  string
	Password  string
	DeviceID  string
	UserAgent string
	IPAddress string
}

type PlatformAuthenticationService struct {
	repository PlatformIdentityRepository
	tokens     *TokenManager
	refreshTTL time.Duration
	now        func() time.Time
}

// NewPlatformAuthenticationService 构造平台认证服务，注入平台身份仓储、令牌管理器和刷新令牌有效期。
func NewPlatformAuthenticationService(
	repository PlatformIdentityRepository,
	tokens *TokenManager,
	refreshTTL time.Duration,
) (*PlatformAuthenticationService, error) {
	if repository == nil || tokens == nil {
		return nil, gerror.New("平台身份存储库和令牌管理器不能为空")
	}
	if refreshTTL < time.Hour || refreshTTL > 90*24*time.Hour {
		return nil, gerror.New("平台刷新令牌 TTL 必须在 1h 到 90d 之间")
	}
	return &PlatformAuthenticationService{
		repository: repository, tokens: tokens, refreshTTL: refreshTTL, now: time.Now,
	}, nil
}

// Login 按用户名查找平台管理员并校验密码后签发访问令牌与刷新令牌。
func (s *PlatformAuthenticationService) Login(
	ctx context.Context,
	input PlatformLoginInput,
) (*model.PlatformAdminIdentity, TokenPair, error) {
	admin, err := s.repository.FindPlatformAdminByUsername(ctx, input.Username)
	if err != nil {
		return nil, TokenPair{}, gerror.Wrap(err, "查找平台管理员")
	}
	passwordHash := dummyLoginPasswordHash
	if admin != nil {
		passwordHash = admin.PasswordHash
	}
	if !VerifyPassword(passwordHash, input.Password) || admin == nil || admin.Status != activeStatus {
		return nil, TokenPair{}, ErrInvalidCredentials
	}
	now := s.now()
	sessionID := ulid.Make().String()
	refreshToken, refreshHash, err := NewRefreshToken()
	if err != nil {
		return nil, TokenPair{}, err
	}
	session := model.PlatformAuthSession{
		ID: sessionID, PlatformAdminID: admin.ID, RefreshTokenHash: refreshHash,
		TokenVersion: admin.TokenVersion, DeviceID: input.DeviceID, UserAgent: input.UserAgent,
		IPAddress: input.IPAddress, ExpiresAt: now.Add(s.refreshTTL),
	}
	pair, err := s.issuePair(now, admin, sessionID, refreshToken)
	if err != nil {
		return nil, TokenPair{}, err
	}
	if err = s.repository.CreatePlatformLoginSession(ctx, session, now); err != nil {
		return nil, TokenPair{}, gerror.Wrap(err, "创建平台认证会话")
	}
	return admin, pair, nil
}

// Refresh 用刷新令牌查找平台会话并轮换签发新的令牌对。
func (s *PlatformAuthenticationService) Refresh(ctx context.Context, refreshToken string) (TokenPair, error) {
	now := s.now()
	oldHash := HashRefreshToken(refreshToken)
	session, err := s.repository.FindPlatformSessionByRefreshHash(ctx, oldHash)
	if err != nil {
		return TokenPair{}, gerror.Wrap(err, "查找平台认证会话")
	}
	if session == nil || session.RevokedAt != nil || !session.ExpiresAt.After(now) {
		return TokenPair{}, ErrSessionExpired
	}
	admin, err := s.repository.FindPlatformAdminByID(ctx, session.PlatformAdminID)
	if err != nil {
		return TokenPair{}, gerror.Wrap(err, "查找平台管理员")
	}
	if admin == nil || admin.Status != activeStatus || admin.TokenVersion != session.TokenVersion {
		return TokenPair{}, ErrSessionExpired
	}
	newRefresh, newHash, err := NewRefreshToken()
	if err != nil {
		return TokenPair{}, err
	}
	rotated, err := s.repository.RotatePlatformRefreshToken(ctx, session.ID, oldHash, newHash, now, now.Add(s.refreshTTL))
	if err != nil {
		return TokenPair{}, gerror.Wrap(err, "轮换平台刷新令牌")
	}
	if !rotated {
		return TokenPair{}, ErrSessionExpired
	}
	return s.issuePair(now, admin, session.ID, newRefresh)
}

// Authenticate 解析平台访问令牌并校验会话仍然有效。
func (s *PlatformAuthenticationService) Authenticate(
	ctx context.Context,
	accessToken string,
) (*PlatformAccessClaims, error) {
	now := s.now()
	claims, err := s.tokens.ParsePlatformAccessToken(accessToken, now)
	if err != nil {
		return nil, ErrSessionExpired
	}
	session, err := s.repository.FindPlatformSessionByID(ctx, claims.SessionID)
	if err != nil {
		return nil, gerror.Wrap(err, "查找平台访问令牌会话")
	}
	if session == nil || session.RevokedAt != nil || !session.ExpiresAt.After(now) ||
		session.PlatformAdminID != claims.PlatformAdminID || session.TokenVersion != claims.TokenVersion {
		return nil, ErrSessionExpired
	}
	admin, err := s.repository.FindPlatformAdminByID(ctx, claims.PlatformAdminID)
	if err != nil {
		return nil, gerror.Wrap(err, "查找平台访问令牌管理员")
	}
	if admin == nil || admin.Status != activeStatus || admin.TokenVersion != claims.TokenVersion {
		return nil, ErrSessionExpired
	}
	return claims, nil
}

// CurrentAdmin 根据令牌声明加载当前平台管理员身份。
func (s *PlatformAuthenticationService) CurrentAdmin(
	ctx context.Context,
	claims *PlatformAccessClaims,
) (*model.PlatformAdminIdentity, error) {
	if claims == nil || claims.PlatformAdminID == "" {
		return nil, fail(consts.CodeUnauthenticated)
	}
	admin, err := s.repository.FindPlatformAdminByID(ctx, claims.PlatformAdminID)
	if err != nil {
		return nil, gerror.Wrap(err, "查找当前平台管理员")
	}
	if admin == nil || admin.Status != activeStatus || admin.TokenVersion != claims.TokenVersion {
		return nil, ErrSessionExpired
	}
	return admin, nil
}

// Logout 撤销指定平台认证会话，会话 ID 为空时返回凭证无效。
func (s *PlatformAuthenticationService) Logout(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return fail(consts.CodeUnauthenticated)
	}
	if err := s.repository.RevokePlatformSession(ctx, sessionID, s.now()); err != nil {
		return gerror.Wrap(err, "撤销平台认证会话")
	}
	return nil
}

// issuePair 为平台管理员签发访问令牌并与刷新令牌组成令牌对。
func (s *PlatformAuthenticationService) issuePair(
	now time.Time,
	admin *model.PlatformAdminIdentity,
	sessionID, refreshToken string,
) (TokenPair, error) {
	accessToken, err := s.tokens.IssuePlatformAccessToken(now, admin.ID, sessionID, admin.TokenVersion)
	if err != nil {
		return TokenPair{}, gerror.Wrap(err, "签发平台访问令牌")
	}
	return TokenPair{
		AccessToken: accessToken, RefreshToken: refreshToken,
		AccessExpiry: now.Add(s.tokens.accessTTL),
	}, nil
}
