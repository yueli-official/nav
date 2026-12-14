<script setup lang="ts">
import type { NavigationResponse } from "~/types/navigation";

const { data, error, refresh, status } = await useFetch<NavigationResponse>("/api/navigation", {
  key: "navigation-catalog",
});
const loading = useMinimumLoading(computed(() => status.value === "pending"));
const { openSearch } = useNavigationSearch();

defineShortcuts({
  "/": { usingInput: false, handler: openSearch },
  meta_k: { usingInput: true, handler: openSearch },
  ctrl_k: { usingInput: true, handler: openSearch },
});
</script>

<template>
  <div class="nav-public">
    <AppHeader :brand-name="data?.site.name" :brand-logo-url="data?.site.logoUrl" />
    <NavigationSearchDialog :placeholder="data?.site.searchPlaceholder" />
    <main id="public-main" tabindex="-1" class="min-w-0 flex-1 outline-none">
      <div v-if="loading || error" class="nav-wrap nav-body">
        <NavigationSkeleton v-if="loading" />
        <UAlert v-else title="网站目录加载失败" color="error" variant="soft" icon="i-tabler-alert-circle">
          <template #actions><UButton color="neutral" variant="outline" label="重新加载" @click="refresh()" /></template>
        </UAlert>
      </div>
      <slot v-else />
    </main>
    <footer class="nav-footer">
      <div class="nav-wrap">
        <span>{{ data?.site.footerTagline }}</span>
        <NuxtLink to="/submit"><UIcon name="i-tabler-link" />推荐链接</NuxtLink>
      </div>
    </footer>
  </div>
</template>

<style src="~/assets/css/public.css"></style>
