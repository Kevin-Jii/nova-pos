package identity

import (
	"context"
	"testing"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

type fakeIdentityRepository struct {
	user       *model.UserIdentity
	sessions   map[string]model.AuthSession
	loginAt    time.Time
	loginCalls int
}

func (f *fakeIdentityRepository) FindUserByTenantUsername(context.Context, string, string) (*model.UserIdentity, error) {
	return f.user, nil
}
func (f *fakeIdentityRepository) FindUserByID(context.Context, string, string) (*model.UserIdentity, error) {
	return f.user, nil
}
func (f *fakeIdentityRepository) CreateLoginSession(_ context.Context, session model.AuthSession, loginAt time.Time) error {
	f.loginAt = loginAt
	f.loginCalls++
	if f.user == nil || f.user.Status != activeStatus || f.user.TokenVersion != session.TokenVersion {
		return ErrInvalidCredentials
	}
	f.sessions[session.RefreshTokenHash] = session
	return nil
}
func (f *fakeIdentityRepository) FindSessionByRefreshHash(_ context.Context, hash string) (*model.AuthSession, error) {
	session, ok := f.sessions[hash]
	if !ok {
		return nil, nil
	}
	return &session, nil
}
func (f *fakeIdentityRepository) FindSessionByID(_ context.Context, sessionID string) (*model.AuthSession, error) {
	for _, session := range f.sessions {
		if session.ID == sessionID {
			return &session, nil
		}
	}
	return nil, nil
}
func (f *fakeIdentityRepository) RotateRefreshToken(_ context.Context, sessionID, oldHash, newHash string, _, expiresAt time.Time) (bool, error) {
	session, ok := f.sessions[oldHash]
	if !ok || session.ID != sessionID {
		return false, nil
	}
	delete(f.sessions, oldHash)
	session.RefreshTokenHash = newHash
	session.ExpiresAt = expiresAt
	f.sessions[newHash] = session
	return true, nil
}
func (f *fakeIdentityRepository) RevokeSession(_ context.Context, sessionID string, revokedAt time.Time) error {
	for hash, session := range f.sessions {
		if session.ID == sessionID {
			session.RevokedAt = &revokedAt
			f.sessions[hash] = session
		}
	}
	return nil
}

func TestLoginRefreshRotationAndReplayRejection(t *testing.T) {
	hash, err := HashPassword("correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	repository := &fakeIdentityRepository{
		user: &model.UserIdentity{
			ID: "user-1", TenantID: "tenant-1", Username: "cashier",
			PasswordHash: hash, Status: activeStatus, TokenVersion: 1,
		},
		sessions: make(map[string]model.AuthSession),
	}
	manager, err := NewTokenManager("nova-pos", "cashier", "0123456789abcdef0123456789abcdef", 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	service, err := NewAuthenticationService(repository, manager, 30*24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	fixedNow := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	service.now = func() time.Time { return fixedNow }

	user, first, err := service.Login(context.Background(), LoginInput{
		TenantCode: "demo", Username: "cashier", Password: "correct-horse-battery", DeviceID: "pos-1",
	})
	if err != nil || user.ID != "user-1" || first.AccessToken == "" || first.RefreshToken == "" {
		t.Fatalf("login failed: user=%#v pair=%#v err=%v", user, first, err)
	}
	if repository.loginCalls != 1 || !repository.loginAt.Equal(fixedNow) {
		t.Fatalf("login persistence timestamp=%s calls=%d, want %s and one call", repository.loginAt, repository.loginCalls, fixedNow)
	}
	second, err := service.Refresh(context.Background(), first.RefreshToken)
	if err != nil || second.RefreshToken == first.RefreshToken {
		t.Fatalf("refresh failed: pair=%#v err=%v", second, err)
	}
	claims, err := manager.ParseAccessToken(second.AccessToken, fixedNow)
	if err != nil || claims.StoreID != "" {
		t.Fatalf("refreshed access token must not contain store: %#v %v", claims, err)
	}
	if _, err = service.Refresh(context.Background(), first.RefreshToken); err == nil {
		t.Fatal("replayed refresh token was accepted")
	}
}

func TestAuthenticateRevalidatesUserAndSession(t *testing.T) {
	hash, _ := HashPassword("correct-horse-battery")
	repository := &fakeIdentityRepository{
		user: &model.UserIdentity{
			ID: "user-1", TenantID: "tenant-1", PasswordHash: hash,
			Status: activeStatus, TokenVersion: 1,
		},
		sessions: make(map[string]model.AuthSession),
	}
	manager, _ := NewTokenManager("nova-pos", "cashier", "0123456789abcdef0123456789abcdef", 15*time.Minute)
	service, _ := NewAuthenticationService(repository, manager, 24*time.Hour)
	fixedNow := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	service.now = func() time.Time { return fixedNow }
	_, pair, err := service.Login(context.Background(), LoginInput{Password: "correct-horse-battery"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = service.Authenticate(context.Background(), pair.AccessToken); err != nil {
		t.Fatalf("valid access token rejected: %v", err)
	}

	repository.user.Status = 2
	if _, err = service.Authenticate(context.Background(), pair.AccessToken); err == nil {
		t.Fatal("disabled user access token accepted")
	}
	repository.user.Status = activeStatus
	repository.user.TokenVersion = 2
	if _, err = service.Authenticate(context.Background(), pair.AccessToken); err == nil {
		t.Fatal("stale user token version accepted")
	}
	repository.user.TokenVersion = 1
	for hash, session := range repository.sessions {
		session.TokenVersion = 2
		repository.sessions[hash] = session
	}
	if _, err = service.Authenticate(context.Background(), pair.AccessToken); err == nil {
		t.Fatal("stale session token version accepted")
	}
	for hash, session := range repository.sessions {
		session.TokenVersion = 1
		session.ExpiresAt = fixedNow
		repository.sessions[hash] = session
	}
	if _, err = service.Authenticate(context.Background(), pair.AccessToken); err == nil {
		t.Fatal("expired session access token accepted")
	}
	for hash, session := range repository.sessions {
		revokedAt := fixedNow
		session.ExpiresAt = fixedNow.Add(time.Hour)
		session.RevokedAt = &revokedAt
		repository.sessions[hash] = session
	}
	if _, err = service.Authenticate(context.Background(), pair.AccessToken); err == nil {
		t.Fatal("revoked session access token accepted")
	}
}

func TestIssueStoreAccessTokenUsesVerifiedSessionAndFreshAuthorization(t *testing.T) {
	hash, _ := HashPassword("correct-horse-battery")
	identityRepository := &fakeIdentityRepository{
		user: &model.UserIdentity{
			ID: "user-1", TenantID: "tenant-1", Username: "cashier", PasswordHash: hash,
			Status: activeStatus, TokenVersion: 1,
		},
		sessions: make(map[string]model.AuthSession),
	}
	authorizationRepository := &fakeAuthorizationRepository{
		roles:          []model.RoleGrant{{DataScope: DataScopeAssignedStores}},
		assignedStores: []model.StoreScope{{StoreID: "store-1", Code: "S1"}},
	}
	manager, _ := NewTokenManager("nova-pos", "cashier", "0123456789abcdef0123456789abcdef", 15*time.Minute)
	service, err := NewAuthenticationService(identityRepository, manager, 24*time.Hour, authorizationRepository)
	if err != nil {
		t.Fatal(err)
	}
	fixedNow := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	service.now = func() time.Time { return fixedNow }
	_, pair, err := service.Login(context.Background(), LoginInput{Password: "correct-horse-battery"})
	if err != nil {
		t.Fatal(err)
	}
	claims, err := service.Authenticate(context.Background(), pair.AccessToken)
	if err != nil {
		t.Fatal(err)
	}
	selected, err := service.IssueStoreAccessToken(context.Background(), claims, "store-1")
	if err != nil || selected.AccessToken == "" {
		t.Fatalf("issue selected-store token: token=%#v err=%v", selected, err)
	}
	selectedClaims, err := manager.ParseAccessToken(selected.AccessToken, fixedNow)
	if err != nil || selectedClaims.StoreID != "store-1" || selectedClaims.SessionID != claims.SessionID {
		t.Fatalf("selected claims=%#v err=%v", selectedClaims, err)
	}

	// Revoking the database grant immediately prevents another token from being
	// issued and invalidates an already-issued store-scoped token.
	authorizationRepository.assignedStores = nil
	if _, err = service.IssueStoreAccessToken(context.Background(), claims, "store-1"); err == nil {
		t.Fatal("removed store grant was accepted")
	}
	if _, err = service.Authenticate(context.Background(), selected.AccessToken); err == nil ||
		gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("removed store grant did not invalidate scoped token: %v", err)
	}
}

func TestLoginRejectsWrongPasswordAndDisabledUser(t *testing.T) {
	hash, _ := HashPassword("correct-horse-battery")
	repository := &fakeIdentityRepository{
		user:     &model.UserIdentity{ID: "u", TenantID: "t", PasswordHash: hash, Status: activeStatus, TokenVersion: 1},
		sessions: make(map[string]model.AuthSession),
	}
	manager, _ := NewTokenManager("nova-pos", "cashier", "0123456789abcdef0123456789abcdef", 15*time.Minute)
	service, _ := NewAuthenticationService(repository, manager, 24*time.Hour)
	if _, _, err := service.Login(context.Background(), LoginInput{Password: "wrong-password"}); err == nil {
		t.Fatal("wrong password was accepted")
	}
	repository.user.Status = 2
	if _, _, err := service.Login(context.Background(), LoginInput{Password: "correct-horse-battery"}); err == nil {
		t.Fatal("disabled user was accepted")
	}
}

func TestLoginSignsTokensBeforePersistingSession(t *testing.T) {
	hash, _ := HashPassword("correct-horse-battery")
	repository := &fakeIdentityRepository{
		user:     &model.UserIdentity{TenantID: "tenant", PasswordHash: hash, Status: activeStatus, TokenVersion: 1},
		sessions: make(map[string]model.AuthSession),
	}
	manager, _ := NewTokenManager("nova-pos", "cashier", "0123456789abcdef0123456789abcdef", 15*time.Minute)
	service, _ := NewAuthenticationService(repository, manager, 24*time.Hour)
	if _, _, err := service.Login(context.Background(), LoginInput{Password: "correct-horse-battery"}); err == nil {
		t.Fatal("incomplete token identity unexpectedly signed")
	}
	if repository.loginCalls != 0 || len(repository.sessions) != 0 {
		t.Fatalf("failed token issuance persisted state: calls=%d sessions=%d", repository.loginCalls, len(repository.sessions))
	}
}
