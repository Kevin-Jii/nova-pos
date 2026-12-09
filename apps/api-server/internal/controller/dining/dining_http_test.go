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

	"api-server/internal/consts"
	"api-server/internal/model"
	diningService "api-server/internal/service/dining"
	"api-server/internal/service/identity"
	appMiddleware "api-server/internal/service/middleware"
	"github.com/gogf/gf/v2/errors/gerror"
	"github.com/gogf/gf/v2/net/ghttp"
)

// apiBase 是测试服务器挂载的接口根路径，与生产路由分组（.env 的 NOVA_API_PREFIX + NOVA_API_VERSION）保持一致。
const apiBase = "/nova/pos/v1"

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

// GetTableQRToken 测试仓储：按编号返回内存桌台的桌码 token。
func (r *repo) GetTableQRToken(_ context.Context, _, _, tableID string) (string, error) {
	for _, table := range r.tables {
		if table.ID == tableID {
			return table.QrToken, nil
		}
	}
	return "", nil
}

// SetTableQRStatus 测试仓储：在内存桌台上更新桌码状态。
func (r *repo) SetTableQRStatus(_ context.Context, _, _, tableID string, status uint8, _ time.Time, _, _, _ string) (*model.DiningTable, error) {
	for i := range r.tables {
		if r.tables[i].ID == tableID {
			r.tables[i].QrStatus = status
			updated := r.tables[i]
			return &updated, nil
		}
	}
	return nil, nil
}

// ResetTableQRToken 测试仓储：在内存桌台上轮换 token 并清零扫码统计。
func (r *repo) ResetTableQRToken(_ context.Context, _, _, tableID, newToken string, _ time.Time, _, _, _ string) (*model.DiningTable, error) {
	for i := range r.tables {
		if r.tables[i].ID == tableID {
			r.tables[i].QrToken = newToken
			r.tables[i].QrScanCount = 0
			r.tables[i].QrLastScannedAt = nil
			updated := r.tables[i]
			return &updated, nil
		}
	}
	return nil, nil
}

// ResolveTableByToken 测试仓储：按 token 返回内存桌台的解析结果。
func (r *repo) ResolveTableByToken(_ context.Context, token string, _ time.Time) (*model.ResolvedTableContext, error) {
	for _, table := range r.tables {
		if table.QrToken == token {
			return &model.ResolvedTableContext{TenantID: table.TenantID, Store: model.Brief{ID: table.StoreID, Name: "测试门店"}, Table: &model.Brief{ID: table.ID, Name: table.Name}, QRToken: token}, nil
		}
	}
	return nil, nil
}

// CreateTable 测试仓储：将新桌台追加到内存列表。
func (r *repo) CreateTable(_ context.Context, v model.DiningTable, _ string) error {
	r.tables = append(r.tables, v)
	return nil
}

// UpdateArea 测试仓储：按编号更新区域。
func (r *repo) UpdateArea(_ context.Context, v model.DiningArea, _ string) (*model.DiningArea, error) {
	for i := range r.areas {
		if r.areas[i].ID == v.ID {
			v.Status = r.areas[i].Status
			r.areas[i] = v
			updated := v
			return &updated, nil
		}
	}
	return nil, nil
}

// ReorderAreas 测试仓储：按给定顺序写回排序。
func (r *repo) ReorderAreas(_ context.Context, _, _ string, areaIDs []string, _ string) ([]model.DiningArea, error) {
	index := map[string]int{}
	for i := range r.areas {
		index[r.areas[i].ID] = i
	}
	out := make([]model.DiningArea, 0, len(areaIDs))
	for order, id := range areaIDs {
		i, ok := index[id]
		if !ok {
			return nil, nil
		}
		r.areas[i].SortOrder = order + 1
		out = append(out, r.areas[i])
	}
	return out, nil
}

// SetAreaStatus 测试仓储：区域内有开台时返回冲突。
func (r *repo) SetAreaStatus(_ context.Context, _, _, areaID string, status uint8, at time.Time, _ string) (*model.DiningArea, error) {
	for i := range r.areas {
		if r.areas[i].ID != areaID {
			continue
		}
		if status == model.DiningStatusDisabled {
			for _, table := range r.tables {
				if table.AreaID != areaID {
					continue
				}
				for _, session := range r.sessions {
					if session.TableID == table.ID && session.Status == model.DiningSessionOpen {
						return nil, gerror.NewCode(consts.CodeConflict, "区域内仍有已开台桌台，不能停用")
					}
				}
			}
		}
		r.areas[i].Status = status
		r.areas[i].UpdatedAt = at
		updated := r.areas[i]
		return &updated, nil
	}
	return nil, nil
}

// UpdateTable 测试仓储：更新桌台字段。
func (r *repo) UpdateTable(_ context.Context, v model.DiningTable, _ string) (*model.DiningTable, error) {
	for i := range r.tables {
		if r.tables[i].ID == v.ID {
			v.Status = r.tables[i].Status
			v.QrToken = r.tables[i].QrToken
			r.tables[i] = v
			updated := v
			return &updated, nil
		}
	}
	return nil, nil
}

