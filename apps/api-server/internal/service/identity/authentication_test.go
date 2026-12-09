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

// FindUsersByUsername 测试仓储：按用户名返回内存中的用户列表。
func (f *fakeIdentityRepository) FindUsersByUsername(context.Context, string) ([]model.UserIdentity, error) {
	if f.user == nil {
		return []model.UserIdentity{}, nil
	}
	return []model.UserIdentity{*f.user}, nil
}

// FindUserByID 测试仓储：按 ID 从内存中查询用户。
func (f *fakeIdentityRepository) FindUserByID(context.Context, string, string) (*model.UserIdentity, error) {
	return f.user, nil
}

// CreateLoginSession 测试仓储：把租户登录会话保存到内存。
func (f *fakeIdentityRepository) CreateLoginSession(_ context.Context, session model.AuthSession, loginAt time.Time) error {
	f.loginAt = loginAt
	f.loginCalls++
	if f.user == nil || f.user.Status != activeStatus || f.user.TokenVersion != session.TokenVersion {
		return ErrInvalidCredentials
	}
	f.sessions[session.RefreshTokenHash] = session
	return nil
}

// FindSessionByRefreshHash 测试仓储：按刷新令牌哈希查找租户会话。
func (f *fakeIdentityRepository) FindSessionByRefreshHash(_ context.Context, hash string) (*model.AuthSession, error) {
	session, ok := f.sessions[hash]
	if !ok {
		return nil, nil
	}
	return &session, nil
}

// FindSessionByID 测试仓储：按 ID 查找租户会话。
func (f *fakeIdentityRepository) FindSessionByID(_ context.Context, sessionID string) (*model.AuthSession, error) {
	for _, session := range f.sessions {
		if session.ID == sessionID {
			return &session, nil
		}
	}
	return nil, nil
}

// RotateRefreshToken 测试仓储：在旧哈希匹配时轮换租户刷新令牌。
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

// RevokeSession 测试仓储：把内存中的租户会话标记为已撤销。
func (f *fakeIdentityRepository) RevokeSession(_ context.Context, sessionID string, revokedAt time.Time) error {
	for hash, session := range f.sessions {
		if session.ID == sessionID {
			session.RevokedAt = &revokedAt
			f.sessions[hash] = session
		}
	}
	return nil
}

// TestLoginRefreshRotationAndReplayRejection 验证登录后刷新会轮换令牌，并且旧刷新令牌不能被重放。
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
		Username: "cashier", Password: "correct-horse-battery", DeviceID: "pos-1",
	})
	if err != nil || user.ID != "user-1" || first.AccessToken == "" || first.RefreshToken == "" {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%#v，参数3=%v", user, first, err)
	}
	if repository.loginCalls != 1 || !repository.loginAt.Equal(fixedNow) {
		t.Fatalf("测试未通过：参数1=%s，参数2=%d，参数3=%s", repository.loginAt, repository.loginCalls, fixedNow)
	}
	second, err := service.Refresh(context.Background(), first.RefreshToken)
	if err != nil || second.RefreshToken == first.RefreshToken {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", second, err)
	}
	claims, err := manager.ParseAccessToken(second.AccessToken, fixedNow)
	if err != nil || claims.StoreID != "" {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", claims, err)
	}
	if _, err = service.Refresh(context.Background(), first.RefreshToken); err == nil ||
		gerror.Code(err).Code() != consts.CodeSessionExpired.Code() {
		t.Fatalf("重用刷新令牌应返回 10008，实际=%v", err)
	}
}

// TestAuthenticateRevalidatesUserAndSession 验证鉴权会重新校验用户状态和会话是否仍然有效。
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
		t.Fatalf("测试未通过：参数1=%v", err)
	}

	repository.user.Status = 2
	if _, err = service.Authenticate(context.Background(), pair.AccessToken); err == nil ||
		gerror.Code(err).Code() != consts.CodeSessionExpired.Code() {
		t.Fatalf("停用用户的访问令牌应返回 10008，实际=%v", err)
	}
	repository.user.Status = activeStatus
	repository.user.TokenVersion = 2
	if _, err = service.Authenticate(context.Background(), pair.AccessToken); err == nil {
		t.Fatal("测试未通过")
	}
	repository.user.TokenVersion = 1
	for hash, session := range repository.sessions {
		session.TokenVersion = 2
		repository.sessions[hash] = session
	}
	if _, err = service.Authenticate(context.Background(), pair.AccessToken); err == nil {
		t.Fatal("测试未通过")
	}
	for hash, session := range repository.sessions {
		session.TokenVersion = 1
		session.ExpiresAt = fixedNow
		repository.sessions[hash] = session
	}
	if _, err = service.Authenticate(context.Background(), pair.AccessToken); err == nil {
		t.Fatal("测试未通过")
	}
	for hash, session := range repository.sessions {
		revokedAt := fixedNow
		session.ExpiresAt = fixedNow.Add(time.Hour)
		session.RevokedAt = &revokedAt
		repository.sessions[hash] = session
	}
	if _, err = service.Authenticate(context.Background(), pair.AccessToken); err == nil {
		t.Fatal("测试未通过")
	}
}

