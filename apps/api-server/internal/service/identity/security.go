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

	IdentityTypeTenantUser    = "tenant_user"
	IdentityTypePlatformAdmin = "platform_admin"
)

var ErrInvalidToken = gerror.New("令牌无效")

// AccessClaims 仅携带可信身份引用。权限在服务端加载，因此角色变更无需在令牌中嵌入大量授权数据。
type AccessClaims struct {
	IdentityType string `json:"identityType"`
	TenantID     string `json:"tenantId"`
	UserID       string `json:"userId"`
	SessionID    string `json:"sessionId"`
	StoreID      string `json:"storeId,omitempty"`
	TokenVersion uint   `json:"tokenVersion"`
	jwt.RegisteredClaims
}

// PlatformAccessClaims 与租户声明结构分离。它不允许携带 tenantId；目标租户必须由平台路由
// 明确指定并在服务端验证，绝不能通过平台 JWT 隐式注入。
type PlatformAccessClaims struct {
	IdentityType    string `json:"identityType"`
	PlatformAdminID string `json:"platformAdminId"`
	SessionID       string `json:"sessionId"`
	TokenVersion    uint   `json:"tokenVersion"`
	jwt.RegisteredClaims
}

type TokenManager struct {
	issuer    string
	audience  string
	secret    []byte
	accessTTL time.Duration
}

// NewTokenManager 构造令牌管理器，校验签发者、受众、密钥长度和访问令牌有效期。
func NewTokenManager(issuer, audience, secret string, accessTTL time.Duration) (*TokenManager, error) {
	if issuer == "" || audience == "" {
		return nil, gerror.New("令牌签发者和受众不能为空")
	}
	if len(secret) < 32 {
		return nil, gerror.New("令牌密钥必须至少包含 32 字节")
	}
	if accessTTL <= 0 || accessTTL > time.Hour {
		return nil, gerror.New("访问令牌 TTL 必须在 1ns 到 1h 之间")
	}
	return &TokenManager{
		issuer: issuer, audience: audience, secret: []byte(secret), accessTTL: accessTTL,
	}, nil
}

// HashPassword 用 bcrypt 对 10 到 72 字节的密码生成哈希。
func HashPassword(password string) (string, error) {
	if len(password) < 10 || len(password) > 72 {
		return "", gerror.New("密码长度必须在 10 到 72 字节之间")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), passwordHashCost)
	if err != nil {
		return "", gerror.Wrap(err, "计算密码哈希")
	}
	return string(hash), nil
}

// VerifyPassword 比对明文密码与 bcrypt 哈希是否匹配。
func VerifyPassword(hash, password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)) == nil
}

// IssueAccessToken 为租户用户签发 HS256 访问令牌，包含会话、门店和令牌版本。
func (m *TokenManager) IssueAccessToken(
	now time.Time,
	tenantID, userID, sessionID, storeID string,
	tokenVersion uint,
) (string, error) {
	if tenantID == "" || userID == "" || sessionID == "" || tokenVersion == 0 {
		return "", gerror.New("访问令牌身份信息不完整")
	}
	claims := AccessClaims{
		IdentityType: IdentityTypeTenantUser,
		TenantID:     tenantID, UserID: userID, SessionID: sessionID,
		StoreID: storeID, TokenVersion: tokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: m.issuer, Subject: userID, Audience: jwt.ClaimStrings{m.audience},
			IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(m.accessTTL)),
			NotBefore: jwt.NewNumericDate(now.Add(-30 * time.Second)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
}

// ParseAccessToken 解析并校验租户访问令牌，算法不匹配或无效时返回错误。
func (m *TokenManager) ParseAccessToken(token string, now time.Time) (*AccessClaims, error) {
	claims := &AccessClaims{}
	parsed, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, ErrInvalidToken
		}
		return m.secret, nil
	}, jwt.WithIssuer(m.issuer), jwt.WithAudience(m.audience), jwt.WithTimeFunc(func() time.Time { return now }))
	if err != nil || !parsed.Valid || claims.IdentityType != IdentityTypeTenantUser ||
		claims.TenantID == "" || claims.UserID == "" || claims.SessionID == "" || claims.TokenVersion == 0 {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

// IssuePlatformAccessToken 为平台管理员签发 HS256 访问令牌，包含会话和令牌版本。
func (m *TokenManager) IssuePlatformAccessToken(
	now time.Time,
	platformAdminID, sessionID string,
	tokenVersion uint,
) (string, error) {
	if platformAdminID == "" || sessionID == "" || tokenVersion == 0 {
		return "", gerror.New("平台访问令牌身份信息不完整")
	}
	claims := PlatformAccessClaims{
		IdentityType: IdentityTypePlatformAdmin, PlatformAdminID: platformAdminID,
		SessionID: sessionID, TokenVersion: tokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: m.issuer, Subject: platformAdminID, Audience: jwt.ClaimStrings{m.audience},
			IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(m.accessTTL)),
			NotBefore: jwt.NewNumericDate(now.Add(-30 * time.Second)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(m.secret)
}

// ParsePlatformAccessToken 解析并校验平台访问令牌，算法不匹配或无效时返回错误。
func (m *TokenManager) ParsePlatformAccessToken(token string, now time.Time) (*PlatformAccessClaims, error) {
	claims := &PlatformAccessClaims{}
	parsed, err := jwt.ParseWithClaims(token, claims, func(token *jwt.Token) (interface{}, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, ErrInvalidToken
		}
		return m.secret, nil
	}, jwt.WithIssuer(m.issuer), jwt.WithAudience(m.audience), jwt.WithTimeFunc(func() time.Time { return now }))
	if err != nil || !parsed.Valid || claims.IdentityType != IdentityTypePlatformAdmin ||
		claims.PlatformAdminID == "" || claims.SessionID == "" || claims.TokenVersion == 0 {
		return nil, ErrInvalidToken
	}
	return claims, nil
}

// NewRefreshToken 返回一次明文令牌及其用于存储的 SHA-256 摘要。
func NewRefreshToken() (plainText, hash string, err error) {
	buffer := make([]byte, refreshTokenSize)
	if _, err = rand.Read(buffer); err != nil {
		return "", "", gerror.Wrap(err, "生成刷新令牌")
	}
	plainText = hex.EncodeToString(buffer)
	return plainText, HashRefreshToken(plainText), nil
}

// HashRefreshToken 对刷新令牌计算 SHA-256 并返回十六进制摘要，用于会话查找。
func HashRefreshToken(token string) string {
	hash := sha256.Sum256([]byte(token))
	return hex.EncodeToString(hash[:])
}
