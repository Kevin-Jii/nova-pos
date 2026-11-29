package auth

import (
	"context"

	"api-server/api/auth/v1"
	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/identity"
	appMiddleware "api-server/internal/service/middleware"

	"github.com/gogf/gf/v2/frame/g"
)

// Login 校验账号密码并签发令牌，同时记录设备、UA 和客户端 IP。
func (c *PublicControllerV1) Login(ctx context.Context, req *v1.LoginReq) (*v1.LoginRes, error) {
	httpRequest := g.RequestFromCtx(ctx)
	user, tokens, err := c.authentication.Login(ctx, identity.LoginInput{
		Username:  req.Username,
		Password:  req.Password,
		DeviceID:  req.DeviceID,
		UserAgent: httpRequest.Header.Get("User-Agent"),
		IPAddress: httpRequest.GetClientIp(),
	})
	if err != nil {
		return nil, err
	}
	return &v1.LoginRes{
		User: v1.User{
			ID: user.ID, TenantID: user.TenantID, Username: user.Username,
			DisplayName: user.DisplayName,
		},
		Tokens: tokenPairResponse(tokens),
	}, nil
}

// Refresh 使用刷新令牌换取新的访问令牌对。
func (c *PublicControllerV1) Refresh(ctx context.Context, req *v1.RefreshReq) (*v1.RefreshRes, error) {
	tokens, err := c.authentication.Refresh(ctx, req.RefreshToken)
	if err != nil {
		return nil, err
	}
	return &v1.RefreshRes{Tokens: tokenPairResponse(tokens)}, nil
}

// Logout 注销当前会话，使对应刷新令牌失效。
func (c *ProtectedControllerV1) Logout(ctx context.Context, _ *v1.LogoutReq) (*v1.LogoutRes, error) {
	claims, err := verifiedClaims(ctx)
	if err != nil {
		return nil, err
	}
	if err = c.authentication.Logout(ctx, claims.SessionID); err != nil {
		return nil, err
	}
	return &v1.LogoutRes{LoggedOut: true}, nil
}

// Me 返回当前登录用户、已选门店和数据范围。
func (c *ProtectedControllerV1) Me(ctx context.Context, _ *v1.MeReq) (*v1.MeRes, error) {
	claims, user, authorization, err := c.currentIdentity(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.MeRes{
		TenantID: claims.TenantID, UserID: claims.UserID, StoreID: claims.StoreID,
		Username: user.Username, DisplayName: user.DisplayName, DataScope: authorization.DataScope,
	}, nil
}

// MyStores 返回当前用户可访问的门店列表。
func (c *ProtectedControllerV1) MyStores(ctx context.Context, _ *v1.MyStoresReq) (*v1.MyStoresRes, error) {
	_, _, authorization, err := c.currentIdentity(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.MyStoresRes{Stores: storeResponses(authorization.Stores)}, nil
}

// MyPermissions 返回当前用户的权限码列表。
func (c *ProtectedControllerV1) MyPermissions(ctx context.Context, _ *v1.MyPermissionsReq) (*v1.MyPermissionsRes, error) {
	_, _, authorization, err := c.currentIdentity(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.MyPermissionsRes{Permissions: authorization.Permissions}, nil
}

// MyMenus 返回当前用户可见的菜单树。
func (c *ProtectedControllerV1) MyMenus(ctx context.Context, _ *v1.MyMenusReq) (*v1.MyMenusRes, error) {
	_, _, authorization, err := c.currentIdentity(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.MyMenusRes{Menus: menuResponses(authorization.Menus)}, nil
}

// SelectStore 为指定门店签发带门店范围的访问令牌。
func (c *ProtectedControllerV1) SelectStore(ctx context.Context, req *v1.SelectStoreReq) (*v1.SelectStoreRes, error) {
	claims, err := verifiedClaims(ctx)
	if err != nil {
		return nil, err
	}
	token, err := c.authentication.IssueStoreAccessToken(ctx, claims, req.StoreID)
	if err != nil {
		return nil, err
	}
	return &v1.SelectStoreRes{
		AccessToken: token.AccessToken, AccessExpiry: token.AccessExpiry, StoreID: req.StoreID,
	}, nil
}

// currentIdentity 根据令牌取出当前用户与授权信息；已选门店不在授权范围内时拒绝。
func (c *ProtectedControllerV1) currentIdentity(
	ctx context.Context,
) (*identity.AccessClaims, *model.UserIdentity, identity.Authorization, error) {
	claims, err := verifiedClaims(ctx)
	if err != nil {
		return nil, nil, identity.Authorization{}, err
	}
	if c.authorization == nil {
		return nil, nil, identity.Authorization{}, fail(consts.CodeInternal)
	}
	user, err := c.authentication.CurrentUser(ctx, claims)
	if err != nil {
		return nil, nil, identity.Authorization{}, err
	}
	authorization, err := c.authorization.GetAuthorization(ctx, claims.TenantID, claims.UserID)
	if err != nil {
		return nil, nil, identity.Authorization{}, err
	}
	if claims.StoreID != "" && !containsStore(authorization.Stores, claims.StoreID) {
		return nil, nil, identity.Authorization{}, fail(consts.CodeForbidden)
	}
	return claims, user, authorization, nil
}

// containsStore 判断门店范围列表中是否包含指定门店。
func containsStore(stores []model.StoreScope, storeID string) bool {
	for _, store := range stores {
		if store.StoreID == storeID {
			return true
		}
	}
	return false
}

// storeResponses 把门店范围转换为接口响应结构。
func storeResponses(stores []model.StoreScope) []v1.Store {
	result := make([]v1.Store, 0, len(stores))
	for _, store := range stores {
		result = append(result, v1.Store{StoreID: store.StoreID, Code: store.Code, Name: store.Name})
	}
	return result
}

// menuResponses 把菜单树递归转换为接口响应结构。
func menuResponses(menus []*model.MenuNode) []*v1.MenuNode {
	result := make([]*v1.MenuNode, 0, len(menus))
	for _, menu := range menus {
		result = append(result, &v1.MenuNode{
			Code: menu.Code, Name: menu.Name, Route: menu.Route, Icon: menu.Icon, Type: menu.Type,
			Children: menuResponses(menu.Children),
		})
	}
	return result
}

// verifiedClaims 从上下文取出已认证的访问声明，缺失时返回未登录错误。
func verifiedClaims(ctx context.Context) (*identity.AccessClaims, error) {
	claims, ok := appMiddleware.ClaimsFromContext(ctx)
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
