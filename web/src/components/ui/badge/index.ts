import type { VariantProps } from 'class-variance-authority'
import { cva } from 'class-variance-authority'

export { default as Badge } from './Badge.vue'

export const badgeVariants = cva(
  'h-5.5 gap-1.5 rounded-none border px-2 py-0.5 font-mono text-[10.5px] leading-none font-semibold tracking-[0.06em] uppercase tabular-nums transition-colors has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5 [&>svg]:size-3! group/badge inline-flex w-fit shrink-0 items-center justify-center overflow-hidden whitespace-nowrap focus-visible:border-industrial-signal aria-invalid:border-destructive [&>svg]:pointer-events-none',
  {
    variants: {
      variant: {
        default: 'border-border-strong bg-primary text-primary-foreground [a]:hover:bg-industrial-signal',
        secondary: 'border-border-strong/60 bg-secondary text-secondary-foreground [a]:hover:bg-accent',
        destructive:
          'border-destructive bg-destructive/12 text-destructive [a]:hover:bg-destructive/20',
        outline: 'border-border-strong bg-card text-foreground [a]:hover:bg-accent',
        ghost: 'border-transparent hover:border-border-strong/40 hover:bg-accent hover:text-accent-foreground',
        link: 'border-transparent text-foreground underline-offset-4 hover:underline',
        success:
          'border-success/70 bg-success/12 text-success dark:border-success/60 dark:bg-success/15',
        warning:
          'border-warning/80 bg-warning/15 text-amber-800 dark:border-warning/60 dark:bg-warning/15 dark:text-warning',
        info:
          'border-info/70 bg-info/12 text-info dark:border-info/60 dark:bg-info/15',
        danger:
          'border-destructive bg-destructive/12 text-destructive dark:border-destructive/80 dark:bg-destructive/15',
        neutral:
          'border-border-strong/60 bg-surface-subtle text-foreground/85',
      },
    },
    defaultVariants: {
      variant: 'default',
    },
  },
)
export type BadgeVariants = VariantProps<typeof badgeVariants>
