package order

import (
	"fmt"
	"strings"

	"api-server/internal/model"
)

// FormatSelectionSummary 把规格、加料和套餐快照格式化成收银可读的一行说明。
func FormatSelectionSummary(specs []model.OrderItemSpec, modifiers []model.OrderItemModifierGroup, combos []model.OrderItemComboGroup) string {
	parts := make([]string, 0)
	for _, spec := range specs {
		if name := strings.TrimSpace(spec.ValueName); name != "" {
			parts = append(parts, name)
		}
	}
	for _, group := range modifiers {
		for _, selection := range group.Selections {
			if name := strings.TrimSpace(selection.Name); name != "" {
				parts = append(parts, formatSelectionQuantity(name, selection.Quantity))
			}
		}
	}
	for _, group := range combos {
		for _, selection := range group.Selections {
			name := strings.TrimSpace(selection.SKUName)
			if name == "" {
				name = strings.TrimSpace(selection.ProductName)
			}
			if name != "" {
				parts = append(parts, formatSelectionQuantity(name, selection.Quantity))
			}
		}
	}
	return strings.Join(parts, " · ")
}

func formatSelectionQuantity(name string, quantity uint) string {
	if quantity > 1 {
		return fmt.Sprintf("%s×%d", name, quantity)
	}
	return name
}
