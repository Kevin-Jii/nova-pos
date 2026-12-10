package dining

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"api-server/internal/consts"
	"api-server/internal/model"
	"api-server/internal/service/identity"
	"api-server/internal/service/notify"

	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/oklog/ulid/v2"
)

const (
	PermissionRead         = "dining.read"
	PermissionManage       = "dining.manage"
	PermissionSessionOpen  = "dining.session.open"
	PermissionSessionClose = "dining.session.close"
)

type Actor struct {
	TenantID        string
	UserID          string
	PlatformAdminID string
	StoreID         string
}
type CreateAreaInput struct {
	Code, Name string
	SortOrder  int
}
type CreateTableInput struct {
	AreaID, Code, Name, Kind string
	Capacity                 uint
	SortOrder                int
}
type UpdateAreaInput struct {
	Code, Name string
	SortOrder  int
}
type UpdateTableInput struct {
	AreaID, Code, Name string
	Capacity           uint
	SortOrder          int
}
type OpenSessionInput struct {
	GuestCount  uint
	ServiceMode string
	Note        string
}

// TransferSessionInput 是转台入参：把当前会话整体移到目标空闲桌台。
type TransferSessionInput struct {
	TargetTableID string
}

// MergeSessionInput 是并台入参：把当前会话的未结束订单合并到目标桌台的会话。
type MergeSessionInput struct {
	TargetTableID string
}

// Port 是 HTTP 适配器使用的用餐应用服务边界。
type Port interface {
	// ListAreas 校验读权限后列出就餐区域，没有数据时返回空列表。
	ListAreas(context.Context, Actor, string) ([]model.DiningArea, error)
	// CreateArea 校验管理权限后校验编码和名称并创建就餐区域。
	CreateArea(context.Context, Actor, string, CreateAreaInput) (*model.DiningArea, error)
	// ListTables 校验读权限后列出桌台，可按区域过滤，并为每张桌计算楼面状态。
	ListTables(context.Context, Actor, string, string) ([]model.DiningTable, error)
	// CreateTable 校验管理权限后创建桌台：指定类型时自动编号并生成桌码，否则在指定区域按编码名称创建。
	CreateTable(context.Context, Actor, string, CreateTableInput) (*model.DiningTable, error)
	// UpdateArea 校验管理权限后更新区域编码、名称和排序。
	UpdateArea(context.Context, Actor, string, string, UpdateAreaInput) (*model.DiningArea, error)
	// ReorderAreas 校验管理权限后按给定顺序重排当前门店的全部区域。
	ReorderAreas(context.Context, Actor, string, []string) ([]model.DiningArea, error)
	// SetAreaStatus 校验管理权限后启用或停用区域；区域内仍有开台时拒绝停用。
	SetAreaStatus(context.Context, Actor, string, string, uint8) (*model.DiningArea, error)
	// UpdateTable 校验管理权限后更新桌号、名称、容纳人数、所属区域和排序。
	UpdateTable(context.Context, Actor, string, string, UpdateTableInput) (*model.DiningTable, error)
	// SetTableStatus 校验管理权限后启用或停用桌台；桌台仍开台或所属区域已停用时拒绝。
	SetTableStatus(context.Context, Actor, string, string, uint8) (*model.DiningTable, error)
	// OpenSession 校验开台权限后为桌台开启就餐会话；未传服务方式时默认为堂食。
	OpenSession(context.Context, Actor, string, string, OpenSessionInput) (*model.DiningSession, error)
	// CloseSession 校验关台权限后关闭指定就餐会话，会话不存在时返回未找到。
	CloseSession(context.Context, Actor, string, string) (*model.DiningSession, error)
	// TransferSession 校验开台权限后把会话整体转到目标空闲桌台，订单随会话一起走。
	TransferSession(context.Context, Actor, string, string, TransferSessionInput) (*model.DiningSession, error)
	// MergeSession 校验关台权限后把源会话未结束订单合并到目标桌台会话，并关闭源会话。
	MergeSession(context.Context, Actor, string, string, MergeSessionInput) (*model.DiningSession, error)
	// GetTableMiniCode 校验读权限后调微信服务端接口生成桌台小程序码图片（末参为版本，可空）。
	GetTableMiniCode(context.Context, Actor, string, string, string) (*model.TableMiniCode, error)
	// SetTableQRStatus 校验管理权限后启用或停用桌码（与桌台启停独立），并写审计。
	SetTableQRStatus(context.Context, Actor, string, string, uint8, string) (*model.DiningTable, error)
	// ResetTableQR 校验管理权限后轮换桌码 token，旧码立即失效，并写审计。
	ResetTableQR(context.Context, Actor, string, string, string) (*model.DiningTable, error)
	// ResolveTable 公开解析桌码（限流后按 token 查桌台并记录扫码统计），供顾客扫码点餐使用。
	ResolveTable(context.Context, string) (*model.ResolvedTableContext, error)
}

