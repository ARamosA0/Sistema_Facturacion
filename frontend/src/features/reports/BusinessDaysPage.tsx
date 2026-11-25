import { useQuery } from "@tanstack/react-query";
import { Fragment, useState } from "react";
import { Link } from "react-router";
import { api, errorMessage } from "../../shared/api/client";
import { useOrganizationId } from "../../shared/auth/session";
import { formatDateTime, formatDay, formatSoles, formatTime } from "../../shared/format";
import { SelectField } from "../../shared/ui/fields";

/** Owner: the organization's business days, newest first, of every point of sale or one. */
export function BusinessDaysPage() {
  const orgId = useOrganizationId();
  const [pointId, setPointId] = useState("");
  const points = useQuery({ queryKey: ["organizations", orgId, "points-of-sale"], queryFn: () => api.listPointsOfSale(orgId) });
  const days = useQuery({
    queryKey: ["organizations", orgId, "reports", "business-day-totals", pointId],
    queryFn: () => api.businessDayTotals(orgId, pointId || undefined),
  });
  const pointName = new Map(points.data?.map((p) => [p.id, p.name]));

  return (
    <section>
      <h1>Días operativos</h1>
      <div className="filters">
        <SelectField label="Punto de venta" value={pointId} onChange={(e) => setPointId(e.target.value)}>
          <option value="">Todos</option>
          {points.data?.map((p) => (
            <option key={p.id} value={p.id}>
              {p.name}
            </option>
          ))}
        </SelectField>
      </div>
      {days.isPending && <p className="muted">Cargando…</p>}
      {days.isError && <p role="alert" className="form-error">{errorMessage(days.error)}</p>}
      {days.data?.length === 0 && <p className="muted">Todavía no hay días operativos.</p>}
      {!!days.data?.length && (
        <div className="table-scroll">
        <table className="cards">
          <thead>
            <tr>
              <th scope="col">Punto de venta</th>
              <th scope="col">Apertura</th>
              <th scope="col">Cierre Z</th>
              <th scope="col">Estado</th>
              <th scope="col" className="num">Total vendido</th>
              <th scope="col">Detalle</th>
            </tr>
          </thead>
          <tbody>
            {days.data.map((d, i) => {
              // Days come newest first: a new date heads its group, and rows keep only the times.
              const date = formatDay(d.opened_at);
              const closedSameDay = d.closed_at && formatDay(d.closed_at) === date;
              return (
                <Fragment key={d.id}>
                  {(i === 0 || formatDay(days.data[i - 1].opened_at) !== date) && (
                    <tr className="group">
                      <th scope="colgroup" colSpan={6}>
                        {date}
                      </th>
                    </tr>
                  )}
                  <tr>
                    <td>{pointName.get(d.point_of_sale_id) ?? d.point_of_sale_id}</td>
                    <td data-label="Apertura">{formatTime(d.opened_at)}</td>
                    <td data-label="Cierre Z">
                      {!d.closed_at ? "—" : closedSameDay ? formatTime(d.closed_at) : formatDateTime(d.closed_at)}
                    </td>
                    <td data-label="Estado">
                      <span className="badge">{d.status === "open" ? "Abierto" : "Cerrado"}</span>
                    </td>
                    <td className="num" data-label="Total vendido">
                      {formatSoles(d.total_amount)}
                    </td>
                    <td>
                      <Link to={d.id}>Ver día</Link>
                    </td>
                  </tr>
                </Fragment>
              );
            })}
          </tbody>
        </table>
        </div>
      )}
    </section>
  );
}
