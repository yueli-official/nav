<script setup lang="ts">
import { ManageClientBoundary } from "~/utils/manageComponents";
import {
  navSettingsSaveMessages,
  useNavSettingsProtection,
} from "~/utils/settings";
import { SiteProfileEditor } from "@yueli/site-profile";
import type {
  SiteProfile,
  SiteProfileReplaceResult,
} from "@yueli/site-profile/types";
import { useActionFeedback } from "@yueli/ui/feedback";
import { AdminSettingsTemplate } from "@yueli/ui/templates";
import { useVueSettingsWorkflow } from "@yueli/ui/settings/vue";
import type { NavigationSettingsResponse } from "~/types/navigation";

definePageMeta({ layout: "manage", middleware: "auth" });
useSeoMeta({ title: "站点设置 · 月离导航" });

const { can } = useMe();
const canManageSettings = computed(() => can("nav.settings.manage"));
const { call } = useApi();
const route = useRoute();
const router = useRouter();
type SectionKey = "site" | "search" | "footer";

const section = ref("site");
const sections = [
  {
    key: "site",
    label: "品牌",
    icon: "i-tabler-compass",
    description: "导航名称、品牌短句与图标",
    groups: [{ key: "site", title: "站点品牌" }],
  },
  {
    key: "search",
    label: "搜索",
    icon: "i-tabler-search",
    description: "设置搜索输入框的提示",
    groups: [{ key: "search", title: "全局搜索" }],
  },
  {
    key: "footer",
    label: "页脚",
    icon: "i-tabler-layout-bottombar",
    description: "公开页面底部的品牌说明",
    groups: [{ key: "footer", title: "页脚说明" }],
  },
] as const;
const profileForm = reactive<SiteProfile & {
  branding: { logoUrl?: string; faviconUrl?: string };
}>({
  identity: { name: "", tagline: "", description: "" },
  branding: {},
  announcement: { enabled: false, dismissible: false },
  support: { contacts: [] },
  footer: {
    tagline: "",
    copyright: "",
    linkGroups: [],
    social: [],
    legal: [],
    compliance: { records: [] },
  },
});
const searchPlaceholder = ref("");
const profileEditor = shallowRef<SiteProfileEditor>();
const settingsETag = ref("");
const settingsForm = useTemplateRef<{ submit: () => Promise<void> }>(
  "settings-form",
);
const saveFailure = useNavFailure({ "/searchPlaceholder": "searchPlaceholder", "/profile/identity/name": "name", "/profile/identity/tagline": "title", "/profile/identity/description": "description", "/profile/footer/tagline": "footerTagline", "/branding/logoUrl": "logoUrl", "/branding/faviconUrl": "faviconUrl", "/profile/branding/logoUrl": "logoUrl", "/profile/branding/faviconUrl": "faviconUrl" });
const saveError = saveFailure.message;
const {
  status: saveStatus,
  pending: markSaving,
  success: markSaved,
  reset: resetSave,
} = useActionFeedback();
const settingsState = useVueSettingsWorkflow({
  snapshot: () => ({
    profile: profileForm,
    searchPlaceholder: searchPlaceholder.value,
  }),
  restore: (snapshot) => {
    applyProfile(snapshot.profile);
    searchPlaceholder.value = snapshot.searchPlaceholder;
  },
});
const settingsTemplate = useTemplateRef("settings-template");
useNavSettingsProtection(
  () => settingsState.dirty.value,
  () => settingsTemplate.value!.requestLeave(),
);

const { data, pending, error, refresh } = await useAsyncData(
  "nav-settings",
  () => call<NavigationSettingsResponse>("/api/v1/admin/nav/settings"),
  { server: false },
);
const pageState = computed(() =>
  error.value ? "error" : pending.value || !profileEditor.value ? "loading" : "ready",
);
watch(
  data,
  (value) => {
    if (!value?.settings) return;
    profileEditor.value = new SiteProfileEditor(
      value.settings.schema,
      value.settings.snapshot,
    );
    applyProfile(profileEditor.value.draft);
    searchPlaceholder.value = value.settings.searchPlaceholder;
    settingsETag.value = value.settings.etag;
    nextTick(settingsState.capture);
  },
  { immediate: true },
);
watch(
  () => route.query.section,
  (value) => {
    section.value = sections.some((item) => item.key === value)
      ? (value as SectionKey)
      : "site";
  },
  { immediate: true },
);
watch(section, (value) => {
  if (route.query.section !== value)
    void router.replace({ query: { ...route.query, section: value } });
});

async function save() {
  if (!canManageSettings.value) return;
  markSaving();
  saveFailure.clear();
  try {
    if (!profileEditor.value) throw new Error("站点资料尚未加载");
    profileEditor.value.replaceDraft(toRaw(profileForm));
    const request = profileEditor.value.request(settingsETag.value);
    const response = await call<NavigationSettingsResponse>(
      "/api/v1/admin/nav/settings",
      {
        method: request.method,
        headers: request.headers,
        body: {
          profile: request.body.profile,
          searchPlaceholder: searchPlaceholder.value,
        },
      },
    );
    profileEditor.value.apply({
      snapshot: response.settings.snapshot,
      changed: true,
    } satisfies SiteProfileReplaceResult);
    settingsETag.value = response.settings.etag;
    applyProfile(profileEditor.value.draft);
    searchPlaceholder.value = response.settings.searchPlaceholder;
    await refresh();
    await refreshNuxtData(["nav-site-branding", "navigation-catalog"]);
    settingsState.capture();
    markSaved();
  } catch (failure) {
    resetSave();
    saveFailure.capture(failure, "保存失败，请稍后重试。");
  }
}

