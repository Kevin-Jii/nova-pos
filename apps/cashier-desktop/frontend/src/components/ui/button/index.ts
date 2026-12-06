import type { VariantProps } from 'class-variance-authority'
import { cva } from 'class-variance-authority'

export { default as Button } from './Button.vue'

/**
 * shadcn-vue Button, restyled with Nova POS design tokens.
 * appearance-none + border-0 reset native macOS/Chrome button chrome
 * because Tailwind preflight is disabled for the legacy shell.
 * Hover/active use token colors instead of /90 alpha on CSS variables
 * (hex vars cannot be opacity-modified the way HSL channel tokens can).
 */
export const buttonVariants = cva(
  [
    'inline-flex items-center justify-center gap-2 whitespace-nowrap select-none',
    'font-sans font-semibold tracking-tight',
    // preflight 关闭时 <button> 的 UA 边框样式是 outset（斜面：上/左浅、下/右深），
    // 只给 border-width 和颜色会出现「只有下边框」的假象，必须显式 border-solid。
    'appearance-none border-0 border-solid bg-transparent',
    'transition-colors duration-150 ease-out',
    'focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-brand-400 focus-visible:ring-offset-2 focus-visible:ring-offset-background',
    'disabled:pointer-events-none disabled:opacity-40',
    '[&_svg]:pointer-events-none [&_svg]:size-4 [&_svg]:shrink-0',
  ].join(' '),
  {
    variants: {
      variant: {
        default:
          'bg-primary text-primary-foreground hover:bg-primary-hover active:bg-primary-active',
        destructive:
          'bg-destructive text-destructive-foreground hover:bg-[#B91C1C] active:bg-[#991B1B]',
        outline:
          'border border-border-strong bg-surface text-fg hover:bg-surface-secondary active:bg-surface-secondary',
        secondary:
          'border border-border bg-surface-secondary text-fg hover:bg-surface active:bg-surface',
        ghost:
          'bg-transparent text-fg-secondary hover:bg-surface-secondary hover:text-fg active:bg-surface-secondary',
        link: 'text-primary underline-offset-4 hover:underline font-medium',
      },
      size: {
        default: 'h-10 px-4 text-sm rounded-ds-md',
        sm: 'h-8 px-3 text-xs rounded-ds-md',
        lg: 'h-12 px-6 text-base rounded-ds-lg shadow-card',
        icon: 'h-10 w-10 rounded-ds-md',
      },
    },
    defaultVariants: {
      variant: 'default',
      size: 'default',
    },
  },
)

export type ButtonVariants = VariantProps<typeof buttonVariants>
