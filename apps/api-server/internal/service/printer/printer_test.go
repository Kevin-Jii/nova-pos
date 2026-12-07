package printer

import (
	"context"
	"testing"

	"api-server/internal/consts"
	"api-server/internal/model"
	xpmodel "api-server/internal/pkg/xpyun/model"
	"api-server/internal/service/identity"

	"github.com/gogf/gf/v2/errors/gerror"
)

const (
	testTenant = "01J00000000000000000000TN1"
	testStore  = "01J00000000000000000000ST1"
	testUser   = "01J00000000000000000000US1"
)

type fakeRepository struct {
	printers []model.StorePrinter
	settings *model.StorePrintSettings
}

func (r *fakeRepository) ListPrinters(_ context.Context, tenantID, storeID string) ([]model.StorePrinter, error) {
	var out []model.StorePrinter
	for _, p := range r.printers {
		if p.TenantID == tenantID && p.StoreID == storeID {
			out = append(out, p)
		}
	}
	return out, nil
}

func (r *fakeRepository) GetPrinter(_ context.Context, tenantID, storeID, printerID string) (*model.StorePrinter, error) {
	for _, p := range r.printers {
		if p.TenantID == tenantID && p.StoreID == storeID && p.ID == printerID {
			copy := p
			return &copy, nil
		}
	}
	return nil, nil
}

func (r *fakeRepository) FindPrinterBySN(_ context.Context, tenantID, sn string) (*model.StorePrinter, error) {
	for _, p := range r.printers {
		if p.TenantID == tenantID && p.SN == sn {
			copy := p
			return &copy, nil
		}
	}
	return nil, nil
}

func (r *fakeRepository) CreatePrinter(_ context.Context, printer model.StorePrinter) error {
	r.printers = append(r.printers, printer)
	return nil
}

func (r *fakeRepository) UpdatePrinter(_ context.Context, printer model.StorePrinter) error {
	for i, p := range r.printers {
		if p.ID == printer.ID {
			r.printers[i] = printer
			return nil
		}
	}
	return nil
}

func (r *fakeRepository) DeletePrinter(_ context.Context, tenantID, storeID, printerID string) error {
	for i, p := range r.printers {
		if p.TenantID == tenantID && p.StoreID == storeID && p.ID == printerID {
			r.printers = append(r.printers[:i], r.printers[i+1:]...)
			return nil
		}
	}
	return nil
}

func (r *fakeRepository) GetPrintSettings(_ context.Context, tenantID, storeID string) (*model.StorePrintSettings, error) {
	return r.settings, nil
}

func (r *fakeRepository) SavePrintSettings(_ context.Context, tenantID, storeID string, settings model.StorePrintSettings) error {
	copy := settings
	r.settings = &copy
	return nil
}

type fakeGateway struct {
	added     []string
	deleted   []string
	updated   []string
	printed   []string
	failCode  int
	statusVal interface{}
}

func okResp() *xpmodel.XPYunResp {
	return &xpmodel.XPYunResp{Content: &xpmodel.XPYunRespContent{Code: 0, Msg: "ok"}}
}

func (g *fakeGateway) resp() *xpmodel.XPYunResp {
	if g.failCode != 0 {
		return &xpmodel.XPYunResp{Content: &xpmodel.XPYunRespContent{Code: g.failCode, Msg: "芯烨云错误"}}
	}
	return okResp()
}

func (g *fakeGateway) AddPrinter(sn, name string) *xpmodel.XPYunResp {
	if g.failCode == 0 {
		g.added = append(g.added, sn)
	}
	return g.resp()
}

func (g *fakeGateway) DelPrinter(snList []string) *xpmodel.XPYunResp {
	if g.failCode == 0 {
		g.deleted = append(g.deleted, snList...)
	}
	return g.resp()
}

func (g *fakeGateway) UpdatePrinter(sn, name string) *xpmodel.XPYunResp {
	if g.failCode == 0 {
		g.updated = append(g.updated, sn+":"+name)
	}
	return g.resp()
}

func (g *fakeGateway) PrintReceipt(sn, content string, copies int) *xpmodel.XPYunResp {
	if g.failCode == 0 {
		g.printed = append(g.printed, sn)
	}
	return g.resp()
}

func (g *fakeGateway) QueryPrinterStatus(sn string) *xpmodel.XPYunResp {
	resp := okResp()
	resp.Content.Data = g.statusVal
	return resp
}

type fakeAuthorization struct{ permissions []string }

func (f fakeAuthorization) GetAuthorization(_ context.Context, tenantID, userID string) (identity.Authorization, error) {
	return identity.Authorization{
		Permissions: f.permissions,
		Stores:      []model.StoreScope{{StoreID: testStore}},
	}, nil
}

