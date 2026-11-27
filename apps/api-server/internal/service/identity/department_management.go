package identity

import (
	"context"
	"strings"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/oklog/ulid/v2"
)

const (
	PermissionDepartmentRead    = "department.read"
	PermissionDepartmentCreate  = "department.create"
	PermissionDepartmentUpdate  = "department.update"
	PermissionDepartmentDisable = "department.disable"

	DepartmentStatusEnabled  uint = 1
	DepartmentStatusDisabled uint = 0
)

type CreateManagedDepartmentInput struct {
	Name, ParentID, Remark, RequestID string
	SortOrder                         int
}

type UpdateManagedDepartmentInput struct {
	Name, ParentID, Remark, RequestID string
	SortOrder                         int
}

type DepartmentManagementRepository interface {
	ListDepartments(ctx context.Context, tenantID string) ([]model.ManagedDepartment, error)
	GetDepartment(ctx context.Context, tenantID, departmentID string) (*model.ManagedDepartment, error)
	CreateDepartment(ctx context.Context, actor ManagementActor, value model.ManagedDepartment, requestID string) (*model.ManagedDepartment, error)
	UpdateDepartment(ctx context.Context, actor ManagementActor, tenantID, departmentID string, value model.ManagedDepartment, requestID string) (*model.ManagedDepartment, error)
	SetDepartmentStatus(ctx context.Context, actor ManagementActor, tenantID, departmentID string, status uint, requestID string) (*model.ManagedDepartment, error)
	DeleteDepartment(ctx context.Context, actor ManagementActor, tenantID, departmentID, requestID string) error
	NextDepartmentCode(ctx context.Context, tenantID string) (string, error)
	CountDepartmentChildren(ctx context.Context, tenantID, departmentID string) (int, error)
	CountEnabledDepartmentChildren(ctx context.Context, tenantID, departmentID string) (int, error)
	CountDepartmentUsers(ctx context.Context, tenantID, departmentID string) (int, error)
}

type DepartmentManagementService struct {
	repository    DepartmentManagementRepository
	authorization ManagementAuthorizationProvider
	newID         func() string
}

func NewDepartmentManagementService(repository DepartmentManagementRepository, authorization ManagementAuthorizationProvider) (*DepartmentManagementService, error) {
	if repository == nil || authorization == nil {
		return nil, gerror.New("部门管理存储库和授权服务不能为空")
	}
	return &DepartmentManagementService{repository: repository, authorization: authorization, newID: func() string { return ulid.Make().String() }}, nil
}

func (s *DepartmentManagementService) ListDepartments(ctx context.Context, actor ManagementActor) (model.ManagedDepartmentList, error) {
	if err := s.authorize(ctx, actor, PermissionDepartmentRead); err != nil {
		return model.ManagedDepartmentList{}, err
	}
	items, err := s.repository.ListDepartments(ctx, actor.TenantID)
	if err != nil {
		return model.ManagedDepartmentList{}, err
	}
	return model.ManagedDepartmentList{Items: buildDepartmentTree(items)}, nil
}

func (s *DepartmentManagementService) GetDepartment(ctx context.Context, actor ManagementActor, departmentID string) (*model.ManagedDepartment, error) {
	if err := s.authorize(ctx, actor, PermissionDepartmentRead); err != nil {
		return nil, err
	}
	if !validManagedID(departmentID) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	department, err := s.repository.GetDepartment(ctx, actor.TenantID, departmentID)
	if err != nil {
		return nil, err
	}
	if department == nil {
		return nil, gerror.NewCode(consts.CodeNotFound, "部门不存在")
	}
	if department.Children == nil {
		department.Children = []model.ManagedDepartment{}
	}
	return department, nil
}

func (s *DepartmentManagementService) CreateDepartment(ctx context.Context, actor ManagementActor, in CreateManagedDepartmentInput) (*model.ManagedDepartment, error) {
	if err := s.authorize(ctx, actor, PermissionDepartmentCreate); err != nil {
		return nil, err
	}
	in.Name, in.ParentID, in.Remark, in.RequestID = strings.TrimSpace(in.Name), strings.TrimSpace(in.ParentID), strings.TrimSpace(in.Remark), strings.TrimSpace(in.RequestID)
	if !validText(in.Name, 1, 128) || !validText(in.Remark, 0, 255) || !validRequestID(in.RequestID) || !validSortOrder(in.SortOrder) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	if in.ParentID != "" && !validManagedID(in.ParentID) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	if err := s.ensureParentUsable(ctx, actor.TenantID, "", in.ParentID, true); err != nil {
		return nil, err
	}
	value := model.ManagedDepartment{
		ID:        s.newID(),
		ParentID:  in.ParentID,
		Name:      in.Name,
		SortOrder: in.SortOrder,
		Status:    DepartmentStatusEnabled,
		Remark:    in.Remark,
		Children:  []model.ManagedDepartment{},
	}
	return s.repository.CreateDepartment(ctx, actor, value, in.RequestID)
}

