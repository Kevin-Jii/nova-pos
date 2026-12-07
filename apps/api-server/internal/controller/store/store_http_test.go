package store

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"testing"

	"api-server/internal/model"
	"api-server/internal/service/identity"
	appMiddleware "api-server/internal/service/middleware"
	storeService "api-server/internal/service/store"

	"github.com/gogf/gf/v2/net/ghttp"
)

// apiBase 是测试服务器挂载的接口根路径，与生产路由分组（.env 的 NOVA_API_PREFIX + NOVA_API_VERSION）保持一致。
const apiBase = "/nova/pos/v1"

type storeAuthn struct{}

// Authenticate 测试用认证：有效令牌返回固定用户；token 为 unselected 时表示未选门店。
func (storeAuthn) Authenticate(_ context.Context, token string) (*identity.AccessClaims, error) {
	claims := &identity.AccessClaims{TenantID: "tenant-1", UserID: "user-1", StoreID: "store-1"}
	if token == "unselected" {
		claims.StoreID = ""
	}
	return claims, nil
}

type storeAuthz struct{ permissions []string }

// GetAuthorization 测试用授权：返回预设权限和 store-1 范围。
func (a storeAuthz) GetAuthorization(context.Context, string, string) (identity.Authorization, error) {
	return identity.Authorization{Permissions: a.permissions, Stores: []model.StoreScope{{StoreID: "store-1"}}}, nil
}

type storeRepo struct {
	store      *model.StoreSettings
	requestIDs []string
}

// GetStore 测试仓储：返回当前内存中的门店设置副本。
func (r *storeRepo) GetStore(context.Context, string, string) (*model.StoreSettings, error) {
	if r.store == nil {
		return nil, nil
	}
	copy := *r.store
	return &copy, nil
}

// UpdateStore 测试仓储：按输入更新内存中的门店设置并记录请求 ID。
func (r *storeRepo) UpdateStore(_ context.Context, _, _, _ string, in model.StoreSettings, requestID string) (*model.StoreSettings, error) {
	if r.store == nil {
		return nil, nil
	}
	r.store.Name = in.Name
	r.store.Timezone = in.Timezone
	r.store.BusinessDayCutoff = in.BusinessDayCutoff
	r.store.BusinessHoursStart = in.BusinessHoursStart
	r.store.BusinessHoursEnd = in.BusinessHoursEnd
	r.store.ServiceChargeRateBasisPoints = in.ServiceChargeRateBasisPoints
	r.store.PackagingFeeAmount = in.PackagingFeeAmount
	r.store.RoundingMode = in.RoundingMode
	r.store.RefundApprovalRequired = in.RefundApprovalRequired
	r.requestIDs = append(r.requestIDs, requestID)
	copy := *r.store
	return &copy, nil
}

// SetStoreStatus 测试仓储：更新内存中的门店状态并记录请求 ID。
func (r *storeRepo) SetStoreStatus(_ context.Context, _, _, _ string, status uint, requestID string) (*model.StoreSettings, error) {
	if r.store == nil {
		return nil, nil
	}
	r.store.Status = status
	r.requestIDs = append(r.requestIDs, requestID)
	copy := *r.store
	return &copy, nil
}

type storeEnvelope struct {
	Code int             `json:"code"`
	Data json.RawMessage `json:"data"`
}

// storeCall 测试辅助：发起门店 HTTP 请求并解析统一响应信封。
func storeCall(t *testing.T, method, url, token, requestID, body string) (int, storeEnvelope) {
	t.Helper()
	req, _ := http.NewRequest(method, url, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if requestID != "" {
		req.Header.Set("X-Request-ID", requestID)
	}
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer res.Body.Close()
	encoded, _ := io.ReadAll(res.Body)
	var out storeEnvelope
	if err = json.Unmarshal(encoded, &out); err != nil {
		t.Fatalf("测试未通过：参数1=%s，参数2=%v", encoded, err)
	}
	return res.StatusCode, out
}

// TestStoreSettingsHTTPRequiresSelectedStoreAndPermissions 验证门店设置接口要求登录、已选门店，并校验读写权限。
func TestStoreSettingsHTTPRequiresSelectedStoreAndPermissions(t *testing.T) {
	repo := &storeRepo{store: &model.StoreSettings{
		ID: "store-1", TenantID: "tenant-1", Code: "17339669", Name: "默认门店",
		Timezone: "Asia/Shanghai", BusinessDayCutoff: "04:00:00", BusinessHoursStart: "10:00:00", BusinessHoursEnd: "22:00:00", Status: 1,
	}}
	svc, err := storeService.NewService(repo, storeAuthz{permissions: []string{storeService.PermissionStoreRead, storeService.PermissionStoreUpdate, storeService.PermissionStoreDisable}})
	if err != nil {
		t.Fatal(err)
	}
	server := ghttp.GetServer("store-settings-http-test")
	server.SetPort(0)
	server.SetDumpRouterMap(false)
	server.Use(appMiddleware.RequestContext, appMiddleware.HandlerResponse)
	server.Group(apiBase, func(group *ghttp.RouterGroup) {
		group.Group("/", func(protected *ghttp.RouterGroup) {
			protected.Middleware(appMiddleware.Authenticator(storeAuthn{}))
			protected.Bind(NewV1(svc))
		})
	})
	if err = server.Start(); err != nil {
		t.Fatal(err)
	}
	defer server.Shutdown()
	base := "http://127.0.0.1:" + strconv.Itoa(server.GetListenedPort())
	if status, out := storeCall(t, "GET", base+apiBase+"/stores/store-1/settings", "", "", ""); status != 401 || out.Code != 10002 {
		t.Fatalf("未登录：%d %#v", status, out)
	}
	if status, out := storeCall(t, "GET", base+apiBase+"/stores/store-1/settings", "unselected", "", ""); status != 403 || out.Code != 10003 {
		t.Fatalf("未选门店：%d %#v", status, out)
	}
	if status, out := storeCall(t, "GET", base+apiBase+"/stores/store-2/settings", "selected", "", ""); status != 403 || out.Code != 10003 {
		t.Fatalf("跨门店：%d %#v", status, out)
	}
	status, out := storeCall(t, "GET", base+apiBase+"/stores/store-1/settings", "selected", "", "")
	if status != 200 || out.Code != 0 {
		t.Fatalf("查询失败：%d %#v", status, out)
	}
	status, out = storeCall(t, "PUT", base+apiBase+"/stores/store-1/settings", "selected", "req-store-1", `{"name":"旗舰店","timezone":"Asia/Shanghai","businessDayCutoff":"05:30","businessHoursStart":"09:00","businessHoursEnd":"23:00","serviceChargeRateBasisPoints":1000,"packagingFeeAmount":200,"roundingMode":"round_down_to_yuan","refundApprovalRequired":false}`)
	if status != 200 || out.Code != 0 || repo.store.Name != "旗舰店" || repo.store.BusinessDayCutoff != "05:30:00" || repo.store.ServiceChargeRateBasisPoints != 1000 || repo.store.PackagingFeeAmount != 200 || repo.store.RoundingMode != model.StoreRoundingModeRoundDownToYuan || repo.store.RefundApprovalRequired {
		t.Fatalf("更新失败：%d %#v store=%+v", status, out, repo.store)
	}
	status, out = storeCall(t, "PUT", base+apiBase+"/stores/store-1/status", "selected", "req-status-1", `{"status":2}`)
	if status != 200 || out.Code != 0 || repo.store.Status != 2 {
		t.Fatalf("停用失败：%d %#v store=%+v", status, out, repo.store)
	}
}
