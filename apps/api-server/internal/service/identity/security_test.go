package identity

import (
	"testing"
	"time"
)

// TestPasswordHashAndVerification 验证密码哈希与验证明文匹配、错误密码不匹配。
func TestPasswordHashAndVerification(t *testing.T) {
	hash, err := HashPassword("correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "correct-horse-battery" || !VerifyPassword(hash, "correct-horse-battery") {
		t.Fatal("测试未通过")
	}
	if VerifyPassword(hash, "wrong-password") {
		t.Fatal("测试未通过")
	}
}

// TestPasswordPolicy 验证密码长度不在 10 到 72 字节时拒绝哈希。
func TestPasswordPolicy(t *testing.T) {
	if _, err := HashPassword("short"); err == nil {
		t.Fatal("测试未通过")
	}
	if _, err := HashPassword(string(make([]byte, 73))); err == nil {
		t.Fatal("测试未通过")
	}
}

// TestAccessTokenRoundTripAndExpiry 验证访问令牌可以签发并解析，过期令牌会被拒绝。
func TestAccessTokenRoundTripAndExpiry(t *testing.T) {
	manager, err := NewTokenManager("nova-pos", "cashier", "0123456789abcdef0123456789abcdef", 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	token, err := manager.IssueAccessToken(now, "tenant-1", "user-1", "session-1", "store-1", 2)
	if err != nil {
		t.Fatal(err)
	}
	claims, err := manager.ParseAccessToken(token, now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if claims.IdentityType != IdentityTypeTenantUser || claims.TenantID != "tenant-1" || claims.StoreID != "store-1" || claims.TokenVersion != 2 {
		t.Fatalf("测试未通过：参数1=%#v", claims)
	}
	if _, err = manager.ParseAccessToken(token, now.Add(16*time.Minute)); err == nil {
		t.Fatal("测试未通过")
	}
}

// TestPlatformAndTenantAccessTokensAreMutuallyExclusive 验证平台令牌和租户令牌不能互相解析。
func TestPlatformAndTenantAccessTokensAreMutuallyExclusive(t *testing.T) {
	manager, err := NewTokenManager("nova-pos", "nova-pos-clients", "0123456789abcdef0123456789abcdef", 15*time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	tenantToken, err := manager.IssueAccessToken(now, "tenant-1", "user-1", "tenant-session", "", 2)
	if err != nil {
		t.Fatal(err)
	}
	platformToken, err := manager.IssuePlatformAccessToken(now, "platform-admin-1", "platform-session", 3)
	if err != nil {
		t.Fatal(err)
	}
	platformClaims, err := manager.ParsePlatformAccessToken(platformToken, now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if platformClaims.IdentityType != IdentityTypePlatformAdmin || platformClaims.PlatformAdminID != "platform-admin-1" || platformClaims.TokenVersion != 3 {
		t.Fatalf("测试未通过：参数1=%#v", platformClaims)
	}
	if _, err = manager.ParseAccessToken(platformToken, now.Add(time.Minute)); err == nil {
		t.Fatal("平台令牌不得通过租户令牌解析")
	}
	if _, err = manager.ParsePlatformAccessToken(tenantToken, now.Add(time.Minute)); err == nil {
		t.Fatal("租户令牌不得通过平台令牌解析")
	}
}

// TestRefreshTokensAreRandomAndStoredAsHashes 验证刷新令牌随机生成，并且只以哈希形式保存。
func TestRefreshTokensAreRandomAndStoredAsHashes(t *testing.T) {
	first, firstHash, err := NewRefreshToken()
	if err != nil {
		t.Fatal(err)
	}
	second, secondHash, err := NewRefreshToken()
	if err != nil {
		t.Fatal(err)
	}
	if first == second || firstHash == secondHash || first == firstHash {
		t.Fatal("测试未通过")
	}
	if HashRefreshToken(first) != firstHash {
		t.Fatal("测试未通过")
	}
}
