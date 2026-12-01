package dictionary

import (
	"context"

	"api-server/api/dictionary/v1"
)

type IDictionaryV1 interface {
	// GetDictionary 按类型编码查询单个启用字典及其启用项。
	GetDictionary(context.Context, *v1.GetDictionaryReq) (*v1.GetDictionaryRes, error)
	// ListDictionaries 按多个类型编码批量查询启用字典及其启用项。
	ListDictionaries(context.Context, *v1.ListDictionariesReq) (*v1.ListDictionariesRes, error)
	// QueryDictionaries 以请求体传入多个类型编码，批量查询启用字典及其启用项。
	QueryDictionaries(context.Context, *v1.QueryDictionariesReq) (*v1.QueryDictionariesRes, error)
}
