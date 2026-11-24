/** Semantic color, overlay and elevation tokens for one theme. */
export interface ThemeColors {
  background: string
  surface: string
  surfaceSecondary: string
  textPrimary: string
  textSecondary: string
  textMuted: string
  textPlaceholder: string
  border: string
  borderStrong: string
  primary: string
  primaryHover: string
  primaryActive: string
  primarySubtle: string
  success: string
  successBg: string
  warning: string
  warningBg: string
  danger: string
  dangerBg: string
  info: string
  infoBg: string
  discount: string
  discountBg: string
  overlay: string
}

export interface ThemeShadows {
  card: string
  dropdown: string
}

export interface ThemeMeta {
  /** Stable id used in `data-theme` and `.theme-{id}`. */
  id: string
  /** Short label for theme pickers (zh-Hans-CN). */
  label: string
  scheme: 'light' | 'dark'
}

export interface ThemeTokens {
  meta: ThemeMeta
  colors: ThemeColors
  shadows: ThemeShadows
}
