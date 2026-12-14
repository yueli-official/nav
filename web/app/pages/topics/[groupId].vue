<script setup lang="ts">
import type { NavigationGroupResponse, NavigationResult } from "~/types/navigation";

definePageMeta({ key: route => String(route.params.groupId) });
const route = useRoute();
const router = useRouter();
const groupId = computed(() => String(route.params.groupId));
const size = 18;
const sortItems = [
  { label: "默认排序", value: "default", icon: "i-tabler-sort-ascending" },
  { label: "最受欢迎", value: "popular", icon: "i-tabler-flame" },
];
const layout = useNavigationView();

function updateQuery(page: number, sort: string) {
  return router.replace({
    query: {
      page: page > 1 ? String(page) : undefined,
      sort: sort === "popular" ? sort : undefined,
    },
  });
}
const sort = computed({
  get: () => route.query.sort === "popular" ? "popular" : "default",
  set: (value: string) => { void updateQuery(1, value); },
});
const page = computed({
  get: () => Math.max(1, Math.floor(Number(route.query.page)) || 1),
  set: (value: number) => { void updateQuery(value, sort.value); },
});

type TopicPayload = NavigationGroupResponse | { missing: true };
const { data: payload, status, error, refresh } = await useFetch<TopicPayload>(
  () => `/api/topics/${encodeURIComponent(groupId.value)}`,
  { query: { page, size, sort } },
);
const loading = useMinimumLoading(computed(() => status.value === "pending"));
const missing = computed(() => Boolean(payload.value && "missing" in payload.value));
const data = computed(() => {
  const value = payload.value;
  return value && !("missing" in value) ? value : undefined;
});
if (import.meta.server) {
  if (missing.value) setResponseStatus(404);
  else if (error.value) setResponseStatus(502);
}
const entries = computed<NavigationResult[]>(() => {
  const value = data.value;
  if (!value) return [];
  return value.items.map(item => ({
    item,
    categoryId: value.category.id,
    categoryTitle: value.category.title,
    categoryIcon: value.category.icon,
    groupId: value.group.id,
    groupTitle: value.group.title,
    domain: domainFromUrl(item.url),
    searchText: "",
  }));
});
useSeoMeta({
  title: () => data.value?.group.title || "主题",
  description: () => data.value?.group.description,
});
</script>

<template>
  <div>
    <header class="nav-banner">
      <div class="nav-wrap">
        <nav class="nav-crumbs" aria-label="面包屑">
          <NuxtLink to="/#categories">网站导航</NuxtLink>
          <template v-if="data">
            <UIcon name="i-tabler-chevron-right" />
            <NuxtLink :to="`/categories/${encodeURIComponent(data.category.id)}`">{{ data.category.title }}</NuxtLink>
          </template>
        </nav>
        <h1 v-if="data"><UIcon :name="data.category.icon" />{{ data.group.title }}</h1>
        <p v-if="data?.group.description">{{ data.group.description }}</p>
        <NavigationDrawing motif="orbit" />
      </div>
    </header>
    <div class="nav-wrap nav-body">
      <div v-if="data" class="nav-block-top nav-topic-tools">
        <span>共 {{ data.total }} 个网站</span>
        <USelect v-model="sort" :items="sortItems" value-key="value" aria-label="站点排序" variant="outline" size="sm" />
        <NavigationViewToggle />
      </div>
      <NavigationSkeleton v-if="loading" />
      <UAlert v-else-if="missing || error" color="error" variant="soft" icon="i-tabler-alert-circle" :title="missing ? '找不到这个主题' : '主题加载失败'">
        <template #actions>
          <UButton v-if="missing" to="/#categories" label="返回目录" color="neutral" variant="soft" />
          <UButton v-else label="重试" color="neutral" variant="soft" @click="refresh()" />
        </template>
      </UAlert>
      <template v-else-if="data">
        <div v-if="entries.length" class="nav-grid" :class="{ 'is-list': layout === 'list' }">
          <NavigationLinkCard v-for="entry in entries" :key="entry.item.id" :entry="entry" />
        </div>
        <p v-else class="nav-empty">{{ data.total ? '这一页没有网站。' : '这个主题还没有收录网站。' }}</p>
        <UPagination
          v-if="data.total > size || page > 1"
          v-model:page="page"
          :total="data.total"
          :items-per-page="size"
          class="mt-7 flex justify-center"
        />
      </template>
    </div>
  </div>
</template>