func (s *DepartmentManagementService) UpdateDepartment(ctx context.Context, actor ManagementActor, departmentID string, in UpdateManagedDepartmentInput) (*model.ManagedDepartment, error) {
	if err := s.authorize(ctx, actor, PermissionDepartmentUpdate); err != nil {
		return nil, err
	}
	in.Name, in.ParentID, in.Remark, in.RequestID = strings.TrimSpace(in.Name), strings.TrimSpace(in.ParentID), strings.TrimSpace(in.Remark), strings.TrimSpace(in.RequestID)
	if !validManagedID(departmentID) || !validText(in.Name, 1, 128) || !validText(in.Remark, 0, 255) || !validRequestID(in.RequestID) || !validSortOrder(in.SortOrder) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	if in.ParentID != "" && !validManagedID(in.ParentID) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	if in.ParentID == departmentID {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "不能将部门的上级设为自身")
	}
	current, err := s.repository.GetDepartment(ctx, actor.TenantID, departmentID)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, gerror.NewCode(consts.CodeNotFound, "部门不存在")
	}
	parentChanging := in.ParentID != strings.TrimSpace(current.ParentID)
	if err = s.ensureParentUsable(ctx, actor.TenantID, departmentID, in.ParentID, parentChanging); err != nil {
		return nil, err
	}
	if in.ParentID != "" {
		items, listErr := s.repository.ListDepartments(ctx, actor.TenantID)
		if listErr != nil {
			return nil, listErr
		}
		if departmentWouldCycle(items, departmentID, in.ParentID) {
			return nil, gerror.NewCode(consts.CodeInvalidRequest, "不能将上级设为当前部门的下级，否则会形成循环")
		}
	}
	value := model.ManagedDepartment{
		ParentID:  in.ParentID,
		Name:      in.Name,
		SortOrder: in.SortOrder,
		Remark:    in.Remark,
	}
	return s.repository.UpdateDepartment(ctx, actor, actor.TenantID, departmentID, value, in.RequestID)
}

func (s *DepartmentManagementService) SetStatus(ctx context.Context, actor ManagementActor, departmentID string, status uint, requestID string) (*model.ManagedDepartment, error) {
	if err := s.authorize(ctx, actor, PermissionDepartmentDisable); err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(departmentID) || (status != DepartmentStatusEnabled && status != DepartmentStatusDisabled) || !validRequestID(requestID) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest)
	}
	current, err := s.repository.GetDepartment(ctx, actor.TenantID, departmentID)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, gerror.NewCode(consts.CodeNotFound, "部门不存在")
	}
	if status == DepartmentStatusDisabled {
		enabledChildren, countErr := s.repository.CountEnabledDepartmentChildren(ctx, actor.TenantID, departmentID)
		if countErr != nil {
			return nil, countErr
		}
		if enabledChildren > 0 {
			return nil, gerror.NewCode(consts.CodeConflict, "该部门下仍有启用的子部门，请先停用子部门后再停用本部门")
		}
	}
	if status == DepartmentStatusEnabled && current.ParentID != "" {
		parent, parentErr := s.repository.GetDepartment(ctx, actor.TenantID, current.ParentID)
		if parentErr != nil {
			return nil, parentErr
		}
		if parent == nil {
			return nil, gerror.NewCode(consts.CodeNotFound, "上级部门不存在")
		}
		if parent.Status != DepartmentStatusEnabled {
			return nil, gerror.NewCode(consts.CodeConflict, "上级部门已停用，无法启用本部门")
		}
	}
	return s.repository.SetDepartmentStatus(ctx, actor, actor.TenantID, departmentID, status, requestID)
}

