import type { NavigationResponse } from "~/types/navigation";

export function useNavigationSearch() {
  const open = useState<boolean>("navigation-global-search-open", () => false);

  function openSearch() {
    open.value = true;
  }

  function closeSearch() {
    open.value = false;
  }

  return { open, openSearch, closeSearch };
}

export function useNavigationSearchResults(query: Ref<string>) {
  const { data } = useNuxtData<NavigationResponse>("navigation-catalog");
  const catalog = computed(() => data.value ? flattenNavigation(data.value) : []);
  const searching = computed(() => Boolean(query.value.trim()));
  const popular = computed(() => catalog.value
    .filter(({ item }) => item.clickCount > 0)
    .sort((a, b) => b.item.clickCount - a.item.clickCount)
    .slice(0, 5));
  const results = computed(() => searching.value
    ? searchNavigation(catalog.value, query.value)
    : popular.value);

  return { searching, popular, results };
}
