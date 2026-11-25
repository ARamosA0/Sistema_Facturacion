import { useState } from "react";
import type { DailySalesRow } from "../../shared/api/schemas";
import { formatDateTime, formatSoles } from "../../shared/format";
import { SelectField } from "../../shared/ui/fields";

export const routeLabel = (r: DailySalesRow) => (r.route_origin ? `${r.route_origin} → ${r.route_destination}` : "—");
const departureLabel = (r: DailySalesRow) => (r.departure_at ? formatDateTime(r.departure_at) : "—");

/**
 * Sales by route, departure and payment method, filtered locally by route and
 * departure, with their totals. With pointName it shows each row's point of sale.
 */
export function SalesTable({ rows: all, pointName, empty }: { rows: DailySalesRow[]; pointName?: Map<string, string>; empty: string }) {
  const [route, setRoute] = useState("");
  const [departureId, setDepartureId] = useState("");
  const rows = all.filter((r) => (!route || routeLabel(r) === route) && (!departureId || r.departure_id === departureId));
  const totals = rows.reduce(
    (t, r) => ({
      sales: t.sales + r.sales_count,
      passengers: t.passengers + r.passenger_count,
      amount: t.amount + r.total_amount,
    }),
    { sales: 0, passengers: 0, amount: 0 },
  );
  const routes = [...new Set(all.map(routeLabel))];
  const departures = [...new Map(all.map((r) => [r.departure_id, r])).values()];

  return (
    <>
      <div className="filters">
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
      {rows.length === 0 ? (
        <p className="muted">{empty}</p>
      ) : (
        <div className="table-scroll">
        <table className="cards">
          <thead>
            <tr>
              {pointName && <th scope="col">Punto de venta</th>}
              <th scope="col">Ruta</th>
              <th scope="col">Salida</th>
              <th scope="col">Medio de pago</th>
              <th scope="col" className="num">Ventas</th>
              <th scope="col" className="num">Pasajeros</th>
              <th scope="col" className="num">Total</th>
            </tr>
          </thead>
          <tbody>
            {rows.map((r) => (
              <tr key={`${r.point_of_sale_id}/${r.departure_id}/${r.payment_method}`}>
                {pointName && <td>{pointName.get(r.point_of_sale_id) ?? r.point_of_sale_id}</td>}
                <td data-label={pointName ? "Ruta" : undefined}>{routeLabel(r)}</td>
                <td data-label="Salida">{departureLabel(r)}</td>
                <td data-label="Medio de pago">{r.payment_method === "cash" ? "Efectivo" : r.payment_method}</td>
                <td className="num" data-label="Ventas">
                  {r.sales_count}
                </td>
                <td className="num" data-label="Pasajeros">
                  {r.passenger_count}
                </td>
                <td className="num" data-label="Total">
                  {formatSoles(r.total_amount)}
                </td>
              </tr>
            ))}
          </tbody>
          <tfoot>
            <tr>
              <th scope="row" colSpan={pointName ? 4 : 3}>
                Totales
              </th>
              <td className="num" data-label="Ventas">
                {totals.sales}
              </td>
              <td className="num" data-label="Pasajeros">
                {totals.passengers}
              </td>
              <td className="num" data-label="Total">
                {formatSoles(totals.amount)}
              </td>
            </tr>
          </tfoot>
        </table>
        </div>
      )}
    </>
  );
}
