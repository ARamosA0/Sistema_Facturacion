import { NavLink, Outlet } from "react-router";
import { errorMessage } from "../shared/api/client";
import type { Role } from "../shared/api/schemas";
import { usePrincipal, useSignOut } from "../shared/auth/session";

const navigation: Record<Role, { to: string; label: string }[]> = {
  admin: [{ to: "/organizations", label: "Organizaciones" }],
  owner: [
    { to: "/organization", label: "Organización" },
    { to: "/points-of-sale", label: "Puntos de venta" },
    { to: "/workers", label: "Trabajadores" },
    { to: "/routes", label: "Rutas" },
    { to: "/departures", label: "Salidas" },
    { to: "/drivers", label: "Conductores" },
    { to: "/reports/days", label: "Días operativos" },
    { to: "/reports/daily", label: "Reporte diario" },
  ],
  worker: [
    { to: "/sales", label: "Ventas" },
    { to: "/cash", label: "Caja" },
    { to: "/sales/new", label: "Vender" },
    { to: "/reports/daily", label: "Reporte diario" },
  ],
};

export function AppLayout() {
  const principal = usePrincipal();
  const signOut = useSignOut();

  return (
    <div className="shell">
      <header className="topbar">
        <span className="brand">Sistema de Facturación</span>
        <nav aria-label="Principal">
          {navigation[principal.role].map((item) => (
            <NavLink key={item.to} to={item.to} end>
              {item.label}
            </NavLink>
          ))}
        </nav>
        <button type="button" className="secondary" onClick={() => signOut.mutate()} disabled={signOut.isPending}>
          Cerrar sesión
        </button>
      </header>
      {signOut.isError && (
        <p role="alert" className="form-error">
          {errorMessage(signOut.error)}
        </p>
      )}
      <main className="content">
        <Outlet />
      </main>
    </div>
  );
}
