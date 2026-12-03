package identity

import (
	"context"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/oklog/ulid/v2"
)

const (
	activeStatus           = 1
	maxLoginCandidates     = 32
	dummyLoginPasswordHash = "$2a$12$fpmItMvkDkSkiDIO525PZ.eleLePdz7pJs8ABpd4e1MzdFpgXjRSi"
)

// ErrInvalidCredentials 表示登录时用户名或密码不匹配；未知用户也返回同一错误，避免通过响应枚举账号。
var ErrInvalidCredentials = fail(consts.CodeInvalidCredentials)

// ErrSessionExpired 表示访问令牌或刷新会话已失效（过期、撤销或版本不匹配），需要重新登录。
var ErrSessionExpired = fail(consts.CodeSessionExpired)

type IdentityRepository interface {
	// FindUsersByUsername 按用户名查询可登录用户。
	FindUsersByUsername(ctx context.Context, username string) ([]model.UserIdentity, error)
	// FindUserByID 按租户和用户 ID 查询用户。
	FindUserByID(ctx context.Context, tenantID, userID string) (*model.UserIdentity, error)
	// CreateLoginSession 创建租户登录会话。
	CreateLoginSession(ctx context.Context, session model.AuthSession, loginAt time.Time) error
	// FindSessionByRefreshHash 按刷新令牌哈希查询租户认证会话。
	FindSessionByRefreshHash(ctx context.Context, refreshHash string) (*model.AuthSession, error)
	// FindSessionByID 按会话 ID 查询租户认证会话。
	FindSessionByID(ctx context.Context, sessionID string) (*model.AuthSession, error)
	// RotateRefreshToken 在旧哈希匹配时轮换租户刷新令牌。
	RotateRefreshToken(ctx context.Context, sessionID, oldHash, newHash string, usedAt, expiresAt time.Time) (bool, error)
	// RevokeSession 撤销指定的租户认证会话。
	RevokeSession(ctx context.Context, sessionID string, revokedAt time.Time) error
}

type LoginInput struct {
	Username  string
	Password  string
	DeviceID  string
	UserAgent string
	IPAddress string
}

type TokenPair struct {
	AccessToken  string    `json:"accessToken"`
	RefreshToken string    `json:"refreshToken"`
	AccessExpiry time.Time `json:"accessExpiry"`
}

type StoreAccessToken struct {
	AccessToken  string    `json:"accessToken"`
	AccessExpiry time.Time `json:"accessExpiry"`
}

type AuthenticationService struct {
	repository    IdentityRepository
	authorization *AuthorizationService
	tokens        *TokenManager
	refreshTTL    time.Duration
	now           func() time.Time
}

// NewAuthenticationService 构造租户认证服务，注入身份仓储、令牌管理器和刷新令牌有效期。
func NewAuthenticationService(
	repository IdentityRepository,
	tokens *TokenManager,
	refreshTTL time.Duration,
	authorizationRepositories ...AuthorizationRepository,
) (*AuthenticationService, error) {
	if repository == nil || tokens == nil {
		return nil, gerror.New("身份存储库和令牌管理器不能为空")
	}
	if refreshTTL < time.Hour || refreshTTL > 90*24*time.Hour {
		return nil, gerror.New("刷新令牌 TTL 必须在 1h 到 90d 之间")
	}
	if len(authorizationRepositories) > 1 {
		return nil, gerror.New("最多只能提供一个授权存储库")
	}
	service := &AuthenticationService{
		repository: repository,
		tokens:     tokens,
		refreshTTL: refreshTTL,
		now:        time.Now,
	}
	if len(authorizationRepositories) == 1 {
		authorization, err := NewAuthorizationService(authorizationRepositories[0])
		if err != nil {
			return nil, err
		}
		service.authorization = authorization
	}
	return service, nil
}

