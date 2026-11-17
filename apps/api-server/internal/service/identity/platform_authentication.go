package identity

import (
	"context"
	"time"

	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/oklog/ulid/v2"
)

type PlatformIdentityRepository interface {
	FindPlatformAdminByUsername(ctx context.Context, username string) (*model.PlatformAdminIdentity, error)
	FindPlatformAdminByID(ctx context.Context, platformAdminID string) (*model.PlatformAdminIdentity, error)
	CreatePlatformLoginSession(ctx context.Context, session model.PlatformAuthSession, loginAt time.Time) error
	FindPlatformSessionByRefreshHash(ctx context.Context, refreshHash string) (*model.PlatformAuthSession, error)
	FindPlatformSessionByID(ctx context.Context, sessionID string) (*model.PlatformAuthSession, error)
	RotatePlatformRefreshToken(ctx context.Context, sessionID, oldHash, newHash string, usedAt, expiresAt time.Time) (bool, error)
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

func (s *PlatformAuthenticationService) Refresh(ctx context.Context, refreshToken string) (TokenPair, error) {
	now := s.now()
	oldHash := HashRefreshToken(refreshToken)
	session, err := s.repository.FindPlatformSessionByRefreshHash(ctx, oldHash)
	if err != nil {
		return TokenPair{}, gerror.Wrap(err, "查找平台认证会话")
	}
	if session == nil || session.RevokedAt != nil || !session.ExpiresAt.After(now) {
		return TokenPair{}, ErrInvalidCredentials
	}
	admin, err := s.repository.FindPlatformAdminByID(ctx, session.PlatformAdminID)
	if err != nil {
		return TokenPair{}, gerror.Wrap(err, "查找平台管理员")
	}
	if admin == nil || admin.Status != activeStatus || admin.TokenVersion != session.TokenVersion {
		return TokenPair{}, ErrInvalidCredentials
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
		return TokenPair{}, ErrInvalidCredentials
	}
	return s.issuePair(now, admin, session.ID, newRefresh)
}

func (s *PlatformAuthenticationService) Authenticate(
	ctx context.Context,
	accessToken string,
) (*PlatformAccessClaims, error) {
	now := s.now()
	claims, err := s.tokens.ParsePlatformAccessToken(accessToken, now)
	if err != nil {
		return nil, ErrInvalidCredentials
	}
	session, err := s.repository.FindPlatformSessionByID(ctx, claims.SessionID)
	if err != nil {
		return nil, gerror.Wrap(err, "查找平台访问令牌会话")
	}
	if session == nil || session.RevokedAt != nil || !session.ExpiresAt.After(now) ||
		session.PlatformAdminID != claims.PlatformAdminID || session.TokenVersion != claims.TokenVersion {
		return nil, ErrInvalidCredentials
	}
	admin, err := s.repository.FindPlatformAdminByID(ctx, claims.PlatformAdminID)
	if err != nil {
		return nil, gerror.Wrap(err, "查找平台访问令牌管理员")
	}
	if admin == nil || admin.Status != activeStatus || admin.TokenVersion != claims.TokenVersion {
		return nil, ErrInvalidCredentials
	}
	return claims, nil
}

func (s *PlatformAuthenticationService) CurrentAdmin(
	ctx context.Context,
	claims *PlatformAccessClaims,
) (*model.PlatformAdminIdentity, error) {
	if claims == nil || claims.PlatformAdminID == "" {
		return nil, ErrInvalidCredentials
	}
	admin, err := s.repository.FindPlatformAdminByID(ctx, claims.PlatformAdminID)
	if err != nil {
		return nil, gerror.Wrap(err, "查找当前平台管理员")
	}
	if admin == nil || admin.Status != activeStatus || admin.TokenVersion != claims.TokenVersion {
		return nil, ErrInvalidCredentials
	}
	return admin, nil
}

func (s *PlatformAuthenticationService) Logout(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return ErrInvalidCredentials
	}
	if err := s.repository.RevokePlatformSession(ctx, sessionID, s.now()); err != nil {
		return gerror.Wrap(err, "撤销平台认证会话")
	}
	return nil
}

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
