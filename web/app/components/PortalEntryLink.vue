<script setup lang="ts">
import type { PortalEntry } from "~/data/portal";
defineProps<{ entry: PortalEntry }>();
</script>

<template>
  <a :href="entry.url" class="nav-entry" @click="entry.id && recordNavigationClick(entry.id)">
    <span class="nav-logo">
      <NavigationFavicon
        v-if="entry.id"
        :id="entry.id"
        :title="entry.title"
        :revision="entry.faviconRevision"
      />
      <UIcon v-else :name="entry.icon" />
    </span>
    <span class="nav-card-copy">
      <strong>{{ entry.title }}</strong>
      <span>{{ entry.site }} · {{ entry.action }}</span>
    </span>
    <UIcon name="i-tabler-arrow-up-right" class="nav-out" aria-hidden="true" />
  </a>
</template>
