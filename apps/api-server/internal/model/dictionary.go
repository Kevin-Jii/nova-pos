package model

import "time"

// ManagedDictionaryType 表示租户数据字典类型。
type ManagedDictionaryType struct {
	ID        string    `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	SortOrder int       `json:"sortOrder"`
	Status    uint      `json:"status"`
	Remark    string    `json:"remark,omitempty"`
	ItemCount int       `json:"itemCount"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ManagedDictionaryTypePage 表示字典类型的分页列表。
type ManagedDictionaryTypePage struct {
	Items    []ManagedDictionaryType `json:"items"`
	Page     int                     `json:"page"`
	PageSize int                     `json:"pageSize"`
	Total    int                     `json:"total"`
}

// ManagedDictionaryItem 表示某个字典类型下的字典项。
type ManagedDictionaryItem struct {
	ID        string    `json:"id"`
	TypeID    string    `json:"typeId"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Value     string    `json:"value,omitempty"`
	SortOrder int       `json:"sortOrder"`
	Status    uint      `json:"status"`
	Remark    string    `json:"remark,omitempty"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ManagedDictionaryItemPage 表示字典项的分页列表。
type ManagedDictionaryItemPage struct {
	Items    []ManagedDictionaryItem `json:"items"`
	Page     int                     `json:"page"`
	PageSize int                     `json:"pageSize"`
	Total    int                     `json:"total"`
}

// DictionaryLookup 表示按类型编码查询到的单个字典及其启用项。
type DictionaryLookup struct {
	Type  ManagedDictionaryType   `json:"type"`
	Items []ManagedDictionaryItem `json:"items"`
}

// DictionaryLookupMap 表示按多个类型编码批量查询到的字典映射。
type DictionaryLookupMap struct {
	Items map[string]DictionaryLookup `json:"items"`
}
