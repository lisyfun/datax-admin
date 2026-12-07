import type { VariantProps } from 'class-variance-authority'
import { cva } from 'class-variance-authority'

export { default as Button } from './Button.vue'

export const buttonVariants = cva(
  'focus-visible:border-industrial-signal focus-visible:outline-2 focus-visible:outline-offset-1 focus-visible:outline-industrial-signal aria-invalid:border-destructive rounded-none border border-transparent bg-clip-padding text-sm font-semibold tracking-[0.01em] active:not-aria-[haspopup]:translate-x-px active:not-aria-[haspopup]:translate-y-px [&_svg:not([class*=size-])]:size-4 group/button inline-flex shrink-0 items-center justify-center whitespace-nowrap transition-[background-color,color,border-color,box-shadow,transform] duration-100 outline-none select-none disabled:pointer-events-none disabled:opacity-45 [&_svg]:pointer-events-none [&_svg]:shrink-0',
  {
    variants: {
      variant: {
        default: 'border-border-strong bg-primary text-primary-foreground shadow-xs hover:bg-industrial-signal hover:text-industrial-signal-foreground hover:border-border-strong',
        outline:
          'border-border-strong/80 bg-card text-foreground shadow-xs hover:bg-accent hover:text-accent-foreground hover:border-border-strong dark:bg-card dark:hover:bg-accent aria-expanded:bg-accent aria-expanded:text-accent-foreground',
        secondary:
          'border-border-strong/50 bg-secondary text-secondary-foreground hover:bg-accent hover:border-border-strong aria-expanded:bg-accent aria-expanded:text-accent-foreground',
        ghost:
          'hover:border-border-strong/40 hover:bg-accent hover:text-accent-foreground aria-expanded:bg-accent aria-expanded:text-accent-foreground',
        destructive:
          'border-border-strong bg-destructive text-destructive-foreground shadow-xs hover:bg-destructive/90',
        'destructive-soft':
          'border-destructive bg-destructive/12 text-destructive hover:bg-destructive hover:text-destructive-foreground',
        link: 'text-foreground underline decoration-border-strong underline-offset-4 hover:text-industrial-signal hover:decoration-industrial-signal',
      },
      size: {
        'default': 'h-8 gap-1.5 px-3 has-data-[icon=inline-end]:pr-2.5 has-data-[icon=inline-start]:pl-2.5',
        'xs': 'h-6 gap-1 rounded-none px-2 font-mono text-[11px] has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5 [&_svg:not([class*=size-])]:size-3',
        'sm': 'h-7 gap-1 rounded-none px-2.5 text-[0.8125rem] has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5 [&_svg:not([class*=size-])]:size-3.5',
        'lg': 'h-9 gap-1.5 px-4 has-data-[icon=inline-end]:pr-3 has-data-[icon=inline-start]:pl-3',
        'icon': 'size-8',
        'icon-xs': 'size-6 rounded-none [&_svg:not([class*=size-])]:size-3',
        'icon-sm': 'size-7 rounded-none',
        'icon-lg': 'size-9',
      },
    },
    defaultVariants: {
      variant: 'default',
      size: 'default',
    },
  },
)
export type ButtonVariants = VariantProps<typeof buttonVariants>
