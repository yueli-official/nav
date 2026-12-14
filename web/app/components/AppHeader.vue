<script setup lang="ts">
import type { AccountMenuAction } from "@yueli/ui/account-menu/pattern";

const { brandName, brandLogoUrl } = defineProps<{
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
      return [];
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
const route = useRoute();
</script>

<template>
  <header class="nav-header">
    <div class="nav-wrap nav-header-inner">
      <NuxtLink to="/" class="nav-brand" aria-label="返回导航首页">
        <img :src="brandLogoUrl || '/favicon.svg'" alt="" width="34" height="34" />
        <span>{{ brandName || brand }}</span>
      </NuxtLink>

      <nav aria-label="主导航" class="nav-menu">
        <NuxtLink to="/#categories" :class="{ current: route.path !== '/submit' && route.hash !== '#sites' }">网站导航</NuxtLink>
        <NuxtLink to="/#sites" :class="{ current: route.hash === '#sites' }">月离站群</NuxtLink>
      </nav>

      <div class="nav-actions">
        <NuxtLink to="/submit" class="nav-suggest" aria-label="推荐链接">
          <UIcon name="i-tabler-plus" /><span>推荐链接</span>
        </NuxtLink>
        <UButton color="neutral" variant="ghost" icon="i-tabler-search" aria-label="搜索" square @click="openSearch" />
        <UTooltip text="切换颜色模式">
          <UColorModeButton color="neutral" variant="ghost" aria-label="切换颜色模式" />
        </UTooltip>
        <YSiteLauncher />
        <ConsumerAccountControl :trigger-mode="headerLoggedIn ? 'collapsed' : 'inline'" :context-actions="accountActions" />
      </div>
    </div>
  </header>
</template>
