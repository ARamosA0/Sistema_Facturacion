import { useQuery } from "@tanstack/react-query";
import { api } from "../../shared/api/client";
import { useOrganizationId } from "../../shared/auth/session";

export const currentSessionKey = (orgId: string) => ["organizations", orgId, "cash-sessions", "current"];

/** The open cash session of the worker's point of sale; data is null when the register is closed. */
export function useCurrentCashSession() {
  const orgId = useOrganizationId();
  return useQuery({ queryKey: currentSessionKey(orgId), queryFn: () => api.currentCashSession(orgId) });
}
