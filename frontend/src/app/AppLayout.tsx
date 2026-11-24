import { useEffect, useRef } from "react";
import { NavLink, Outlet, useLocation } from "react-router";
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
  const nav = useRef<HTMLElement>(null);
  const { pathname } = useLocation();
  useEffect(() => {
    // On a phone the bar scrolls sideways: center the active item without moving the page.
    const bar = nav.current;
    const active = bar?.querySelector<HTMLElement>("a.active");
    if (bar && active) bar.scrollLeft = active.offsetLeft - (bar.clientWidth - active.offsetWidth) / 2;
  }, [pathname]);

  return (
    <div className="shell">
      <header className="topbar">
        <span className="brand">TransPort ERP</span>
        <nav aria-label="Principal" ref={nav}>
          {navigation[principal.role].map((item) => (
            <NavLink key={item.to} to={item.to} end={item.to === "/sales"}>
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
