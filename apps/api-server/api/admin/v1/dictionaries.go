package v1

import (
	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

type ListDictionaryTypesReq struct {
	g.Meta   `path:"/api/v1/admin/dictionary-types" tags:"数据字典" method:"get" summary:"分页查询租户字典类型" security:"Bearer"`
	Keyword  string `json:"keyword" in:"query" v:"length:0,128"`
	Status   uint   `json:"status" in:"query" v:"in:0,1,2"`
	Page     int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListDictionaryTypesRes model.ManagedDictionaryTypePage

type GetDictionaryTypeReq struct {
	g.Meta `path:"/api/v1/admin/dictionary-types/{typeId}" tags:"数据字典" method:"get" summary:"获取租户字典类型详情" security:"Bearer"`
	TypeID string `json:"typeId" in:"path" v:"required|length:26,26"`
}
type GetDictionaryTypeRes model.ManagedDictionaryType

type CreateDictionaryTypeReq struct {
	g.Meta    `path:"/api/v1/admin/dictionary-types" tags:"数据字典" method:"post" summary:"创建租户字典类型" security:"Bearer"`
	Code      string `json:"code" v:"required|length:1,64"`
	Name      string `json:"name" v:"required|length:1,128"`
	SortOrder int    `json:"sortOrder"`
	Remark    string `json:"remark" v:"length:0,255"`
}
type CreateDictionaryTypeRes model.ManagedDictionaryType

type UpdateDictionaryTypeReq struct {
	g.Meta    `path:"/api/v1/admin/dictionary-types/{typeId}" tags:"数据字典" method:"put" summary:"更新租户字典类型" security:"Bearer"`
	TypeID    string `json:"typeId" in:"path" v:"required|length:26,26"`
	Name      string `json:"name" v:"required|length:1,128"`
	SortOrder int    `json:"sortOrder"`
	Remark    string `json:"remark" v:"length:0,255"`
}
type UpdateDictionaryTypeRes model.ManagedDictionaryType

type SetDictionaryTypeStatusReq struct {
	g.Meta `path:"/api/v1/admin/dictionary-types/{typeId}/status" tags:"数据字典" method:"put" summary:"启用或停用租户字典类型" security:"Bearer"`
	TypeID string `json:"typeId" in:"path" v:"required|length:26,26"`
	Status uint   `json:"status" v:"required|in:0,1"`
}
type SetDictionaryTypeStatusRes model.ManagedDictionaryType

type DeleteDictionaryTypeReq struct {
	g.Meta `path:"/api/v1/admin/dictionary-types/{typeId}" tags:"数据字典" method:"delete" summary:"删除租户字典类型" security:"Bearer"`
	TypeID string `json:"typeId" in:"path" v:"required|length:26,26"`
}
type DeleteDictionaryTypeRes struct{}

type ListDictionaryItemsReq struct {
	g.Meta   `path:"/api/v1/admin/dictionary-types/{typeId}/items" tags:"数据字典" method:"get" summary:"分页查询指定字典类型下的字典项" security:"Bearer"`
	TypeID   string `json:"typeId" in:"path" v:"required|length:26,26"`
	Keyword  string `json:"keyword" in:"query" v:"length:0,128"`
	Status   uint   `json:"status" in:"query" v:"in:0,1,2"`
	Page     int    `json:"page" in:"query" d:"1" v:"min:1"`
	PageSize int    `json:"pageSize" in:"query" d:"20" v:"between:1,100"`
}
type ListDictionaryItemsRes model.ManagedDictionaryItemPage

type GetDictionaryItemReq struct {
	g.Meta `path:"/api/v1/admin/dictionary-items/{itemId}" tags:"数据字典" method:"get" summary:"获取租户字典项详情" security:"Bearer"`
	ItemID string `json:"itemId" in:"path" v:"required|length:26,26"`
}
type GetDictionaryItemRes model.ManagedDictionaryItem

type CreateDictionaryItemReq struct {
	g.Meta    `path:"/api/v1/admin/dictionary-types/{typeId}/items" tags:"数据字典" method:"post" summary:"在指定字典类型下创建字典项" security:"Bearer"`
	TypeID    string `json:"typeId" in:"path" v:"required|length:26,26"`
	Code      string `json:"code" v:"required|length:1,64"`
	Name      string `json:"name" v:"required|length:1,128"`
	Value     string `json:"value" v:"length:0,255"`
	SortOrder int    `json:"sortOrder"`
	Remark    string `json:"remark" v:"length:0,255"`
}
type CreateDictionaryItemRes model.ManagedDictionaryItem

type UpdateDictionaryItemReq struct {
	g.Meta    `path:"/api/v1/admin/dictionary-items/{itemId}" tags:"数据字典" method:"put" summary:"更新租户字典项" security:"Bearer"`
	ItemID    string `json:"itemId" in:"path" v:"required|length:26,26"`
	Name      string `json:"name" v:"required|length:1,128"`
	Value     string `json:"value" v:"length:0,255"`
	SortOrder int    `json:"sortOrder"`
	Remark    string `json:"remark" v:"length:0,255"`
}
type UpdateDictionaryItemRes model.ManagedDictionaryItem

type SetDictionaryItemStatusReq struct {
	g.Meta `path:"/api/v1/admin/dictionary-items/{itemId}/status" tags:"数据字典" method:"put" summary:"启用或停用租户字典项" security:"Bearer"`
	ItemID string `json:"itemId" in:"path" v:"required|length:26,26"`
	Status uint   `json:"status" v:"required|in:0,1"`
}
type SetDictionaryItemStatusRes model.ManagedDictionaryItem

type DeleteDictionaryItemReq struct {
	g.Meta `path:"/api/v1/admin/dictionary-items/{itemId}" tags:"数据字典" method:"delete" summary:"删除租户字典项" security:"Bearer"`
	ItemID string `json:"itemId" in:"path" v:"required|length:26,26"`
}
type DeleteDictionaryItemRes struct{}
