package identity

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"api-server/internal/consts"
	"api-server/internal/model"

	"github.com/gogf/gf/v2/errors/gerror"
)

type managementAuthorizationStub struct {
	authorization Authorization
	calls         int
}

func (s *managementAuthorizationStub) GetAuthorization(context.Context, string, string) (Authorization, error) {
	s.calls++
	return s.authorization, nil
}

type managementRepositoryStub struct {
	created        model.ManagedUser
	passwordHash   string
	roleIDs        []string
	storeIDs       []string
	createCalls    int
	setStatusCalls int
}

func (s *managementRepositoryStub) ListManagedUsers(context.Context, string, ListManagedUsersInput) (model.ManagedUserPage, error) {
	return model.ManagedUserPage{}, nil
}
func (s *managementRepositoryStub) GetManagedUser(context.Context, string, string) (*model.ManagedUser, error) {
	return nil, nil
}
func (s *managementRepositoryStub) CreateManagedUser(_ context.Context, _ string, _ string, user model.ManagedUser, hash string, roleIDs, storeIDs []string, _ string) (*model.ManagedUser, error) {
	s.createCalls++
	s.created = user
	s.passwordHash = hash
	s.roleIDs = roleIDs
	s.storeIDs = storeIDs
	return &user, nil
}
func (s *managementRepositoryStub) UpdateManagedUser(context.Context, string, string, string, string, string, string) (*model.ManagedUser, error) {
	return nil, nil
}
func (s *managementRepositoryStub) SetManagedUserStatus(context.Context, string, string, string, uint, string) (*model.ManagedUser, error) {
	s.setStatusCalls++
	return nil, nil
}
func (s *managementRepositoryStub) ResetManagedUserPassword(context.Context, string, string, string, string, string) error {
	return nil
}
func (s *managementRepositoryStub) ReplaceManagedUserRoles(context.Context, string, string, string, []string, string) (*model.ManagedUser, error) {
	return nil, nil
}
func (s *managementRepositoryStub) ReplaceManagedUserStores(context.Context, string, string, string, []string, string) (*model.ManagedUser, error) {
	return nil, nil
}
func (s *managementRepositoryStub) ListManagedRoles(context.Context, string) ([]model.ManagedRole, error) {
	return nil, nil
}
func (s *managementRepositoryStub) ListManagedStores(context.Context, string) ([]model.ManagedStore, error) {
	return nil, nil
}

