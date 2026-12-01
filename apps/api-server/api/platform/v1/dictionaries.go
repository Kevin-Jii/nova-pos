package v1

import (
	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

type ListTenantDictionaryTypesReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/dictionary-types" tags:"平台数据字典" method:"get" summary:"分页查询目标租户字典类型" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	Keyword  string `json:"keyword" in:"query" v:"length:0,128"`
	Status   uint   `json:"status" in:"query" v:"in:0,1,2"`
	Page     int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListTenantDictionaryTypesRes model.ManagedDictionaryTypePage

type GetTenantDictionaryTypeReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/dictionary-types/{typeId}" tags:"平台数据字典" method:"get" summary:"获取目标租户字典类型详情" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	TypeID   string `json:"typeId" in:"path" v:"required|length:26,26"`
}
type GetTenantDictionaryTypeRes model.ManagedDictionaryType

type CreateTenantDictionaryTypeReq struct {
	g.Meta    `path:"/api/v1/platform/tenants/{tenantId}/dictionary-types" tags:"平台数据字典" method:"post" summary:"在目标租户下创建字典类型" security:"PlatformBearer"`
	TenantID  string `json:"tenantId" in:"path" v:"required|length:26,26"`
	Code      string `json:"code" v:"required|length:1,64"`
	Name      string `json:"name" v:"required|length:1,128"`
	SortOrder int    `json:"sortOrder"`
	Remark    string `json:"remark" v:"length:0,255"`
}
type CreateTenantDictionaryTypeRes model.ManagedDictionaryType

type UpdateTenantDictionaryTypeReq struct {
	g.Meta    `path:"/api/v1/platform/tenants/{tenantId}/dictionary-types/{typeId}" tags:"平台数据字典" method:"put" summary:"更新目标租户字典类型" security:"PlatformBearer"`
	TenantID  string `json:"tenantId" in:"path" v:"required|length:26,26"`
	TypeID    string `json:"typeId" in:"path" v:"required|length:26,26"`
	Name      string `json:"name" v:"required|length:1,128"`
	SortOrder int    `json:"sortOrder"`
	Remark    string `json:"remark" v:"length:0,255"`
}
type UpdateTenantDictionaryTypeRes model.ManagedDictionaryType

type SetTenantDictionaryTypeStatusReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/dictionary-types/{typeId}/status" tags:"平台数据字典" method:"put" summary:"启用或停用目标租户字典类型" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	TypeID   string `json:"typeId" in:"path" v:"required|length:26,26"`
	Status   uint   `json:"status" v:"required|in:0,1"`
}
type SetTenantDictionaryTypeStatusRes model.ManagedDictionaryType

type DeleteTenantDictionaryTypeReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/dictionary-types/{typeId}" tags:"平台数据字典" method:"delete" summary:"删除目标租户字典类型" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	TypeID   string `json:"typeId" in:"path" v:"required|length:26,26"`
}
type DeleteTenantDictionaryTypeRes struct{}

type ListTenantDictionaryItemsReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/dictionary-types/{typeId}/items" tags:"平台数据字典" method:"get" summary:"分页查询目标租户指定字典类型下的字典项" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	TypeID   string `json:"typeId" in:"path" v:"required|length:26,26"`
	Keyword  string `json:"keyword" in:"query" v:"length:0,128"`
	Status   uint   `json:"status" in:"query" v:"in:0,1,2"`
	Page     int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListTenantDictionaryItemsRes model.ManagedDictionaryItemPage

type GetTenantDictionaryItemReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/dictionary-items/{itemId}" tags:"平台数据字典" method:"get" summary:"获取目标租户字典项详情" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	ItemID   string `json:"itemId" in:"path" v:"required|length:26,26"`
}
type GetTenantDictionaryItemRes model.ManagedDictionaryItem

type CreateTenantDictionaryItemReq struct {
	g.Meta    `path:"/api/v1/platform/tenants/{tenantId}/dictionary-types/{typeId}/items" tags:"平台数据字典" method:"post" summary:"在目标租户指定字典类型下创建字典项" security:"PlatformBearer"`
	TenantID  string `json:"tenantId" in:"path" v:"required|length:26,26"`
	TypeID    string `json:"typeId" in:"path" v:"required|length:26,26"`
	Code      string `json:"code" v:"required|length:1,64"`
	Name      string `json:"name" v:"required|length:1,128"`
	Value     string `json:"value" v:"length:0,255"`
	SortOrder int    `json:"sortOrder"`
	Remark    string `json:"remark" v:"length:0,255"`
}
type CreateTenantDictionaryItemRes model.ManagedDictionaryItem

type UpdateTenantDictionaryItemReq struct {
	g.Meta    `path:"/api/v1/platform/tenants/{tenantId}/dictionary-items/{itemId}" tags:"平台数据字典" method:"put" summary:"更新目标租户字典项" security:"PlatformBearer"`
	TenantID  string `json:"tenantId" in:"path" v:"required|length:26,26"`
	ItemID    string `json:"itemId" in:"path" v:"required|length:26,26"`
	Name      string `json:"name" v:"required|length:1,128"`
	Value     string `json:"value" v:"length:0,255"`
	SortOrder int    `json:"sortOrder"`
	Remark    string `json:"remark" v:"length:0,255"`
}
type UpdateTenantDictionaryItemRes model.ManagedDictionaryItem

type SetTenantDictionaryItemStatusReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/dictionary-items/{itemId}/status" tags:"平台数据字典" method:"put" summary:"启用或停用目标租户字典项" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	ItemID   string `json:"itemId" in:"path" v:"required|length:26,26"`
	Status   uint   `json:"status" v:"required|in:0,1"`
}
type SetTenantDictionaryItemStatusRes model.ManagedDictionaryItem

type DeleteTenantDictionaryItemReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/dictionary-items/{itemId}" tags:"平台数据字典" method:"delete" summary:"删除目标租户字典项" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	ItemID   string `json:"itemId" in:"path" v:"required|length:26,26"`
}
type DeleteTenantDictionaryItemRes struct{}

type GetTenantDictionaryReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/dictionaries/{typeCode}" tags:"平台数据字典查询" method:"get" summary:"按类型编码查询目标租户的单个启用字典" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	TypeCode string `json:"typeCode" in:"path" v:"required|length:1,64"`
}
type GetTenantDictionaryRes model.DictionaryLookup

type ListTenantDictionariesReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/dictionaries" tags:"平台数据字典查询" method:"get" summary:"按多个类型编码批量查询目标租户的启用字典" security:"PlatformBearer"`
	TenantID string `json:"tenantId" in:"path" v:"required|length:26,26"`
	Codes    string `json:"codes" in:"query" v:"required|length:1,2048"`
}
type ListTenantDictionariesRes model.DictionaryLookupMap

type QueryTenantDictionariesReq struct {
	g.Meta   `path:"/api/v1/platform/tenants/{tenantId}/dictionaries/query" tags:"平台数据字典查询" method:"post" summary:"以请求体传入多个类型编码批量查询目标租户的启用字典" security:"PlatformBearer"`
	TenantID string   `json:"tenantId" in:"path" v:"required|length:26,26"`
	Codes    []string `json:"codes" v:"required"`
}
type QueryTenantDictionariesRes model.DictionaryLookupMap
