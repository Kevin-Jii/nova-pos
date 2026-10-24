package identity

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	passwordHashCost = 12
	refreshTokenSize = 32
)

var ErrInvalidToken = gerror.New("invalid token")

// AccessClaims carries only trusted identity references. Permissions are loaded
// server-side so role changes do not require embedding large authorization data.
type AccessClaims struct {
	TenantID     string `json:"tenantId"`
	UserID       string `json:"userId"`
	SessionID    string `json:"sessionId"`
	StoreID      string `json:"storeId,omitempty"`
	TokenVersion uint   `json:"tokenVersion"`
	jwt.RegisteredClaims
}

type TokenManager struct {
	issuer    string
	audience  string
	secret    []byte
	accessTTL time.Duration
}

func NewTokenManager(issuer, audience, secret string, accessTTL time.Duration) (*TokenManager, error) {
	if issuer == "" || audience == "" {
		return nil, gerror.New("token issuer and audience are required")
	}
	if len(secret) < 32 {
		return nil, gerror.New("token secret must contain at least 32 bytes")
	}
	if accessTTL <= 0 || accessTTL > time.Hour {
		return nil, gerror.New("access token TTL must be between 1ns and 1h")
	}
	return &TokenManager{
		issuer: issuer, audience: audience, secret: []byte(secret), accessTTL: accessTTL,
	}, nil
}

func HashPassword(password string) (string, error) {
	if len(password) < 10 || len(password) > 128 {
		return "", gerror.New("password length must be between 10 and 128 characters")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), passwordHashCost)
	if err != nil {
		return "", gerror.Wrap(err, "hash password")
	}
	return string(hash), nil
}

func VerifyPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

func (m *TokenManager) IssueAccessToken(
	now time.Time,
	tenantID, userID, sessionID, storeID string,
	tokenVersion uint,
) (string, error) {
	if tenantID == "" || userID == "" || sessionID == "" || tokenVersion == 0 {
		return "", gerror.New("incomplete access token identity")
	}
	claims := AccessClaims{
		TenantID: tenantID, UserID: userID, SessionID: sessionID,
		StoreID: storeID, TokenVersion: tokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: m.issuer, Subject: userID, Audience: jwt.ClaimStrings{m.audience},
			IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(m.accessTTL)),
			NotBefore: jwt.NewNumericDate(now.Add(-30 * time.Second)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
}

func (m *TokenManager) ParseAccessToken(token string, now time.Time) (*AccessClaims, error) {
	claims := &AccessClaims{}
	parsed, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, ErrInvalidToken
		}
		return m.secret, nil
	}, jwt.WithIssuer(m.issuer), jwt.WithAudience(m.audience), jwt.WithTimeFunc(func() time.Time { return now }))
	if err != nil || !parsed.Valid || claims.TenantID == "" || claims.UserID == "" || claims.SessionID == "" || claims.TokenVersion == 0 {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

// NewRefreshToken returns the plaintext token once and its SHA-256 digest for storage.
func NewRefreshToken() (plainText, hash string, err error) {
	buffer := make([]byte, refreshTokenSize)
	if _, err = rand.Read(buffer); err != nil {
		return "", "", gerror.Wrap(err, "generate refresh token")
	}
	plainText = hex.EncodeToString(buffer)
	return plainText, HashRefreshToken(plainText), nil
}

func HashRefreshToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
