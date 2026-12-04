import type { JSX } from "@solidjs/web"

type Props = {
  icon?: JSX.Element
  title: string
  hint?: string
}

export function EmptyState(props: Props) {
  return (
    <div class="mx-auto flex max-w-[340px] flex-col items-center gap-2 px-6 py-12 text-center">
      {props.icon && (
        <div class="mb-1 flex size-11 items-center justify-center rounded-2xl border border-[var(--glass-hairline)] bg-[var(--glass-card)] text-muted-foreground shadow-[var(--glass-shadow)] [&_svg]:size-5">
          {props.icon}
        </div>
      )}
      <p class="m-0 text-sm font-medium">{props.title}</p>
      {props.hint && <p class="m-0 text-[0.82em] leading-relaxed text-muted-foreground">{props.hint}</p>}
    </div>
  )
}