// TestIssueStoreAccessTokenUsesVerifiedSessionAndFreshAuthorization 验证签发门店访问令牌会使用已校验会话并刷新授权。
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
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", selected, err)
	}
	selectedClaims, err := manager.ParseAccessToken(selected.AccessToken, fixedNow)
	if err != nil || selectedClaims.StoreID != "store-1" || selectedClaims.SessionID != claims.SessionID {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", selectedClaims, err)
	}

	// 立即撤销数据库授权后，既不能再签发令牌，
	// 也会使已经签发的门店范围令牌失效。
	authorizationRepository.assignedStores = nil
	// 授权数据有 10 秒进程内缓存（见 AuthorizationService）：生产中授权变更路径应调用
	// InvalidateAuthorizationCache 让撤销立即生效，这里同步模拟该动作。
	service.authorization.InvalidateAuthorizationCache()
	if _, err = service.IssueStoreAccessToken(context.Background(), claims, "store-1"); err == nil {
		t.Fatal("测试未通过")
	}
	if _, err = service.Authenticate(context.Background(), selected.AccessToken); err == nil ||
		gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
}

// TestLoginRejectsAmbiguousCredentialsAcrossTenants 验证同一用户名在多个租户都匹配时拒绝登录。
func TestLoginRejectsAmbiguousCredentialsAcrossTenants(t *testing.T) {
	hash, _ := HashPassword("correct-horse-battery")
	repository := &multiUserIdentityRepository{
		fakeIdentityRepository: fakeIdentityRepository{sessions: make(map[string]model.AuthSession)},
		users: []model.UserIdentity{
			{ID: "u1", TenantID: "t1", Username: "cashier", PasswordHash: hash, Status: activeStatus, TokenVersion: 1},
			{ID: "u2", TenantID: "t2", Username: "cashier", PasswordHash: hash, Status: activeStatus, TokenVersion: 1},
		},
	}
	manager, _ := NewTokenManager("nova-pos", "cashier", "0123456789abcdef0123456789abcdef", 15*time.Minute)
	service, _ := NewAuthenticationService(repository, manager, 24*time.Hour)
	if _, _, err := service.Login(context.Background(), LoginInput{Username: "cashier", Password: "correct-horse-battery"}); err == nil {
		t.Fatal("相同用户名和密码匹配多个租户时必须拒绝登录")
	}
	if repository.loginCalls != 0 {
		t.Fatal("歧义凭据不得创建会话")
	}
}

type multiUserIdentityRepository struct {
	fakeIdentityRepository
	users []model.UserIdentity
}

// FindUsersByUsername 测试仓储：按用户名返回内存中的用户列表。
func (f *multiUserIdentityRepository) FindUsersByUsername(context.Context, string) ([]model.UserIdentity, error) {
	return f.users, nil
}

// CreateLoginSession 测试仓储：把租户登录会话保存到内存。
func (f *multiUserIdentityRepository) CreateLoginSession(_ context.Context, session model.AuthSession, loginAt time.Time) error {
	f.loginAt = loginAt
	f.loginCalls++
	f.sessions[session.RefreshTokenHash] = session
	return nil
}