func (s *DepartmentManagementService) DeleteDepartment(ctx context.Context, actor ManagementActor, departmentID, requestID string) error {
	if err := s.authorize(ctx, actor, PermissionDepartmentUpdate); err != nil {
		return err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(departmentID) || !validRequestID(requestID) {
		return gerror.NewCode(consts.CodeInvalidRequest)
	}
	current, err := s.repository.GetDepartment(ctx, actor.TenantID, departmentID)
	if err != nil {
		return err
	}
	if current == nil {
		return gerror.NewCode(consts.CodeNotFound, "部门不存在")
	}
	children, err := s.repository.CountDepartmentChildren(ctx, actor.TenantID, departmentID)
	if err != nil {
		return err
	}
	if children > 0 {
		return gerror.NewCode(consts.CodeConflict, "该部门下仍有子部门，无法删除")
	}
	users, err := s.repository.CountDepartmentUsers(ctx, actor.TenantID, departmentID)
	if err != nil {
		return err
	}
	if users > 0 {
		return gerror.NewCode(consts.CodeConflict, "仍有员工归属该部门，无法删除")
	}
	return s.repository.DeleteDepartment(ctx, actor, actor.TenantID, departmentID, requestID)
}

func (s *DepartmentManagementService) authorize(ctx context.Context, actor ManagementActor, permission string) error {
	if actor.TenantID == "" || actor.UserID == "" {
		return gerror.NewCode(consts.CodeUnauthenticated)
	}
	if actor.Platform {
		return nil
	}
	authorization, err := s.authorization.GetAuthorization(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return gerror.Wrap(err, "加载部门管理授权")
	}
	if authorization.DataScope != DataScopeTenant {
		return gerror.NewCode(consts.CodeForbidden)
	}
	for _, current := range authorization.Permissions {
		if current == permission {
			return nil
		}
	}
	return gerror.NewCode(consts.CodeForbidden)
}

func (s *DepartmentManagementService) ensureParentUsable(ctx context.Context, tenantID, departmentID, parentID string, requireEnabled bool) error {
	if parentID == "" {
		return nil
	}
	parent, err := s.repository.GetDepartment(ctx, tenantID, parentID)
	if err != nil {
		return err
	}
	if parent == nil {
		return gerror.NewCode(consts.CodeNotFound, "上级部门不存在")
	}
	if departmentID != "" && parentID == departmentID {
		return gerror.NewCode(consts.CodeInvalidRequest, "不能将部门的上级设为自身")
	}
	if requireEnabled && parent.Status != DepartmentStatusEnabled {
		return gerror.NewCode(consts.CodeConflict, "不能选择已停用的部门作为上级")
	}
	return nil
}

func validSortOrder(v int) bool {
	return v >= -100000 && v <= 100000
}

func buildDepartmentTree(items []model.ManagedDepartment) []model.ManagedDepartment {
	if items == nil {
		return []model.ManagedDepartment{}
	}
	nodes := make(map[string]*model.ManagedDepartment, len(items))
	copied := make([]model.ManagedDepartment, len(items))
	for i, item := range items {
		item.Children = []model.ManagedDepartment{}
		copied[i] = item
		nodes[item.ID] = &copied[i]
	}
	roots := make([]model.ManagedDepartment, 0, len(items))
	for i := range copied {
		node := &copied[i]
		if node.ParentID == "" || nodes[node.ParentID] == nil || node.ParentID == node.ID {
			roots = append(roots, *node)
			continue
		}
		parent := nodes[node.ParentID]
		parent.Children = append(parent.Children, *node)
	}
	return rewireDepartmentChildren(roots, nodes)
}

func rewireDepartmentChildren(nodes []model.ManagedDepartment, byID map[string]*model.ManagedDepartment) []model.ManagedDepartment {
	for i := range nodes {
		if src, ok := byID[nodes[i].ID]; ok {
			nodes[i].Children = rewireDepartmentChildren(src.Children, byID)
			if nodes[i].Children == nil {
				nodes[i].Children = []model.ManagedDepartment{}
			}
		}
	}
	return nodes
}

func departmentWouldCycle(items []model.ManagedDepartment, departmentID, parentID string) bool {
	if parentID == "" {
		return false
	}
	if parentID == departmentID {
		return true
	}
	parents := make(map[string]string, len(items))
	for _, item := range items {
		parents[item.ID] = item.ParentID
	}
	seen := map[string]struct{}{}
	current := parentID
	for current != "" {
		if current == departmentID {
			return true
		}
		if _, ok := seen[current]; ok {
			return true
		}
		seen[current] = struct{}{}
		current = parents[current]
	}
	return false
}

func normalizeUserDepartmentID(departmentID string) (string, error) {
	departmentID = strings.TrimSpace(departmentID)
	if departmentID == "" {
		return "", nil
	}
	if !validManagedID(departmentID) {
		return "", gerror.NewCode(consts.CodeInvalidRequest)
	}
	return departmentID, nil
}
