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
	// ListDepartments 校验读权限后列出本租户部门并组装成树。
	ListDepartments(ctx context.Context, tenantID string) ([]model.ManagedDepartment, error)
	// GetDepartment 校验读权限后查询指定部门，不存在时返回未找到。
	GetDepartment(ctx context.Context, tenantID, departmentID string) (*model.ManagedDepartment, error)
	// CreateDepartment 校验创建权限后创建部门，并确认上级部门可用。
	CreateDepartment(ctx context.Context, actor ManagementActor, value model.ManagedDepartment, requestID string) (*model.ManagedDepartment, error)
	// UpdateDepartment 校验更新权限后修改部门名称、上级和备注，并防止形成循环。
	UpdateDepartment(ctx context.Context, actor ManagementActor, tenantID, departmentID string, value model.ManagedDepartment, requestID string) (*model.ManagedDepartment, error)
	// SetDepartmentStatus 启用或停用部门。
	SetDepartmentStatus(ctx context.Context, actor ManagementActor, tenantID, departmentID string, status uint, requestID string) (*model.ManagedDepartment, error)
	// DeleteDepartment 校验更新权限后删除指定部门，通常要求没有子部门和在用人员。
	DeleteDepartment(ctx context.Context, actor ManagementActor, tenantID, departmentID, requestID string) error
	// NextDepartmentCode 生成下一个尚未占用的部门编码。
	NextDepartmentCode(ctx context.Context, tenantID string) (string, error)
	// CountDepartmentChildren 统计指定部门的直接子部门数量。
	CountDepartmentChildren(ctx context.Context, tenantID, departmentID string) (int, error)
	// CountEnabledDepartmentChildren 统计指定部门下仍启用的直接子部门数量。
	CountEnabledDepartmentChildren(ctx context.Context, tenantID, departmentID string) (int, error)
	// CountDepartmentUsers 统计归属指定部门的用户数量。
	CountDepartmentUsers(ctx context.Context, tenantID, departmentID string) (int, error)
}

type DepartmentManagementService struct {
	repository    DepartmentManagementRepository
	authorization ManagementAuthorizationProvider
	newID         func() string
}

// NewDepartmentManagementService 构造部门管理服务，注入仓储与授权，并设置默认的 ID 生成器。
func NewDepartmentManagementService(repository DepartmentManagementRepository, authorization ManagementAuthorizationProvider) (*DepartmentManagementService, error) {
	if repository == nil || authorization == nil {
		return nil, gerror.New("部门管理存储库和授权服务不能为空")
	}
	return &DepartmentManagementService{repository: repository, authorization: authorization, newID: func() string { return ulid.Make().String() }}, nil
}

// ListDepartments 校验读权限后列出本租户部门并组装成树。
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

