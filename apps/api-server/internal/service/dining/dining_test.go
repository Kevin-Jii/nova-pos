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

func (f *fakeAuth) GetAuthorization(context.Context, string, string) (identity.Authorization, error) {
	f.calls++
	return f.result, nil
}

type fakeRepo struct {
	areas    []model.DiningArea
	tables   []model.DiningTable
	sessions map[string]model.DiningSession
}

func (f *fakeRepo) ListAreas(context.Context, string, string) ([]model.DiningArea, error) {
	return f.areas, nil
}
func (f *fakeRepo) CreateArea(_ context.Context, v model.DiningArea) error {
	f.areas = append(f.areas, v)
	return nil
}
func (f *fakeRepo) ListTables(context.Context, string, string, string) ([]model.DiningTable, error) {
	return f.tables, nil
}
func (f *fakeRepo) CreateTable(_ context.Context, v model.DiningTable) error {
	f.tables = append(f.tables, v)
	return nil
}
func (f *fakeRepo) OpenSession(_ context.Context, v model.DiningSession) error {
	for _, s := range f.sessions {
		if s.TableID == v.TableID && s.Status == model.DiningSessionOpen {
			return gerror.NewCode(consts.CodeConflict)
		}
	}
	f.sessions[v.ID] = v
	return nil
}
func (f *fakeRepo) CloseSession(_ context.Context, tenant, store, id, user string, at time.Time) (*model.DiningSession, error) {
	s, ok := f.sessions[id]
	if !ok || s.TenantID != tenant || s.StoreID != store {
		return nil, nil
	}
	if s.Status != "open" {
		return nil, gerror.NewCode(consts.CodeConflict)
	}
	s.Status = "closed"
	s.ClosedBy = user
	s.ClosedAt = &at
	f.sessions[id] = s
	return &s, nil
}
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
func actor() Actor { return Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"} }
func TestDiningInputFreshAuthorizationAndLifecycle(t *testing.T) {
	s, a, _ := newTestService(t)
	if _, e := s.CreateArea(context.Background(), actor(), "store-1", CreateAreaInput{}); gerror.Code(e).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("invalid area error=%v", e)
	}
	area, e := s.CreateArea(context.Background(), actor(), "store-1", CreateAreaInput{Code: "main", Name: "Main"})
	if e != nil {
		t.Fatal(e)
	}
	table, e := s.CreateTable(context.Background(), actor(), "store-1", CreateTableInput{AreaID: area.ID, Code: "T1", Name: "Table 1", Capacity: 4})
	if e != nil {
		t.Fatal(e)
	}
	session, e := s.OpenSession(context.Background(), actor(), "store-1", table.ID, OpenSessionInput{GuestCount: 2})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = s.OpenSession(context.Background(), actor(), "store-1", table.ID, OpenSessionInput{GuestCount: 2}); gerror.Code(e).Code() != consts.CodeConflict.Code() {
		t.Fatalf("duplicate open=%v", e)
	}
	closed, e := s.CloseSession(context.Background(), actor(), "store-1", session.ID)
	if e != nil || closed.ClosedBy != "user-1" {
		t.Fatalf("close=%#v %v", closed, e)
	}
	if _, e = s.OpenSession(context.Background(), actor(), "store-1", table.ID, OpenSessionInput{GuestCount: 1}); e != nil {
		t.Fatalf("reopen=%v", e)
	}
	if a.calls != 7 {
		t.Fatalf("fresh auth calls=%d", a.calls)
	}
}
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
		t.Fatalf("500 Unicode characters must be accepted: %v", err)
	}
	if _, err = s.OpenSession(context.Background(), actor(), "store-1", table.ID, OpenSessionInput{GuestCount: 65536}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("guestCount overflow=%v", err)
	}
	if _, err = s.CreateTable(context.Background(), actor(), "store-1", CreateTableInput{AreaID: area.ID, Code: "T2", Name: "Table", Capacity: 65536}); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("capacity overflow=%v", err)
	}
}

func TestDiningAuthorizationSelectedStoreAndRevocation(t *testing.T) {
	s, a, _ := newTestService(t)
	if _, e := s.ListAreas(context.Background(), Actor{TenantID: "tenant-1", UserID: "user-1"}, "store-1"); gerror.Code(e).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("missing selected store=%v", e)
	}
	if _, e := s.ListAreas(context.Background(), actor(), "store-2"); gerror.Code(e).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("cross store=%v", e)
	}
	a.result.Permissions = nil
	if _, e := s.ListAreas(context.Background(), actor(), "store-1"); gerror.Code(e).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("revoked permission=%v", e)
	}
}