type AuthorizationProvider interface {
	// GetAuthorization 查询指定用户在租户下的授权结果。
	GetAuthorization(context.Context, string, string) (identity.Authorization, error)
}
type Repository interface {
	// ListAreas 校验读权限后列出就餐区域，没有数据时返回空列表。
	ListAreas(context.Context, string, string) ([]model.DiningArea, error)
	// CreateArea 校验管理权限后校验编码和名称并创建就餐区域。
	CreateArea(context.Context, model.DiningArea, string) error
	// ListTables 校验读权限后列出桌台，可按区域过滤，并为每张桌计算楼面状态。
	ListTables(context.Context, string, string, string) ([]model.DiningTable, error)
	// CreateTable 校验管理权限后创建桌台：指定类型时自动编号并生成桌码，否则在指定区域按编码名称创建。
	CreateTable(context.Context, model.DiningTable, string) error
	// UpdateArea 更新区域编码、名称和排序，区域不存在时返回未找到。
	UpdateArea(context.Context, model.DiningArea, string) (*model.DiningArea, error)
	// ReorderAreas 按给定顺序重写当前门店全部区域的排序。
	ReorderAreas(context.Context, string, string, []string, string) ([]model.DiningArea, error)
	// SetAreaStatus 启用或停用区域；区域内仍有开台时拒绝停用。
	SetAreaStatus(context.Context, string, string, string, uint8, time.Time, string) (*model.DiningArea, error)
	// UpdateTable 更新桌号、名称、容纳人数、所属区域和排序。
	UpdateTable(context.Context, model.DiningTable, string) (*model.DiningTable, error)
	// SetTableStatus 启用或停用桌台；桌台仍开台或所属区域已停用时拒绝。
	SetTableStatus(context.Context, string, string, string, uint8, time.Time, string) (*model.DiningTable, error)
	// CreateKindTable 在事务中确保类型区域存在，按已占用编号生成下一张该类型桌台并写入。
	CreateKindTable(context.Context, model.DiningTable, string, string) (model.DiningTable, error)
	// OpenSession 校验开台权限后为桌台开启就餐会话；未传服务方式时默认为堂食。
	OpenSession(context.Context, model.DiningSession) error
	// CloseSession 校验关台权限后关闭指定就餐会话，会话不存在时返回未找到。
	CloseSession(context.Context, string, string, string, string, string, time.Time) (*model.DiningSession, error)
	// TransferSession 在事务中把开放会话转到目标桌台；目标桌台停用或已有开放会话时拒绝。
	TransferSession(context.Context, string, string, string, string, string, time.Time) (*model.DiningSession, error)
	// MergeSession 在事务中把源会话未结束订单改挂目标会话、人数相加并关闭源会话，返回目标会话。
	MergeSession(context.Context, string, string, string, string, string, string, time.Time) (*model.DiningSession, error)
	// GetTableQRToken 读取指定桌台的桌码 token，不存在时返回未找到。
	GetTableQRToken(context.Context, string, string, string) (string, error)
	// SetTableQRStatus 更新桌码启停状态并写审计，桌台不存在时返回未找到。
	SetTableQRStatus(context.Context, string, string, string, uint8, time.Time, string, string, string) (*model.DiningTable, error)
	// ResetTableQRToken 轮换桌码 token 并清零扫码统计、写审计，桌台不存在时返回未找到。
	ResetTableQRToken(context.Context, string, string, string, string, time.Time, string, string, string) (*model.DiningTable, error)
	// ResolveTableByToken 按 token 解析桌台并累计扫码统计，无效或已停用时统一返回未找到。
	ResolveTableByToken(context.Context, string, time.Time) (*model.ResolvedTableContext, error)
}

