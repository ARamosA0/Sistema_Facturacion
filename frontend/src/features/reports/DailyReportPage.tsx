import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { api, errorMessage } from "../../shared/api/client";
import type { BusinessDaySummary, DailySalesRow } from "../../shared/api/schemas";
import { useOrganizationId, usePrincipal } from "../../shared/auth/session";
import { formatDateTime, formatSoles } from "../../shared/format";
import { SelectField } from "../../shared/ui/fields";

const routeLabel = (r: DailySalesRow) => (r.route_origin ? `${r.route_origin} → ${r.route_destination}` : "—");
const departureLabel = (r: DailySalesRow) => (r.departure_at ? formatDateTime(r.departure_at) : "—");

/**
 * Sales of one business day (opening to Z), the most recent by default. The
 * server limits a worker to its own point of sale; the owner sees every
 * point's days and may narrow them to one. Route and departure filter locally.
 */
export function DailyReportPage() {
  const orgId = useOrganizationId();
  const isOwner = usePrincipal().role === "owner";
  const [pointId, setPointId] = useState("");
  const [dayId, setDayId] = useState("");
  const [route, setRoute] = useState("");
  const [departureId, setDepartureId] = useState("");

  const points = useQuery({
    queryKey: ["organizations", orgId, "points-of-sale"],
    queryFn: () => api.listPointsOfSale(orgId),
    enabled: isOwner,
  });
  const days = useQuery({
    queryKey: ["organizations", orgId, "reports", "business-days", pointId],
    queryFn: () => api.businessDays(orgId, pointId || undefined),
  });
  const selected = dayId || days.data?.[0]?.id || "";
  // Another day may lack the chosen route or departure.
  const changeDay = (id: string) => {
    setDayId(id);
    setRoute("");
    setDepartureId("");
  };
  const report = useQuery({
    queryKey: ["organizations", orgId, "reports", "daily-sales", selected],
    queryFn: () => api.dailySales(orgId, selected),
    enabled: selected !== "",
  });

  const all = report.data?.rows ?? [];
  const rows = all.filter((r) => (!route || routeLabel(r) === route) && (!departureId || r.departure_id === departureId));
  const totals = rows.reduce(
    (t, r) => ({
      sales: t.sales + r.sales_count,
      passengers: t.passengers + r.passenger_count,
      amount: t.amount + r.total_amount,
    }),
    { sales: 0, passengers: 0, amount: 0 },
  );
  const pointName = new Map(points.data?.map((p) => [p.id, p.name]));
  const dayLabel = (d: BusinessDaySummary) =>
    `${isOwner ? `${pointName.get(d.point_of_sale_id) ?? d.point_of_sale_id} · ` : ""}${formatDateTime(d.opened_at)} · ${
      d.status === "open" ? "abierto" : "cerrado"
    }`;
  const routes = [...new Set(all.map(routeLabel))];
  const departures = [...new Map(all.map((r) => [r.departure_id, r])).values()];

  return (
    <section>
      <h1>Reporte diario</h1>
      <div className="card">
        {isOwner && (
          <SelectField
            label="Punto de venta"
            value={pointId}
            onChange={(e) => {
              setPointId(e.target.value);
              changeDay(""); // the most recent day of the new choice
            }}
          >
            <option value="">Todos</option>
            {points.data?.map((p) => (
              <option key={p.id} value={p.id}>
                {p.name}
              </option>
            ))}
          </SelectField>
        )}
        {!!days.data?.length && (
          <SelectField label="Día operativo" value={selected} onChange={(e) => changeDay(e.target.value)}>
            {days.data.map((d) => (
              <option key={d.id} value={d.id}>
                {dayLabel(d)}
              </option>
            ))}
          </SelectField>
        )}
        <SelectField label="Ruta" value={route} onChange={(e) => setRoute(e.target.value)}>
          <option value="">Todas</option>
          {routes.map((r) => (
            <option key={r}>{r}</option>
          ))}
        </SelectField>
        <SelectField label="Salida" value={departureId} onChange={(e) => setDepartureId(e.target.value)}>
          <option value="">Todas</option>
          {departures.map((r) => (
            <option key={r.departure_id} value={r.departure_id}>
              {`${routeLabel(r)} · ${departureLabel(r)}`}
            </option>
          ))}
        </SelectField>
      </div>

      {(days.isPending || (report.isPending && selected !== "")) && <p className="muted">Cargando…</p>}
      {days.data?.length === 0 && <p className="muted">Todavía no hay días operativos.</p>}
      {days.isError && <p role="alert" className="form-error">{errorMessage(days.error)}</p>}
      {report.isError && <p role="alert" className="form-error">{errorMessage(report.error)}</p>}
      {report.data && rows.length === 0 && <p className="muted">No hay ventas para este día.</p>}
      {rows.length > 0 && (
        <table>
          <thead>
            <tr>
              {isOwner && <th scope="col">Punto de venta</th>}
              <th scope="col">Ruta</th>
              <th scope="col">Salida</th>
              <th scope="col">Medio de pago</th>
              <th scope="col">Ventas</th>
              <th scope="col">Pasajeros</th>
              <th scope="col">Total</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((r) => (
              <tr key={`${r.point_of_sale_id}/${r.departure_id}/${r.payment_method}`}>
                {isOwner && <td>{pointName.get(r.point_of_sale_id) ?? r.point_of_sale_id}</td>}
                <td>{routeLabel(r)}</td>
                <td>{departureLabel(r)}</td>
                <td>{r.payment_method === "cash" ? "Efectivo" : r.payment_method}</td>
                <td>{r.sales_count}</td>
                <td>{r.passenger_count}</td>
                <td>{formatSoles(r.total_amount)}</td>
              </tr>
            ))}
          </tbody>
          <tfoot>
            <tr>
              <th scope="row" colSpan={isOwner ? 4 : 3}>
                Totales
              </th>
              <td>{totals.sales}</td>
              <td>{totals.passengers}</td>
              <td>{formatSoles(totals.amount)}</td>
            </tr>
          </tfoot>
        </table>
      )}
    </section>
  );
}