// TestLoginSelectsTheSinglePasswordMatchAcrossTenants 验证跨租户同名时只存在一个密码匹配则选择该用户。
func TestLoginSelectsTheSinglePasswordMatchAcrossTenants(t *testing.T) {
	firstHash, _ := HashPassword("first-tenant-password")
	secondHash, _ := HashPassword("second-tenant-password")
	repository := &multiUserIdentityRepository{
		fakeIdentityRepository: fakeIdentityRepository{sessions: make(map[string]model.AuthSession)},
		users: []model.UserIdentity{
			{ID: "u1", TenantID: "t1", Username: "cashier", PasswordHash: firstHash, Status: activeStatus, TokenVersion: 1},
			{ID: "u2", TenantID: "t2", Username: "cashier", PasswordHash: secondHash, Status: activeStatus, TokenVersion: 1},
		},
	}
	manager, _ := NewTokenManager("nova-pos", "cashier", "0123456789abcdef0123456789abcdef", 15*time.Minute)
	service, _ := NewAuthenticationService(repository, manager, 24*time.Hour)
	user, _, err := service.Login(context.Background(), LoginInput{Username: "cashier", Password: "second-tenant-password"})
	if err != nil || user.TenantID != "t2" || repository.loginCalls != 1 {
		t.Fatalf("应由服务端凭据唯一确定租户：user=%#v err=%v calls=%d", user, err, repository.loginCalls)
	}
}

// TestLoginRejectsExcessiveCrossTenantCandidates 验证跨租户同名候选过多时拒绝登录。
func TestLoginRejectsExcessiveCrossTenantCandidates(t *testing.T) {
	hash, _ := HashPassword("correct-horse-battery")
	users := make([]model.UserIdentity, maxLoginCandidates+1)
	for i := range users {
		users[i] = model.UserIdentity{ID: "u", TenantID: "t", Username: "cashier", PasswordHash: hash, Status: activeStatus, TokenVersion: 1}
	}
	repository := &multiUserIdentityRepository{
		fakeIdentityRepository: fakeIdentityRepository{sessions: make(map[string]model.AuthSession)},
		users:                  users,
	}
	manager, _ := NewTokenManager("nova-pos", "cashier", "0123456789abcdef0123456789abcdef", 15*time.Minute)
	service, _ := NewAuthenticationService(repository, manager, 24*time.Hour)
	if _, _, err := service.Login(context.Background(), LoginInput{Username: "cashier", Password: "correct-horse-battery"}); err == nil {
		t.Fatal("同名候选超过安全上限时必须拒绝登录")
	}
	if repository.loginCalls != 0 {
		t.Fatal("候选过多时不得创建会话")
	}
}

// TestLoginRejectsWrongPasswordAndDisabledUser 验证错误密码或用户已停用时拒绝登录。
func TestLoginRejectsWrongPasswordAndDisabledUser(t *testing.T) {
	hash, _ := HashPassword("correct-horse-battery")
	repository := &fakeIdentityRepository{
		user:     &model.UserIdentity{ID: "u", TenantID: "t", PasswordHash: hash, Status: activeStatus, TokenVersion: 1},
		sessions: make(map[string]model.AuthSession),
	}
	manager, _ := NewTokenManager("nova-pos", "cashier", "0123456789abcdef0123456789abcdef", 15*time.Minute)
	service, _ := NewAuthenticationService(repository, manager, 24*time.Hour)
	if _, _, err := service.Login(context.Background(), LoginInput{Password: "wrong-password"}); err == nil ||
		gerror.Code(err).Code() != consts.CodeInvalidCredentials.Code() {
		t.Fatalf("错误密码应返回 10007，实际=%v", err)
	}
	repository.user.Status = 2
	if _, _, err := service.Login(context.Background(), LoginInput{Password: "correct-horse-battery"}); err == nil ||
		gerror.Code(err).Code() != consts.CodeInvalidCredentials.Code() {
		t.Fatalf("停用用户应返回 10007，实际=%v", err)
	}
}

// TestLoginSignsTokensBeforePersistingSession 验证登录会先签发令牌再持久化会话。
func TestLoginSignsTokensBeforePersistingSession(t *testing.T) {
	hash, _ := HashPassword("correct-horse-battery")
	repository := &fakeIdentityRepository{
		user:     &model.UserIdentity{TenantID: "tenant", PasswordHash: hash, Status: activeStatus, TokenVersion: 1},
		sessions: make(map[string]model.AuthSession),
	}
	manager, _ := NewTokenManager("nova-pos", "cashier", "0123456789abcdef0123456789abcdef", 15*time.Minute)
	service, _ := NewAuthenticationService(repository, manager, 24*time.Hour)
	if _, _, err := service.Login(context.Background(), LoginInput{Password: "correct-horse-battery"}); err == nil {
		t.Fatal("测试未通过")
	}
	if repository.loginCalls != 0 || len(repository.sessions) != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%d", repository.loginCalls, len(repository.sessions))
	}
}
