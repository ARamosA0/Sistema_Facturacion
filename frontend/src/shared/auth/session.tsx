import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createContext, useContext } from "react";
import { useNavigate } from "react-router";
import { ApiError, api } from "../api/client";
import type { Principal, Role } from "../api/schemas";

export const meQueryKey = ["me"] as const;

async function fetchSession(): Promise<Principal | null> {
  try {
    return await api.me();
  } catch (err) {
    if (err instanceof ApiError && err.status === 401) return null;
    throw err;
  }
}

/** Current principal as reported by GET /v1/me; null when signed out. */
export function useSession() {
  return useQuery({ queryKey: meQueryKey, queryFn: fetchSession, retry: false, staleTime: Infinity });
}

/**
 * Set by RequireRole from the same render that checked the session, so routes
 * below a guard never observe a signed-out (null) principal.
 */
export const PrincipalContext = createContext<Principal | null>(null);

/** Principal inside routes already protected by RequireRole. */
export function usePrincipal(): Principal {
  const principal = useContext(PrincipalContext);
  if (!principal) throw new Error("usePrincipal used outside an authenticated route");
  return principal;
}

/** Organization of an owner or worker; derived from the session, never from user input. */
export function useOrganizationId(): string {
  const p = usePrincipal();
  if (!p.organization_id) throw new Error("principal has no organization");
  return p.organization_id;
}

export function landingFor(role: Role): string {
  switch (role) {
    case "admin":
      return "/organizations";
    case "owner":
      return "/organization";
    case "worker":
      return "/sales";
  }
}

export function useSignIn() {
  const client = useQueryClient();
  const navigate = useNavigate();
  return useMutation({
    mutationFn: ({ email, password }: { email: string; password: string }) => api.signIn(email, password),
    onSuccess: (principal) => {
      client.clear(); // drop any data cached for a previous user
      client.setQueryData(meQueryKey, principal);
      navigate(landingFor(principal.role), { replace: true });
    },
  });
}

export function useSignOut() {
  const client = useQueryClient();
  const navigate = useNavigate();
  return useMutation({
    mutationFn: () => api.signOut().catch((err: unknown) => {
      // An already expired session is signed out anyway.
      if (!(err instanceof ApiError && err.status === 401)) throw err;
    }),
    onSuccess: () => {
      client.clear();
      client.setQueryData(meQueryKey, null);
      navigate("/sign-in", { replace: true });
    },
  });
}
