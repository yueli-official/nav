<script setup lang="ts">
defineProps<{ placeholder?: string }>();

const { open, closeSearch } = useNavigationSearch();
const query = ref("");
const searchInput = useTemplateRef<{ focus: () => void }>("search-input");
const { searching, results } = useNavigationSearchResults(query);
watch(open, () => { query.value = ""; });

async function openFirstResult() {
  const first = results.value[0];
  if (!first) return;
  recordNavigationClick(first.item.id);
  closeSearch();
  await navigateTo(first.item.url, { external: true });
}
</script>

<template>
  <UModal
    v-model:open="open"
    title="搜索网站"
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
          :placeholder="placeholder || '搜索网站、工具或教程'"
          @submit="openFirstResult"
        />
        <UButton aria-label="关闭搜索" color="neutral" variant="ghost" icon="i-tabler-x" @click="closeSearch" />
      </div>
      <div class="nav-dialog-list">
        <p v-if="results.length" class="nav-eyebrow" aria-live="polite">{{ searching ? `找到 ${results.length} 个网站` : '热门网站' }}</p>
        <ul v-if="results.length">
          <li v-for="entry in results" :key="entry.item.id">
            <NavigationLinkCard :entry="entry" @click="closeSearch" />
          </li>
        </ul>
        <p v-else class="nav-empty" role="status">{{ searching ? '没有匹配的网站，试试更短的关键词。' : '输入网站名、域名或关键词开始搜索。' }}</p>
      </div>
      <div class="nav-dialog-foot"><template v-if="results.length"><kbd>Enter</kbd>打开第一项</template> <kbd>Esc</kbd>关闭</div>
    </template>
  </UModal>
</template>
