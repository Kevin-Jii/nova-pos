package dictionary

import (
	"context"

	v1 "api-server/api/dictionary/v1"
	"api-server/internal/apperr"
	"api-server/internal/consts"
	"api-server/internal/service/identity"
	appMiddleware "api-server/internal/service/middleware"
)

// GetDictionary 按类型编码查询单个启用字典及其启用项。
func (c *ControllerV1) GetDictionary(ctx context.Context, req *v1.GetDictionaryReq) (*v1.GetDictionaryRes, error) {
	actor, err := lookupActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.GetDictionary(ctx, actor, req.TypeCode)
	if err != nil {
		return nil, err
	}
	response := v1.GetDictionaryRes(*result)
	return &response, nil
}

// ListDictionaries 按查询参数中的多个类型编码批量查询启用字典。
func (c *ControllerV1) ListDictionaries(ctx context.Context, req *v1.ListDictionariesReq) (*v1.ListDictionariesRes, error) {
	actor, err := lookupActor(ctx)
	if err != nil {
		return nil, err
	}
	codes, err := identity.ParseDictionaryCodes(req.Codes)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.QueryDictionaries(ctx, actor, codes)
	if err != nil {
		return nil, err
	}
	response := v1.ListDictionariesRes(result)
	return &response, nil
}

// QueryDictionaries 以请求体传入多个类型编码，批量查询启用字典。
func (c *ControllerV1) QueryDictionaries(ctx context.Context, req *v1.QueryDictionariesReq) (*v1.QueryDictionariesRes, error) {
	actor, err := lookupActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.QueryDictionaries(ctx, actor, req.Codes)
	if err != nil {
		return nil, err
	}
	response := v1.QueryDictionariesRes(result)
	return &response, nil
}

// lookupActor 从上下文取出已登录的租户操作者，缺失则返回未登录错误。
func lookupActor(ctx context.Context) (identity.ManagementActor, error) {
	claims, ok := appMiddleware.ClaimsFromContext(ctx)
	if !ok {
		return identity.ManagementActor{}, apperr.New("identity", "账号", consts.CodeUnauthenticated, "")
	}
	return identity.ManagementActor{TenantID: claims.TenantID, UserID: claims.UserID}, nil
}
