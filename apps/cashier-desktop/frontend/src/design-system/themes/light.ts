import type { ThemeTokens } from './types'

/** Default Nova POS light theme. Semantic values only; brand scale stays in tokens/. */
export const lightTheme: ThemeTokens = {
  meta: {
    id: 'light',
    label: '浅色',
    scheme: 'light',
  },
  colors: {
    background: '#F8FAFC',
    surface: '#FFFFFF',
    surfaceSecondary: '#F1F5F9',
    textPrimary: '#0F172A',
    textSecondary: '#475569',
    textMuted: '#64748B',
    textPlaceholder: '#94A3B8',
    border: '#E2E8F0',
    borderStrong: '#CBD5E1',
    primary: 'var(--nova-brand-600)',
    primaryHover: '#1D4ED8',
    primaryActive: '#1E40AF',
    primarySubtle: '#EFF6FF',
    success: '#16A34A',
    successBg: '#F0FDF4',
    warning: '#D97706',
    warningBg: '#FFFBEB',
    danger: '#DC2626',
    dangerBg: '#FEF2F2',
    info: '#2563EB',
    infoBg: '#EFF6FF',
    discount: '#DC2626',
    discountBg: '#FEF2F2',
    overlay: 'rgba(11, 23, 48, 0.45)',
  },
  shadows: {
    card: '0 1px 3px rgba(15, 23, 42, 0.06)',
    dropdown: '0 8px 24px rgba(15, 23, 42, 0.10)',
  },
}
