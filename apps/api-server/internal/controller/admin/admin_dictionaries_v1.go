package admin

import (
	"context"

	v1 "api-server/api/admin/v1"
	"api-server/internal/service/identity"
)

// ListDictionaryTypes 校验管理身份后分页列出本租户字典类型。
func (c *ControllerV1) ListDictionaryTypes(ctx context.Context, req *v1.ListDictionaryTypesReq) (*v1.ListDictionaryTypesRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.ListDictionaryTypes(ctx, actor, identity.ListManagedDictionaryTypesInput{Keyword: req.Keyword, Status: req.Status, Page: req.Page, PageSize: req.PageSize})
	if err != nil {
		return nil, err
	}
	response := v1.ListDictionaryTypesRes(result)
	return &response, nil
}

// GetDictionaryType 校验管理身份后获取指定字典类型详情。
func (c *ControllerV1) GetDictionaryType(ctx context.Context, req *v1.GetDictionaryTypeReq) (*v1.GetDictionaryTypeRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.GetDictionaryType(ctx, actor, req.TypeID)
	if err != nil {
		return nil, err
	}
	response := v1.GetDictionaryTypeRes(*result)
	return &response, nil
}

// CreateDictionaryType 校验管理身份后创建字典类型，并带上请求 ID。
func (c *ControllerV1) CreateDictionaryType(ctx context.Context, req *v1.CreateDictionaryTypeReq) (*v1.CreateDictionaryTypeRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.CreateDictionaryType(ctx, actor, identity.CreateManagedDictionaryTypeInput{
		Code: req.Code, Name: req.Name, SortOrder: req.SortOrder, Remark: req.Remark, RequestID: requestID(ctx),
	})
	if err != nil {
		return nil, err
	}
	response := v1.CreateDictionaryTypeRes(*result)
	return &response, nil
}

// UpdateDictionaryType 校验管理身份后更新字典类型信息，并带上请求 ID。
func (c *ControllerV1) UpdateDictionaryType(ctx context.Context, req *v1.UpdateDictionaryTypeReq) (*v1.UpdateDictionaryTypeRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.UpdateDictionaryType(ctx, actor, req.TypeID, identity.UpdateManagedDictionaryTypeInput{
		Name: req.Name, SortOrder: req.SortOrder, Remark: req.Remark, RequestID: requestID(ctx),
	})
	if err != nil {
		return nil, err
	}
	response := v1.UpdateDictionaryTypeRes(*result)
	return &response, nil
}

// SetDictionaryTypeStatus 校验管理身份后更新字典类型启用状态。
func (c *ControllerV1) SetDictionaryTypeStatus(ctx context.Context, req *v1.SetDictionaryTypeStatusReq) (*v1.SetDictionaryTypeStatusRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.SetDictionaryTypeStatus(ctx, actor, req.TypeID, req.Status, requestID(ctx))
	if err != nil {
		return nil, err
	}
	response := v1.SetDictionaryTypeStatusRes(*result)
	return &response, nil
}

// DeleteDictionaryType 校验管理身份后删除指定字典类型。
func (c *ControllerV1) DeleteDictionaryType(ctx context.Context, req *v1.DeleteDictionaryTypeReq) (*v1.DeleteDictionaryTypeRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	if err = c.dictionaries.DeleteDictionaryType(ctx, actor, req.TypeID, requestID(ctx)); err != nil {
		return nil, err
	}
	return &v1.DeleteDictionaryTypeRes{}, nil
}

// ListDictionaryItems 校验管理身份后分页列出指定字典类型下的字典项。
func (c *ControllerV1) ListDictionaryItems(ctx context.Context, req *v1.ListDictionaryItemsReq) (*v1.ListDictionaryItemsRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.ListDictionaryItems(ctx, actor, identity.ListManagedDictionaryItemsInput{TypeID: req.TypeID, Keyword: req.Keyword, Status: req.Status, Page: req.Page, PageSize: req.PageSize})
	if err != nil {
		return nil, err
	}
	response := v1.ListDictionaryItemsRes(result)
	return &response, nil
}

// GetDictionaryItem 校验管理身份后获取指定字典项详情。
func (c *ControllerV1) GetDictionaryItem(ctx context.Context, req *v1.GetDictionaryItemReq) (*v1.GetDictionaryItemRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.GetDictionaryItem(ctx, actor, req.ItemID)
	if err != nil {
		return nil, err
	}
	response := v1.GetDictionaryItemRes(*result)
	return &response, nil
}

// CreateDictionaryItem 校验管理身份后在指定类型下创建字典项，并带上请求 ID。
func (c *ControllerV1) CreateDictionaryItem(ctx context.Context, req *v1.CreateDictionaryItemReq) (*v1.CreateDictionaryItemRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.CreateDictionaryItem(ctx, actor, identity.CreateManagedDictionaryItemInput{
		TypeID: req.TypeID, Code: req.Code, Name: req.Name, Value: req.Value, SortOrder: req.SortOrder, Remark: req.Remark, RequestID: requestID(ctx),
	})
	if err != nil {
		return nil, err
	}
	response := v1.CreateDictionaryItemRes(*result)
	return &response, nil
}

// UpdateDictionaryItem 校验管理身份后更新字典项信息，并带上请求 ID。
func (c *ControllerV1) UpdateDictionaryItem(ctx context.Context, req *v1.UpdateDictionaryItemReq) (*v1.UpdateDictionaryItemRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.UpdateDictionaryItem(ctx, actor, req.ItemID, identity.UpdateManagedDictionaryItemInput{
		Name: req.Name, Value: req.Value, SortOrder: req.SortOrder, Remark: req.Remark, RequestID: requestID(ctx),
	})
	if err != nil {
		return nil, err
	}
	response := v1.UpdateDictionaryItemRes(*result)
	return &response, nil
}

// SetDictionaryItemStatus 校验管理身份后更新字典项启用状态。
func (c *ControllerV1) SetDictionaryItemStatus(ctx context.Context, req *v1.SetDictionaryItemStatusReq) (*v1.SetDictionaryItemStatusRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	result, err := c.dictionaries.SetDictionaryItemStatus(ctx, actor, req.ItemID, req.Status, requestID(ctx))
	if err != nil {
		return nil, err
	}
	response := v1.SetDictionaryItemStatusRes(*result)
	return &response, nil
}

// DeleteDictionaryItem 校验管理身份后删除指定字典项。
func (c *ControllerV1) DeleteDictionaryItem(ctx context.Context, req *v1.DeleteDictionaryItemReq) (*v1.DeleteDictionaryItemRes, error) {
	actor, err := managementActor(ctx)
	if err != nil {
		return nil, err
	}
	if err = c.dictionaries.DeleteDictionaryItem(ctx, actor, req.ItemID, requestID(ctx)); err != nil {
		return nil, err
	}
	return &v1.DeleteDictionaryItemRes{}, nil
}
