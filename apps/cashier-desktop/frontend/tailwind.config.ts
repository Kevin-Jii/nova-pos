import type { Config } from 'tailwindcss'
import animate from 'tailwindcss-animate'

/**
 * Nova POS design tokens live in src/design-system/tokens.
 * Default Tailwind scales (text-sm, rounded-lg, etc.) are left intact
 * so existing cashier / admin pages that already use utility classes
 * are not restyled by this change.
 *
 * Design-system radius: rounded-ds-sm | rounded-ds-md | rounded-ds-lg | rounded-ds-xl
 */
export default {
  content: ['./index.html', './src/**/*.{vue,ts,tsx}'],
  corePlugins: { preflight: false },
  theme: {
    extend: {
      colors: {
        brand: {
          950: 'var(--nova-brand-950)',
          900: 'var(--nova-brand-900)',
          800: 'var(--nova-brand-800)',
          700: 'var(--nova-brand-700)',
          600: 'var(--nova-brand-600)',
          500: 'var(--nova-brand-500)',
          400: 'var(--nova-brand-400)',
          100: 'var(--nova-brand-100)',
        },
        background: 'var(--background)',
        surface: {
          DEFAULT: 'var(--surface)',
          secondary: 'var(--surface-secondary)',
        },
        fg: {
          DEFAULT: 'var(--text-primary)',
          secondary: 'var(--text-secondary)',
          muted: 'var(--text-muted)',
          placeholder: 'var(--text-placeholder)',
        },
        border: {
          DEFAULT: 'var(--border)',
          strong: 'var(--border-strong)',
        },
        primary: {
          DEFAULT: 'var(--primary)',
          hover: 'var(--primary-hover)',
          active: 'var(--primary-active)',
          subtle: 'var(--primary-subtle)',
          foreground: 'var(--primary-foreground)',
        },
        success: {
          DEFAULT: 'var(--success)',
          subtle: 'var(--success-bg)',
        },
        warning: {
          DEFAULT: 'var(--warning)',
          subtle: 'var(--warning-bg)',
        },
        danger: {
          DEFAULT: 'var(--danger)',
          subtle: 'var(--danger-bg)',
        },
        info: {
          DEFAULT: 'var(--info)',
          subtle: 'var(--info-bg)',
        },
        discount: {
          DEFAULT: 'var(--discount)',
          subtle: 'var(--discount-bg)',
        },
        overlay: 'var(--overlay)',
        // shadcn-vue semantic aliases (complete CSS colors, not hsl() channels)
        foreground: 'var(--foreground)',
        card: {
          DEFAULT: 'var(--card)',
          foreground: 'var(--card-foreground)',
        },
        popover: {
          DEFAULT: 'var(--popover)',
          foreground: 'var(--popover-foreground)',
        },
        secondary: {
          DEFAULT: 'var(--secondary)',
          foreground: 'var(--secondary-foreground)',
        },
        muted: {
          DEFAULT: 'var(--muted)',
          foreground: 'var(--muted-foreground)',
        },
        accent: {
          DEFAULT: 'var(--accent)',
          foreground: 'var(--accent-foreground)',
        },
        destructive: {
          DEFAULT: 'var(--destructive)',
          foreground: 'var(--destructive-foreground)',
        },
        input: 'var(--input)',
        ring: 'var(--ring)',
      },
      fontFamily: {
        sans: [
          'Inter',
          '"HarmonyOS Sans SC"',
          '"Noto Sans SC"',
          '"PingFang SC"',
          '"Microsoft YaHei"',
          'system-ui',
          'sans-serif',
        ],
      },
      fontSize: {
        body: ['var(--text-body)', { lineHeight: 'var(--text-body-leading)' }],
        amount: ['var(--text-amount)', { lineHeight: 'var(--text-amount-leading)', fontWeight: '600', letterSpacing: '-0.02em' }],
        'amount-lg': ['var(--text-amount-lg)', { lineHeight: 'var(--text-amount-lg-leading)', fontWeight: '700', letterSpacing: '-0.03em' }],
      },
      borderRadius: {
        'ds-sm': 'var(--radius-sm)',
        'ds-md': 'var(--radius-md)',
        'ds-lg': 'var(--radius-lg)',
        'ds-xl': 'var(--radius-xl)',
      },
      boxShadow: {
        card: 'var(--shadow-card)',
        dropdown: 'var(--shadow-dropdown)',
      },
      ringOffsetColor: {
        background: 'var(--background)',
        surface: 'var(--surface)',
      },
      keyframes: {
        'accordion-down': {
          from: { height: '0' },
          to: { height: 'var(--radix-accordion-content-height)' },
        },
        'accordion-up': {
          from: { height: 'var(--radix-accordion-content-height)' },
          to: { height: '0' },
        },
      },
      animation: {
        'accordion-down': 'accordion-down 0.2s ease-out',
        'accordion-up': 'accordion-up 0.2s ease-out',
      },
    },
  },
  plugins: [animate],
} satisfies Config
