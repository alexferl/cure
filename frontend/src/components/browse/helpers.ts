import type { Release, SearchResult } from "@/bindings/github.com/alexferl/cure/internal/catalog/models"
import type { BadgeTone } from "../ToneBadge"

export const projectHeadingClass =
  "m-0 mb-1 text-[0.72rem] font-semibold uppercase tracking-[0.09em] text-muted-foreground"

export function resultKey(result: SearchResult): string {
  return `${result.source}:${result.slug}`.toLowerCase()
}

export function sourceLabel(source: string): string {
  switch (source) {
    case "wowinterface":
      return "WoWInterface"
    case "wago":
      return "Wago"
    case "github":
      return "GitHub"
    default:
      return "CurseForge"
  }
}

export function showVersions(source: string): boolean {
  return source === "curseforge" || source === "wago" || source === "github"
}

export function channelTone(file: Release): BadgeTone {
  if (file.channel === "alpha") return "warn"
  if (file.channel === "beta" || file.prerelease) return "accent"
  return "neutral"
}

export function versionMeta(file: Release): string {
  const parts: string[] = []
  if (file.publishedAt) {
    const date = new Date(file.publishedAt)
    if (!Number.isNaN(date.getTime())) parts.push(date.toLocaleDateString())
  }
  if (file.size) parts.push(formatBytes(file.size))
  return parts.join(" · ")
}

export function formatBytes(bytes: number): string {
  if (bytes >= 1024 * 1024) return `${(bytes / (1024 * 1024)).toFixed(1)} MB`
  return `${Math.max(1, Math.round(bytes / 1024))} KB`
}