// GetDepartment 校验读权限后查询指定部门，不存在时返回未找到。
func (s *DepartmentManagementService) GetDepartment(ctx context.Context, actor ManagementActor, departmentID string) (*model.ManagedDepartment, error) {
	if err := s.authorize(ctx, actor, PermissionDepartmentRead); err != nil {
		return nil, err
	}
	if !validManagedID(departmentID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	department, err := s.repository.GetDepartment(ctx, actor.TenantID, departmentID)
	if err != nil {
		return nil, err
	}
	if department == nil {
		return nil, fail(consts.CodeNotFound, "部门不存在")
	}
	if department.Children == nil {
		department.Children = []model.ManagedDepartment{}
	}
	return department, nil
}

// CreateDepartment 校验创建权限后创建部门，并确认上级部门可用。
func (s *DepartmentManagementService) CreateDepartment(ctx context.Context, actor ManagementActor, in CreateManagedDepartmentInput) (*model.ManagedDepartment, error) {
	if err := s.authorize(ctx, actor, PermissionDepartmentCreate); err != nil {
		return nil, err
	}
	in.Name, in.ParentID, in.Remark, in.RequestID = strings.TrimSpace(in.Name), strings.TrimSpace(in.ParentID), strings.TrimSpace(in.Remark), strings.TrimSpace(in.RequestID)
	if !validText(in.Name, 1, 128) || !validText(in.Remark, 0, 255) || !validRequestID(in.RequestID) || !validSortOrder(in.SortOrder) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	if in.ParentID != "" && !validManagedID(in.ParentID) {
		return nil, fail(consts.CodeInvalidRequest)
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

// UpdateDepartment 校验更新权限后修改部门名称、上级和备注，并防止形成循环。
func (s *DepartmentManagementService) UpdateDepartment(ctx context.Context, actor ManagementActor, departmentID string, in UpdateManagedDepartmentInput) (*model.ManagedDepartment, error) {
	if err := s.authorize(ctx, actor, PermissionDepartmentUpdate); err != nil {
		return nil, err
	}
	in.Name, in.ParentID, in.Remark, in.RequestID = strings.TrimSpace(in.Name), strings.TrimSpace(in.ParentID), strings.TrimSpace(in.Remark), strings.TrimSpace(in.RequestID)
	if !validManagedID(departmentID) || !validText(in.Name, 1, 128) || !validText(in.Remark, 0, 255) || !validRequestID(in.RequestID) || !validSortOrder(in.SortOrder) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	if in.ParentID != "" && !validManagedID(in.ParentID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	if in.ParentID == departmentID {
		return nil, fail(consts.CodeInvalidRequest, "不能将部门的上级设为自身")
	}
	current, err := s.repository.GetDepartment(ctx, actor.TenantID, departmentID)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, fail(consts.CodeNotFound, "部门不存在")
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
			return nil, fail(consts.CodeInvalidRequest, "不能将上级设为当前部门的下级，否则会形成循环")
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

// SetStatus 校验停用权限后启用或停用指定部门。
func (s *DepartmentManagementService) SetStatus(ctx context.Context, actor ManagementActor, departmentID string, status uint, requestID string) (*model.ManagedDepartment, error) {
	if err := s.authorize(ctx, actor, PermissionDepartmentDisable); err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(departmentID) || (status != DepartmentStatusEnabled && status != DepartmentStatusDisabled) || !validRequestID(requestID) {
		return nil, fail(consts.CodeInvalidRequest)
	}
	current, err := s.repository.GetDepartment(ctx, actor.TenantID, departmentID)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, fail(consts.CodeNotFound, "部门不存在")
	}
	if status == DepartmentStatusDisabled {
		enabledChildren, countErr := s.repository.CountEnabledDepartmentChildren(ctx, actor.TenantID, departmentID)
		if countErr != nil {
			return nil, countErr
		}
		if enabledChildren > 0 {
			return nil, fail(consts.CodeConflict, "该部门下仍有启用的子部门，请先停用子部门后再停用本部门")
		}
	}
	if status == DepartmentStatusEnabled && current.ParentID != "" {
		parent, parentErr := s.repository.GetDepartment(ctx, actor.TenantID, current.ParentID)
		if parentErr != nil {
			return nil, parentErr
		}
		if parent == nil {
			return nil, fail(consts.CodeNotFound, "上级部门不存在")
		}
		if parent.Status != DepartmentStatusEnabled {
			return nil, fail(consts.CodeConflict, "上级部门已停用，无法启用本部门")
		}
	}
	return s.repository.SetDepartmentStatus(ctx, actor, actor.TenantID, departmentID, status, requestID)
}

// DeleteDepartment 校验更新权限后删除指定部门，通常要求没有子部门和在用人员。
func (s *DepartmentManagementService) DeleteDepartment(ctx context.Context, actor ManagementActor, departmentID, requestID string) error {
	if err := s.authorize(ctx, actor, PermissionDepartmentUpdate); err != nil {
		return err
	}
	requestID = strings.TrimSpace(requestID)
	if !validManagedID(departmentID) || !validRequestID(requestID) {
		return fail(consts.CodeInvalidRequest)
	}
	current, err := s.repository.GetDepartment(ctx, actor.TenantID, departmentID)
	if err != nil {
		return err
	}
	if current == nil {
		return fail(consts.CodeNotFound, "部门不存在")
	}
	children, err := s.repository.CountDepartmentChildren(ctx, actor.TenantID, departmentID)
	if err != nil {
		return err
	}
	if children > 0 {
		return fail(consts.CodeConflict, "该部门下仍有子部门，无法删除")
	}
	users, err := s.repository.CountDepartmentUsers(ctx, actor.TenantID, departmentID)
	if err != nil {
		return err
	}
	if users > 0 {
		return fail(consts.CodeConflict, "仍有员工归属该部门，无法删除")
	}
	return s.repository.DeleteDepartment(ctx, actor, actor.TenantID, departmentID, requestID)
}

// authorize 校验当前身份具备指定部门权限；平台管理员直接通过。
func (s *DepartmentManagementService) authorize(ctx context.Context, actor ManagementActor, permission string) error {
	if actor.TenantID == "" || actor.UserID == "" {
		return fail(consts.CodeUnauthenticated)
	}
	if actor.Platform {
		return nil
	}
	authorization, err := s.authorization.GetAuthorization(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return gerror.Wrap(err, "加载部门管理授权")
	}
	if authorization.DataScope != DataScopeTenant {
		return fail(consts.CodeForbidden)
	}
	for _, current := range authorization.Permissions {
		if current == permission {
			return nil
		}
	}
	return fail(consts.CodeForbidden)
}

// ensureParentUsable 确认上级部门存在且可用，空上级则跳过。
func (s *DepartmentManagementService) ensureParentUsable(ctx context.Context, tenantID, departmentID, parentID string, requireEnabled bool) error {
	if parentID == "" {
		return nil
	}
	parent, err := s.repository.GetDepartment(ctx, tenantID, parentID)
	if err != nil {
		return err
	}
	if parent == nil {
		return fail(consts.CodeNotFound, "上级部门不存在")
	}
	if departmentID != "" && parentID == departmentID {
		return fail(consts.CodeInvalidRequest, "不能将部门的上级设为自身")
	}
	if requireEnabled && parent.Status != DepartmentStatusEnabled {
		return fail(consts.CodeConflict, "不能选择已停用的部门作为上级")
	}
	return nil
}

// validSortOrder 判断排序号是否落在允许的数值范围内。
func validSortOrder(v int) bool {
	return v >= -100000 && v <= 100000
}

// buildDepartmentTree 按父子关系把部门列表组装成树。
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

// rewireDepartmentChildren 按最新节点映射重写部门树中的子节点引用。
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

// departmentWouldCycle 判断把部门挂到指定上级是否会形成循环。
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

// normalizeUserDepartmentID 规范化用户所属部门 ID，空值保持为空，非法格式则报错。
func normalizeUserDepartmentID(departmentID string) (string, error) {
	departmentID = strings.TrimSpace(departmentID)
	if departmentID == "" {
		return "", nil
	}
	if !validManagedID(departmentID) {
		return "", fail(consts.CodeInvalidRequest)
	}
	return departmentID, nil
}
