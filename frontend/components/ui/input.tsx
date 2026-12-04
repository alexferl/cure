import { type ComponentProps } from "@solidjs/web"
import { Input as SdkInput } from "@ui-sdk/solid/input"

import { cn } from "@/lib/utils"

type InputProps = Omit<ComponentProps<typeof SdkInput>, "class"> & {
  class?: string
}

const Input = (props: InputProps) => (
  <SdkInput
    {...props}
    class={cn(
      "h-8 w-full min-w-0 rounded-[9px] border border-[var(--glass-hairline-strong)] bg-[var(--glass-card)] px-2.5 py-1 text-base shadow-[inset_0_1px_2px_oklch(0_0_0/0.05)] transition-[border-color,box-shadow,background-color] duration-150 outline-none file:h-6 file:inline-flex file:border-0 file:bg-transparent file:text-sm file:font-medium file:text-foreground placeholder:text-muted-foreground focus-visible:border-ring/60 focus-visible:ring-[3px] focus-visible:ring-ring/25 disabled:pointer-events-none disabled:cursor-not-allowed disabled:bg-input/50 disabled:opacity-50 aria-invalid:border-destructive aria-invalid:ring-[3px] aria-invalid:ring-destructive/20 md:text-sm dark:shadow-none dark:disabled:bg-input/80 dark:aria-invalid:border-destructive/50 dark:aria-invalid:ring-destructive/40",
      props.class
    )}
  />
)

export { Input, type InputProps }
