import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { Link, NavLink, Outlet } from "react-router";
import { useCurrentCashSession } from "../features/cash/currentSession";
import { api, errorMessage } from "../shared/api/client";
import type { Role } from "../shared/api/schemas";
import { useOrganizationId, usePrincipal, useSignOut } from "../shared/auth/session";
import { formatDate, formatTime } from "../shared/format";

type NavGroup = { label?: string; items: { to: string; label: string }[] };

// The worker's tabs follow its shift; the owner's links group by what they look after.
const navigation: Record<Role, NavGroup[]> = {
  admin: [
    {
      items: [
        { to: "/organizations", label: "Organizaciones" },
        { to: "/plans", label: "Planes" },
      ],
    },
  ],
  owner: [
    {
      label: "Operación",
      items: [
        { to: "/today", label: "Hoy" },
        { to: "/reports/days", label: "Días operativos" },
        { to: "/reports/daily", label: "Reporte diario" },
        { to: "/history", label: "Cobros y comprobantes" },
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
        { to: "/integrations", label: "Integraciones" },
        { to: "/subscription", label: "Suscripción" },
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
          {role === "owner" && <OrganizationName />}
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
          {role === "worker" && <ShiftStatus />}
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
        {role === "owner" && <SubscriptionNotice />}
        <Outlet />
      </main>
    </div>
  );
}

/** Where the worker sells and whether its register is open, on every page it visits. */
function ShiftStatus() {
  const orgId = useOrganizationId();
  const posId = usePrincipal().point_of_sale_id ?? "";
  const session = useCurrentCashSession();
  const pos = useQuery({
    queryKey: ["organizations", orgId, "points-of-sale", posId],
    queryFn: () => api.getPointOfSale(orgId, posId),
    enabled: posId !== "",
  });

  return (
    <p className="shift">
      {pos.data && <strong>{pos.data.name}</strong>}{" "}
      {session.data === null && (
        <span>
          Caja <b className="badge">cerrada</b>
        </span>
      )}
      {session.data && (
        <span>
          Caja <b className="badge">abierta</b> desde {formatTime(session.data.opened_at)}
        </span>
      )}
    </p>
  );
}

/** The owner's organization, by the name it trades under when it has one. */
function OrganizationName() {
  const orgId = useOrganizationId();
  const org = useQuery({ queryKey: ["organizations", orgId], queryFn: () => api.getOrganization(orgId) });
  return org.data ? <p className="org-name">{org.data.trade_name ?? org.data.legal_name}</p> : null;
}

/** The owner hears on every page when its subscription needs paying. */
function SubscriptionNotice() {
  const orgId = useOrganizationId();
  const sub = useQuery({ queryKey: ["organizations", orgId, "subscription"], queryFn: () => api.subscription(orgId) });
  if (sub.data?.status !== "grace" && sub.data?.status !== "suspended") return null;
  return (
    <p role="alert" className="form-error">
      {sub.data.status === "grace"
        ? `No pudimos cobrar la renovación de la suscripción. Todo sigue funcionando hasta el ${formatDate(sub.data.grace_ends_at)}: revisa tu medio de pago. `
        : "La suscripción está suspendida: solo puedes consultar y cerrar lo abierto hasta pagarla. "}
      <Link to="/subscription">{sub.data.status === "grace" ? "Ver suscripción" : "Pagar la suscripción"}</Link>
    </p>
  );
}