func TestUserManagementRequiresTenantScopeAndFreshPermission(t *testing.T) {
	repository := &managementRepositoryStub{}
	service, err := NewUserManagementService(repository, &managementAuthorizationStub{authorization: Authorization{DataScope: DataScopeAssignedStores, Permissions: []string{PermissionUserRead}}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.ListUsers(context.Background(), ManagementActor{TenantID: "tenant", UserID: "actor"}, ListManagedUsersInput{})
	if gerror.Code(err) != consts.CodeForbidden {
		t.Fatalf("code=%v, want forbidden", gerror.Code(err))
	}

	service, err = NewUserManagementService(repository, &managementAuthorizationStub{authorization: Authorization{DataScope: DataScopeTenant}})
	if err != nil {
		t.Fatal(err)
	}
	_, err = service.ListUsers(context.Background(), ManagementActor{TenantID: "tenant", UserID: "actor"}, ListManagedUsersInput{})
	if gerror.Code(err) != consts.CodeForbidden {
		t.Fatalf("code=%v, want forbidden", gerror.Code(err))
	}
}

func TestUserManagementRejectsSelfDisableBeforeRepository(t *testing.T) {
	repository := &managementRepositoryStub{}
	service, err := NewUserManagementService(repository, &managementAuthorizationStub{authorization: Authorization{DataScope: DataScopeTenant, Permissions: []string{PermissionUserDisable}}})
	if err != nil {
		t.Fatal(err)
	}
	id := "01J00000000000000000000000"
	_, err = service.SetStatus(context.Background(), ManagementActor{TenantID: "tenant", UserID: id}, id, 2, "request")
	if gerror.Code(err) != consts.CodeConflict {
		t.Fatalf("code=%v, want conflict", gerror.Code(err))
	}
	if repository.setStatusCalls != 0 {
		t.Fatal("repository called for forbidden self-disable")
	}
}

func TestUserManagementCreateRequiresConditionalAssignmentPermissions(t *testing.T) {
	validID := "01J00000000000000000000000"
	cases := []struct {
		name              string
		roleIDs, storeIDs []string
		permissions       []string
		wantAllowed       bool
	}{
		{name: "create only", permissions: []string{PermissionUserCreate}, wantAllowed: true},
		{name: "roles require role assignment", roleIDs: []string{validID}, permissions: []string{PermissionUserCreate}},
		{name: "roles allowed", roleIDs: []string{validID}, permissions: []string{PermissionUserCreate, PermissionUserRoleAssign}, wantAllowed: true},
		{name: "stores require store assignment", storeIDs: []string{validID}, permissions: []string{PermissionUserCreate}},
		{name: "stores allowed", storeIDs: []string{validID}, permissions: []string{PermissionUserCreate, PermissionUserStoreAssign}, wantAllowed: true},
		{name: "both require both", roleIDs: []string{validID}, storeIDs: []string{validID}, permissions: []string{PermissionUserCreate, PermissionUserRoleAssign}},
		{name: "both allowed", roleIDs: []string{validID}, storeIDs: []string{validID}, permissions: []string{PermissionUserCreate, PermissionUserRoleAssign, PermissionUserStoreAssign}, wantAllowed: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repository := &managementRepositoryStub{}
			authorization := &managementAuthorizationStub{authorization: Authorization{DataScope: DataScopeTenant, Permissions: tc.permissions}}
			service, err := NewUserManagementService(repository, authorization)
			if err != nil {
				t.Fatal(err)
			}
			service.newID = func() string { return validID }
			_, err = service.CreateUser(context.Background(), ManagementActor{TenantID: "tenant", UserID: "actor"}, CreateManagedUserInput{
				Username: "cashier", DisplayName: "Cashier", Password: "strong-password", RequestID: "request",
				RoleIDs: tc.roleIDs, StoreIDs: tc.storeIDs,
			})
			if (err == nil) != tc.wantAllowed {
				t.Fatalf("err=%v allowed=%v", err, tc.wantAllowed)
			}
			if authorization.calls != 1 {
				t.Fatalf("authorization snapshots=%d, want one", authorization.calls)
			}
			if (repository.createCalls == 1) != tc.wantAllowed {
				t.Fatalf("repository create calls=%d", repository.createCalls)
			}
			if tc.wantAllowed && (len(repository.roleIDs) != len(dedupe(tc.roleIDs)) || len(repository.storeIDs) != len(dedupe(tc.storeIDs))) {
				t.Fatalf("assignments not passed through: roles=%v stores=%v", repository.roleIDs, repository.storeIDs)
			}
		})
	}
}

func TestManagedUserJSONNeverContainsCredentialFields(t *testing.T) {
	encoded, err := json.Marshal(model.ManagedUser{ID: "01J00000000000000000000000", Username: "cashier", DisplayName: "Cashier"})
	if err != nil {
		t.Fatal(err)
	}
	text := string(encoded)
	for _, forbidden := range []string{"password", "tokenVersion", "passwordHash"} {
		if strings.Contains(strings.ToLower(text), strings.ToLower(forbidden)) {
			t.Fatalf("credential field %q leaked: %s", forbidden, text)
		}
	}
}

func TestUserManagementCreateHashesPasswordAndNormalizesPhone(t *testing.T) {
	repository := &managementRepositoryStub{}
	service, err := NewUserManagementService(repository, &managementAuthorizationStub{authorization: Authorization{DataScope: DataScopeTenant, Permissions: []string{PermissionUserCreate}}})
	if err != nil {
		t.Fatal(err)
	}
	service.newID = func() string { return "01J00000000000000000000000" }
	password := "strong-password"
	_, err = service.CreateUser(context.Background(), ManagementActor{TenantID: "tenant", UserID: "actor"}, CreateManagedUserInput{Username: "cashier.one", DisplayName: " Cashier One ", Phone: "  ", Password: password, RequestID: "request"})
	if err != nil {
		t.Fatal(err)
	}
	if repository.created.Phone != "" {
		t.Fatalf("phone=%q, want empty for SQL NULL mapping", repository.created.Phone)
	}
	if repository.passwordHash == password || repository.passwordHash == "" {
		t.Fatal("plaintext password reached repository")
	}
	if !VerifyPassword(repository.passwordHash, password) {
		t.Fatal("password hash did not verify")
	}
}