// SetTableStatus 测试仓储：开台中拒绝停用。
func (r *repo) SetTableStatus(_ context.Context, _, _, tableID string, status uint8, at time.Time, _ string) (*model.DiningTable, error) {
	for i := range r.tables {
		if r.tables[i].ID != tableID {
			continue
		}
		if status == model.DiningStatusDisabled {
			for _, session := range r.sessions {
				if session.TableID == tableID && session.Status == model.DiningSessionOpen {
					return nil, gerror.NewCode(consts.CodeConflict, "桌台仍在开台，不能停用")
				}
			}
		}
		r.tables[i].Status = status
		r.tables[i].UpdatedAt = at
		updated := r.tables[i]
		return &updated, nil
	}
	return nil, nil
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

// TransferSession 测试仓储：把开放会话改挂到目标桌台。
func (r *repo) TransferSession(_ context.Context, _, _, id, targetTableID, _ string, _ time.Time) (*model.DiningSession, error) {
	s, ok := r.sessions[id]
	if !ok {
		return nil, nil
	}
	s.TableID = targetTableID
	r.sessions[id] = s
	return &s, nil
}

// MergeSession 测试仓储：关闭源会话并返回目标桌台的开放会话。
func (r *repo) MergeSession(_ context.Context, _, _, id, targetTableID, user, platformUser string, at time.Time) (*model.DiningSession, error) {
	source, ok := r.sessions[id]
	if !ok {
		return nil, nil
	}
	source.Status = model.DiningSessionClosed
	source.ClosedBy = user
	source.PlatformClosedBy = platformUser
	source.ClosedAt = &at
	r.sessions[id] = source
	for key, other := range r.sessions {
		if other.TableID == targetTableID && other.Status == model.DiningSessionOpen {
			other.GuestCount += source.GuestCount
			r.sessions[key] = other
			return &other, nil
		}
	}
	return nil, nil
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
	server.Group(apiBase, func(g *ghttp.RouterGroup) {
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
	if status, out := call(t, "GET", base+apiBase+"/stores/store-1/dining/areas", "", ""); status != 401 || out.Code != 10002 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	if status, out := call(t, "GET", base+apiBase+"/stores/store-1/dining/areas", "unselected", ""); status != 403 || out.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	if status, out := call(t, "GET", base+apiBase+"/stores/store-2/dining/areas", "x", ""); status != 403 || out.Code != 10003 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	status, out := call(t, "POST", base+apiBase+"/stores/store-1/dining/areas", "x", `{"code":"main","name":"Main"}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	var area model.DiningArea
	_ = json.Unmarshal(out.Data, &area)
	status, out = call(t, "POST", base+apiBase+"/stores/store-1/dining/tables", "x", `{"areaId":"`+area.ID+`","code":"T1","name":"Table 1","capacity":4}`)
	if status != 200 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	var table model.DiningTable
	_ = json.Unmarshal(out.Data, &table)
	status, out = call(t, "PUT", base+apiBase+"/stores/store-1/dining/areas/"+area.ID, "x", `{"code":"main","name":"大厅","sortOrder":2}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("更新区域失败：%d %#v", status, out)
	}
	status, out = call(t, "POST", base+apiBase+"/stores/store-1/dining/areas", "x", `{"code":"room","name":"包厢","sortOrder":1}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("创建第二个区域失败：%d %#v", status, out)
	}
	var second model.DiningArea
	_ = json.Unmarshal(out.Data, &second)
	status, out = call(t, "PUT", base+apiBase+"/stores/store-1/dining/area-order", "x", `{"areaIds":["`+second.ID+`","`+area.ID+`"]}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("排序失败：%d %#v", status, out)
	}
	status, out = call(t, "PUT", base+apiBase+"/stores/store-1/dining/tables/"+table.ID, "x", `{"areaId":"`+area.ID+`","code":"A01","name":"靠窗","capacity":6,"sortOrder":1}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("更新桌台失败：%d %#v", status, out)
	}
	status, out = call(t, "POST", base+apiBase+"/stores/store-1/dining/tables/"+table.ID+"/sessions", "x", `{"guestCount":2}`)
	if status != 200 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	var session model.DiningSession
	_ = json.Unmarshal(out.Data, &session)
	if session.ServiceMode != model.DiningServiceDineIn {
		t.Fatalf("未指定模式时应默认堂食：%+v", session)
	}
	status, out = call(t, "PUT", base+apiBase+"/stores/store-1/dining/tables/"+table.ID+"/status", "x", `{"status":2}`)
	if status != 409 || out.Code != consts.CodeConflict.Code() {
		t.Fatalf("开台中应禁止停用桌台：%d %#v", status, out)
	}
	status, out = call(t, "POST", base+apiBase+"/stores/store-1/dining/sessions/"+session.ID+"/close", "x", `{}`)
	if status != 200 {
		t.Fatalf("测试未通过：参数1=%d，参数2=%#v", status, out)
	}
	status, out = call(t, "PUT", base+apiBase+"/stores/store-1/dining/tables/"+table.ID+"/status", "x", `{"status":2}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("关台后应允许停用桌台：%d %#v", status, out)
	}
	status, out = call(t, "PUT", base+apiBase+"/stores/store-1/dining/areas/"+area.ID+"/status", "x", `{"status":2}`)
	if status != 200 || out.Code != 0 {
		t.Fatalf("应允许停用没有开台的区域：%d %#v", status, out)
	}
	status, _ = call(t, "GET", base+apiBase+"/stores/store-1/dining/tables?areaId="+area.ID, "x", "")
	if status != 200 {
		t.Fatalf("测试未通过：参数1=%d", status)
	}
}
