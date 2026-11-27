<script setup lang="ts">
import type { AccountMenuAction } from "@yueli/ui/account-menu/pattern";

const { widthClass, brandName, brandLogoUrl } = defineProps<{
  widthClass: string;
  brandName?: string;
  brandLogoUrl?: string;
}>();
const { openSearch } = useNavigationSearch();
const { brand } = useSiteRuntime();
const { user } = useAuth();
const {
  accessStatus,
  accessError,
  refresh: refreshMe,
  clear: clearMe,
} = useMe();
const accountActions = computed<readonly AccountMenuAction[]>(() => {
  if (!user.value) return [];
  switch (accessStatus.value) {
    case "ready_manage":
      return [
        {
          label: "控制台",
          icon: "i-tabler-layout-dashboard",
          to: "/manage",
        },
      ];
    case "ready_no_access":
      return [
        {
          label: "本站未开放链接投稿",
          icon: "i-tabler-user-off",
          disabled: true,
        },
      ];
    case "suspended":
      return [
        {
          label: "本站成员资格已暂停",
          description: "公开导航仍可浏览；已认证操作暂不可用",
          icon: "i-tabler-user-pause",
          disabled: true,
        },
      ];
    case "error":
      return [
        {
          label: "本站权限状态不可用 · 重试",
          description: accessError.value?.correlationId
            ? `读取失败，参考编号：${accessError.value.correlationId}`
            : "未能读取本站授权",
          icon: "i-tabler-refresh-alert",
          onSelect: async () => {
            await refreshMe();
          },
        },
      ];
    case "resolving":
    case "signed_out":
      return [
        {
          label: "正在确认本站权限",
          description: "正在读取本站授权",
          icon: "i-tabler-loader-2",
          disabled: true,
        },
      ];
  }
});
if (import.meta.client) {
  watch(
    () =>
      user.value
        ? `${user.value.sub}:${user.value.userKey || ""}`
        : null,
    (identity) => {
      if (!identity) clearMe();
      else void refreshMe();
    },
    { immediate: true },
  );
}
const { loggedIn: headerLoggedIn } = useAuth();
</script>

<template>
  <header
    class="yueli-topbar sticky top-0 z-30 border-b border-default backdrop-blur-xl"
  >
    <div
      class="mx-auto flex min-h-16 w-full flex-wrap items-center gap-x-3 gap-y-2 px-4 py-2 sm:px-6 lg:px-8"
      :class="widthClass"
    >
      <NuxtLink
        to="/"
        class="group flex min-w-0 flex-1 items-center gap-2 sm:flex-none sm:gap-3 rounded-lg focus-visible:outline-2 focus-visible:outline-offset-4 focus-visible:outline-primary"
      >
        <img v-if="brandLogoUrl" :src="brandLogoUrl" alt="" width="36" height="36" class="size-9 shrink-0 object-contain" />
        <span v-else
          class="grid size-9 shrink-0 place-items-center rounded-xl bg-primary text-inverted shadow-sm"
        >
          <UIcon name="i-tabler-compass" class="size-5" />
        </span>
        <span class="min-w-0">
          <span
            class="font-display block truncate text-base font-semibold tracking-tight text-highlighted"
            >{{ brandName || brand }}</span
          >
        </span>
      </NuxtLink>

      <nav
        aria-label="主导航"
        class="order-last flex basis-full flex-wrap gap-1 border-t border-default pt-2 sm:order-none sm:ml-3 sm:basis-auto sm:border-0 sm:pt-0"
      >
        <NuxtLink
          to="/#categories"
          class="rounded-md px-2.5 py-1.5 text-sm font-medium text-muted transition hover:bg-elevated hover:text-highlighted focus-visible:outline-2 focus-visible:outline-primary"
          active-class=""
          aria-current-value="false"
        >
          导航
        </NuxtLink>
        <NuxtLink
          to="/#sites"
          class="rounded-md px-2.5 py-1.5 text-sm font-medium text-muted transition hover:bg-elevated hover:text-highlighted focus-visible:outline-2 focus-visible:outline-primary"
          active-class=""
          aria-current-value="false"
        >
          站群
        </NuxtLink>
      </nav>

      <div class="ml-auto flex shrink-0 items-center gap-1">
        <UButton
          color="neutral"
          variant="soft"
          icon="i-tabler-search"
          aria-label="搜索"
          square
          @click="openSearch"
        />
        <UTooltip text="切换颜色模式">
          <UColorModeButton
            color="neutral"
            variant="ghost"
            aria-label="切换颜色模式"
          />
        </UTooltip>
        <YSiteLauncher />
        <ConsumerAccountControl :trigger-mode="headerLoggedIn ? 'collapsed' : 'inline'" :context-actions="accountActions" />
      </div>
    </div>
  </header>
</template>
