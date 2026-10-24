package dining

import (
	"context"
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

type Actor struct{ TenantID, UserID, StoreID string }
type CreateAreaInput struct {
	Code, Name string
	SortOrder  int
}
type CreateTableInput struct {
	AreaID, Code, Name string
	Capacity           uint
	SortOrder          int
}
type OpenSessionInput struct {
	GuestCount uint
	Note       string
}

// Port is the dining application-service boundary used by HTTP adapters.
type Port interface {
	ListAreas(context.Context, Actor, string) ([]model.DiningArea, error)
	CreateArea(context.Context, Actor, string, CreateAreaInput) (*model.DiningArea, error)
	ListTables(context.Context, Actor, string, string) ([]model.DiningTable, error)
	CreateTable(context.Context, Actor, string, CreateTableInput) (*model.DiningTable, error)
	OpenSession(context.Context, Actor, string, string, OpenSessionInput) (*model.DiningSession, error)
	CloseSession(context.Context, Actor, string, string) (*model.DiningSession, error)
}

type AuthorizationProvider interface {
	GetAuthorization(context.Context, string, string) (identity.Authorization, error)
}
type Repository interface {
	ListAreas(context.Context, string, string) ([]model.DiningArea, error)
	CreateArea(context.Context, model.DiningArea) error
	ListTables(context.Context, string, string, string) ([]model.DiningTable, error)
	CreateTable(context.Context, model.DiningTable) error
	OpenSession(context.Context, model.DiningSession) error
	CloseSession(context.Context, string, string, string, string, time.Time) (*model.DiningSession, error)
}

type Service struct {
	repository    Repository
	authorization AuthorizationProvider
	now           func() time.Time
	newID         func() string
}

var _ Port = (*Service)(nil)

func NewService(repository Repository, authorization AuthorizationProvider) (*Service, error) {
	if repository == nil || authorization == nil {
		return nil, gerror.New("dining repository and authorization provider are required")
	}
	return &Service{repository: repository, authorization: authorization, now: time.Now, newID: func() string { return ulid.Make().String() }}, nil
}

func (s *Service) ListAreas(ctx context.Context, actor Actor, storeID string) ([]model.DiningArea, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	values, err := s.repository.ListAreas(ctx, actor.TenantID, storeID)
	if err != nil {
		return nil, preserveCode(err, "list dining areas")
	}
	if values == nil {
		values = make([]model.DiningArea, 0)
	}
	return values, nil
}
func (s *Service) CreateArea(ctx context.Context, actor Actor, storeID string, in CreateAreaInput) (*model.DiningArea, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionManage); err != nil {
		return nil, err
	}
	in.Code, in.Name = strings.TrimSpace(in.Code), strings.TrimSpace(in.Name)
	if in.Code == "" || in.Name == "" || utf8.RuneCountInString(in.Code) > 64 || utf8.RuneCountInString(in.Name) > 128 {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "area code and name are required and must fit their length limits")
	}
	now := s.now()
	v := model.DiningArea{ID: s.newID(), TenantID: actor.TenantID, StoreID: storeID, Code: in.Code, Name: in.Name, SortOrder: in.SortOrder, Status: model.DiningStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := s.repository.CreateArea(ctx, v); err != nil {
		return nil, preserveCode(err, "create dining area")
	}
	return &v, nil
}
func (s *Service) ListTables(ctx context.Context, actor Actor, storeID, areaID string) ([]model.DiningTable, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionRead); err != nil {
		return nil, err
	}
	if utf8.RuneCountInString(areaID) > 26 {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "areaId exceeds its length limit")
	}
	values, err := s.repository.ListTables(ctx, actor.TenantID, storeID, areaID)
	if err != nil {
		return nil, preserveCode(err, "list dining tables")
	}
	if values == nil {
		values = make([]model.DiningTable, 0)
	}
	return values, nil
}
func (s *Service) CreateTable(ctx context.Context, actor Actor, storeID string, in CreateTableInput) (*model.DiningTable, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionManage); err != nil {
		return nil, err
	}
	in.AreaID, in.Code, in.Name = strings.TrimSpace(in.AreaID), strings.TrimSpace(in.Code), strings.TrimSpace(in.Name)
	if in.AreaID == "" || utf8.RuneCountInString(in.AreaID) > 26 || in.Code == "" || utf8.RuneCountInString(in.Code) > 64 || in.Name == "" || utf8.RuneCountInString(in.Name) > 128 || in.Capacity == 0 || in.Capacity > 65535 {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "areaId, code, name and positive capacity must fit their length limits")
	}
	now := s.now()
	v := model.DiningTable{ID: s.newID(), TenantID: actor.TenantID, StoreID: storeID, AreaID: in.AreaID, Code: in.Code, Name: in.Name, Capacity: in.Capacity, SortOrder: in.SortOrder, Status: model.DiningStatusActive, CreatedAt: now, UpdatedAt: now}
	if err := s.repository.CreateTable(ctx, v); err != nil {
		return nil, preserveCode(err, "create dining table")
	}
	return &v, nil
}
func (s *Service) OpenSession(ctx context.Context, actor Actor, storeID, tableID string, in OpenSessionInput) (*model.DiningSession, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionSessionOpen); err != nil {
		return nil, err
	}
	if strings.TrimSpace(tableID) == "" || utf8.RuneCountInString(tableID) > 26 || in.GuestCount == 0 || in.GuestCount > 65535 || utf8.RuneCountInString(in.Note) > 500 {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "tableId, positive guestCount and valid note are required")
	}
	v := model.DiningSession{ID: s.newID(), TenantID: actor.TenantID, StoreID: storeID, TableID: tableID, GuestCount: in.GuestCount, Status: model.DiningSessionOpen, OpenedBy: actor.UserID, OpenedAt: s.now(), Note: in.Note}
	if err := s.repository.OpenSession(ctx, v); err != nil {
		return nil, preserveCode(err, "open dining session")
	}
	return &v, nil
}
func (s *Service) CloseSession(ctx context.Context, actor Actor, storeID, sessionID string) (*model.DiningSession, error) {
	if err := s.authorize(ctx, actor, storeID, PermissionSessionClose); err != nil {
		return nil, err
	}
	if strings.TrimSpace(sessionID) == "" || utf8.RuneCountInString(sessionID) > 26 {
		return nil, gerror.NewCode(consts.CodeInvalidRequest, "a valid sessionId is required")
	}
	v, err := s.repository.CloseSession(ctx, actor.TenantID, storeID, sessionID, actor.UserID, s.now())
	if err != nil {
		return nil, preserveCode(err, "close dining session")
	}
	if v == nil {
		return nil, gerror.NewCode(consts.CodeNotFound)
	}
	return v, nil
}
func (s *Service) authorize(ctx context.Context, actor Actor, storeID, permission string) error {
	if actor.TenantID == "" || actor.UserID == "" {
		return gerror.NewCode(consts.CodeUnauthenticated)
	}
	if actor.StoreID == "" || storeID == "" || actor.StoreID != storeID {
		return gerror.NewCode(consts.CodeForbidden, "selected store does not match request store")
	}
	a, err := s.authorization.GetAuthorization(ctx, actor.TenantID, actor.UserID)
	if err != nil {
		return preserveCode(err, "load fresh authorization")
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
		return gerror.NewCode(consts.CodeForbidden)
	}
	return nil
}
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
