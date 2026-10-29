package identity

import (
	"context"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/oklog/ulid/v2"
)

const activeStatus = 1

var ErrInvalidCredentials = gerror.NewCode(consts.CodeUnauthenticated)

type IdentityRepository interface {
	FindUserByTenantUsername(ctx context.Context, tenantCode, username string) (*model.UserIdentity, error)
	FindUserByID(ctx context.Context, tenantID, userID string) (*model.UserIdentity, error)
	CreateLoginSession(ctx context.Context, session model.AuthSession, loginAt time.Time) error
	FindSessionByRefreshHash(ctx context.Context, refreshHash string) (*model.AuthSession, error)
	FindSessionByID(ctx context.Context, sessionID string) (*model.AuthSession, error)
	RotateRefreshToken(ctx context.Context, sessionID, oldHash, newHash string, usedAt, expiresAt time.Time) (bool, error)
	RevokeSession(ctx context.Context, sessionID string, revokedAt time.Time) error
}

type LoginInput struct {
	TenantCode string
	Username   string
	Password   string
	DeviceID   string
	UserAgent  string
	IPAddress  string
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

func NewAuthenticationService(
	repository IdentityRepository,
	tokens *TokenManager,
	refreshTTL time.Duration,
	authorizationRepositories ...AuthorizationRepository,
) (*AuthenticationService, error) {
	if repository == nil || tokens == nil {
		return nil, gerror.New("identity repository and token manager are required")
	}
	if refreshTTL < time.Hour || refreshTTL > 90*24*time.Hour {
		return nil, gerror.New("refresh token TTL must be between 1h and 90d")
	}
	if len(authorizationRepositories) > 1 {
		return nil, gerror.New("at most one authorization repository is allowed")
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

func (s *AuthenticationService) Login(ctx context.Context, input LoginInput) (*model.UserIdentity, TokenPair, error) {
	user, err := s.repository.FindUserByTenantUsername(ctx, input.TenantCode, input.Username)
	if err != nil {
		return nil, TokenPair{}, gerror.Wrap(err, "find login user")
	}
	if user == nil || user.Status != activeStatus || !VerifyPassword(user.PasswordHash, input.Password) {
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
		return nil, TokenPair{}, gerror.Wrap(err, "create authentication session")
	}
	return user, pair, nil
}

func (s *AuthenticationService) Refresh(ctx context.Context, refreshToken string) (TokenPair, error) {
	now := s.now()
	oldHash := HashRefreshToken(refreshToken)
	session, err := s.repository.FindSessionByRefreshHash(ctx, oldHash)
	if err != nil {
		return TokenPair{}, gerror.Wrap(err, "find authentication session")
	}
	if session == nil || session.RevokedAt != nil || !session.ExpiresAt.After(now) {
		return TokenPair{}, ErrInvalidCredentials
	}
	user, err := s.repository.FindUserByID(ctx, session.TenantID, session.UserID)
	if err != nil {
		return TokenPair{}, gerror.Wrap(err, "find session user")
	}
	if user == nil || user.Status != activeStatus || user.TokenVersion != session.TokenVersion {
		return TokenPair{}, ErrInvalidCredentials
	}
	newRefresh, newHash, err := NewRefreshToken()
	if err != nil {
		return TokenPair{}, err
	}
	rotated, err := s.repository.RotateRefreshToken(ctx, session.ID, oldHash, newHash, now, now.Add(s.refreshTTL))
	if err != nil {
		return TokenPair{}, gerror.Wrap(err, "rotate refresh token")
	}
	if !rotated {
		// A concurrent or replayed refresh token is rejected. The repository may
		// additionally revoke the entire token family when family tracking is added.
		return TokenPair{}, ErrInvalidCredentials
	}
	// Store scope is selected and verified separately. A refresh token alone must
	// never let the caller inject a store into trusted access claims.
	return s.issuePair(now, user, session.ID, "", newRefresh)
}

// Authenticate verifies both the JWT and its current server-side identity state.
// Parsed claims are not trusted until the user and session checks below succeed.
func (s *AuthenticationService) Authenticate(ctx context.Context, accessToken string) (*AccessClaims, error) {
	now := s.now()
	claims, err := s.tokens.ParseAccessToken(accessToken, now)
	if err != nil {
		return nil, ErrInvalidCredentials
	}
	session, err := s.repository.FindSessionByID(ctx, claims.SessionID)
	if err != nil {
		return nil, gerror.Wrap(err, "find access token session")
	}
	if session == nil || session.RevokedAt != nil || !session.ExpiresAt.After(now) ||
		session.TenantID != claims.TenantID || session.UserID != claims.UserID ||
		session.TokenVersion != claims.TokenVersion {
		return nil, ErrInvalidCredentials
	}
	user, err := s.repository.FindUserByID(ctx, claims.TenantID, claims.UserID)
	if err != nil {
		return nil, gerror.Wrap(err, "find access token user")
	}
	if user == nil || user.Status != activeStatus || user.TokenVersion != claims.TokenVersion {
		return nil, ErrInvalidCredentials
	}
	if claims.StoreID != "" {
		if s.authorization == nil {
			return nil, gerror.NewCode(consts.CodeInternal)
		}
		allowed, err := s.authorization.CanAccessStore(ctx, claims.TenantID, claims.UserID, claims.StoreID)
		if err != nil {
			return nil, err
		}
		if !allowed {
			return nil, gerror.NewCode(consts.CodeForbidden)
		}
	}
	return claims, nil
}

func (s *AuthenticationService) Logout(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return ErrInvalidCredentials
	}
	if err := s.repository.RevokeSession(ctx, sessionID, s.now()); err != nil {
		return gerror.Wrap(err, "revoke authentication session")
	}
	return nil
}

// CurrentUser reloads the user under the tenant identity already verified by
// middleware. Both IDs must come from verified claims, never request input.
func (s *AuthenticationService) CurrentUser(ctx context.Context, claims *AccessClaims) (*model.UserIdentity, error) {
	if claims == nil || claims.TenantID == "" || claims.UserID == "" {
		return nil, ErrInvalidCredentials
	}
	user, err := s.repository.FindUserByID(ctx, claims.TenantID, claims.UserID)
	if err != nil {
		return nil, gerror.Wrap(err, "find current user")
	}
	if user == nil || user.Status != activeStatus || user.TokenVersion != claims.TokenVersion {
		return nil, ErrInvalidCredentials
	}
	return user, nil
}

// IssueStoreAccessToken validates the requested store against fresh database
// authorization, then issues an access token for the already authenticated
// session. It deliberately does not create or rotate a refresh token.
func (s *AuthenticationService) IssueStoreAccessToken(
	ctx context.Context,
	claims *AccessClaims,
	storeID string,
) (StoreAccessToken, error) {
	if claims == nil || storeID == "" || s.authorization == nil {
		return StoreAccessToken{}, gerror.NewCode(consts.CodeForbidden)
	}
	user, err := s.CurrentUser(ctx, claims)
	if err != nil {
		return StoreAccessToken{}, err
	}
	session, err := s.repository.FindSessionByID(ctx, claims.SessionID)
	if err != nil {
		return StoreAccessToken{}, gerror.Wrap(err, "find current session")
	}
	if session == nil || session.RevokedAt != nil || !session.ExpiresAt.After(s.now()) ||
		session.TenantID != claims.TenantID || session.UserID != claims.UserID ||
		session.TokenVersion != claims.TokenVersion {
		return StoreAccessToken{}, ErrInvalidCredentials
	}
	allowed, err := s.authorization.CanAccessStore(ctx, claims.TenantID, claims.UserID, storeID)
	if err != nil {
		return StoreAccessToken{}, err
	}
	if !allowed {
		return StoreAccessToken{}, gerror.NewCode(consts.CodeForbidden)
	}
	now := s.now()
	accessToken, err := s.tokens.IssueAccessToken(
		now, user.TenantID, user.ID, claims.SessionID, storeID, user.TokenVersion,
	)
	if err != nil {
		return StoreAccessToken{}, gerror.Wrap(err, "issue store access token")
	}
	return StoreAccessToken{AccessToken: accessToken, AccessExpiry: now.Add(s.tokens.accessTTL)}, nil
}

func (s *AuthenticationService) issuePair(
	now time.Time,
	user *model.UserIdentity,
	sessionID, storeID, refreshToken string,
) (TokenPair, error) {
	access, err := s.tokens.IssueAccessToken(now, user.TenantID, user.ID, sessionID, storeID, user.TokenVersion)
	if err != nil {
		return TokenPair{}, gerror.Wrap(err, "issue access token")
	}
	return TokenPair{
		AccessToken: access, RefreshToken: refreshToken,
		AccessExpiry: now.Add(s.tokens.accessTTL),
	}, nil
}
