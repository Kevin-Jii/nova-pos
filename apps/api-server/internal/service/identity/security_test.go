package identity

import (
	"testing"
	"time"
)

func TestPasswordHashAndVerification(t *testing.T) {
	hash, err := HashPassword("correct-horse-battery")
	if err != nil {
		t.Fatal(err)
	}
	if hash == "correct-horse-battery" || !VerifyPassword(hash, "correct-horse-battery") {
		t.Fatal("valid password was not verified")
	}
	if VerifyPassword(hash, "wrong-password") {
		t.Fatal("wrong password was accepted")
	}
}

func TestPasswordPolicy(t *testing.T) {
	if _, err := HashPassword("short"); err == nil {
		t.Fatal("short password must be rejected")
	}
	if _, err := HashPassword(string(make([]byte, 73))); err == nil {
		t.Fatal("passwords longer than bcrypt's 72-byte limit must be rejected")
	}
}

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
	if claims.TenantID != "tenant-1" || claims.StoreID != "store-1" || claims.TokenVersion != 2 {
		t.Fatalf("unexpected claims: %#v", claims)
	}
	if _, err = manager.ParseAccessToken(token, now.Add(16*time.Minute)); err == nil {
		t.Fatal("expired token must be rejected")
	}
}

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
		t.Fatal("refresh tokens are not independently random and hashed")
	}
	if HashRefreshToken(first) != firstHash {
		t.Fatal("refresh token digest is unstable")
	}
}
