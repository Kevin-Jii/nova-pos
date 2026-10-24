package order

import (
	"context"
	"encoding/json"
	"strconv"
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
	publication *model.MenuPublication
	commands    []model.OrderCreateCommand
}

func (f *fakeRepo) LoadPublication(context.Context, string, string, string) (*model.MenuPublication, error) {
	return f.publication, nil
}
func (f *fakeRepo) CreateOrder(_ context.Context, command model.OrderCreateCommand) (model.OrderCreateResult, error) {
	f.commands = append(f.commands, command)
	return model.OrderCreateResult{Order: command.Order}, nil
}
func (f *fakeRepo) SetOrderHeld(_ context.Context, command model.OrderHeldCommand) (model.OrderHeldResult, error) {
	return model.OrderHeldResult{OrderID: command.OrderID, Held: command.Held}, nil
}
func (f *fakeRepo) TransitionOrder(_ context.Context, command model.OrderTransitionCommand) (model.OrderTransitionResult, error) {
	return model.OrderTransitionResult{OrderID: command.OrderID, FromStatus: model.OrderStatusDraft, ToStatus: command.ToStatus}, nil
}
func (f *fakeRepo) LoadOrderModificationContext(context.Context, string, string, string) (*model.OrderModificationContext, error) {
	return &model.OrderModificationContext{OrderID: "order-1", MenuPublicationID: "publication-1", Status: model.OrderStatusDraft}, nil
}
func (f *fakeRepo) AddOrderItems(_ context.Context, command model.OrderAddItemsCommand) (model.OrderAddItemsResult, error) {
	return model.OrderAddItemsResult{OrderID: command.OrderID, BatchNo: 2, AddedItems: command.Items}, nil
}
func (f *fakeRepo) ReturnOrderItem(_ context.Context, command model.OrderReturnItemCommand) (model.OrderReturnItemResult, error) {
	return model.OrderReturnItemResult{OrderID: command.OrderID, OrderItemID: command.OrderItemID, Quantity: command.Quantity, ReturnAmount: 100}, nil
}

func testSnapshot(t *testing.T) *model.MenuPublication {
	t.Helper()
	snapshot := model.MenuSnapshot{SchemaVersion: 2, StoreID: "store-1", Version: 1, Categories: []model.DraftMenuCategory{{Products: []model.DraftMenuProduct{{
		ID: "product-1", Code: "burger", Name: "Burger", ProductType: "combo",
		SKUs:           []model.DraftMenuSKU{{ID: "sku-1", Code: "large", Name: "Large", FinalPriceAmount: 1000, Available: true, SpecValueIDs: []string{"value-1"}}},
		SpecGroups:     []model.DraftMenuSpecGroup{{ID: "spec-1", Code: "size", Name: "Size", Values: []model.DraftMenuSpecValue{{ID: "value-1", Code: "large", Name: "Large"}}}},
		ModifierGroups: []model.DraftMenuModifierGroup{{ID: "mg-1", Code: "sauce", Name: "Sauce", MinSelect: 1, MaxSelect: 2, AllowRepeat: true, Modifiers: []model.DraftMenuModifier{{ID: "mod-1", Code: "hot", Name: "Hot", PriceAmount: 50}}}},
		Combo:          &model.DraftMenuCombo{ID: "combo-1", Groups: []model.DraftMenuComboGroup{{ID: "cg-1", Name: "Drink", MinSelect: 1, MaxSelect: 1, Options: []model.DraftMenuComboOption{{ID: "opt-1", SKUID: "drink-1", Code: "cola", Name: "Cola", ProductCode: "drink", ProductName: "Drink", Available: true, PriceDeltaAmount: 100}}}}},
	}}}}}
	encoded, err := jsonMarshal(snapshot)
	if err != nil {
		t.Fatal(err)
	}
	return &model.MenuPublication{ID: "publication-1", TenantID: "tenant-1", StoreID: "store-1", Snapshot: encoded}
}

// Kept behind a tiny helper so fixtures read as domain data rather than JSON mechanics.
func jsonMarshal(v any) ([]byte, error) { return json.Marshal(v) }

func newTestService(t *testing.T) (*Service, *fakeAuth, *fakeRepo) {
	t.Helper()
	auth := &fakeAuth{result: identity.Authorization{Permissions: []string{PermissionCreate}, Stores: []model.StoreScope{{StoreID: "store-1"}}}}
	repo := &fakeRepo{publication: testSnapshot(t)}
	service, err := NewService(repo, auth)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	service.newID = func() string { n++; return "id-" + strconv.Itoa(n) }
	service.now = func() time.Time { return time.Unix(123, 0) }
	return service, auth, repo
}

