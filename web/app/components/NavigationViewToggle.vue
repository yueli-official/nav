<script setup lang="ts">
const layout = useNavigationView();
</script>

<template>
  <div role="group" aria-label="显示方式" class="nav-views">
    <button type="button" aria-label="卡片视图" :aria-pressed="layout === 'grid'" @click="layout = 'grid'">
      <UIcon name="i-tabler-layout-grid" />
    </button>
    <button type="button" aria-label="列表视图" :aria-pressed="layout === 'list'" @click="layout = 'list'">
      <UIcon name="i-tabler-list" />
    </button>
  </div>
</template>
