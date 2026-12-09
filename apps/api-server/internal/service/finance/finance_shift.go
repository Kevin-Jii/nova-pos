package finance

// 班次服务：开班、关班、交班（含候选人）、班次查询与班内现金流水（自 finance.go 拆分）。

import (
	"context"
	"sort"
	"strings"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"
)

// GetCurrentShift 校验班次读权限后返回当前用户在该门店的开放班次；非租户用户返回空。
func (s *Service) GetCurrentShift(ctx context.Context, actor Actor, storeID string) (*model.Shift, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionShiftRead); err != nil {
		return nil, err
	}
	if actor.UserID == "" {
		return nil, nil
	}
	value, err := s.repository.GetCurrentOpenShift(ctx, actor.TenantID, storeID, actor.UserID)
	if err != nil {
		return nil, preserveCode(err, "查询当前班次")
	}
	return value, nil
}

// GetMyCurrentShift 返回当前用户最新的开放班次，不要求已选择门店；平台管理员不查询。
func (s *Service) GetMyCurrentShift(ctx context.Context, actor Actor) (*model.Shift, error) {
	if actor.TenantID == "" || actor.UserID == "" {
		return nil, fail(consts.CodeUnauthenticated)
	}
	if actor.PlatformAdminID != "" {
		return nil, nil
	}
	value, err := s.repository.GetCurrentOpenShiftForUser(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return nil, preserveCode(err, "查询当前班次")
	}
	if value == nil {
		return nil, nil
	}
	authorization, err := s.authorization.GetAuthorization(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return nil, preserveCode(err, "加载最新授权信息")
	}
	for _, store := range authorization.Stores {
		if store.StoreID == value.StoreID {
			return value, nil
		}
	}
	return nil, nil
}

// OpenShift 校验开班权限并校验钱箱与备用金后开启新班次。
func (s *Service) OpenShift(ctx context.Context, actor Actor, storeID string, in OpenShiftInput) (*model.Shift, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionShiftOpen); err != nil {
		return nil, err
	}
	in.DrawerID, in.Note, in.RequestID = strings.TrimSpace(in.DrawerID), strings.TrimSpace(in.Note), strings.TrimSpace(in.RequestID)
	if in.DrawerID == "" || utf8.RuneCountInString(in.DrawerID) > 26 || in.OpeningFloatAmount < 0 || utf8.RuneCountInString(in.Note) > 500 || in.RequestID == "" || utf8.RuneCountInString(in.RequestID) > 128 {
		return nil, fail(consts.CodeInvalidRequest, "drawerId、openingFloatAmount、备注和 requestId 必须符合限制")
	}
	if existing, err := s.repository.GetCurrentOpenShift(ctx, actor.TenantID, storeID, actor.UserID); err != nil {
		return nil, preserveCode(err, "查询当前班次")
	} else if existing != nil {
		return existing, nil
	}
	now, id := s.now().UTC(), s.newID()
	value := model.Shift{ID: id, TenantID: actor.TenantID, StoreID: storeID, DrawerID: in.DrawerID, ShiftNo: "S-" + id, Status: model.ShiftStatusOpen, OpenedBy: actor.UserID, PlatformOpenedBy: actor.PlatformAdminID, OpenedAt: now, OpeningFloatAmount: in.OpeningFloatAmount, Note: in.Note, CreatedAt: now, UpdatedAt: now}
	if err := s.repository.OpenShift(ctx, value, in.RequestID); err != nil {
		return nil, preserveCode(err, "开启班次")
	}
	return &value, nil
}

// CloseShift 校验交班权限后关闭指定开放班次。
func (s *Service) CloseShift(ctx context.Context, actor Actor, storeID, shiftID string, in CloseShiftInput) (*model.Shift, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionShiftClose); err != nil {
		return nil, err
	}
	shiftID, in.Note, in.RequestID = strings.TrimSpace(shiftID), strings.TrimSpace(in.Note), strings.TrimSpace(in.RequestID)
	if shiftID == "" || utf8.RuneCountInString(shiftID) > 26 || in.ActualCashAmount < 0 || utf8.RuneCountInString(in.Note) > 500 || in.RequestID == "" || utf8.RuneCountInString(in.RequestID) > 128 {
		return nil, fail(consts.CodeInvalidRequest, "shiftId、actualCashAmount、备注和 requestId 必须符合限制")
	}
	value, err := s.repository.CloseShift(ctx, actor.TenantID, storeID, shiftID, actor.UserID, actor.PlatformAdminID, in.ActualCashAmount, in.Note, in.RequestID, s.now().UTC())
	if err != nil {
		return nil, preserveCode(err, "关闭班次")
	}
	return value, nil
}