// Login 按用户名查找有效用户并校验密码后签发访问令牌与刷新令牌。
func (s *AuthenticationService) Login(ctx context.Context, input LoginInput) (*model.UserIdentity, TokenPair, error) {
	candidates, err := s.repository.FindUsersByUsername(ctx, input.Username)
	if err != nil {
		return nil, TokenPair{}, gerror.Wrap(err, "查找登录用户")
	}
	// 租户上下文只能来自服务端已验证的账号记录。用户名允许跨租户重复，因此逐一校验密码；
	// 只有恰好一个账号匹配时才登录，避免客户端指定或伪造租户，也避免相同凭据产生歧义。
	var user *model.UserIdentity
	matches := 0
	if len(candidates) > maxLoginCandidates {
		// 限制恶意跨租户同名账号造成的 bcrypt 工作量；此类异常需要运维排查。
		VerifyPassword(dummyLoginPasswordHash, input.Password)
		return nil, TokenPair{}, ErrInvalidCredentials
	}
	if len(candidates) == 0 {
		// 未知用户名也执行一次同成本校验，降低通过响应时间枚举账号的风险。
		VerifyPassword(dummyLoginPasswordHash, input.Password)
	}
	for i := range candidates {
		candidate := &candidates[i]
		if candidate.Status == activeStatus && VerifyPassword(candidate.PasswordHash, input.Password) {
			matches++
			user = candidate
		}
	}
	if matches != 1 {
		return nil, TokenPair{}, ErrInvalidCredentials
	}

	now := s.now()
	sessionID := ulid.Make().String()
	refreshToken, refreshHash, err := NewRefreshToken()
	if err != nil {
		return nil, TokenPair{}, err
	}
	session := model.AuthSession{
		ID: sessionID, TenantID: user.TenantID, UserID: user.ID,
		RefreshTokenHash: refreshHash, TokenVersion: user.TokenVersion,
		DeviceID: input.DeviceID, UserAgent: input.UserAgent, IPAddress: input.IPAddress,
		ExpiresAt: now.Add(s.refreshTTL),
	}
	pair, err := s.issuePair(now, user, sessionID, "", refreshToken)
	if err != nil {
		return nil, TokenPair{}, err
	}
	if err = s.repository.CreateLoginSession(ctx, session, now); err != nil {
		return nil, TokenPair{}, gerror.Wrap(err, "创建认证会话")
	}
	return user, pair, nil
}

// Refresh 用刷新令牌查找会话并轮换签发新的令牌对。
func (s *AuthenticationService) Refresh(ctx context.Context, refreshToken string) (TokenPair, error) {
	now := s.now()
	oldHash := HashRefreshToken(refreshToken)
	session, err := s.repository.FindSessionByRefreshHash(ctx, oldHash)
	if err != nil {
		return TokenPair{}, gerror.Wrap(err, "查找认证会话")
	}
	if session == nil || session.RevokedAt != nil || !session.ExpiresAt.After(now) {
		return TokenPair{}, ErrSessionExpired
	}
	user, err := s.repository.FindUserByID(ctx, session.TenantID, session.UserID)
	if err != nil {
		return TokenPair{}, gerror.Wrap(err, "查找会话用户")
	}
	if user == nil || user.Status != activeStatus || user.TokenVersion != session.TokenVersion {
		return TokenPair{}, ErrSessionExpired
	}
	newRefresh, newHash, err := NewRefreshToken()
	if err != nil {
		return TokenPair{}, err
	}
	rotated, err := s.repository.RotateRefreshToken(ctx, session.ID, oldHash, newHash, now, now.Add(s.refreshTTL))
	if err != nil {
		return TokenPair{}, gerror.Wrap(err, "轮换刷新令牌")
	}
	if !rotated {
		// 并发使用或重放的刷新令牌会被拒绝。增加令牌族追踪后，仓储还可以撤销整个令牌族。
		return TokenPair{}, ErrSessionExpired
	}
	// 门店作用域需要单独选择和验证。仅凭刷新令牌绝不能让调用方将门店注入可信访问声明。
	return s.issuePair(now, user, session.ID, "", newRefresh)
}

// Authenticate 同时验证 JWT 及其当前服务端身份状态。在以下用户和会话检查成功之前，解析出的声明
// 均不可信。
func (s *AuthenticationService) Authenticate(ctx context.Context, accessToken string) (*AccessClaims, error) {
	now := s.now()
	claims, err := s.tokens.ParseAccessToken(accessToken, now)
	if err != nil {
		return nil, ErrSessionExpired
	}
	session, err := s.repository.FindSessionByID(ctx, claims.SessionID)
	if err != nil {
		return nil, gerror.Wrap(err, "查找访问令牌会话")
	}
	if session == nil || session.RevokedAt != nil || !session.ExpiresAt.After(now) ||
		session.TenantID != claims.TenantID || session.UserID != claims.UserID ||
		session.TokenVersion != claims.TokenVersion {
		return nil, ErrSessionExpired
	}
	user, err := s.repository.FindUserByID(ctx, claims.TenantID, claims.UserID)
	if err != nil {
		return nil, gerror.Wrap(err, "查找访问令牌用户")
	}
	if user == nil || user.Status != activeStatus || user.TokenVersion != claims.TokenVersion {
		return nil, ErrSessionExpired
	}
	if claims.StoreID != "" {
		if s.authorization == nil {
			return nil, fail(consts.CodeInternal)
		}
		allowed, err := s.authorization.CanAccessStore(ctx, claims.TenantID, claims.UserID, claims.StoreID)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, fail(consts.CodeForbidden)
		}
	}
	return claims, nil
}

