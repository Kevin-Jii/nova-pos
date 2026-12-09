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

// GetTableQRToken 测试仓储：按编号返回内存桌台的桌码 token。
func (f *fakeRepo) GetTableQRToken(_ context.Context, _, _, tableID string) (string, error) {
	for _, table := range f.tables {
		if table.ID == tableID {
			return table.QrToken, nil
		}
	}
	return "", fail(consts.CodeNotFound, "未找到桌台")
}

// SetTableQRStatus 测试仓储：在内存桌台上更新桌码状态。
func (f *fakeRepo) SetTableQRStatus(_ context.Context, _, _, tableID string, status uint8, _ time.Time, _, _, _ string) (*model.DiningTable, error) {
	for i := range f.tables {
		if f.tables[i].ID == tableID {
			f.tables[i].QrStatus = status
			updated := f.tables[i]
			return &updated, nil
		}
	}
	return nil, fail(consts.CodeNotFound, "未找到餐桌")
}

// ResetTableQRToken 测试仓储：在内存桌台上轮换 token 并清零扫码统计。
func (f *fakeRepo) ResetTableQRToken(_ context.Context, _, _, tableID, newToken string, _ time.Time, _, _, _ string) (*model.DiningTable, error) {
	for i := range f.tables {
		if f.tables[i].ID == tableID {
			f.tables[i].QrToken = newToken
			f.tables[i].QrScanCount = 0
			f.tables[i].QrLastScannedAt = nil
			updated := f.tables[i]
			return &updated, nil
		}
	}
	return nil, fail(consts.CodeNotFound, "未找到餐桌")
}

// ResolveTableByToken 测试仓储：按 token 命中内存桌台，状态有效时累计扫码次数。
func (f *fakeRepo) ResolveTableByToken(_ context.Context, token string, at time.Time) (*model.ResolvedTableContext, error) {
	for i := range f.tables {
		table := &f.tables[i]
		if table.QrToken != token {
			continue
		}
		if table.Status != model.DiningStatusActive || table.QrStatus != model.DiningStatusActive {
			return nil, fail(consts.CodeNotFound, "桌码无效或已停用")
		}
		table.QrScanCount++
		table.QrLastScannedAt = &at
		return &model.ResolvedTableContext{TenantID: table.TenantID, Store: model.Brief{ID: table.StoreID, Name: "测试门店"}, Table: &model.Brief{ID: table.ID, Name: table.Name}, QRToken: token}, nil
	}
	return nil, fail(consts.CodeNotFound, "桌码无效或已停用")
}

// CreateTable 测试仓储：记录平台操作者并把新桌台追加到内存。
func (f *fakeRepo) CreateTable(_ context.Context, v model.DiningTable, platformActor string) error {
	f.tablePlatformActor = platformActor
	f.tables = append(f.tables, v)
	return nil
}

// UpdateArea 测试仓储：按编号更新区域，编码重复时返回冲突。
func (f *fakeRepo) UpdateArea(_ context.Context, v model.DiningArea, platformActor string) (*model.DiningArea, error) {
	f.areaPlatformActor = platformActor
	for i := range f.areas {
		if f.areas[i].ID != v.ID || f.areas[i].TenantID != v.TenantID || f.areas[i].StoreID != v.StoreID {
			continue
		}
		for _, other := range f.areas {
			if other.ID != v.ID && other.TenantID == v.TenantID && other.StoreID == v.StoreID && other.Code == v.Code {
				return nil, gerror.NewCode(consts.CodeConflict, "区域编码已存在")
			}
		}
		v.Status = f.areas[i].Status
		v.CreatedAt = f.areas[i].CreatedAt
		f.areas[i] = v
		updated := v
		return &updated, nil
	}
	return nil, gerror.NewCode(consts.CodeNotFound, "未找到就餐区域")
}