func validInput() CreateOrderInput {
	return CreateOrderInput{OrderType: model.OrderTypeDineIn, SessionID: "session-1", PublicationID: "publication-1", GuestCount: 2, Note: " kitchen ", Items: []CreateOrderItemInput{{SKUID: "sku-1", Quantity: 2, Note: "line", Modifiers: []ModifierSelectionInput{{GroupID: "mg-1", ModifierID: "mod-1", Quantity: 2}}, Combo: []ComboSelectionInput{{GroupID: "cg-1", OptionID: "opt-1", Quantity: 1}}}}}
}
func testActor() Actor { return Actor{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"} }

func TestReturnOrderItemRequiresPermissionAndValidReason(t *testing.T) {
	service, auth, _ := newTestService(t)
	auth.result.Permissions = []string{PermissionReturn}
	result, err := service.ReturnOrderItem(context.Background(), testActor(), "store-1", "order-1", "item-1", 1, "wrong dish", "return-1")
	if err != nil || result.Quantity != 1 || result.ReturnAmount != 100 {
		t.Fatalf("return item: %#v %v", result, err)
	}
	if _, err = service.ReturnOrderItem(context.Background(), testActor(), "store-1", "order-1", "item-1", 1, " ", "return-2"); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("empty reason: %v", err)
	}
	auth.result.Permissions = []string{PermissionModify}
	if _, err = service.ReturnOrderItem(context.Background(), testActor(), "store-1", "order-1", "item-1", 1, "wrong dish", "return-3"); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("missing return permission: %v", err)
	}
}

func TestAddOrderItemsPricesFromOriginalPublicationAndRequiresModify(t *testing.T) {
	service, auth, _ := newTestService(t)
	auth.result.Permissions = []string{PermissionModify}
	result, err := service.AddOrderItems(context.Background(), testActor(), "store-1", "order-1", "add-1", validInput().Items)
	if err != nil || result.BatchNo != 2 || len(result.AddedItems) != 1 || result.AddedItems[0].TotalAmount != 2400 {
		t.Fatalf("add items: %#v %v", result, err)
	}
	auth.result.Permissions = []string{PermissionCreate}
	if _, err = service.AddOrderItems(context.Background(), testActor(), "store-1", "order-1", "add-2", validInput().Items); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("missing modify: %v", err)
	}
}

func TestTransitionOrderSelectsPermissionAndRejectsInvalidTarget(t *testing.T) {
	service, auth, _ := newTestService(t)
	cases := []struct {
		status, permission string
	}{
		{model.OrderStatusConfirmed, PermissionConfirm},
		{model.OrderStatusPreparing, PermissionConfirm},
		{model.OrderStatusReady, PermissionConfirm},
		{model.OrderStatusCompleted, PermissionComplete},
		{model.OrderStatusCanceled, PermissionCancel},
	}
	for _, tc := range cases {
		t.Run(tc.status, func(t *testing.T) {
			auth.result.Permissions = []string{tc.permission}
			result, err := service.TransitionOrder(context.Background(), testActor(), "store-1", "order-1", tc.status)
			if err != nil || result.ToStatus != tc.status {
				t.Fatalf("transition %#v %v", result, err)
			}
		})
	}
	auth.result.Permissions = []string{PermissionConfirm}
	if _, err := service.TransitionOrder(context.Background(), testActor(), "store-1", "order-1", model.OrderStatusCompleted); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("wrong permission: %v", err)
	}
	if _, err := service.TransitionOrder(context.Background(), testActor(), "store-1", "order-1", "draft"); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("invalid target: %v", err)
	}
}

func TestSetOrderHeldRequiresModifyPermissionAndSelectedStore(t *testing.T) {
	service, auth, _ := newTestService(t)
	auth.result.Permissions = []string{PermissionModify}
	result, err := service.SetOrderHeld(context.Background(), testActor(), "store-1", "order-1", true)
	if err != nil || result.OrderID != "order-1" || !result.Held {
		t.Fatalf("set held: %#v %v", result, err)
	}
	if _, err = service.SetOrderHeld(context.Background(), testActor(), "store-other", "order-1", false); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("store mismatch: %v", err)
	}
	auth.result.Permissions = []string{PermissionCreate}
	if _, err = service.SetOrderHeld(context.Background(), testActor(), "store-1", "order-1", false); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("missing modify permission: %v", err)
	}
}