type Service struct {
	repository    Repository
	authorization AuthorizationProvider
	now           func() time.Time
	newID         func() string
	// miniCode 是可选的小程序码生成器（微信服务端接口客户端），未注入时桌码生成不可用。
	events *notify.Hub
	miniCode MiniCodeProvider
	// resolveLimits 是公开桌码解析的进程内限流器。
	resolveLimits *resolveLimiter
}

var _ Port = (*Service)(nil)

// SetEventHub 注入事件中心（cmd 装配），桌台会话变更时推送给收银台刷新楼面。
func (s *Service) SetEventHub(hub *notify.Hub) { s.events = hub }

// publishFloorChanged 发布楼面变更事件，未注入事件中心时静默跳过。
func (s *Service) publishFloorChanged(tenantID, storeID string) {
	if s.events != nil {
		s.events.Publish(notify.Event{Type: notify.EventFloorChanged, TenantID: tenantID, StoreID: storeID})
	}
}

// NewService 构造堂食服务，注入仓储与授权，并设置默认的当前时间和 ID 生成器。
func NewService(repository Repository, authorization AuthorizationProvider) (*Service, error) {
	if repository == nil || authorization == nil {
		return nil, gerror.New("餐台存储库和授权提供方不能为空")
	}
	return &Service{repository: repository, authorization: authorization, now: time.Now, newID: func() string { return ulid.Make().String() }, resolveLimits: newResolveLimiter()}, nil
}

// ListAreas 校验读权限后列出就餐区域，没有数据时返回空列表。
func (s *Service) ListAreas(ctx context.Context, actor Actor, storeID string) ([]model.DiningArea, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	values, err := s.repository.ListAreas(ctx, actor.TenantID, storeID)
	if err != nil {
		return nil, preserveCode(err, "查询就餐区域")
	}
	if values == nil {
		values = make([]model.DiningArea, 0)
	}
	return values, nil
}

// CreateArea 校验管理权限后校验编码和名称并创建就餐区域。
func (s *Service) CreateArea(ctx context.Context, actor Actor, storeID string, in CreateAreaInput) (*model.DiningArea, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionManage); err != nil {
		return nil, err
	}
	in.Code, in.Name = strings.TrimSpace(in.Code), strings.TrimSpace(in.Name)
	if in.Code == "" || in.Name == "" || utf8.RuneCountInString(in.Code) > 64 || utf8.RuneCountInString(in.Name) > 128 {
		return nil, fail(consts.CodeInvalidRequest, "区域编码和名称不能为空且不能超过长度限制")
	}
	now := s.now()
	v := model.DiningArea{ID: s.newID(), TenantID: actor.TenantID, StoreID: storeID, Code: in.Code, Name: in.Name, SortOrder: in.SortOrder, Status: model.DiningStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := s.repository.CreateArea(ctx, v, actor.PlatformAdminID); err != nil {
		return nil, preserveCode(err, "创建就餐区域")
	}
	return &v, nil
}

// ListTables 校验读权限后列出桌台，可按区域过滤，并为每张桌计算楼面状态。
func (s *Service) ListTables(ctx context.Context, actor Actor, storeID, areaID string) ([]model.DiningTable, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if utf8.RuneCountInString(areaID) > 26 {
		return nil, fail(consts.CodeInvalidRequest, "areaId 超出长度限制")
	}
	values, err := s.repository.ListTables(ctx, actor.TenantID, storeID, areaID)
	if err != nil {
		return nil, preserveCode(err, "查询餐桌")
	}
	if values == nil {
		values = make([]model.DiningTable, 0)
	}
	for i := range values {
		values[i].FloorStatus = deriveFloorStatus(values[i])
	}
	return values, nil
}

