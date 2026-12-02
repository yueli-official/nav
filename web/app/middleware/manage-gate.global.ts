import requireAuth from "@yueli/identity-nuxt/app/middleware/auth";

export default defineNuxtRouteMiddleware(async (to, from) => {
  if (!to.path.startsWith("/manage")) return;
  try {
    const redirect = await requireAuth(to, from);
    if (redirect !== undefined) return redirect;
  } catch (cause) {
    const error = createError<{ returnTo?: string }>(cause as Error);
    error.data = { ...error.data, returnTo: to.fullPath };
    error.fatal = true;
    throw error;
  }
  const { user } = useAuth();
  const {
    canManage,
    accessStatus,
    accessSubject,
    accessError,
    refresh: refreshMe,
  } = useMe();
  if (
    accessSubject.value !== user.value?.sub ||
    !accessStatus.value.startsWith("ready_")
  ) {
    await refreshMe();
  }
  if (canManage.value) return;
  if (accessStatus.value === "error") {
    const failure = accessError.value?.failure;
    throw createError({
      statusCode: failure?.kind === "remote" ? failure.status : 503,
      fatal: true,
      data: { failure, returnTo: to.fullPath },
    });
  }
  throw createError({
    statusCode: 403,
    fatal: true,
    data: { suspended: accessStatus.value === "suspended" },
  });
});
