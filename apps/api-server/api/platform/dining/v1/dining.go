package v1

import (
	"api-server/internal/model"
	"github.com/gogf/gf/v2/frame/g"
)

type ListAreasReq struct {
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/dining/areas" tags:"堂食管理" method:"get" summary:"查询就餐区域" security:"Bearer"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:1,26"`
}
type ListAreasRes struct {
	Items []model.DiningArea `json:"items"`
}
type CreateAreaReq struct {
	TenantID  string `json:"tenantId" in:"path" v:"required|length:26,26"`
	g.Meta    `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/dining/areas" tags:"堂食管理" method:"post" summary:"创建就餐区域" security:"Bearer"`
	StoreID   string `json:"storeId" in:"path" v:"required|length:1,26"`
	Code      string `json:"code" v:"required|length:1,64"`
	Name      string `json:"name" v:"required|length:1,128"`
	SortOrder int    `json:"sortOrder"`
}
type CreateAreaRes model.DiningArea

type ListTablesReq struct {
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/dining/tables" tags:"堂食管理" method:"get" summary:"查询餐桌及占用状态" security:"Bearer"`
	StoreID  string `json:"storeId" in:"path" v:"required|length:1,26"`
	AreaID   string `json:"areaId" in:"query" v:"length:0,26"`
}
type ListTablesRes struct {
	Items []model.DiningTable `json:"items"`
}
type CreateTableReq struct {
	TenantID  string `json:"tenantId" in:"path" v:"required|length:26,26"`
	g.Meta    `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/dining/tables" tags:"堂食管理" method:"post" summary:"创建餐桌" security:"Bearer"`
	StoreID   string `json:"storeId" in:"path" v:"required|length:1,26"`
	AreaID    string `json:"areaId" v:"length:0,26"`
	Code      string `json:"code" v:"length:0,64"`
	Name      string `json:"name" v:"length:0,128"`
	Kind      string `json:"kind" v:"length:0,16"`
	Capacity  uint   `json:"capacity" v:"required|min:1|max:65535"`
	SortOrder int    `json:"sortOrder"`
}
type CreateTableRes model.DiningTable

type OpenSessionReq struct {
	TenantID    string `json:"tenantId" in:"path" v:"required|length:26,26"`
	g.Meta      `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/dining/tables/{tableId}/sessions" tags:"堂食管理" method:"post" summary:"开台" security:"Bearer"`
	StoreID     string `json:"storeId" in:"path" v:"required|length:1,26"`
	TableID     string `json:"tableId" in:"path" v:"required|length:1,26"`
	GuestCount  uint   `json:"guestCount" v:"required|min:1|max:65535"`
	ServiceMode string `json:"serviceMode" v:"length:0,16"`
	Note        string `json:"note" v:"length:0,500"`
}
type OpenSessionRes model.DiningSession
type CloseSessionReq struct {
	TenantID  string `json:"tenantId" in:"path" v:"required|length:26,26"`
	g.Meta    `path:"/api/v1/platform/tenants/{tenantId}/stores/{storeId}/dining/sessions/{sessionId}/close" tags:"堂食管理" method:"post" summary:"关台" security:"Bearer"`
	StoreID   string `json:"storeId" in:"path" v:"required|length:1,26"`
	SessionID string `json:"sessionId" in:"path" v:"required|length:1,26"`
}
type CloseSessionRes model.DiningSession
