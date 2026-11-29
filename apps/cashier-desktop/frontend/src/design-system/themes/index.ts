import { themeToCssRule } from './css-vars'
import { darkTheme } from './dark'
import { lightTheme } from './light'
import type { ThemeMeta, ThemeTokens } from './types'

export type { ThemeColors, ThemeMeta, ThemeShadows, ThemeTokens } from './types'
export { THEME_CSS_VAR_NAMES, shadcnCompatibilityDeclarations, themeTokensToDeclarations, themeToCssRule } from './css-vars'
export { lightTheme } from './light'
export { darkTheme } from './dark'

/** Attribution required by the HarmonyOS Sans Fonts License Agreement. */
export const HARMONYOS_SANS_NOTICE =
  '本软件使用 HarmonyOS Sans Fonts（Copyright 2021 Huawei Device Co., Ltd.），遵循 HarmonyOS Sans Fonts License Agreement。'

export const DEFAULT_THEME_ID = 'light'

const registry = new Map<string, ThemeTokens>()

/** 注册一套界面主题。 */
export function registerTheme(theme: ThemeTokens): void {
  if (!theme.meta.id) {
    throw new Error('Theme meta.id is required')
  }
  registry.set(theme.meta.id, theme)
}

/** 按名称获取已注册的主题。 */
export function getTheme(id: string): ThemeTokens | undefined {
  return registry.get(id)
}

/** 列出全部已注册主题。 */
export function listThemes(): ThemeMeta[] {
  return Array.from(registry.values()).map((theme) => theme.meta)
}

/** 列出主题中的全部设计令牌。 */
export function listThemeTokens(): ThemeTokens[] {
  return Array.from(registry.values())
}

/** 生成全部主题的样式表文本。 */
export function buildThemeStylesheet(
  themes: ThemeTokens[] = listThemeTokens(),
  defaultId: string = DEFAULT_THEME_ID,
): string {
  return themes.map((theme) => themeToCssRule(theme, theme.meta.id === defaultId)).join('\n\n')
}

/** 把主题样式表安装到页面中。 */
export function installThemes(): void {
  if (typeof document === 'undefined') return
  const styleId = 'nova-pos-themes'
  let el = document.getElementById(styleId) as HTMLStyleElement | null
  if (!el) {
    el = document.createElement('style')
    el.id = styleId
    document.head.appendChild(el)
  }
  el.textContent = buildThemeStylesheet()
}

/** 应用指定的界面主题。 */
export function applyTheme(id: string): void {
  if (typeof document === 'undefined') return
  if (!registry.has(id)) {
    throw new Error(`Unknown theme: ${id}`)
  }
  const root = document.documentElement
  root.dataset.theme = id
  Array.from(root.classList)
    .filter((cls) => cls.startsWith('theme-'))
    .forEach((cls) => root.classList.remove(cls))
  root.classList.add(`theme-${id}`)
}

registerTheme(lightTheme)
registerTheme(darkTheme)
