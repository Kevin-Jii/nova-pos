package dining

import (
	"context"
	"strings"
	"testing"
	"time"

	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/identity"
	"github.com/gogf/gf/v2/errors/gerror"
)

type fakeAuth struct {
	result identity.Authorization
	calls  int
}

// GetAuthorization 测试用授权：记录调用次数并返回预设授权。
func (f *fakeAuth) GetAuthorization(context.Context, string, string) (identity.Authorization, error) {
	f.calls++
	return f.result, nil
}

type fakeRepo struct {
	areas              []model.DiningArea
	tables             []model.DiningTable
	sessions           map[string]model.DiningSession
	areaPlatformActor  string
	tablePlatformActor string
}

// ListAreas 测试仓储：返回内存中的就餐区域列表。
func (f *fakeRepo) ListAreas(context.Context, string, string) ([]model.DiningArea, error) {
	return f.areas, nil
}
// CreateArea 测试仓储：记录平台操作者并把新区域追加到内存。
func (f *fakeRepo) CreateArea(_ context.Context, v model.DiningArea, platformActor string) error {
	f.areaPlatformActor = platformActor
	f.areas = append(f.areas, v)
	return nil
}
// ListTables 测试仓储：返回内存中的桌台列表。
func (f *fakeRepo) ListTables(context.Context, string, string, string) ([]model.DiningTable, error) {
	return f.tables, nil
}
// CreateTable 测试仓储：记录平台操作者并把新桌台追加到内存。
func (f *fakeRepo) CreateTable(_ context.Context, v model.DiningTable, platformActor string) error {
	f.tablePlatformActor = platformActor
	f.tables = append(f.tables, v)
	return nil
}
// CreateKindTable 测试仓储：按已占用编号生成该类型下一张桌台并保存。
func (f *fakeRepo) CreateKindTable(_ context.Context, v model.DiningTable, kind, platformActor string) (model.DiningTable, error) {
	taken := make([]string, 0, len(f.tables)*2)
	for _, table := range f.tables {
		if table.TenantID == v.TenantID && table.StoreID == v.StoreID {
			taken = append(taken, table.Code, table.Name)
		}
	}
	label, sortOrder, err := nextKindLabel(kind, taken)
	if err != nil {
		return model.DiningTable{}, err
	}
	v.AreaID, v.Code, v.Name, v.SortOrder = kind, label, label, sortOrder
	f.tablePlatformActor = platformActor
	f.tables = append(f.tables, v)
	return v, nil
}
// OpenSession 测试仓储：同一桌已有开放会话时返回冲突，否则保存新会话。
func (f *fakeRepo) OpenSession(_ context.Context, v model.DiningSession) error {
	for _, s := range f.sessions {
		if s.TableID == v.TableID && s.Status == model.DiningSessionOpen {
			return gerror.NewCode(consts.CodeConflict)
		}
	}
	f.sessions[v.ID] = v
	return nil
}
// CloseSession 测试仓储：关闭匹配的开放会话并记录关台人与时间。
func (f *fakeRepo) CloseSession(_ context.Context, tenant, store, id, user, platformUser string, at time.Time) (*model.DiningSession, error) {
	s, ok := f.sessions[id]
	if !ok || s.TenantID != tenant || s.StoreID != store {
		return nil, nil
	}
	if s.Status != "open" {
		return nil, gerror.NewCode(consts.CodeConflict)
	}
	s.Status = "closed"
	s.ClosedBy = user
	s.PlatformClosedBy = platformUser
	s.ClosedAt = &at
	f.sessions[id] = s
	return &s, nil
}
// newTestService 测试辅助：构造带固定 ID 和时间的堂食服务及内存仓储。
func newTestService(t *testing.T) (*Service, *fakeAuth, *fakeRepo) {
	t.Helper()
	a := &fakeAuth{result: identity.Authorization{Permissions: []string{PermissionRead, PermissionManage, PermissionSessionOpen, PermissionSessionClose}, Stores: []model.StoreScope{{StoreID: "store-1"}}}}
	r := &fakeRepo{sessions: map[string]model.DiningSession{}}
	s, e := NewService(r, a)
	if e != nil {
		t.Fatal(e)
	}
	n := 0
	s.newID = func() string { n++; return string(rune('a' + n)) }
	s.now = func() time.Time { return time.Unix(123, 0) }
	return s, a, r
}
// TestCreateKindTableNumbersHallRoomAndPackSeparately 验证大厅、包厢和打包桌按类型分别编号，并拒绝未知类型。
func TestCreateKindTableNumbersHallRoomAndPackSeparately(t *testing.T) {
	s, _, _ := newTestService(t)
	first, err := s.CreateTable(context.Background(), actor(), "store-1", CreateTableInput{Kind: "hall", Capacity: 4})
	if err != nil || first.Name != "大厅-1" || first.Code != "大厅-1" {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", first, err)
	}
	second, err := s.CreateTable(context.Background(), actor(), "store-1", CreateTableInput{Kind: "hall", Capacity: 4})
	if err != nil || second.Name != "大厅-2" {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", second, err)
	}
	room, err := s.CreateTable(context.Background(), actor(), "store-1", CreateTableInput{Kind: "room", Capacity: 8})
	if err != nil || room.Name != "包厢1" {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", room, err)
	}
	pack, err := s.CreateTable(context.Background(), actor(), "store-1", CreateTableInput{Kind: "pack", Capacity: 1})
	if err != nil || pack.Name != "打包-1" {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", pack, err)
	}
	if _, err = s.CreateTable(context.Background(), actor(), "store-1", CreateTableInput{Kind: "bar", Capacity: 2}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	label, _, err := nextKindLabel("hall", []string{"大厅-2", "大厅-9"})
	if err != nil || label != "大厅-10" {
		t.Fatalf("测试未通过：参数1=%s，参数2=%v", label, err)
	}
}
// actor 返回测试用的租户门店操作者。
func actor() Actor { return Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"} }
// TestDiningInputFreshAuthorizationAndLifecycle 验证区域、桌台、开台和关台的生命周期，以及每次操作都会刷新授权。
func TestDiningInputFreshAuthorizationAndLifecycle(t *testing.T) {
	s, a, _ := newTestService(t)
	if _, e := s.CreateArea(context.Background(), actor(), "store-1", CreateAreaInput{}); gerror.Code(e).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("测试未通过：参数1=%v", e)
	}
	area, e := s.CreateArea(context.Background(), actor(), "store-1", CreateAreaInput{Code: "main", Name: "Main"})
	if e != nil {
		t.Fatal(e)
	}
	table, e := s.CreateTable(context.Background(), actor(), "store-1", CreateTableInput{AreaID: area.ID, Code: "T1", Name: "Table 1", Capacity: 4})
	if e != nil || len(table.QrToken) != 32 {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", table, e)
	}
	session, e := s.OpenSession(context.Background(), actor(), "store-1", table.ID, OpenSessionInput{GuestCount: 2})
	if e != nil || session.ServiceMode != model.DiningServiceDineIn {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", session, e)
	}
	if _, e = s.OpenSession(context.Background(), actor(), "store-1", table.ID, OpenSessionInput{GuestCount: 2}); gerror.Code(e).Code() != consts.CodeConflict.Code() {
		t.Fatalf("测试未通过：参数1=%v", e)
	}
	closed, e := s.CloseSession(context.Background(), actor(), "store-1", session.ID)
	if e != nil || closed.ClosedBy != "user-1" {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", closed, e)
	}
	if _, e = s.OpenSession(context.Background(), actor(), "store-1", table.ID, OpenSessionInput{GuestCount: 1}); e != nil {
		t.Fatalf("测试未通过：参数1=%v", e)
	}
	if a.calls != 7 {
		t.Fatalf("测试未通过：参数1=%d", a.calls)
	}
}
// TestPlatformDiningActorBypassesTenantAuthorizationAndPreservesIdentity 验证平台管理员不走租户授权，且开关台只记录平台操作者身份。
func TestPlatformDiningActorBypassesTenantAuthorizationAndPreservesIdentity(t *testing.T) {
	s, authorization, repository := newTestService(t)
	platformActor := Actor{TenantID: "tenant-1", PlatformAdminID: "01J00000000000000000000000", StoreID: "store-1"}
	area, err := s.CreateArea(context.Background(), platformActor, "store-1", CreateAreaInput{Code: "main", Name: "大厅"})
	if err != nil {
		t.Fatal(err)
	}
	table, err := s.CreateTable(context.Background(), platformActor, "store-1", CreateTableInput{AreaID: area.ID, Code: "T1", Name: "一号桌", Capacity: 4})
	if err != nil {
		t.Fatal(err)
	}
	session, err := s.OpenSession(context.Background(), platformActor, "store-1", table.ID, OpenSessionInput{GuestCount: 2})
	if err != nil {
		t.Fatal(err)
	}
	if session.OpenedBy != "" || session.PlatformOpenedBy != platformActor.PlatformAdminID {
		t.Fatalf("平台开台 actor 错误：%+v", session)
	}
	closed, err := s.CloseSession(context.Background(), platformActor, "store-1", session.ID)
	if err != nil || closed.ClosedBy != "" || closed.PlatformClosedBy != platformActor.PlatformAdminID {
		t.Fatalf("平台关台 actor 错误：session=%+v err=%v", closed, err)
	}
	if authorization.calls != 0 {
		t.Fatalf("平台 actor 不得调用租户授权：%d", authorization.calls)
	}
	if repository.areaPlatformActor != platformActor.PlatformAdminID || repository.tablePlatformActor != platformActor.PlatformAdminID {
		t.Fatalf("平台区域/餐桌写入必须传递审计 actor：%+v", repository)
	}
}

// TestDiningActorBranchesAreStrictlyExclusive 验证缺少身份、身份混用或门店不一致的操作者都会被拒绝。
func TestDiningActorBranchesAreStrictlyExclusive(t *testing.T) {
	s, authorization, _ := newTestService(t)
	actors := []Actor{
		{TenantID: "tenant-1", StoreID: "store-1"},
		{TenantID: "tenant-1", UserID: "user-1", PlatformAdminID: "01J00000000000000000000000", StoreID: "store-1"},
		{TenantID: "tenant-1", PlatformAdminID: "short", StoreID: "store-1"},
		{TenantID: "tenant-1", PlatformAdminID: "01J00000000000000000000000", StoreID: "store-2"},
	}
	for _, actor := range actors {
		if _, err := s.ListAreas(context.Background(), actor, "store-1"); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
			t.Fatalf("非法 actor 应被拒绝：actor=%+v err=%v", actor, err)
		}
	}
	if authorization.calls != 0 {
		t.Fatalf("非法 actor 不得进入租户授权：%d", authorization.calls)
	}
}

