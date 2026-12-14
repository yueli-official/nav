<script setup lang="ts">
import { portalRecommendations } from "~/data/portal";

defineProps<{ placeholder?: string }>();

const { open, closeSearch } = useNavigationSearch();
const query = ref("");
const searchInput = useTemplateRef<{ focus: () => void }>("search-input");
const searching = computed(() => Boolean(query.value.trim()));
const results = usePortalSearchResults(query);
const displayedEntries = computed(() => searching.value ? results.value : portalRecommendations);
watch(open, () => { query.value = ""; });

async function openFirstResult() {
  const first = displayedEntries.value[0];
  if (!first) return;
  if (first.id) recordNavigationClick(first.id);
  closeSearch();
  await navigateTo(first.url, { external: true });
}
</script>

<template>
  <UModal
    v-model:open="open"
    title="搜索站群入口"
    :close="false"
    :ui="{ content: 'nav-public nav-dialog' }"
    @after:enter="searchInput?.focus()"
  >
    <template #content>
      <div class="nav-dialog-top">
        <NavigationSearch
          ref="search-input"
          v-model="query"
          compact
          :placeholder="placeholder || '搜索工具、文档或站点名称'"
          @submit="openFirstResult"
        />
        <UButton aria-label="关闭搜索" color="neutral" variant="ghost" icon="i-tabler-x" @click="closeSearch" />
      </div>
      <div class="nav-dialog-list">
        <p class="nav-eyebrow" aria-live="polite">{{ searching ? `找到 ${results.length} 个入口` : '常用入口' }}</p>
        <ul v-if="displayedEntries.length">
          <li v-for="entry in displayedEntries" :key="entry.id || entry.url">
            <PortalEntryLink :entry="entry" @click="closeSearch" />
          </li>
        </ul>
        <p v-else class="nav-empty" role="status">没有匹配的入口，试试更短的关键词。</p>
      </div>
      <div class="nav-dialog-foot"><kbd>Enter</kbd>打开第一项 <kbd>Esc</kbd>关闭</div>
    </template>
  </UModal>
</template>
