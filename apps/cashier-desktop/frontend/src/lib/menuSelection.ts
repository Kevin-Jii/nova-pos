import type { ItemSelection, MenuProduct, MenuSku, SaleComboSelection, SaleModifierSelection } from '../types/desktop'

/** 返回商品下当前可售的 SKU。 */
export function availableSkus(product: MenuProduct): MenuSku[] {
  return (product.skus ?? []).filter((sku) => sku.available)
}

/** 判断商品是否必须先选择规格、加料或套餐。 */
export function needsConfiguration(product: MenuProduct): boolean {
  if (availableSkus(product).length !== 1) return true
  if ((product.modifierGroups ?? []).length > 0) return true
  if (product.productType === 'combo' || (product.combo?.groups ?? []).length > 0) return true
  return false
}

/** 返回商品暂时不能售卖的原因；可以售卖时返回空字符串。 */
export function unavailableReason(product: MenuProduct): string {
  if (!availableSkus(product).length) return '当前不可售'
  if ((product.productType === 'combo' || product.combo) && !product.combo?.groups?.length && !product.combo?.items?.length) return '套餐未配置'
  const missingModifier = (product.modifierGroups ?? []).find((group) => group.minSelect > 0 && !(group.modifiers ?? []).length)
  if (missingModifier) return `${missingModifier.name}未配置可选项`
  return ''
}

/** 生成默认选择。简单商品可直接加入，套餐会带上默认选项。 */
export function defaultSelection(product: MenuProduct): ItemSelection | null {
  const skus = availableSkus(product)
  const sku = skus.find((item) => item.isDefault) ?? skus[0]
  if (!sku) return null
  return {
    skuId: sku.id,
    modifiers: [],
    combo: defaultCombo(product),
  }
}

/** 按规格值匹配唯一可售 SKU。 */
export function skuForSpecValues(product: MenuProduct, valueIds: string[]): MenuSku | null {
  const wanted = [...valueIds].sort()
  return availableSkus(product).find((sku) => {
    const actual = [...(sku.specValueIds ?? [])].sort()
    return actual.length === wanted.length && actual.every((id, index) => id === wanted[index])
  }) ?? null
}

/** 校验选择是否满足已发布菜单的规格、加料和套餐规则。 */
export function selectionError(product: MenuProduct, selection: ItemSelection): string {
  const sku = availableSkus(product).find((item) => item.id === selection.skuId)
  if (!sku) return '请选择可售规格'
  const modifierError = modifierErrorOf(product, selection.modifiers ?? [])
  if (modifierError) return modifierError
  return comboErrorOf(product, selection.combo ?? [])
}

/** 生成购物车行键，相同规格、加料和套餐合并数量。 */
export function selectionKey(selection: ItemSelection): string {
  const modifiers = [...(selection.modifiers ?? [])].sort(compareModifier)
  const combo = [...(selection.combo ?? [])].sort(compareCombo)
  return JSON.stringify({ skuId: selection.skuId, modifiers, combo })
}

/** 生成购物车里展示的规格、加料和套餐说明。 */
export function selectionSummary(product: MenuProduct, selection: ItemSelection): string {
  const parts: string[] = []
  const sku = (product.skus ?? []).find((item) => item.id === selection.skuId)
  for (const group of product.specGroups ?? []) {
    const value = (group.values ?? []).find((item) => (sku?.specValueIds ?? []).includes(item.id))
    if (value?.name) parts.push(value.name)
  }
  if (!parts.length && sku?.name && needsConfiguration(product)) parts.push(sku.name)
  for (const pick of selection.modifiers ?? []) {
    const modifier = (product.modifierGroups ?? []).flatMap((group) => group.modifiers ?? []).find((item) => item.id === pick.modifierId)
    if (modifier) parts.push(pick.quantity > 1 ? `${modifier.name}×${pick.quantity}` : modifier.name)
  }
  for (const pick of selection.combo ?? []) {
    const option = (product.combo?.groups ?? []).flatMap((group) => group.options ?? []).find((item) => item.id === pick.optionId)
    const name = option?.name || option?.productName
    if (name) parts.push(pick.quantity > 1 ? `${name}×${pick.quantity}` : name)
  }
  for (const item of product.combo?.items ?? []) {
    const name = item.productName || item.name
    if (name) parts.push(item.quantity > 1 ? `${name}×${item.quantity}` : name)
  }
  return parts.join(' · ')
}

function defaultCombo(product: MenuProduct): SaleComboSelection[] {
  const picks: SaleComboSelection[] = []
  for (const group of product.combo?.groups ?? []) {
    const defaults = (group.options ?? []).filter((option) => option.available && option.isDefault)
    let count = 0
    for (const option of defaults) {
      if (count >= group.maxSelect) break
      picks.push({ groupId: group.id, optionId: option.id, quantity: 1 })
      count += 1
    }
  }
  return picks
}

function modifierErrorOf(product: MenuProduct, picks: SaleModifierSelection[]): string {
  const groups = new Map((product.modifierGroups ?? []).map((group) => [group.id, group]))
  const seen = new Set<string>()
  const counts = new Map<string, number>()
  for (const pick of picks) {
    const group = groups.get(pick.groupId)
    if (!group) return '加料不适用于该商品'
    const modifier = (group.modifiers ?? []).find((item) => item.id === pick.modifierId)
    if (!modifier || pick.quantity < 1) return '加料选择无效'
    const key = `${pick.groupId}\0${pick.modifierId}`
    if (seen.has(key)) return '加料选项重复'
    seen.add(key)
    if (!group.allowRepeat && pick.quantity !== 1) return `${group.name}不能重复选择`
    counts.set(group.id, (counts.get(group.id) ?? 0) + pick.quantity)
  }
  for (const group of product.modifierGroups ?? []) {
    const count = counts.get(group.id) ?? 0
    if (count < group.minSelect || count > group.maxSelect) {
      return count < group.minSelect ? `请选择${group.name}` : `${group.name}最多选择 ${group.maxSelect} 项`
    }
  }
  return ''
}

function comboErrorOf(product: MenuProduct, picks: SaleComboSelection[]): string {
  const groups = product.combo?.groups ?? []
  if (!groups.length) return picks.length ? '该商品不是套餐' : ''
  const byId = new Map(groups.map((group) => [group.id, group]))
  const seen = new Set<string>()
  const counts = new Map<string, number>()
  for (const pick of picks) {
    const group = byId.get(pick.groupId)
    if (!group) return '套餐分组不适用于该商品'
    const option = (group.options ?? []).find((item) => item.id === pick.optionId)
    if (!option || !option.available || pick.quantity < 1) return '套餐选项不可售'
    const key = `${pick.groupId}\0${pick.optionId}`
    if (seen.has(key)) return '套餐选项重复'
    seen.add(key)
    counts.set(group.id, (counts.get(group.id) ?? 0) + pick.quantity)
  }
  for (const group of groups) {
    const count = counts.get(group.id) ?? 0
    if (count < group.minSelect || count > group.maxSelect) {
      return count < group.minSelect ? `请选择${group.name}` : `${group.name}最多选择 ${group.maxSelect} 项`
    }
  }
  return ''
}

function compareModifier(a: SaleModifierSelection, b: SaleModifierSelection) {
  return a.groupId === b.groupId ? a.modifierId.localeCompare(b.modifierId) : a.groupId.localeCompare(b.groupId)
}

function compareCombo(a: SaleComboSelection, b: SaleComboSelection) {
  return a.groupId === b.groupId ? a.optionId.localeCompare(b.optionId) : a.groupId.localeCompare(b.groupId)
}
