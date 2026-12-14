<script setup lang="ts">
import type { NavigationCategory } from "~/types/navigation";
import type { DropdownMenuItem } from "@nuxt/ui";

const props = defineProps<{
  categories: NavigationCategory[];
  count: number;
  current?: NavigationCategory;
}>();

const route = useRoute();
const topics = computed<DropdownMenuItem[][]>(() => props.categories.map(category => [
  { type: "label", label: category.title, icon: category.icon },
  ...category.groups.filter(group => group.linkCount > 0).map(group => ({
    label: group.title,
    to: { hash: "#topic-" + group.id },
    active: route.hash === "#topic-" + group.id,
  })),
]));
</script>

<template>
  <div class="nav-toolbar">
    <nav class="nav-categories" aria-label="导航分类">
      <NuxtLink to="/#categories" :aria-current="!current ? 'page' : undefined">
        <UIcon name="i-tabler-layout-grid" />
        <span>全部<span class="nav-long">网站</span></span>
        <small>{{ count }}</small>
      </NuxtLink>
      <NuxtLink
        v-for="category in categories" :key="category.id"
        :to="`/categories/${encodeURIComponent(category.id)}`"
        :aria-current="current?.id === category.id ? 'page' : undefined"
      >
        <UIcon :name="category.icon" />{{ category.title }}
      </NuxtLink>
    </nav>
    <UDropdownMenu
      v-if="!current && topics.length" :items="topics"
      :content="{ align: 'end', sideOffset: 8 }"
      :ui="{ content: 'min-w-48 max-h-[min(26rem,65dvh)] overflow-y-auto' }"
    >
      <button class="nav-index" type="button" aria-label="主题索引">
        <UIcon name="i-tabler-list-tree" />
        <span class="nav-long">主题索引</span>
        <UIcon class="nav-long" name="i-tabler-chevron-down" />
      </button>
    </UDropdownMenu>
    <NavigationViewToggle />
  </div>
</template>