// ReorderAreas 测试仓储：要求编号覆盖当前门店全部区域，并按新顺序写回排序。
func (f *fakeRepo) ReorderAreas(_ context.Context, tenant, store string, areaIDs []string, platformActor string) ([]model.DiningArea, error) {
	f.areaPlatformActor = platformActor
	indexes := map[string]int{}
	for i := range f.areas {
		if f.areas[i].TenantID == tenant && f.areas[i].StoreID == store {
			indexes[f.areas[i].ID] = i
		}
	}
	if len(indexes) != len(areaIDs) {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "请按当前区域完整排序")
	}
	for order, id := range areaIDs {
		index, ok := indexes[id]
		if !ok {
			return nil, gerror.NewCode(consts.CodeNotFound, "未找到就餐区域")
		}
		f.areas[index].SortOrder = order + 1
	}
	out := make([]model.DiningArea, 0, len(areaIDs))
	for _, id := range areaIDs {
		out = append(out, f.areas[indexes[id]])
	}
	return out, nil
}

// SetAreaStatus 测试仓储：区域内仍有开台时拒绝停用。
func (f *fakeRepo) SetAreaStatus(_ context.Context, tenant, store, areaID string, status uint8, at time.Time, platformActor string) (*model.DiningArea, error) {
	f.areaPlatformActor = platformActor
	for i := range f.areas {
		area := &f.areas[i]
		if area.ID != areaID || area.TenantID != tenant || area.StoreID != store {
			continue
		}
		if status == model.DiningStatusDisabled && f.areaHasOpenSession(tenant, store, areaID) {
			return nil, gerror.NewCode(consts.CodeConflict, "区域内仍有已开台桌台，不能停用")
		}
		area.Status = status
		area.UpdatedAt = at
		updated := *area
		return &updated, nil
	}
	return nil, gerror.NewCode(consts.CodeNotFound, "未找到就餐区域")
}

// UpdateTable 测试仓储：更新桌号、名称、容量和区域，目标区域停用时拒绝迁移。
func (f *fakeRepo) UpdateTable(_ context.Context, v model.DiningTable, platformActor string) (*model.DiningTable, error) {
	f.tablePlatformActor = platformActor
	for i := range f.tables {
		current := &f.tables[i]
		if current.ID != v.ID || current.TenantID != v.TenantID || current.StoreID != v.StoreID {
			continue
		}
		var target *model.DiningArea
		for index := range f.areas {
			if f.areas[index].ID == v.AreaID && f.areas[index].TenantID == v.TenantID && f.areas[index].StoreID == v.StoreID {
				target = &f.areas[index]
				break
			}
		}
		if target == nil {
			return nil, gerror.NewCode(consts.CodeNotFound, "未找到就餐区域")
		}
		if target.ID != current.AreaID && target.Status != model.DiningStatusActive {
			return nil, gerror.NewCode(consts.CodeConflict, "不能把桌台移到已停用区域")
		}
		for _, other := range f.tables {
			if other.ID != v.ID && other.TenantID == v.TenantID && other.StoreID == v.StoreID && other.Code == v.Code {
				return nil, gerror.NewCode(consts.CodeConflict, "桌号已存在")
			}
		}
		v.Status = current.Status
		v.QrToken = current.QrToken
		v.CreatedAt = current.CreatedAt
		v.AreaStatus = target.Status
		v.Occupied = f.tableOpen(v.ID)
		*current = v
		updated := v
		return &updated, nil
	}
	return nil, gerror.NewCode(consts.CodeNotFound, "未找到餐桌")
}