// ListHandoverCandidates 校验交班权限后列出可接收该班次的在职同事；平台管理员返回空列表。
func (s *Service) ListHandoverCandidates(ctx context.Context, actor Actor, storeID, shiftID string) ([]model.HandoverCandidate, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionShiftClose); err != nil {
		return nil, err
	}
	if actor.UserID == "" || actor.PlatformAdminID != "" {
		return []model.HandoverCandidate{}, nil
	}
	shiftID = strings.TrimSpace(shiftID)
	if shiftID == "" || utf8.RuneCountInString(shiftID) > 26 {
		return nil, fail(consts.CodeInvalidRequest, "shiftId 必须符合限制")
	}
	detail, err := s.repository.GetShift(ctx, actor.TenantID, storeID, shiftID)
	if err != nil {
		return nil, preserveCode(err, "查询班次")
	}
	if detail == nil {
		return nil, fail(consts.CodeNotFound, "未找到班次")
	}
	if detail.Status != model.ShiftStatusOpen {
		return nil, fail(consts.CodeConflict, "班次未处于开启状态")
	}
	users, err := s.authorization.ListActiveUsers(ctx, actor.TenantID)
	if err != nil {
		return nil, preserveCode(err, "列出可接班同事")
	}
	candidates := make([]model.HandoverCandidate, 0)
	for _, user := range users {
		if user.ID == "" || user.ID == actor.UserID {
			continue
		}
		authorization, authErr := s.authorization.GetAuthorization(ctx, actor.TenantID, user.ID)
		if authErr != nil {
			return nil, preserveCode(authErr, "加载接班同事授权信息")
		}
		if !authorizationHasPermission(authorization, PermissionShiftOpen) || !authorizationHasStore(authorization, storeID) {
			continue
		}
		existing, openErr := s.repository.GetCurrentOpenShiftForUser(ctx, actor.TenantID, user.ID)
		if openErr != nil {
			return nil, preserveCode(openErr, "查询接班同事当前班次")
		}
		if existing != nil {
			continue
		}
		candidates = append(candidates, model.HandoverCandidate{ID: user.ID, Username: user.Username, DisplayName: user.DisplayName})
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		if candidates[i].DisplayName != candidates[j].DisplayName {
			return candidates[i].DisplayName < candidates[j].DisplayName
		}
		if candidates[i].Username != candidates[j].Username {
			return candidates[i].Username < candidates[j].Username
		}
		return candidates[i].ID < candidates[j].ID
	})
	return candidates, nil
}

// HandoverShift 校验交班权限后将班次交接给指定继任者；平台管理员不可执行写入。
func (s *Service) HandoverShift(ctx context.Context, actor Actor, storeID, shiftID string, in HandoverShiftInput) (*model.HandoverShiftResult, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionShiftClose); err != nil {
		return nil, err
	}
	if actor.PlatformAdminID != "" || actor.UserID == "" {
		return nil, fail(consts.CodeForbidden, "平台资金写入仓储尚未启用")
	}
	shiftID, in.SuccessorUserID, in.Note, in.RequestID = strings.TrimSpace(shiftID), strings.TrimSpace(in.SuccessorUserID), strings.TrimSpace(in.Note), strings.TrimSpace(in.RequestID)
	if shiftID == "" || utf8.RuneCountInString(shiftID) > 26 || in.SuccessorUserID == "" || utf8.RuneCountInString(in.SuccessorUserID) > 26 || in.ActualCashAmount < 0 || utf8.RuneCountInString(in.Note) > 500 || in.RequestID == "" || utf8.RuneCountInString(in.RequestID) > 128 {
		return nil, fail(consts.CodeInvalidRequest, "shiftId、successorUserId、actualCashAmount、备注和 requestId 必须符合限制")
	}
	if in.SuccessorUserID == actor.UserID {
		return nil, fail(consts.CodeInvalidRequest, "不能交班给自己")
	}
	successor, err := s.authorization.FindActiveUser(ctx, actor.TenantID, in.SuccessorUserID)
	if err != nil {
		return nil, preserveCode(err, "查找接班同事")
	}
	if successor == nil {
		return nil, fail(consts.CodeInvalidRequest, "接班同事不可用或没有本门店开班权限")
	}
	authorization, err := s.authorization.GetAuthorization(ctx, actor.TenantID, successor.ID)
	if err != nil {
		return nil, preserveCode(err, "加载接班同事授权信息")
	}
	if !authorizationHasPermission(authorization, PermissionShiftOpen) || !authorizationHasStore(authorization, storeID) {
		return nil, fail(consts.CodeInvalidRequest, "接班同事不可用或没有本门店开班权限")
	}
	existing, err := s.repository.GetCurrentOpenShiftForUser(ctx, actor.TenantID, successor.ID)
	if err != nil {
		return nil, preserveCode(err, "查询接班同事当前班次")
	}
	if existing != nil {
		return nil, fail(consts.CodeConflict, "该同事已有未关闭班次")
	}
	detail, err := s.repository.GetShift(ctx, actor.TenantID, storeID, shiftID)
	if err != nil {
		return nil, preserveCode(err, "查询班次")
	}
	if detail == nil {
		return nil, fail(consts.CodeNotFound, "未找到班次")
	}
	if detail.Status != model.ShiftStatusOpen {
		return nil, fail(consts.CodeConflict, "班次未处于开启状态")
	}
	result, err := s.repository.HandoverShift(ctx, HandoverShiftCommand{
		TenantID: actor.TenantID, StoreID: storeID, ShiftID: shiftID,
		ActorID: actor.UserID, PlatformActorID: actor.PlatformAdminID,
		SuccessorUserID: successor.ID, NewShiftID: s.newID(),
		Note: in.Note, RequestID: in.RequestID, Actual: in.ActualCashAmount, At: s.now().UTC(),
	})
	if err != nil {
		return nil, preserveCode(err, "交班")
	}
	return result, nil
}

