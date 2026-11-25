import { useQuery } from "@tanstack/react-query";
import { useState } from "react";
import { useSearchParams } from "react-router";
import { api, errorMessage } from "../../shared/api/client";
import type { BusinessDaySummary } from "../../shared/api/schemas";
import { useOrganizationId, usePrincipal } from "../../shared/auth/session";
import { formatDateTime, formatSoles } from "../../shared/format";
import { SelectField } from "../../shared/ui/fields";
import { MyCashSessionReport } from "./MyCashSessionReport";
import { SalesTable } from "./SalesTable";

/** A worker sees only its own register; owners see the organization's business days. */
export function DailyReportPage() {
  return usePrincipal().role === "worker" ? <MyCashSessionReport /> : <OrganizationDailyReport />;
}

/**
 * Sales of one business day (opening to Z), the most recent by default, of
 * every point of sale or one. Route and departure filter locally.
 */
function OrganizationDailyReport() {
  const orgId = useOrganizationId();
  const [pointId, setPointId] = useState("");
  const [dayId, setDayId] = useState(useSearchParams()[0].get("day") ?? ""); // linked from a day's detail

  const points = useQuery({
    queryKey: ["organizations", orgId, "points-of-sale"],
    queryFn: () => api.listPointsOfSale(orgId),
  });
  const days = useQuery({
    queryKey: ["organizations", orgId, "reports", "business-days", pointId],
    queryFn: () => api.businessDays(orgId, pointId || undefined),
  });
  const selected = dayId || days.data?.[0]?.id || "";
  const report = useQuery({
    queryKey: ["organizations", orgId, "reports", "daily-sales", selected],
    queryFn: () => api.dailySales(orgId, selected),
    enabled: selected !== "",
  });

  const pointName = new Map(points.data?.map((p) => [p.id, p.name]));
  const dayLabel = (d: BusinessDaySummary) =>
    `${pointName.get(d.point_of_sale_id) ?? d.point_of_sale_id} · ${formatDateTime(d.opened_at)} · ${
      d.status === "open" ? "abierto" : "cerrado"
    }`;

  return (
    <section>
      <h1>Reporte diario</h1>
      <div className="filters">
        <SelectField
          label="Punto de venta"
          value={pointId}
          onChange={(e) => {
            setPointId(e.target.value);
            setDayId(""); // the most recent day of the new choice
          }}
        >
          <option value="">Todos</option>
          {points.data?.map((p) => (
            <option key={p.id} value={p.id}>
              {p.name}
            </option>
          ))}
        </SelectField>
        {!!days.data?.length && (
          <SelectField label="Día operativo" value={selected} onChange={(e) => setDayId(e.target.value)}>
            {days.data.map((d) => (
              <option key={d.id} value={d.id}>
                {dayLabel(d)}
              </option>
            ))}
          </SelectField>
        )}
      </div>

      {(days.isPending || (report.isPending && selected !== "")) && <p className="muted">Cargando…</p>}
      {days.data?.length === 0 && <p className="muted">Todavía no hay días operativos.</p>}
      {days.isError && <p role="alert" className="form-error">{errorMessage(days.error)}</p>}
      {report.isError && <p role="alert" className="form-error">{errorMessage(report.error)}</p>}
      {report.data && (
        <dl className="details totals">
          <div className="lead">
            <dt>Total vendido</dt>
            <dd>{formatSoles(report.data.totals.total_amount)}</dd>
          </div>
          <div className="lead">
            <dt>Ventas</dt>
            <dd>{`${report.data.totals.sales_count} (${report.data.totals.passenger_count} pasajeros)`}</dd>
          </div>
        </dl>
      )}
      {/* key: another day may lack the chosen route or departure */}
      {report.data && <SalesTable key={selected} rows={report.data.rows} pointName={pointName} empty="No hay ventas para este día." />}
    </section>
  );
}
