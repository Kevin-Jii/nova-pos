package platform

import (
	"context"

	"api-server/api/platform/v1"
	"api-server/internal/consts"
	"api-server/internal/service/identity"
	appMiddleware "api-server/internal/service/middleware"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/frame/g"
)

func (c *PublicControllerV1) Login(ctx context.Context, req *v1.LoginReq) (*v1.LoginRes, error) {
	httpRequest := g.RequestFromCtx(ctx)
	admin, tokens, err := c.authentication.Login(ctx, identity.PlatformLoginInput{
		Username: req.Username, Password: req.Password, DeviceID: req.DeviceID,
		UserAgent: httpRequest.Header.Get("User-Agent"), IPAddress: httpRequest.GetClientIp(),
	})
	if err != nil {
		return nil, err
	}
	return &v1.LoginRes{
		Admin:  v1.Admin{ID: admin.ID, Username: admin.Username, DisplayName: admin.DisplayName},
		Tokens: tokenPairResponse(tokens),
	}, nil
}

func (c *PublicControllerV1) Refresh(ctx context.Context, req *v1.RefreshReq) (*v1.RefreshRes, error) {
	tokens, err := c.authentication.Refresh(ctx, req.RefreshToken)
	if err != nil {
		return nil, err
	}
	return &v1.RefreshRes{Tokens: tokenPairResponse(tokens)}, nil
}

func (c *ProtectedControllerV1) Logout(ctx context.Context, _ *v1.LogoutReq) (*v1.LogoutRes, error) {
	claims, err := platformClaims(ctx)
	if err != nil {
		return nil, err
	}
	if err = c.authentication.Logout(ctx, claims.SessionID); err != nil {
		return nil, err
	}
	return &v1.LogoutRes{LoggedOut: true}, nil
}

func (c *ProtectedControllerV1) Me(ctx context.Context, _ *v1.MeReq) (*v1.MeRes, error) {
	claims, err := platformClaims(ctx)
	if err != nil {
		return nil, err
	}
	admin, err := c.authentication.CurrentAdmin(ctx, claims)
	if err != nil {
		return nil, err
	}
	return (*v1.MeRes)(&v1.Admin{ID: admin.ID, Username: admin.Username, DisplayName: admin.DisplayName}), nil
}

func platformClaims(ctx context.Context) (*identity.PlatformAccessClaims, error) {
	claims, ok := appMiddleware.PlatformClaimsFromContext(ctx)
	if !ok {
		return nil, gerror.NewCode(consts.CodeUnauthenticated)
	}
	return claims, nil
}

func tokenPairResponse(tokens identity.TokenPair) v1.TokenPair {
	return v1.TokenPair{
		AccessToken: tokens.AccessToken, RefreshToken: tokens.RefreshToken,
		AccessExpiry: tokens.AccessExpiry,
	}
}
