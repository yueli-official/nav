<script setup lang="ts">
defineProps<{ placeholder: string; compact?: boolean }>();
const query = defineModel<string>({ required: true });
const input = useTemplateRef<HTMLInputElement>("search-input");
const emit = defineEmits<{ submit: [] }>();
const composing = ref(false);

function focus() {
  input.value?.focus();
}
function clearSearch() {
  query.value = "";
  focus();
}
function submit() {
  if (!composing.value) emit("submit");
}

defineExpose({ focus });
</script>

<template>
  <form role="search" class="nav-search" :class="{ 'nav-search-compact': compact }" @submit.prevent="submit">
    <UIcon name="i-tabler-search" aria-hidden="true" />
    <input
      ref="search-input"
      v-model="query"
      :placeholder="placeholder"
      autocomplete="off"
      enterkeyhint="search"
      aria-label="搜索站群入口"
      @compositionstart="composing = true"
      @compositionend="composing = false"
    />
    <UButton
      v-if="query"
      type="button"
      color="neutral"
      variant="ghost"
      size="sm"
      icon="i-tabler-x"
      aria-label="清空搜索"
      @click="clearSearch"
    />
    <button v-if="!compact" type="submit" aria-label="查找网站">
      <UIcon name="i-tabler-arrow-right" />
    </button>
  </form>
</template>
