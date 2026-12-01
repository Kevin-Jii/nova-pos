package v1

import (
	"api-server/internal/model"

	"github.com/gogf/gf/v2/frame/g"
)

type GetDictionaryReq struct {
	g.Meta   `path:"/api/v1/dictionaries/{typeCode}" tags:"数据字典查询" method:"get" summary:"按类型编码查询单个启用字典" security:"Bearer"`
	TypeCode string `json:"typeCode" in:"path" v:"required|length:1,64"`
}
type GetDictionaryRes model.DictionaryLookup

type ListDictionariesReq struct {
	g.Meta `path:"/api/v1/dictionaries" tags:"数据字典查询" method:"get" summary:"按多个类型编码批量查询启用字典" security:"Bearer"`
	Codes  string `json:"codes" in:"query" v:"required|length:1,2048"`
}
type ListDictionariesRes model.DictionaryLookupMap

type QueryDictionariesReq struct {
	g.Meta `path:"/api/v1/dictionaries/query" tags:"数据字典查询" method:"post" summary:"以请求体传入多个类型编码批量查询启用字典" security:"Bearer"`
	Codes  []string `json:"codes" v:"required"`
}
type QueryDictionariesRes model.DictionaryLookupMap
