package platform

import (
	"context"

	v1 "api-server/api/platform/v1"
	"api-server/internal/service/identity"
)

// ListTenantDictionaryTypes 分页列出目标租户下的字典类型。
func (c *ProtectedControllerV1) ListTenantDictionaryTypes(ctx context.Context, req *v1.ListTenantDictionaryTypesReq) (*v1.ListTenantDictionaryTypesRes, error) {
	actor, err := c.platformRoleActor(ctx, false)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.ListDictionaryTypes(ctx, actor, identity.ListManagedDictionaryTypesInput{Keyword: req.Keyword, Status: req.Status, Page: req.Page, PageSize: req.PageSize})
	if err != nil {
		return nil, err
	}
	response := v1.ListTenantDictionaryTypesRes(result)
	return &response, nil
}

// GetTenantDictionaryType 获取目标租户中指定字典类型的详情。
func (c *ProtectedControllerV1) GetTenantDictionaryType(ctx context.Context, req *v1.GetTenantDictionaryTypeReq) (*v1.GetTenantDictionaryTypeRes, error) {
	actor, err := c.platformRoleActor(ctx, false)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.GetDictionaryType(ctx, actor, req.TypeID)
	if err != nil {
		return nil, err
	}
	response := v1.GetTenantDictionaryTypeRes(*result)
	return &response, nil
}

// CreateTenantDictionaryType 在目标租户下创建字典类型。写操作要求租户启用。
func (c *ProtectedControllerV1) CreateTenantDictionaryType(ctx context.Context, req *v1.CreateTenantDictionaryTypeReq) (*v1.CreateTenantDictionaryTypeRes, error) {
	actor, err := c.platformRoleActor(ctx, true)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.CreateDictionaryType(ctx, actor, identity.CreateManagedDictionaryTypeInput{
		Code: req.Code, Name: req.Name, SortOrder: req.SortOrder, Remark: req.Remark, RequestID: platformRequestID(ctx),
	})
	if err != nil {
		return nil, err
	}
	response := v1.CreateTenantDictionaryTypeRes(*result)
	return &response, nil
}

// UpdateTenantDictionaryType 更新目标租户中的字典类型信息。写操作要求租户启用。
func (c *ProtectedControllerV1) UpdateTenantDictionaryType(ctx context.Context, req *v1.UpdateTenantDictionaryTypeReq) (*v1.UpdateTenantDictionaryTypeRes, error) {
	actor, err := c.platformRoleActor(ctx, true)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.UpdateDictionaryType(ctx, actor, req.TypeID, identity.UpdateManagedDictionaryTypeInput{
		Name: req.Name, SortOrder: req.SortOrder, Remark: req.Remark, RequestID: platformRequestID(ctx),
	})
	if err != nil {
		return nil, err
	}
	response := v1.UpdateTenantDictionaryTypeRes(*result)
	return &response, nil
}

// SetTenantDictionaryTypeStatus 更新目标租户中字典类型的启用状态。写操作要求租户启用。
func (c *ProtectedControllerV1) SetTenantDictionaryTypeStatus(ctx context.Context, req *v1.SetTenantDictionaryTypeStatusReq) (*v1.SetTenantDictionaryTypeStatusRes, error) {
	actor, err := c.platformRoleActor(ctx, true)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.SetDictionaryTypeStatus(ctx, actor, req.TypeID, req.Status, platformRequestID(ctx))
	if err != nil {
		return nil, err
	}
	response := v1.SetTenantDictionaryTypeStatusRes(*result)
	return &response, nil
}

// DeleteTenantDictionaryType 删除目标租户中的指定字典类型。写操作要求租户启用。
func (c *ProtectedControllerV1) DeleteTenantDictionaryType(ctx context.Context, req *v1.DeleteTenantDictionaryTypeReq) (*v1.DeleteTenantDictionaryTypeRes, error) {
	actor, err := c.platformRoleActor(ctx, true)
	if err != nil {
		return nil, err
	}
	if err = c.dictionaries.DeleteDictionaryType(ctx, actor, req.TypeID, platformRequestID(ctx)); err != nil {
		return nil, err
	}
	return &v1.DeleteTenantDictionaryTypeRes{}, nil
}

// ListTenantDictionaryItems 分页列出目标租户指定字典类型下的字典项。
func (c *ProtectedControllerV1) ListTenantDictionaryItems(ctx context.Context, req *v1.ListTenantDictionaryItemsReq) (*v1.ListTenantDictionaryItemsRes, error) {
	actor, err := c.platformRoleActor(ctx, false)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.ListDictionaryItems(ctx, actor, identity.ListManagedDictionaryItemsInput{TypeID: req.TypeID, Keyword: req.Keyword, Status: req.Status, Page: req.Page, PageSize: req.PageSize})
	if err != nil {
		return nil, err
	}
	response := v1.ListTenantDictionaryItemsRes(result)
	return &response, nil
}

