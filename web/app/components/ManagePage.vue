<script setup lang="ts">
import { AdminPageTemplate } from "@yueli/ui/templates";

defineOptions({ inheritAttrs: false });

withDefaults(
  defineProps<{
    id: string;
    title: string;
    icon?: string;
    bodyClass?: string;
    mainId?: string;
  }>(),
  { bodyClass: "", mainId: "manage-main" },
);
const slots = useSlots();
</script>

<template>
  <AdminPageTemplate
    v-bind="$attrs"
    :id="id"
    :title="title"
    :icon="icon || 'i-tabler-layout-grid'"
    :body-class="bodyClass"
  >
    <template v-if="slots.tools" #tools><slot name="tools" /></template>
    <template v-if="slots.actions" #actions><slot name="actions" /></template>

    <div
      v-if="slots.toolbar || slots['toolbar-left'] || slots['toolbar-right']"
      class="yueli-card flex flex-wrap items-center justify-between gap-3 px-4 py-3 sm:px-5"
      data-manage-page-toolbar
    >
      <div class="flex min-w-0 flex-1 flex-wrap items-center gap-2">
        <slot name="toolbar-left" />
        <slot name="toolbar" />
      </div>
      <div v-if="slots['toolbar-right']" class="flex items-center gap-2">
        <slot name="toolbar-right" />
      </div>
    </div>

    <slot />
    <template v-if="slots.footer" #footer><slot name="footer" /></template>
  </AdminPageTemplate>
</template>
