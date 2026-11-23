import { Navigate, Outlet } from "react-router";
import type { Role } from "../api/schemas";
import { PrincipalContext, landingFor, useSession } from "./session";

/**
 * Renders child routes only for the given roles. This is a navigation aid:
 * the API enforces authorization on every request.
 */
export function RequireRole({ roles }: { roles: Role[] }) {
  const session = useSession();
  if (session.isPending) return <p className="muted">Cargando…</p>;
  const principal = session.data;
  if (!principal) return <Navigate to="/sign-in" replace />;
  if (!roles.includes(principal.role)) return <Navigate to={landingFor(principal.role)} replace />;
  return (
    <PrincipalContext value={principal}>
      <Outlet />
    </PrincipalContext>
  );
}

/** "/" sends each user to their landing page, or to sign-in. */
export function HomeRedirect() {
  const session = useSession();
  if (session.isPending) return <p className="muted">Cargando…</p>;
  return <Navigate to={session.data ? landingFor(session.data.role) : "/sign-in"} replace />;
}
