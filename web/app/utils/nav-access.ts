import type { NavMeView } from "../types/navigation";

export const navManagementCapabilities = [
  "nav.link.submit",
  "nav.link.update",
  "nav.link.moderate",
  "nav.structure.manage",
  "nav.health_check.run",
  "nav.settings.manage",
] as const;

export type NavResolvedAccessStatus =
  | "ready_manage"
  | "ready_no_access";

export function hasNavManagementAccess(me: NavMeView | null): boolean {
  if (!me) return false;
  return navManagementCapabilities.some((capability) =>
    me.capabilities.includes(capability),
  );
}

export function resolveNavAccessStatus(me: NavMeView): NavResolvedAccessStatus {
  return hasNavManagementAccess(me) ? "ready_manage" : "ready_no_access";
}
