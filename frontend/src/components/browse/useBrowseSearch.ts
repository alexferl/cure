import { onSettled } from "solid-js"

import { App as AppService } from "@/bindings/github.com/alexferl/cure/internal/app"
import type { SearchResult } from "@/bindings/github.com/alexferl/cure/internal/catalog/models"
import { resultKey } from "./helpers"
import type { BrowseState } from "./useBrowseState"

export function useBrowseSearch(state: BrowseState) {
  const {
    query,
    setSearching,
    setStatus,
    setSearched,
    setVersionsFor,
    setResults,
    category,
    setCategory,
    searched,
    detailsFor,
    setDetailsFor,
    setDetails,
    detailsCache,
    setSimilar,
    setLoadingSimilar,
    setLoadingDetails,
    similarCache,
    setCategories,
    setStarterPacks,
  } = state
  let searchSeq = 0

  async function runSearch(categoryID: number, term = query().trim()) {
    if (!term && categoryID === 0) return
    const seq = ++searchSeq
    setSearching(true)
    setResults([])
    setStatus("")
    setSearched(false)
    setVersionsFor("")
    try {
      const found = (await AppService.Search(term, categoryID)) ?? []
      if (seq !== searchSeq) return // a newer search superseded this one
      setResults(found)
      setSearched(true)
    } catch (err) {
      if (seq !== searchSeq) return
      setStatus(String(err), true)
    } finally {
      if (seq === searchSeq) setSearching(false)
    }
  }

  async function search(event: Event) {
    event.preventDefault()
    await runSearch(category())
  }

  function selectCategory(categoryID: number) {
    setCategory(categoryID)
    // Changing the category browses it immediately, matching the CurseForge
    // category picker; "All" without a search term does nothing.
    if (categoryID !== 0 || query().trim() || searched()) {
      void runSearch(categoryID)
    }
  }

  onSettled(() => {
    AppService.GetCurseForgeCategories()
      .then((list) => setCategories(list ?? []))
      .catch(() => {
        // The picker stays on "All categories" when categories can't load.
      })
    AppService.GetStarterPacks()
      .then((list) => setStarterPacks(list ?? []))
      .catch(() => {
        // Discovery packs are optional.
      })
  })

  async function loadSimilar(result: SearchResult) {
    const key = resultKey(result)
    const slug = result.slug
    const cached = similarCache.get(slug)
    if (cached) {
      setSimilar(cached)
      setLoadingSimilar(false)
      return
    }
    setSimilar([])
    setLoadingSimilar(true)
    try {
      const list = (await AppService.GetSimilarAddons(slug)) ?? []
      similarCache.set(slug, list)
      if (detailsFor() === key) setSimilar(list)
    } catch {
      if (detailsFor() === key) setSimilar([])
    } finally {
      if (detailsFor() === key) setLoadingSimilar(false)
    }
  }

  async function toggleDetails(result: SearchResult) {
    const key = resultKey(result)
    if (detailsFor() === key) {
      setDetailsFor("")
      setDetails(null)
      setSimilar([])
      setLoadingSimilar(false)
      return
    }

    setDetailsFor(key)
    setStatus("")
    if (result.source === "curseforge") void loadSimilar(result)
    else {
      setSimilar([])
      setLoadingSimilar(false)
    }
    const cached = detailsCache.get(key)
    if (cached) {
      setDetails(cached)
      setLoadingDetails(false)
      return
    }

    setDetails(null)
    setLoadingDetails(true)
    try {
      const info = await AppService.GetProjectDetails(result.source, result.slug)
      if (info && detailsFor() === key) {
        detailsCache.set(key, info)
        setDetails(info)
      }
    } catch (err) {
      if (detailsFor() === key) setStatus(String(err), true)
    } finally {
      if (detailsFor() === key) setLoadingDetails(false)
    }
  }

  return { search, selectCategory, toggleDetails, runSearch }
}
