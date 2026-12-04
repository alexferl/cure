import { type ComponentProps } from "@solidjs/web"
import { Button as SdkButton } from "@ui-sdk/solid/button"
import { cva, type VariantProps } from "class-variance-authority"
import { merge, omit } from "solid-js"

import { cn } from "@/lib/utils"
const buttonVariants = cva(
  "group/button rounded-[9px] border border-transparent bg-clip-padding text-sm font-medium transition-[background-color,box-shadow,color,transform,border-color] duration-150 outline-none select-none focus-visible:border-ring/60 focus-visible:ring-[3px] focus-visible:ring-ring/30 active:not-aria-[haspopup]:brightness-95 aria-invalid:border-destructive aria-invalid:ring-[3px] aria-invalid:ring-destructive/20 dark:aria-invalid:border-destructive/50 dark:aria-invalid:ring-destructive/40 [&_svg:not([class*='size-'])]:size-4 inline-flex shrink-0 items-center justify-center whitespace-nowrap disabled:pointer-events-none disabled:opacity-50 [&_svg]:pointer-events-none [&_svg]:shrink-0",
  {
    variants: {
      variant: {
        default:
          "bg-primary text-primary-foreground shadow-[0_1px_2px_oklch(0_0_0/0.18),inset_0_1px_0_oklch(1_0_0/0.2)] hover:brightness-[1.06]",
        outline:
          "border-[var(--glass-hairline-strong)] bg-[var(--glass-card)] text-foreground shadow-[0_1px_1px_oklch(0_0_0/0.03),inset_0_1px_0_oklch(1_0_0/0.55)] hover:bg-muted/70 aria-expanded:bg-muted/70 dark:shadow-none",
        secondary:
          "bg-secondary text-secondary-foreground hover:bg-secondary/75 aria-expanded:bg-secondary/75",
        ghost:
          "hover:bg-foreground/[0.055] hover:text-foreground aria-expanded:bg-foreground/[0.055] aria-expanded:text-foreground",
        destructive:
          "bg-destructive/10 text-destructive hover:bg-destructive/16 focus-visible:border-destructive/40 focus-visible:ring-destructive/20 dark:bg-destructive/18 dark:hover:bg-destructive/26 dark:focus-visible:ring-destructive/40",
        link: "text-primary underline-offset-4 hover:underline"
      },
      size: {
        default: "h-8 gap-1.5 px-2.5 has-data-[icon=inline-end]:pr-2 has-data-[icon=inline-start]:pl-2",
        xs: "h-6 gap-1 rounded-[min(var(--radius-md),10px)] px-2 text-xs in-data-[slot=button-group]:rounded-lg has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5 [&_svg:not([class*='size-'])]:size-3",
        sm: "h-7 gap-1 rounded-[min(var(--radius-md),12px)] px-2.5 text-[0.8rem] in-data-[slot=button-group]:rounded-lg has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5 [&_svg:not([class*='size-'])]:size-3.5",
        lg: "h-9 gap-1.5 px-2.5 has-data-[icon=inline-end]:pr-2 has-data-[icon=inline-start]:pl-2",
        icon: "size-8",
        "icon-xs": "size-6 rounded-[min(var(--radius-md),10px)] in-data-[slot=button-group]:rounded-lg [&_svg:not([class*='size-'])]:size-3",
        "icon-sm": "size-7 rounded-[min(var(--radius-md),12px)] in-data-[slot=button-group]:rounded-lg",
        "icon-lg": "size-9"
      }
    },
    defaultVariants: {
      variant: "default",
      size: "default"
    }
  }
)
type ButtonProps = Omit<ComponentProps<typeof SdkButton>, "class"> &
  VariantProps<typeof buttonVariants> & {
    class?: string
  }

// UI SDK gives every part its own data-slot. A Button that another part
// renders, like a dialog close, keeps that part's slot, which its styles and
// behavior read.
const Button = (props: ButtonProps) => {
  const rest = omit(props, "class", "variant", "size", "render")
  return (
    <SdkButton
      data-variant={props.variant ?? "default"}
      data-size={props.size ?? "default"}
      {...rest}
      class={cn(
        buttonVariants({ variant: props.variant, size: props.size }),
        props.class
      )}
      render={(part, state) => {
        const slotted = merge(part, {
          get "data-slot"() {
            return props["data-slot"] ?? part["data-slot"]
          }
        })
        return props.render ? (
          props.render(slotted, state)
        ) : (
          <button {...slotted} />
        )
      }}
    />
  )
}
export { Button, buttonVariants, type ButtonProps }
