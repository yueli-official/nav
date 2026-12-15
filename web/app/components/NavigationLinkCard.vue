<script setup lang="ts">
import type { NavigationResult } from "~/types/navigation";
import { recordNavigationClick } from "~/utils/navigation";

const { entry } = defineProps<{ entry: NavigationResult }>();
const tone = computed(() => {
  if (entry.item.faviconRevision) return;
  return Array.from(entry.domain).reduce((sum, letter) => sum + letter.charCodeAt(0), 0) % 4;
});
</script>

<template>
  <a
    :href="entry.item.url"
    target="_blank"
    rel="noopener noreferrer"
    class="nav-card"
    :title="[entry.item.title, entry.domain, entry.item.description].filter(Boolean).join(' · ')"
    @click="recordNavigationClick(entry.item.id)"
  >
    <span class="nav-logo" :data-tone="tone" :class="{ 'has-icon': entry.item.faviconRevision }">
      <NavigationFavicon
        :id="entry.item.id"
        :title="entry.item.title"
        :revision="entry.item.faviconRevision"
        image-class="size-7"
      />
    </span>
    <span class="nav-card-copy">
      <strong>{{ entry.item.title }}</strong>
      <span>{{ entry.item.description || entry.domain }}</span>
    </span>
    <span v-if="entry.item.tags.length" class="nav-tags">
      <span v-for="tag in entry.item.tags.slice(0, 2)" :key="tag">#{{ tag }}</span>
    </span>
    <span class="nav-domain">{{ entry.domain }}</span>
    <UIcon name="i-tabler-arrow-up-right" class="nav-out" aria-hidden="true" />
  </a>
</template>