// SetTableStatus 测试仓储：开台中不能停用，所属区域停用时不能启用。
func (f *fakeRepo) SetTableStatus(_ context.Context, tenant, store, tableID string, status uint8, at time.Time, platformActor string) (*model.DiningTable, error) {
	f.tablePlatformActor = platformActor
	for i := range f.tables {
		table := &f.tables[i]
		if table.ID != tableID || table.TenantID != tenant || table.StoreID != store {
			continue
		}
		var areaStatus uint8
		for _, area := range f.areas {
			if area.ID == table.AreaID && area.TenantID == tenant && area.StoreID == store {
				areaStatus = area.Status
				break
			}
		}
		if status == model.DiningStatusActive && areaStatus != model.DiningStatusActive {
			return nil, gerror.NewCode(consts.CodeConflict, "所属区域已停用，不能启用桌台")
		}
		if status == model.DiningStatusDisabled && f.tableOpen(table.ID) {
			return nil, gerror.NewCode(consts.CodeConflict, "桌台仍在开台，不能停用")
		}
		table.Status = status
		table.UpdatedAt = at
		table.AreaStatus = areaStatus
		table.Occupied = f.tableOpen(table.ID)
		updated := *table
		return &updated, nil
	}
	return nil, gerror.NewCode(consts.CodeNotFound, "未找到餐桌")
}

// areaHasOpenSession 判断区域内是否还有未关闭的就餐会话。
func (f *fakeRepo) areaHasOpenSession(tenant, store, areaID string) bool {
	for _, table := range f.tables {
		if table.TenantID == tenant && table.StoreID == store && table.AreaID == areaID && f.tableOpen(table.ID) {
			return true
		}
	}
	return false
}