// GetTenantDictionaryItem 获取目标租户中指定字典项的详情。
func (c *ProtectedControllerV1) GetTenantDictionaryItem(ctx context.Context, req *v1.GetTenantDictionaryItemReq) (*v1.GetTenantDictionaryItemRes, error) {
	actor, err := c.platformRoleActor(ctx, false)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.GetDictionaryItem(ctx, actor, req.ItemID)
	if err != nil {
		return nil, err
	}
	response := v1.GetTenantDictionaryItemRes(*result)
	return &response, nil
}

// CreateTenantDictionaryItem 在目标租户指定类型下创建字典项。写操作要求租户启用。
func (c *ProtectedControllerV1) CreateTenantDictionaryItem(ctx context.Context, req *v1.CreateTenantDictionaryItemReq) (*v1.CreateTenantDictionaryItemRes, error) {
	actor, err := c.platformRoleActor(ctx, true)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.CreateDictionaryItem(ctx, actor, identity.CreateManagedDictionaryItemInput{
		TypeID: req.TypeID, Code: req.Code, Name: req.Name, Value: req.Value, SortOrder: req.SortOrder, Remark: req.Remark, RequestID: platformRequestID(ctx),
	})
	if err != nil {
		return nil, err
	}
	response := v1.CreateTenantDictionaryItemRes(*result)
	return &response, nil
}

// UpdateTenantDictionaryItem 更新目标租户中的字典项信息。写操作要求租户启用。
func (c *ProtectedControllerV1) UpdateTenantDictionaryItem(ctx context.Context, req *v1.UpdateTenantDictionaryItemReq) (*v1.UpdateTenantDictionaryItemRes, error) {
	actor, err := c.platformRoleActor(ctx, true)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.UpdateDictionaryItem(ctx, actor, req.ItemID, identity.UpdateManagedDictionaryItemInput{
		Name: req.Name, Value: req.Value, SortOrder: req.SortOrder, Remark: req.Remark, RequestID: platformRequestID(ctx),
	})
	if err != nil {
		return nil, err
	}
	response := v1.UpdateTenantDictionaryItemRes(*result)
	return &response, nil
}

// SetTenantDictionaryItemStatus 更新目标租户中字典项的启用状态。写操作要求租户启用。
func (c *ProtectedControllerV1) SetTenantDictionaryItemStatus(ctx context.Context, req *v1.SetTenantDictionaryItemStatusReq) (*v1.SetTenantDictionaryItemStatusRes, error) {
	actor, err := c.platformRoleActor(ctx, true)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.SetDictionaryItemStatus(ctx, actor, req.ItemID, req.Status, platformRequestID(ctx))
	if err != nil {
		return nil, err
	}
	response := v1.SetTenantDictionaryItemStatusRes(*result)
	return &response, nil
}

// DeleteTenantDictionaryItem 删除目标租户中的指定字典项。写操作要求租户启用。
func (c *ProtectedControllerV1) DeleteTenantDictionaryItem(ctx context.Context, req *v1.DeleteTenantDictionaryItemReq) (*v1.DeleteTenantDictionaryItemRes, error) {
	actor, err := c.platformRoleActor(ctx, true)
	if err != nil {
		return nil, err
	}
	if err = c.dictionaries.DeleteDictionaryItem(ctx, actor, req.ItemID, platformRequestID(ctx)); err != nil {
		return nil, err
	}
	return &v1.DeleteTenantDictionaryItemRes{}, nil
}

// GetTenantDictionary 按类型编码查询目标租户的单个启用字典及其启用项。
func (c *ProtectedControllerV1) GetTenantDictionary(ctx context.Context, req *v1.GetTenantDictionaryReq) (*v1.GetTenantDictionaryRes, error) {
	actor, err := c.platformRoleActor(ctx, false)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.GetDictionary(ctx, actor, req.TypeCode)
	if err != nil {
		return nil, err
	}
	response := v1.GetTenantDictionaryRes(*result)
	return &response, nil
}

// ListTenantDictionaries 按查询参数中的多个类型编码批量查询目标租户的启用字典。
func (c *ProtectedControllerV1) ListTenantDictionaries(ctx context.Context, req *v1.ListTenantDictionariesReq) (*v1.ListTenantDictionariesRes, error) {
	actor, err := c.platformRoleActor(ctx, false)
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
	response := v1.ListTenantDictionariesRes(result)
	return &response, nil
}

// QueryTenantDictionaries 以请求体传入多个类型编码，批量查询目标租户的启用字典。
func (c *ProtectedControllerV1) QueryTenantDictionaries(ctx context.Context, req *v1.QueryTenantDictionariesReq) (*v1.QueryTenantDictionariesRes, error) {
	actor, err := c.platformRoleActor(ctx, false)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.QueryDictionaries(ctx, actor, req.Codes)
	if err != nil {
		return nil, err
	}
	response := v1.QueryTenantDictionariesRes(result)
	return &response, nil
}
