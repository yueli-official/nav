<script setup lang="ts">
import { Card } from "@yueli/ui/base";
import { kindLabel } from "~/utils/navigation";
import type { NavigationResult } from "~/types/navigation";

const { entry, showContext = false } = defineProps<{
  entry: NavigationResult;
  showContext?: boolean;
}>();
function recordClick() {
  recordNavigationClick(entry.item.id);
}
</script>

<template>
  <Card
    as="a"
    :href="entry.item.url"
    target="_blank"
    rel="noopener noreferrer"
    variant="outline"
    appearance="gloss"
    :effect="['spotlight', 'border']"
    :motion="{ follow: true }"
    motion-trigger="interaction"
    :ui="{ body: 'p-4 sm:p-4' }"
    class="group block h-full min-w-0 rounded-xl focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-primary"
    @click="recordClick"
  >
    <div class="flex min-w-0 items-start gap-3">
      <span
        class="grid size-10 shrink-0 place-items-center overflow-hidden rounded-lg bg-primary/10 text-primary ring-1 ring-primary/15 dark:bg-[var(--yueli-surface-inset)]"
      >
        <NavigationFavicon
          :id="entry.item.id"
          :title="entry.item.title"
          :revision="entry.item.faviconRevision"
        />
      </span>

      <div class="min-w-0 flex-1">
        <div class="flex min-w-0 items-center gap-2">
          <h3
            class="line-clamp-1 font-display font-semibold text-highlighted transition group-hover:text-primary"
          >
            {{ entry.item.title }}
          </h3>
          <UIcon
            name="i-tabler-arrow-up-right"
            class="size-4 shrink-0 text-dimmed transition group-hover:translate-x-0.5 group-hover:-translate-y-0.5 group-hover:text-primary"
          />
        </div>
        <p class="mt-0.5 line-clamp-1 text-xs text-muted">{{ entry.domain }}</p>
      </div>
    </div>

    <p v-if="entry.item.featured && entry.item.description" class="mt-2 line-clamp-2 text-sm leading-5 text-toned">
      {{ entry.item.description }}
    </p>

    <div class="mt-2 flex min-w-0 items-center gap-2">
      <UBadge
        :label="kindLabel(entry.item.kind)"
        color="primary"
        variant="subtle"
        size="sm"
      />
      <UBadge
        v-if="entry.item.clickCount > 0"
        :label="`热门 ${entry.item.clickCount}`"
        icon="i-tabler-flame"
        color="warning"
        variant="subtle"
        size="sm"
      />
      <span
        v-for="tag in entry.item.tags.slice(0, 2)"
        :key="tag"
        class="truncate text-xs text-muted"
        >#{{ tag }}</span
      >
    </div>

    <p
      v-if="showContext"
      class="mt-3 flex items-center gap-1.5 border-t border-default pt-3 text-xs text-muted"
    >
      <UIcon :name="entry.categoryIcon" class="size-4" />
      {{ entry.categoryTitle }} / {{ entry.groupTitle }}
    </p>
  </Card>
</template>
