<script setup lang="ts">
import type { NavigationCategory } from "~/types/navigation";

defineProps<{
  categories: NavigationCategory[];
  count: number;
  current?: NavigationCategory;
}>();

const route = useRoute();
</script>

<template>
  <aside class="nav-rail">
    <nav class="nav-tree" aria-label="导航分类">
      <NuxtLink to="/#categories" class="nav-root" :class="{ selected: !current && !route.hash.startsWith('#topic-') && route.hash !== '#sites' }">
        <UIcon name="i-tabler-layout-grid" /><span>全部<span class="nav-long">网站</span></span> <small>{{ count }}</small>
      </NuxtLink>
      <div v-for="category in categories" :key="category.id" class="nav-branch">
        <NuxtLink
          :to="`/categories/${encodeURIComponent(category.id)}`"
          class="nav-root"
          :class="{ selected: current?.id === category.id }"
        >
          <UIcon :name="category.icon" />{{ category.title }}
          <UIcon name="i-tabler-chevron-right" class="nav-chevron" />
        </NuxtLink>
        <div v-if="!current" class="nav-leaves">
          <NuxtLink
            v-for="group in category.groups.filter(g => g.linkCount)"
            :key="group.id"
            :to="{ hash: '#topic-' + group.id }"
            :class="{ selected: route.hash === '#topic-' + group.id }"
          >
            {{ group.title }}<small aria-hidden="true">{{ group.linkCount }}</small>
          </NuxtLink>
        </div>
      </div>
      <NuxtLink to="/#sites" class="nav-root" :class="{ selected: route.hash === '#sites' }">
        <UIcon name="i-tabler-grid-dots" /><span><span class="nav-long">月离</span>站群</span>
      </NuxtLink>
    </nav>
  </aside>
</template>
