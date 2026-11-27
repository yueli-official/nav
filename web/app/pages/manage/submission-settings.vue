<script setup lang="ts">
import { useActionFeedback } from "@yueli/ui/feedback";
import type { SubmissionPolicy } from "~/types/navigation";

definePageMeta({ layout: "manage", middleware: "auth" });
useSeoMeta({ title: "投稿设置 · 月离导航" });

const { call } = useApi();
const { can } = useMe();
const editable = computed(() => can("nav.settings.manage"));
const { data, error, status, refresh } = await useAsyncData("nav-submission-settings",
  () => call<{ policy: SubmissionPolicy }>("/api/v1/nav/submission-policy"));
const form = ref<SubmissionPolicy>();
watch(data, value => { if (value) form.value = { ...value.policy }; }, { immediate: true });
const modes = [
  { label: "允许游客和登录用户", value: "guest" },
  { label: "仅登录用户和管理员", value: "user" },
  { label: "仅管理员", value: "admin" },
];
const modified = computed(() => JSON.stringify(form.value) !== JSON.stringify(data.value?.policy));
const feedback = useActionFeedback();
const failure = useNavFailure();
async function save() {
  if (!editable.value || !form.value || !modified.value || feedback.status.value === "pending") return;
  failure.clear();
  try {
    await feedback.run(async () => {
      data.value = await call<{ policy: SubmissionPolicy }>("/api/v1/admin/nav/submission-policy", {
        method: "PUT", body: form.value,
      });
    });
  } catch (reason) {
    failure.capture(reason, "投稿设置未保存，请刷新核对后重试。");
  }
}
</script>

<template>
  <ManagePage id="submission-settings" title="投稿设置" icon="i-tabler-link">
    <template #actions>
      <UButton to="/manage/settings" label="返回站点设置" variant="ghost" color="neutral" />
      <UButton v-if="editable" label="保存" :disabled="!modified" :loading="feedback.status.value === 'pending'" @click="save" />
    </template>
    <USkeleton v-if="status === 'pending'" class="h-48 rounded-lg" />
    <UAlert v-else-if="error" title="投稿设置加载失败" color="error" variant="soft">
      <template #actions><UButton label="重新加载" variant="outline" @click="refresh()" /></template>
    </UAlert>
    <UCard v-else-if="form">
      <template #header>
        <p class="text-sm text-muted">每个游客或账户按滚动 24 小时计数。提交后由管理员审核。</p>
      </template>
      <fieldset :disabled="!editable || feedback.status.value === 'pending'" class="space-y-4">
        <UFormField label="谁可以投稿"><USelect v-model="form.mode" :items="modes" aria-label="谁可以投稿" class="w-full sm:w-64" /></UFormField>
        <div class="grid gap-4 sm:grid-cols-3">
          <UFormField label="游客次数"><UInputNumber v-model="form.guestDailyLimit" :min="1" :max="1000" :disabled="form.mode !== 'guest'" aria-label="游客次数" class="w-full" /></UFormField>
          <UFormField label="登录用户次数"><UInputNumber v-model="form.userDailyLimit" :min="1" :max="1000" :disabled="form.mode === 'admin'" aria-label="登录用户次数" class="w-full" /></UFormField>
          <UFormField label="管理员次数"><UInputNumber v-model="form.adminDailyLimit" :min="1" :max="9999" aria-label="管理员次数" class="w-full" /></UFormField>
        </div>
      </fieldset>
      <p v-if="feedback.status.value === 'success' && !modified" role="status" class="mt-3 text-sm text-muted">已保存</p>
      <NavFailureDetails :feedback="failure.feedback.value" />
    </UCard>
  </ManagePage>
</template>
