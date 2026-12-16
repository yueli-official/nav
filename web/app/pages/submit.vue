<script setup lang="ts">
import { AccountLoginButton } from "@yueli/ui/account-menu/pattern";
import { z } from "zod";
import type { NavigationResponse, SubmissionPolicy } from "~/types/navigation";

definePageMeta({ identityReauthentication: false });
useSeoMeta({ title: "推荐链接" });
const { call } = useApi();
const { loggedIn, login } = useAuth();
const { isAdministrator } = useMe();
const { data: catalog } = useNuxtData<NavigationResponse>("navigation-catalog");
const { data, status, error, refresh } = await useAsyncData("nav-public-submission-policy",
  () => call<{ policy: SubmissionPolicy }>("/api/v1/nav/submission-policy"));
const policy = computed(() => data.value?.policy);
const limit = computed(() => {
  const value = policy.value;
  if (!value) return 0;
  if (!loggedIn.value) return value.mode === "guest" ? value.guestDailyLimit : 0;
  if (isAdministrator.value) return value.adminDailyLimit;
  return value.mode !== "admin" ? value.userDailyLimit : 0;
});
const groups = computed(() => (catalog.value?.categories ?? []).flatMap(category =>
  category.groups.map(group => ({ value: group.id, label: category.title + " · " + group.title }))));
const schema = z.object({
  groupId: z.string().min(1, "请选择分组"),
  title: z.string().trim().min(1, "请输入名称").max(200),
  url: z.url({ protocol: /^https?$/, error: "请填写以 https:// 或 http:// 开头的网址" }).max(2048),
  description: z.string().trim().min(1, "请填写推荐理由").max(500),
});
const form = reactive({ groupId: "", title: "", url: "", description: "" });
const failure = useNavFailure();
const submitting = ref(false);
const submitted = ref(false);
async function submit() {
  if (!limit.value || submitting.value || submitted.value) return;
  submitting.value = true;
  failure.clear();
  try {
    await call("/api/v1/nav/submissions", { method: "POST", body: schema.parse(form) });
    submitted.value = true;
  } catch (reason) {
    failure.capture(reason, "推荐链接未能提交，请核对内容后重试。");
  } finally {
    submitting.value = false;
  }
}
</script>

<template>
  <div>
    <header class="nav-banner">
      <div class="nav-wrap">
        <nav class="nav-crumbs" aria-label="面包屑">
          <NuxtLink to="/">网站导航</NuxtLink><UIcon name="i-tabler-chevron-right" />推荐链接
        </nav>
        <h1>推荐一个网站</h1>
        <p>告诉大家，这个网站能帮你做什么。</p>
        <NavigationDrawing motif="route" />
      </div>
    </header>
    <div class="nav-wrap nav-body">
      <div class="nav-submission">
        <USkeleton v-if="status === 'pending'" class="h-40 rounded-lg" />
        <UAlert v-else-if="error" color="error" title="投稿设置加载失败">
          <template #actions><UButton label="重试" variant="outline" @click="refresh()" /></template>
        </UAlert>
        <UAlert v-else-if="submitted" color="success" variant="soft" title="推荐已提交审核" />
        <div v-else-if="limit === 0" class="nav-gate">
          <UIcon name="i-tabler-user-circle" />
          <h2>{{ policy?.mode === 'admin' ? '当前仅管理员可投稿' : '登录后即可推荐网站' }}</h2>
          <AccountLoginButton prominent v-if="!loggedIn && policy?.mode === 'user'" label="登录" @click="login('/submit')" />
        </div>
        <UAlert v-else-if="!groups.length" color="neutral" variant="soft" title="暂时没有可投稿的分组" />
        <UForm v-else :schema="schema" :state="form" class="space-y-5" @submit="submit">
          <div class="grid gap-5 sm:grid-cols-2">
            <UFormField label="网站名称" name="title" required>
              <UInput v-model="form.title" maxlength="200" class="w-full" />
            </UFormField>
            <UFormField label="主题" name="groupId" required>
              <USelect v-model="form.groupId" :items="groups" placeholder="选择主题" class="w-full" />
            </UFormField>
          </div>
          <UFormField label="网址" name="url" required>
            <UInput v-model="form.url" type="url" maxlength="2048" placeholder="https://" class="w-full" />
          </UFormField>
          <UFormField label="推荐理由" name="description" required>
            <UTextarea v-model="form.description" :rows="4" maxlength="500" class="w-full" />
          </UFormField>
          <NavFailureDetails :feedback="failure.feedback.value" />
          <div class="flex flex-wrap items-center justify-between gap-3">
            <p class="text-sm text-muted">24 小时内最多推荐 {{ limit }} 个网站</p>
            <UButton type="submit" label="提交审核" :loading="submitting" />
          </div>
        </UForm>
      </div>
    </div>
  </div>
</template>
