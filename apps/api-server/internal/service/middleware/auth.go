package middleware

import (
	"context"
	"strings"

	"api-server/internal/consts"
	"api-server/internal/service/identity"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

type claimsContextKey struct{}

type AccessAuthenticator interface {
	Authenticate(ctx context.Context, accessToken string) (*identity.AccessClaims, error)
}

// Authenticator returns middleware that accepts only a Bearer access token,
// revalidates its user/session state, and writes only verified claims to context.
func Authenticator(authenticator AccessAuthenticator) ghttp.HandlerFunc {
	return func(r *ghttp.Request) {
		parts := strings.Fields(r.Header.Get("Authorization"))
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || parts[1] == "" {
			r.SetError(gerror.NewCode(consts.CodeUnauthenticated))
			return
		}
		claims, err := authenticator.Authenticate(r.Context(), parts[1])
		if err != nil {
			switch gerror.Code(err).Code() {
			case consts.CodeUnauthenticated.Code(), consts.CodeForbidden.Code():
				r.SetError(err)
			default:
				r.SetError(gerror.WrapCode(consts.CodeInternal, err, "authenticate request"))
			}
			return
		}
		r.SetCtx(context.WithValue(r.Context(), claimsContextKey{}, claims))
		r.Middleware.Next()
	}
}

func ClaimsFromContext(ctx context.Context) (*identity.AccessClaims, bool) {
	claims, ok := ctx.Value(claimsContextKey{}).(*identity.AccessClaims)
	return claims, ok && claims != nil
}