// CreateTable 校验管理权限后创建桌台：指定类型时自动编号并生成桌码，否则在指定区域按编码名称创建。
func (s *Service) CreateTable(ctx context.Context, actor Actor, storeID string, in CreateTableInput) (*model.DiningTable, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionManage); err != nil {
		return nil, err
	}
	in.Kind = strings.TrimSpace(in.Kind)
	if in.Kind != "" {
		if _, ok := tableKindByCode[in.Kind]; !ok || in.Capacity == 0 || in.Capacity > 65535 {
			return nil, fail(consts.CodeInvalidRequest, "请选择大厅、包厢或打包，并填写正数容量")
		}
		token, err := newTableQRToken()
		if err != nil {
			return nil, gerror.WrapCode(consts.CodeInternal, err, "生成桌码")
		}
		now := s.now()
		v := model.DiningTable{ID: s.newID(), TenantID: actor.TenantID, StoreID: storeID, Capacity: in.Capacity, Status: model.DiningStatusActive, QrToken: token, CreatedAt: now, UpdatedAt: now}
		created, err := s.repository.CreateKindTable(ctx, v, in.Kind, actor.PlatformAdminID)
		if err != nil {
			return nil, preserveCode(err, "创建餐桌")
		}
		return &created, nil
	}
	in.AreaID, in.Code, in.Name = strings.TrimSpace(in.AreaID), strings.TrimSpace(in.Code), strings.TrimSpace(in.Name)
	if in.AreaID == "" || utf8.RuneCountInString(in.AreaID) > 26 || in.Code == "" || utf8.RuneCountInString(in.Code) > 64 || in.Name == "" || utf8.RuneCountInString(in.Name) > 128 || in.Capacity == 0 || in.Capacity > 65535 {
		return nil, fail(consts.CodeInvalidRequest, "areaId、编码、名称和正数容量必须符合长度限制")
	}
	token, err := newTableQRToken()
	if err != nil {
		return nil, gerror.WrapCode(consts.CodeInternal, err, "生成桌码")
	}
	now := s.now()
	v := model.DiningTable{ID: s.newID(), TenantID: actor.TenantID, StoreID: storeID, AreaID: in.AreaID, Code: in.Code, Name: in.Name, Capacity: in.Capacity, SortOrder: in.SortOrder, Status: model.DiningStatusActive, QrToken: token, CreatedAt: now, UpdatedAt: now}
	if err := s.repository.CreateTable(ctx, v, actor.PlatformAdminID); err != nil {
		return nil, preserveCode(err, "创建餐桌")
	}
	return &v, nil
}

// UpdateArea 校验管理权限后更新区域编码、名称和排序。
func (s *Service) UpdateArea(ctx context.Context, actor Actor, storeID, areaID string, in UpdateAreaInput) (*model.DiningArea, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionManage); err != nil {
		return nil, err
	}
	areaID = strings.TrimSpace(areaID)
	in.Code, in.Name = strings.TrimSpace(in.Code), strings.TrimSpace(in.Name)
	if areaID == "" || utf8.RuneCountInString(areaID) > 26 || in.Code == "" || in.Name == "" || utf8.RuneCountInString(in.Code) > 64 || utf8.RuneCountInString(in.Name) > 128 {
		return nil, fail(consts.CodeInvalidRequest, "区域编码和名称不能为空且不能超过长度限制")
	}
	updated, err := s.repository.UpdateArea(ctx, model.DiningArea{ID: areaID, TenantID: actor.TenantID, StoreID: storeID, Code: in.Code, Name: in.Name, SortOrder: in.SortOrder, UpdatedAt: s.now()}, actor.PlatformAdminID)
	if err != nil {
		return nil, preserveCode(err, "更新就餐区域")
	}
	if updated == nil {
		return nil, fail(consts.CodeNotFound, "未找到就餐区域")
	}
	return updated, nil
}

// ReorderAreas 校验管理权限后按给定顺序重排当前门店的全部区域。
func (s *Service) ReorderAreas(ctx context.Context, actor Actor, storeID string, areaIDs []string) ([]model.DiningArea, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionManage); err != nil {
		return nil, err
	}
	if len(areaIDs) == 0 {
		return nil, fail(consts.CodeInvalidRequest, "请按当前区域完整排序")
	}
	cleaned := make([]string, 0, len(areaIDs))
	seen := make(map[string]struct{}, len(areaIDs))
	for _, id := range areaIDs {
		id = strings.TrimSpace(id)
		if id == "" || utf8.RuneCountInString(id) > 26 {
			return nil, fail(consts.CodeInvalidRequest, "区域编号无效")
		}
		if _, ok := seen[id]; ok {
			return nil, fail(consts.CodeInvalidRequest, "区域顺序不能重复")
		}
		seen[id] = struct{}{}
		cleaned = append(cleaned, id)
	}
	values, err := s.repository.ReorderAreas(ctx, actor.TenantID, storeID, cleaned, actor.PlatformAdminID)
	if err != nil {
		return nil, preserveCode(err, "调整就餐区域排序")
	}
	if values == nil {
		values = make([]model.DiningArea, 0)
	}
	return values, nil
}

