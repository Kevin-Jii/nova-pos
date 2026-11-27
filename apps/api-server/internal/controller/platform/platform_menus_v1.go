package platform

import (
	"context"

	"api-server/api/platform/v1"
	"api-server/internal/service/identity"
)

func (c *ProtectedControllerV1) MyMenus(ctx context.Context, _ *v1.MyMenusReq) (*v1.MyMenusRes, error) {
	if _, err := trustedPlatformAdmin(ctx); err != nil {
		return nil, err
	}
	menus, err := c.menus.ListAuthorizedPlatformMenus(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.MyMenusRes{Menus: menus}, nil
}

func (c *ProtectedControllerV1) ListMenus(ctx context.Context, _ *v1.ListMenusReq) (*v1.ListMenusRes, error) {
	if _, err := trustedPlatformAdmin(ctx); err != nil {
		return nil, err
	}
	items, err := c.menus.ListMenuTree(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.ListMenusRes{Items: items}, nil
}

func (c *ProtectedControllerV1) ListMenuPermissionOptions(ctx context.Context, _ *v1.ListMenuPermissionOptionsReq) (*v1.ListMenuPermissionOptionsRes, error) {
	if _, err := trustedPlatformAdmin(ctx); err != nil {
		return nil, err
	}
	items, err := c.menus.ListPermissionOptions(ctx)
	if err != nil {
		return nil, err
	}
	return &v1.ListMenuPermissionOptionsRes{Items: items}, nil
}

func (c *ProtectedControllerV1) CreateMenu(ctx context.Context, req *v1.CreateMenuReq) (*v1.CreateMenuRes, error) {
	if _, err := trustedPlatformAdmin(ctx); err != nil {
		return nil, err
	}
	item, err := c.menus.CreateMenu(ctx, identity.CreateManagedMenuInput{
		Name: req.Name, Route: req.Route, Icon: req.Icon, ParentID: req.ParentID,
		MenuType: req.MenuType, SortOrder: req.SortOrder, Visible: visibleOrDefault(req.Visible, true),
		PermissionCode: req.PermissionCode, Audience: req.Audience,
	})
	if err != nil {
		return nil, err
	}
	response := v1.CreateMenuRes(*item)
	return &response, nil
}

func (c *ProtectedControllerV1) UpdateMenu(ctx context.Context, req *v1.UpdateMenuReq) (*v1.UpdateMenuRes, error) {
	if _, err := trustedPlatformAdmin(ctx); err != nil {
		return nil, err
	}
	item, err := c.menus.UpdateMenu(ctx, req.MenuID, identity.UpdateManagedMenuInput{
		Name: req.Name, Route: req.Route, Icon: req.Icon, ParentID: req.ParentID,
		MenuType: req.MenuType, SortOrder: req.SortOrder, Visible: visibleOrDefault(req.Visible, true),
		PermissionCode: req.PermissionCode, Audience: req.Audience,
	})
	if err != nil {
		return nil, err
	}
	response := v1.UpdateMenuRes(*item)
	return &response, nil
}

func (c *ProtectedControllerV1) DeleteMenu(ctx context.Context, req *v1.DeleteMenuReq) (*v1.DeleteMenuRes, error) {
	if _, err := trustedPlatformAdmin(ctx); err != nil {
		return nil, err
	}
	if err := c.menus.DeleteMenu(ctx, req.MenuID); err != nil {
		return nil, err
	}
	return &v1.DeleteMenuRes{Deleted: true}, nil
}

func visibleOrDefault(value *bool, fallback bool) bool {
	if value == nil {
		return fallback
	}
	return *value
}
