package dining

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"testing"
	"time"

	"api-server/internal/model"
	diningService "api-server/internal/service/dining"
	"api-server/internal/service/identity"
	appMiddleware "api-server/internal/service/middleware"
	"github.com/gogf/gf/v2/net/ghttp"
)

type authn struct{ claims *identity.AccessClaims }

// Authenticate 测试用认证：复制预设声明；token 为 unselected 时表示未选门店。
func (a authn) Authenticate(_ context.Context, token string) (*identity.AccessClaims, error) {
	claims := *a.claims
	if token == "unselected" {
		claims.StoreID = ""
	}
	return &claims, nil
}

type authz struct{}

// GetAuthorization 测试用授权：返回桌台读写和开闭台权限以及 store-1 范围。
func (authz) GetAuthorization(context.Context, string, string) (identity.Authorization, error) {
	return identity.Authorization{Permissions: []string{diningService.PermissionRead, diningService.PermissionManage, diningService.PermissionSessionOpen, diningService.PermissionSessionClose}, Stores: []model.StoreScope{{StoreID: "store-1"}}}, nil
}

type repo struct {
	areas    []model.DiningArea
	tables   []model.DiningTable
	sessions map[string]model.DiningSession
}

// ListAreas 测试仓储：返回内存中的用餐区域列表。
func (r *repo) ListAreas(context.Context, string, string) ([]model.DiningArea, error) {
	return r.areas, nil
}
// CreateArea 测试仓储：将新区域追加到内存列表。
func (r *repo) CreateArea(_ context.Context, v model.DiningArea, _ string) error {
	r.areas = append(r.areas, v)
	return nil
}
// ListTables 测试仓储：返回内存中的桌台列表。
func (r *repo) ListTables(context.Context, string, string, string) ([]model.DiningTable, error) {
	return r.tables, nil
}
// CreateTable 测试仓储：将新桌台追加到内存列表。
func (r *repo) CreateTable(_ context.Context, v model.DiningTable, _ string) error {
	r.tables = append(r.tables, v)
	return nil
}
// CreateKindTable 测试仓储：按 kind 生成并保存一张桌台。
func (r *repo) CreateKindTable(_ context.Context, v model.DiningTable, kind, _ string) (model.DiningTable, error) {
	v.AreaID, v.Code, v.Name = kind, kind, kind
	r.tables = append(r.tables, v)
	return v, nil
}
// OpenSession 测试仓储：在内存中保存新的用餐会话。
func (r *repo) OpenSession(_ context.Context, v model.DiningSession) error {
	r.sessions[v.ID] = v
	return nil
}
// CloseSession 测试仓储：将会话标记为已关闭并记录关闭人与时间。
func (r *repo) CloseSession(_ context.Context, _, _, id, user, platformUser string, at time.Time) (*model.DiningSession, error) {
	v, ok := r.sessions[id]
	if !ok {
		return nil, nil
	}
	v.Status = "closed"
	v.ClosedBy = user
	v.ClosedAt = &at
	r.sessions[id] = v
	return &v, nil
}

type envelope struct {
	Code int             `json:"code"`
	Data json.RawMessage `json:"data"`
}

// call 测试辅助：发起桌台 HTTP 请求并解析统一响应信封。
func call(t *testing.T, method, url, token, body string) (int, envelope) {
	t.Helper()
	req, _ := http.NewRequest(method, url, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, e := http.DefaultClient.Do(req)
	if e != nil {
		t.Fatal(e)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	var out envelope
	if e = json.Unmarshal(b, &out); e != nil {
		t.Fatalf("测试未通过：参数1=%s，参数2=%v", b, e)
	}
	return res.StatusCode, out
}
// TestDiningHTTPSelectedStoreCrossStoreAndRoutes 验证桌台接口要求登录和已选门店，并拒绝跨门店访问。
func TestDiningHTTPSelectedStoreCrossStoreAndRoutes(t *testing.T) {
	r := &repo{sessions: map[string]model.DiningSession{}}
	svc, e := diningService.NewService(r, authz{})
	if e != nil {
		t.Fatal(e)
	}
	server := ghttp.GetServer("dining-http-test")
	server.SetPort(0)
	server.SetDumpRouterMap(false)
	server.Use(appMiddleware.RequestContext, appMiddleware.HandlerResponse)
	server.Group("/", func(g *ghttp.RouterGroup) {
		g.Group("/", func(p *ghttp.RouterGroup) {
			p.Middleware(appMiddleware.Authenticator(authn{claims: &identity.AccessClaims{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}}))
			p.Bind(NewV1(svc))
		})
	})
	if e = server.Start(); e != nil {
		t.Fatal(e)
	}
	defer server.Shutdown()
	base := "http://127.0.0.1:" + strconv.Itoa(server.GetListenedPort())
	if status, out := call(t, "GET", base+"/api/v1/stores/store-1/dining/areas", "", ""); status != 401 || out.Code != 10002 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	if status, out := call(t, "GET", base+"/api/v1/stores/store-1/dining/areas", "unselected", ""); status != 403 || out.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	if status, out := call(t, "GET", base+"/api/v1/stores/store-2/dining/areas", "x", ""); status != 403 || out.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	status, out := call(t, "POST", base+"/api/v1/stores/store-1/dining/areas", "x", `{"code":"main","name":"Main"}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	var area model.DiningArea
	_ = json.Unmarshal(out.Data, &area)
	status, out = call(t, "POST", base+"/api/v1/stores/store-1/dining/tables", "x", `{"areaId":"`+area.ID+`","code":"T1","name":"Table 1","capacity":4}`)
	if status != 200 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	var table model.DiningTable
	_ = json.Unmarshal(out.Data, &table)
	status, out = call(t, "POST", base+"/api/v1/stores/store-1/dining/tables/"+table.ID+"/sessions", "x", `{"guestCount":2}`)
	if status != 200 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	var session model.DiningSession
	_ = json.Unmarshal(out.Data, &session)
	if session.ServiceMode != model.DiningServiceDineIn {
		t.Fatalf("未指定模式时应默认堂食：%+v", session)
	}
	status, out = call(t, "POST", base+"/api/v1/stores/store-1/dining/sessions/"+session.ID+"/close", "x", `{}`)
	if status != 200 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	status, _ = call(t, "GET", base+"/api/v1/stores/store-1/dining/tables?areaId="+area.ID, "x", "")
	if status != 200 {
		t.Fatalf("测试未通过：参数1=%d", status)
	}
}
