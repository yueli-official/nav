<script setup lang="ts">
import type { NavigationResponse } from "~/types/navigation";

definePageMeta({ key: route => String(route.params.categoryId) });
const route = useRoute();
const { data } = useNuxtData<NavigationResponse>("navigation-catalog");
const category = computed(() => data.value?.categories.find(c => c.id === route.params.categoryId));
const groupId = computed(() => {
  const query = route.query.group;
  const id = Array.isArray(query) ? query[0] : query;
  return category.value?.groups.find(g => g.id === id)?.id;
});
if (data.value && !category.value) {
  throw createError({ statusCode: 404, statusMessage: "Category not found" });
}
useSeoMeta({
  title: () => category.value?.title,
  description: () => category.value?.description,
  ogTitle: () => category.value?.title,
  ogDescription: () => category.value?.description,
});
</script>

<template>
  <div v-if="category && data">
    <header class="nav-banner">
      <div class="nav-wrap">
        <nav class="nav-crumbs" aria-label="面包屑">
          <NuxtLink to="/#categories">网站导航</NuxtLink>
          <UIcon name="i-tabler-chevron-right" />分类
        </nav>
        <h1><UIcon :name="category.icon" />{{ category.title }}</h1>
        <p v-if="category.description">{{ category.description }}</p>
        <NavigationDrawing motif="layers" />
      </div>
    </header>
    <div class="nav-wrap nav-body">
      <NavigationDirectory :catalog="data" :current="category" :selected-group="groupId" />
    </div>
  </div>
</template>
