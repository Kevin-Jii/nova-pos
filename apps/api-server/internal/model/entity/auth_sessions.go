// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package entity

import (
	"github.com/gogf/gf/v2/os/gtime"
)

// AuthSessions is the golang structure for table auth_sessions.
type AuthSessions struct {
	Id               string      `json:"id"               orm:"id"                 ` //
	TenantId         string      `json:"tenantId"         orm:"tenant_id"          ` //
	UserId           string      `json:"userId"           orm:"user_id"            ` //
	RefreshTokenHash string      `json:"refreshTokenHash" orm:"refresh_token_hash" ` //
	TokenVersion     uint        `json:"tokenVersion"     orm:"token_version"      ` //
	DeviceId         string      `json:"deviceId"         orm:"device_id"          ` //
	UserAgent        string      `json:"userAgent"        orm:"user_agent"         ` //
	IpAddress        string      `json:"ipAddress"        orm:"ip_address"         ` //
	ExpiresAt        *gtime.Time `json:"expiresAt"        orm:"expires_at"         ` //
	LastUsedAt       *gtime.Time `json:"lastUsedAt"       orm:"last_used_at"       ` //
	RevokedAt        *gtime.Time `json:"revokedAt"        orm:"revoked_at"         ` //
	CreatedAt        *gtime.Time `json:"createdAt"        orm:"created_at"         ` //
	UpdatedAt        *gtime.Time `json:"updatedAt"        orm:"updated_at"         ` //
}
