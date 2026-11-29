package platform

import (
	"context"

	"api-server/api/platform/v1"
	"api-server/internal/consts"
	"api-server/internal/service/identity"
	appMiddleware "api-server/internal/service/middleware"

	"github.com/gogf/gf/v2/frame/g"
)

// Login 校验平台管理员账号密码并签发令牌，同时记录设备、UA 和客户端 IP。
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

// Refresh 使用刷新令牌换取新的平台访问令牌对。
func (c *PublicControllerV1) Refresh(ctx context.Context, req *v1.RefreshReq) (*v1.RefreshRes, error) {
	tokens, err := c.authentication.Refresh(ctx, req.RefreshToken)
	if err != nil {
		return nil, err
	}
	return &v1.RefreshRes{Tokens: tokenPairResponse(tokens)}, nil
}

// Logout 注销当前平台管理员会话。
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

// Me 返回当前登录的平台管理员资料。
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

// platformClaims 从上下文取出平台管理员访问声明，缺失时返回未登录错误。
func platformClaims(ctx context.Context) (*identity.PlatformAccessClaims, error) {
	claims, ok := appMiddleware.PlatformClaimsFromContext(ctx)
	if !ok {
		return nil, fail(consts.CodeUnauthenticated)
	}
	return claims, nil
}

// tokenPairResponse 把内部令牌对转换为接口响应结构。
func tokenPairResponse(tokens identity.TokenPair) v1.TokenPair {
	return v1.TokenPair{
		AccessToken: tokens.AccessToken, RefreshToken: tokens.RefreshToken,
		AccessExpiry: tokens.AccessExpiry,
	}
}
