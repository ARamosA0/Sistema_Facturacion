import { useState } from "react";
import { NavLink, Outlet } from "react-router";
import { errorMessage } from "../shared/api/client";
import type { Role } from "../shared/api/schemas";
import { usePrincipal, useSignOut } from "../shared/auth/session";

type NavGroup = { label?: string; items: { to: string; label: string }[] };

// The worker's tabs follow its shift; the owner's links group by what they look after.
const navigation: Record<Role, NavGroup[]> = {
  admin: [{ items: [{ to: "/organizations", label: "Organizaciones" }] }],
  owner: [
    {
      label: "Operación",
      items: [
        { to: "/reports/days", label: "Días operativos" },
        { to: "/reports/daily", label: "Reporte diario" },
      ],
    },
    {
      label: "Servicio",
      items: [
        { to: "/departures", label: "Salidas" },
        { to: "/routes", label: "Rutas" },
        { to: "/drivers", label: "Conductores" },
      ],
    },
    {
      label: "Empresa",
      items: [
        { to: "/points-of-sale", label: "Puntos de venta" },
        { to: "/workers", label: "Trabajadores" },
        { to: "/organization", label: "Organización" },
      ],
    },
  ],
  worker: [
    {
      items: [
        { to: "/sales", label: "Vender" },
        { to: "/cash", label: "Caja" },
        { to: "/reports/daily", label: "Reporte diario" },
      ],
    },
  ],
};

export function AppLayout() {
  const { role } = usePrincipal();
  const signOut = useSignOut();
  const [menuOpen, setMenuOpen] = useState(false);
  // Owners and admins get a side bar (a menu on narrow screens); workers keep three tabs.
  const sided = role !== "worker";

  return (
    <div className={sided ? "shell sided" : "shell"}>
      <header className="topbar">
        <span className="brand">TransPort ERP</span>
        {sided && (
          <button type="button" className="quiet menu-toggle" aria-expanded={menuOpen} onClick={() => setMenuOpen((o) => !o)}>
            Menú
          </button>
        )}
        <div className={menuOpen ? "nav-area open" : "nav-area"}>
          <nav aria-label="Principal">
            {navigation[role].map((group, i) => (
              <div key={i} className="nav-group">
                {group.label && <span className="nav-label">{group.label}</span>}
                {group.items.map((item) => (
                  <NavLink key={item.to} to={item.to} onClick={() => setMenuOpen(false)}>
                    {item.label}
                  </NavLink>
                ))}
              </div>
            ))}
          </nav>
          <button type="button" className="quiet" onClick={() => signOut.mutate()} disabled={signOut.isPending}>
            Cerrar sesión
          </button>
        </div>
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
