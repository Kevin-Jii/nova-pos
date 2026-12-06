package dining

import (
	"context"
	"database/sql"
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

// TestMySQLDiningRepositoryVerticalSlice 在测试库上验证堂食仓储从区域到开闭台的垂直链路；未配置 DSN 时跳过。
func TestMySQLDiningRepositoryVerticalSlice(t *testing.T) {
	dsn := os.Getenv("NOVA_POS_TEST_DATABASE_DSN")
	if dsn == "" {
		t.Skip("NOVA_POS_TEST_DATABASE_DSN is not set")
	}
	gdb.SetConfigGroup("default", gdb.ConfigGroup{{Link: "mysql:" + dsn}})
	ctx := context.Background()
	if e := dao.DiningAreas.DB().PingMaster(); e != nil {
		t.Fatal(e)
	}
	tenant, foreignTenant, store, foreignStore, user := ulid.Make().String(), ulid.Make().String(), ulid.Make().String(), ulid.Make().String(), ulid.Make().String()
	ids := []string{tenant, foreignTenant}
	t.Cleanup(func() {
		_, _ = dao.Orders.Ctx(ctx).WhereIn(dao.Orders.Columns().TenantId, ids).Delete()
		_, _ = dao.DiningSessions.Ctx(ctx).WhereIn(dao.DiningSessions.Columns().TenantId, ids).Delete()
		_, _ = dao.StoreMenuPublications.Ctx(ctx).WhereIn(dao.StoreMenuPublications.Columns().TenantId, ids).Delete()
		_, _ = dao.DiningTables.Ctx(ctx).WhereIn(dao.DiningTables.Columns().TenantId, ids).Delete()
		_, _ = dao.DiningAreas.Ctx(ctx).WhereIn(dao.DiningAreas.Columns().TenantId, ids).Delete()
		_, _ = dao.Users.Ctx(ctx).Where(do.Users{TenantId: tenant}).Delete()
		_, _ = dao.Stores.Ctx(ctx).WhereIn(dao.Stores.Columns().TenantId, ids).Delete()
		_, _ = dao.Tenants.Ctx(ctx).WhereIn(dao.Tenants.Columns().Id, ids).Delete()
	})
	must(t)(dao.Tenants.Ctx(ctx).Data(do.Tenants{Id: tenant, Code: "din-" + tenant, Name: "Dining", Status: 1}, "").Insert())
	must(t)(dao.Tenants.Ctx(ctx).Data(do.Tenants{Id: foreignTenant, Code: "fdin-" + foreignTenant, Name: "Foreign", Status: 1}, "").Insert())
	must(t)(dao.Stores.Ctx(ctx).Data(do.Stores{Id: store, TenantId: tenant, Code: "S1", Name: "Store", Status: 1}, "").Insert())
	must(t)(dao.Stores.Ctx(ctx).Data(do.Stores{Id: foreignStore, TenantId: foreignTenant, Code: "F1", Name: "Foreign", Status: 1}, "").Insert())
	hash, e := identity.HashPassword("integration-password")
	if e != nil {
		t.Fatal(e)
	}
	must(t)(dao.Users.Ctx(ctx).Data(do.Users{Id: user, TenantId: tenant, Username: "diner", DisplayName: "Diner", PasswordHash: hash, Status: 1, TokenVersion: 1}).Insert())
	r := NewMySQLRepository()
	area := model.DiningArea{ID: ulid.Make().String(), TenantID: tenant, StoreID: store, Code: "main", Name: "Main", Status: 1}
	if e = r.CreateArea(ctx, area, ""); e != nil {
		t.Fatal(e)
	}
	if e = r.CreateArea(ctx, model.DiningArea{ID: ulid.Make().String(), TenantID: tenant, StoreID: store, Code: "main", Name: "Dup", Status: 1}, ""); gerror.Code(e).Code() != consts.CodeConflict.Code() {
		t.Fatalf("测试未通过：参数1=%v", e)
	}
	foreignAreas, e := r.ListAreas(ctx, foreignTenant, foreignStore)
	if e != nil || len(foreignAreas) != 0 {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", foreignAreas, e)
	}
	table := model.DiningTable{ID: ulid.Make().String(), TenantID: tenant, StoreID: store, AreaID: area.ID, Code: "T1", Name: "Table 1", Capacity: 4, Status: 1}
	if e = r.CreateTable(ctx, table, ""); e != nil {
		t.Fatal(e)
	}
	if e = r.CreateTable(ctx, model.DiningTable{ID: ulid.Make().String(), TenantID: tenant, StoreID: foreignStore, AreaID: area.ID, Code: "bad", Name: "Bad", Capacity: 1, Status: 1}, ""); gerror.Code(e).Code() != consts.CodeNotFound.Code() {
		t.Fatalf("测试未通过：参数1=%v", e)
	}
	now := time.Now()
	makeSession := func() model.DiningSession {
		return model.DiningSession{ID: ulid.Make().String(), TenantID: tenant, StoreID: store, TableID: table.ID, GuestCount: 2, ServiceMode: model.DiningServiceDineIn, Status: "open", OpenedBy: user, OpenedAt: now}
	}
	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := range errs {
		wg.Add(1)
		go func(i int) { defer wg.Done(); errs[i] = r.OpenSession(context.Background(), makeSession()) }(i)
	}
	wg.Wait()
	success, conflict := 0, 0
	for _, e = range errs {
		if e == nil {
			success++
		} else if gerror.Code(e).Code() == consts.CodeConflict.Code() {
			conflict++
		} else {
			t.Fatalf("测试未通过：参数1=%v", e)
		}
	}
	if success != 1 || conflict != 1 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%d", success, conflict)
	}
	tables, e := r.ListTables(ctx, tenant, store, area.ID)
	if e != nil || len(tables) != 1 || !tables[0].Occupied || tables[0].OpenSession == nil {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", tables, e)
	}
	sessionID := tables[0].OpenSession.ID
	publicationID := ulid.Make().String()
	must(t)(dao.StoreMenuPublications.Ctx(ctx).Data(do.StoreMenuPublications{
		Id: publicationID, TenantId: tenant, StoreId: store, Version: 1,
		IdempotencyKey: "dining-" + publicationID, Snapshot: `{}`, SnapshotSha256: strings.Repeat("0", 64), PublishedBy: user,
	}).Insert())
	orderID := ulid.Make().String()
	must(t)(dao.Orders.Ctx(ctx).Data(do.Orders{
		Id: orderID, TenantId: tenant, StoreId: store, OrderNo: "DIN-" + orderID,
		OrderType: "dine_in", FulfillmentType: "dine_in", DiningSessionId: sessionID,
		MenuPublicationId: publicationID, Status: "draft", GuestCount: 2, CreatedBy: user,
	}).Insert())
	if _, e = r.CloseSession(ctx, tenant, store, sessionID, user, "", time.Now()); gerror.Code(e).Code() != consts.CodeConflict.Code() {
		t.Fatalf("测试未通过：参数1=%v", e)
	}
	must(t)(dao.Orders.Ctx(ctx).Where(do.Orders{TenantId: tenant, StoreId: store, Id: orderID}).Data(do.Orders{Status: "completed", CompletedAt: gtime.Now()}).Update())
	closed, e := r.CloseSession(ctx, tenant, store, sessionID, user, "", time.Now())
	if e != nil || closed.Status != "closed" {
		t.Fatalf("测试未通过：参数1=%#v，参数2=%v", closed, e)
	}
	if _, e = r.CloseSession(ctx, tenant, store, sessionID, user, "", time.Now()); gerror.Code(e).Code() != consts.CodeConflict.Code() {
		t.Fatalf("测试未通过：参数1=%v", e)
	}
	if e = r.OpenSession(ctx, makeSession()); e != nil {
		t.Fatalf("测试未通过：参数1=%v", e)
	}
}

// must 测试辅助：返回一个在 SQL 执行失败时立即结束测试的函数。
func must(t *testing.T) func(sql.Result, error) {
	t.Helper()
	return func(_ sql.Result, e error) {
		if e != nil {
			t.Fatal(e)
		}
	}
}
