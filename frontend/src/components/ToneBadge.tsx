import type { JSX } from "@solidjs/web"
import { Badge } from "@/components/ui/badge"
import { cn } from "@/lib/utils"

export type BadgeTone = "neutral" | "accent" | "warn" | "danger"

const toneClasses: Record<BadgeTone, string> = {
  neutral: "",
  accent: "bg-[var(--selection-bg)] text-[var(--selection-fg)]",
  warn: "bg-[var(--warn-soft)] text-[var(--warn)]",
  danger: "bg-destructive/10 text-destructive",
}

type Props = {
  tone?: BadgeTone
  class?: string
  title?: string
  children: JSX.Element
}

export function ToneBadge(props: Props) {
  return (
    <Badge variant="secondary" class={cn(toneClasses[props.tone ?? "neutral"], props.class)} title={props.title}>
      {props.children}
    </Badge>
  )
}