// Logout 撤销指定认证会话，会话 ID 为空时返回凭证无效。
func (s *AuthenticationService) Logout(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return fail(consts.CodeUnauthenticated)
	}
	if err := s.repository.RevokeSession(ctx, sessionID, s.now()); err != nil {
		return gerror.Wrap(err, "撤销认证会话")
	}
	return nil
}

// CurrentUser 根据中间件已验证的租户身份重新加载用户。两个 ID 都必须来自已验证的声明，绝不能来自
// 请求输入。
func (s *AuthenticationService) CurrentUser(ctx context.Context, claims *AccessClaims) (*model.UserIdentity, error) {
	if claims == nil || claims.TenantID == "" || claims.UserID == "" {
		return nil, fail(consts.CodeUnauthenticated)
	}
	user, err := s.repository.FindUserByID(ctx, claims.TenantID, claims.UserID)
	if err != nil {
		return nil, gerror.Wrap(err, "查找当前用户")
	}
	if user == nil || user.Status != activeStatus || user.TokenVersion != claims.TokenVersion {
		return nil, ErrSessionExpired
	}
	return user, nil
}

// IssueStoreAccessToken 根据数据库中的最新授权校验请求的门店，然后为已认证会话签发访问令牌。
// 按设计，此过程不会创建或轮换刷新令牌。
func (s *AuthenticationService) IssueStoreAccessToken(
	ctx context.Context,
	claims *AccessClaims,
	storeID string,
) (StoreAccessToken, error) {
	if claims == nil || storeID == "" || s.authorization == nil {
		return StoreAccessToken{}, fail(consts.CodeForbidden)
	}
	user, err := s.CurrentUser(ctx, claims)
	if err != nil {
		return StoreAccessToken{}, err
	}
	session, err := s.repository.FindSessionByID(ctx, claims.SessionID)
	if err != nil {
		return StoreAccessToken{}, gerror.Wrap(err, "查找当前会话")
	}
	if session == nil || session.RevokedAt != nil || !session.ExpiresAt.After(s.now()) ||
		session.TenantID != claims.TenantID || session.UserID != claims.UserID ||
		session.TokenVersion != claims.TokenVersion {
		return StoreAccessToken{}, ErrSessionExpired
	}
	allowed, err := s.authorization.CanAccessStore(ctx, claims.TenantID, claims.UserID, storeID)
	if err != nil {
		return StoreAccessToken{}, err
	}
	if !allowed {
		return StoreAccessToken{}, fail(consts.CodeForbidden)
	}
	now := s.now()
	accessToken, err := s.tokens.IssueAccessToken(
		now, user.TenantID, user.ID, claims.SessionID, storeID, user.TokenVersion,
	)
	if err != nil {
		return StoreAccessToken{}, gerror.Wrap(err, "签发门店访问令牌")
	}
	return StoreAccessToken{AccessToken: accessToken, AccessExpiry: now.Add(s.tokens.accessTTL)}, nil
}

// issuePair 为用户签发访问令牌并与刷新令牌组成令牌对。
func (s *AuthenticationService) issuePair(
	now time.Time,
	user *model.UserIdentity,
	sessionID, storeID, refreshToken string,
) (TokenPair, error) {
	access, err := s.tokens.IssueAccessToken(now, user.TenantID, user.ID, sessionID, storeID, user.TokenVersion)
	if err != nil {
		return TokenPair{}, gerror.Wrap(err, "签发访问令牌")
	}
	return TokenPair{
		AccessToken: access, RefreshToken: refreshToken,
		AccessExpiry: now.Add(s.tokens.accessTTL),
	}, nil
}
