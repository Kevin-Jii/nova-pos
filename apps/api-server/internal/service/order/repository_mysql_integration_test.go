package order

import (
	"context"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"api-server/internal/consts"
	"api-server/internal/dao"
	"api-server/internal/model"
	"api-server/internal/model/do"
	"api-server/internal/service/identity"

	"github.com/gogf/gf/v2/database/gdb"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/os/gtime"
	"github.com/oklog/ulid/v2"
)

// TestMySQLOrderRepositoryIntegration 在测试库上验证订单仓储的创建、改单、退菜和状态迁移；未配置 DSN 时跳过。
func TestMySQLOrderRepositoryIntegration(t *testing.T) {
	dsn := os.Getenv("NOVA_POS_TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("NOVA_POS_TEST_DATABASE_DSN is not set")
	}
	gdb.SetConfigGroup("default", gdb.ConfigGroup{{Link: "mysql:" + dsn}})
	ctx := context.Background()
	if err := dao.Orders.DB().PingMaster(); err != nil {
		t.Fatal(err)
	}

	var (
		tenantID        = ulid.Make().String()
		foreignTenantID = ulid.Make().String()
		storeID         = ulid.Make().String()
		otherStoreID    = ulid.Make().String()
		foreignStoreID  = ulid.Make().String()
		userID          = ulid.Make().String()
		foreignUserID   = ulid.Make().String()
		categoryID      = ulid.Make().String()
		productID       = ulid.Make().String()
		skuID           = ulid.Make().String()
		publicationID   = ulid.Make().String()
		areaID          = ulid.Make().String()
		tableID         = ulid.Make().String()
		openSessionID   = ulid.Make().String()
		closedSessionID = ulid.Make().String()
	)
	tenantIDs := []string{tenantID, foreignTenantID}
	t.Cleanup(func() {
		_, _ = dao.IdempotencyRequests.Ctx(ctx).WhereIn(dao.IdempotencyRequests.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.OrderEvents.Ctx(ctx).WhereIn(dao.OrderEvents.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.OrderItemReturns.Ctx(ctx).WhereIn(dao.OrderItemReturns.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.OrderItems.Ctx(ctx).WhereIn(dao.OrderItems.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.Orders.Ctx(ctx).WhereIn(dao.Orders.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.DiningSessions.Ctx(ctx).WhereIn(dao.DiningSessions.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.DiningTables.Ctx(ctx).WhereIn(dao.DiningTables.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.DiningAreas.Ctx(ctx).WhereIn(dao.DiningAreas.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.StoreMenuPublications.Ctx(ctx).WhereIn(dao.StoreMenuPublications.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.CatalogSkus.Ctx(ctx).WhereIn(dao.CatalogSkus.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.CatalogProducts.Ctx(ctx).WhereIn(dao.CatalogProducts.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.CatalogCategories.Ctx(ctx).WhereIn(dao.CatalogCategories.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.Users.Ctx(ctx).WhereIn(dao.Users.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.Stores.Ctx(ctx).WhereIn(dao.Stores.Columns().TenantId, tenantIDs).Delete()
		_, _ = dao.Tenants.Ctx(ctx).WhereIn(dao.Tenants.Columns().Id, tenantIDs).Delete()
	})

	mustInsertOrder(t)(dao.Tenants.Ctx(ctx).Data(do.Tenants{Id: tenantID, Code: "order-" + tenantID, Name: "Order tenant", Status: 1}).Insert())
	mustInsertOrder(t)(dao.Tenants.Ctx(ctx).Data(do.Tenants{Id: foreignTenantID, Code: "order-foreign-" + foreignTenantID, Name: "Foreign tenant", Status: 1}).Insert())
	mustInsertOrder(t)(dao.Stores.Ctx(ctx).Data(do.Stores{Id: storeID, TenantId: tenantID, Code: "S1", Name: "Store", Status: 1}).Insert())
	mustInsertOrder(t)(dao.Stores.Ctx(ctx).Data(do.Stores{Id: otherStoreID, TenantId: tenantID, Code: "S2", Name: "Other store", Status: 1}).Insert())
	mustInsertOrder(t)(dao.Stores.Ctx(ctx).Data(do.Stores{Id: foreignStoreID, TenantId: foreignTenantID, Code: "F1", Name: "Foreign store", Status: 1}).Insert())
	passwordHash, err := identity.HashPassword("integration-password")
	if err != nil {
		t.Fatal(err)
	}
	mustInsertOrder(t)(dao.Users.Ctx(ctx).Data(do.Users{Id: userID, TenantId: tenantID, Username: "order-user", DisplayName: "Order user", PasswordHash: passwordHash, Status: 1, TokenVersion: 1}).Insert())
	mustInsertOrder(t)(dao.Users.Ctx(ctx).Data(do.Users{Id: foreignUserID, TenantId: foreignTenantID, Username: "foreign-user", DisplayName: "Foreign user", PasswordHash: passwordHash, Status: 1, TokenVersion: 1}).Insert())
	mustInsertOrder(t)(dao.CatalogCategories.Ctx(ctx).Data(do.CatalogCategories{Id: categoryID, TenantId: tenantID, Code: "food", Name: "Food", Status: 1}).Insert())
	mustInsertOrder(t)(dao.CatalogProducts.Ctx(ctx).Data(do.CatalogProducts{Id: productID, TenantId: tenantID, CategoryId: categoryID, Code: "rice", Name: "Rice", ProductType: "standard", Status: 1}).Insert())
	mustInsertOrder(t)(dao.CatalogSkus.Ctx(ctx).Data(do.CatalogSkus{Id: skuID, TenantId: tenantID, ProductId: productID, Code: "rice-one", Name: "Rice", PriceAmount: 1200, Status: 1}).Insert())
	mustInsertOrder(t)(dao.StoreMenuPublications.Ctx(ctx).Data(do.StoreMenuPublications{
		Id: publicationID, TenantId: tenantID, StoreId: storeID, Version: 1, IdempotencyKey: "publish-" + publicationID,
		Snapshot: `{}`, SnapshotSha256: strings.Repeat("a", 64), PublishedBy: userID,
	}).Insert())
	mustInsertOrder(t)(dao.DiningAreas.Ctx(ctx).Data(do.DiningAreas{Id: areaID, TenantId: tenantID, StoreId: storeID, Code: "main", Name: "Main", Status: 1}).Insert())
	mustInsertOrder(t)(dao.DiningTables.Ctx(ctx).Data(do.DiningTables{Id: tableID, TenantId: tenantID, StoreId: storeID, AreaId: areaID, Code: "T1", Name: "Table 1", Capacity: 4, Status: 1}).Insert())
	now := time.Now().UTC()
	mustInsertOrder(t)(dao.DiningSessions.Ctx(ctx).Data(do.DiningSessions{Id: closedSessionID, TenantId: tenantID, StoreId: storeID, TableId: tableID, GuestCount: 2, Status: model.DiningSessionClosed, OpenedBy: userID, OpenedAt: gtime.NewFromTime(now.Add(-time.Hour)), ClosedBy: userID, ClosedAt: gtime.NewFromTime(now.Add(-time.Minute))}).Insert())
	mustInsertOrder(t)(dao.DiningSessions.Ctx(ctx).Data(do.DiningSessions{Id: openSessionID, TenantId: tenantID, StoreId: storeID, TableId: tableID, GuestCount: 2, Status: model.DiningSessionOpen, OpenedBy: userID, OpenedAt: gtime.NewFromTime(now)}).Insert())

	repository := NewMySQLRepository()
	t.Run("测试场景 1", func(t *testing.T) {
		publication, loadErr := repository.LoadPublication(ctx, tenantID, storeID, publicationID)
		if loadErr != nil || publication == nil || publication.ID != publicationID {
			t.Fatalf("测试未通过：参数1=%#v，参数2=%v", publication, loadErr)
		}
		for _, scope := range []struct{ tenant, store string }{{tenantID, otherStoreID}, {foreignTenantID, foreignStoreID}} {
			publication, loadErr = repository.LoadPublication(ctx, scope.tenant, scope.store, publicationID)
			if loadErr != nil || publication != nil {
				t.Fatalf("测试未通过：参数1=%s，参数2=%s，参数3=%#v，参数4=%v", scope.tenant, scope.store, publication, loadErr)
			}
		}
	})

	newCommand := func(requestID, hash, orderType, sessionID string) model.OrderCreateCommand {
		orderID := ulid.Make().String()
		return model.OrderCreateCommand{
			RequestID: requestID, RequestSHA256: hash,
			Order: model.Order{
				ID: orderID, TenantID: tenantID, StoreID: storeID, OrderType: orderType,
				FulfillmentType: model.OrderTypeTakeaway, DiningSessionID: sessionID, MenuPublicationID: publicationID,
				Status: model.OrderStatusDraft, GuestCount: 1, SubtotalAmount: 1200, TotalAmount: 1200, CreatedBy: userID,
				Items: []model.OrderItem{{ID: ulid.Make().String(), LineNo: 1, SKUID: skuID, ProductCode: "rice", ProductName: "Rice", SKUCode: "rice-one", SKUName: "Rice", SpecSnapshot: []model.OrderItemSpec{}, ModifierSnapshot: []model.OrderItemModifierGroup{}, ComboSnapshot: []model.OrderItemComboGroup{}, Quantity: 1, UnitPriceAmount: 1200, TotalAmount: 1200, Status: model.OrderItemStatusActive, CreatedBy: userID}},
			},
		}
	}

	t.Run("测试场景 2", func(t *testing.T) {
		command := newCommand("takeaway-"+ulid.Make().String(), strings.Repeat("1", 64), model.OrderTypeTakeaway, "")
		result, createErr := repository.CreateOrder(ctx, command)
		if createErr != nil || result.Idempotent || result.Order.ID != command.Order.ID || result.Order.OrderNo != "O-"+command.Order.ID {
			t.Fatalf("测试未通过：参数1=%#v，参数2=%v", result, createErr)
		}
		assertOrderCounts(t, ctx, tenantID, command.Order.ID, 1, 1, 1)
		var idem struct {
			Status       string `orm:"status"`
			ResourceID   string `orm:"resource_id"`
			ResponseCode int    `orm:"response_code"`
		}
		if scanErr := dao.IdempotencyRequests.Ctx(ctx).Fields("status,resource_id,response_code").Where(do.IdempotencyRequests{TenantId: tenantID, Operation: createOrderOperation, RequestId: command.RequestID}).Scan(&idem); scanErr != nil {
			t.Fatal(scanErr)
		}
		if idem.Status != "completed" || idem.ResourceID != command.Order.ID || idem.ResponseCode != createOrderResponseCode {
			t.Fatalf("测试未通过：参数1=%#v", idem)
		}
		held, holdErr := repository.SetOrderHeld(ctx, model.OrderHeldCommand{TenantID: tenantID, StoreID: storeID, OrderID: command.Order.ID, Held: true, ActorID: userID, RequestID: "hold-" + command.RequestID})
		if holdErr != nil || !held.Held {
			t.Fatalf("测试未通过：参数1=%#v，参数2=%v", held, holdErr)
		}
		if _, holdErr = repository.SetOrderHeld(ctx, model.OrderHeldCommand{TenantID: tenantID, StoreID: storeID, OrderID: command.Order.ID, Held: true, ActorID: userID, RequestID: "hold-duplicate"}); gerror.Code(holdErr).Code() != consts.CodeConflict.Code() {
			t.Fatalf("测试未通过：参数1=%v", holdErr)
		}
		resumed, resumeErr := repository.SetOrderHeld(ctx, model.OrderHeldCommand{TenantID: tenantID, StoreID: storeID, OrderID: command.Order.ID, Held: false, ActorID: userID, RequestID: "resume-" + command.RequestID})
		if resumeErr != nil || resumed.Held {
			t.Fatalf("测试未通过：参数1=%#v，参数2=%v", resumed, resumeErr)
		}
		var holdEvents []struct {
			EventType  string `orm:"event_type"`
			SequenceNo uint64 `orm:"sequence_no"`
		}
		if e := dao.OrderEvents.Ctx(ctx).Fields("event_type,sequence_no").Where(do.OrderEvents{TenantId: tenantID, StoreId: storeID, OrderId: command.Order.ID}).Order("sequence_no ASC").Scan(&holdEvents); e != nil || len(holdEvents) != 3 || holdEvents[1].EventType != "order.held" || holdEvents[2].EventType != "order.resumed" || holdEvents[2].SequenceNo != 3 {
			t.Fatalf("测试未通过：参数1=%#v，参数2=%v", holdEvents, e)
		}
		if _, holdErr = repository.SetOrderHeld(ctx, model.OrderHeldCommand{TenantID: tenantID, StoreID: otherStoreID, OrderID: command.Order.ID, Held: true, ActorID: userID}); gerror.Code(holdErr).Code() != consts.CodeNotFound.Code() {
			t.Fatalf("测试未通过：参数1=%v", holdErr)
		}
		replay, replayErr := repository.CreateOrder(ctx, command)
		if replayErr != nil || !replay.Idempotent || replay.Order.ID != command.Order.ID {
			t.Fatalf("测试未通过：参数1=%#v，参数2=%v", replay, replayErr)
		}
		assertOrderCounts(t, ctx, tenantID, command.Order.ID, 1, 1, 3)
		conflicting := command
		conflicting.RequestSHA256 = strings.Repeat("2", 64)
		conflicting.Order.ID = ulid.Make().String()
		if _, createErr = repository.CreateOrder(ctx, conflicting); gerror.Code(createErr).Code() != consts.CodeConflict.Code() {
			t.Fatalf("测试未通过：参数1=%v，参数2=%v", gerror.Code(createErr), createErr)
		}
		assertCount(t, "orders after hash conflict", dao.Orders.Ctx(ctx).Where(do.Orders{TenantId: tenantID, StoreId: storeID, Id: conflicting.Order.ID}), 0)
	})

	t.Run("测试场景 3", func(t *testing.T) {
		created := newCommand("add-base-"+ulid.Make().String(), strings.Repeat("a", 64), model.OrderTypeTakeaway, "")
		if _, createErr := repository.CreateOrder(ctx, created); createErr != nil {
			t.Fatal(createErr)
		}
		addedItem := created.Order.Items[0]
		addedItem.ID = ulid.Make().String()
		addedItem.LineNo = 0
		addedItem.Quantity = 2
		addedItem.UnitPriceAmount = 300
		addedItem.TotalAmount = 600
		command := model.OrderAddItemsCommand{TenantID: tenantID, StoreID: storeID, OrderID: created.Order.ID, ActorID: userID, RequestID: "add-items-" + ulid.Make().String(), RequestSHA256: strings.Repeat("b", 64), Items: []model.OrderItem{addedItem}}
		result, addErr := repository.AddOrderItems(ctx, command)
		if addErr != nil || result.Idempotent || result.BatchNo != 2 || len(result.AddedItems) != 1 || result.AddedItems[0].LineNo != 2 || result.SubtotalAmount != 1800 || result.TotalAmount != 1800 {
			t.Fatalf("测试未通过：参数1=%#v，参数2=%v", result, addErr)
		}
		replay, replayErr := repository.AddOrderItems(ctx, command)
		if replayErr != nil || !replay.Idempotent || replay.BatchNo != 2 || replay.TotalAmount != 1800 {
			t.Fatalf("测试未通过：参数1=%#v，参数2=%v", replay, replayErr)
		}
		conflict := command
		conflict.RequestSHA256 = strings.Repeat("c", 64)
		if _, addErr = repository.AddOrderItems(ctx, conflict); gerror.Code(addErr).Code() != consts.CodeConflict.Code() {
			t.Fatalf("测试未通过：参数1=%v", addErr)
		}
		assertOrderCounts(t, ctx, tenantID, created.Order.ID, 1, 2, 2)
		var persisted struct {
			BatchNo uint  `orm:"batch_no"`
			LineNo  uint  `orm:"line_no"`
			Total   int64 `orm:"total_amount"`
		}
		if e := dao.OrderItems.Ctx(ctx).Fields("batch_no,line_no,total_amount").Where(do.OrderItems{TenantId: tenantID, StoreId: storeID, Id: addedItem.ID}).Scan(&persisted); e != nil || persisted.BatchNo != 2 || persisted.LineNo != 2 || persisted.Total != 600 {
			t.Fatalf("测试未通过：参数1=%#v，参数2=%v", persisted, e)
		}
	})

	t.Run("测试场景 4", func(t *testing.T) {
		created := newCommand("return-base-"+ulid.Make().String(), strings.Repeat("d", 64), model.OrderTypeTakeaway, "")
		created.Order.Items[0].Quantity = 3
		created.Order.Items[0].UnitPriceAmount = 400
		created.Order.Items[0].DiscountAmount = 200
		created.Order.Items[0].TotalAmount = 1000
		created.Order.SubtotalAmount = 1000
		created.Order.TotalAmount = 1000
		if _, createErr := repository.CreateOrder(ctx, created); createErr != nil {
			t.Fatal(createErr)
		}
		if _, transitionErr := repository.TransitionOrder(ctx, model.OrderTransitionCommand{TenantID: tenantID, StoreID: storeID, OrderID: created.Order.ID, ToStatus: model.OrderStatusConfirmed, ActorID: userID, RequestID: "confirm-return", ChangedAt: now}); transitionErr != nil {
			t.Fatal(transitionErr)
		}
		first := model.OrderReturnItemCommand{TenantID: tenantID, StoreID: storeID, OrderID: created.Order.ID, OrderItemID: created.Order.Items[0].ID, Quantity: 1, Reason: "customer changed mind", ActorID: userID, RequestID: "return-one-" + ulid.Make().String(), RequestSHA256: strings.Repeat("e", 64), ReturnedAt: now}
		result, returnErr := repository.ReturnOrderItem(ctx, first)
		if returnErr != nil || result.ReturnAmount != 333 || result.CumulativeQuantity != 1 || result.ItemStatus != "partially_returned" || result.Idempotent {
			t.Fatalf("测试未通过：参数1=%#v，参数2=%v", result, returnErr)
		}
		replay, replayErr := repository.ReturnOrderItem(ctx, first)
		if replayErr != nil || !replay.Idempotent || replay.ReturnID != result.ReturnID {
			t.Fatalf("测试未通过：参数1=%#v，参数2=%v", replay, replayErr)
		}
		mismatch := first
		mismatch.RequestSHA256 = strings.Repeat("1", 64)
		if _, mismatchErr := repository.ReturnOrderItem(ctx, mismatch); gerror.Code(mismatchErr).Code() != consts.CodeConflict.Code() {
			t.Fatalf("测试未通过：参数1=%v", mismatchErr)
		}
		over := first
		over.RequestID = "return-over-" + ulid.Make().String()
		over.RequestSHA256 = strings.Repeat("f", 64)
		over.Quantity = 3
		if _, returnErr = repository.ReturnOrderItem(ctx, over); gerror.Code(returnErr).Code() != consts.CodeConflict.Code() {
			t.Fatalf("测试未通过：参数1=%v", returnErr)
		}
		second := first
		second.RequestID = "return-rest-" + ulid.Make().String()
		second.RequestSHA256 = strings.Repeat("0", 64)
		second.Quantity = 2
		result, returnErr = repository.ReturnOrderItem(ctx, second)
		if returnErr != nil || result.ReturnAmount != 667 || result.CumulativeQuantity != 3 || result.ItemStatus != "returned" {
			t.Fatalf("测试未通过：参数1=%#v，参数2=%v", result, returnErr)
		}
		var state struct {
			Status   string `orm:"status"`
			Subtotal int64  `orm:"subtotal_amount"`
			Total    int64  `orm:"total_amount"`
		}
		if e := dao.OrderItems.Ctx(ctx).Fields("status").Where(do.OrderItems{TenantId: tenantID, StoreId: storeID, Id: created.Order.Items[0].ID}).Scan(&state); e != nil || state.Status != "returned" {
			t.Fatalf("测试未通过：参数1=%#v，参数2=%v", state, e)
		}
		if e := dao.Orders.Ctx(ctx).Fields("subtotal_amount,total_amount").Where(do.Orders{TenantId: tenantID, StoreId: storeID, Id: created.Order.ID}).Scan(&state); e != nil || state.Subtotal != 0 || state.Total != 0 {
			t.Fatalf("测试未通过：参数1=%#v，参数2=%v", state, e)
		}
		assertOrderCounts(t, ctx, tenantID, created.Order.ID, 1, 1, 4)
	})

	t.Run("测试场景 5", func(t *testing.T) {
		command := newCommand("status-"+ulid.Make().String(), strings.Repeat("8", 64), model.OrderTypeTakeaway, "")
		if _, createErr := repository.CreateOrder(ctx, command); createErr != nil {
			t.Fatal(createErr)
		}
		if _, holdErr := repository.SetOrderHeld(ctx, model.OrderHeldCommand{TenantID: tenantID, StoreID: storeID, OrderID: command.Order.ID, Held: true, ActorID: userID, RequestID: "hold-status"}); holdErr != nil {
			t.Fatal(holdErr)
		}
		transition := func(to string) error {
			_, transitionErr := repository.TransitionOrder(ctx, model.OrderTransitionCommand{TenantID: tenantID, StoreID: storeID, OrderID: command.Order.ID, ToStatus: to, ActorID: userID, RequestID: "transition-" + to, ChangedAt: now.Add(time.Minute)})
			return transitionErr
		}
		if transitionErr := transition(model.OrderStatusConfirmed); gerror.Code(transitionErr).Code() != consts.CodeConflict.Code() {
			t.Fatalf("测试未通过：参数1=%v", transitionErr)
		}
		if _, resumeErr := repository.SetOrderHeld(ctx, model.OrderHeldCommand{TenantID: tenantID, StoreID: storeID, OrderID: command.Order.ID, Held: false, ActorID: userID, RequestID: "resume-status"}); resumeErr != nil {
			t.Fatal(resumeErr)
		}
		for _, status := range []string{model.OrderStatusConfirmed, model.OrderStatusPreparing} {
			if transitionErr := transition(status); transitionErr != nil {
				t.Fatalf("测试未通过：参数1=%s，参数2=%v", status, transitionErr)
			}
		}
		if transitionErr := transition(model.OrderStatusCompleted); gerror.Code(transitionErr).Code() != consts.CodeConflict.Code() {
			t.Fatalf("测试未通过：参数1=%v", transitionErr)
		}
		for _, status := range []string{model.OrderStatusReady, model.OrderStatusCompleted} {
			if transitionErr := transition(status); transitionErr != nil {
				t.Fatalf("测试未通过：参数1=%s，参数2=%v", status, transitionErr)
			}
		}
		var state struct {
			Status      string      `orm:"status"`
			ConfirmedAt *gtime.Time `orm:"confirmed_at"`
			CompletedAt *gtime.Time `orm:"completed_at"`
		}
		if e := dao.Orders.Ctx(ctx).Fields("status,confirmed_at,completed_at").Where(do.Orders{TenantId: tenantID, StoreId: storeID, Id: command.Order.ID}).Scan(&state); e != nil || state.Status != model.OrderStatusCompleted || state.ConfirmedAt == nil || state.CompletedAt == nil {
			t.Fatalf("测试未通过：参数1=%#v，参数2=%v", state, e)
		}
		assertOrderCounts(t, ctx, tenantID, command.Order.ID, 1, 1, 7)

		canceled := newCommand("cancel-"+ulid.Make().String(), strings.Repeat("9", 64), model.OrderTypeTakeaway, "")
		if _, createErr := repository.CreateOrder(ctx, canceled); createErr != nil {
			t.Fatal(createErr)
		}
		result, cancelErr := repository.TransitionOrder(ctx, model.OrderTransitionCommand{TenantID: tenantID, StoreID: storeID, OrderID: canceled.Order.ID, ToStatus: model.OrderStatusCanceled, ActorID: userID, RequestID: "cancel-order", ChangedAt: now})
		if cancelErr != nil || result.FromStatus != model.OrderStatusDraft || result.ToStatus != model.OrderStatusCanceled {
			t.Fatalf("测试未通过：参数1=%#v，参数2=%v", result, cancelErr)
		}
		if _, cancelErr = repository.TransitionOrder(ctx, model.OrderTransitionCommand{TenantID: tenantID, StoreID: otherStoreID, OrderID: canceled.Order.ID, ToStatus: model.OrderStatusCanceled, ActorID: userID}); gerror.Code(cancelErr).Code() != consts.CodeNotFound.Code() {
			t.Fatalf("测试未通过：参数1=%v", cancelErr)
		}
	})

	t.Run("测试场景 6", func(t *testing.T) {
		active := newCommand("active-"+ulid.Make().String(), strings.Repeat("3", 64), model.OrderTypeTakeaway, "")
		insertProcessingRequest(t, ctx, active, "another-owner", now.Add(time.Minute))
		if _, createErr := repository.CreateOrder(ctx, active); gerror.Code(createErr).Code() != consts.CodeConflict.Code() {
			t.Fatalf("测试未通过：参数1=%v，参数2=%v", gerror.Code(createErr), createErr)
		}
		assertCount(t, "active lease orders", dao.Orders.Ctx(ctx).Where(do.Orders{TenantId: tenantID, Id: active.Order.ID}), 0)

		expired := newCommand("expired-"+ulid.Make().String(), strings.Repeat("4", 64), model.OrderTypeTakeaway, "")
		insertProcessingRequest(t, ctx, expired, "expired-owner", now.Add(-time.Minute))
		result, createErr := repository.CreateOrder(ctx, expired)
		if createErr != nil || result.Idempotent || result.Order.ID != expired.Order.ID {
			t.Fatalf("测试未通过：参数1=%#v，参数2=%v", result, createErr)
		}
		assertOrderCounts(t, ctx, tenantID, expired.Order.ID, 1, 1, 1)
	})

	t.Run("测试场景 7", func(t *testing.T) {
		open := newCommand("dine-open-"+ulid.Make().String(), strings.Repeat("5", 64), model.OrderTypeDineIn, openSessionID)
		open.Order.FulfillmentType = model.OrderTypeDineIn
		if _, createErr := repository.CreateOrder(ctx, open); createErr != nil {
			t.Fatalf("测试未通过：参数1=%v", createErr)
		}
		assertOrderCounts(t, ctx, tenantID, open.Order.ID, 1, 1, 1)

		closed := newCommand("dine-closed-"+ulid.Make().String(), strings.Repeat("6", 64), model.OrderTypeDineIn, closedSessionID)
		closed.Order.FulfillmentType = model.OrderTypeDineIn
		if _, createErr := repository.CreateOrder(ctx, closed); gerror.Code(createErr).Code() != consts.CodeConflict.Code() {
			t.Fatalf("测试未通过：参数1=%v，参数2=%v", gerror.Code(createErr), createErr)
		}
		assertCount(t, "closed-session orders", dao.Orders.Ctx(ctx).Where(do.Orders{TenantId: tenantID, Id: closed.Order.ID}), 0)
	})

	t.Run("测试场景 8", func(t *testing.T) {
		command := newCommand("concurrent-"+ulid.Make().String(), strings.Repeat("7", 64), model.OrderTypeTakeaway, "")
		var (
			wg      sync.WaitGroup
			results = make([]model.OrderCreateResult, 2)
			errs    = make([]error, 2)
		)
		for i := range errs {
			wg.Add(1)
			go func(index int) {
				defer wg.Done()
				results[index], errs[index] = repository.CreateOrder(context.Background(), command)
			}(i)
		}
		wg.Wait()
		originals, replays, conflicts := 0, 0, 0
		for i, createErr := range errs {
			if createErr != nil {
				if gerror.Code(createErr).Code() == consts.CodeConflict.Code() {
					conflicts++
					continue
				}
				t.Fatalf("测试未通过：参数1=%d，参数2=%v", i, createErr)
			}
			if results[i].Order.ID != command.Order.ID {
				t.Fatalf("测试未通过：参数1=%d，参数2=%#v", i, results[i])
			}
			if results[i].Idempotent {
				replays++
			} else {
				originals++
			}
		}
		if originals != 1 || replays+conflicts != 1 {
			t.Fatalf("测试未通过：参数1=%d，参数2=%d，参数3=%d，参数4=%#v，参数5=%v", originals, replays, conflicts, results, errs)
		}
		assertOrderCounts(t, ctx, tenantID, command.Order.ID, 1, 1, 1)
		assertCount(t, "concurrent idempotency rows", dao.IdempotencyRequests.Ctx(ctx).Where(do.IdempotencyRequests{TenantId: tenantID, Operation: createOrderOperation, RequestId: command.RequestID}), 1)
		replay, replayErr := repository.CreateOrder(ctx, command)
		if replayErr != nil || !replay.Idempotent || replay.Order.ID != command.Order.ID {
			t.Fatalf("测试未通过：参数1=%#v，参数2=%v", replay, replayErr)
		}
	})

	t.Run("历史订单按租户和门店隔离", func(t *testing.T) {
		command := newCommand("history-"+ulid.Make().String(), strings.Repeat("b", 64), model.OrderTypeTakeaway, "")
		created, createErr := repository.CreateOrder(ctx, command)
		if createErr != nil {
			t.Fatal(createErr)
		}
		own, err := repository.GetOrder(ctx, tenantID, storeID, created.Order.ID)
		if err != nil || own == nil || own.Source != model.OrderSourcePOS || own.Status != model.OrderStatusDraft || len(own.Events) == 0 || own.Events[0].EventType != "order.created" {
			t.Fatalf("详情=%#v %v", own, err)
		}
		if own.Payment.PaidAmount != 0 || len(own.Refund.Refunds) != 0 || own.Payment.RefundedAmount != 0 {
			t.Fatalf("支付退款汇总=%#v %#v", own.Payment, own.Refund)
		}
		otherDetail, err := repository.GetOrder(ctx, tenantID, otherStoreID, created.Order.ID)
		if err != nil || otherDetail != nil {
			t.Fatalf("跨店详情=%#v %v", otherDetail, err)
		}
		foreignDetail, err := repository.GetOrder(ctx, foreignTenantID, foreignStoreID, created.Order.ID)
		if err != nil || foreignDetail != nil {
			t.Fatalf("跨租户详情=%#v %v", foreignDetail, err)
		}
		page, err := repository.ListOrders(ctx, tenantID, storeID, ListOrdersQuery{OrderNoPrefix: created.Order.OrderNo, Incomplete: true, Page: 1, PageSize: 20})
		if err != nil || page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != created.Order.ID || page.Items[0].Source != model.OrderSourcePOS {
			t.Fatalf("本店列表=%#v %v", page, err)
		}
		for _, scope := range []struct{ tenant, store string }{{tenantID, otherStoreID}, {foreignTenantID, foreignStoreID}} {
			isolated, listErr := repository.ListOrders(ctx, scope.tenant, scope.store, ListOrdersQuery{OrderNoPrefix: created.Order.OrderNo, Page: 1, PageSize: 20})
			if listErr != nil || isolated.Total != 0 || len(isolated.Items) != 0 {
				t.Fatalf("隔离列表 %s/%s=%#v %v", scope.tenant, scope.store, isolated, listErr)
			}
		}
		completed, err := repository.ListOrders(ctx, tenantID, storeID, ListOrdersQuery{OrderNoPrefix: created.Order.OrderNo, Status: model.OrderStatusCompleted, Page: 1, PageSize: 20})
		if err != nil || completed.Total != 0 {
			t.Fatalf("已完成筛选=%#v %v", completed, err)
		}
		otherSource, err := repository.ListOrders(ctx, tenantID, storeID, ListOrdersQuery{OrderNoPrefix: created.Order.OrderNo, Source: model.OrderSourceQROrder, Page: 1, PageSize: 20})
		if err != nil || otherSource.Total != 0 {
			t.Fatalf("来源筛选=%#v %v", otherSource, err)
		}
	})
}

// insertProcessingRequest 测试辅助：插入一条处理中的创建订单幂等请求。
func insertProcessingRequest(t *testing.T, ctx context.Context, command model.OrderCreateCommand, owner string, leaseExpiresAt time.Time) {
	t.Helper()
	id := ulid.Make().String()
	mustInsertOrder(t)(dao.IdempotencyRequests.Ctx(ctx).Data(do.IdempotencyRequests{
		Id: id, TenantId: command.Order.TenantID, StoreId: command.Order.StoreID,
		Operation: createOrderOperation, RequestId: command.RequestID, RequestSha256: command.RequestSHA256,
		Status: "processing", LeaseOwner: owner, LeaseExpiresAt: gtime.Now(), ExpiresAt: gtime.Now(),
	}).Insert())
	// 租约时间戳取自数据库时钟；DATETIME 按设计
	// 不含时区，因此不得依赖 Go 进程或 DSN 的时区设置。
	offset := int(time.Until(leaseExpiresAt).Round(time.Second) / time.Second)
	if _, err := dao.IdempotencyRequests.DB().Exec(ctx, "UPDATE idempotency_requests SET lease_expires_at=DATE_ADD(UTC_TIMESTAMP(3),INTERVAL ? SECOND),expires_at=DATE_ADD(UTC_TIMESTAMP(3),INTERVAL 1 HOUR) WHERE id=?", offset, id); err != nil {
		t.Fatal(err)
	}
}

// assertOrderCounts 测试辅助：断言订单、明细和事件的记录数。
func assertOrderCounts(t *testing.T, ctx context.Context, tenantID, orderID string, orders, items, events int) {
	t.Helper()
	assertCount(t, "orders", dao.Orders.Ctx(ctx).Where(do.Orders{TenantId: tenantID, Id: orderID}), orders)
	assertCount(t, "order items", dao.OrderItems.Ctx(ctx).Where(do.OrderItems{TenantId: tenantID, OrderId: orderID}), items)
	assertCount(t, "order events", dao.OrderEvents.Ctx(ctx).Where(do.OrderEvents{TenantId: tenantID, OrderId: orderID}), events)
}

// assertCount 测试辅助：断言指定查询的记录数是否等于期望值。
func assertCount(t *testing.T, label string, query *gdb.Model, want int) {
	t.Helper()
	got, err := query.Count()
	if err != nil {
		t.Fatalf("测试未通过：参数1=%s，参数2=%v", label, err)
	}
	if got != want {
		t.Fatalf("测试未通过：参数1=%s，参数2=%d，参数3=%d", label, got, want)
	}
}

// mustInsertOrder 测试辅助：返回一个在插入失败时立即结束测试的函数。
func mustInsertOrder(t *testing.T) func(interface{}, error) {
	t.Helper()
	return func(_ interface{}, err error) {
		if err != nil {
			t.Fatal(err)
		}
	}
}
