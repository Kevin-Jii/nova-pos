package model

// PublicMenu 是顾客端（小程序）公开菜单：由已发布菜单快照映射而来，字段与小程序
// api/types.ts 的 PublishedMenu 契约一致。价格一律为服务端快照价（分），前端只展示。
type PublicMenu struct {
	Store      PublicBrief          `json:"store"`
	Version    string               `json:"version"`
	Categories []PublicMenuCategory `json:"categories"`
	Products   []PublicMenuProduct  `json:"products"`
}

// PublicBrief 是公开接口中的门店简要信息。
type PublicBrief struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type PublicMenuCategory struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Sort int    `json:"sort"`
}

type PublicMenuProduct struct {
	ID             string                    `json:"id"`
	Name           string                    `json:"name"`
	CategoryID     string                    `json:"categoryId"`
	Type           string                    `json:"type"` // single / combo
	SKUs           []PublicMenuSKU           `json:"skus"`
	SpecGroups     []PublicMenuSpecGroup     `json:"specGroups"`
	ModifierGroups []PublicMenuModifierGroup `json:"modifierGroups"`
	ComboItems     []PublicMenuComboItem     `json:"comboItems,omitempty"`
	SoldOut        bool                      `json:"soldOut,omitempty"`
}

type PublicMenuSKU struct {
	ID            string   `json:"id"`
	Name          string   `json:"name"`
	UnitName      string   `json:"unitName,omitempty"`
	QuantityValue *float64 `json:"quantityValue,omitempty"`
	Price         int64    `json:"price"`
	Stock         *float64 `json:"stock,omitempty"`
	IsDefault     bool     `json:"isDefault,omitempty"`
	Available     bool     `json:"available"`
}

type PublicMenuSpecGroup struct {
	ID       string                 `json:"id"`
	Name     string                 `json:"name"`
	Required bool                   `json:"required"`
	Options  []PublicMenuSpecOption `json:"options"`
}

type PublicMenuSpecOption struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type PublicMenuModifierGroup struct {
	ID        string               `json:"id"`
	Name      string               `json:"name"`
	MaxSelect uint                 `json:"maxSelect,omitempty"`
	Items     []PublicMenuModifier `json:"items"`
}

type PublicMenuModifier struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Price int64  `json:"price"`
}

type PublicMenuComboItem struct {
	ProductName string `json:"productName"`
	SKUName     string `json:"skuName"`
	Qty         uint   `json:"qty"`
}
