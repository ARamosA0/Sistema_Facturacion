import { useQuery } from "@tanstack/react-query";
import { Link } from "react-router";
import { api, errorMessage } from "../../shared/api/client";
import type { BusinessDayTotal } from "../../shared/api/schemas";
import { useOrganizationId } from "../../shared/auth/session";
import { formatDateTime, formatDay, formatSoles, formatTime } from "../../shared/format";

const isToday = (iso: string) => new Date(iso).toDateString() === new Date().toDateString();

/** Owner's landing: what each point of sale is doing today and what the organization sold. */
export function TodayPage() {
  const orgId = useOrganizationId();
  const points = useQuery({ queryKey: ["organizations", orgId, "points-of-sale"], queryFn: () => api.listPointsOfSale(orgId) });
  const days = useQuery({
    queryKey: ["organizations", orgId, "reports", "business-day-totals", ""], // shared with Días operativos
    queryFn: () => api.businessDayTotals(orgId),
    refetchInterval: 30_000,
  });
  // Days come newest first, so a point's first one is its latest; it is today's while open or if closed today.
  const today = new Map<string, BusinessDayTotal>();
  for (const d of days.data ?? []) {
    if (!today.has(d.point_of_sale_id)) today.set(d.point_of_sale_id, d);
  }
  for (const [point, d] of today) {
    if (d.status === "closed" && !isToday(d.closed_at!)) today.delete(point);
  }
  const total = [...today.values()].reduce((sum, d) => sum + d.total_amount, 0);

  return (
    <section>
      <div className="page-head">
        <h1>Hoy</h1>
        <p className="muted">{formatDay(new Date().toISOString())}</p>
        {days.data && (
          <p className="end">
            Total del día <strong className="figure">{formatSoles(total)}</strong>
          </p>
        )}
      </div>
      {(points.isPending || days.isPending) && <p className="muted">Cargando…</p>}
      {points.isError && <p role="alert" className="form-error">{errorMessage(points.error)}</p>}
      {days.isError && <p role="alert" className="form-error">{errorMessage(days.error)}</p>}
      {points.data?.length === 0 && (
        <p className="muted">
          Aún no hay puntos de venta. <Link to="/points-of-sale">Crear el primero</Link>
        </p>
      )}
      {!!points.data?.length && days.data && (
        <div className="table-scroll">
          <table className="cards">
            <thead>
              <tr>
                <th scope="col">Punto de venta</th>
                <th scope="col">Día</th>
                <th scope="col" className="num">Total vendido</th>
                <th scope="col">Detalle</th>
              </tr>
            </thead>
            <tbody>
              {points.data.map((p) => {
                const d = today.get(p.id);
                return (
                  <tr key={p.id}>
                    <td>{p.name}</td>
                    <td data-label="Día">
                      {!d ? (
                        <span className="badge muted">Sin abrir</span>
                      ) : d.status === "open" ? (
                        <span>
                          <span className="badge">Abierto</span> desde {formatDateTime(d.opened_at)}
                        </span>
                      ) : (
                        <span>
                          <span className="badge">Cerrado</span> Z a las {formatTime(d.closed_at!)}
                        </span>
                      )}
                    </td>
                    <td className="num" data-label="Total vendido">
                      {d ? formatSoles(d.total_amount) : "—"}
                    </td>
                    <td>{d && <Link to={`/reports/days/${d.id}`}>Ver día</Link>}</td>
                  </tr>
                );
              })}
            </tbody>
          </table>
        </div>
      )}
    </section>
  );
}
