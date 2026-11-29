import type { ThemeTokens } from './types'

/** Maps ThemeTokens fields to the CSS custom properties Tailwind already consumes. */
export const THEME_CSS_VAR_NAMES = {
  background: '--background',
  surface: '--surface',
  surfaceSecondary: '--surface-secondary',
  textPrimary: '--text-primary',
  textSecondary: '--text-secondary',
  textMuted: '--text-muted',
  textPlaceholder: '--text-placeholder',
  border: '--border',
  borderStrong: '--border-strong',
  primary: '--primary',
  primaryHover: '--primary-hover',
  primaryActive: '--primary-active',
  primarySubtle: '--primary-subtle',
  success: '--success',
  successBg: '--success-bg',
  warning: '--warning',
  warningBg: '--warning-bg',
  danger: '--danger',
  dangerBg: '--danger-bg',
  info: '--info',
  infoBg: '--info-bg',
  discount: '--discount',
  discountBg: '--discount-bg',
  overlay: '--overlay',
  shadowCard: '--shadow-card',
  shadowDropdown: '--shadow-dropdown',
} as const

/** 生成与 shadcn 兼容的 CSS 变量声明。 */
export function shadcnCompatibilityDeclarations(theme: ThemeTokens): string {
  const colors = theme.colors
  const rows: Array<[string, string]> = [
    ['--foreground', colors.textPrimary],
    ['--card', colors.surface],
    ['--card-foreground', colors.textPrimary],
    ['--popover', colors.surface],
    ['--popover-foreground', colors.textPrimary],
    ['--primary-foreground', '#FFFFFF'],
    ['--secondary', colors.surfaceSecondary],
    ['--secondary-foreground', colors.textPrimary],
    ['--muted', colors.surfaceSecondary],
    ['--muted-foreground', colors.textMuted],
    ['--accent', colors.primarySubtle],
    ['--accent-foreground', colors.textPrimary],
    ['--destructive', colors.danger],
    ['--destructive-foreground', '#FFFFFF'],
    ['--input', colors.border],
    ['--ring', 'var(--nova-brand-400)'],
    ['--radius', 'var(--radius-md)'],
  ]
  return rows.map(([name, value]) => `  ${name}: ${value};`).join('\n')
}

/** 把主题令牌转换为 CSS 变量声明。 */
export function themeTokensToDeclarations(theme: ThemeTokens): string {
  const rows: Array<[string, string]> = [
    [THEME_CSS_VAR_NAMES.background, theme.colors.background],
    [THEME_CSS_VAR_NAMES.surface, theme.colors.surface],
    [THEME_CSS_VAR_NAMES.surfaceSecondary, theme.colors.surfaceSecondary],
    [THEME_CSS_VAR_NAMES.textPrimary, theme.colors.textPrimary],
    [THEME_CSS_VAR_NAMES.textSecondary, theme.colors.textSecondary],
    [THEME_CSS_VAR_NAMES.textMuted, theme.colors.textMuted],
    [THEME_CSS_VAR_NAMES.textPlaceholder, theme.colors.textPlaceholder],
    [THEME_CSS_VAR_NAMES.border, theme.colors.border],
    [THEME_CSS_VAR_NAMES.borderStrong, theme.colors.borderStrong],
    [THEME_CSS_VAR_NAMES.primary, theme.colors.primary],
    [THEME_CSS_VAR_NAMES.primaryHover, theme.colors.primaryHover],
    [THEME_CSS_VAR_NAMES.primaryActive, theme.colors.primaryActive],
    [THEME_CSS_VAR_NAMES.primarySubtle, theme.colors.primarySubtle],
    [THEME_CSS_VAR_NAMES.success, theme.colors.success],
    [THEME_CSS_VAR_NAMES.successBg, theme.colors.successBg],
    [THEME_CSS_VAR_NAMES.warning, theme.colors.warning],
    [THEME_CSS_VAR_NAMES.warningBg, theme.colors.warningBg],
    [THEME_CSS_VAR_NAMES.danger, theme.colors.danger],
    [THEME_CSS_VAR_NAMES.dangerBg, theme.colors.dangerBg],
    [THEME_CSS_VAR_NAMES.info, theme.colors.info],
    [THEME_CSS_VAR_NAMES.infoBg, theme.colors.infoBg],
    [THEME_CSS_VAR_NAMES.discount, theme.colors.discount],
    [THEME_CSS_VAR_NAMES.discountBg, theme.colors.discountBg],
    [THEME_CSS_VAR_NAMES.overlay, theme.colors.overlay],
    [THEME_CSS_VAR_NAMES.shadowCard, theme.shadows.card],
    [THEME_CSS_VAR_NAMES.shadowDropdown, theme.shadows.dropdown],
  ]
  const core = rows.map(([name, value]) => `  ${name}: ${value};`).join('\n')
  return `${core}\n${shadcnCompatibilityDeclarations(theme)}`
}

/** 返回指定主题的 CSS 选择器。 */
export function themeSelector(id: string, isDefault = false): string {
  const selectors = [`[data-theme="${id}"]`, `.theme-${id}`]
  if (isDefault) selectors.unshift(':root')
  return selectors.join(',\n')
}

/** 把主题转换为完整的 CSS 规则。 */
export function themeToCssRule(theme: ThemeTokens, isDefault = false): string {
  return `${themeSelector(theme.meta.id, isDefault)} {\n${themeTokensToDeclarations(theme)}\n}`
}