// ListShifts 校验班次读权限后按状态分页列出班次。
func (s *Service) ListShifts(ctx context.Context, actor Actor, storeID string, in ListShiftsInput) (model.ShiftPage, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionShiftRead); err != nil {
		return model.ShiftPage{}, err
	}
	in.Status = strings.TrimSpace(in.Status)
	if in.Page == 0 {
		in.Page = 1
	}
	if in.PageSize == 0 {
		in.PageSize = 20
	}
	if (in.Status != "" && in.Status != model.ShiftStatusOpen && in.Status != model.ShiftStatusClosed) || in.Page < 1 || in.PageSize < 1 || in.PageSize > 100 {
		return model.ShiftPage{}, fail(consts.CodeInvalidRequest, "班次状态或分页参数无效")
	}
	result, err := s.repository.ListShifts(ctx, actor.TenantID, storeID, in)
	if err != nil {
		return model.ShiftPage{}, preserveCode(err, "查询班次历史")
	}
	if result.Items == nil {
		result.Items = make([]model.Shift, 0)
	}
	return result, nil
}

// GetShift 校验班次读权限后查询班次详情，不存在时返回空。
func (s *Service) GetShift(ctx context.Context, actor Actor, storeID, shiftID string) (*model.ShiftDetail, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionShiftRead); err != nil {
		return nil, err
	}
	shiftID = strings.TrimSpace(shiftID)
	if shiftID == "" || utf8.RuneCountInString(shiftID) > 26 {
		return nil, fail(consts.CodeInvalidRequest, "shiftId 必须符合限制")
	}
	value, err := s.repository.GetShift(ctx, actor.TenantID, storeID, shiftID)
	if err != nil {
		return nil, preserveCode(err, "查询班次明细")
	}
	if value == nil {
		return nil, fail(consts.CodeNotFound, "未找到班次")
	}
	if value.Movements == nil {
		value.Movements = make([]model.CashMovement, 0)
	}
	return value, nil
}

// CreateShiftCashMovement 校验现金管理权限后为开放班次登记现金出入记录。
func (s *Service) CreateShiftCashMovement(ctx context.Context, actor Actor, storeID string, in CreateShiftCashMovementInput) (model.CashMovement, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionCashManage); err != nil {
		return model.CashMovement{}, err
	}
	in.ShiftID, in.MovementType, in.Reason, in.RequestID = strings.TrimSpace(in.ShiftID), strings.TrimSpace(in.MovementType), strings.TrimSpace(in.Reason), strings.TrimSpace(in.RequestID)
	if in.ShiftID == "" || utf8.RuneCountInString(in.ShiftID) > 26 || in.Amount <= 0 || utf8.RuneCountInString(in.Reason) == 0 || utf8.RuneCountInString(in.Reason) > 500 || in.RequestID == "" || utf8.RuneCountInString(in.RequestID) > 128 {
		return model.CashMovement{}, fail(consts.CodeInvalidRequest, "shiftId、金额、原因和 requestId 必须符合限制")
	}
	signed := in.Amount
	switch in.MovementType {
	case model.CashMovementCashOut, model.CashMovementCashDrop:
		signed = -in.Amount
	default:
		return model.CashMovement{}, fail(consts.CodeInvalidRequest, "仅支持登记现金支出或缴款")
	}
	now, id := s.now().UTC(), s.newID()
	movement := model.CashMovement{
		ID: id, TenantID: actor.TenantID, StoreID: storeID, ShiftID: in.ShiftID,
		MovementType: in.MovementType, Amount: signed, Reason: in.Reason,
		ActorUserID: actor.UserID, PlatformActorID: actor.PlatformAdminID,
		RequestID: in.RequestID, OccurredAt: now,
	}
	saved, err := s.repository.CreateShiftCashMovement(ctx, actor.TenantID, storeID, actor.UserID, actor.PlatformAdminID, movement)
	if err != nil {
		return model.CashMovement{}, preserveCode(err, "登记现金流水")
	}
	return saved, nil
}
