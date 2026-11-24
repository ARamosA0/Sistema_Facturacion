import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createContext, useContext } from "react";
import { Outlet, useNavigate, useParams } from "react-router";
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

// The organization an admin acts on, from routes under /organizations/:orgId.
const RouteOrganization = createContext<string | null>(null);

/** Admin routes under /organizations/:orgId: pages below act on that organization. */
export function OrganizationRoute() {
  const { orgId = null } = useParams();
  return (
    <RouteOrganization.Provider value={orgId}>
      <Outlet />
    </RouteOrganization.Provider>
  );
}

/**
 * The organization a page acts on: the route's for an admin, the session's
 * for an owner or worker, never one typed in a form. The server authorizes it.
 */
export function useOrganizationId(): string {
  const routeOrg = useContext(RouteOrganization);
  const p = usePrincipal();
  const org = routeOrg ?? p.organization_id;
  if (!org) throw new Error("principal has no organization");
  return org;
}

/** Where the report pages live: the owner's own, or the admin's for the route's organization. */
export function useReportsPath(): string {
  const routeOrg = useContext(RouteOrganization);
  return routeOrg ? `/organizations/${routeOrg}/reports` : "/reports";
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
