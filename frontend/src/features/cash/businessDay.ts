import { useQuery } from "@tanstack/react-query";
import { api } from "../../shared/api/client";
import { useOrganizationId } from "../../shared/auth/session";

export const currentDayKey = (orgId: string) => ["organizations", orgId, "business-days", "current"];

/** The open business day of the worker's point of sale; data is null until "Abrir día". */
export function useCurrentBusinessDay() {
  const orgId = useOrganizationId();
  return useQuery({ queryKey: currentDayKey(orgId), queryFn: () => api.currentBusinessDay(orgId) });
}