// SetAreaStatus 校验管理权限后启用或停用区域；区域内仍有开台时拒绝停用。
func (s *Service) SetAreaStatus(ctx context.Context, actor Actor, storeID, areaID string, status uint8) (*model.DiningArea, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionManage); err != nil {
		return nil, err
	}
	areaID = strings.TrimSpace(areaID)
	if areaID == "" || utf8.RuneCountInString(areaID) > 26 || !validDiningStatus(status) {
		return nil, fail(consts.CodeInvalidRequest, "必须提供有效的区域和状态")
	}
	updated, err := s.repository.SetAreaStatus(ctx, actor.TenantID, storeID, areaID, status, s.now(), actor.PlatformAdminID)
	if err != nil {
		return nil, preserveCode(err, "更新就餐区域状态")
	}
	if updated == nil {
		return nil, fail(consts.CodeNotFound, "未找到就餐区域")
	}
	return updated, nil
}

// UpdateTable 校验管理权限后更新桌号、名称、容纳人数、所属区域和排序。
func (s *Service) UpdateTable(ctx context.Context, actor Actor, storeID, tableID string, in UpdateTableInput) (*model.DiningTable, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionManage); err != nil {
		return nil, err
	}
	tableID = strings.TrimSpace(tableID)
	in.AreaID, in.Code, in.Name = strings.TrimSpace(in.AreaID), strings.TrimSpace(in.Code), strings.TrimSpace(in.Name)
	if tableID == "" || utf8.RuneCountInString(tableID) > 26 || in.AreaID == "" || utf8.RuneCountInString(in.AreaID) > 26 || in.Code == "" || utf8.RuneCountInString(in.Code) > 64 || in.Name == "" || utf8.RuneCountInString(in.Name) > 128 || in.Capacity == 0 || in.Capacity > 65535 {
		return nil, fail(consts.CodeInvalidRequest, "桌号、名称、所属区域和正数容纳人数必须符合长度限制")
	}
	updated, err := s.repository.UpdateTable(ctx, model.DiningTable{ID: tableID, TenantID: actor.TenantID, StoreID: storeID, AreaID: in.AreaID, Code: in.Code, Name: in.Name, Capacity: in.Capacity, SortOrder: in.SortOrder, UpdatedAt: s.now()}, actor.PlatformAdminID)
	if err != nil {
		return nil, preserveCode(err, "更新餐桌")
	}
	if updated == nil {
		return nil, fail(consts.CodeNotFound, "未找到餐桌")
	}
	updated.FloorStatus = deriveFloorStatus(*updated)
	return updated, nil
}

// SetTableStatus 校验管理权限后启用或停用桌台；桌台仍开台或所属区域已停用时拒绝。
func (s *Service) SetTableStatus(ctx context.Context, actor Actor, storeID, tableID string, status uint8) (*model.DiningTable, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionManage); err != nil {
		return nil, err
	}
	tableID = strings.TrimSpace(tableID)
	if tableID == "" || utf8.RuneCountInString(tableID) > 26 || !validDiningStatus(status) {
		return nil, fail(consts.CodeInvalidRequest, "必须提供有效的桌台和状态")
	}
	updated, err := s.repository.SetTableStatus(ctx, actor.TenantID, storeID, tableID, status, s.now(), actor.PlatformAdminID)
	if err != nil {
		return nil, preserveCode(err, "更新餐桌状态")
	}
	if updated == nil {
		return nil, fail(consts.CodeNotFound, "未找到餐桌")
	}
	updated.FloorStatus = deriveFloorStatus(*updated)
	return updated, nil
}

