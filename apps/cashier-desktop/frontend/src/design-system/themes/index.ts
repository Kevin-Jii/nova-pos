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

export function registerTheme(theme: ThemeTokens): void {
  if (!theme.meta.id) {
    throw new Error('Theme meta.id is required')
  }
  registry.set(theme.meta.id, theme)
}

export function getTheme(id: string): ThemeTokens | undefined {
  return registry.get(id)
}

export function listThemes(): ThemeMeta[] {
  return Array.from(registry.values()).map((theme) => theme.meta)
}

export function listThemeTokens(): ThemeTokens[] {
  return Array.from(registry.values())
}

export function buildThemeStylesheet(
  themes: ThemeTokens[] = listThemeTokens(),
  defaultId: string = DEFAULT_THEME_ID,
): string {
  return themes.map((theme) => themeToCssRule(theme, theme.meta.id === defaultId)).join('\n\n')
}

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