// tableOpen 判断桌台是否存在未关闭的就餐会话。
func (f *fakeRepo) tableOpen(tableID string) bool {
	for _, session := range f.sessions {
		if session.TableID == tableID && session.Status == model.DiningSessionOpen {
			return true
		}
	}
	return false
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

// TransferSession 测试仓储：把开放会话改挂到目标桌台，目标已有开放会话时冲突。
func (f *fakeRepo) TransferSession(_ context.Context, tenant, store, id, targetTableID, _ string, _ time.Time) (*model.DiningSession, error) {
	s, ok := f.sessions[id]
	if !ok || s.TenantID != tenant || s.StoreID != store {
		return nil, nil
	}
	if s.Status != model.DiningSessionOpen {
		return nil, gerror.NewCode(consts.CodeConflict)
	}
	for _, other := range f.sessions {
		if other.TableID == targetTableID && other.Status == model.DiningSessionOpen {
			return nil, gerror.NewCode(consts.CodeConflict)
		}
	}
	s.TableID = targetTableID
	f.sessions[id] = s
	return &s, nil
}

// MergeSession 测试仓储：人数相加并关闭源会话，返回目标会话（假仓储不建模订单改挂）。
func (f *fakeRepo) MergeSession(_ context.Context, tenant, store, id, targetTableID, user, platformUser string, at time.Time) (*model.DiningSession, error) {
	source, ok := f.sessions[id]
	if !ok || source.TenantID != tenant || source.StoreID != store {
		return nil, nil
	}
	if source.Status != model.DiningSessionOpen {
		return nil, gerror.NewCode(consts.CodeConflict)
	}
	for key, other := range f.sessions {
		if other.TableID == targetTableID && other.Status == model.DiningSessionOpen && other.ID != id {
			other.GuestCount += source.GuestCount
			f.sessions[key] = other
			source.Status = model.DiningSessionClosed
			source.ClosedBy = user
			source.PlatformClosedBy = platformUser
			source.ClosedAt = &at
			f.sessions[id] = source
			return &other, nil
		}
	}
	return nil, gerror.NewCode(consts.CodeConflict)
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
		{ID: "pending", Status: model.DiningStatusActive, Occupied: true, OpenSession: &model.DiningSession{CookingOrderCount: 1, PendingAcceptCount: 1}},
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
	want := map[string]string{"idle": model.DiningFloorIdle, "opened": model.DiningFloorOpened, "pending": model.DiningFloorPendingAccept, "dining": model.DiningFloorDining, "checkout": model.DiningFloorCheckout, "disabled": model.DiningFloorDisabled}
	for id, status := range want {
		if got[id] != status {
			t.Fatalf("桌台 %s 状态=%s，期望 %s", id, got[id], status)
		}
	}
}

// TestAreaAndTableMaintenanceCoversEditSortDisableAndOpenTableGuard 验证区域和桌台的编辑、排序、停用，以及开台时不能停用。
func TestAreaAndTableMaintenanceCoversEditSortDisableAndOpenTableGuard(t *testing.T) {
	s, authorization, repo := newTestService(t)
	first, err := s.CreateArea(context.Background(), actor(), "store-1", CreateAreaInput{Code: "hall", Name: "大厅", SortOrder: 1})
	if err != nil {
		t.Fatal(err)
	}
	second, err := s.CreateArea(context.Background(), actor(), "store-1", CreateAreaInput{Code: "room", Name: "包厢", SortOrder: 2})
	if err != nil {
		t.Fatal(err)
	}
	renamed, err := s.UpdateArea(context.Background(), actor(), "store-1", first.ID, UpdateAreaInput{Code: "hall", Name: "大厅 A", SortOrder: 3})
	if err != nil || renamed.Name != "大厅 A" || renamed.Status != model.DiningStatusActive {
		t.Fatalf("更新区域错误：%+v %v", renamed, err)
	}
	if _, err = s.UpdateArea(context.Background(), actor(), "store-1", first.ID, UpdateAreaInput{Code: "", Name: "大厅"}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("空编码应被拒绝：%v", err)
	}
	ordered, err := s.ReorderAreas(context.Background(), actor(), "store-1", []string{second.ID, first.ID})
	if err != nil || len(ordered) != 2 || ordered[0].ID != second.ID || ordered[0].SortOrder != 1 || ordered[1].SortOrder != 2 {
		t.Fatalf("排序错误：%+v %v", ordered, err)
	}
	if _, err = s.ReorderAreas(context.Background(), actor(), "store-1", []string{first.ID, first.ID}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("重复排序应被拒绝：%v", err)
	}
	if _, err = s.ReorderAreas(context.Background(), actor(), "store-1", []string{first.ID}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("不完整排序应被拒绝：%v", err)
	}
	table, err := s.CreateTable(context.Background(), actor(), "store-1", CreateTableInput{AreaID: first.ID, Code: "A01", Name: "靠窗", Capacity: 4})
	if err != nil {
		t.Fatal(err)
	}
	edited, err := s.UpdateTable(context.Background(), actor(), "store-1", table.ID, UpdateTableInput{AreaID: second.ID, Code: "B01", Name: "包厢一", Capacity: 8, SortOrder: 1})
	if err != nil || edited.Code != "B01" || edited.Name != "包厢一" || edited.Capacity != 8 || edited.AreaID != second.ID {
		t.Fatalf("更新桌台错误：%+v %v", edited, err)
	}
	session, err := s.OpenSession(context.Background(), actor(), "store-1", table.ID, OpenSessionInput{GuestCount: 6})
	if err != nil || session.GuestCount != 6 {
		t.Fatalf("开台未记录就餐人数：%+v %v", session, err)
	}
	if _, err = s.SetTableStatus(context.Background(), actor(), "store-1", table.ID, model.DiningStatusDisabled); gerror.Code(err).Code() != consts.CodeConflict.Code() || !strings.Contains(err.Error(), "桌台仍在开台") {
		t.Fatalf("开台中应禁止停用桌台：%v", err)
	}
	if _, err = s.SetAreaStatus(context.Background(), actor(), "store-1", second.ID, model.DiningStatusDisabled); gerror.Code(err).Code() != consts.CodeConflict.Code() || !strings.Contains(err.Error(), "已开台桌台") {
		t.Fatalf("区域内有开台时应禁止停用：%v", err)
	}
	if _, err = s.CloseSession(context.Background(), actor(), "store-1", session.ID); err != nil {
		t.Fatal(err)
	}
	disabledTable, err := s.SetTableStatus(context.Background(), actor(), "store-1", table.ID, model.DiningStatusDisabled)
	if err != nil || disabledTable.FloorStatus != model.DiningFloorDisabled {
		t.Fatalf("停用桌台错误：%+v %v", disabledTable, err)
	}
	disabledArea, err := s.SetAreaStatus(context.Background(), actor(), "store-1", first.ID, model.DiningStatusDisabled)
	if err != nil || disabledArea.Status != model.DiningStatusDisabled {
		t.Fatalf("停用空区域错误：%+v %v", disabledArea, err)
	}
	if _, err = s.SetTableStatus(context.Background(), actor(), "store-1", table.ID, model.DiningStatusActive); err != nil {
		t.Fatal(err)
	}
	repo.tables = []model.DiningTable{{ID: "area-off", Status: model.DiningStatusActive, AreaStatus: model.DiningStatusDisabled, Occupied: true, OpenSession: &model.DiningSession{CookingOrderCount: 1}}}
	listed, err := s.ListTables(context.Background(), actor(), "store-1", "")
	if err != nil || len(listed) != 1 || listed[0].FloorStatus != model.DiningFloorDisabled {
		t.Fatalf("停用区域应让桌台显示停用：%+v %v", listed, err)
	}
	authorization.result.Permissions = []string{PermissionRead}
	if _, err = s.UpdateArea(context.Background(), actor(), "store-1", first.ID, UpdateAreaInput{Code: "hall", Name: "大厅"}); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("缺少维护权限应被拒绝：%v", err)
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

// TestTransferAndMergeSession 验证转台把会话移到空闲桌、并台人数相加并关闭源会话，以及入参校验。
func TestTransferAndMergeSession(t *testing.T) {
	s, _, repo := newTestService(t)
	area, e := s.CreateArea(context.Background(), actor(), "store-1", CreateAreaInput{Code: "main", Name: "Main"})
	if e != nil {
		t.Fatal(e)
	}
	t1, e := s.CreateTable(context.Background(), actor(), "store-1", CreateTableInput{AreaID: area.ID, Code: "T1", Name: "Table 1", Capacity: 4})
	if e != nil {
		t.Fatal(e)
	}
	t2, e := s.CreateTable(context.Background(), actor(), "store-1", CreateTableInput{AreaID: area.ID, Code: "T2", Name: "Table 2", Capacity: 4})
	if e != nil {
		t.Fatal(e)
	}
	t3, e := s.CreateTable(context.Background(), actor(), "store-1", CreateTableInput{AreaID: area.ID, Code: "T3", Name: "Table 3", Capacity: 6})
	if e != nil {
		t.Fatal(e)
	}
	s1, e := s.OpenSession(context.Background(), actor(), "store-1", t1.ID, OpenSessionInput{GuestCount: 2})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.TransferSession(context.Background(), actor(), "store-1", s1.ID, TransferSessionInput{}); gerror.Code(e).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("转台缺少目标桌台应报参数错误：%v", e)
	}
	moved, e := s.TransferSession(context.Background(), actor(), "store-1", s1.ID, TransferSessionInput{TargetTableID: t2.ID})
	if e != nil || moved.TableID != t2.ID || moved.Status != model.DiningSessionOpen {
		t.Fatalf("转台结果不正确：%#v %v", moved, e)
	}
	s3, e := s.OpenSession(context.Background(), actor(), "store-1", t3.ID, OpenSessionInput{GuestCount: 3})
	if e != nil {
		t.Fatal(e)
	}
	merged, e := s.MergeSession(context.Background(), actor(), "store-1", s1.ID, MergeSessionInput{TargetTableID: t3.ID})
	if e != nil || merged.ID != s3.ID || merged.GuestCount != 5 {
		t.Fatalf("并台结果不正确：%#v %v", merged, e)
	}
	if repo.sessions[s1.ID].Status != model.DiningSessionClosed {
		t.Fatalf("并台后源会话应已关闭：%#v", repo.sessions[s1.ID])
	}
}
