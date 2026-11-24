import type { ThemeTokens } from './types'

/** Dark theme keeps brand blue as primary; it does not use the old mint palette. */
export const darkTheme: ThemeTokens = {
  meta: {
    id: 'dark',
    label: '深色',
    scheme: 'dark',
  },
  colors: {
    background: 'var(--nova-brand-950)',
    surface: 'var(--nova-brand-900)',
    surfaceSecondary: '#153056',
    textPrimary: '#F8FAFC',
    textSecondary: '#CBD5E1',
    textMuted: '#94A3B8',
    textPlaceholder: '#64748B',
    border: '#1E2E4A',
    borderStrong: '#2A4068',
    primary: 'var(--nova-brand-600)',
    primaryHover: 'var(--nova-brand-500)',
    primaryActive: 'var(--nova-brand-700)',
    primarySubtle: '#172554',
    success: '#16A34A',
    successBg: '#052E16',
    warning: '#D97706',
    warningBg: '#451A03',
    danger: '#DC2626',
    dangerBg: '#450A0A',
    info: '#2563EB',
    infoBg: '#172554',
    discount: '#DC2626',
    discountBg: '#450A0A',
    overlay: 'rgba(0, 0, 0, 0.55)',
  },
  shadows: {
    card: '0 1px 3px rgba(0, 0, 0, 0.35)',
    dropdown: '0 8px 24px rgba(0, 0, 0, 0.45)',
  },
}
