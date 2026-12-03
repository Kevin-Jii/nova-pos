package middleware

import (
	"context"
	"strings"

	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/identity"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

type claimsContextKey struct{}
type platformClaimsContextKey struct{}
type targetTenantContextKey struct{}

type AccessAuthenticator interface {
	// Authenticate 解析并校验租户访问令牌，确认用户和会话仍然有效。
	Authenticate(ctx context.Context, accessToken string) (*identity.AccessClaims, error)
}

type PlatformAccessAuthenticator interface {
	// Authenticate 解析并校验平台访问令牌，确认管理员会话仍然有效。
	Authenticate(ctx context.Context, accessToken string) (*identity.PlatformAccessClaims, error)
}

type TenantResolver interface {
	// GetTenant 按 ID 查询目标租户，供平台请求解析租户上下文。
	GetTenant(ctx context.Context, tenantID string) (*model.ManagedTenant, error)
}

// Authenticator 返回仅接受 Bearer 访问令牌的中间件，重新校验用户和会话状态，并且只将
// 已验证的声明写入上下文。
func Authenticator(authenticator AccessAuthenticator) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
			r.SetError(fail(consts.CodeUnauthenticated))
			return
		}
		claims, err := authenticator.Authenticate(r.Context(), parts[1])
		if err != nil {
			switch gerror.Code(err).Code() {
			case consts.CodeUnauthenticated.Code(), consts.CodeInvalidCredentials.Code(), consts.CodeSessionExpired.Code(), consts.CodeForbidden.Code():
				r.SetError(err)
			default:
				r.SetError(gerror.WrapCode(consts.CodeInternal, err, "认证请求"))
			}
			return
		}
		r.SetCtx(context.WithValue(r.Context(), claimsContextKey{}, claims))
		r.Middleware.Next()
	}
}

// ClaimsFromContext 从请求上下文取出租户侧访问令牌声明。
func ClaimsFromContext(ctx context.Context) (*identity.AccessClaims, bool) {
	claims, ok := ctx.Value(claimsContextKey{}).(*identity.AccessClaims)
	return claims, ok && claims != nil
}

// PlatformAuthenticator 只接受经平台认证服务重新校验的 platform_admin 令牌。它使用独立
// context key，平台控制器无法意外读取普通租户声明。
func PlatformAuthenticator(authenticator PlatformAccessAuthenticator) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
			r.SetError(fail(consts.CodeUnauthenticated))
			return
		}
		claims, err := authenticator.Authenticate(r.Context(), parts[1])
		if err != nil {
			switch gerror.Code(err).Code() {
			case consts.CodeUnauthenticated.Code(), consts.CodeInvalidCredentials.Code(), consts.CodeSessionExpired.Code(), consts.CodeForbidden.Code():
				r.SetError(err)
			default:
				r.SetError(gerror.WrapCode(consts.CodeInternal, err, "认证平台请求"))
			}
			return
		}
		r.SetCtx(context.WithValue(r.Context(), platformClaimsContextKey{}, claims))
		r.Middleware.Next()
	}
}

// PlatformClaimsFromContext 从请求上下文取出平台管理员访问令牌声明。
func PlatformClaimsFromContext(ctx context.Context) (*identity.PlatformAccessClaims, bool) {
	claims, ok := ctx.Value(platformClaimsContextKey{}).(*identity.PlatformAccessClaims)
	return claims, ok && claims != nil
}

// TargetTenant 从路由 tenantId 解析启用租户，并把数据库返回的可信租户放入上下文。
// 后续控制器不得再次从 body、query 或 header 读取 tenantId。
func TargetTenant(resolver TenantResolver) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		tenantID := strings.TrimSpace(r.GetRouter("tenantId").String())
		if tenantID == "" {
			r.Middleware.Next()
			return
		}
		tenant, err := resolver.GetTenant(r.Context(), tenantID)
		if err != nil {
			switch gerror.Code(err).Code() {
			case consts.CodeInvalidRequest.Code(), consts.CodeNotFound.Code(), consts.CodeForbidden.Code():
				r.SetError(err)
			default:
				r.SetError(gerror.WrapCode(consts.CodeInternal, err, "解析平台目标租户"))
			}
			return
		}
		r.SetCtx(context.WithValue(r.Context(), targetTenantContextKey{}, tenant))
		r.Middleware.Next()
	}
}

// TargetTenantFromContext 从请求上下文取出当前管理的目标租户。
func TargetTenantFromContext(ctx context.Context) (*model.ManagedTenant, bool) {
	tenant, ok := ctx.Value(targetTenantContextKey{}).(*model.ManagedTenant)
	return tenant, ok && tenant != nil
}
