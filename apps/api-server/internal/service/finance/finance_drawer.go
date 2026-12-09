package finance

// 钱箱服务：钱箱的列表、创建、更新、启停与默认钱箱设置（自 finance.go 拆分）。

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"
)

// ListDrawers 校验班次读权限后列出当前门店的钱箱，没有数据时返回空列表。
func (s *Service) ListDrawers(ctx context.Context, actor Actor, storeID string) ([]model.CashDrawer, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionShiftRead); err != nil {
		return nil, err
	}
	values, err := s.repository.ListDrawers(ctx, actor.TenantID, storeID)
	if err != nil {
		return nil, preserveCode(err, "查询钱箱")
	}
	if values == nil {
		values = make([]model.CashDrawer, 0)
	}
	return values, nil
}

// CreateDrawer 校验钱箱创建权限并校验名称后创建钱箱，编码由系统自动分配。
func (s *Service) CreateDrawer(ctx context.Context, actor Actor, storeID string, in CreateDrawerInput) (*model.CashDrawer, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashDrawerCreate); err != nil {
		return nil, err
	}
	in.Name, in.DeviceID, in.RequestID = strings.TrimSpace(in.Name), strings.TrimSpace(in.DeviceID), strings.TrimSpace(in.RequestID)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > 128 || utf8.RuneCountInString(in.DeviceID) > 128 || in.RequestID == "" || utf8.RuneCountInString(in.RequestID) > 128 {
		return nil, fail(consts.CodeInvalidRequest, "钱箱字段和 requestId 必须符合限制")
	}
	now := s.now().UTC()
	value := model.CashDrawer{ID: s.newID(), TenantID: actor.TenantID, StoreID: storeID, Name: in.Name, DeviceID: in.DeviceID, Status: model.CashDrawerActive, CreatedAt: now, UpdatedAt: now}
	if err := s.repository.CreateDrawer(ctx, &value, actor.UserID, actor.PlatformAdminID, in.RequestID); err != nil {
		return nil, preserveCode(err, "创建钱箱")
	}
	return &value, nil
}

// UpdateDrawer 校验钱箱更新权限后修改钱箱名称和绑定设备。
func (s *Service) UpdateDrawer(ctx context.Context, actor Actor, storeID, drawerID string, in UpdateDrawerInput) (*model.CashDrawer, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashDrawerUpdate); err != nil {
		return nil, err
	}
	in.Name, in.DeviceID, in.RequestID = strings.TrimSpace(in.Name), strings.TrimSpace(in.DeviceID), strings.TrimSpace(in.RequestID)
	if in.Name == "" || utf8.RuneCountInString(in.Name) > 128 || utf8.RuneCountInString(in.DeviceID) > 128 || in.RequestID == "" || utf8.RuneCountInString(in.RequestID) > 128 {
		return nil, fail(consts.CodeInvalidRequest, "钱箱字段和 requestId 必须符合限制")
	}
	value, err := s.repository.UpdateDrawer(ctx, actor.TenantID, storeID, drawerID, in.Name, in.DeviceID, actor.UserID, actor.PlatformAdminID, in.RequestID)
	if err != nil {
		return nil, preserveCode(err, "更新钱箱")
	}
	return value, nil
}

// SetDrawerStatus 校验停用权限后将钱箱设置为启用或停用。
func (s *Service) SetDrawerStatus(ctx context.Context, actor Actor, storeID, drawerID string, status uint, requestID string) (*model.CashDrawer, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashDrawerDisable); err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if requestID == "" || utf8.RuneCountInString(requestID) > 128 || (status != model.CashDrawerActive && status != model.CashDrawerDisabled) {
		return nil, fail(consts.CodeInvalidRequest, "钱箱状态和 requestId 必须符合限制")
	}
	value, err := s.repository.SetDrawerStatus(ctx, actor.TenantID, storeID, drawerID, actor.UserID, actor.PlatformAdminID, status, requestID)
	if err != nil {
		return nil, preserveCode(err, "更新钱箱状态")
	}
	return value, nil
}

// SetDefaultDrawer 校验更新权限后将指定钱箱设为门店默认钱箱。
func (s *Service) SetDefaultDrawer(ctx context.Context, actor Actor, storeID, drawerID, requestID string) (*model.CashDrawer, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashDrawerUpdate); err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if requestID == "" || utf8.RuneCountInString(requestID) > 128 {
		return nil, fail(consts.CodeInvalidRequest, "requestId 必须符合限制")
	}
	value, err := s.repository.SetDefaultDrawer(ctx, actor.TenantID, storeID, drawerID, actor.UserID, actor.PlatformAdminID, requestID)
	if err != nil {
		return nil, preserveCode(err, "设置默认钱箱")
	}
	return value, nil
}

const maxDrawerSequence = 99

// nextDrawerCode 在已占用编码中生成下一个 D01 形式的钱箱编码，超出上限时返回冲突。
func nextDrawerCode(existing []string) (string, error) {
	used := make(map[string]struct{}, len(existing))
	for _, code := range existing {
		used[code] = struct{}{}
	}
	for i := 1; i <= maxDrawerSequence; i++ {
		code := fmt.Sprintf("D%02d", i)
		if _, ok := used[code]; !ok {
			return code, nil
		}
	}
	return "", fail(consts.CodeConflict, "钱箱编码已用完")
}
