<script setup lang="ts">
import type { NavigationResponse } from "~/types/navigation";

const route = useRoute();
if (typeof route.query.category === "string" && route.query.category) {
  await navigateTo({
    path: `/categories/${encodeURIComponent(route.query.category)}`,
    query: typeof route.query.group === "string" ? { group: route.query.group } : {},
  }, { redirectCode: 301, replace: true });
}

const { data } = useNuxtData<NavigationResponse>("navigation-catalog");
const { brand } = useSiteRuntime();
const { openSearch } = useNavigationSearch();
const query = ref("");
const resultList = useTemplateRef<HTMLUListElement>("result-list");
const searching = computed(() => Boolean(query.value.trim()));
const results = usePortalSearchResults(query);
const popular = computed(() => data.value
  ? flattenNavigation(data.value)
      .filter(({ item }) => item.clickCount > 0)
      .sort((a, b) => b.item.clickCount - a.item.clickCount)
      .slice(0, 5)
  : []);

function findSite() {
  if (!searching.value) openSearch();
  else resultList.value?.querySelector("a")?.focus();
}
watch(() => route.hash, () => { query.value = ""; });

useHead(() => ({
  title: data.value?.site.name || brand.value,
  titleTemplate: "%s",
}));
useSeoMeta({ description: () => data.value?.site.description });
</script>

<template>
  <div class="nav-home">
    <section class="nav-hero" aria-labelledby="home-title">
      <div class="nav-wrap">
        <div class="nav-hero-copy">
          <h1 id="home-title">发现好用的<em>网站</em></h1>
          <NavigationSearch
            v-model="query"
            :placeholder="data?.site.searchPlaceholder || '搜索网站、工具或教程'"
            @submit="findSite"
          />
          <nav v-if="popular.length" class="nav-popular" aria-label="热门网站">
            <span><UIcon name="i-tabler-flame" />热门</span>
            <a
              v-for="{ item } in popular" :key="item.id"
              :href="item.url" target="_blank" rel="noopener noreferrer"
              @click="recordNavigationClick(item.id)"
            >{{ item.title }}</a>
          </nav>
        </div>
        <img src="/atlas.svg" width="560" height="256" class="nav-atlas" alt="" fetchpriority="high" />
      </div>
    </section>
    <div class="nav-wrap nav-body">
      <section v-if="searching" class="nav-results" aria-labelledby="results-title">
        <div class="nav-block-top">
          <h2 id="results-title">搜索结果</h2>
          <span class="nav-count" aria-live="polite">{{ results.length }} 个入口</span>
          <button type="button" class="nav-reset" @click="query = ''">返回目录</button>
        </div>
        <ul v-if="results.length" ref="result-list" class="nav-grid">
          <li v-for="entry in results" :key="entry.id || entry.url">
            <PortalEntryLink :entry="entry" />
          </li>
        </ul>
        <p v-else role="status" class="nav-empty">没有匹配的入口，试试网站名、域名或更短的关键词。</p>
      </section>
      <section v-else id="categories" aria-label="网站目录">
        <NavigationDirectory v-if="data" :catalog="data" />
      </section>
      <PortalSites />
    </div>
  </div>
</template>