func newTestService(t *testing.T, repo *fakeRepository, gateway Gateway, permissions ...string) *Service {
	t.Helper()
	service, err := NewService(repo, gateway, fakeAuthorization{permissions: permissions})
	if err != nil {
		t.Fatal(err)
	}
	return service
}

func testActor() Actor { return Actor{TenantID: testTenant, UserID: testUser, StoreID: testStore} }

func TestPrinterLifecycle(t *testing.T) {
	ctx := context.Background()
	repo := &fakeRepository{}
	gateway := &fakeGateway{statusVal: float64(1)}
	service := newTestService(t, repo, gateway, PermissionRead, PermissionManage)

	created, err := service.CreatePrinter(ctx, testActor(), testStore, CreatePrinterInput{SN: "SN1001", Name: "前台小票机", Purpose: "receipt", Copies: 2})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID == "" || len(gateway.added) != 1 || gateway.added[0] != "SN1001" {
		t.Fatalf("添加打印机未同步芯烨云：%+v added=%v", created, gateway.added)
	}
	if _, err := service.CreatePrinter(ctx, testActor(), testStore, CreatePrinterInput{SN: "SN1001", Name: "重复"}); gerror.Code(err) != consts.CodeConflict {
		t.Fatalf("重复 SN 应返回冲突，实际：%v", err)
	}
	list, err := service.ListPrinters(ctx, testActor(), testStore)
	if err != nil || len(list) != 1 || list[0].OnlineStatus != 1 {
		t.Fatalf("列表或在线状态不正确：%v %+v", err, list)
	}
	newName := "收银台打印机"
	status := uint8(2)
	updated, err := service.UpdatePrinter(ctx, testActor(), testStore, created.ID, UpdatePrinterInput{Name: &newName, Status: &status})
	if err != nil || updated.Name != newName || updated.Status != 2 || len(gateway.updated) != 1 {
		t.Fatalf("编辑打印机不正确：%v %+v updated=%v", err, updated, gateway.updated)
	}
	if err := service.TestPrint(ctx, testActor(), testStore, created.ID); err != nil || len(gateway.printed) != 1 {
		t.Fatalf("测试打印失败：%v printed=%v", err, gateway.printed)
	}
	if err := service.DeletePrinter(ctx, testActor(), testStore, created.ID); err != nil {
		t.Fatal(err)
	}
	if len(gateway.deleted) != 1 || len(repo.printers) != 0 {
		t.Fatalf("删除未同步：deleted=%v rows=%d", gateway.deleted, len(repo.printers))
	}
}

func TestCreatePrinterGatewayFailure(t *testing.T) {
	ctx := context.Background()
	repo := &fakeRepository{}
	service := newTestService(t, repo, &fakeGateway{failCode: 1001}, PermissionManage)
	if _, err := service.CreatePrinter(ctx, testActor(), testStore, CreatePrinterInput{SN: "SN2002", Name: "后厨机"}); err == nil {
		t.Fatal("芯烨云失败时应返回错误")
	}
	if len(repo.printers) != 0 {
		t.Fatal("芯烨云失败时不应落库")
	}
}

func TestPrinterAuthorizationAndSettings(t *testing.T) {
	ctx := context.Background()
	repo := &fakeRepository{}
	readOnly := newTestService(t, repo, &fakeGateway{}, PermissionRead)
	if _, err := readOnly.CreatePrinter(ctx, testActor(), testStore, CreatePrinterInput{SN: "SN3003", Name: "x"}); gerror.Code(err) != consts.CodeForbidden {
		t.Fatalf("无管理权限应被拒绝，实际：%v", err)
	}
	settings, err := readOnly.GetPrintSettings(ctx, testActor(), testStore)
	if err != nil || settings.AutoPrintKitchen || settings.AutoPrintReceipt {
		t.Fatalf("默认设置应为全关：%v %+v", err, settings)
	}
	manager := newTestService(t, repo, &fakeGateway{}, PermissionRead, PermissionManage)
	saved, err := manager.UpdatePrintSettings(ctx, testActor(), testStore, model.StorePrintSettings{AutoPrintKitchen: true})
	if err != nil || !saved.AutoPrintKitchen {
		t.Fatalf("保存打印设置失败：%v %+v", err, saved)
	}
	loaded, err := manager.GetPrintSettings(ctx, testActor(), testStore)
	if err != nil || !loaded.AutoPrintKitchen || loaded.AutoPrintReceipt {
		t.Fatalf("读取打印设置不正确：%v %+v", err, loaded)
	}
}
