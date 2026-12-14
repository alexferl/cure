import { createMemo, createSignal } from "solid-js"

import type { StarterPack } from "@/bindings/github.com/alexferl/cure/internal/app/models"
import type {
  CFCategory,
  ProjectDetails,
  Release,
  SearchResult,
} from "@/bindings/github.com/alexferl/cure/internal/catalog/models"
import { useI18n } from "../../i18n"
import type { Props } from "./types"

export function useBrowseState(props: Props) {
  const { t } = useI18n()
  const [query, setQuery] = createSignal("")
  const [results, setResults] = createSignal<SearchResult[]>([])
  const [searching, setSearching] = createSignal(false)
  const [status, setStatusMessage] = createSignal("")
  const [statusError, setStatusError] = createSignal(false)
  const [statusTone, setStatusTone] = createSignal<"info" | "success">("info")
  const [installing, setInstalling] = createSignal("")
  const [searched, setSearched] = createSignal(false)
  const [versionsFor, setVersionsFor] = createSignal("")
  const [versions, setVersions] = createSignal<Release[]>([])
  const [loadingVersions, setLoadingVersions] = createSignal(false)
  const [categories, setCategories] = createSignal<CFCategory[]>([])
  const [category, setCategory] = createSignal(0)
  const [detailsFor, setDetailsFor] = createSignal("")
  const [details, setDetails] = createSignal<ProjectDetails | null>(null)
  const [loadingDetails, setLoadingDetails] = createSignal(false)
  const [similar, setSimilar] = createSignal<SearchResult[]>([])
  const [loadingSimilar, setLoadingSimilar] = createSignal(false)
  const [starterPacks, setStarterPacks] = createSignal<StarterPack[]>([])
  const [installingPack, setInstallingPack] = createSignal("")
  const detailsCache = new Map<string, ProjectDetails>()
  const similarCache = new Map<string, SearchResult[]>()
  function setStatus(message: string, isError = false, tone: "info" | "success" = "info") {
    setStatusMessage(message)
    setStatusError(isError)
    setStatusTone(isError ? "info" : tone)
  }

  function clearStatus() {
    setStatusMessage("")
    setStatusError(false)
    setStatusTone("info")
  }

  const categoryOptions = () => [
    { value: "0", label: t("browse.allCategories") },
    ...categories().map((option) => ({ value: String(option.id), label: option.name })),
  ]

  const installedKeys = createMemo(() => {
    const keys = new Set<string>()
    for (const addon of props.addons) {
      if (addon.source && addon.slug) keys.add(`${addon.source}:${addon.slug}`.toLowerCase())
    }
    return keys
  })

  function isInstalled(item: { source: string; slug: string }): boolean {
    return installedKeys().has(`${item.source}:${item.slug}`.toLowerCase())
  }

  return {
    query,
    setQuery,
    results,
    setResults,
    searching,
    setSearching,
    status,
    statusError,
    statusTone,
    setStatus,
    clearStatus,
    installing,
    setInstalling,
    searched,
    setSearched,
    versionsFor,
    setVersionsFor,
    versions,
    setVersions,
    loadingVersions,
    setLoadingVersions,
    categories,
    setCategories,
    category,
    setCategory,
    detailsFor,
    setDetailsFor,
    details,
    setDetails,
    loadingDetails,
    setLoadingDetails,
    similar,
    setSimilar,
    loadingSimilar,
    setLoadingSimilar,
    starterPacks,
    setStarterPacks,
    installingPack,
    setInstallingPack,
    detailsCache,
    similarCache,
    categoryOptions,
    installedKeys,
    isInstalled,
  }
}

export type BrowseState = ReturnType<typeof useBrowseState>
