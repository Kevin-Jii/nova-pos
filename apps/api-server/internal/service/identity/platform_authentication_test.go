package identity

import (
	"context"
	"testing"

	"github.com/gogf/gf/v2/errors/gerror"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"
)

type fakePlatformIdentityRepository struct {
	admin    *model.PlatformAdminIdentity
	sessions map[string]model.PlatformAuthSession
}

// FindPlatformAdminByUsername 测试仓储：按用户名查找内存中的平台管理员。
func (f *fakePlatformIdentityRepository) FindPlatformAdminByUsername(context.Context, string) (*model.PlatformAdminIdentity, error) {
	return f.admin, nil
}

// FindPlatformAdminByID 测试仓储：按 ID 查找内存中的平台管理员。
func (f *fakePlatformIdentityRepository) FindPlatformAdminByID(context.Context, string) (*model.PlatformAdminIdentity, error) {
	return f.admin, nil
}

// CreatePlatformLoginSession 测试仓储：把平台登录会话保存到内存。
func (f *fakePlatformIdentityRepository) CreatePlatformLoginSession(_ context.Context, session model.PlatformAuthSession, _ time.Time) error {
	if f.admin == nil || f.admin.Status != activeStatus || f.admin.TokenVersion != session.TokenVersion {
		return ErrInvalidCredentials
	}
	f.sessions[session.RefreshTokenHash] = session
	return nil
}

// FindPlatformSessionByRefreshHash 测试仓储：按刷新令牌哈希查找平台会话。
func (f *fakePlatformIdentityRepository) FindPlatformSessionByRefreshHash(_ context.Context, hash string) (*model.PlatformAuthSession, error) {
	session, ok := f.sessions[hash]
	if !ok {
		return nil, nil
	}
	return &session, nil
}

// FindPlatformSessionByID 测试仓储：按 ID 查找平台会话。
func (f *fakePlatformIdentityRepository) FindPlatformSessionByID(_ context.Context, sessionID string) (*model.PlatformAuthSession, error) {
	for _, session := range f.sessions {
		if session.ID == sessionID {
			return &session, nil
		}
	}
	return nil, nil
}

// RotatePlatformRefreshToken 测试仓储：在旧哈希匹配时轮换平台刷新令牌。
func (f *fakePlatformIdentityRepository) RotatePlatformRefreshToken(_ context.Context, sessionID, oldHash, newHash string, _, expiresAt time.Time) (bool, error) {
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

// RevokePlatformSession 测试仓储：把内存中的平台会话标记为已撤销。
func (f *fakePlatformIdentityRepository) RevokePlatformSession(_ context.Context, sessionID string, revokedAt time.Time) error {
	for hash, session := range f.sessions {
		if session.ID == sessionID {
			session.RevokedAt = &revokedAt
			f.sessions[hash] = session
		}
	}
	return nil
}

// newPlatformAuthenticationFixture 测试辅助：构造平台认证服务及其内存仓储和令牌管理器。
func newPlatformAuthenticationFixture(t *testing.T) (*PlatformAuthenticationService, *fakePlatformIdentityRepository, *TokenManager, time.Time) {
	t.Helper()
	hash, err := HashPassword("correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	repository := &fakePlatformIdentityRepository{
		admin: &model.PlatformAdminIdentity{
			ID: "platform-admin-1", Username: "root", DisplayName: "平台管理员",
			PasswordHash: hash, Status: activeStatus, TokenVersion: 1,
		},
		sessions: make(map[string]model.PlatformAuthSession),
	}
	tokens, err := NewTokenManager("nova-pos", "nova-pos-platform-admins", "0123456789abcdef0123456789abcdef", 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	service, err := NewPlatformAuthenticationService(repository, tokens, 30*24*time.Hour)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	service.now = func() time.Time { return now }
	return service, repository, tokens, now
}

// TestPlatformLoginRefreshAuthenticateAndLogout 验证平台登录、刷新、鉴权和退出的完整流程。
func TestPlatformLoginRefreshAuthenticateAndLogout(t *testing.T) {
	service, repository, tokens, now := newPlatformAuthenticationFixture(t)
	admin, first, err := service.Login(context.Background(), PlatformLoginInput{
		Username: "root", Password: "correct-horse-battery", DeviceID: "platform-console",
	})
	if err != nil || admin.ID != "platform-admin-1" || first.AccessToken == "" || first.RefreshToken == "" {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%#v，参数3=%v", admin, first, err)
	}
	claims, err := tokens.ParsePlatformAccessToken(first.AccessToken, now)
	if err != nil || claims.PlatformAdminID != admin.ID {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", claims, err)
	}
	if _, err = service.Authenticate(context.Background(), first.AccessToken); err != nil {
		t.Fatal(err)
	}
	second, err := service.Refresh(context.Background(), first.RefreshToken)
	if err != nil || second.RefreshToken == first.RefreshToken {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", second, err)
	}
	if _, err = service.Refresh(context.Background(), first.RefreshToken); err == nil {
		t.Fatal("刷新令牌重放必须失败")
	}
	secondClaims, err := tokens.ParsePlatformAccessToken(second.AccessToken, now)
	if err != nil {
		t.Fatal(err)
	}
	if err = service.Logout(context.Background(), secondClaims.SessionID); err != nil {
		t.Fatal(err)
	}
	if _, err = service.Authenticate(context.Background(), second.AccessToken); err == nil {
		t.Fatal("注销后访问令牌必须失效")
	}
	if len(repository.sessions) != 1 {
		t.Fatalf("测试未通过：参数1=%d", len(repository.sessions))
	}
}

// TestPlatformAuthenticationRejectsWrongPasswordDisabledAdminAndTenantToken 验证错误密码、已停用管理员和租户令牌都会被平台认证拒绝。
func TestPlatformAuthenticationRejectsWrongPasswordDisabledAdminAndTenantToken(t *testing.T) {
	service, repository, tenantTokens, now := newPlatformAuthenticationFixture(t)
	if _, _, err := service.Login(context.Background(), PlatformLoginInput{Username: "root", Password: "wrong-password"}); err == nil ||
		gerror.Code(err).Code() != consts.CodeInvalidCredentials.Code() {
		t.Fatalf("错误密码应返回 10007，实际=%v", err)
	}
	repository.admin.Status = 2
	if _, _, err := service.Login(context.Background(), PlatformLoginInput{Username: "root", Password: "correct-horse-battery"}); err == nil ||
		gerror.Code(err).Code() != consts.CodeInvalidCredentials.Code() {
		t.Fatalf("停用平台管理员应返回 10007，实际=%v", err)
	}
	repository.admin.Status = activeStatus
	tenantToken, err := tenantTokens.IssueAccessToken(now, "tenant-1", "user-1", "session-1", "", 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = service.Authenticate(context.Background(), tenantToken); err == nil ||
		gerror.Code(err).Code() != consts.CodeSessionExpired.Code() {
		t.Fatalf("租户令牌应返回 10008，实际=%v", err)
	}
}
