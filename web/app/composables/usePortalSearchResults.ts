import { searchPortalEntries, type PortalEntry } from "~/data/portal";
import type { NavigationResponse } from "~/types/navigation";

export function usePortalSearchResults(query: Ref<string>) {
  const { data } = useNuxtData<NavigationResponse>("navigation-catalog");
  const catalog = computed(() => data.value ? flattenNavigation(data.value) : []);

  return computed<PortalEntry[]>(() => {
    if (!query.value.trim()) return [];
    const entries = searchNavigation(catalog.value, query.value).map((result) => ({
      id: result.item.id,
      faviconRevision: result.item.faviconRevision,
      title: result.item.title,
      site: result.groupTitle,
      url: result.item.url,
      action: kindLabel(result.item.kind),
      icon: result.categoryIcon,
    }));
    const urls = new Set(entries.map((entry) => entry.url));
    return [
      ...entries,
      ...searchPortalEntries(query.value).filter((entry) => !urls.has(entry.url)),
    ];
  });
}
