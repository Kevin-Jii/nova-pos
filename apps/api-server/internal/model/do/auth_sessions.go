// =================================================================================
// Code generated and maintained by GoFrame CLI tool. DO NOT EDIT.
// =================================================================================

package do

import (
	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gtime"
)

// AuthSessions is the golang structure of table auth_sessions for DAO operations like Where/Data.
type AuthSessions struct {
	g.Meta           `orm:"table:auth_sessions, do:true"`
	Id               any         //
	TenantId         any         //
	UserId           any         //
	RefreshTokenHash any         //
	TokenVersion     any         //
	DeviceId         any         //
	UserAgent        any         //
	IpAddress        any         //
	ExpiresAt        *gtime.Time //
	LastUsedAt       *gtime.Time //
	RevokedAt        *gtime.Time //
	CreatedAt        *gtime.Time //
	UpdatedAt        *gtime.Time //
}
