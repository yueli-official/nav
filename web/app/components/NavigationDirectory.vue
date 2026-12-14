<script setup lang="ts">
import type { NavigationCategory, NavigationResponse } from "~/types/navigation";

const props = defineProps<{
  catalog: NavigationResponse;
  current?: NavigationCategory;
  selectedGroup?: string;
}>();
const layout = useNavigationView();
const directory = useTemplateRef("directory");

// 切换排列方式时，让正在浏览的标题或网站留在原处。
watch(layout, async () => {
  const root = directory.value;
  const edge = root?.querySelector(".nav-toolbar")?.getBoundingClientRect().bottom;
  if (!root || edge === undefined) return;
  const anchor = Array.from(root.querySelectorAll(".nav-block-top, .nav-card"))
    .find(item => item.getBoundingClientRect().top >= edge);
  if (!anchor) return;
  const top = anchor.getBoundingClientRect().top;
  if (top >= window.innerHeight) return;
  await nextTick();
  window.scrollBy({ top: anchor.getBoundingClientRect().top - top, behavior: "instant" });
});

const categories = computed(() => publishedNavigationCategories(props.catalog.categories));
const sections = computed(() => {
  const list = props.current ? [props.current] : categories.value;
  const entries = Map.groupBy(flattenNavigation(props.catalog), entry => entry.groupId);
  return list.flatMap(category => category.groups
    .filter(group => props.current ? !props.selectedGroup || props.selectedGroup === group.id : group.linkCount > 0)
    .map(group => ({
      group,
      items: entries.get(group.id) ?? [],
    })));
});
</script>

<template>
  <div ref="directory" class="nav-directory">
    <DirectoryToolbar :categories="categories" :count="catalog.stats.linkCount" :current="current" />
    <div class="nav-collection">
      <nav v-if="current" class="nav-topic-filter" aria-label="主题导航">
        <NuxtLink :to="{ path: $route.path }" :class="{ selected: !selectedGroup }">全部主题</NuxtLink>
        <NuxtLink
          v-for="group in current.groups" :key="group.id"
          :to="{ path: $route.path, query: { group: group.id } }"
          :class="{ selected: selectedGroup === group.id }"
        >{{ group.title }}</NuxtLink>
      </nav>
      <section
        v-for="{ group, items } in sections"
        :id="`topic-${group.id}`" :key="group.id"
        class="nav-block" :aria-labelledby="`label-${group.id}`"
      >
        <div class="nav-block-top">
          <h2 :id="`label-${group.id}`">
            <NuxtLink :to="`/topics/${encodeURIComponent(group.id)}`">
              {{ group.title }}<UIcon name="i-tabler-chevron-right" />
            </NuxtLink>
          </h2>
          <span class="nav-count">{{ group.linkCount }} 个网站</span>
        </div>
        <div v-if="items.length" class="nav-grid" :class="{ 'is-list': layout === 'list' }">
          <NavigationLinkCard v-for="entry in items" :key="entry.item.id" :entry="entry" />
        </div>
        <p v-else class="nav-empty">这个主题还没有收录网站。</p>
        <NuxtLink
          v-if="group.linkCount > items.length"
          class="nav-more"
          :to="`/topics/${encodeURIComponent(group.id)}`"
        >查看全部 {{ group.linkCount }} 个网站<UIcon name="i-tabler-arrow-right" /></NuxtLink>
      </section>
      <p v-if="!sections.length" class="nav-empty">暂时没有收录网站。</p>
    </div>
  </div>
</template>
