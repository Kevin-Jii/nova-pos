package dictionary

import (
	dictionaryAPI "api-server/api/dictionary"
	"api-server/internal/service/identity"
)

type ControllerV1 struct {
	dictionaries *identity.DictionaryManagementService
}

// NewV1 构造数据字典查询 v1 控制器，注入字典服务。
func NewV1(dictionaries *identity.DictionaryManagementService) *ControllerV1 {
	return &ControllerV1{dictionaries: dictionaries}
}

var _ dictionaryAPI.IDictionaryV1 = (*ControllerV1)(nil)
