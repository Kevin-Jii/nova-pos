package v1

import (
	"api-server/internal/model"
	"github.com/gogf/gf/v2/frame/g"
)

type ListAreasReq struct {
	g.Meta  `path:"/api/v1/stores/{storeId}/dining/areas" tags:"Dining" method:"get" summary:"List dining areas" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
}
type ListAreasRes struct {
	Items []model.DiningArea `json:"items"`
}
type CreateAreaReq struct {
	g.Meta    `path:"/api/v1/stores/{storeId}/dining/areas" tags:"Dining" method:"post" summary:"Create dining area" security:"Bearer"`
	StoreID   string `json:"storeId" in:"path" v:"required|length:1,26"`
	Code      string `json:"code" v:"required|length:1,64"`
	Name      string `json:"name" v:"required|length:1,128"`
	SortOrder int    `json:"sortOrder"`
}
type CreateAreaRes model.DiningArea

type ListTablesReq struct {
	g.Meta  `path:"/api/v1/stores/{storeId}/dining/tables" tags:"Dining" method:"get" summary:"List dining tables and occupancy" security:"Bearer"`
	StoreID string `json:"storeId" in:"path" v:"required|length:1,26"`
	AreaID  string `json:"areaId" in:"query" v:"length:0,26"`
}
type ListTablesRes struct {
	Items []model.DiningTable `json:"items"`
}
type CreateTableReq struct {
	g.Meta    `path:"/api/v1/stores/{storeId}/dining/tables" tags:"Dining" method:"post" summary:"Create dining table" security:"Bearer"`
	StoreID   string `json:"storeId" in:"path" v:"required|length:1,26"`
	AreaID    string `json:"areaId" v:"required|length:1,26"`
	Code      string `json:"code" v:"required|length:1,64"`
	Name      string `json:"name" v:"required|length:1,128"`
	Capacity  uint   `json:"capacity" v:"required|min:1|max:65535"`
	SortOrder int    `json:"sortOrder"`
}
type CreateTableRes model.DiningTable

type OpenSessionReq struct {
	g.Meta     `path:"/api/v1/stores/{storeId}/dining/tables/{tableId}/sessions" tags:"Dining" method:"post" summary:"Open dining session" security:"Bearer"`
	StoreID    string `json:"storeId" in:"path" v:"required|length:1,26"`
	TableID    string `json:"tableId" in:"path" v:"required|length:1,26"`
	GuestCount uint   `json:"guestCount" v:"required|min:1|max:65535"`
	Note       string `json:"note" v:"length:0,500"`
}
type OpenSessionRes model.DiningSession
type CloseSessionReq struct {
	g.Meta    `path:"/api/v1/stores/{storeId}/dining/sessions/{sessionId}/close" tags:"Dining" method:"post" summary:"Close dining session" security:"Bearer"`
	StoreID   string `json:"storeId" in:"path" v:"required|length:1,26"`
	SessionID string `json:"sessionId" in:"path" v:"required|length:1,26"`
}
type CloseSessionRes model.DiningSession