func TestCreateOrderPricesAndSnapshotsFromPublication(t *testing.T) {
	service, _, repo := newTestService(t)
	result, err := service.CreateOrder(context.Background(), testActor(), "store-1", "request-1", validInput())
	if err != nil {
		t.Fatal(err)
	}
	item := result.Order.Items[0]
	// Per ordered unit: 1000 + 2*50 + 100; line quantity is two.
	if item.UnitPriceAmount != 1000 || item.ModifierAmount != 200 || item.ComboDeltaAmount != 200 || item.TotalAmount != 2400 || result.Order.SubtotalAmount != 2400 || result.Order.TotalAmount != 2400 {
		t.Fatalf("unexpected prices: %#v / %#v", item, result.Order)
	}
	if len(item.SpecSnapshot) != 1 || item.SpecSnapshot[0].ValueID != "value-1" || item.DiscountAmount != 0 || result.Order.DiscountAmount != 0 {
		t.Fatalf("unexpected immutable snapshot: %#v", item)
	}
	if len(repo.commands) != 1 || len(repo.commands[0].RequestSHA256) != 64 || repo.commands[0].RequestID != "request-1" {
		t.Fatalf("bad repository command: %#v", repo.commands)
	}
}

func TestCreateOrderRejectsIllegalSelections(t *testing.T) {
	service, _, repo := newTestService(t)
	cases := []struct {
		name   string
		mutate func(*CreateOrderInput)
	}{
		{"unknown modifier", func(in *CreateOrderInput) { in.Items[0].Modifiers[0].ModifierID = "bad" }},
		{"modifier over max", func(in *CreateOrderInput) { in.Items[0].Modifiers[0].Quantity = 3 }},
		{"unknown combo option", func(in *CreateOrderInput) { in.Items[0].Combo[0].OptionID = "bad" }},
		{"unavailable combo option", func(in *CreateOrderInput) {
			var snapshot model.MenuSnapshot
			_ = json.Unmarshal(repo.publication.Snapshot, &snapshot)
			snapshot.Categories[0].Products[0].Combo.Groups[0].Options[0].Available = false
			repo.publication.Snapshot, _ = json.Marshal(snapshot)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := validInput()
			tc.mutate(&in)
			_, err := service.CreateOrder(context.Background(), testActor(), "store-1", "request-1", in)
			if gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
				t.Fatalf("error=%v", err)
			}
			repo.publication = testSnapshot(t)
		})
	}
}

func TestCreateOrderAuthorizationIsFreshAndSelectedStoreBound(t *testing.T) {
	service, auth, repo := newTestService(t)
	if _, err := service.CreateOrder(context.Background(), Actor{TenantID: "tenant-1", UserID: "user-1"}, "store-1", "r1", validInput()); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("missing selected store: %v", err)
	}
	if _, err := service.CreateOrder(context.Background(), testActor(), "store-2", "r2", validInput()); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("cross-store: %v", err)
	}
	if len(repo.commands) != 0 || auth.calls != 0 {
		t.Fatalf("store mismatch must fail before authorization/repository")
	}
	if _, err := service.CreateOrder(context.Background(), testActor(), "store-1", "r3", validInput()); err != nil {
		t.Fatal(err)
	}
	auth.result.Permissions = nil
	if _, err := service.CreateOrder(context.Background(), testActor(), "store-1", "r4", validInput()); gerror.Code(err).Code() != consts.CodeForbidden.Code() {
		t.Fatalf("revoked permission: %v", err)
	}
	if auth.calls != 2 {
		t.Fatalf("fresh authorization calls=%d", auth.calls)
	}
}

func TestCreateOrderNormalizesHashAndUsesRuneLimits(t *testing.T) {
	service, _, repo := newTestService(t)
	in := validInput()
	in.Items[0].Modifiers = []ModifierSelectionInput{{GroupID: "mg-1", ModifierID: "mod-1", Quantity: 1}}
	in.Items[0].Combo = []ComboSelectionInput{{GroupID: "cg-1", OptionID: "opt-1", Quantity: 1}}
	if _, err := service.CreateOrder(context.Background(), testActor(), "store-1", "r1", in); err != nil {
		t.Fatal(err)
	}
	first := repo.commands[0].RequestSHA256
	in.Items[0].SKUID = " sku-1 "
	in.PublicationID = " publication-1 "
	in.Items[0].Modifiers[0].GroupID = " mg-1 "
	if _, err := service.CreateOrder(context.Background(), testActor(), "store-1", "r2", in); err != nil {
		t.Fatal(err)
	}
	if repo.commands[1].RequestSHA256 != first {
		t.Fatalf("normalized equivalent requests hash differently")
	}
	in = validInput()
	in.Note = strings.Repeat("中", 1001)
	if _, err := service.CreateOrder(context.Background(), testActor(), "store-1", "r3", in); gerror.Code(err).Code() != consts.CodeInvalidRequest.Code() {
		t.Fatalf("note rune limit: %v", err)
	}
}