// OpenSession 校验开台权限后为桌台开启就餐会话；未传服务方式时默认为堂食。
func (s *Service) OpenSession(ctx context.Context, actor Actor, storeID, tableID string, in OpenSessionInput) (*model.DiningSession, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionSessionOpen); err != nil {
		return nil, err
	}
	in.ServiceMode = strings.TrimSpace(in.ServiceMode)
	if in.ServiceMode == "" {
		in.ServiceMode = model.DiningServiceDineIn
	}
	if strings.TrimSpace(tableID) == "" || utf8.RuneCountInString(tableID) > 26 || in.GuestCount == 0 || in.GuestCount > 65535 || utf8.RuneCountInString(in.Note) > 500 || (in.ServiceMode != model.DiningServiceDineIn && in.ServiceMode != model.DiningServiceTakeaway) {
		return nil, fail(consts.CodeInvalidRequest, "必须提供 tableId、正数 guestCount、堂食或打包模式，以及有效备注")
	}
	v := model.DiningSession{ID: s.newID(), TenantID: actor.TenantID, StoreID: storeID, TableID: tableID, GuestCount: in.GuestCount, ServiceMode: in.ServiceMode, Status: model.DiningSessionOpen, OpenedBy: actor.UserID, PlatformOpenedBy: actor.PlatformAdminID, OpenedAt: s.now(), Note: in.Note}
	if err := s.repository.OpenSession(ctx, v); err != nil {
		return nil, preserveCode(err, "开启就餐会话")
	}
	s.publishFloorChanged(actor.TenantID, storeID)
	return &v, nil
}

// CloseSession 校验关台权限后关闭指定就餐会话，会话不存在时返回未找到。
func (s *Service) CloseSession(ctx context.Context, actor Actor, storeID, sessionID string) (*model.DiningSession, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionSessionClose); err != nil {
		return nil, err
	}
	if strings.TrimSpace(sessionID) == "" || utf8.RuneCountInString(sessionID) > 26 {
		return nil, fail(consts.CodeInvalidRequest, "必须提供有效的 sessionId")
	}
	v, err := s.repository.CloseSession(ctx, actor.TenantID, storeID, sessionID, actor.UserID, actor.PlatformAdminID, s.now())
	if err != nil {
		return nil, preserveCode(err, "关闭就餐会话")
	}
	if v == nil {
		return nil, fail(consts.CodeNotFound)
	}
	s.publishFloorChanged(actor.TenantID, storeID)
	return v, nil
}

// TransferSession 校验开台权限后把会话整体转到目标空闲桌台；订单挂在会话上，随会话一起走。
func (s *Service) TransferSession(ctx context.Context, actor Actor, storeID, sessionID string, in TransferSessionInput) (*model.DiningSession, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionSessionOpen); err != nil {
		return nil, err
	}
	if strings.TrimSpace(sessionID) == "" || utf8.RuneCountInString(sessionID) > 26 || strings.TrimSpace(in.TargetTableID) == "" || utf8.RuneCountInString(in.TargetTableID) > 26 {
		return nil, fail(consts.CodeInvalidRequest, "必须提供有效的 sessionId 与 targetTableId")
	}
	v, err := s.repository.TransferSession(ctx, actor.TenantID, storeID, sessionID, in.TargetTableID, actor.PlatformAdminID, s.now())
	if err != nil {
		return nil, preserveCode(err, "转台")
	}
	if v == nil {
		return nil, fail(consts.CodeNotFound)
	}
	s.publishFloorChanged(actor.TenantID, storeID)
	return v, nil
}

// MergeSession 校验关台权限后把源会话的未结束订单合并到目标桌台会话，并关闭源会话释放源桌台。
func (s *Service) MergeSession(ctx context.Context, actor Actor, storeID, sessionID string, in MergeSessionInput) (*model.DiningSession, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionSessionClose); err != nil {
		return nil, err
	}
	if strings.TrimSpace(sessionID) == "" || utf8.RuneCountInString(sessionID) > 26 || strings.TrimSpace(in.TargetTableID) == "" || utf8.RuneCountInString(in.TargetTableID) > 26 {
		return nil, fail(consts.CodeInvalidRequest, "必须提供有效的 sessionId 与 targetTableId")
	}
	v, err := s.repository.MergeSession(ctx, actor.TenantID, storeID, sessionID, in.TargetTableID, actor.UserID, actor.PlatformAdminID, s.now())
	if err != nil {
		return nil, preserveCode(err, "并台")
	}
	if v == nil {
		return nil, fail(consts.CodeNotFound)
	}
	s.publishFloorChanged(actor.TenantID, storeID)
	return v, nil
}