// TestDiningServiceInputLimitsUseCharacters 验证备注和容量按字符/数值上限校验，超限时返回参数错误。
func TestDiningServiceInputLimitsUseCharacters(t *testing.T) {
	s, _, _ := newTestService(t)
	area, err := s.CreateArea(context.Background(), actor(), "store-1", CreateAreaInput{Code: "main", Name: "Main"})
	if err != nil {
		t.Fatal(err)
	}
	table, err := s.CreateTable(context.Background(), actor(), "store-1", CreateTableInput{AreaID: area.ID, Code: "T1", Name: "Table", Capacity: 65535})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.OpenSession(context.Background(), actor(), "store-1", table.ID, OpenSessionInput{GuestCount: 1, Note: strings.Repeat("中", 500)}); err != nil {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	if _, err = s.OpenSession(context.Background(), actor(), "store-1", table.ID, OpenSessionInput{GuestCount: 65536}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
	if _, err = s.CreateTable(context.Background(), actor(), "store-1", CreateTableInput{AreaID: area.ID, Code: "T2", Name: "Table", Capacity: 65536}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("测试未通过：参数1=%v", err)
	}
}

// TestOpenSessionRequiresDineInOrTakeawayAndFloorFollowsOrders 验证开台只允许堂食或打包，且楼面状态会随进行中订单变化。
func TestOpenSessionRequiresDineInOrTakeawayAndFloorFollowsOrders(t *testing.T) {
	s, _, repo := newTestService(t)
	area, err := s.CreateArea(context.Background(), actor(), "store-1", CreateAreaInput{Code: "main", Name: "大厅"})
	if err != nil {
		t.Fatal(err)
	}
	table, err := s.CreateTable(context.Background(), actor(), "store-1", CreateTableInput{AreaID: area.ID, Code: "T1", Name: "一号桌", Capacity: 4})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.OpenSession(context.Background(), actor(), "store-1", table.ID, OpenSessionInput{GuestCount: 1, ServiceMode: "pack"}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("非法模式应被拒绝：%v", err)
	}
	packed, err := s.OpenSession(context.Background(), actor(), "store-1", table.ID, OpenSessionInput{GuestCount: 1, ServiceMode: model.DiningServiceTakeaway})
	if err != nil || packed.ServiceMode != model.DiningServiceTakeaway {
		t.Fatalf("打包开台错误：%+v %v", packed, err)
	}
	repo.tables = []model.DiningTable{
		{ID: "idle", Status: model.DiningStatusActive},
		{ID: "opened", Status: model.DiningStatusActive, Occupied: true, OpenSession: &model.DiningSession{Status: model.DiningSessionOpen}},
		{ID: "dining", Status: model.DiningStatusActive, Occupied: true, OpenSession: &model.DiningSession{CookingOrderCount: 1}},
		{ID: "checkout", Status: model.DiningStatusActive, Occupied: true, OpenSession: &model.DiningSession{ReadyOrderCount: 1}},
		{ID: "disabled", Status: model.DiningStatusDisabled, Occupied: true, OpenSession: &model.DiningSession{CookingOrderCount: 1}},
	}
	listed, err := s.ListTables(context.Background(), actor(), "store-1", "")
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, item := range listed {
		got[item.ID] = item.FloorStatus
	}
	want := map[string]string{"idle": model.DiningFloorIdle, "opened": model.DiningFloorOpened, "dining": model.DiningFloorDining, "checkout": model.DiningFloorCheckout, "disabled": model.DiningFloorDisabled}
	for id, status := range want {
		if got[id] != status {
			t.Fatalf("桌台 %s 状态=%s，期望 %s", id, got[id], status)
		}
	}
}

// TestDiningAuthorizationSelectedStoreAndRevocation 验证未选门店、跨门店或权限被收回时拒绝访问堂食接口。
func TestDiningAuthorizationSelectedStoreAndRevocation(t *testing.T) {
	s, a, _ := newTestService(t)
	if _, e := s.ListAreas(context.Background(), Actor{TenantID: "tenant-1", UserID: "user-1"}, "store-1"); gerror.Code(e).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("测试未通过：参数1=%v", e)
	}
	if _, e := s.ListAreas(context.Background(), actor(), "store-2"); gerror.Code(e).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("测试未通过：参数1=%v", e)
	}
	a.result.Permissions = nil
	if _, e := s.ListAreas(context.Background(), actor(), "store-1"); gerror.Code(e).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("测试未通过：参数1=%v", e)
	}
}
