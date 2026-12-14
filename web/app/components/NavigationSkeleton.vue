<template>
  <div class="nav-grid" aria-label="正在加载导航内容" aria-busy="true">
    <USkeleton v-for="index in 9" :key="index" class="h-24 rounded-xl" />
  </div>
</template>