function applyProfile(profile: SiteProfile) {
  Object.assign(profileForm, structuredClone(profile));
}
function submitSettings() {
  void settingsForm.value?.submit();
}
function discard() {
  settingsState.discard();
  saveFailure.clear();
  resetSave();
}
</script>

<template>
  <UForm
    ref="settings-form"
    :state="{ profile: profileForm, searchPlaceholder }"
    class="contents"
    @submit="save"
  >
    <ManageClientBoundary :rows="4">
      <AdminSettingsTemplate
        ref="settings-template"
        v-model:active-section="section"
        id="settings"
        title="站点设置"
        :sections="sections"
        navigation-label="设置分区"
        :state="pageState"
        error-message="站点配置尚未初始化或服务不可用。"
        :dirty="settingsState.dirty.value"
        :status="saveStatus"
        :save-error="saveError"
        :disabled="!canManageSettings"
        :save-messages="navSettingsSaveMessages"
        :leave-messages="{
          title: '有未保存的更改',
          description: '离开后，当前页面的更改将丢失。',
          stay: '继续编辑',
          leave: '离开',
        }"
        @retry="refresh()"
        @discard="discard"
        @save="submitSettings"
      >
        <template #actions>
          <UButton v-if="canManageSettings" to="/manage/submission-settings" variant="soft" color="neutral" label="投稿设置" />
          <UButton
            to="/"
            target="_blank"
            color="neutral"
            variant="soft"
            icon="i-tabler-external-link"
            label="查看公开站点"
          />
        </template>

        <template #notice>
          <UAlert
            v-if="!canManageSettings"
            color="neutral"
            variant="subtle"
            icon="i-tabler-lock"
            title="只读设置"
            description="只有 Nav 管理员可以修改公开站点设置。"
          />
          <NavFailureDetails :feedback="saveFailure.feedback.value" />
        </template>

        <template #site>
            <div class="grid gap-5">
              <UFormField
                name="name" :error="saveFailure.feedback.value?.fieldErrors.name?.join(' ')"
                label="导航名称"
                description="显示在公开页左上角，并作为页面标题的品牌名称。"
                required
              >
                <UInput
                  v-model="profileForm.identity.name"
                  :disabled="!canManageSettings"
                  class="w-full"
                />
              </UFormField>
              <UFormField
                name="title" :error="saveFailure.feedback.value?.fieldErrors.title?.join(' ')"
                label="品牌短句"
                description="显示在导航名称下方。"
                required
              >
                <UInput
                  v-model="profileForm.identity.tagline"
                  :disabled="!canManageSettings"
                  class="w-full"
                />
              </UFormField>
              <UFormField
                name="description" :error="saveFailure.feedback.value?.fieldErrors.description?.join(' ')"
                label="站点描述"
                description="用一句话说明本站收录的内容。"
                required
              >
                <UTextarea
                  v-model="profileForm.identity.description"
                  :disabled="!canManageSettings"
                  :rows="4"
                  class="w-full"
                />
              </UFormField>
              <div class="grid gap-4 sm:grid-cols-2">
                <UFormField name="logoUrl" label="网站 Logo" help="填写公开 HTTPS 图片地址，留空使用默认图标。" :error="saveFailure.feedback.value?.fieldErrors.logoUrl?.join(' ')">
                  <UInput v-model="profileForm.branding.logoUrl" inputmode="url" :maxlength="2048" :disabled="!canManageSettings" class="w-full" />
                </UFormField>
                <UFormField name="faviconUrl" label="浏览器标签页图标" help="留空使用默认图标。" :error="saveFailure.feedback.value?.fieldErrors.faviconUrl?.join(' ')">
                  <UInput v-model="profileForm.branding.faviconUrl" inputmode="url" :maxlength="2048" :disabled="!canManageSettings" class="w-full" />
                </UFormField>
              </div>
            </div>
        </template>

        <template #search>
            <div class="grid gap-5">
              <UFormField
                name="searchPlaceholder" :error="saveFailure.feedback.value?.fieldErrors.searchPlaceholder?.join(' ')"
                label="搜索提示文案"
                description="建议说明可搜索的内容，不要重复写“点击搜索”。"
                required
              >
                <UInput
                  v-model="searchPlaceholder"
                  :disabled="!canManageSettings"
                  icon="i-tabler-search"
                  class="w-full"
                />
              </UFormField>
              <div
                class="grid gap-3 rounded-xl border border-default bg-elevated/45 p-4 text-sm sm:grid-cols-2"
              >
                <div>
                  <p class="font-medium text-highlighted">检索范围</p>
                  <p class="mt-1 leading-6 text-muted">
                    名称、描述、域名、分类、主题与标签
                  </p>
                </div>
                <div>
                  <p class="font-medium text-highlighted">快捷键</p>
                  <p class="mt-1 leading-6 text-muted">/、Ctrl K 或 Command K</p>
                </div>
              </div>
            </div>
        </template>

        <template #footer>
            <UFormField
              name="footerTagline" :error="saveFailure.feedback.value?.fieldErrors.footerTagline?.join(' ')"
              label="页脚标语"
              description="显示在所有公开页面底部，建议控制在一句话以内。"
              required
            >
              <UTextarea
                v-model="profileForm.footer.tagline"
                :disabled="!canManageSettings"
                :rows="3"
                class="w-full"
              />
            </UFormField>
        </template>
      </AdminSettingsTemplate>
    </ManageClientBoundary>
  </UForm>
</template>
