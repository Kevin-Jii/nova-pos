package identity

import (
	"context"
	"strings"
	"testing"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

type departmentRepositoryStub struct {
	items         map[string]model.ManagedDepartment
	users         map[string]string
	nextCode      string
	codes         int
	createCalls   int
	updateCalls   int
	statusCalls   int
	deleteCalls   int
	lastRequestID string
	failNextCode  error
}

// newDepartmentRepositoryStub 测试辅助：构造部门管理的内存仓储桩。
func newDepartmentRepositoryStub(items ...model.ManagedDepartment) *departmentRepositoryStub {
	repo := &departmentRepositoryStub{items: map[string]model.ManagedDepartment{}, users: map[string]string{}, nextCode: "DEP0001"}
	for _, item := range items {
		if item.Children == nil {
			item.Children = []model.ManagedDepartment{}
		}
		repo.items[item.ID] = item
	}
	return repo
}

// ListDepartments 测试仓储：返回内存中的部门列表。
func (s *departmentRepositoryStub) ListDepartments(_ context.Context, _ string) ([]model.ManagedDepartment, error) {
	out := make([]model.ManagedDepartment, 0, len(s.items))
	for _, item := range s.items {
		out = append(out, item)
	}
	return out, nil
}

// GetDepartment 测试仓储：按 ID 从内存中查询部门。
func (s *departmentRepositoryStub) GetDepartment(_ context.Context, _, departmentID string) (*model.ManagedDepartment, error) {
	item, ok := s.items[departmentID]
	if !ok {
		return nil, nil
	}
	copy := item
	return &copy, nil
}

// CreateDepartment 测试仓储：把部门保存到内存并可分配编码。
func (s *departmentRepositoryStub) CreateDepartment(_ context.Context, _ ManagementActor, value model.ManagedDepartment, requestID string) (*model.ManagedDepartment, error) {
	s.createCalls++
	s.lastRequestID = requestID
	s.codes++
	value.Code = s.nextCode
	if s.codes > 1 {
		value.Code = "DEP0002"
	}
	if value.Children == nil {
		value.Children = []model.ManagedDepartment{}
	}
	value.CreatedAt = time.Unix(1, 0).UTC()
	value.UpdatedAt = value.CreatedAt
	s.items[value.ID] = value
	copy := value
	return &copy, nil
}

// UpdateDepartment 测试仓储：更新内存中的部门记录。
func (s *departmentRepositoryStub) UpdateDepartment(_ context.Context, _ ManagementActor, _, departmentID string, value model.ManagedDepartment, requestID string) (*model.ManagedDepartment, error) {
	s.updateCalls++
	s.lastRequestID = requestID
	current, ok := s.items[departmentID]
	if !ok {
		return nil, nil
	}
	current.ParentID, current.Name, current.SortOrder, current.Remark = value.ParentID, value.Name, value.SortOrder, value.Remark
	s.items[departmentID] = current
	copy := current
	return &copy, nil
}

// SetDepartmentStatus 测试仓储：更新内存中部门的启用状态。
func (s *departmentRepositoryStub) SetDepartmentStatus(_ context.Context, _ ManagementActor, _, departmentID string, status uint, requestID string) (*model.ManagedDepartment, error) {
	s.statusCalls++
	s.lastRequestID = requestID
	current, ok := s.items[departmentID]
	if !ok {
		return nil, nil
	}
	current.Status = status
	s.items[departmentID] = current
	copy := current
	return &copy, nil
}

// DeleteDepartment 测试仓储：从内存中删除指定部门。
func (s *departmentRepositoryStub) DeleteDepartment(_ context.Context, _ ManagementActor, _, departmentID, requestID string) error {
	s.deleteCalls++
	s.lastRequestID = requestID
	delete(s.items, departmentID)
	return nil
}

// NextDepartmentCode 测试仓储：返回下一个部门编码。
func (s *departmentRepositoryStub) NextDepartmentCode(context.Context, string) (string, error) {
	if s.failNextCode != nil {
		return "", s.failNextCode
	}
	return s.nextCode, nil
}

// CountDepartmentChildren 测试仓储：统计内存中指定部门的子部门数量。
func (s *departmentRepositoryStub) CountDepartmentChildren(_ context.Context, _, departmentID string) (int, error) {
	n := 0
	for _, item := range s.items {
		if item.ParentID == departmentID {
			n++
		}
	}
	return n, nil
}

// CountEnabledDepartmentChildren 测试仓储：统计内存中指定部门下仍启用的子部门数量。
func (s *departmentRepositoryStub) CountEnabledDepartmentChildren(_ context.Context, _, departmentID string) (int, error) {
	n := 0
	for _, item := range s.items {
		if item.ParentID == departmentID && item.Status == DepartmentStatusEnabled {
			n++
		}
	}
	return n, nil
}

// CountDepartmentUsers 测试仓储：统计归属指定部门的用户数量。
func (s *departmentRepositoryStub) CountDepartmentUsers(_ context.Context, _, departmentID string) (int, error) {
	n := 0
	for _, assigned := range s.users {
		if assigned == departmentID {
			n++
		}
	}
	return n, nil
}

type departmentAuthStub struct {
	auth Authorization
	err  error
}

// GetAuthorization 测试用授权：返回预设的授权结果。
func (s departmentAuthStub) GetAuthorization(context.Context, string, string) (Authorization, error) {
	return s.auth, s.err
}

// departmentService 测试辅助：构造带权限的部门管理服务。
func departmentService(t *testing.T, repo DepartmentManagementRepository, perms ...string) *DepartmentManagementService {
	t.Helper()
	service, err := NewDepartmentManagementService(repo, departmentAuthStub{auth: Authorization{DataScope: DataScopeTenant, Permissions: perms}})
	if err != nil {
		t.Fatal(err)
	}
	service.newID = func() string { return "01JDEPTTEST000000000000001" }
	return service
}

// TestDepartmentManagementRequiresTenantScopeAndPermission 验证部门管理需要租户范围和相应权限。
func TestDepartmentManagementRequiresTenantScopeAndPermission(t *testing.T) {
	repo := newDepartmentRepositoryStub()
	service, err := NewDepartmentManagementService(repo, departmentAuthStub{auth: Authorization{DataScope: DataScopeAssignedStores, Permissions: []string{PermissionDepartmentRead}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = service.ListDepartments(context.Background(), ManagementActor{TenantID: "tenant", UserID: "actor"}); gerror.Code(err) != consts.CodeForbidden {
		t.Fatalf("expected forbidden for non-tenant scope, got %v", err)
	}
	service, err = NewDepartmentManagementService(repo, departmentAuthStub{auth: Authorization{DataScope: DataScopeTenant, Permissions: []string{PermissionDepartmentCreate}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = service.ListDepartments(context.Background(), ManagementActor{TenantID: "tenant", UserID: "actor"}); gerror.Code(err) != consts.CodeForbidden {
		t.Fatalf("expected forbidden without read permission, got %v", err)
	}
}

// TestDepartmentManagementPlatformActorBypassesTenantPermissions 验证平台管理员无需租户部门权限即可管理部门。
func TestDepartmentManagementPlatformActorBypassesTenantPermissions(t *testing.T) {
	repo := newDepartmentRepositoryStub(model.ManagedDepartment{ID: "01JDEPTA000000000000000001", Name: "前厅", Code: "DEP0001", Status: 1})
	service, err := NewDepartmentManagementService(repo, departmentAuthStub{auth: Authorization{DataScope: DataScopeSelf}})
	if err != nil {
		t.Fatal(err)
	}
	list, err := service.ListDepartments(context.Background(), ManagementActor{TenantID: "tenant", UserID: "01JPLAT0000000000000000001", Platform: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(list.Items) != 1 || list.Items[0].Name != "前厅" {
		t.Fatalf("platform actor should list departments, got %+v", list)
	}
}

// TestCreateDepartmentRejectsBlankNameAndDisabledParent 验证名称为空或上级已停用时拒绝创建部门。
func TestCreateDepartmentRejectsBlankNameAndDisabledParent(t *testing.T) {
	parent := model.ManagedDepartment{ID: "01JDEPTA000000000000000001", Name: "已停用", Code: "DEP0001", Status: DepartmentStatusDisabled}
	service := departmentService(t, newDepartmentRepositoryStub(parent), PermissionDepartmentCreate)
	actor := ManagementActor{TenantID: "tenant", UserID: "actor"}
	if _, err := service.CreateDepartment(context.Background(), actor, CreateManagedDepartmentInput{Name: "  ", RequestID: "request"}); gerror.Code(err) != consts.CodeInvalidRequest {
		t.Fatalf("expected invalid name, got %v", err)
	}
	if _, err := service.CreateDepartment(context.Background(), actor, CreateManagedDepartmentInput{Name: "出品", ParentID: parent.ID, RequestID: "request"}); gerror.Code(err) != consts.CodeConflict || !strings.Contains(err.Error(), "已停用") {
		t.Fatalf("expected disabled parent conflict, got %v", err)
	}
}

// TestCreateDepartmentGeneratesCodeAndBuildsTree 验证创建部门会生成编码，并且列表会组装成树。
func TestCreateDepartmentGeneratesCodeAndBuildsTree(t *testing.T) {
	repo := newDepartmentRepositoryStub()
	service := departmentService(t, repo, PermissionDepartmentCreate, PermissionDepartmentRead)
	actor := ManagementActor{TenantID: "tenant", UserID: "actor"}
	created, err := service.CreateDepartment(context.Background(), actor, CreateManagedDepartmentInput{Name: " 前厅 ", Remark: " 接待 ", SortOrder: 10, RequestID: "request-1"})
	if err != nil {
		t.Fatal(err)
	}
	if created.Code != "DEP0001" || created.Name != "前厅" || created.Remark != "接待" || created.Status != DepartmentStatusEnabled {
		t.Fatalf("unexpected created department: %+v", created)
	}
	childID := "01JDEPTTEST000000000000002"
	service.newID = func() string { return childID }
	if _, err = service.CreateDepartment(context.Background(), actor, CreateManagedDepartmentInput{Name: "收银", ParentID: created.ID, RequestID: "request-2"}); err != nil {
		t.Fatal(err)
	}
	tree, err := service.ListDepartments(context.Background(), actor)
	if err != nil {
		t.Fatal(err)
	}
	if len(tree.Items) != 1 || tree.Items[0].ID != created.ID || len(tree.Items[0].Children) != 1 || tree.Items[0].Children[0].Name != "收银" {
		t.Fatalf("expected a tree with one child, got %+v", tree)
	}
}

// TestUpdateDepartmentRejectsSelfParentAndCycles 验证不能把部门的上级设为自己或形成循环。
func TestUpdateDepartmentRejectsSelfParentAndCycles(t *testing.T) {
	root := model.ManagedDepartment{ID: "01JDEPTA000000000000000001", Name: "总部", Code: "DEP0001", Status: 1}
	child := model.ManagedDepartment{ID: "01JDEPTA000000000000000002", ParentID: root.ID, Name: "门店", Code: "DEP0002", Status: 1}
	service := departmentService(t, newDepartmentRepositoryStub(root, child), PermissionDepartmentUpdate)
	actor := ManagementActor{TenantID: "tenant", UserID: "actor"}
	if _, err := service.UpdateDepartment(context.Background(), actor, root.ID, UpdateManagedDepartmentInput{Name: "总部", ParentID: root.ID, RequestID: "request"}); gerror.Code(err) != consts.CodeInvalidRequest || !strings.Contains(err.Error(), "自身") {
		t.Fatalf("expected self parent error, got %v", err)
	}
	if _, err := service.UpdateDepartment(context.Background(), actor, root.ID, UpdateManagedDepartmentInput{Name: "总部", ParentID: child.ID, RequestID: "request"}); gerror.Code(err) != consts.CodeInvalidRequest || !strings.Contains(err.Error(), "循环") {
		t.Fatalf("expected cycle error, got %v", err)
	}
}

// TestDisableDepartmentRejectsEnabledChildren 验证仍有启用中的子部门时拒绝停用部门。
func TestDisableDepartmentRejectsEnabledChildren(t *testing.T) {
	root := model.ManagedDepartment{ID: "01JDEPTA000000000000000001", Name: "总部", Code: "DEP0001", Status: 1}
	child := model.ManagedDepartment{ID: "01JDEPTA000000000000000002", ParentID: root.ID, Name: "门店", Code: "DEP0002", Status: 1}
	repo := newDepartmentRepositoryStub(root, child)
	service := departmentService(t, repo, PermissionDepartmentDisable)
	actor := ManagementActor{TenantID: "tenant", UserID: "actor"}
	if _, err := service.SetStatus(context.Background(), actor, root.ID, DepartmentStatusDisabled, "request"); gerror.Code(err) != consts.CodeConflict || !strings.Contains(err.Error(), "启用的子部门") {
		t.Fatalf("expected enabled children conflict, got %v", err)
	}
	child.Status = DepartmentStatusDisabled
	repo.items[child.ID] = child
	updated, err := service.SetStatus(context.Background(), actor, root.ID, DepartmentStatusDisabled, "request")
	if err != nil || updated.Status != DepartmentStatusDisabled {
		t.Fatalf("should allow disable after children are disabled, got %+v %v", updated, err)
	}
	if _, err = service.SetStatus(context.Background(), actor, child.ID, DepartmentStatusEnabled, "request"); gerror.Code(err) != consts.CodeConflict || !strings.Contains(err.Error(), "上级部门已停用") {
		t.Fatalf("expected disabled parent enable conflict, got %v", err)
	}
}

// TestDeleteDepartmentRejectsChildrenAndAssignedUsers 验证仍有子部门或在职人员时拒绝删除部门。
func TestDeleteDepartmentRejectsChildrenAndAssignedUsers(t *testing.T) {
	root := model.ManagedDepartment{ID: "01JDEPTA000000000000000001", Name: "总部", Code: "DEP0001", Status: 1}
	child := model.ManagedDepartment{ID: "01JDEPTA000000000000000002", ParentID: root.ID, Name: "门店", Code: "DEP0002", Status: 0}
	repo := newDepartmentRepositoryStub(root, child)
	service := departmentService(t, repo, PermissionDepartmentUpdate)
	actor := ManagementActor{TenantID: "tenant", UserID: "actor"}
	if err := service.DeleteDepartment(context.Background(), actor, root.ID, "request"); gerror.Code(err) != consts.CodeConflict || !strings.Contains(err.Error(), "子部门") {
		t.Fatalf("expected children delete conflict, got %v", err)
	}
	leaf := model.ManagedDepartment{ID: "01JDEPTA000000000000000003", Name: "空部门", Code: "DEP0003", Status: 1}
	repo.items[leaf.ID] = leaf
	repo.users["user-1"] = leaf.ID
	if err := service.DeleteDepartment(context.Background(), actor, leaf.ID, "request"); gerror.Code(err) != consts.CodeConflict || !strings.Contains(err.Error(), "员工归属") {
		t.Fatalf("expected assigned user delete conflict, got %v", err)
	}
	delete(repo.users, "user-1")
	if err := service.DeleteDepartment(context.Background(), actor, leaf.ID, "request-del"); err != nil {
		t.Fatal(err)
	}
	if _, ok := repo.items[leaf.ID]; ok || repo.deleteCalls != 1 {
		t.Fatalf("expected department to be deleted")
	}
}

// TestDepartmentWouldCycle 验证部门循环检测方法能识别直接和间接循环。
func TestDepartmentWouldCycle(t *testing.T) {
	items := []model.ManagedDepartment{
		{ID: "a"},
		{ID: "b", ParentID: "a"},
		{ID: "c", ParentID: "b"},
	}
	if !departmentWouldCycle(items, "a", "c") {
		t.Fatal("a under c should cycle")
	}
	if departmentWouldCycle(items, "c", "a") {
		t.Fatal("c under a should be allowed")
	}
}
