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
type OpenSessionInput struct {
	GuestCount  uint
	ServiceMode string
	Note        string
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
	// OpenSession 校验开台权限后为桌台开启就餐会话；未传服务方式时默认为堂食。
	OpenSession(context.Context, Actor, string, string, OpenSessionInput) (*model.DiningSession, error)
	// CloseSession 校验关台权限后关闭指定就餐会话，会话不存在时返回未找到。
	CloseSession(context.Context, Actor, string, string) (*model.DiningSession, error)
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
	// CreateKindTable 在事务中确保类型区域存在，按已占用编号生成下一张该类型桌台并写入。
	CreateKindTable(context.Context, model.DiningTable, string, string) (model.DiningTable, error)
	// OpenSession 校验开台权限后为桌台开启就餐会话；未传服务方式时默认为堂食。
	OpenSession(context.Context, model.DiningSession) error
	// CloseSession 校验关台权限后关闭指定就餐会话，会话不存在时返回未找到。
	CloseSession(context.Context, string, string, string, string, string, time.Time) (*model.DiningSession, error)
}

type Service struct {
	repository    Repository
	authorization AuthorizationProvider
	now           func() time.Time
	newID         func() string
}

var _ Port = (*Service)(nil)

// NewService 构造堂食服务，注入仓储与授权，并设置默认的当前时间和 ID 生成器。
func NewService(repository Repository, authorization AuthorizationProvider) (*Service, error) {
	if repository == nil || authorization == nil {
		return nil, gerror.New("餐台存储库和授权提供方不能为空")
	}
	return &Service{repository: repository, authorization: authorization, now: time.Now, newID: func() string { return ulid.Make().String() }}, nil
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
// deriveFloorStatus 根据桌台启用状态和未完成订单情况推导楼面状态：空闲、已开台、就餐中、待结账或停用。
func deriveFloorStatus(table model.DiningTable) string {
	if table.Status != model.DiningStatusActive {
		return model.DiningFloorDisabled
	}
	if !table.Occupied || table.OpenSession == nil {
		return model.DiningFloorIdle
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
