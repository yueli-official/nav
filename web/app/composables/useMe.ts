import type { ApiFailure } from "@yueli/http-runtime";
import type { NavMeView } from "~/types/navigation";
import {
  hasNavManagementAccess,
  resolveNavAccessStatus,
} from "~/utils/nav-access";

export type NavAccessStatus =
  | "signed_out"
  | "resolving"
  | "ready_manage"
  | "ready_no_access"
  | "suspended"
  | "error";

interface NavAccessError {
  message: string;
  correlationId?: string;
  failure?: ApiFailure;
}

interface NavAccessSnapshot {
  subject: string | null;
  status: NavAccessStatus;
  me: NavMeView | null;
  error: NavAccessError | null;
  requestId: number;
}

function toAccessError(failure: unknown): NavAccessError {
  const feedback = navFailureFeedback(failure, "本站权限状态暂时不可用，请稍后重试。");
  return { message: feedback.message, correlationId: feedback.technical.traceId, failure: feedback.failure };
}

// Effective access comes from this Nav instance, never Identity role claims
// or a browser-visible operator subject list.
export function useMe() {
  const { call } = useApi();
  const { user } = useAuth();
  const access = useState<NavAccessSnapshot>("nav-access-v3", () => ({
    subject: null,
    status: "signed_out",
    me: null,
    error: null,
    requestId: 0,
  }));
  const me = computed(() => access.value.me);
  const accessStatus = computed(() => access.value.status);
  const accessError = computed(() => access.value.error);
  const accessSubject = computed(() => access.value.subject);

  function clear() {
    access.value = {
      subject: null,
      status: "signed_out",
      me: null,
      error: null,
      requestId: access.value.requestId + 1,
    };
  }

  async function refresh(): Promise<NavMeView | null> {
    const expectedSubject = user.value?.sub?.trim() || null;
    const expectedUserKey = user.value?.userKey?.trim() || expectedSubject;
    if (!expectedSubject || !expectedUserKey) {
      clear();
      return null;
    }
    const requestId = access.value.requestId + 1;
    access.value = {
      subject: expectedSubject,
      status: "resolving",
      me: null,
      error: null,
      requestId,
    };
    try {
      const resolved = (await call<{ me: NavMeView }>("/api/v1/me")).me;
      if (
        access.value.requestId !== requestId ||
        user.value?.sub !== expectedSubject
      ) {
        return null;
      }
      if (
        !resolved.authenticated ||
        resolved.sub !== expectedSubject ||
        resolved.userKey !== expectedUserKey
      ) {
        throw new Error("Nav access subject does not match the active session");
      }

      access.value = {
        subject: expectedSubject,
        status:
          resolved.membership?.status === "suspended"
            ? "suspended"
            : resolveNavAccessStatus(resolved),
        me: resolved,
        error: null,
        requestId,
      };
      return resolved;
    } catch (failure) {
      if (
        access.value.requestId !== requestId ||
        user.value?.sub !== expectedSubject
      ) {
        return null;
      }
      access.value = {
        subject: expectedSubject,
        status: "error",
        me: null,
        error: toAccessError(failure),
        requestId,
      };
      return null;
    }
  }

  const isAdministrator = computed(
    () => me.value?.isAdministrator ?? false,
  );
  const can = (capability: string) =>
    me.value?.capabilities.includes(capability) ?? false;
  const canManage = computed(() => hasNavManagementAccess(me.value));

  return {
    me,
    isAdministrator,
    can,
    canManage,
    accessStatus,
    accessError,
    accessSubject,
    refresh,
    clear,
  };
}