// authorize 校验请求门店与当前选择一致；平台管理员直接通过，租户用户必须具备对应权限。
func (s *Service) authorize(ctx context.Context, actor Actor, storeID, permission string) error {
	if actor.TenantID == "" || actor.StoreID == "" || storeID == "" || actor.StoreID != storeID {
		return fail(consts.CodeForbidden, "当前选择的门店与请求门店不一致")
	}
	isTenantUser := actor.UserID != "" && actor.PlatformAdminID == ""
	isPlatformAdmin := actor.UserID == "" && len(actor.PlatformAdminID) == 26
	if !isTenantUser && !isPlatformAdmin {
		return fail(consts.CodeForbidden)
	}
	if isPlatformAdmin {
		return nil
	}
	a, err := s.authorization.GetAuthorization(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return preserveCode(err, "加载最新授权信息")
	}
	storeOK, permissionOK := false, false
	for _, st := range a.Stores {
		if st.StoreID == storeID {
			storeOK = true
			break
		}
	}
	for _, p := range a.Permissions {
		if p == permission {
			permissionOK = true
			break
		}
	}
	if !storeOK || !permissionOK {
		return fail(consts.CodeForbidden)
	}
	return nil
}

type tableKindSpec struct {
	areaCode string
	areaName string
	areaSort int
	sortBase int
	pattern  *regexp.Regexp
	format   string
}

var tableKindByCode = map[string]tableKindSpec{
	"hall": {areaCode: "hall", areaName: "大厅", areaSort: 1, sortBase: 1000, pattern: regexp.MustCompile(`^大厅-(\d+)$`), format: "大厅-%d"},
	"room": {areaCode: "room", areaName: "包厢", areaSort: 2, sortBase: 2000, pattern: regexp.MustCompile(`^包厢(\d+)$`), format: "包厢%d"},
	"pack": {areaCode: "pack", areaName: "打包", areaSort: 3, sortBase: 3000, pattern: regexp.MustCompile(`^打包-(\d+)$`), format: "打包-%d"},
}

// nextKindLabel 按已占用编号生成下一张大厅/包厢/打包桌的名称和排序值，超出上限时返回冲突。
func nextKindLabel(kind string, taken []string) (string, int, error) {
	spec, ok := tableKindByCode[kind]
	if !ok {
		return "", 0, fail(consts.CodeInvalidRequest, "请选择大厅、包厢或打包")
	}
	maxNumber := 0
	for _, item := range taken {
		match := spec.pattern.FindStringSubmatch(strings.TrimSpace(item))
		if len(match) != 2 {
			continue
		}
		number, err := strconv.Atoi(match[1])
		if err == nil && number > maxNumber {
			maxNumber = number
		}
	}
	next := maxNumber + 1
	if next > 9999 {
		return "", 0, fail(consts.CodeConflict, "该类型桌台数量已达上限")
	}
	label := fmt.Sprintf(spec.format, next)
	return label, spec.sortBase + next, nil
}

// newTableQRToken 生成 16 字节随机数并编码为十六进制桌码。
func newTableQRToken() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

// validDiningStatus 判断状态是否为启用或停用。
func validDiningStatus(status uint8) bool {
	return status == model.DiningStatusActive || status == model.DiningStatusDisabled
}

// deriveFloorStatus 根据桌台和区域启用状态，以及未完成订单，推导楼面状态：空闲、已开台、用餐中、待结账、已结账或停用。
// 已结账优先于用餐进度：会话有未结束订单且已全部付清时记为已结账。
func deriveFloorStatus(table model.DiningTable) string {
	if table.Status != model.DiningStatusActive || table.AreaStatus == model.DiningStatusDisabled {
		return model.DiningFloorDisabled
	}
	if !table.Occupied || table.OpenSession == nil {
		return model.DiningFloorIdle
	}
	if table.OpenSession.OrderTotal > 0 && table.OpenSession.PaidAmount >= table.OpenSession.OrderTotal {
		return model.DiningFloorPaid
	}
	if table.OpenSession.CookingOrderCount > 0 {
		return model.DiningFloorDining
	}
	if table.OpenSession.ReadyOrderCount > 0 {
		return model.DiningFloorCheckout
	}
	return model.DiningFloorOpened
}

// preserveCode 包装错误时保留已有业务错误码，其余视为内部错误。
func preserveCode(err error, message string) error {
	if err == nil {
		return nil
	}
	code := gerror.Code(err)
	switch code.Code() {
	case consts.CodeInvalidRequest.Code(), consts.CodeUnauthenticated.Code(), consts.CodeForbidden.Code(), consts.CodeNotFound.Code(), consts.CodeConflict.Code():
		return gerror.WrapCode(code, err, message)
	}
	return gerror.WrapCode(consts.CodeInternal, err, message)
}
